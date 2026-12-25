package kirigo

import (
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/Kasull-454/libchiyuki/kde"
)

func testApp() *App {
	a := &App{Title: "Prova"}
	home := &Page{Title: "Elenco", Content: func(c *ui.Context, pc *PageContext) {
		InlineMessage(c, pc, Information, "Un messaggio")
		Card(c, pc, func() { Heading(c, pc, "Una scheda", 3) })
	}}
	a.Pages.Push(home)
	a.Pages.Push(&Page{Title: "Dettaglio", Content: func(c *ui.Context, pc *PageContext) {
		FormLayout(c, pc, func(f *Form) {
			f.Section("Sezione")
			f.Row("Campo", func() { ui.Text(c, "valore") })
		})
	}})
	a.Drawer = []Action{{Text: "Elenco", Icon: "go-home", Checked: true}, {Text: "Altro", Icon: "configure"}}
	return a
}

func TestRowAdapts(t *testing.T) {
	t.Setenv("XDG_CURRENT_DESKTOP", "GNOME")
	a := testApp()
	wide := ui.NewTester(a.View, 1100, 600)
	wide.Frame()
	texts := wide.Texts()
	if !contains(texts, "Elenco") || !contains(texts, "Dettaglio") || !contains(texts, "Altro") {
		t.Errorf("wide window: want drawer and both pages, got %v", texts)
	}
	narrow := ui.NewTester(a.View, 420, 600)
	narrow.Frame()
	if err := narrow.Click("Indietro"); err != nil {
		t.Fatalf("narrow window has no back button: %v (texts %v)", err, narrow.Texts())
	}
	narrow.Frame()
	if a.Pages.Depth() != 1 {
		t.Errorf("depth %d after back, want 1", a.Pages.Depth())
	}
	if err := narrow.Click("Menu"); err != nil {
		t.Fatalf("narrow window has no drawer button: %v", err)
	}
	narrow.Frame()
	if !a.drawerOpen {
		t.Error("drawer did not open")
	}
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

// TestSnapshots writes the app wide and narrow, in each style, to $SNAP_OUT.
func TestSnapshots(t *testing.T) {
	out := os.Getenv("SNAP_OUT")
	if out == "" {
		t.Skip("SNAP_OUT not set")
	}
	for _, st := range []Style{Breeze, Darkly(kde.DarklyDefaults)} {
		for name, w := range map[string]int{"wide": 1100, "narrow": 420} {
			a := testApp()
			a.Style = &st
			tt := ui.NewTester(a.View, w, 520)
			tt.Frame()
			tt.Frame()
			f, err := os.Create(filepath.Join(out, "kirigo-"+st.Name+"-"+name+".png"))
			if err != nil {
				t.Fatal(err)
			}
			png.Encode(f, tt.Image())
			f.Close()
		}
	}
}

func TestStyleFor(t *testing.T) {
	home := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", home)
	t.Setenv("XDG_CONFIG_DIRS", t.TempDir())
	t.Setenv("XDG_CURRENT_DESKTOP", "KDE")
	write := func(name, text string) {
		if err := os.WriteFile(filepath.Join(home, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("kdeglobals", "[KDE]\nwidgetStyle=Darkly\n")
	write("darklyrc", "[Common]\nCornerRadius=8\n[Style]\nDolphinViewOpacity=60\n")
	st := StyleFor(kde.Read(), "app")
	if st.Name != "darkly" || st.FrameRadius != 8 || st.ButtonRadius != 6 || st.ViewOpacity != 0.6 || !st.Translucent() {
		t.Errorf("Plasma's Darkly: %+v", st)
	}
	write("chiyukiappsrc", "[General]\nStyle=breeze\n")
	if st := StyleFor(kde.Read(), "app"); st.Name != "breeze" || st.Translucent() {
		t.Errorf("chiyukiappsrc's Breeze over Plasma's Darkly: %+v", st)
	}
	write("kdeglobals", "[KDE]\nwidgetStyle=Oxygen\n")
	write("chiyukiappsrc", "[General]\nStyle=nonesuch\n")
	if st := StyleFor(kde.Read(), "app"); st.Name != "breeze" {
		t.Errorf("unknown styles: %q, want Breeze", st.Name)
	}
	a := &App{Style: &Style{Name: "own", ButtonRadius: 2}}
	if st := a.CurrentStyle(); st.Name != "own" {
		t.Errorf("app's own style: %q", st.Name)
	}
	if th := a.styledTheme(a.CurrentStyle()); th.Radius != 2 || th != a.styledTheme(a.CurrentStyle()) {
		t.Errorf("styled theme: radius %v, or made again", th.Radius)
	}
}
