package kde

import "math"

// The color math of the ready schemes (schemes.go): OKLab, to lighten or
// darken a color in its own hue and to tell how vivid it is, and WCAG's
// contrast, to keep text readable.

func srgbToLinear(v uint8) float64 {
	x := float64(v) / 255
	if x <= 0.04045 {
		return x / 12.92
	}
	return math.Pow((x+0.055)/1.055, 2.4)
}

func linearToSRGB(x float64) uint8 {
	x = min(max(x, 0), 1)
	if x <= 0.0031308 {
		x *= 12.92
	} else {
		x = 1.055*math.Pow(x, 1/2.4) - 0.055
	}
	return uint8(math.Round(min(max(x, 0), 1) * 255))
}

// oklab is a color's OKLab lightness and a, b axes.
func oklab(c RGB) (l, a, b float64) {
	r, g, bl := srgbToLinear(c.R), srgbToLinear(c.G), srgbToLinear(c.B)
	lc := math.Cbrt(0.4122214708*r + 0.5363325363*g + 0.0514459929*bl)
	mc := math.Cbrt(0.2119034982*r + 0.6806995451*g + 0.1073969566*bl)
	sc := math.Cbrt(0.0883024619*r + 0.2817188376*g + 0.6299787005*bl)
	return 0.2104542553*lc + 0.7936177850*mc - 0.0040720468*sc,
		1.9779984951*lc - 2.4285922050*mc + 0.4505937099*sc,
		0.0259040371*lc + 0.7827717662*mc - 0.8086757660*sc
}

func fromOklab(l, a, b float64) RGB {
	c, _ := fromOklabGamut(l, a, b)
	return c
}

// fromOklabGamut is fromOklab, and whether the color was inside sRGB
// before it was clipped to it.
func fromOklabGamut(l, a, b float64) (RGB, bool) {
	lc := l + 0.3963377774*a + 0.2158037573*b
	mc := l - 0.1055613458*a - 0.0638541728*b
	sc := l - 0.0894841775*a - 1.2914855480*b
	lc, mc, sc = lc*lc*lc, mc*mc*mc, sc*sc*sc
	r := 4.0767416621*lc - 3.3077115913*mc + 0.2309699292*sc
	g := -1.2684380046*lc + 2.6097574011*mc - 0.3413193965*sc
	bl := -0.0041960863*lc - 0.7034186147*mc + 1.7076147010*sc
	const e = 1e-4
	in := r >= -e && r <= 1+e && g >= -e && g <= 1+e && bl >= -e && bl <= 1+e
	return RGB{linearToSRGB(r), linearToSRGB(g), linearToSRGB(bl)}, in
}

// chroma is how vivid a color is.
func chroma(c RGB) float64 {
	_, a, b := oklab(c)
	return math.Hypot(a, b)
}

// shade is c lighter (d > 0) or darker by d of OKLab lightness, in its
// hue: where that leaves sRGB, as a cream background lightened, it gives
// up chroma rather than clip, which would turn the hue.
func shade(c RGB, d float64) RGB {
	l, a, b := oklab(c)
	l = min(max(l+d, 0), 1)
	for range 40 {
		if out, in := fromOklabGamut(l, a, b); in {
			return out
		}
		a, b = a*0.9, b*0.9
	}
	return fromOklab(l, 0, 0)
}

// mix is c toward o by t (0 is c, 1 is o), in sRGB as KDE mixes.
func mix(c, o RGB, t float64) RGB {
	m := func(x, y uint8) uint8 { return uint8(math.Round(float64(x) + (float64(y)-float64(x))*t)) }
	return RGB{m(c.R, o.R), m(c.G, o.G), m(c.B, o.B)}
}

// luminance is WCAG's relative luminance.
func luminance(c RGB) float64 {
	return 0.2126*srgbToLinear(c.R) + 0.7152*srgbToLinear(c.G) + 0.0722*srgbToLinear(c.B)
}

// Contrast is WCAG's contrast ratio of two colors, 1 to 21: 4.5 reads as
// body text, 3 as large text and controls.
func Contrast(a, b RGB) float64 {
	la, lb := luminance(a), luminance(b)
	if la < lb {
		la, lb = lb, la
	}
	return (la + 0.05) / (lb + 0.05)
}

// readable is fg, moved away from bg's lightness in its own hue until
// their contrast is at least want.
func readable(fg, bg RGB, want float64) RGB {
	if Contrast(fg, bg) >= want {
		return fg
	}
	l, a, b := oklab(fg)
	lb, _, _ := oklab(bg)
	step := 0.01
	if l < lb || (l == lb && lb > 0.5) {
		step = -step
	}
	for i := 0; i < 100; i++ {
		l = min(max(l+step, 0), 1)
		c := fromOklab(l, a*0.98, b*0.98)
		a, b = a*0.98, b*0.98
		if Contrast(c, bg) >= want || l == 0 || l == 1 {
			return c
		}
	}
	return fg
}

// onColor is white or black, whichever reads better on c.
func onColor(c RGB) RGB {
	white, black := RGB{255, 255, 255}, RGB{0, 0, 0}
	if Contrast(white, c) >= Contrast(black, c) {
		return white
	}
	return black
}
