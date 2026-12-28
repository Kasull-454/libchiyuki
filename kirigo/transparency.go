package kirigo

import (
	"github.com/egoist/mygo"

	"github.com/Kasull-454/libchiyuki/kde"
)

// The window's transparency, apart from the style's shapes: the system's
// (the style's opacities, KWin's blur), or opaque, as the app or the user
// chooses it (kde.SetTransparency, chiyukiappsrc Transparency=). Opaque,
// every surface is full and the style's lights are off, at the next frame;
// a window made while the choice was opaque is made opaque, and asks KWin
// for no blur.

// Opaque is the style with every surface full and no lights: its shapes,
// colors and fonts kept.
func (s Style) Opaque() Style {
	s.DrawerOpacity, s.ViewOpacity, s.HeaderOpacity = 1, 1, 1
	s.Lights = [2]Light{}
	return s
}

// withTransparency is the style as transparency t has it.
func withTransparency(s Style, t kde.Transparency) Style {
	if t == kde.TransparencyOpaque {
		return s.Opaque()
	}
	return s
}

// rawStyle is the style before the transparency chosen: the app's, else
// the user's or Plasma's.
func (a *App) rawStyle() Style {
	if a.Style != nil {
		return *a.Style
	}
	id := a.AppID
	if id == "" {
		id = mygo.App.Name()
	}
	return StyleFor(kde.Current(), id)
}

// syncBlur asks KWin to blur behind a translucent window, or not, as the
// transparency chosen now says.
func (a *App) syncBlur() {
	if a.glass != nil {
		a.glass.SetBlurBehind(kde.Current().Transparency != kde.TransparencyOpaque)
	}
}

// NeedsRestartForTransparency reports whether the window would be
// translucent but cannot be until the app starts again: it was made
// opaque, as the transparency was then, and the choice is now the
// system's with a translucent style. An app shows "from the next start"
// beside its choice then.
func (a *App) NeedsRestartForTransparency() bool {
	return a.Window != nil && a.glass == nil && !a.seeThrough &&
		kde.Current().Transparency != kde.TransparencyOpaque && a.rawStyle().Translucent()
}
