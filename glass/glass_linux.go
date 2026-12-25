//go:build linux && (amd64 || arm64)

package glass

import (
	"fmt"
	"log"
	"os"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/egoist/mygo"
)

// The GTK side, as SiC-tty does for its rounded windows: the window is
// transparent, GTK decorates it still (an empty title bar) for the shadow
// and the edges that resize, rounded as the view, with nothing painted
// under the view.

var gtk struct {
	once sync.Once
	ok   bool

	setTitlebar      func(win, titlebar uintptr)
	setDecorated     func(win uintptr, decorated bool)
	boxNew           func(orientation, spacing int32) uintptr
	styleContext     func(widget uintptr) uintptr
	addClass         func(context uintptr, class string)
	widgetWindow     func(widget uintptr) uintptr
	widgetDisplay    func(widget uintptr) uintptr
	binChild         func(bin uintptr) uintptr
	allocation       func(widget uintptr, a *gtkAllocation)
	queueDraw        func(widget uintptr)
	windowState      func(gdkWindow uintptr) uint32
	signalConnect    func(instance uintptr, signal string, handler, data, destroy uintptr, flags uint32) uint64
	typeIsA          func(instance, typ uintptr) bool
	waylandDisplayT  func() uintptr
	x11DisplayT      func() uintptr
	waylandWlDisplay func(display uintptr) uintptr
	waylandWlSurface func(gdkWindow uintptr) uintptr
	atomIntern       func(name string, onlyIfExists bool) uintptr
	propertyChange   func(win, property, typ uintptr, format, mode int32, data unsafe.Pointer, n int32)
	propertyDelete   func(win, property uintptr)

	sizeAllocate uintptr // the callback
}

// debugf logs where CHIYUKI_GLASS_DEBUG is set.
func debugf(format string, args ...any) {
	if os.Getenv("CHIYUKI_GLASS_DEBUG") != "" {
		log.Printf("glass: "+format, args...)
	}
}

type gtkAllocation struct{ x, y, width, height int32 }

// The states of a GdkWindow (GdkWindowState) that square its corners.
const (
	gdkMaximized  = 1 << 2
	gdkFullscreen = 1 << 4
	gdkTiled      = 1 << 8
)

// windowClass marks the glass windows for the style that makes them
// transparent and rounds their shadow.
const windowClass = "chiyuki-glass"

var (
	windowsMu sync.Mutex
	windows   = map[uintptr]*Window{} // GtkWindow → Window
	radii     = map[int]bool{}        // radii the style has rules for
)

func loadGTK() bool {
	g := &gtk
	g.once.Do(func() {
		lib, err := purego.Dlopen("libgtk-3.so.0", purego.RTLD_NOW|purego.RTLD_GLOBAL)
		if err != nil {
			log.Printf("glass: %v", err)
			return
		}
		gdk, err := purego.Dlopen("libgdk-3.so.0", purego.RTLD_NOW|purego.RTLD_GLOBAL)
		if err != nil {
			log.Printf("glass: %v", err)
			return
		}
		gobj, err := purego.Dlopen("libgobject-2.0.so.0", purego.RTLD_NOW|purego.RTLD_GLOBAL)
		if err != nil {
			log.Printf("glass: %v", err)
			return
		}
		purego.RegisterLibFunc(&g.setTitlebar, lib, "gtk_window_set_titlebar")
		purego.RegisterLibFunc(&g.setDecorated, lib, "gtk_window_set_decorated")
		purego.RegisterLibFunc(&g.boxNew, lib, "gtk_box_new")
		purego.RegisterLibFunc(&g.styleContext, lib, "gtk_widget_get_style_context")
		purego.RegisterLibFunc(&g.addClass, lib, "gtk_style_context_add_class")
		purego.RegisterLibFunc(&g.widgetWindow, lib, "gtk_widget_get_window")
		purego.RegisterLibFunc(&g.widgetDisplay, lib, "gtk_widget_get_display")
		purego.RegisterLibFunc(&g.binChild, lib, "gtk_bin_get_child")
		purego.RegisterLibFunc(&g.allocation, lib, "gtk_widget_get_allocation")
		purego.RegisterLibFunc(&g.queueDraw, lib, "gtk_widget_queue_draw")
		purego.RegisterLibFunc(&g.windowState, gdk, "gdk_window_get_state")
		purego.RegisterLibFunc(&g.atomIntern, gdk, "gdk_atom_intern")
		purego.RegisterLibFunc(&g.propertyChange, gdk, "gdk_property_change")
		purego.RegisterLibFunc(&g.propertyDelete, gdk, "gdk_property_delete")
		purego.RegisterLibFunc(&g.signalConnect, gobj, "g_signal_connect_data")
		purego.RegisterLibFunc(&g.typeIsA, gobj, "g_type_check_instance_is_a")
		optional := func(fn any, name string) {
			if sym, err := purego.Dlsym(gdk, name); err == nil && sym != 0 {
				purego.RegisterFunc(fn, sym)
			}
		}
		optional(&g.waylandDisplayT, "gdk_wayland_display_get_type")
		optional(&g.x11DisplayT, "gdk_x11_display_get_type")
		optional(&g.waylandWlDisplay, "gdk_wayland_display_get_wl_display")
		optional(&g.waylandWlSurface, "gdk_wayland_window_get_wl_surface")

		g.sizeAllocate = purego.NewCallback(func(widget, alloc, data uintptr) uintptr {
			windowsMu.Lock()
			w := windows[widget]
			windowsMu.Unlock()
			if w != nil && w.native != nil {
				w.native.update(false)
			}
			return 0
		})
		g.ok = true
	})
	return g.ok
}

// style adds the CSS of the glass windows of radius r, once per radius.
func style(r int) {
	windowsMu.Lock()
	defer windowsMu.Unlock()
	if radii[r] {
		return
	}
	radii[r] = true
	lib, err := purego.Dlopen("libgtk-3.so.0", purego.RTLD_NOW|purego.RTLD_GLOBAL)
	if err != nil {
		return
	}
	var (
		providerNew  func() uintptr
		loadFromData func(provider uintptr, data string, length int, err uintptr) bool
		addProvider  func(screen, provider uintptr, priority uint32)
		screenOf     func() uintptr
	)
	purego.RegisterLibFunc(&providerNew, lib, "gtk_css_provider_new")
	purego.RegisterLibFunc(&loadFromData, lib, "gtk_css_provider_load_from_data")
	purego.RegisterLibFunc(&addProvider, lib, "gtk_style_context_add_provider_for_screen")
	purego.RegisterLibFunc(&screenOf, lib, "gdk_screen_get_default")
	screen := screenOf()
	if screen == 0 {
		return
	}
	class := fmt.Sprintf("%s-%d", windowClass, r)
	css := fmt.Sprintf(`window.%[1]s, window.%[1]s.background { background: transparent; }
window.%[1]s decoration, .%[1]s decoration { border-radius: %[2]dpx; }
window.%[1]s.maximized decoration, window.%[1]s.fullscreen decoration, window.%[1]s.tiled decoration { border-radius: 0; }`, class, r)
	provider := providerNew()
	if loadFromData(provider, css, len(css), 0) {
		addProvider(screen, provider, 600) // GTK_STYLE_PROVIDER_PRIORITY_APPLICATION
	}
}

// native is the window's GTK and compositor side.
type native struct {
	w    *Window
	win  uintptr // GtkWindow
	last string  // the region last set, to set it only when it changes
	wl   *wlBlur // the window's blur object, on Wayland
}

func attach(w *Window) *native {
	if !loadGTK() {
		return nil
	}
	win := w.NativeHandle()
	if win == 0 {
		return nil
	}
	n := &native{w: w, win: win}
	mygo.RunOnMain(func() {
		style(w.radius)
		g := &gtk
		ctx := g.styleContext(win)
		g.addClass(ctx, windowClass)
		g.addClass(ctx, fmt.Sprintf("%s-%d", windowClass, w.radius))
		g.setDecorated(win, true)
		g.setTitlebar(win, g.boxNew(0, 0))
		windowsMu.Lock()
		windows[win] = w
		windowsMu.Unlock()
		g.signalConnect(win, "size-allocate", g.sizeAllocate, 0, 0, 0)
	})
	w.OnClosed(func() {
		windowsMu.Lock()
		delete(windows, win)
		windowsMu.Unlock()
		if n.wl != nil {
			n.wl.release()
			n.wl = nil
		}
	})
	return n
}

// update sets the blur region to the window's content, rounded, where it
// changed (or always, with force). It runs on the main thread.
func (n *native) update(force bool) {
	mygo.RunOnMain(func() {
		g := &gtk
		gdkWin := g.widgetWindow(n.win)
		child := g.binChild(n.win)
		if gdkWin == 0 || child == 0 {
			return
		}
		var a gtkAllocation
		g.allocation(child, &a)
		square := g.windowState(gdkWin)&(gdkMaximized|gdkFullscreen|gdkTiled) != 0

		w := n.w
		w.mu.Lock()
		changedShape := w.square != square
		w.square = square
		blur := w.blur
		r := w.radius
		w.mu.Unlock()
		if square {
			r = 0
		}
		key := fmt.Sprint(blur, a, r)
		if !force && key == n.last {
			return
		}
		n.last = key
		var rects [][4]int
		if blur && a.width > 0 && a.height > 0 {
			rects = roundedRegion(int(a.x), int(a.y), int(a.width), int(a.height), r)
		}
		ok := n.setRegion(gdkWin, rects, int(a.x), int(a.y))
		debugf("region %v blur=%v ok=%v", rects, blur, ok)
		w.mu.Lock()
		changed := w.blurred != (ok && blur)
		w.blurred = ok && blur
		w.mu.Unlock()
		g.queueDraw(n.win) // the surface commits the blur with its next frame
		if changedShape || changed {
			w.Invalidate()
		}
	})
}

// setRegion asks KWin to blur rects behind the window, or nothing for
// none. It reports whether the compositor has the means. (ox, oy) is where
// the content starts in the window, inside GTK's shadow: KWin takes the
// region of a Wayland window from there, from its window geometry (as GTK
// sets it, without the shadow), not from the surface's corner.
func (n *native) setRegion(gdkWin uintptr, rects [][4]int, ox, oy int) bool {
	g := &gtk
	display := g.widgetDisplay(n.win)
	switch {
	case g.waylandDisplayT != nil && g.typeIsA(display, g.waylandDisplayT()):
		if g.waylandWlDisplay == nil || g.waylandWlSurface == nil {
			return false
		}
		if n.wl == nil {
			surface := g.waylandWlSurface(gdkWin)
			wl := blurFor(g.waylandWlDisplay(display), surface)
			if wl == nil {
				return false
			}
			n.wl = wl
		}
		moved := make([][4]int, len(rects))
		for i, r := range rects {
			moved[i] = [4]int{r[0] - ox, r[1] - oy, r[2], r[3]}
		}
		return n.wl.set(moved)
	case g.x11DisplayT != nil && g.typeIsA(display, g.x11DisplayT()):
		prop := g.atomIntern("_KDE_NET_WM_BLUR_BEHIND_REGION", false)
		if rects == nil {
			g.propertyDelete(gdkWin, prop)
			return true
		}
		// Format 32 is an array of C longs, as X11 wants.
		data := make([]int, 0, len(rects)*4)
		for _, r := range rects {
			data = append(data, r[0], r[1], r[2], r[3])
		}
		g.propertyChange(gdkWin, prop, g.atomIntern("CARDINAL", false), 32, 0, unsafe.Pointer(&data[0]), int32(len(data)))
		return true
	}
	return false
}
