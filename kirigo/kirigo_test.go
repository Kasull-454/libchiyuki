package kirigo

import (
	"bytes"
	"image"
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

func TestSidebarCollapsesAndCenterStays(t *testing.T) {
	t.Setenv("XDG_CURRENT_DESKTOP", "GNOME")
	a := testApp()
	a.Sidebar.Collapsible = true
	a.Sidebar.Footer = func(c *ui.Context, collapsed bool) { ui.Text(c, "piede") }
	a.HeaderCenter = func(c *ui.Context) { ui.Text(c, "centro") }
	a.HeaderCenterWidth = 200
	tt := ui.NewTester(a.View, 1100, 600)
	tt.Frame()
	if !tt.HasText("Altro") || !tt.HasText("piede") {
		t.Fatalf("expanded: %v", tt.Texts())
	}
	center := func() float32 {
		r, ok := tt.Find("centro")
		if !ok {
			t.Fatal("no header center")
		}
		return r.X + r.W/2
	}
	if x := center(); x < 545 || x > 555 {
		t.Errorf("center at %.0f, want the window's middle (550)", x)
	}
	if err := tt.Click("Riduci la barra laterale"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if r, _ := tt.Find("Altro"); !a.Sidebar.Collapsed || r.W > 3*DefaultUnits.GridUnit {
		t.Errorf("collapsed: %v, entry %.0f wide", a.Sidebar.Collapsed, r.W)
	}
	if x := center(); x < 545 || x > 555 {
		t.Errorf("collapsed: center at %.0f, want 550", x)
	}
	if err := tt.Click("Estendi la barra laterale"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.Sidebar.Collapsed {
		t.Error("did not expand")
	}
}

func TestBarePageAndRichDrawer(t *testing.T) {
	t.Setenv("XDG_CURRENT_DESKTOP", "GNOME")
	var framed, overlaid, chosen, added int
	a := &App{Title: "Prova"}
	a.Pages.Push(&Page{Title: "Terminale", Bare: true, Content: func(c *ui.Context, pc *PageContext) {
		ui.Text(c, "contenuto")
	}})
	a.Frame = func(*ui.Context) {
		framed++
		a.Drawer = []Action{
			{Text: "Schede", Heading: true, Icon: "list-add", Subtitle: "Nuova scheda", Do: func() { added++ }},
			{Key: "t1", Text: "~", Subtitle: "/home", Checked: true, Do: func() { chosen++ }},
		}
	}
	a.Overlay = func(c *ui.Context) { overlaid++ }
	tr := ui.NewTester(a.View, 1100, 600)
	tr.Frame()
	texts := tr.Texts()
	for _, want := range []string{"Terminale", "contenuto", "Schede", "~", "/home"} {
		if !contains(texts, want) {
			t.Errorf("missing %q in %v", want, texts)
		}
	}
	if framed == 0 || overlaid == 0 {
		t.Errorf("Frame ran %d times, Overlay %d", framed, overlaid)
	}
	if err := tr.Click("Nuova scheda"); err != nil {
		t.Fatalf("the heading has no button: %v", err)
	}
	tr.Frame()
	if added != 1 {
		t.Errorf("the heading's button ran %d times", added)
	}
}

// TestTranslucentTakesClicks: the lights of a translucent style lie over
// the window, under the pages; the pointer must go through them.
func TestTranslucentTakesClicks(t *testing.T) {
	t.Setenv("XDG_CURRENT_DESKTOP", "GNOME")
	a := testApp()
	st := Aurora(kde.Current())
	a.Style, a.seeThrough = &st, true
	clicked := false
	a.Drawer[1].Do = func() { clicked = true }
	tt := ui.NewTester(a.View, 1100, 600)
	tt.Frame()
	if err := tt.Click("Altro"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !clicked {
		t.Error("a click on the drawer did not reach it in a translucent window")
	}
}

func TestSidebarLogoTitleAndToggles(t *testing.T) {
	t.Setenv("XDG_CURRENT_DESKTOP", "GNOME")
	logo := ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16"><circle cx="8" cy="8" r="6" fill="currentColor"/></svg>`))
	var told []bool
	a := testApp()
	a.Sidebar = Sidebar{
		Collapsible: true, Logo: logo, Title: "Gemma", Subtitle: "una prova",
		OnToggle: func(collapsed bool) { told = append(told, collapsed) },
	}
	tt := ui.NewTester(a.View, 1100, 600)
	tt.Frame()
	if !tt.HasText("Gemma") || !tt.HasText("una prova") {
		t.Fatalf("no title and subtitle: %v", tt.Texts())
	}
	// With a logo and no other choice, the logo is the button; the
	// footer has none.
	if err := tt.Click("Riduci la barra laterale"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !a.Sidebar.Collapsed || tt.HasText("Gemma") {
		t.Errorf("logo did not collapse: collapsed %v, texts %v", a.Sidebar.Collapsed, tt.Texts())
	}
	if err := tt.Click("Estendi la barra laterale"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if len(told) != 2 || told[0] != true || told[1] != false {
		t.Errorf("OnToggle got %v, want [true false]", told)
	}

	// At the top: a button in the header, the logo only a picture.
	a.Sidebar.ToggleAt = ToggleHeader
	tt.Frame()
	if err := tt.Click("Riduci la barra laterale"); err != nil || !a.Sidebar.Collapsed {
		t.Errorf("header button: %v, collapsed %v", err, a.Sidebar.Collapsed)
	}
	tt.Frame()

	// None: the app's own; Toggle still tells OnToggle.
	a.Sidebar.ToggleAt = ToggleNone
	tt.Frame()
	if _, ok := tt.Find("Estendi la barra laterale"); ok {
		t.Error("a collapse button with ToggleNone")
	}
	a.Sidebar.Toggle()
	if a.Sidebar.Collapsed || told[len(told)-1] != false {
		t.Errorf("Toggle: collapsed %v, told %v", a.Sidebar.Collapsed, told)
	}
}

// TestSidebarLogoImage: the app's own icon, a bitmap in its colors, is a
// logo too: the button that collapses the sidebar.
func TestSidebarLogoImage(t *testing.T) {
	t.Setenv("XDG_CURRENT_DESKTOP", "GNOME")
	var buf bytes.Buffer
	img := image.NewRGBA(image.Rect(0, 0, 4, 4))
	for i := range img.Pix {
		img.Pix[i] = 0xff
	}
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	src, err := ui.DecodeImage(buf.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	a := testApp()
	a.Sidebar = Sidebar{Collapsible: true, LogoImage: src}
	if a.Sidebar.toggleAt() != ToggleLogo {
		t.Fatalf("toggle at %v, want the logo", a.Sidebar.toggleAt())
	}
	tt := ui.NewTester(a.View, 1100, 600)
	tt.Frame()
	if err := tt.Click("Riduci la barra laterale"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !a.Sidebar.Collapsed {
		t.Error("the icon did not collapse the sidebar")
	}
}

// TestOpaqueTransparency: the transparency chosen apart from the style
// fills every surface and puts out the lights, at the next frame, and
// gives them back.
func TestOpaqueTransparency(t *testing.T) {
	t.Setenv("XDG_CURRENT_DESKTOP", "GNOME")
	defer kde.SetTransparency(kde.TransparencyUnset)
	a := testApp()
	st := Aurora(kde.Current())
	if !st.Translucent() || st.Lights == ([2]Light{}) {
		t.Fatal("Aurora is not translucent with lights here")
	}
	a.Style, a.seeThrough = &st, true
	tt := ui.NewTester(a.View, 900, 500)
	tt.Frame()
	if a.Opacity() >= 1 {
		t.Fatalf("system: opacity %v, want the style's", a.Opacity())
	}

	kde.SetTransparency(kde.TransparencyOpaque)
	tt.Frame()
	cur := a.CurrentStyle()
	if a.Opacity() != 1 || a.opacity(cur.DrawerOpacity) != 1 || a.opacity(cur.HeaderOpacity) != 1 {
		t.Errorf("opaque: opacity %v, drawer %v, header %v", a.Opacity(), a.opacity(cur.DrawerOpacity), a.opacity(cur.HeaderOpacity))
	}
	if cur.Lights != ([2]Light{}) {
		t.Error("opaque: the lights are on")
	}
	// NewWindow makes a translucent window where the current style is.
	if cur.Translucent() {
		t.Error("opaque at the start would make a translucent window")
	}
	if cur.FrameRadius != st.FrameRadius || cur.Name != st.Name {
		t.Error("opaque changed more than the transparency")
	}

	kde.SetTransparency(kde.TransparencyUnset)
	tt.Frame()
	if a.Opacity() >= 1 || a.CurrentStyle().Lights == ([2]Light{}) {
		t.Error("back to the system's: still opaque")
	}
	if a.NeedsRestartForTransparency() {
		t.Error("restart asked with no window")
	}
}
