// Package frame makes the windows of Chiyuki apps (SiC-tty, Beauty
// BlackBird, Moissanite Tuner): a card the view draws, rounded, with the
// window's buttons in its header (package controls) on Linux and Windows,
// and macOS's traffic lights over a hidden title bar.
//
// On Linux the window is frameless and transparent: the view draws its
// rounded shape, and GTK still decorates it, with an empty title bar, for
// the shadow, the edges that resize, and the compositor's knowing that it
// decorates itself.
package frame

import (
	"runtime"
	"strings"
	"unicode"

	"github.com/egoist/mygo"

	"github.com/Kasull-454/libchiyuki/controls"
)

// Style is the shape of an app's windows.
type Style struct {
	// Class names the app's windows for GTK's style ("sictty"), so that
	// the system's dialogs keep theirs; "" is the app's name in lower
	// case letters and digits.
	Class string
	// Radius is the card's corner radius, which the view draws and GTK's
	// shadow follows; 0 is 14.
	Radius int
	// BarMid is the middle of the header from the window's top, where
	// macOS's traffic lights sit; 0 is 30. The title bar is twice as high.
	BarMid int
}

func (s Style) radius() int {
	if s.Radius <= 0 {
		return 14
	}
	return s.Radius
}

func (s Style) barMid() int {
	if s.BarMid <= 0 {
		return 30
	}
	return s.BarMid
}

func (s Style) class() string {
	name := s.Class
	if name == "" {
		name = mygo.App.Name()
	}
	var b strings.Builder
	for _, r := range strings.ToLower(name) {
		if r < unicode.MaxASCII && (unicode.IsLetter(r) || unicode.IsDigit(r)) {
			b.WriteRune(r)
		}
	}
	if b.Len() == 0 {
		return "chiyuki"
	}
	return b.String()
}

// OwnControls tells that the window draws its buttons itself: on Linux and
// Windows. macOS keeps its traffic lights.
var OwnControls = controls.Own

// Options are o with the frame of style s: the sidebar's material, and the
// title bar hidden, under the traffic lights on macOS and without its
// buttons elsewhere.
func Options(o mygo.WindowOptions, s Style) mygo.WindowOptions {
	o.Vibrancy = mygo.VibrancySidebar
	if runtime.GOOS == "linux" {
		// Frameless, as GTK draws a hidden title bar's window only where
		// the compositor leaves windows undecorated: KWin keeps its own
		// title bar, buttons and all, over the card's. A frameless window
		// on Wayland gets GTK's client-side shadow and resizing edges, and
		// KWin no title bar.
		o.Frameless = true
		o.AutoHideMenuBar = true
		return o
	}
	if OwnControls {
		o.TitleBarStyle = mygo.TitleBarHidden
		o.HideWindowButtons = true
		o.AutoHideMenuBar = true
		return o
	}
	o.TitleBarStyle = mygo.TitleBarHiddenInset
	o.TitleBarHeight = 2 * s.barMid()
	o.TrafficLightPosition = &mygo.Point{X: 18, Y: s.barMid() - 7}
	return o
}

// TrackSquare keeps *square set while w is maximized or in full screen,
// when the view draws it with square corners, and redraws w as it changes.
func TrackSquare(w *mygo.Window, square *bool) {
	*square = w.IsMaximized() || w.IsFullScreen()
	set := func(v bool) func() {
		return func() {
			*square = v
			w.Invalidate()
		}
	}
	w.OnMaximize(set(true))
	w.OnEnterFullScreen(set(true))
	w.OnUnmaximize(func() { *square = w.IsFullScreen(); w.Invalidate() })
	w.OnLeaveFullScreen(func() { *square = w.IsMaximized(); w.Invalidate() })
}
