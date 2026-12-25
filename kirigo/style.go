package kirigo

import (
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/Kasull-454/libchiyuki/kde"
)

// Style is how kiriGO draws its widgets, after a Qt application style: the
// shapes, outlines and tints. The colors stay the color scheme's.
type Style struct {
	// Name is the style's key in chiyukiappsrc's Style ("breeze").
	Name string
	// FrameRadius rounds cards, messages and the drawer's rows;
	// ButtonRadius buttons and the headers' tool buttons.
	FrameRadius, ButtonRadius float32
	// Selected tints the drawer's chosen row with the accent; Hovered and
	// Pressed tint rows and tool buttons under the pointer with the
	// scheme's hover color.
	Selected, Hovered, Pressed Tint
	// Frame is the alpha of the text in the outline of cards and buttons.
	Frame float32
	// CardShadow is the alpha of the cards' shadow; 0 is none.
	CardShadow float32
	// Message tints an InlineMessage with its kind's color.
	Message Tint
	// SelectedText writes the chosen row in the accent's text color, for
	// a Selected that fills it with the accent.
	SelectedText bool

	// DrawerOpacity, ViewOpacity and HeaderOpacity are the opacity of the
	// drawer's, the pages' and their headers' backgrounds: 1 is opaque.
	// Below 1 the window is translucent and KWin blurs behind it (package
	// glass); a window made while the style was opaque stays opaque.
	DrawerOpacity, ViewOpacity, HeaderOpacity float32
	// WindowRadius rounds a translucent window's corners.
	WindowRadius float32
}

// Translucent reports whether the style draws through the window.
func (s Style) Translucent() bool {
	return s.DrawerOpacity < 1 || s.ViewOpacity < 1 || s.HeaderOpacity < 1
}

// Tint is a highlight in one color: its fill's and its outline's alphas
// (an outline of 0 is none).
type Tint struct{ Fill, Outline float32 }

// paint tints e with color.
func (t Tint) paint(e ui.Element, color ui.Color) ui.Element {
	e.Background(color.Alpha(t.Fill))
	if t.Outline > 0 {
		e.Border(1, color.Alpha(t.Outline))
	}
	return e
}

// Breeze is Plasma 6's Breeze: 5-pixel corners, hairline outlines, and a
// translucent accent with an outline of the accent for what is chosen and
// what is under the pointer.
var Breeze = Style{
	Name:         "breeze",
	FrameRadius:  5,
	ButtonRadius: 5,
	Selected:     Tint{Fill: 0.3, Outline: 0.85},
	Hovered:      Tint{Fill: 0.12, Outline: 0.5},
	Pressed:      Tint{Fill: 0.25, Outline: 0.8},
	Frame:        0.25,
	CardShadow:   0.1,
	Message:      Tint{Fill: 0.16, Outline: 0.55},

	DrawerOpacity: 1, ViewOpacity: 1, HeaderOpacity: 1,
}

// Darkly is the Darkly style with options d (darklyrc): corners of its
// radius, the chosen row filled with the accent, tints without outlines,
// cards with a shadow, and its sidebar's, view's and tool bars' opacity.
func Darkly(d kde.Darkly) Style {
	r := float32(d.CornerRadius)
	return Style{
		Name:         "darkly",
		FrameRadius:  r,
		ButtonRadius: max(r-2, 0), // inside Darkly's 2-pixel frame
		Selected:     Tint{Fill: 1},
		Hovered:      Tint{Fill: 0.2},
		Pressed:      Tint{Fill: 0.35},
		Frame:        0.25,
		CardShadow:   0.2,
		Message:      Tint{Fill: 0.2},
		SelectedText: true,

		DrawerOpacity: float32(d.SidebarOpacity) / 100,
		ViewOpacity:   float32(d.ViewOpacity) / 100,
		HeaderOpacity: float32(d.ToolBarOpacity) / 100,
		WindowRadius:  r,
	}
}

// Styles are the styles kiriGO has, by their key, made from the settings.
var Styles = map[string]func(kde.Settings) Style{
	Breeze.Name: func(kde.Settings) Style { return Breeze },
	"darkly":    func(s kde.Settings) Style { return Darkly(s.Darkly) },
}

// StyleFor is the style of app (its identifier, or its name) in the
// settings s: chiyukiappsrc's Style, else the one of Plasma's application
// style's name, else Breeze.
func StyleFor(s kde.Settings, app string) Style {
	if f, ok := Styles[s.Prefs(app).Style]; ok {
		return f(s)
	}
	if f, ok := Styles[strings.ToLower(s.WidgetStyle)]; ok {
		return f(s)
	}
	return Breeze
}

// Theme is a copy of t, MyGO's theme for its own widgets, in the style.
func (s Style) Theme(t *ui.Theme) *ui.Theme {
	c := *t
	c.Radius = s.ButtonRadius
	c.Border = c.Text.Alpha(s.Frame)
	return &c
}

// card styles e as a card on the view.
func (s Style) card(e ui.Element, p Palette) ui.Element {
	e.Radius(s.FrameRadius).Background(p.Window.Mix(p.View, 0.5)).Border(1, p.Text.Alpha(s.Frame*0.6))
	if s.CardShadow > 0 {
		e.Shadow(0, 1, 3, 0, ui.RGBA(0, 0, 0, s.CardShadow))
	}
	return e
}
