package kde

import (
	"os"
	"path/filepath"
	"testing"
)

func writeConfig(t *testing.T, dir, name, body string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func setup(t *testing.T) (home, sys string) {
	t.Helper()
	root := t.TempDir()
	home, sys = filepath.Join(root, "home"), filepath.Join(root, "sys")
	t.Setenv("XDG_CONFIG_HOME", home)
	t.Setenv("XDG_CONFIG_DIRS", sys)
	t.Setenv("XDG_CURRENT_DESKTOP", "KDE")
	return home, sys
}

func TestCascadeAndLocks(t *testing.T) {
	home, sys := setup(t)
	writeConfig(t, sys, "kwinrc", "[A]\nx=sys\ny[$i]=locked\n\n[B][$i]\nz=sys\n")
	writeConfig(t, home, "kwinrc", "[A]\nx=user\ny=user\nName[it]=nome\n[B]\nz=user\n[C][D]\nw=a\\sb\\x41\n")
	c := ReadConfig("kwinrc")
	for _, tc := range []struct{ g, k, want string }{
		{"A", "x", "user"}, {"A", "y", "locked"}, {"B", "z", "sys"}, {"C][D", "w", "a bA"},
	} {
		if got, _ := c.Get(tc.g, tc.k); got != tc.want {
			t.Errorf("%s/%s = %q, want %q", tc.g, tc.k, got, tc.want)
		}
	}
	if _, ok := c.Get("A", "Name"); ok {
		t.Error("localized key read as plain")
	}
}

func TestLayout(t *testing.T) {
	home, _ := setup(t)
	if got := Read().Layout.String(); got != ChiyukiLayout.String() {
		t.Errorf("no kwinrc: %s", got)
	}
	writeConfig(t, home, "kwinrc", "[org.kde.kdecoration2]\nButtonsOnLeft=M_N\nButtonsOnRight=_FIAX?\n")
	if got := Read().Layout.String(); got != "M_N|_FIAX" {
		t.Errorf("layout %s", got)
	}
	writeConfig(t, home, "kwinrc", "[org.kde.kdecoration2]\nButtonsOnLeft=\n")
	if got := Read().Layout.String(); got != "|HIAX" {
		t.Errorf("only left written: %s", got)
	}
	t.Setenv("XDG_CURRENT_DESKTOP", "GNOME")
	if got := Read().Layout.String(); got != ChiyukiLayout.String() {
		t.Errorf("outside Plasma: %s", got)
	}
}

func TestFilter(t *testing.T) {
	l := Layout{Left: ParseButtons("M_N"), Right: ParseButtons("_F_LIAX_")}
	got := l.Filter(func(b Button) bool { return b != AppMenu && b != Shade }).String()
	if got != "M|F_IAX" {
		t.Errorf("filter %s", got)
	}
}

func TestAccent(t *testing.T) {
	home, _ := setup(t)
	writeConfig(t, home, "kdeglobals", "[General]\nColorScheme=BreezeDark\n[Colors:Selection]\nBackgroundNormal=61,174,233\n")
	s := Read()
	if !s.HasAccent || s.Accent != (RGB{61, 174, 233}) || s.ColorScheme != "BreezeDark" {
		t.Errorf("from scheme: %+v", s)
	}
	writeConfig(t, home, "kdeglobals", "[General]\nAccentColor=#EBB5ED\n[Colors:Selection]\nBackgroundNormal=61,174,233\n")
	if s := Read(); s.Accent != (RGB{0xEB, 0xB5, 0xED}) {
		t.Errorf("AccentColor: %+v", s.Accent)
	}
}
