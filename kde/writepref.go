package kde

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
)

// WritePref sets key in group of the user's chiyukiappsrc
// ($XDG_CONFIG_HOME/chiyukiappsrc) to value, or removes the key where
// value is "". group is as Config names it: "General", or "App][id" for an
// app's group ([App][id] in the file). It changes only that line: the
// other keys, the order of the groups and the comments stay. A group that
// is not there is added at the end; a file that is not there is made. The
// file is written whole to a temporary file, then renamed over the old
// one, so that a reader never sees half of it. Then Refresh, so that the
// choice holds at once.
func WritePref(group, key, value string) error {
	if group == "" || key == "" || strings.ContainsAny(group+key, "\n\r") || strings.ContainsAny(key, "=[]") ||
		strings.HasPrefix(group, "[") || strings.HasSuffix(group, "]") {
		return errors.New("kde: WritePref: bad group or key")
	}
	paths := configPaths(PrefsFile)
	if len(paths) == 0 {
		return errors.New("kde: WritePref: no config folder")
	}
	path := paths[0] // the user's, first in the cascade
	old, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	text, changed := setPref(string(old), group, key, value)
	if changed {
		if err := writeAtomic(path, []byte(text)); err != nil {
			return err
		}
	}
	Refresh()
	return nil
}

// setPref is text with key in group set to value ("" removes it), and
// whether anything changed.
func setPref(text, group, key, value string) (string, bool) {
	header := "[" + group + "]"
	lines := strings.Split(text, "\n")
	trailingNL := strings.HasSuffix(text, "\n")
	if trailingNL {
		lines = lines[:len(lines)-1]
	}
	if text == "" {
		lines = nil
	}
	line := key + "=" + escapeValue(value)

	// The group's lines: from its header to the next group's.
	start, end := -1, len(lines)
	for i, l := range lines {
		t := strings.TrimSpace(l)
		if start < 0 {
			if g, _ := parseGroup(t); strings.HasPrefix(t, "[") && g == group {
				start = i
			}
			continue
		}
		if strings.HasPrefix(t, "[") {
			end = i
			break
		}
	}

	if start < 0 {
		if value == "" {
			return text, false
		}
		out := lines
		if len(out) > 0 && strings.TrimSpace(out[len(out)-1]) != "" {
			out = append(out, "")
		}
		out = append(out, header, line)
		return strings.Join(out, "\n") + "\n", true
	}

	// The key's line, and the group's last line that is not blank, after
	// which a new key goes.
	at, last := -1, start
	for i := start + 1; i < end; i++ {
		t := strings.TrimSpace(lines[i])
		if t == "" {
			continue
		}
		last = i
		if t[0] == '#' {
			continue
		}
		if eq := strings.IndexByte(t, '='); eq > 0 {
			if k, _ := splitKeyOptions(strings.TrimSpace(t[:eq])); k == key {
				at = i
			}
		}
	}
	out := append([]string(nil), lines...)
	switch {
	case at >= 0 && value == "":
		out = append(out[:at], out[at+1:]...)
	case at >= 0:
		if out[at] == line {
			return text, false
		}
		out[at] = line
	case value == "":
		return text, false
	default:
		out = append(out[:last+1], append([]string{line}, out[last+1:]...)...)
	}
	s := strings.Join(out, "\n")
	if trailingNL || len(out) > 0 {
		s += "\n"
	}
	return s, true
}

// escapeValue writes a value as KConfig reads it back (unescape).
func escapeValue(v string) string {
	v = strings.ReplaceAll(v, `\`, `\\`)
	v = strings.ReplaceAll(v, "\n", `\n`)
	v = strings.ReplaceAll(v, "\t", `\t`)
	if strings.HasPrefix(v, " ") {
		v = `\s` + v[1:]
	}
	return v
}

// writeAtomic writes data to path through a temporary file in its folder,
// renamed over it, keeping the old file's mode.
func writeAtomic(path string, data []byte) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	mode := os.FileMode(0o644)
	if fi, err := os.Stat(path); err == nil {
		mode = fi.Mode().Perm()
	}
	f, err := os.CreateTemp(dir, "."+filepath.Base(path)+"-*")
	if err != nil {
		return err
	}
	tmp := f.Name()
	defer os.Remove(tmp) // gone once renamed
	if _, err := f.Write(data); err != nil {
		f.Close()
		return err
	}
	if err := f.Sync(); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	if err := os.Chmod(tmp, mode); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
