//go:build linux && (amd64 || arm64)

package glass

import (
	"fmt"
	"log"
	"os"
	"strconv"

	"github.com/egoist/mygo"

	"github.com/Kasull-454/libchiyuki/internal/gtk"
)

// The GTK side, as package frame does for its rounded windows (and through
// the same internal/gtk): the window is transparent, GTK decorates it
// still (an empty title bar) for the shadow and the edges that resize,
// rounded as the view, with nothing painted under the view.

// debugf logs where CHIYUKI_GLASS_DEBUG is set.
func debugf(format string, args ...any) {
	if os.Getenv("CHIYUKI_GLASS_DEBUG") != "" {
		log.Printf("glass: "+format, args...)
	}
}

// windowClass marks the glass windows of a radius for the style that makes
// them transparent and rounds their shadow.
func windowClass(radius int) string { return "chiyuki-glass-" + strconv.Itoa(radius) }

// native is the window's GTK and compositor side.
type native struct {
	w    *Window
	win  uintptr // GtkWindow
	last string  // the region last set, to set it only when it changes
	wl   *wlBlur // the window's blur object, on Wayland
}

func attach(w *Window) *native {
	if !gtk.Load() {
		return nil
	}
	win := w.NativeHandle()
	if win == 0 {
		return nil
	}
	n := &native{w: w, win: win}
	ok := false
	mygo.RunOnMain(func() {
		class := windowClass(w.radius)
		if ok = gtk.Style(class, w.radius); ok {
			gtk.Decorate(win, class)
			gtk.OnSizeAllocate(win, func() { n.update(false) })
		}
	})
	if !ok {
		return nil
	}
	w.OnClosed(func() {
		gtk.Forget(win)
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
		x, y, width, height, ok := gtk.ContentRect(n.win)
		if !ok {
			return
		}
		square := gtk.Square(n.win)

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
		key := fmt.Sprint(blur, x, y, width, height, r)
		if !force && key == n.last {
			return
		}
		n.last = key
		var rects [][4]int
		if blur && width > 0 && height > 0 {
			rects = roundedRegion(x, y, width, height, r)
		}
		set := n.setRegion(rects, x, y)
		debugf("region %v blur=%v ok=%v", rects, blur, set)
		w.mu.Lock()
		changed := w.blurred != (set && blur)
		w.blurred = set && blur
		w.mu.Unlock()
		gtk.QueueDraw(n.win) // the surface commits the blur with its next frame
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
func (n *native) setRegion(rects [][4]int, ox, oy int) bool {
	switch gtk.BackendOf(n.win) {
	case gtk.Wayland:
		if n.wl == nil {
			display, surface := gtk.WaylandSurface(n.win)
			b := blurFor(display, surface)
			if b == nil {
				return false
			}
			n.wl = b
		}
		moved := make([][4]int, len(rects))
		for i, r := range rects {
			moved[i] = [4]int{r[0] - ox, r[1] - oy, r[2], r[3]}
		}
		if rects == nil {
			moved = nil
		}
		return n.wl.set(moved)
	case gtk.X11:
		var vals []int
		for _, r := range rects {
			vals = append(vals, r[0], r[1], r[2], r[3])
		}
		gtk.SetCardinalProperty(n.win, "_KDE_NET_WM_BLUR_BEHIND_REGION", vals)
		return true
	}
	return false
}
