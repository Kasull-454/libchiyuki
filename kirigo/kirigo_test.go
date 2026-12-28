package kirigo

import (
	"bytes"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo"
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

func TestLastPageWidth(t *testing.T) {
	const gu, colW = 18, 20 * 18
	two := func(width float32) []*Page {
		return []*Page{{Title: "Elenco"}, {Title: "Dettaglio", Width: width}}
	}
	// 1920 less a sidebar of 14 units: the detail is 40 units, the list the rest.
	avail := float32(1920 - 14*gu)
	if l := rowLayout(two(40), true, avail, colW, gu); l.n != 2 || l.last != 720 || l.min != colW {
		t.Errorf("wide: got %+v, want 2 columns, the last 720 (min %d)", l, colW)
	}
	// Narrower, the detail gives way down to MinWidth, then stands alone.
	if l := rowLayout(two(40), true, 1000-14*gu, colW, gu); l.n != 2 || l.last != 1000-14*gu-colW {
		t.Errorf("narrower: got %+v, want the last narrowed to the room left", l)
	}
	if l := rowLayout(two(40), true, colW+colW, colW, gu); l.n != 2 || l.last != colW {
		t.Errorf("at MinWidth: got %+v", l)
	}
	if l := rowLayout(two(40), true, colW+colW-1, colW, gu); l.n != 1 {
		t.Errorf("under MinWidth: got %+v, want one column", l)
	}
	// Three pages: a column drops before the detail narrows.
	three := append([]*Page{{Title: "Cartelle"}}, two(40)...)
	if l := rowLayout(three, true, 2*colW+700, colW, gu); l.n != 2 || l.last != 720 {
		t.Errorf("three pages: got %+v, want 2 columns, the last 720", l)
	}
	// Without Width, as before.
	for _, avail := range []float32{500, 800, 1300} {
		want := max(1, min(2, int(avail/colW)))
		if l := rowLayout(two(0), true, avail, colW, gu); l.n != want || l.last != 0 {
			t.Errorf("no Width at %v: got %+v, want %d columns taking the rest", avail, l, want)
		}
	}
}

func TestResizeHandle(t *testing.T) {
	t.Setenv("XDG_CURRENT_DESKTOP", "GNOME")
	a := testApp()
	var saved []float32
	det := a.Pages.Top()
	det.Width, det.Resizable = 40, true
	det.OnResize = func(w float32) { saved = append(saved, w) }
	tt := ui.NewTester(a.View, 1920, 600)
	tt.Frame()
	if r, ok := tt.Find("Dettaglio"); !ok || r.X < 1200 {
		t.Fatalf("detail title at %+v, want it in the last 720 DIPs", r)
	}
	if r, ok := tt.Find("Un messaggio"); !ok || r.X > 1200 {
		t.Fatalf("list content at %+v, want it before the detail", r)
	}
	x := float32(1920 - 720)
	tt.Move(x, 300)
	tt.Frame()
	if tt.Cursor() != ui.CursorResizeEW {
		t.Errorf("cursor %v over the handle, want resize", tt.Cursor())
	}
	tt.Press(x, 300)
	tt.Move(x-90, 300)
	tt.Frame()
	tt.Release(x-90, 300)
	tt.Frame()
	if det.Width != 45 {
		t.Errorf("Width %v after dragging 90 DIPs left, want 45", det.Width)
	}
	if len(saved) != 1 || saved[0] != 45 {
		t.Errorf("OnResize got %v, want [45] once", saved)
	}
	// It stops where the list keeps ColumnWidth.
	tt.Advance(time.Second) // no double click
	x -= 90
	tt.Press(x, 300)
	tt.Move(0, 300)
	tt.Frame()
	tt.Release(0, 300)
	tt.Frame()
	if want := float32(1920-14*18-20*18) / 18; det.Width != want {
		t.Errorf("Width %v dragged far left, want %v", det.Width, want)
	}
	// A double click gives back the first width.
	tt.Advance(time.Second)
	x = 20*18 + 14*18
	tt.ClickAt(x, 300)
	tt.ClickAt(x, 300)
	tt.Frame()
	if det.Width != 40 || saved[len(saved)-1] != 40 {
		t.Errorf("Width %v after a double click (saved %v), want 40", det.Width, saved)
	}
	// A narrow window has no handle: one column.
	narrow := ui.NewTester(a.View, 600, 600)
	narrow.Frame()
	narrow.Move(300, 300)
	narrow.Frame()
	if narrow.Cursor() == ui.CursorResizeEW {
		t.Error("narrow window shows a resize handle")
	}
}

func TestClosableSideView(t *testing.T) {
	t.Setenv("XDG_CURRENT_DESKTOP", "GNOME")
	a := testApp()
	closed := 0
	det := a.Pages.Top()
	det.Closable, det.OnClose = true, func() { closed++ }
	tt := ui.NewTester(a.View, 1100, 600)
	tt.Frame()
	if err := tt.Click("Chiudi vista laterale"); err != nil {
		t.Fatalf("no close button: %v (texts %v)", err, tt.Texts())
	}
	tt.Frame()
	if a.Pages.Depth() != 1 || closed != 1 {
		t.Errorf("after closing: depth %d, OnClose %d times, want 1 and 1", a.Pages.Depth(), closed)
	}
	// Not on the first page, nor without Closable, nor where the window is narrow.
	shows := func(tt *ui.Tester, label string) bool {
		tt.Advance(time.Second) // past the pages' transitions
		_, ok := tt.Find(label)
		return ok
	}
	a.Pages.Top().Closable = true
	if shows(tt, "Chiudi vista laterale") {
		t.Error("the first page has a close button")
	}
	a.Pages.Push(&Page{Title: "Altro dettaglio"})
	if shows(tt, "Chiudi vista laterale") {
		t.Error("a page without Closable has a close button")
	}
	a.Pages.Top().Closable = true
	narrow := ui.NewTester(a.View, 420, 600)
	if !shows(narrow, "Indietro") || shows(narrow, "Chiudi vista laterale") {
		t.Error("a narrow window has a close button")
	}
	// The app's own text.
	a.Pages.Top().CloseLabel = "Chiudi il proforma"
	tt.Advance(time.Second)
	if err := tt.Click("Chiudi il proforma"); err != nil || a.Pages.Depth() != 1 {
		t.Errorf("CloseLabel: %v, depth %d", err, a.Pages.Depth())
	}
	// In English, where the app is written in English and Italian too.
	t.Setenv("MYGO_LOCALE", "en")
	mygo.App.SetLanguages("it", "en")
	defer mygo.App.SetLanguages()
	if got := (&Page{}).closeLabel(); got != "Close side view" {
		t.Errorf("English label %q", got)
	}
}

func TestMenuAtStart(t *testing.T) {
	t.Setenv("XDG_CURRENT_DESKTOP", "GNOME")
	a := testApp()
	a.Menu = mygo.NewMenu([]*mygo.MenuItem{{Label: "File"}})
	a.Sidebar = Sidebar{Collapsible: true, ToggleAt: ToggleHeader}
	at := func(tt *ui.Tester, label string) ui.Rect {
		tt.Frame()
		r, ok := tt.Find(label)
		if !ok {
			t.Fatalf("no %q (texts %v)", label, tt.Texts())
		}
		return r
	}
	tt := ui.NewTester(a.View, 1100, 600)
	if r := at(tt, "Menu dell'applicazione"); r.X < 900 {
		t.Errorf("without MenuAtStart the menu is at %v, want the end of the last page", r.X)
	}
	a.MenuAtStart = true
	menu, toggle := at(tt, "Menu dell'applicazione"), at(tt, "Riduci la barra laterale")
	if toggle.X > 60 {
		t.Errorf("collapse button at %v, want the sidebar's top left", toggle.X)
	}
	if drawerW := float32(14 * 18); menu.X < drawerW || menu.X > drawerW+60 {
		t.Errorf("menu at %v, want the first page's start, past the sidebar's %v", menu.X, drawerW)
	}
}

// A Resizable page that closes stays drawn while it leaves: its handle must
// not read its element there, from an older pass.
func TestResizableCloses(t *testing.T) {
	t.Setenv("XDG_CURRENT_DESKTOP", "GNOME")
	a := testApp()
	det := a.Pages.Top()
	det.Width, det.Resizable, det.Closable = 40, true, true
	tt := ui.NewTester(a.View, 1920, 600)
	tt.Frame()
	tt.Move(1920-720, 300) // over the handle, so it is lit
	tt.Advance(time.Second)
	if err := tt.Click("Chiudi vista laterale"); err != nil {
		t.Fatal(err)
	}
	for range 10 {
		tt.Advance(30 * time.Millisecond)
		tt.Frame()
	}
	if a.Pages.Depth() != 1 {
		t.Errorf("depth %d, want 1", a.Pages.Depth())
	}
}
