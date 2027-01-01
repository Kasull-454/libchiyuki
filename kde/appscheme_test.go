package kde_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/Kasull-454/libchiyuki/kde"
	"github.com/Kasull-454/libchiyuki/plasma"
)

// isolate gives the test empty config and data folders, outside Plasma.
func isolate(t *testing.T) (config, data string) {
	t.Helper()
	config, data = t.TempDir(), t.TempDir()
	t.Setenv("XDG_CURRENT_DESKTOP", "GNOME")
	t.Setenv("XDG_CONFIG_HOME", config)
	t.Setenv("XDG_CONFIG_DIRS", filepath.Join(config, "none"))
	t.Setenv("XDG_DATA_HOME", data)
	t.Setenv("XDG_DATA_DIRS", filepath.Join(data, "none"))
	kde.SetScheme(nil)
	kde.SetAppID("")
	t.Cleanup(func() { kde.SetScheme(nil); kde.SetAppID("") })
	return config, data
}

func rgb(c kde.RGB) ui.Color { return ui.RGB(c.R, c.G, c.B) }

func TestSetSchemeOverPlasma(t *testing.T) {
	isolate(t)
	before := plasma.Current()
	nord, ok := kde.SchemeByID("nord")
	if !ok {
		t.Fatal("no nord")
	}
	kde.SetScheme(&nord)
	s := kde.Current() // at once: SetScheme renews the cache
	if s.Scheme != nord || s.SchemeFrom != kde.FromApp || s.ColorScheme != "Nord" || !s.HasAccent || s.Accent != nord.Selection {
		t.Fatalf("after SetScheme: %+v", s)
	}
	if p := plasma.Current(); p.Window != rgb(nord.Window) || p.Accent != rgb(nord.Selection) {
		t.Errorf("plasma.Current did not follow: window %v accent %v", p.Window, p.Accent)
	}
	if a, ok := plasma.Accent(); !ok || a != rgb(nord.Selection) {
		t.Errorf("plasma.Accent %v %v", a, ok)
	}
	kde.SetScheme(nil)
	if p := plasma.Current(); p != before || kde.Current().SchemeFrom != kde.FromPlasma {
		t.Error("SetScheme(nil) did not go back to Plasma's scheme")
	}
}

func TestChiyukiappsrcChoosesScheme(t *testing.T) {
	config, data := isolate(t)
	write := func(body string) {
		if err := os.WriteFile(filepath.Join(config, kde.PrefsFile), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		kde.Refresh()
	}
	write("[General]\nColorScheme=nord\n\n[App][org.example.dark]\nColorScheme=dracula\n\n[App][org.example.plasma]\nColorScheme=plasma\n")
	nord, _ := kde.SchemeByID("nord")
	dracula, _ := kde.SchemeByID("dracula")
	if s := kde.Current(); s.Scheme != nord || s.SchemeFrom != kde.FromPrefs {
		t.Errorf("[General]: %s from %s", s.ColorScheme, s.SchemeFrom)
	}
	kde.SetAppID("org.example.dark")
	if s := kde.Current(); s.Scheme != dracula {
		t.Errorf("[App] group: %s", s.ColorScheme)
	}
	kde.SetAppID("org.example.plasma")
	if s := kde.Current(); s.SchemeFrom != kde.FromPlasma {
		t.Errorf("plasma in the app's group: %s from %s", s.ColorScheme, s.SchemeFrom)
	}
	// The app's own choice wins over the user's for every app.
	kde.SetAppID("org.example.dark")
	gruvbox, _ := kde.SchemeByID("gruvbox-dark")
	kde.SetScheme(&gruvbox)
	if s := kde.Current(); s.Scheme != gruvbox {
		t.Errorf("SetScheme under chiyukiappsrc: %s", s.ColorScheme)
	}
	kde.SetScheme(nil)

	// An installed KDE scheme, by its file name.
	dir := filepath.Join(data, "color-schemes")
	os.MkdirAll(dir, 0o755)
	sample, err := os.ReadFile(filepath.Join("testdata", "BreezeDark.colors"))
	if err != nil {
		t.Fatal(err)
	}
	os.WriteFile(filepath.Join(dir, "MyDark.colors"), sample, 0o644)
	write("[General]\nColorScheme=MyDark\n")
	if s := kde.Current(); s.Scheme.Window != (kde.RGB{32, 35, 38}) || s.ColorScheme != "Breeze Dark" {
		t.Errorf("installed scheme: %+v", s.Scheme)
	}
	if got := kde.InstalledSchemes(); len(got) != 1 || got[0].ID != "MyDark" {
		t.Errorf("InstalledSchemes: %+v", got)
	}
}

func TestReadySchemesRead(t *testing.T) {
	ids := map[string]bool{}
	for _, n := range kde.Schemes() {
		if ids[n.ID] {
			t.Errorf("%s twice", n.ID)
		}
		ids[n.ID] = true
		s := n.Scheme
		check := func(what string, fg, bg kde.RGB, want float64) {
			if c := kde.Contrast(fg, bg); c < want {
				t.Errorf("%s: %s contrast %.2f, want %.1f", n.ID, what, c, want)
			}
		}
		check("window text", s.WindowText, s.Window, 4.5)
		check("view text", s.ViewText, s.View, 4.5)
		check("header text", s.HeaderText, s.Header, 4.5)
		check("button text", s.ButtonText, s.Button, 4.5)
		check("inactive text", s.InactiveText, s.Window, 3)
		if n.ID == "breeze" || n.ID == "breeze-dark" {
			continue // KDE's own values, white on Breeze's blue
		}
		check("text on the accent", s.SelectionText, s.Selection, 4.5)
		for what, c := range map[string]kde.RGB{"negative": s.Negative, "positive": s.Positive, "neutral": s.Neutral, "link": s.Link} {
			check(what, c, s.View, 3)
		}
	}
	for _, id := range []string{"breeze", "breeze-dark", "nord", "nord-light", "gruvbox-dark", "gruvbox-light", "rose-pine", "rose-pine-moon", "rose-pine-dawn", "catppuccin-mocha", "catppuccin-latte", "dracula", "tokyonight", "solarized-dark", "solarized-light", "one-half-dark", "one-half-light"} {
		if !ids[id] {
			t.Errorf("no scheme %s", id)
		}
	}
	if s, _ := kde.SchemeByID("breeze-dark"); s != kde.BreezeDark {
		t.Error("breeze-dark is not KDE's Breeze Dark")
	}
}

func TestParseScheme(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("testdata", "BreezeDark.colors"))
	if err != nil {
		t.Fatal(err)
	}
	s, err := kde.ParseScheme(data)
	if err != nil {
		t.Fatal(err)
	}
	want := kde.BreezeDark
	if s != want {
		t.Errorf("parsed\n%+v\nwant\n%+v", s, want)
	}
	if _, err := kde.ParseScheme([]byte("[General]\nName=Nothing\n")); err == nil {
		t.Error("a file without Colors groups parsed")
	}
}

func TestSetSchemeFromGoroutines(t *testing.T) {
	isolate(t)
	schemes := kde.Schemes()
	done := make(chan struct{})
	for i := range 4 {
		go func() {
			defer func() { done <- struct{}{} }()
			for j := range 50 {
				s := schemes[(i+j)%len(schemes)].Scheme
				kde.SetScheme(&s)
				_ = kde.Current().Scheme
			}
		}()
	}
	for range 4 {
		<-done
	}
}

func TestTransparencyPrecedence(t *testing.T) {
	config, _ := isolate(t)
	kde.SetTransparency(kde.TransparencyUnset)
	t.Cleanup(func() { kde.SetTransparency(kde.TransparencyUnset) })
	write := func(body string) {
		if err := os.WriteFile(filepath.Join(config, kde.PrefsFile), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		kde.Refresh()
	}
	is := func(what string, want kde.Transparency, from string) {
		t.Helper()
		if s := kde.Current(); s.Transparency != want || s.TransparencyFrom != from {
			t.Errorf("%s: %v from %s, want %v from %s", what, s.Transparency, s.TransparencyFrom, want, from)
		}
	}
	is("nothing chosen", kde.TransparencySystem, kde.FromSystem)
	write("[General]\nTransparency=opaque\n\n[App][org.example.glass]\nTransparency=system\n")
	is("[General]", kde.TransparencyOpaque, kde.FromPrefs)
	kde.SetAppID("org.example.glass")
	is("[App][id] over [General]", kde.TransparencySystem, kde.FromPrefs)
	kde.SetTransparency(kde.TransparencyOpaque)
	is("the app's over the user's", kde.TransparencyOpaque, kde.FromApp)
	kde.SetTransparency(kde.TransparencyUnset)
	is("unset: the user's again", kde.TransparencySystem, kde.FromPrefs)
	write("[General]\nTransparency=glassy\n")
	is("a value it does not know", kde.TransparencySystem, kde.FromSystem)
	if p := kde.Current().Prefs("x"); p.Transparency != "" {
		t.Errorf("unknown value kept: %q", p.Transparency)
	}
	if tr, ok := kde.ParseTransparency("Opaque"); !ok || tr != kde.TransparencyOpaque || tr.String() != "opaque" {
		t.Errorf("ParseTransparency: %v %v", tr, ok)
	}
}

func TestSchemeBreezeAuto(t *testing.T) {
	config := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", config)
	t.Setenv("XDG_CONFIG_DIRS", t.TempDir())
	t.Setenv("XDG_CURRENT_DESKTOP", "KDE")
	write := func(name, data string) {
		if err := os.WriteFile(filepath.Join(config, name), []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write(kde.PrefsFile, "[General]\nColorScheme=breeze-auto\n")
	dark, _ := os.ReadFile("testdata/BreezeDark.colors")
	write("kdeglobals", string(dark))
	kde.Refresh()
	if s := kde.Current(); s.Scheme.Name != "Breeze Dark" || s.SchemeFrom != kde.FromPrefs {
		t.Errorf("dark system: %q from %s, want Breeze Dark", s.Scheme.Name, s.SchemeFrom)
	}
	write("kdeglobals", "[General]\nColorScheme=BreezeLight\n")
	kde.Refresh()
	if s := kde.Current(); s.Scheme.Name != "Breeze" {
		t.Errorf("light system: %q, want Breeze", s.Scheme.Name)
	}
	t.Setenv("XDG_CURRENT_DESKTOP", "GNOME")
	kde.Refresh()
	if s := kde.Current(); s.Scheme.Name != "Breeze" {
		t.Errorf("outside Plasma: %q, want Breeze (light)", s.Scheme.Name)
	}
}
