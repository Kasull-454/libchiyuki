// Package kde reads the KDE Plasma settings that Chiyuki apps follow: the
// window buttons' layout, the accent color, the color scheme and the icon
// theme. It has no dependency on a toolkit, so tools without a window can
// use it too.
package kde

import (
	"bufio"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// Config is a KConfig file (kwinrc, kdeglobals…) read through its cascade:
// the system's copies in XDG_CONFIG_DIRS, then the user's in
// XDG_CONFIG_HOME, each overriding the previous one unless a key or group
// was marked immutable ([$i]).
type Config struct {
	groups map[string]map[string]string
}

// Get returns the value of key in group. A nested group, written
// [Outer][Inner] in the file, is named "Outer][Inner".
func (c *Config) Get(group, key string) (string, bool) {
	if c == nil {
		return "", false
	}
	v, ok := c.groups[group][key]
	return v, ok
}

// ReadConfig reads the KConfig file name (as "kwinrc") through its
// cascade. A missing file is an empty Config, not an error.
func ReadConfig(name string) *Config {
	c := &Config{groups: map[string]map[string]string{}}
	locked := map[string]bool{}
	paths := configPaths(name)
	// Lowest priority first: the last directory of XDG_CONFIG_DIRS.
	for i := len(paths) - 1; i >= 0; i-- {
		c.merge(paths[i], locked)
	}
	return c
}

// configPaths are the places of a config file, the user's first.
func configPaths(name string) []string {
	home := os.Getenv("XDG_CONFIG_HOME")
	if home == "" {
		if h, err := os.UserHomeDir(); err == nil {
			home = filepath.Join(h, ".config")
		}
	}
	dirs := os.Getenv("XDG_CONFIG_DIRS")
	if dirs == "" {
		dirs = "/etc/xdg"
	}
	var out []string
	if home != "" {
		out = append(out, filepath.Join(home, name))
	}
	for _, d := range filepath.SplitList(dirs) {
		if d != "" {
			out = append(out, filepath.Join(d, name))
		}
	}
	return out
}

// merge reads one file over c. locked holds the "group\x00key" pairs, and
// the "group\x00" groups, that an earlier file made immutable.
func (c *Config) merge(path string, locked map[string]bool) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()
	c.mergeReader(f, locked)
}

// mergeReader reads one file's content over c, as merge.
func (c *Config) mergeReader(f io.Reader, locked map[string]bool) {
	// Locks this file sets apply from the next file on.
	newLocks := map[string]bool{}
	defer func() {
		for k := range newLocks {
			locked[k] = true
		}
	}()
	group := "<default>"
	groupLocked := false
	s := bufio.NewScanner(f)
	s.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for s.Scan() {
		line := strings.TrimSpace(s.Text())
		if line == "" || line[0] == '#' {
			continue
		}
		if line[0] == '[' {
			if line == "[$i]" {
				// A file-wide lock: nothing after this file may change it.
				newLocks["\x00all"] = true
				continue
			}
			group, groupLocked = parseGroup(line)
			if groupLocked {
				newLocks[group+"\x00"] = true
			}
			continue
		}
		eq := strings.IndexByte(line, '=')
		if eq <= 0 {
			continue
		}
		key := strings.TrimSpace(line[:eq])
		value := strings.TrimSpace(line[eq+1:])
		key, opts := splitKeyOptions(key)
		if key == "" || strings.ContainsRune(key, '[') {
			// Localized values (Name[it]) are not needed here.
			continue
		}
		if locked["\x00all"] || locked[group+"\x00"] || locked[group+"\x00"+key] {
			continue
		}
		if strings.Contains(opts, "e") {
			value = os.ExpandEnv(value)
		}
		if c.groups[group] == nil {
			c.groups[group] = map[string]string{}
		}
		c.groups[group][key] = unescape(value)
		if strings.Contains(opts, "i") || groupLocked {
			newLocks[group+"\x00"+key] = true
		}
	}
}

// parseGroup reads a group header, [A][B][$i], into "A][B" and its lock.
func parseGroup(line string) (string, bool) {
	var parts []string
	lock := false
	for rest := line; strings.HasPrefix(rest, "["); {
		end := strings.IndexByte(rest, ']')
		if end < 0 {
			break
		}
		p := rest[1:end]
		rest = rest[end+1:]
		if p == "$i" {
			lock = true
			continue
		}
		parts = append(parts, p)
	}
	return strings.Join(parts, "]["), lock
}

// splitKeyOptions splits "Key[$ie]" into "Key" and "ie".
func splitKeyOptions(key string) (string, string) {
	i := strings.Index(key, "[$")
	if i < 0 || !strings.HasSuffix(key, "]") {
		return key, ""
	}
	return key[:i], key[i+2 : len(key)-1]
}

// unescape undoes KConfig's escapes: \s \t \n \r \\ and \xNN.
func unescape(v string) string {
	if !strings.Contains(v, `\`) {
		return v
	}
	var b strings.Builder
	for i := 0; i < len(v); i++ {
		if v[i] != '\\' || i+1 == len(v) {
			b.WriteByte(v[i])
			continue
		}
		i++
		switch v[i] {
		case 's':
			b.WriteByte(' ')
		case 't':
			b.WriteByte('\t')
		case 'n':
			b.WriteByte('\n')
		case 'r':
			b.WriteByte('\r')
		case 'x':
			if i+2 < len(v) {
				if n, ok := hexByte(v[i+1 : i+3]); ok {
					b.WriteByte(n)
					i += 2
					continue
				}
			}
			b.WriteString(`\x`)
		default:
			b.WriteByte(v[i])
		}
	}
	return b.String()
}

func hexByte(s string) (byte, bool) {
	var n byte
	for i := 0; i < 2; i++ {
		c := s[i]
		switch {
		case c >= '0' && c <= '9':
			n = n<<4 | (c - '0')
		case c >= 'a' && c <= 'f':
			n = n<<4 | (c - 'a' + 10)
		case c >= 'A' && c <= 'F':
			n = n<<4 | (c - 'A' + 10)
		default:
			return 0, false
		}
	}
	return n, true
}
