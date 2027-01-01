package main

import (
	"bufio"
	"debug/buildinfo"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
)

// libchiyuki is the module a Chiyuki app is built with.
const libchiyuki = "github.com/Kasull-454/libchiyuki"

// menuApp is an app of the menu, from its .desktop file: its identifier
// (the file's name, which the Chiyuki apps' AppID is), its name and icon,
// and whether it is built with libchiyuki.
type menuApp struct {
	ID, Name, Icon string
	Chiyuki        bool
}

// applicationDirs are the folders of the menu's .desktop files, the user's
// first: XDG_DATA_HOME, then XDG_DATA_DIRS.
func applicationDirs() []string {
	home := os.Getenv("XDG_DATA_HOME")
	if home == "" {
		if h, err := os.UserHomeDir(); err == nil {
			home = filepath.Join(h, ".local", "share")
		}
	}
	dirs := os.Getenv("XDG_DATA_DIRS")
	if dirs == "" {
		dirs = "/usr/local/share:/usr/share"
	}
	var out []string
	for _, d := range append([]string{home}, filepath.SplitList(dirs)...) {
		if d != "" {
			out = append(out, filepath.Join(d, "applications"))
		}
	}
	return out
}

// menuApps are the apps the menu shows, by name, a file of the user's
// over the system's of the same name; readBuild tells whether a program is
// built with libchiyuki (isChiyuki, or a fake in tests).
func menuApps(readBuild func(path string) bool) []menuApp {
	seen := map[string]bool{}
	var out []menuApp
	for _, dir := range applicationDirs() {
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, e := range entries {
			name := e.Name()
			if !strings.HasSuffix(name, ".desktop") || seen[name] {
				continue
			}
			seen[name] = true
			d, ok := readDesktop(filepath.Join(dir, name))
			if !ok {
				continue
			}
			app := menuApp{ID: strings.TrimSuffix(name, ".desktop"), Name: d.name, Icon: d.icon}
			if p := program(d.exec); p != "" && readBuild != nil {
				app.Chiyuki = readBuild(p)
			}
			out = append(out, app)
		}
	}
	slices.SortFunc(out, func(a, b menuApp) int { return strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)) })
	return out
}

// desktop is what a .desktop file says of its app.
type desktop struct{ name, icon, exec string }

// readDesktop reads the [Desktop Entry] of a .desktop file: false where it
// is no app the menu shows (another type, hidden, no Exec).
func readDesktop(path string) (desktop, bool) {
	f, err := os.Open(path)
	if err != nil {
		return desktop{}, false
	}
	defer f.Close()
	var d desktop
	in, app, hidden := false, false, false
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if strings.HasPrefix(line, "[") {
			if in {
				break // the entry's actions follow
			}
			in = line == "[Desktop Entry]"
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !in || !ok {
			continue
		}
		switch strings.TrimSpace(k) {
		case "Type":
			app = strings.TrimSpace(v) == "Application"
		case "Name":
			d.name = strings.TrimSpace(v)
		case "Icon":
			d.icon = strings.TrimSpace(v)
		case "Exec":
			d.exec = strings.TrimSpace(v)
		case "NoDisplay", "Hidden":
			hidden = hidden || strings.TrimSpace(v) == "true"
		}
	}
	return d, app && !hidden && d.exec != "" && d.name != ""
}

// program is the path of the program an Exec line runs: past "env" and
// its VAR=value, unquoted, looked up in PATH where it is a bare name; ""
// where it cannot tell.
func program(execLine string) string {
	fields := strings.Fields(execLine)
	for len(fields) > 0 {
		f := strings.Trim(fields[0], `"'`)
		if f == "env" || strings.Contains(f, "=") && !strings.Contains(f, "/") {
			fields = fields[1:]
			continue
		}
		if !filepath.IsAbs(f) {
			p, err := exec.LookPath(f)
			if err != nil {
				return ""
			}
			f = p
		}
		return f
	}
	return ""
}

// isChiyuki reports whether the program at path is a Go program built
// with libchiyuki, by the build information Go writes in it.
func isChiyuki(path string) bool {
	bi, err := buildinfo.ReadFile(path)
	if err != nil {
		return false
	}
	if bi.Main.Path == libchiyuki {
		return true
	}
	for _, d := range bi.Deps {
		if d.Path == libchiyuki {
			return true
		}
	}
	return false
}
