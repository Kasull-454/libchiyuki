package kde

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
)

// The icon theme, after the freedesktop Icon Theme Specification: the
// theme of the settings (kdeglobals' [Icons] Theme under Plasma, GTK's
// gtk-icon-theme-name elsewhere), the themes it inherits, then hicolor.
// Only SVG icons are looked up, since apps draw them in their own colors.

// DefaultIconTheme is the theme where the settings name none: Plasma's
// own, Breeze, or GTK's, Adwaita.
func DefaultIconTheme(plasma bool) string {
	if plasma {
		return "breeze"
	}
	return "Adwaita"
}

// readIconTheme reads the icon theme's name from the settings.
func readIconTheme(plasma bool) string {
	if plasma {
		if v, ok := ReadConfig("kdeglobals").Get("Icons", "Theme"); ok && v != "" {
			return v
		}
		return DefaultIconTheme(true)
	}
	for _, name := range []string{"gtk-4.0/settings.ini", "gtk-3.0/settings.ini"} {
		if v, ok := ReadConfig(name).Get("Settings", "gtk-icon-theme-name"); ok && v != "" {
			return strings.Trim(v, `"`)
		}
	}
	return DefaultIconTheme(false)
}

// iconBaseDirs are the directories icon themes live in, the user's first.
func iconBaseDirs() []string {
	var out []string
	home, _ := os.UserHomeDir()
	if home != "" {
		out = append(out, filepath.Join(home, ".icons"))
	}
	data := os.Getenv("XDG_DATA_HOME")
	if data == "" && home != "" {
		data = filepath.Join(home, ".local", "share")
	}
	if data != "" {
		out = append(out, filepath.Join(data, "icons"))
	}
	dirs := os.Getenv("XDG_DATA_DIRS")
	if dirs == "" {
		dirs = "/usr/local/share:/usr/share"
	}
	for _, d := range filepath.SplitList(dirs) {
		if d != "" {
			out = append(out, filepath.Join(d, "icons"))
		}
	}
	return out
}

// iconDir is a directory of a theme, as its index.theme describes it.
type iconDir struct {
	path                             string
	size, scale, min, max, threshold int
	typ                              string // Fixed, Scalable or Threshold
}

// iconTheme is a theme's index.theme: its directories and its parents.
type iconTheme struct {
	name     string
	bases    []string // the base directories that hold the theme
	dirs     []iconDir
	inherits []string
}

var themes struct {
	sync.Mutex
	byName map[string]*iconTheme // nil where the theme is not installed
}

// loadTheme reads a theme's index.theme, from the first base directory
// that has it; its icons may be in any base directory.
func loadTheme(name string) *iconTheme {
	themes.Lock()
	defer themes.Unlock()
	if t, ok := themes.byName[name]; ok {
		return t
	}
	if themes.byName == nil {
		themes.byName = map[string]*iconTheme{}
	}
	var t *iconTheme
	for _, base := range iconBaseDirs() {
		dir := filepath.Join(base, name)
		if _, err := os.Stat(dir); err != nil {
			continue
		}
		if t == nil {
			index := filepath.Join(dir, "index.theme")
			if _, err := os.Stat(index); err != nil {
				continue
			}
			t = parseTheme(name, index)
		}
		t.bases = append(t.bases, dir)
	}
	themes.byName[name] = t
	return t
}

func parseTheme(name, index string) *iconTheme {
	c := &Config{groups: map[string]map[string]string{}}
	c.merge(index, map[string]bool{})
	t := &iconTheme{name: name}
	if v, ok := c.Get("Icon Theme", "Inherits"); ok {
		for _, p := range strings.Split(v, ",") {
			if p = strings.TrimSpace(p); p != "" {
				t.inherits = append(t.inherits, p)
			}
		}
	}
	num := func(group, key string, def int) int {
		if v, ok := c.Get(group, key); ok {
			if n, err := strconv.Atoi(strings.TrimSpace(v)); err == nil {
				return n
			}
		}
		return def
	}
	for _, key := range []string{"Directories", "ScaledDirectories"} {
		v, _ := c.Get("Icon Theme", key)
		for _, p := range strings.Split(v, ",") {
			p = strings.TrimSpace(p)
			size := num(p, "Size", 0)
			if p == "" || size <= 0 {
				continue
			}
			typ, _ := c.Get(p, "Type")
			if typ == "" {
				typ = "Threshold"
			}
			t.dirs = append(t.dirs, iconDir{
				path: p, size: size, scale: num(p, "Scale", 1), typ: typ,
				min: num(p, "MinSize", size), max: num(p, "MaxSize", size),
				threshold: num(p, "Threshold", 2),
			})
		}
	}
	return t
}

// matches is DirectoryMatchesSize of the specification.
func (d iconDir) matches(size, scale int) bool {
	if d.scale != scale {
		return false
	}
	switch d.typ {
	case "Fixed":
		return d.size == size
	case "Scalable":
		return d.min <= size && size <= d.max
	default:
		return d.size-d.threshold <= size && size <= d.size+d.threshold
	}
}

// distance is DirectorySizeDistance of the specification.
func (d iconDir) distance(size, scale int) int {
	want := size * scale
	switch d.typ {
	case "Fixed":
		return abs(d.size*d.scale - want)
	case "Scalable":
		if want < d.min*d.scale {
			return d.min*d.scale - want
		}
		if want > d.max*d.scale {
			return want - d.max*d.scale
		}
	default:
		if want < (d.size-d.threshold)*d.scale {
			return d.min*d.scale - want
		}
		if want > (d.size+d.threshold)*d.scale {
			return want - d.max*d.scale
		}
	}
	return 0
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

// lookup finds name in the theme alone: a directory of the right size, or
// the closest one.
func (t *iconTheme) lookup(name string, size, scale int) string {
	file := name + ".svg"
	best, bestDist := "", int(^uint(0)>>1)
	for _, d := range t.dirs {
		for _, base := range t.bases {
			p := filepath.Join(base, d.path, file)
			if _, err := os.Stat(p); err != nil {
				continue
			}
			if d.matches(size, scale) {
				return p
			}
			if dist := d.distance(size, scale); dist < bestDist {
				best, bestDist = p, dist
			}
		}
	}
	return best
}

// chain is the theme and those it inherits, depth first, then hicolor;
// each once.
func themeChain(name string) []*iconTheme {
	var out []*iconTheme
	seen := map[string]bool{}
	var walk func(string)
	walk = func(n string) {
		if seen[n] {
			return
		}
		seen[n] = true
		t := loadTheme(n)
		if t == nil {
			return
		}
		out = append(out, t)
		for _, p := range t.inherits {
			walk(p)
		}
	}
	walk(name)
	walk("hicolor")
	return out
}

var iconCache sync.Map // "theme\x00size\x00scale\x00names" → string

// LookupIcon returns the path of the SVG icon of the theme for the first
// of names it has, at size pixels and an integer scale (1 where unsure):
// the theme is searched for every name before the themes it inherits, so
// that its own icons win over its parents' better names. It returns ""
// where no theme has any of them. Results are cached for the process.
func LookupIcon(theme string, names []string, size, scale int) string {
	if scale < 1 {
		scale = 1
	}
	key := theme + "\x00" + strconv.Itoa(size) + "\x00" + strconv.Itoa(scale) + "\x00" + strings.Join(names, "\x00")
	if v, ok := iconCache.Load(key); ok {
		return v.(string)
	}
	path := ""
	for _, t := range themeChain(theme) {
		for _, n := range names {
			if path = t.lookup(n, size, scale); path != "" {
				break
			}
		}
		if path != "" {
			break
		}
	}
	iconCache.Store(key, path)
	return path
}
