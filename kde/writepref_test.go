package kde

import (
	"os"
	"path/filepath"
	"testing"
)

// prefsHome gives the test its own config folder, and the path of the
// user's chiyukiappsrc in it.
func prefsHome(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", home)
	t.Setenv("XDG_CONFIG_DIRS", filepath.Join(home, "none"))
	t.Setenv("XDG_CURRENT_DESKTOP", "GNOME")
	return filepath.Join(home, PrefsFile)
}

func readText(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestWritePrefMissingFile(t *testing.T) {
	path := prefsHome(t)
	if err := WritePref("General", "Transparency", "opaque"); err != nil {
		t.Fatal(err)
	}
	if got := readText(t, path); got != "[General]\nTransparency=opaque\n" {
		t.Errorf("new file:\n%q", got)
	}
	if s := Current(); s.Prefs("").Transparency != "opaque" || s.Transparency != TransparencyOpaque {
		t.Errorf("not read at once: %+v", s.Prefs(""))
	}
	// Removing what is not there writes nothing, and makes no file.
	path2 := prefsHome(t)
	if err := WritePref("General", "Scale", ""); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path2); !os.IsNotExist(err) {
		t.Error("a file made to remove a key")
	}
}

func TestWritePrefKeepsTheRest(t *testing.T) {
	path := prefsHome(t)
	orig := "# le scelte delle app Chiyuki\n[General]\nStyle=darkly\n# la grandezza\nScale=l\n\n[App][org.example.a]\nIcons=theme\n\n[Altro]\nChiave=valore\n"
	os.WriteFile(path, []byte(orig), 0o600)

	steps := []struct {
		group, key, value, want string
	}{
		{"General", "Scale", "xl", // changed in place
			"# le scelte delle app Chiyuki\n[General]\nStyle=darkly\n# la grandezza\nScale=xl\n\n[App][org.example.a]\nIcons=theme\n\n[Altro]\nChiave=valore\n"},
		{"App][org.example.a", "Transparency", "opaque", // added to the nested group, after its last key
			"# le scelte delle app Chiyuki\n[General]\nStyle=darkly\n# la grandezza\nScale=xl\n\n[App][org.example.a]\nIcons=theme\nTransparency=opaque\n\n[Altro]\nChiave=valore\n"},
		{"General", "Style", "", // removed
			"# le scelte delle app Chiyuki\n[General]\n# la grandezza\nScale=xl\n\n[App][org.example.a]\nIcons=theme\nTransparency=opaque\n\n[Altro]\nChiave=valore\n"},
		{"App][org.example.b", "Transparency", "system", // a new group, at the end
			"# le scelte delle app Chiyuki\n[General]\n# la grandezza\nScale=xl\n\n[App][org.example.a]\nIcons=theme\nTransparency=opaque\n\n[Altro]\nChiave=valore\n\n[App][org.example.b]\nTransparency=system\n"},
	}
	for _, st := range steps {
		if err := WritePref(st.group, st.key, st.value); err != nil {
			t.Fatal(err)
		}
		if got := readText(t, path); got != st.want {
			t.Errorf("%s %s=%q:\ngot\n%s\nwant\n%s", st.group, st.key, st.value, got, st.want)
		}
	}
	if fi, _ := os.Stat(path); fi.Mode().Perm() != 0o600 {
		t.Errorf("mode %v, want the file's own 0600", fi.Mode().Perm())
	}
	if p := Current().Prefs("org.example.a"); p.Transparency != "opaque" || p.Icons != "theme" || p.Scale != "xl" {
		t.Errorf("read back: %+v", p)
	}
	// No temporary file is left beside it.
	entries, _ := os.ReadDir(filepath.Dir(path))
	if len(entries) != 1 {
		t.Errorf("files beside chiyukiappsrc: %v", entries)
	}
}

func TestWritePrefRejectsBadNames(t *testing.T) {
	prefsHome(t)
	for _, bad := range [][2]string{{"", "K"}, {"General", ""}, {"[General]", "K"}, {"General", "K=1"}, {"General", "K\nX"}} {
		if err := WritePref(bad[0], bad[1], "v"); err == nil {
			t.Errorf("WritePref(%q, %q) accepted", bad[0], bad[1])
		}
	}
}

func TestEscapedValueReadsBack(t *testing.T) {
	path := prefsHome(t)
	if err := WritePref("General", "ColorScheme", ` /path\with tab	and`); err != nil {
		t.Fatal(err)
	}
	if v, _ := ReadConfig(PrefsFile).Get("General", "ColorScheme"); v != ` /path\with tab	and` {
		t.Errorf("read back %q from %q", v, readText(t, path))
	}
}
