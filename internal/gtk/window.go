//go:build linux && (amd64 || arm64)

package gtk

import (
	"fmt"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
)

// What packages frame and glass do to a MyGO window: it is transparent,
// the view draws its rounded card, and GTK still decorates it (an empty
// title bar) for the shadow, the edges that resize and the compositor's
// knowing that it decorates itself, rounded as the card.

var win struct {
	once sync.Once
	ok   bool

	setTitlebar  func(win, titlebar uintptr)
	setDecorated func(win uintptr, decorated bool)
	boxNew       func(orientation, spacing int32) uintptr
	styleContext func(widget uintptr) uintptr
	addClass     func(context uintptr, class string)
	providerNew  func() uintptr
	loadFromData func(provider uintptr, data string, length int, err uintptr) bool
	addProvider  func(screen, provider uintptr, priority uint32)
	screenOf     func() uintptr
	queueDraw    func(widget uintptr)
	windowState  func(gdkWindow uintptr) uint32

	sizeAllocate uintptr // the callback

	mu      sync.Mutex
	styled  map[string]bool      // the classes that have their style
	resized map[uintptr][]func() // GtkWindow → what follows its size
}

func loadWindow() bool {
	if !Load() {
		return false
	}
	w := &win
	w.once.Do(func() {
		gtk, err := purego.Dlopen("libgtk-3.so.0", purego.RTLD_NOW|purego.RTLD_GLOBAL)
		if err != nil {
			return
		}
		gdk, err := purego.Dlopen("libgdk-3.so.0", purego.RTLD_NOW|purego.RTLD_GLOBAL)
		if err != nil {
			return
		}
		purego.RegisterLibFunc(&w.setTitlebar, gtk, "gtk_window_set_titlebar")
		purego.RegisterLibFunc(&w.setDecorated, gtk, "gtk_window_set_decorated")
		purego.RegisterLibFunc(&w.boxNew, gtk, "gtk_box_new")
		purego.RegisterLibFunc(&w.styleContext, gtk, "gtk_widget_get_style_context")
		purego.RegisterLibFunc(&w.addClass, gtk, "gtk_style_context_add_class")
		purego.RegisterLibFunc(&w.providerNew, gtk, "gtk_css_provider_new")
		purego.RegisterLibFunc(&w.loadFromData, gtk, "gtk_css_provider_load_from_data")
		purego.RegisterLibFunc(&w.addProvider, gtk, "gtk_style_context_add_provider_for_screen")
		purego.RegisterLibFunc(&w.screenOf, gtk, "gdk_screen_get_default")
		purego.RegisterLibFunc(&w.queueDraw, gtk, "gtk_widget_queue_draw")
		purego.RegisterLibFunc(&w.windowState, gdk, "gdk_window_get_state")
		w.styled, w.resized = map[string]bool{}, map[uintptr][]func(){}
		w.sizeAllocate = purego.NewCallback(func(widget, alloc, data uintptr) uintptr {
			w.mu.Lock()
			fns := append([]func(){}, w.resized[widget]...)
			w.mu.Unlock()
			for _, fn := range fns {
				fn()
			}
			return 0
		})
		w.ok = true
	})
	return w.ok
}

// Style gives the windows of class their style, once: transparent, with
// GTK's shadow rounded by radius, square while maximized, full screen or
// tiled. It runs on the main thread, and reports false where GTK has no
// screen.
func Style(class string, radius int) bool {
	if !loadWindow() {
		return false
	}
	w := &win
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.styled[class] {
		return true
	}
	screen := w.screenOf()
	if screen == 0 {
		return false
	}
	css := fmt.Sprintf(`window.%[1]s, window.%[1]s.background { background: transparent; }
window.%[1]s decoration, .%[1]s decoration { border-radius: %[2]dpx; }
window.%[1]s.maximized decoration, window.%[1]s.fullscreen decoration, window.%[1]s.tiled decoration { border-radius: 0; }`, class, radius)
	provider := w.providerNew()
	if !w.loadFromData(provider, css, len(css), 0) {
		return false
	}
	w.addProvider(screen, provider, 600) // GTK_STYLE_PROVIDER_PRIORITY_APPLICATION, over the theme
	w.styled[class] = true
	return true
}

// Decorate gives gtkWin (a GtkWindow *) the style of class (Style) and an
// empty title bar, as MyGO gives the windows it has GTK decorate: GTK then
// draws the shadow, resizes at the edges, and tells the compositor the
// window decorates itself.
func Decorate(gtkWin uintptr, class string) {
	if !loadWindow() || gtkWin == 0 {
		return
	}
	w := &win
	w.addClass(w.styleContext(gtkWin), class)
	w.setDecorated(gtkWin, true)
	w.setTitlebar(gtkWin, w.boxNew(0, 0))
}

// OnSizeAllocate runs fn, on the main thread, every time gtkWin is laid
// out again: resized, maximized, restored.
func OnSizeAllocate(gtkWin uintptr, fn func()) {
	if !loadWindow() || gtkWin == 0 {
		return
	}
	w := &win
	w.mu.Lock()
	first := len(w.resized[gtkWin]) == 0
	w.resized[gtkWin] = append(w.resized[gtkWin], fn)
	w.mu.Unlock()
	if first {
		lib.signalConnect(gtkWin, "size-allocate", w.sizeAllocate, 0, 0, 0)
	}
}

// Forget drops what OnSizeAllocate keeps for gtkWin, once it is closed.
func Forget(gtkWin uintptr) {
	w := &win
	w.mu.Lock()
	delete(w.resized, gtkWin)
	w.mu.Unlock()
}

// ContentRect is where gtkWin's content (its child, inside GTK's shadow)
// is in the window, in GDK's pixels; false before it is realized.
func ContentRect(gtkWin uintptr) (x, y, width, height int, ok bool) {
	if !Load() || lib.widgetWindow(gtkWin) == 0 {
		return 0, 0, 0, 0, false
	}
	child := lib.binChild(gtkWin)
	if child == 0 {
		return 0, 0, 0, 0, false
	}
	var a [4]int32
	lib.allocation(child, &a)
	return int(a[0]), int(a[1]), int(a[2]), int(a[3]), true
}

// The states of a GdkWindow (GdkWindowState) that square its corners.
const (
	gdkMaximized  = 1 << 2
	gdkFullscreen = 1 << 4
	gdkTiled      = 1 << 8
)

// Square reports whether gtkWin is maximized, full screen or tiled: drawn
// with square corners.
func Square(gtkWin uintptr) bool {
	if !loadWindow() {
		return false
	}
	gw := lib.widgetWindow(gtkWin)
	return gw != 0 && win.windowState(gw)&(gdkMaximized|gdkFullscreen|gdkTiled) != 0
}

// QueueDraw has gtkWin drawn again: its surface then commits what was set
// on it (a Wayland surface's double-buffered state).
func QueueDraw(gtkWin uintptr) {
	if loadWindow() && gtkWin != 0 {
		win.queueDraw(gtkWin)
	}
}

// SetCardinalProperty sets a CARDINAL property of gtkWin's X11 window to
// vals, or deletes it for none.
func SetCardinalProperty(gtkWin uintptr, name string, vals []int) {
	if !Load() {
		return
	}
	gw := lib.widgetWindow(gtkWin)
	if gw == 0 {
		return
	}
	prop := lib.atomIntern(name, false)
	if len(vals) == 0 {
		lib.propertyDelete(gw, prop)
		return
	}
	// Format 32 is an array of C longs, as X11 wants: Go's int on the
	// 64-bit systems this package is built for.
	data := append([]int(nil), vals...)
	lib.propertyChange(gw, prop, lib.atomIntern("CARDINAL", false), 32, 0, unsafe.Pointer(&data[0]), int32(len(data)))
}
