package kde

import (
	"strconv"
	"strings"
)

// BreezeNG are the options of the Breeze NG application style
// (breezengrc, [Common]) that Chiyuki apps follow when they draw as its
// Aurora look does.
type BreezeNG struct {
	// Variant is the look: "soft", "glass" or "aurora".
	Variant string
	// Airy is Aurora Airy: a lighter glass on a dark scheme.
	Airy bool
	// BodyOpacity and SidebarOpacity are Aurora's window body's and side
	// panels' opacity in percent; -1 is Breeze NG's preset, after the
	// scheme (AuroraBodyOpacity, AuroraSidebarOpacity).
	BodyOpacity, SidebarOpacity int
	// Lights, AccentStrength and SecondStrength are the strength of
	// Aurora's lights in percent: all of them, the accent's, the second's.
	Lights, AccentStrength, SecondStrength int
	// AccentRight puts the accent's light in the top right corner and the
	// second in the top left; false the other way round.
	AccentRight bool
	// FullSelection fills what is chosen with the accent, with white
	// text, rather than a light sheet of it.
	FullSelection bool
}

// BreezeNGDefaults are Breeze NG's own (breeze.kcfg).
var BreezeNGDefaults = BreezeNG{Variant: "soft", BodyOpacity: -1, SidebarOpacity: -1,
	Lights: 100, AccentStrength: 100, SecondStrength: 100}

// readBreezeNG reads breezengrc over Breeze NG's defaults. A value out of
// range is the default.
func readBreezeNG(c *Config) BreezeNG {
	n := BreezeNGDefaults
	num := func(dst *int, key string, lo, hi int) {
		v, ok := c.Get("Common", key)
		if !ok {
			return
		}
		if x, err := strconv.Atoi(strings.TrimSpace(v)); err == nil && (x == -1 && lo == -1 || x >= max(lo, 0) && x <= hi) {
			*dst = x
		}
	}
	flag := func(dst *bool, key string) {
		if v, ok := c.Get("Common", key); ok {
			switch strings.ToLower(strings.TrimSpace(v)) {
			case "true":
				*dst = true
			case "false":
				*dst = false
			}
		}
	}
	if v, ok := c.Get("Common", "Variant"); ok {
		switch v = strings.ToLower(strings.TrimSpace(v)); v {
		case "soft", "glass", "aurora":
			n.Variant = v
		}
	}
	flag(&n.Airy, "AuroraAiry")
	num(&n.BodyOpacity, "AuroraBodyOpacity", -1, 100)
	num(&n.SidebarOpacity, "AuroraSidebarOpacity", -1, 100)
	num(&n.Lights, "AuroraLights", 0, 200)
	num(&n.AccentStrength, "AuroraAccentStrength", 0, 200)
	num(&n.SecondStrength, "AuroraSecondStrength", 0, 200)
	flag(&n.AccentRight, "AuroraAccentRight")
	flag(&n.FullSelection, "AuroraFullSelection")
	return n
}
