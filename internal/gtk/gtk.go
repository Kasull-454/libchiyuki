//go:build linux && (amd64 || arm64)

// Package gtk reaches, through purego, what MyGO's GTK3 windows do not
// expose: the GdkWindow of a *mygo.Window's NativeHandle (a GtkWindow *),
// its Wayland surface or X11 properties, and its realize signal.
package gtk

import (
	"log"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
)

var lib struct {
	once sync.Once
	ok   bool

	widgetWindow     func(widget uintptr) uintptr
	widgetDisplay    func(widget uintptr) uintptr
	signalConnect    func(instance uintptr, signal string, handler, data, destroy uintptr, flags uint32) uint64
	typeIsA          func(instance, typ uintptr) bool
	waylandDisplayT  func() uintptr
	x11DisplayT      func() uintptr
	waylandWlDisplay func(display uintptr) uintptr
	waylandWlSurface func(gdkWindow uintptr) uintptr
	atomIntern       func(name string, onlyIfExists bool) uintptr
	propertyChange   func(win, property, typ uintptr, format, mode int32, data unsafe.Pointer, n int32)
	propertyDelete   func(win, property uintptr)
	windowOrigin     func(gdkWindow uintptr, x, y *int32) int32
	scaleFactor      func(widget uintptr) int32
	binChild         func(bin uintptr) uintptr
	allocation       func(widget uintptr, a *[4]int32)

	realize uintptr // the realize callback
}

var (
	mu       sync.Mutex
	realized = map[uintptr][]func(){} // GtkWindow → what waits for it
)

// Load loads GTK's and GDK's functions, once.
func Load() bool {
	lib.once.Do(func() {
		open := func(name string) uintptr {
			h, err := purego.Dlopen(name, purego.RTLD_NOW|purego.RTLD_GLOBAL)
			if err != nil {
				log.Printf("gtk: %v", err)
				return 0
			}
			return h
		}
		gtk, gdk, gobj := open("libgtk-3.so.0"), open("libgdk-3.so.0"), open("libgobject-2.0.so.0")
		if gtk == 0 || gdk == 0 || gobj == 0 {
			return
		}
		purego.RegisterLibFunc(&lib.widgetWindow, gtk, "gtk_widget_get_window")
		purego.RegisterLibFunc(&lib.widgetDisplay, gtk, "gtk_widget_get_display")
		purego.RegisterLibFunc(&lib.atomIntern, gdk, "gdk_atom_intern")
		purego.RegisterLibFunc(&lib.propertyChange, gdk, "gdk_property_change")
		purego.RegisterLibFunc(&lib.propertyDelete, gdk, "gdk_property_delete")
		purego.RegisterLibFunc(&lib.windowOrigin, gdk, "gdk_window_get_origin")
		purego.RegisterLibFunc(&lib.scaleFactor, gtk, "gtk_widget_get_scale_factor")
		purego.RegisterLibFunc(&lib.binChild, gtk, "gtk_bin_get_child")
		purego.RegisterLibFunc(&lib.allocation, gtk, "gtk_widget_get_allocation")
		purego.RegisterLibFunc(&lib.signalConnect, gobj, "g_signal_connect_data")
		purego.RegisterLibFunc(&lib.typeIsA, gobj, "g_type_check_instance_is_a")
		optional := func(fn any, name string) {
			if sym, err := purego.Dlsym(gdk, name); err == nil && sym != 0 {
				purego.RegisterFunc(fn, sym)
			}
		}
		optional(&lib.waylandDisplayT, "gdk_wayland_display_get_type")
		optional(&lib.x11DisplayT, "gdk_x11_display_get_type")
		optional(&lib.waylandWlDisplay, "gdk_wayland_display_get_wl_display")
		optional(&lib.waylandWlSurface, "gdk_wayland_window_get_wl_surface")
		lib.realize = purego.NewCallback(func(widget, data uintptr) uintptr {
			mu.Lock()
			fns := realized[widget]
			delete(realized, widget)
			mu.Unlock()
			for _, fn := range fns {
				fn()
			}
			return 0
		})
		lib.ok = true
	})
	return lib.ok
}

// WhenRealized runs fn on the main thread once win (a GtkWindow *) has its
// GdkWindow: now if it has, else at its realize signal.
func WhenRealized(win uintptr, fn func()) {
	if lib.widgetWindow(win) != 0 {
		fn()
		return
	}
	mu.Lock()
	first := len(realized[win]) == 0
	realized[win] = append(realized[win], fn)
	mu.Unlock()
	if first {
		lib.signalConnect(win, "realize", lib.realize, 0, 0, 1) // G_CONNECT_AFTER
	}
}

// Backend is the windowing system of a window's display.
type Backend int

const (
	Other Backend = iota
	Wayland
	X11
)

// BackendOf tells win's windowing system.
func BackendOf(win uintptr) Backend {
	d := lib.widgetDisplay(win)
	switch {
	case d == 0:
		return Other
	case lib.waylandDisplayT != nil && lib.typeIsA(d, lib.waylandDisplayT()):
		return Wayland
	case lib.x11DisplayT != nil && lib.typeIsA(d, lib.x11DisplayT()):
		return X11
	}
	return Other
}

// WaylandSurface is win's wl_display and wl_surface, 0 off Wayland or
// before it is realized.
func WaylandSurface(win uintptr) (display, surface uintptr) {
	if BackendOf(win) != Wayland || lib.waylandWlDisplay == nil || lib.waylandWlSurface == nil {
		return 0, 0
	}
	gw := lib.widgetWindow(win)
	if gw == 0 {
		return 0, 0
	}
	return lib.waylandWlDisplay(lib.widgetDisplay(win)), lib.waylandWlSurface(gw)
}

// SetStringProperty sets a UTF8_STRING property of win's X11 window, or
// deletes it for "".
func SetStringProperty(win uintptr, name, value string) {
	gw := lib.widgetWindow(win)
	if gw == 0 {
		return
	}
	prop := lib.atomIntern(name, false)
	if value == "" {
		lib.propertyDelete(gw, prop)
		return
	}
	b := []byte(value)
	lib.propertyChange(gw, prop, lib.atomIntern("UTF8_STRING", false), 8, 0, unsafe.Pointer(&b[0]), int32(len(b)))
}

// ContentOrigin is where win's content (its child, inside GTK's shadow)
// is on the screen, in GDK's pixels, and GDK's scale: what X11 tells. It
// reports false off X11, where a window cannot know its place.
func ContentOrigin(win uintptr) (x, y, scale int, ok bool) {
	if BackendOf(win) != X11 {
		return 0, 0, 1, false
	}
	gw := lib.widgetWindow(win)
	if gw == 0 {
		return 0, 0, 1, false
	}
	var ox, oy int32
	lib.windowOrigin(gw, &ox, &oy)
	var a [4]int32
	if child := lib.binChild(win); child != 0 {
		lib.allocation(child, &a)
	}
	return int(ox + a[0]), int(oy + a[1]), int(max(lib.scaleFactor(win), 1)), true
}
