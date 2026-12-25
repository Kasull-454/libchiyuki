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

func TestDummyWritesNothing(t *testing.T) {
	text := "[General]\nScale=m\n"
	setup(t, text)
	s := newCfg()
	tt := ui.NewTester(s.app.View, 1100, 640)
	tt.Frame()
	texts := strings.Join(tt.Texts(), "|")
	for _, want := range []string{"Tutte le app", "Aggiungi app…", "Stile", "Grandezza dei pulsanti", "Menu globale"} {
		if !strings.Contains(texts, want) {
			t.Errorf("no %q in %s", want, texts)
		}
	}
	s.st.set(general, keyNamed("Scale"), nil)
	tt.Frame()
	if !s.dirty() {
		t.Error("a change is not dirty")
	}
	b, _ := os.ReadFile(filepath.Join(os.Getenv("XDG_CONFIG_HOME"), prefsFile))
	if string(b) != text {
		t.Errorf("the dummy wrote the file: %q", b)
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
	f, err := os.Create(filepath.Join(out, "kirigo-cfg.png"))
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
