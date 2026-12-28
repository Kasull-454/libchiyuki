//go:build linux && (amd64 || arm64)

package frame

import (
	"github.com/egoist/mygo"

	"github.com/Kasull-454/libchiyuki/internal/gtk"
)

// On Linux MyGO rounds no window: a frameless one gets the GTK theme's
// corners, and GTK3 does not clip the GL area that draws the content to
// them. The windows are transparent instead, and the view draws their
// rounded shape; GTK decorates them still, for the shadow and the edges
// that resize, with that radius and nothing painted under the view
// (internal/gtk, as package glass).

var rounds bool

// Rounds tells that the windows are transparent and the view draws their
// rounded shape (and their square one while TrackSquare says so).
func Rounds() bool { return rounds }

// New makes a window with Options(o, s), rounded as the card. It shows it
// unless o.Hidden. Call it on the main thread, once the app is ready.
func New(o mygo.WindowOptions, s Style) *mygo.Window {
	o = Options(o, s)
	show := !o.Hidden
	class := s.class()
	ok := gtk.Style(class, s.radius())
	if ok {
		o.Transparent = true
		o.Hidden = true
		rounds = true
	}
	w := mygo.NewWindow(o)
	if !ok {
		return w
	}
	gtk.Decorate(w.NativeHandle(), class)
	if show {
		w.Show()
	}
	return w
}
