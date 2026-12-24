// Package look is the look of Chiyuki apps (SiC-tty, Beauty BlackBird,
// Moissanite Tuner): SiC-tty's "dusk" palette and wash, a pink near
// Chiyuki's accent or Plasma's accent where it has one, the MyGO theme of
// a palette, and kero's surfaces (elevation.go). The palette and the wash
// follow kero (MIT): https://github.com/egoist/kero.
//
// An app with palettes of its own (SiC-tty's themes) embeds Palette in its
// palette type: the surfaces take any palette that does (Colors).
package look

import (
	"math"
	"runtime"
	"sync"

	"github.com/egoist/mygo/ui"

	"github.com/Kasull-454/libchiyuki/kde"
)

// Palette is the colors of an appearance.
type Palette struct {
	Dark bool

	Text, TextMuted, TextFaint    ui.Color
	RowHover, RowSelected         ui.Color
	Card, CardShadow, CardShadow2 ui.Color
	FloatShadow                   ui.Color
	Control, ControlHover         ui.Color
	ControlShadow                 bool
	Divider, Chip                 ui.Color
	Attention, Danger, Accent, OK ui.Color
	Overlay, Popover              ui.Color
}

// Look gives the palette of a type that embeds Palette, as the surfaces
// take it.
func (p *Palette) Look() *Palette { return p }

// Colors is a palette: a *Palette, or a type that embeds Palette.
type Colors interface{ Look() *Palette }

// Look is the window's colors in one appearance: its palette, and the
// wash the window shows (Base, with Glow over it).
type Look struct {
	Pal        *Palette
	Base, Glow ui.LinearGradient
}

const (
	themeHue  = 315
	themeTint = 1
	accentHue = 315
)

var washLight = []string{"#e7e4f2", "#f2e8f2", "#f7ede9", "#f6eee4"}

// looks are the two appearances with the accent they were built with:
// Plasma's where it has one, else Chiyuki's pink. They are built again when
// Plasma's accent changes.
var looks struct {
	sync.Mutex
	accent    kde.RGB
	hasAccent bool
	built     bool
	l         [2]*Look
}

// For is the look of the window's appearance (light or dark, as the
// frame's theme), with Plasma's accent where it has one.
func For(c *ui.Context) *Look {
	s := kde.Current()
	has := s.Plasma && s.HasAccent
	looks.Lock()
	defer looks.Unlock()
	if !looks.built || has != looks.hasAccent || (has && s.Accent != looks.accent) {
		var acc *ui.Color
		if has {
			a := ui.RGB(s.Accent.R, s.Accent.G, s.Accent.B)
			acc = &a
		}
		looks.l = [2]*Look{Build(false, acc), Build(true, acc)}
		looks.accent, looks.hasAccent, looks.built = s.Accent, has, true
	}
	if c.Theme().Dark {
		return looks.l[1]
	}
	return looks.l[0]
}

// PaletteFor is For's palette.
func PaletteFor(c *ui.Context) *Palette { return For(c).Pal }

// Build builds an appearance; plasma is Plasma's accent, nil for
// Chiyuki's pink.
func Build(dark bool, plasma *ui.Color) *Look {
	tint := func(l, c float32) ui.Color { return ui.Oklch(l, c*themeTint, themeHue) }
	white := ui.Hex("#ffffff")
	var p Palette
	var bg, fg, accent ui.Color
	if dark {
		bg, fg = tint(0.255, 0.02), tint(0.92, 0.015)
		accent = ui.Oklch(0.75, 0.12, accentHue)
		p = Palette{
			Dark:        true,
			RowHover:    ui.RGBA(255, 255, 255, 0.05),
			RowSelected: ui.RGBA(255, 255, 255, 0.10),
			CardShadow:  ui.RGBA(0, 0, 0, 0.35), CardShadow2: ui.RGBA(0, 0, 0, 0.2),
			FloatShadow: ui.RGBA(0, 0, 0, 0.45),
			Control:     ui.Hex("#404047"), ControlHover: ui.Hex("#4a4a52"),
			Divider: ui.RGBA(255, 255, 255, 0.07), Chip: ui.RGBA(255, 255, 255, 0.07),
			Attention: ui.Hex("#f0a33a"), Danger: ui.Hex("#ff6961"), OK: ui.Hex("#6fd27c"),
			Overlay: ui.RGBA(0, 0, 0, 0.35),
		}
		p.Popover = bg.Mix(white, 0.04)
	} else {
		bg, fg = tint(0.978, 0.012), tint(0.28, 0.03)
		accent = ui.Oklch(0.56, 0.115, accentHue)
		p = Palette{
			RowHover:   ui.RGBA(0, 0, 0, 0.04),
			CardShadow: ui.RGBA(0, 0, 0, 0.07), CardShadow2: ui.RGBA(0, 0, 0, 0.035),
			FloatShadow: ui.RGBA(20, 20, 40, 0.14),
			Control:     ui.Hex("#ffffff"), ControlHover: ui.Hex("#f7f7f9"), ControlShadow: true,
			Divider: ui.RGBA(0, 0, 0, 0.06), Chip: ui.RGBA(0, 0, 0, 0.045),
			Attention: ui.Hex("#c27b0f"), Danger: ui.Hex("#d93a35"), OK: ui.Hex("#3a8f47"),
			Overlay: ui.RGBA(10, 10, 30, 0.12),
		}
		p.RowSelected = bg.Mix(white, 0.5)
		p.Popover = bg.Mix(white, 0.6)
	}
	p.Card = bg
	p.Text, p.TextMuted, p.TextFaint = fg, fg.Mix(bg, 0.38), fg.Mix(bg, 0.56)
	if plasma != nil {
		// Plasma's hue and chroma at Chiyuki's lightness, so that the text
		// on the accent reads the same whatever the accent's lightness.
		_, ch, h := Oklch(*plasma)
		l := float32(0.56)
		if dark {
			l = 0.75
		}
		accent = ui.Oklch(l, min(ch, 0.16), h)
	}
	p.Accent = accent
	l := &Look{Pal: &p}
	if dark {
		l.Base = ui.LinearGradient{Angle: 180, Oklab: true, Stops: DarkWash(washLight)}
		l.Glow = Glow(accent.Alpha(0.2))
	} else {
		l.Base = ui.LinearGradient{Angle: 180, Oklab: true, Stops: LightWash(washLight)}
		l.Glow = Glow(ui.RGBA(245, 219, 229, 0.62))
		if plasma != nil {
			l.Glow = Glow(accent.Mix(white, 0.82).Alpha(0.62))
		}
	}
	return l
}

// LightWash is a wash through hexes, top to bottom.
func LightWash(hexes []string) []ui.GradientStop {
	stops := make([]ui.GradientStop, len(hexes))
	for i, h := range hexes {
		stops[i] = ui.GradientStop{Color: ui.Hex(h), At: float32(i) / float32(len(hexes)-1)}
	}
	return stops
}

// DarkWash darkens a light wash into a dark one of the same hues.
func DarkWash(hexes []string) []ui.GradientStop {
	stops := make([]ui.GradientStop, 3)
	for i := range stops {
		src := hexes[i*(len(hexes)-1)/2]
		_, chroma, hue := Oklch(ui.Hex(src))
		chroma = min(chroma*2.2, 0.045)
		l := 0.145 + float32(i)*0.008
		stops[i] = ui.GradientStop{Color: ui.Oklch(l, chroma, hue), At: float32(i) / 2}
	}
	return stops
}

// Glow is a corner glow of c, fading out halfway across.
func Glow(c ui.Color) ui.LinearGradient {
	return ui.LinearGradient{Angle: 225, Oklab: true, Stops: []ui.GradientStop{{Color: c, At: 0}, {Color: c.Alpha(0), At: 0.5}}}
}

// Oklch returns a color's lightness, chroma and hue, as CSS's oklch().
func Oklch(c ui.Color) (l, ch, h float32) {
	lin := func(v uint8) float64 {
		x := float64(v) / 255
		if x <= 0.04045 {
			return x / 12.92
		}
		return math.Pow((x+0.055)/1.055, 2.4)
	}
	r, g, b := lin(c.R), lin(c.G), lin(c.B)
	lc := math.Cbrt(0.4122214708*r + 0.5363325363*g + 0.0514459929*b)
	mc := math.Cbrt(0.2119034982*r + 0.6806995451*g + 0.1073969566*b)
	sc := math.Cbrt(0.0883024619*r + 0.2817188376*g + 0.6299787005*b)
	L := 0.2104542553*lc + 0.7936177850*mc - 0.0040720468*sc
	A := 1.9779984951*lc - 2.4285922050*mc + 0.4505937099*sc
	B := 0.0259040371*lc + 0.7827717662*mc - 0.8086757660*sc
	hue := math.Mod(math.Atan2(B, A)*180/math.Pi+360, 360)
	return float32(L), float32(math.Hypot(A, B)), float32(hue)
}

// FontFamily is the desktop's interface font: "" (the system's) but on
// Windows.
func FontFamily() string {
	if runtime.GOOS == "windows" {
		return "Segoe UI, sans-serif"
	}
	return ""
}

// Theme is the MyGO theme of a palette: its colors and accent, one radius
// for the controls, and the desktop's interface font.
func Theme(c *ui.Context, pal Colors) *ui.Theme {
	p := pal.Look()
	t := *c.Theme()
	t.Background = p.Popover
	t.Text = p.Text
	t.TextMuted = p.TextMuted
	t.Accent = p.Accent
	t.AccentText = ui.Hex("#ffffff")
	t.Danger = p.Danger
	t.Warning = p.Attention
	t.Success = p.OK
	t.Inverse = p.Text
	t.InverseText = p.Card
	t.Selection = p.Accent.Alpha(0.25)
	t.Focus = p.Accent.Alpha(0.55)
	t.Border = p.Divider
	t.Surface = p.Control
	t.SurfaceHover = p.ControlHover
	t.SurfacePressed = p.ControlHover.Mix(p.Text, 0.06)
	t.Radius = 8
	t.FontSize = 13.5
	t.Font = FontFamily()
	return &t
}
