// Package plasma gives a MyGO app KDE Plasma's colors: the color scheme
// and the accent of System Settings, as MyGO colors and as a ui.Theme for
// MyGO's own widgets. They follow the settings while the app runs (read
// again only when kdeglobals changes, so cheap to ask every frame).
//
// Outside Plasma the palette is Breeze's, and Accent reports none.
package plasma

import (
	"sync"

	"github.com/egoist/mygo/ui"

	"github.com/Kasull-454/libchiyuki/kde"
)

// Palette is the color scheme in MyGO colors.
type Palette struct {
	Dark                                   bool
	Window, Text, MutedText                ui.Color
	View, ViewText                         ui.Color
	Header, HeaderText                     ui.Color
	Button, ButtonText                     ui.Color
	Accent, AccentText                     ui.Color
	Negative, Neutral, Positive, Link      ui.Color
	Separator, Hover, Focus, Tooltip, Tint ui.Color
}

func rgb(c kde.RGB) ui.Color { return ui.RGB(c.R, c.G, c.B) }

// PaletteOf is the palette of KDE settings: their color scheme, with
// their accent where they have one.
func PaletteOf(s kde.Settings) Palette {
	k := s.Scheme
	p := Palette{
		Dark:   k.Dark(),
		Window: rgb(k.Window), Text: rgb(k.WindowText), MutedText: rgb(k.InactiveText),
		View: rgb(k.View), ViewText: rgb(k.ViewText),
		Header: rgb(k.Header), HeaderText: rgb(k.HeaderText),
		Button: rgb(k.Button), ButtonText: rgb(k.ButtonText),
		Accent: rgb(k.Selection), AccentText: rgb(k.SelectionText),
		Negative: rgb(k.Negative), Neutral: rgb(k.Neutral), Positive: rgb(k.Positive), Link: rgb(k.Link),
		Hover: rgb(k.Hover), Focus: rgb(k.Focus), Tooltip: rgb(k.Tooltip),
	}
	if s.HasAccent {
		p.Accent = rgb(s.Accent)
	}
	p.Separator = p.Text.Alpha(0.12)
	p.Tint = p.Text.Alpha(0.07)
	return p
}

var cache struct {
	sync.Mutex
	settings kde.Settings
	palette  Palette
	theme    *ui.Theme
	read     bool
}

func current() (Palette, *ui.Theme) {
	s := kde.Current()
	cache.Lock()
	defer cache.Unlock()
	if !cache.read || !s.Equal(cache.settings) {
		cache.settings, cache.read = s, true
		cache.palette = PaletteOf(s)
		cache.theme = cache.palette.Theme()
	}
	return cache.palette, cache.theme
}

// Current is the palette of the settings now.
func Current() Palette {
	p, _ := current()
	return p
}

// CurrentTheme is the MyGO theme of the settings now: give it to
// Context.SetTheme at the start of a view. It is the same value while the
// settings stay the same; do not change it.
func CurrentTheme() *ui.Theme {
	_, t := current()
	return t
}

// Accent is the accent color of System Settings (kdeglobals' AccentColor,
// or the color scheme's selection), and whether Plasma has one.
func Accent() (ui.Color, bool) {
	s := kde.Current()
	switch {
	case s.HasAccent:
		return rgb(s.Accent), true
	case s.Plasma:
		return rgb(s.Scheme.Selection), true
	}
	return ui.Color{}, false
}

// WithAccent is a copy of t with Plasma's accent, for an app that keeps its
// own colors but follows the accent: its primary buttons, checked
// controls, selection and focus ring. Where Plasma has no accent it is t.
func WithAccent(t *ui.Theme) *ui.Theme {
	a, ok := Accent()
	if !ok || t == nil {
		return t
	}
	c := *t
	c.Accent = a
	c.AccentHover = a.Mix(c.AccentText, 0.12)
	c.AccentPressed = a.Mix(c.Background, 0.2)
	c.AccentText = textOn(a)
	c.Selection = a.Alpha(0.35)
	c.Focus = a
	return &c
}

// textOn is white or black, whichever reads on c.
func textOn(c ui.Color) ui.Color {
	if 299*int(c.R)+587*int(c.G)+114*int(c.B) > 150000 {
		return ui.RGB(0, 0, 0)
	}
	return ui.RGB(255, 255, 255)
}

// Theme is MyGO's theme for the palette, so that MyGO's own widgets
// (buttons, switches, sliders…) wear the color scheme.
func (p Palette) Theme() *ui.Theme {
	var t ui.Theme
	if p.Dark {
		t = *ui.DarkTheme()
	} else {
		t = *ui.LightTheme()
	}
	t.Dark = p.Dark
	t.Background = p.Window
	t.Surface = p.Button
	t.SurfaceHover = p.Button.Mix(p.Hover, 0.18)
	t.SurfacePressed = p.Button.Mix(p.Hover, 0.32)
	t.Border = p.Text.Alpha(0.2)
	t.Text = p.Text
	t.TextMuted = p.MutedText
	t.Accent = p.Accent
	t.AccentHover = p.Accent.Mix(p.AccentText, 0.12)
	t.AccentPressed = p.Accent.Mix(p.Window, 0.2)
	t.AccentText = p.AccentText
	t.Danger = p.Negative
	t.Warning = p.Neutral
	t.Success = p.Positive
	t.Selection = p.Accent.Alpha(0.35)
	t.Focus = p.Focus
	t.Inverse = p.Tooltip
	t.InverseText = p.Text
	t.Scrollbar = p.Text.Alpha(0.3)
	t.Radius = 6
	return &t
}
