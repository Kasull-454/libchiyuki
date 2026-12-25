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
	kde.Refresh()
	aurora := kde.Settings{Scheme: kde.BreezeDark, BreezeNG: kde.BreezeNGDefaults}
	aurora.BreezeNG.Variant = "aurora"
	for _, st := range []Style{Breeze, Darkly(kde.DarklyDefaults), Aurora(aurora)} {
		for name, w := range map[string]int{"wide": 1100, "narrow": 420} {
			a := testApp()
			a.Style = &st
			a.seeThrough = st.Translucent()
			view := a.View
			if a.seeThrough { // a wallpaper behind the glass
				view = func(c *ui.Context) {
					a.View(c)
					c.Root().Background(ui.RGB(40, 44, 60))
				}
			}
			tt := ui.NewTester(view, w, 520)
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
	t.Cleanup(kde.Refresh) // the next tests read their own settings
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
	write("chiyukiappsrc", "")
	write("kdeglobals", "[KDE]\nwidgetStyle=BreezeNG\n[Colors:Window]\nBackgroundNormal=30,30,36\n")
	write("breezengrc", "[Common]\nVariant=Aurora\nAuroraAccentRight=true\n")
	st = StyleFor(kde.Read(), "app")
	if st.Name != "aurora" || st.ViewOpacity != 0.6 || st.DrawerOpacity != 0.5 || !st.Lights[0].Right || st.Lights[1].Right {
		t.Errorf("Plasma's Breeze NG Aurora, dark: %+v", st)
	}
	write("breezengrc", "[Common]\nVariant=Aurora\nAuroraAiry=true\nAuroraFullSelection=true\n")
	if st := StyleFor(kde.Read(), "app"); st.ViewOpacity != 0.38 || !st.SelectedWhite || st.Selected.Fill != 1 {
		t.Errorf("Aurora Airy, full selection: %+v", st)
	}
	write("breezengrc", "[Common]\nVariant=Soft\n")
	if st := StyleFor(kde.Read(), "app"); st.Name != "breeze" {
		t.Errorf("Breeze NG Soft: %q, want Breeze until kiriGO has it", st.Name)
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
