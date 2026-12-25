package kde

import (
	"os"
	"path/filepath"
	"strings"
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
	writeConfig(t, home, "kdeglobals", "[General]\nColorScheme=BreezeDark\n[KDE]\nwidgetStyle=Darkly\n[Colors:Selection]\nBackgroundNormal=61,174,233\n")
	s := Read()
	if !s.HasAccent || s.Accent != (RGB{61, 174, 233}) || s.ColorScheme != "BreezeDark" || s.WidgetStyle != "Darkly" {
		t.Errorf("from scheme: %+v", s)
	}
	writeConfig(t, home, "kdeglobals", "[General]\nAccentColor=#EBB5ED\n[Colors:Selection]\nBackgroundNormal=61,174,233\n")
	if s := Read(); s.Accent != (RGB{0xEB, 0xB5, 0xED}) {
		t.Errorf("AccentColor: %+v", s.Accent)
	}
}

func TestLookupIcon(t *testing.T) {
	data := t.TempDir()
	t.Setenv("XDG_DATA_HOME", data)
	t.Setenv("XDG_DATA_DIRS", t.TempDir())
	write := func(rel, body string) {
		p := filepath.Join(data, "icons", rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("test-child/index.theme", "[Icon Theme]\nInherits=test-parent\nDirectories=16,scalable\n\n[16]\nSize=16\nType=Fixed\n\n[scalable]\nSize=48\nMinSize=8\nMaxSize=256\nType=Scalable\n")
	write("test-child/scalable/window-close.svg", "<svg/>")
	write("test-child/16/window-minimize.png", "png")
	write("test-parent/index.theme", "[Icon Theme]\nDirectories=actions\n\n[actions]\nSize=16\nType=Fixed\n")
	write("test-parent/actions/window-close-symbolic.svg", "<svg/>")
	write("test-parent/actions/window-minimize-symbolic.svg", "<svg/>")

	close := LookupIcon("test-child", []string{"window-close-symbolic", "window-close"}, 16, 1)
	if !strings.HasSuffix(close, "test-child/scalable/window-close.svg") {
		t.Errorf("close: %q, want the child's own icon over the parent's symbolic one", close)
	}
	min := LookupIcon("test-child", []string{"window-minimize-symbolic", "window-minimize"}, 16, 1)
	if !strings.HasSuffix(min, "test-parent/actions/window-minimize-symbolic.svg") {
		t.Errorf("minimize: %q, want the parent's SVG (the child's is a PNG)", min)
	}
	if p := LookupIcon("test-child", []string{"window-pin"}, 16, 1); p != "" {
		t.Errorf("pin: %q, want none", p)
	}
}

func TestRecolorThemeIcons(t *testing.T) {
	home, _ := setup(t)
	if !Read().RecolorThemeIcons {
		t.Error("without MyGOterial: theme icons not recolored")
	}
	writeConfig(t, home, "kwinrc", "[org.kde.kdecoration2]\nlibrary=mygoterialdecoration\n")
	if Read().RecolorThemeIcons {
		t.Error("MyGOterial without the option: want the theme's own colors, its default")
	}
	writeConfig(t, home, "kdecoration_mygoterialrc", "[Windeco]\nButtonIconStyle=IconStyleSystemTheme\nForceColorizeSystemIcons=true\n")
	if !Read().RecolorThemeIcons {
		t.Error("MyGOterial's option is on: theme icons not recolored")
	}
	writeConfig(t, home, "kwinrc", "[org.kde.kdecoration2]\nlibrary=org.kde.breeze\n")
	if !Read().RecolorThemeIcons {
		t.Error("another decoration: theme icons not recolored")
	}
}

func TestPrefs(t *testing.T) {
	home, sys := setup(t)
	writeConfig(t, home, "kwinrc", "[org.kde.kdecoration2]\nButtonsOnLeft=M\nButtonsOnRight=FIAX\n")
	if p := Read().Prefs("app"); p.Layout != nil || p.Hidden != nil || p.Scale != "" || p.NoGlobalMenu {
		t.Errorf("no chiyukiappsrc: %+v", p)
	}
	writeConfig(t, sys, "chiyukiappsrc", "[General]\nScale=xl\n")
	writeConfig(t, home, "chiyukiappsrc", "[General]\nStyle=Breeze\nScale=L\nIcons=chiyuki\nThemeColors=bogus\n"+
		"ButtonsOnRight=IAX\nHiddenButtons=FS\nGlobalMenu=false\n\n"+
		"[App][org.example.kirigo]\nStyle=darkly\nHiddenButtons=\nGlobalMenu=true\nIcons=theme\n")
	s := Read()
	p := s.Prefs("other")
	if p.Style != "breeze" || p.Scale != "l" || p.Icons != "chiyuki" || p.ThemeColors != "" || !p.NoGlobalMenu {
		t.Errorf("general: %+v", p)
	}
	if p.Layout == nil || p.Layout.String() != "M|IAX" {
		t.Errorf("layout %v, want M|IAX (left from KWin)", p.Layout)
	}
	if !p.Hides(KeepAbove) || !p.Hides(OnAllDesktops) || p.Hides(Close) {
		t.Errorf("hidden %v", p.Hidden)
	}
	if ids := s.PrefsApps(); len(ids) != 1 || ids[0] != "org.example.kirigo" {
		t.Errorf("apps %v", ids)
	}
	a := s.Prefs("org.example.kirigo")
	if a.Hides(KeepAbove) || a.Hidden == nil || a.NoGlobalMenu || a.Icons != "theme" || a.Scale != "l" || a.Style != "darkly" {
		t.Errorf("app over general: %+v", a)
	}
	t.Setenv("XDG_CURRENT_DESKTOP", "GNOME")
	if p := Read().Prefs("other"); p.Scale != "l" || p.Layout.String() != "|IAX" {
		t.Errorf("outside Plasma: %+v %v", p, p.Layout)
	}
}

func TestDarkly(t *testing.T) {
	home, _ := setup(t)
	if d := Read().Darkly; d != DarklyDefaults {
		t.Errorf("no darklyrc: %+v", d)
	}
	writeConfig(t, home, "darklyrc", "[Common]\nCornerRadius=8\n[Style]\nDolphinViewOpacity=60\nMenuOpacity=80\nDolphinSidebarOpacity=300\n")
	want := Darkly{CornerRadius: 8, SidebarOpacity: 100, ViewOpacity: 60, ToolBarOpacity: 100, MenuOpacity: 80}
	if d := Read().Darkly; d != want {
		t.Errorf("darklyrc: %+v, want %+v", d, want)
	}
}

func TestBreezeNG(t *testing.T) {
	home, _ := setup(t)
	if n := Read().BreezeNG; n != BreezeNGDefaults {
		t.Errorf("no breezengrc: %+v", n)
	}
	writeConfig(t, home, "breezengrc", "[Common]\nVariant=Aurora\nAuroraAccentRight=true\nAuroraBodyOpacity=55\n"+
		"AuroraSidebarOpacity=-1\nAuroraLights=300\nAuroraFullSelection=true\nWindowOpacity=80\n")
	want := BreezeNGDefaults
	want.Variant, want.AccentRight, want.BodyOpacity, want.FullSelection = "aurora", true, 55, true
	if n := Read().BreezeNG; n != want {
		t.Errorf("breezengrc: %+v, want %+v", n, want)
	}
}
