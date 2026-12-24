//go:build linux

package frame

import (
	"fmt"
	"log"
	"sync"

	"github.com/ebitengine/purego"
	"github.com/egoist/mygo"
)

// On Linux MyGO rounds no window: a frameless one gets the GTK theme's
// corners, and GTK3 does not clip the GL area that draws the content to
// them. The windows are transparent instead, and the view draws their
// rounded shape; GTK decorates them still, for the shadow and the edges
// that resize, with that radius and nothing painted under the view.

var gtk struct {
	once sync.Once
	ok   bool

	setTitlebar  func(win, titlebar uintptr)
	setDecorated func(win uintptr, decorated bool)
	boxNew       func(orientation int32, spacing int32) uintptr
	styleContext func(widget uintptr) uintptr
	addClass     func(context uintptr, class string)
	providerNew  func() uintptr
	loadFromData func(provider uintptr, data string, length int, err uintptr) bool
	addProvider  func(screen, provider uintptr, priority uint32)
	screenOf     func() uintptr

	styled map[string]bool // the classes that have their style
}

func loadGTK() bool {
	g := &gtk
	g.once.Do(func() {
		lib, err := purego.Dlopen("libgtk-3.so.0", purego.RTLD_NOW|purego.RTLD_GLOBAL)
		if err != nil {
			log.Printf("frame: window corners: %v", err)
			return
		}
		purego.RegisterLibFunc(&g.setTitlebar, lib, "gtk_window_set_titlebar")
		purego.RegisterLibFunc(&g.setDecorated, lib, "gtk_window_set_decorated")
		purego.RegisterLibFunc(&g.boxNew, lib, "gtk_box_new")
		purego.RegisterLibFunc(&g.styleContext, lib, "gtk_widget_get_style_context")
		purego.RegisterLibFunc(&g.addClass, lib, "gtk_style_context_add_class")
		purego.RegisterLibFunc(&g.providerNew, lib, "gtk_css_provider_new")
		purego.RegisterLibFunc(&g.loadFromData, lib, "gtk_css_provider_load_from_data")
		purego.RegisterLibFunc(&g.addProvider, lib, "gtk_style_context_add_provider_for_screen")
		purego.RegisterLibFunc(&g.screenOf, lib, "gdk_screen_get_default")
		g.styled = map[string]bool{}
		g.ok = true
	})
	return g.ok
}

// style gives the windows of class their style, once: transparent, with
// GTK's shadow rounded as the card. It runs on the main thread.
func style(class string, radius int) bool {
	g := &gtk
	if g.styled[class] {
		return true
	}
	screen := g.screenOf()
	if screen == 0 {
		return false
	}
	css := fmt.Sprintf(`window.%[1]s, window.%[1]s.background { background: transparent; }
window.%[1]s decoration, .%[1]s decoration { border-radius: %[2]dpx; }`, class, radius)
	provider := g.providerNew()
	if !g.loadFromData(provider, css, len(css), 0) {
		return false
	}
	// GTK_STYLE_PROVIDER_PRIORITY_APPLICATION: over the theme.
	g.addProvider(screen, provider, 600)
	g.styled[class] = true
	return true
}

var rounds bool

// Rounds tells that the windows are transparent and the view draws their
// rounded shape (and their square one while TrackSquare says so).
func Rounds() bool { return rounds }

// New makes a window with Options(o, s), rounded as the card. It shows it
// unless o.Hidden. Call it on the main thread, once the app is ready.
func New(o mygo.WindowOptions, s Style) *mygo.Window {
	o = Options(o, s)
	show := !o.Hidden
	ok := loadGTK() && style(s.class(), s.radius())
	if ok {
		o.Transparent = true
		o.Hidden = true
		rounds = true
	}
	w := mygo.NewWindow(o)
	if !ok {
		return w
	}
	if win := w.NativeHandle(); win != 0 {
		g := &gtk
		g.addClass(g.styleContext(win), s.class())
		// An empty title bar, as MyGO gives the windows it has GTK
		// decorate: GTK then draws the shadow, resizes at the edges, and
		// tells the compositor the window decorates itself.
		g.setDecorated(win, true)
		g.setTitlebar(win, g.boxNew(0, 0))
	}
	if show {
		w.Show()
	}
	return w
}
