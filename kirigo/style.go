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
	// glass); a window made while the style was opaque stays opaque, until
	// the app starts again (App.NeedsRestartForTransparency). The
	// transparency chosen apart from the style (kde.SetTransparency,
	// chiyukiappsrc Transparency=opaque) makes them all 1.
	DrawerOpacity, ViewOpacity, HeaderOpacity float32
	// WindowRadius rounds a translucent window's corners.
	WindowRadius float32

	// The traits below are off at zero, so that a style that does not set
	// them draws as before.

	// Accent, where HasAccent, is the style's own accent in place of the
	// scheme's, as Aurora brightens it.
	Accent    ui.Color
	HasAccent bool
	// HoverTone tints rows and tool buttons under the pointer with the
	// text's color, a tone, rather than the scheme's hover color.
	HoverTone bool
	// SelectedWhite writes the chosen row in white (over SelectedText).
	SelectedWhite bool
	// ButtonVeil and CardVeil are the alpha of a white veil that is the
	// face of buttons and of cards, in place of their colors; CardEdge the
	// alpha of a white hairline round the cards, in place of the outline.
	ButtonVeil, CardVeil, CardEdge float32
	// Seamless leaves out the lines between headers, pages and drawer:
	// a page's header has the page's own background, and pages and drawer
	// part by tone alone.
	Seamless bool
	// Lights are glows of color in the window's top corners, under the
	// pages: they show where those are translucent.
	Lights [2]Light
}

// Light is a glow from a top corner of the window, fading out across it.
type Light struct {
	// Color is the light's, with its strength as alpha; 0 is none.
	Color ui.Color
	// Right puts it in the top right corner, else the top left.
	Right bool
}

// accent is the style's accent on palette p.
func (s Style) accent(p Palette) ui.Color {
	if s.HasAccent {
		return s.Accent
	}
	return p.Accent
}

// separator is the color of the lines between headers, pages and drawer.
func (s Style) separator(p Palette) ui.Color {
	if s.Seamless {
		return ui.Transparent
	}
	return p.Separator
}

// hover is the color of the tints under the pointer.
func (s Style) hover(p Palette) ui.Color {
	if s.HoverTone {
		return p.Text
	}
	return p.Hover
}

// selectedText is the color of the chosen row's text.
func (s Style) selectedText(p Palette) ui.Color {
	switch {
	case s.SelectedWhite:
		return ui.Hex("#ffffff")
	case s.SelectedText:
		return p.AccentText
	}
	return p.Text
}

// lights draws the style's lights over the whole of its parent, which
// should come before what goes over them.
func (s Style) lights(c *ui.Context) {
	for i, l := range s.Lights {
		if l.Color.A == 0 {
			continue
		}
		angle := float32(135) // from the top left down to the right
		if l.Right {
			angle = 225
		}
		full := l.Color
		ui.Box(c.Key([2]string{"kirigo-light-l", "kirigo-light-r"}[i])).Absolute().Top(0).Left(0).Fill().PassThrough(). // the pointer goes to the pages
																LinearGradient(ui.LinearGradient{Angle: angle, Oklab: true, Stops: []ui.GradientStop{
				{Color: full, At: 0},
				{Color: full.Alpha(float32(full.A) / 255 * 0.46), At: 0.3},
				{Color: full.Alpha(0), At: 0.65},
			}})
	}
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
	"aurora":    Aurora,
}

// StyleFor is the style of app (its identifier, or its name) in the
// settings s: chiyukiappsrc's Style, else the one like Plasma's
// application style (Darkly; Breeze NG in its Aurora look), else Breeze.
func StyleFor(s kde.Settings, app string) Style {
	if f, ok := Styles[s.Prefs(app).Style]; ok {
		return f(s)
	}
	switch strings.ToLower(s.WidgetStyle) {
	case "darkly":
		return Darkly(s.Darkly)
	case "breezeng":
		if s.BreezeNG.Variant == "aurora" {
			return Aurora(s)
		}
	}
	return Breeze
}

// Theme is a copy of t, MyGO's theme for its own widgets, in the style.
func (s Style) Theme(t *ui.Theme) *ui.Theme {
	c := *t
	c.Radius = s.ButtonRadius
	c.Border = c.Text.Alpha(s.Frame)
	if s.ButtonVeil > 0 {
		white := ui.Hex("#ffffff")
		c.Surface = white.Alpha(s.ButtonVeil)
		c.SurfaceHover = white.Alpha(min(s.ButtonVeil*1.5, 1))
		c.SurfacePressed = white.Alpha(min(s.ButtonVeil*2, 1))
	}
	if s.HasAccent {
		c.Accent = s.Accent
		c.AccentHover = s.Accent.Mix(ui.Hex("#ffffff"), 0.12)
		c.AccentPressed = s.Accent.Mix(c.Background, 0.2)
		c.Focus = s.Accent
		c.Selection = s.Accent.Alpha(0.35)
	}
	return &c
}

// card styles e as a card on the view.
func (s Style) card(e ui.Element, p Palette) ui.Element {
	e.Radius(s.FrameRadius)
	if s.CardVeil > 0 {
		white := ui.Hex("#ffffff")
		e.Background(white.Alpha(s.CardVeil)).Border(1, white.Alpha(s.CardEdge))
	} else {
		e.Background(p.Window.Mix(p.View, 0.5)).Border(1, p.Text.Alpha(s.Frame*0.6))
	}
	if s.CardShadow > 0 {
		e.Shadow(0, 1, 3, 0, ui.RGBA(0, 0, 0, s.CardShadow))
	}
	return e
}
