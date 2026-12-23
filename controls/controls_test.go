package controls

import (
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/Kasull-454/libchiyuki/kde"
)

type fakeWindow struct {
	maximized, above, closed, minimized bool
}

func (f *fakeWindow) IsMinimizable() bool          { return true }
func (f *fakeWindow) IsMaximizable() bool          { return true }
func (f *fakeWindow) IsResizable() bool            { return true }
func (f *fakeWindow) IsClosable() bool             { return true }
func (f *fakeWindow) IsMaximized() bool            { return f.maximized }
func (f *fakeWindow) IsAlwaysOnTop() bool          { return f.above }
func (f *fakeWindow) SetAlwaysOnTop(v bool)        { f.above = v }
func (f *fakeWindow) Minimize()                    { f.minimized = true }
func (f *fakeWindow) Maximize()                    { f.maximized = true }
func (f *fakeWindow) Unmaximize()                  { f.maximized = false }
func (f *fakeWindow) Close()                       { f.closed = true }
func (f *fakeWindow) Invalidate()                  {}
func (f *fakeWindow) OnClosed(func()) (off func()) { return func() {} }

var testColors = Colors{
	Muted: ui.Hex("#A9A9B4"), Text: ui.Hex("#ECECF0"), Hover: ui.RGBA(255, 255, 255, 0.05),
	Accent: ui.Hex("#EBB5ED"), Danger: ui.Hex("#FF6961"),
}

// header draws a 44-pixel header with the bar's two sides, as an app does.
func header(b *Bar) func(c *ui.Context) {
	return func(c *ui.Context) {
		c.Root().Background(ui.Hex("#1E1B22"))
		ui.Row(c).Height(44).Shrink(0).AlignItems(ui.Center).Padding(0, b.RightPad(10), 0, b.LeftPad(16)).Children(func() {
			b.Left(c)
			ui.Text(c, "Titolo").TextColor(testColors.Text)
			ui.Spacer(c)
			b.Right(c)
		})
	}
}

func TestBarActions(t *testing.T) {
	t.Setenv("XDG_CURRENT_DESKTOP", "GNOME") // no KWin calls
	w := &fakeWindow{}
	l := kde.ChiyukiLayout
	b := &Bar{Window: w, Colors: testColors, HeaderH: 44, Layout: &l, Labels: &English}
	tt := ui.NewTester(header(b), 600, 44)
	for _, name := range []string{"Maximize", "Keep above other windows", "Minimize", "Close"} {
		if err := tt.Click(name); err != nil {
			t.Fatalf("click %s: %v (texts %v)", name, err, tt.Texts())
		}
	}
	if !w.maximized || !w.above || !w.minimized || !w.closed {
		t.Errorf("window after clicks: %+v", *w)
	}
	if b.RightPad(10) != 9 {
		t.Errorf("right pad %v, want 9", b.RightPad(10))
	}
	if b.LeftPad(16) != 16 {
		t.Errorf("left pad %v, want 16 with no left buttons", b.LeftPad(16))
	}
}

// TestSnapshots writes the bar in a few layouts to $SNAP_OUT.
func TestSnapshots(t *testing.T) {
	out := os.Getenv("SNAP_OUT")
	if out == "" {
		t.Skip("SNAP_OUT not set")
	}
	t.Setenv("XDG_CURRENT_DESKTOP", "KDE")
	for name, s := range map[string][2]string{
		"kde-yours": {"M_N", "_FIAX"},
		"own-icons": {"MS", "BFIAX"},
		"chiyuki":   {"", "FIAX"},
		"left":      {"XIA", ""},
		"full":      {"MS", "BFIAX"},
	} {
		l := kde.Layout{Left: kde.ParseButtons(s[0]), Right: kde.ParseButtons(s[1])}
		for _, scale := range []float32{1, 1.5} {
			b := &Bar{Window: &fakeWindow{above: true}, Colors: testColors, HeaderH: 44, Layout: &l, Scale: scale}
			if name == "own-icons" {
				b.Icons = ChiyukiIcons
			}
			tt := ui.NewTester(header(b), 520, 44)
			tt.SetScale(2)
			tt.Frame()
			f, err := os.Create(filepath.Join(out, name+map[float32]string{1: "-m", 1.5: "-xl"}[scale]+".png"))
			if err != nil {
				t.Fatal(err)
			}
			png.Encode(f, tt.Image())
			f.Close()
		}
	}
}

// TestThemeSnapshots writes the full bar with a few icon themes to
// $SNAP_OUT, where they are installed.
func TestThemeSnapshots(t *testing.T) {
	out := os.Getenv("SNAP_OUT")
	if out == "" {
		t.Skip("SNAP_OUT not set")
	}
	t.Setenv("XDG_CURRENT_DESKTOP", "KDE")
	defer func(f func() string) { iconTheme = f }(iconTheme)
	l := kde.Layout{Left: kde.ParseButtons("MS"), Right: kde.ParseButtons("BFIAX")}
	for _, theme := range []string{"breeze", "Adwaita", "Papirus-Dark", "BlackBird-Dark", "none-such"} {
		iconTheme = func() string { return theme }
		b := &Bar{Window: &fakeWindow{above: true}, Colors: testColors, HeaderH: 44, Layout: &l}
		tt := ui.NewTester(header(b), 520, 44)
		tt.SetScale(2)
		tt.Frame()
		f, err := os.Create(filepath.Join(out, "theme-"+theme+".png"))
		if err != nil {
			t.Fatal(err)
		}
		png.Encode(f, tt.Image())
		f.Close()
	}
}

func TestAppMenuButton(t *testing.T) {
	t.Setenv("XDG_CURRENT_DESKTOP", "GNOME")
	l := kde.Layout{Left: kde.ParseButtons("MN"), Right: kde.ParseButtons("IAX")}
	b := &Bar{Window: &fakeWindow{}, Colors: testColors, HeaderH: 44, Layout: &l, Labels: &English}
	if b.Shows(kde.AppMenu) {
		t.Error("application menu button without a menu")
	}
	b.AppMenu = mygo.NewMenu([]*mygo.MenuItem{{Label: "File"}})
	if !b.Shows(kde.AppMenu) {
		t.Error("no application menu button with a menu")
	}
	tt := ui.NewTester(header(b), 600, 44)
	tt.Frame()
	if _, ok := tt.Find("Application menu"); !ok {
		t.Error("button not drawn")
	}
}

func TestColorsDefaultToPlasma(t *testing.T) {
	var zero ui.Color
	b := &Bar{}
	c := b.colors()
	if c.Muted == zero || c.Text == zero || c.Hover == zero || c.Accent == zero || c.Danger == zero {
		t.Errorf("zero colors not filled: %+v", c)
	}
	own := ui.Hex("#123456")
	b.Colors.Accent = own
	if got := b.colors().Accent; got != own {
		t.Errorf("accent %v, want the app's own", got)
	}
}
