// Package glass makes a MyGO window translucent on KDE Plasma: a
// transparent window, rounded by the view, that KWin blurs behind, as
// Plasma blurs its panels and translucent apps.
//
// MyGO has no material behind a window on Linux (mygo.Vibrancy): this
// package asks KWin for it, with the org_kde_kwin_blur protocol on Wayland
// and the _KDE_NET_WM_BLUR_BEHIND_REGION property on X11. Where KWin's blur
// effect is off, or the compositor is not KWin, the window stays
// transparent without blur, so the view should draw backgrounds opaque
// enough to read (Blurred tells).
package glass

import (
	"math"
	"sync"

	"github.com/egoist/mygo"
)

// Options are a glass window's.
type Options struct {
	// Radius rounds the window's corners, in DIPs: the blur's and the GTK
	// shadow's. The view draws the rounded background itself (see
	// Window.Radius). 0 is 12.
	Radius int
	// NoBlur leaves the window transparent without blur.
	NoBlur bool
}

// Window is a glass window: a *mygo.Window, and what the view needs to draw
// it.
type Window struct {
	*mygo.Window
	radius int

	mu      sync.Mutex
	blur    bool
	square  bool // maximized, full screen or tiled: no corners
	blurred bool // KWin was asked, and has the protocol
	native  *native
}

// NewWindow makes a transparent window with options o, blurred behind by
// KWin where it can. It shows it unless o.Hidden.
func NewWindow(o mygo.WindowOptions, g Options) *Window {
	if g.Radius <= 0 {
		g.Radius = 12
	}
	show := !o.Hidden
	o.Transparent = true
	o.Hidden = true
	w := &Window{Window: mygo.NewWindow(o), radius: g.Radius, blur: !g.NoBlur}
	w.native = attach(w)
	if show {
		w.Show()
	}
	return w
}

// Radius is the corners' radius the view draws: 0 while the window is
// maximized, full screen or tiled.
func (w *Window) Radius() float32 {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.square || w.native == nil {
		return 0
	}
	return float32(w.radius)
}

// Blurred reports whether KWin blurs behind the window: the view can then
// draw its backgrounds more transparent.
func (w *Window) Blurred() bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.blurred
}

// SetBlurBehind turns the blur on or off.
func (w *Window) SetBlurBehind(on bool) {
	w.mu.Lock()
	if w.blur == on {
		w.mu.Unlock()
		return
	}
	w.blur = on
	w.mu.Unlock()
	if w.native != nil {
		w.native.update(true)
	}
}

// BlurBehind reports whether the blur is on (asked, not necessarily shown:
// see Blurred).
func (w *Window) BlurBehind() bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.blur
}

// roundedRegion is a rounded rectangle as rectangles a compositor takes:
// one for the middle, and strips for the corners' rows.
func roundedRegion(x, y, width, height, r int) [][4]int {
	if r*2 > width {
		r = width / 2
	}
	if r*2 > height {
		r = height / 2
	}
	if r <= 0 {
		return [][4]int{{x, y, width, height}}
	}
	out := [][4]int{{x, y + r, width, height - 2*r}}
	// Rows of a corner, merged where their inset is the same.
	start, last := 0, -1
	flush := func(end int) {
		if last < 0 {
			return
		}
		h := end - start
		out = append(out, [4]int{x + last, y + start, width - 2*last, h})
		out = append(out, [4]int{x + last, y + height - end, width - 2*last, h})
	}
	for i := 0; i < r; i++ {
		inset := cornerInset(r, i)
		if inset != last {
			flush(i)
			start, last = i, inset
		}
	}
	flush(r)
	return out
}

// cornerInset is how far row i (from the top) of a corner of radius r is
// from the side: where the arc crosses the row's middle.
func cornerInset(r, i int) int {
	dy := float64(r) - float64(i) - 0.5
	dx := math.Sqrt(max(0, float64(r*r)-dy*dy))
	return int(float64(r) - dx + 0.5)
}
