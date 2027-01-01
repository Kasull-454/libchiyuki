package main

import (
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/Kasull-454/libchiyuki/kde"
)

// setup gives the test its own config with chiyukiappsrc text.
func setup(t *testing.T, text string) {
	home := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", home)
	t.Setenv("XDG_CONFIG_DIRS", t.TempDir())
	t.Setenv("XDG_CURRENT_DESKTOP", "GNOME")
	if err := os.WriteFile(filepath.Join(home, prefsFile), []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	kde.Refresh()
}

func TestModel(t *testing.T) {
	setup(t, "# un commento\n[General]\nStyle=Darkly\nScale=l\n\n[App][org.example.a]\nHiddenButtons=\nIcons=theme\n")
	s := load()
	if len(s.apps) != 1 || s.apps[0] != "org.example.a" {
		t.Fatalf("apps %v", s.apps)
	}
	a := appGroup("org.example.a")
	style := keyNamed("Style")
	if v, from, ok := s.inherited(a, style); !ok || v != "darkly" || from != "Tutte le app" {
		t.Errorf("app's style inherited %q from %q (%v)", v, from, ok)
	}
	if v := s.get(a, keyNamed("HiddenButtons")); v == nil || *v != "" {
		t.Errorf("HiddenButtons= is set and empty, got %v", v)
	}
	if _, _, ok := s.inherited(general, style); ok {
		t.Error("[General] inherits from KDE only")
	}
	breeze := "breeze"
	s.set(a, style, &breeze)
	s.set(general, keyNamed("Scale"), nil)
	want := "[General]\nStyle=darkly\n\n[App][org.example.a]\nStyle=breeze\nIcons=theme\nHiddenButtons=\n"
	if got := s.ini(); got != want {
		t.Errorf("ini:\n%s\nwant:\n%s", got, want)
	}
	if !validLetters("_FIAX") || validLetters("FIQ") {
		t.Error("button letters")
	}
}

func TestMemoryKeysWriteNothing(t *testing.T) {
	text := "[General]\nButtonsOnLeft=X\n"
	setup(t, text)
	s := newCfg()
	tt := ui.NewTester(s.app.View, 1100, 640)
	tt.Frame()
	texts := strings.Join(tt.Texts(), "|")
	for _, want := range []string{"Tutte le app", "Aggiungi app…", "Stile", "Trasparenza", "In uso qui: Di sistema, dal sistema.", "Grandezza dei pulsanti", "Menu globale"} {
		if !strings.Contains(texts, want) {
			t.Errorf("no %q in %s", want, texts)
		}
	}
	s.change(general, keyNamed("ButtonsOnLeft"), nil)
	tt.Frame()
	if !s.dirty() {
		t.Error("a change is not dirty")
	}
	b, _ := os.ReadFile(filepath.Join(os.Getenv("XDG_CONFIG_HOME"), prefsFile))
	if string(b) != text {
		t.Errorf("a key kept in memory wrote the file: %q", b)
	}
}

// TestTransparencyWrites: the Transparency goes to the file at once, its
// line alone, and holds for the app at the next frame.
func TestTransparencyWrites(t *testing.T) {
	text := "# scelte\n[General]\nScale=m\n\n[App][org.example.a]\nIcons=theme\n"
	setup(t, text)
	s := newCfg()
	tt := ui.NewTester(s.app.View, 1100, 640)
	tt.Frame()
	opaque := "opaque"
	s.change(general, keyNamed("Transparency"), &opaque)
	system := "system"
	s.change(appGroup("org.example.a"), keyNamed("Transparency"), &system)
	tt.Frame()
	path := filepath.Join(os.Getenv("XDG_CONFIG_HOME"), prefsFile)
	b, _ := os.ReadFile(path)
	want := "# scelte\n[General]\nScale=m\nTransparency=opaque\n\n[App][org.example.a]\nIcons=theme\nTransparency=system\n"
	if string(b) != want {
		t.Errorf("file:\n%s\nwant:\n%s", b, want)
	}
	if s.dirty() {
		t.Error("a key that wrote is still a change to save")
	}
	if !strings.Contains(strings.Join(tt.Texts(), "|"), "In uso qui: Opaca, dalle preferenze.") {
		t.Errorf("the choice in use is not shown: %v", tt.Texts())
	}
	s.change(general, keyNamed("Transparency"), nil) // Eredita: the key goes
	b, _ = os.ReadFile(path)
	if strings.Contains(string(b), "[General]\nScale=m\nTransparency") {
		t.Errorf("not removed: %q", b)
	}
}

// TestSnapshots writes the dummy, its group page with the preview and the
// file beside it, to $SNAP_OUT.
func TestSnapshots(t *testing.T) {
	out := os.Getenv("SNAP_OUT")
	if out == "" {
		t.Skip("SNAP_OUT not set")
	}
	setup(t, "[General]\nStyle=darkly\nButtonsOnRight=FIAX\nHiddenButtons=F\n\n[App][stratotanker]\nScale=l\n")
	s := newCfg()
	for _, act := range s.app.Pages.Top().Actions {
		if act.Text == "Anteprima" {
			act.Do() // before the tester, as kirigo's snapshots push their pages
		}
	}
	tt := ui.NewTester(s.app.View, 1400, 680)
	tt.Frame()
	tt.Frame()
	f, err := os.Create(filepath.Join(out, "chiyuki-makeup.png"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	png.Encode(f, tt.Image())
}

func TestPreviewOpens(t *testing.T) {
	setup(t, "[General]\nStyle=darkly\n")
	s := newCfg()
	tt := ui.NewTester(s.app.View, 1400, 680)
	tt.Frame()
	if err := tt.Click("Anteprima"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if d := s.app.Pages.Depth(); d != 2 {
		t.Fatalf("depth %d after Anteprima, want 2", d)
	}
	if !strings.Contains(strings.Join(tt.Texts(), "|"), "Anteprima: Tutte le app") {
		t.Errorf("no preview: %v", tt.Texts())
	}
}

// TestAddFindsMenuApps: "Aggiungi app" lists the menu's Chiyuki apps,
// searches the others, and adds one with a click.
func TestAddFindsMenuApps(t *testing.T) {
	setup(t, "[App][org.example.old]\nIcons=theme\n")
	data := t.TempDir()
	t.Setenv("XDG_DATA_HOME", data)
	t.Setenv("XDG_DATA_DIRS", t.TempDir())
	apps := filepath.Join(data, "applications")
	os.MkdirAll(apps, 0o755)
	write := func(name, text string) {
		if err := os.WriteFile(filepath.Join(apps, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("fatturas-actor.desktop", "[Desktop Entry]\nType=Application\nName=Fattura's Actor\nExec=/opt/chiyuki/fatturas\n")
	write("org.example.old.desktop", "[Desktop Entry]\nType=Application\nName=Vecchia\nExec=/opt/chiyuki/old\n")
	write("browser.desktop", "[Desktop Entry]\nType=Application\nName=Browser\nExec=env A=1 /usr/bin/browser %U\n[Desktop Action new]\nName=Nuova finestra\n")
	write("hidden.desktop", "[Desktop Entry]\nType=Application\nName=Nascosta\nNoDisplay=true\nExec=/opt/chiyuki/hidden\n")
	s := newCfg()
	s.readBuild = func(path string) bool { return strings.HasPrefix(path, "/opt/chiyuki/") }
	s.show("")
	tt := ui.NewTester(s.app.View, 1100, 800)
	tt.Frame()
	texts := strings.Join(tt.Texts(), "|")
	if !strings.Contains(texts, "Fattura's Actor") || !strings.Contains(texts, "fatturas-actor") {
		t.Errorf("the menu's Chiyuki app is not found: %s", texts)
	}
	for _, not := range []string{"Vecchia", "Nascosta", "Browser"} {
		if strings.Contains(texts, not) {
			t.Errorf("%q listed: added already, hidden, or not Chiyuki: %s", not, texts)
		}
	}
	// The search finds the other apps of the menu.
	if err := tt.Click("Cerca un'app del menu"); err != nil {
		t.Fatal(err)
	}
	tt.Type("bro")
	tt.Frame()
	if !tt.HasText("Browser") {
		t.Errorf("the search did not find Browser: %v", tt.Texts())
	}
	// A click on its Aggiungi adds the found app, and shows its group.
	if err := tt.Click("Aggiungi"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if s.group != appGroup("fatturas-actor") {
		t.Errorf("after Aggiungi the page is %q, want fatturas-actor's", s.group)
	}
}
