package kde

import (
	"strings"
	"sync"
)

// Transparency is how see-through the windows of kiriGO apps are, apart
// from their style's shapes: the system's (the style's opacities, KWin's
// blur behind them), or opaque. A later value may carry an opacity of the
// user's (0.5 to 1); the type leaves room for it.
type Transparency int

const (
	// TransparencySystem is the style's, as Plasma's style has it
	// (darklyrc, breezengrc): the zero value, as before.
	TransparencySystem Transparency = iota
	// TransparencyOpaque draws every surface full, with no glows, and asks
	// KWin for no blur.
	TransparencyOpaque
)

// TransparencyUnset, given to SetTransparency, goes back to the user's
// choice (chiyukiappsrc) and the system's: the app no longer chooses.
const TransparencyUnset Transparency = -1

// String is the value chiyukiappsrc writes: "system" or "opaque".
func (t Transparency) String() string {
	switch t {
	case TransparencyOpaque:
		return "opaque"
	case TransparencyUnset:
		return "unset"
	}
	return "system"
}

// ParseTransparency reads a value of chiyukiappsrc's Transparency key.
func ParseTransparency(v string) (Transparency, bool) {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "system":
		return TransparencySystem, true
	case "opaque":
		return TransparencyOpaque, true
	}
	return TransparencySystem, false
}

// FromSystem is the source of a choice no one made: the system's.
const FromSystem = "system"

var appTransparency struct {
	sync.Mutex
	set bool
	t   Transparency
}

// SetTransparency makes t the transparency of the app's kiriGO windows,
// over the user's choice in chiyukiappsrc ([App][id] Transparency=, then
// [General]) and the system's; TransparencyUnset goes back to them. It is
// safe from any goroutine; Current has it at once, so the app's next frame
// does: call Window.Invalidate for it.
//
// A window made opaque stays opaque until the app starts again: its
// surface has no transparency to give back (kirigo's
// App.NeedsRestartForTransparency tells).
func SetTransparency(t Transparency) {
	appTransparency.Lock()
	appTransparency.set = t != TransparencyUnset
	appTransparency.t = t
	appTransparency.Unlock()
	Refresh()
}

// applyTransparency puts the transparency chosen in s, by precedence: the
// app's, the user's for the app, the user's for every app, the system's.
func applyTransparency(s *Settings) {
	appTransparency.Lock()
	set, own := appTransparency.set, appTransparency.t
	appTransparency.Unlock()
	appScheme.Lock()
	id := appScheme.appID
	appScheme.Unlock()
	s.Transparency, s.TransparencyFrom = TransparencySystem, FromSystem
	if set {
		s.Transparency, s.TransparencyFrom = own, FromApp
		return
	}
	if t, ok := ParseTransparency(s.Prefs(id).Transparency); ok {
		s.Transparency, s.TransparencyFrom = t, FromPrefs
	}
}
