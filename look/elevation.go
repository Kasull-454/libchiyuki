package look

// The surfaces follow kero (MIT): https://github.com/egoist/kero

import (
	"time"

	"github.com/egoist/mygo/ui"
)

// Surfaces stand out by their color and an edge, crisp, on whole pixels.

// Raised lifts a surface off what is under it a little: the card, the
// selected row, buttons.
func Raised(e ui.Element, pal Colors) ui.Element {
	p := pal.Look()
	if p.Dark {
		return DarkShadow(LitEdge(e, p))
	}
	return e.Shadow(0, 1, 2, 0, p.CardShadow).Shadow(0, 1, 6, 0, p.CardShadow2)
}

// Paned edges a pane's card flat on the wash: in the light a hairline and
// no shadow; in the dark, as Raised.
func Paned(e ui.Element, pal Colors) ui.Element {
	if pal.Look().Dark {
		return Raised(e, pal)
	}
	return e.Border(0.5, ui.RGBA(0, 0, 0, 0.106)).InsetShadow(0, 0, 0, 0.5, ui.RGBA(0, 0, 0, 0.063))
}

// Chosen lifts the chosen row of a list a hair.
func Chosen(e ui.Element, pal Colors) ui.Element {
	if pal.Look().Dark {
		return Raised(e, pal)
	}
	return e.Shadow(0, 0, 0, 0.5, ui.RGBA(0, 0, 0, 0.06)).Shadow(0, 0.5, 2, 0, ui.RGBA(0, 0, 0, 0.05))
}

// Floating lifts a surface above the window: dialogs.
func Floating(e ui.Element, pal Colors) ui.Element {
	p := pal.Look()
	if p.Dark {
		return DarkShadow(LitEdge(e, p)).Shadow(0, 16, 40, 0, p.FloatShadow)
	}
	return e.Shadow(0, 1, 3, 0, p.CardShadow).Shadow(0, 16, 40, 0, p.FloatShadow)
}

// LitEdge draws a dark surface's edge as if lit from above.
func LitEdge(e ui.Element, pal Colors) ui.Element {
	p := pal.Look()
	return e.Border(1, p.Text.Alpha(0.12)).BorderLinearGradient(ui.LinearGradient{
		Angle: 180, From: p.Text.Alpha(0.18), To: p.Text.Alpha(0.06),
	})
}

// DarkShadow is a surface shadow in the dark: three tight layers.
func DarkShadow(e ui.Element) ui.Element {
	return e.Shadow(0, 1, 1, 0, ui.RGBA(0, 0, 0, 0.2)).Shadow(0, 2, 2, -1, ui.RGBA(0, 0, 0, 0.2)).Shadow(0, 4, 6, -3, ui.RGBA(0, 0, 0, 0.24))
}

// Face styles a control's face.
func Face(e ui.Element, pal Colors, bg ui.Color) ui.Element {
	p := pal.Look()
	e.Background(bg)
	if p.ControlShadow {
		return e.Shadow(0, 0.5, 1.5, 0, ui.RGBA(0, 0, 0, 0.13)).Shadow(0, 0, 0, 0.5, ui.RGBA(0, 0, 0, 0.05))
	}
	return DarkShadow(LitEdge(e, p))
}

// FieldFace styles an input: a crisp hairline edge on the control's
// color, where a raised control's edge would blur.
func FieldFace(e ui.Element, pal Colors) ui.Element {
	p := pal.Look()
	edge := p.Text.Alpha(0.12)
	if p.Dark {
		edge = p.Text.Alpha(0.16)
	}
	return e.Background(p.Control).Border(1, edge)
}

// FocusEdge marks the input of a field with the keyboard's focus.
func FocusEdge(e ui.Element, focused bool, pal Colors) ui.Element {
	if focused {
		e.Border(1, pal.Look().Accent.Alpha(0.65))
	}
	return e
}

// Button is a raised surface, or the accent's for the primary one; keys
// are its shortcut, shown after the label. It reports a click.
func Button(c *ui.Context, key, label, keys string, primary bool, pal Colors) bool {
	return SizedButton(c, key, label, keys, primary, 30, 8, pal, false)
}

// DefaultButton is Button, focused when its dialog first appears, so that
// Return presses it.
func DefaultButton(c *ui.Context, key, label, keys string, primary bool, pal Colors) bool {
	return SizedButton(c, key, label, keys, primary, 30, 8, pal, true)
}

// SizedButton is Button of a height and a radius, focused at first with
// focus.
func SizedButton(c *ui.Context, key, label, keys string, primary bool, height, radius float32, pal Colors, focus bool) bool {
	p := pal.Look()
	b := ui.ButtonBase(c.Key(key)).Height(height).Padding(0, 14).Gap(8).Radius(radius).AlignItems(ui.Center).
		Label(label).Cursor(ui.CursorPointer)
	if focus {
		b.AutoFocus()
	}
	bg, fg := p.Control, p.Text
	if primary {
		bg, fg = p.Accent, ui.Hex("#ffffff")
	}
	switch {
	case b.Pressed():
		bg = bg.Mix(ui.Hex("#000000"), 0.08)
	case b.Hovered() && primary:
		bg = bg.Mix(ui.Hex("#ffffff"), 0.08)
	case b.Hovered():
		bg = p.ControlHover
	}
	Face(b, p, b.AnimateColor("bg", bg, ui.Animation{Duration: 90 * time.Millisecond})).TextColor(fg)
	b.Children(func() {
		ui.Text(c, label).FontSize(13).FontWeight(500).SingleLine()
		if keys != "" {
			ui.Text(c, keys).FontSize(12).TextColor(fg.Alpha(0.55)).SingleLine()
		}
	})
	return b.Clicked()
}

// DangerButton is a button for what cannot be undone.
func DangerButton(c *ui.Context, key, label string, pal Colors) bool {
	p := pal.Look()
	b := ui.ButtonBase(c.Key(key)).Height(30).Padding(0, 14).Radius(8).AlignItems(ui.Center).
		Label(label).Cursor(ui.CursorPointer)
	bg := p.Danger
	if b.Pressed() {
		bg = bg.Mix(ui.Hex("#000000"), 0.10)
	} else if b.Hovered() {
		bg = bg.Mix(ui.Hex("#ffffff"), 0.08)
	}
	Face(b, p, b.AnimateColor("bg", bg, ui.Animation{Duration: 90 * time.Millisecond})).TextColor(ui.Hex("#ffffff"))
	b.Children(func() { ui.Text(c, label).FontSize(13).FontWeight(500).SingleLine() })
	return b.Clicked()
}

// Toggle is SiC-tty's switch: a track that shows on and off alike, the
// accent's when on, with a knob that springs across.
func Toggle(c *ui.Context, on *bool, pal Colors) ui.Element {
	p := pal.Look()
	sw := ui.SwitchBase(c, on).Size(38, 22).Radius(11).Padding(2).Shrink(0).Cursor(ui.CursorPointer)
	track := p.Text.Alpha(0.14)
	if p.Dark {
		track = ui.RGBA(255, 255, 255, 0.2)
	}
	if *on {
		track = p.Accent
	}
	knob := float32(0)
	if *on {
		knob = 16
	}
	sw.Background(sw.AnimateColor("track", track, ui.Animation{Duration: 150 * time.Millisecond}))
	x := sw.AnimateTo("knob", knob, ui.Animation{Spring: ui.SpringOptions{Duration: 260 * time.Millisecond, Bounce: 0.15}})
	sw.Children(func() {
		ui.Box(c).Size(18, 18).Radius(9).Background(ui.Hex("#ffffff")).Translate(x, 0).
			Shadow(0, 1, 2, 0, ui.RGBA(0, 0, 0, 0.22)).Shadow(0, 0, 0, 0.5, ui.RGBA(0, 0, 0, 0.06))
	})
	return sw
}

// IconFor gives the icon a quiet icon button shows for an app's own icon
// at size pixels: an app that follows the icon theme sets it to its
// mapping (as controls.ThemeIcon by name); nil shows the app's icon.
var IconFor func(svg *ui.SVG, size int) *ui.SVG

// IconButton is a quiet square button with an icon, as in a toolbar, with
// label as its tooltip; fn runs when it is clicked.
func IconButton(c *ui.Context, key string, svg *ui.SVG, label string, pal Colors, fn func()) {
	b := QuietIconButton(c, key, svg, label, pal)
	b.Tooltip(label)
	if b.Clicked() {
		fn()
	}
}

// PlainIconButton is IconButton without a tooltip.
func PlainIconButton(c *ui.Context, key string, svg *ui.SVG, label string, pal Colors, fn func()) {
	b := QuietIconButton(c, key, svg, label, pal)
	if b.Clicked() {
		fn()
	}
}

// QuietIconButton is the button of IconButton, for its caller to query.
func QuietIconButton(c *ui.Context, key string, svg *ui.SVG, label string, pal Colors) ui.Element {
	p := pal.Look()
	b := ui.ButtonBase(c.Key(key)).Size(28, 26).Radius(6).Center().TextColor(p.TextMuted).
		Label(label).Cursor(ui.CursorPointer)
	if b.Pressed() {
		b.Background(p.RowHover.Alpha(0.12))
	} else if b.Hovered() {
		b.Background(p.RowHover)
		b.TextColor(p.Text)
	}
	if IconFor != nil {
		svg = IconFor(svg, 16)
	}
	b.Children(func() { ui.Icon(c, svg).Size(16, 16) })
	return b
}
