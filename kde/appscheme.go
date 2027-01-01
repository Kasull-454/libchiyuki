package kde

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
)

// The color scheme a Chiyuki app wears, by precedence:
//
//  1. the app's own choice, SetScheme (as from its own settings);
//  2. the user's choice for the app in chiyukiappsrc, [App][id]
//     ColorScheme=, where id is the app's (SetAppID);
//  3. the user's choice for every Chiyuki app, [General] ColorScheme=,
//     as a settings app for all of them (Chiyuki MakeUp) writes it;
//  4. Plasma's (kdeglobals), Breeze outside Plasma.
//
// A ColorScheme in chiyukiappsrc is the ID of a ready scheme ("nord",
// Schemes), the name of a KDE color scheme installed in color-schemes
// ("BreezeDark"), or the path of a .colors file; "plasma" is Plasma's,
// over a choice in [General]. The scheme chosen is followed by plasma,
// the kiriGO styles and every package that takes kde.Current().Scheme.

var appScheme struct {
	sync.Mutex
	set    bool
	scheme Scheme
	appID  string
}

// SetScheme makes s the color scheme of the app, over the user's choice in
// chiyukiappsrc and Plasma's; nil goes back to them. Settings then has s
// as its Scheme, its Selection as the accent, and its Name as ColorScheme.
// It is safe from any goroutine; Current has the new colors at once, so
// the app's next frame does: call Window.Invalidate for it.
func SetScheme(s *Scheme) {
	appScheme.Lock()
	appScheme.set = s != nil
	if s != nil {
		appScheme.scheme = *s
	}
	appScheme.Unlock()
	Refresh()
}

// SetAppID names the app whose group of chiyukiappsrc ([App][id]) chooses
// its color scheme; package controls sets it from Bar.AppID (kiriGO's
// App.AppID) at the window's first frame, and an app can set it sooner,
// before its first window, to have its colors from the start.
func SetAppID(id string) {
	appScheme.Lock()
	changed := appScheme.appID != id
	appScheme.appID = id
	appScheme.Unlock()
	if changed {
		Refresh()
	}
}

// The sources of Settings.SchemeFrom.
const (
	FromPlasma = "plasma"        // kdeglobals, or Breeze outside Plasma
	FromApp    = "app"           // SetScheme
	FromPrefs  = "chiyukiappsrc" // the user's choice for Chiyuki apps
)

// SchemeBreezeAuto is the ColorScheme of chiyukiappsrc that is Breeze as
// light or dark as the system: Breeze Dark where Plasma's scheme is dark,
// else Breeze (outside Plasma too). It is what a kiriGO style chosen in an
// app's Aspetto wears until the user chooses colors.
const SchemeBreezeAuto = "breeze-auto"

// applyScheme puts the scheme chosen over Plasma's in s.
func applyScheme(s *Settings) {
	appScheme.Lock()
	set, own, id := appScheme.set, appScheme.scheme, appScheme.appID
	appScheme.Unlock()
	s.SchemeFrom = FromPlasma
	choose := func(sc Scheme, from string) {
		s.Scheme, s.SchemeFrom = sc, from
		s.Accent, s.HasAccent = sc.Selection, true
		s.ColorScheme = sc.Name
	}
	if set {
		choose(own, FromApp)
		return
	}
	v := s.Prefs(id).ColorScheme
	if v == "" || strings.EqualFold(v, "plasma") {
		return
	}
	if strings.EqualFold(v, SchemeBreezeAuto) { // s.Scheme is the system's yet
		if s.Scheme.Dark() {
			choose(BreezeDark, FromPrefs)
		} else {
			choose(BreezeLight, FromPrefs)
		}
		return
	}
	if n, ok := LookupScheme(v); ok {
		choose(n.Scheme, FromPrefs)
	}
}

// LookupScheme is the scheme a ColorScheme of chiyukiappsrc names: a ready
// scheme's ID, an installed KDE color scheme's file name or name, or the
// path of a .colors file.
func LookupScheme(v string) (NamedScheme, bool) {
	v = strings.TrimSpace(v)
	if v == "" {
		return NamedScheme{}, false
	}
	if n, ok := namedByID(strings.ToLower(v)); ok {
		return n, true
	}
	if strings.ContainsRune(v, filepath.Separator) || strings.HasSuffix(v, ".colors") {
		if filepath.IsAbs(v) {
			return schemeFile(v)
		}
	}
	for _, n := range InstalledSchemes() {
		if n.ID == v || strings.EqualFold(n.Name, v) {
			return n, true
		}
	}
	return NamedScheme{}, false
}

// schemeFile reads a .colors file, its ID its file name without .colors.
func schemeFile(path string) (NamedScheme, bool) {
	data, err := os.ReadFile(path)
	if err != nil {
		return NamedScheme{}, false
	}
	s, err := ParseScheme(data)
	if err != nil {
		return NamedScheme{}, false
	}
	id := strings.TrimSuffix(filepath.Base(path), ".colors")
	if s.Name == "" {
		s.Name = id
	}
	return NamedScheme{ID: id, Name: s.Name, Scheme: s}, true
}

// schemeDirs are where KDE keeps color schemes, the user's first.
func schemeDirs() []string {
	var out []string
	data := os.Getenv("XDG_DATA_HOME")
	if data == "" {
		if home, err := os.UserHomeDir(); err == nil {
			data = filepath.Join(home, ".local", "share")
		}
	}
	if data != "" {
		out = append(out, filepath.Join(data, "color-schemes"))
	}
	dirs := os.Getenv("XDG_DATA_DIRS")
	if dirs == "" {
		dirs = "/usr/local/share:/usr/share"
	}
	for _, d := range filepath.SplitList(dirs) {
		if d != "" {
			out = append(out, filepath.Join(d, "color-schemes"))
		}
	}
	return out
}

// InstalledSchemes are the KDE color schemes installed (as System Settings
// lists them), by name; their IDs are their file names without .colors
// ("BreezeDark"), the user's own over the system's of the same file. It
// reads the files at every call: for a settings page, not every frame.
func InstalledSchemes() []NamedScheme {
	seen := map[string]bool{}
	var out []NamedScheme
	for _, dir := range schemeDirs() {
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, e := range entries {
			name := e.Name()
			if e.IsDir() || !strings.HasSuffix(name, ".colors") || seen[name] {
				continue
			}
			seen[name] = true
			if n, ok := schemeFile(filepath.Join(dir, name)); ok {
				out = append(out, n)
			}
		}
	}
	slices.SortFunc(out, func(a, b NamedScheme) int { return strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)) })
	return out
}

// ParseScheme reads a KDE color scheme file (.colors): its Colors:* groups,
// as kdeglobals has them, over Breeze (light or dark as its window), and
// its name ([General] Name).
func ParseScheme(data []byte) (Scheme, error) {
	c := &Config{groups: map[string]map[string]string{}}
	c.mergeReader(bytes.NewReader(data), map[string]bool{})
	found := false
	for g := range c.groups {
		if strings.HasPrefix(g, "Colors:") {
			found = true
			break
		}
	}
	if !found {
		return Scheme{}, errors.New("kde: no Colors groups in the color scheme")
	}
	s := readScheme(c)
	s.Name, _ = c.Get("General", "Name")
	return s, nil
}
