package kirigo

import (
	"math"

	"github.com/egoist/mygo/ui"

	"github.com/Kasull-454/libchiyuki/kde"
	"github.com/Kasull-454/libchiyuki/plasma"
)

// Aurora is Breeze NG's Aurora look with the settings s (breezengrc):
// glass without outlines, white veils as the face of buttons and cards,
// 9-pixel corners, the chosen row a light sheet of a brightened accent (or
// all of it, with white text), and two lights in the window's top corners,
// the accent's and one of the next hue. Its body and side panels are
// translucent: by Breeze NG's presets, 60 % and 50 % on a dark scheme,
// 40 % on a light one; Aurora Airy is 22 points lighter on a dark scheme.
func Aurora(s kde.Settings) Style {
	n := s.BreezeNG
	dark := s.Scheme.Dark()
	pick := func(d, l float32) float32 {
		if dark {
			return d
		}
		return l
	}
	body := float32(n.BodyOpacity)
	if n.BodyOpacity < 0 {
		body = pick(60, 40)
	}
	if n.Airy && dark {
		body -= 22
	}
	body = min(max(body, 10), 100)
	side := float32(n.SidebarOpacity)
	if n.SidebarOpacity < 0 {
		side = pick(50, 40)
	}

	// Breeze NG's accent: more saturated, at a set lightness; the second
	// light is the hue 0.17 of a turn on.
	h, sat, _ := hsl(plasma.PaletteOf(s).Accent)
	sat = min(max(sat*1.3, 0.55), 0.90)
	accent := fromHSL(h, sat, float64(pick(0.66, 0.52)))
	second := fromHSL(math.Mod(h+0.17, 1), sat, float64(pick(0.68, 0.52)))
	strength := float32(n.Lights) / 100 * pick(0.30, 0.22)

	st := Style{
		Name:         "aurora",
		FrameRadius:  9,
		ButtonRadius: 9,
		Selected:     Tint{Fill: pick(0.34, 0.45)},
		Hovered:      Tint{Fill: 0.10},
		Pressed:      Tint{Fill: 0.18},
		Frame:        pick(0.09, 0.2),
		Message:      Tint{Fill: 0.2},

		DrawerOpacity: side / 100,
		ViewOpacity:   body / 100,
		HeaderOpacity: body / 100,
		WindowRadius:  14,

		Accent: accent, HasAccent: true,
		HoverTone:  true,
		Seamless:   true,
		ButtonVeil: pick(0.10, 0.58),
		CardVeil:   pick(0.06, 0.45),
		CardEdge:   pick(0.086, 0.59),
		Lights: [2]Light{
			{Color: accent.Alpha(min(strength*float32(n.AccentStrength)/100, 1)), Right: n.AccentRight},
			{Color: second.Alpha(min(strength*float32(n.SecondStrength)/100, 1)), Right: !n.AccentRight},
		},
	}
	if n.FullSelection {
		st.Selected, st.SelectedWhite = Tint{Fill: 1}, true
	}
	return st
}

// hsl is c's hue (0 to 1, -1 where it has none), saturation and
// lightness, as Qt's QColor gives them.
func hsl(c ui.Color) (h, s, l float64) {
	r, g, b := float64(c.R)/255, float64(c.G)/255, float64(c.B)/255
	hi, lo := max(r, g, b), min(r, g, b)
	l = (hi + lo) / 2
	d := hi - lo
	if d == 0 {
		return 0.58, 0, l // Breeze NG's hue where there is none
	}
	s = d / (1 - math.Abs(2*l-1))
	switch hi {
	case r:
		h = math.Mod((g-b)/d, 6)
	case g:
		h = (b-r)/d + 2
	default:
		h = (r-g)/d + 4
	}
	h /= 6
	if h < 0 {
		h++
	}
	return h, s, l
}

// fromHSL is the color of hue h, saturation s and lightness l, all 0 to 1.
func fromHSL(h, s, l float64) ui.Color {
	c := (1 - math.Abs(2*l-1)) * s
	x := c * (1 - math.Abs(math.Mod(h*6, 2)-1))
	m := l - c/2
	var r, g, b float64
	switch int(h*6) % 6 {
	case 0:
		r, g, b = c, x, 0
	case 1:
		r, g, b = x, c, 0
	case 2:
		r, g, b = 0, c, x
	case 3:
		r, g, b = 0, x, c
	case 4:
		r, g, b = x, 0, c
	default:
		r, g, b = c, 0, x
	}
	v := func(f float64) uint8 { return uint8(math.Round(min(max(f+m, 0), 1) * 255)) }
	return ui.RGB(v(r), v(g), v(b))
}
