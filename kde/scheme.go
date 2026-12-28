package kde

// Scheme is the color scheme's colors that a Chiyuki app takes, from
// kdeglobals' [Colors:*] groups. A color the file does not set is Breeze's
// (light, or dark where the window's background is dark).
type Scheme struct {
	// Name is the scheme's name, as written ("Breeze Dark"); "" for
	// Plasma's own unless kdeglobals names it.
	Name string
	// Window is the window's background and text, InactiveText its
	// secondary text.
	Window, WindowText, InactiveText RGB
	// View is the background of lists and content, ViewText its text.
	View, ViewText RGB
	// Header is the background of headers and toolbars (Plasma's
	// Colors:Header, or Window where the scheme has none).
	Header, HeaderText RGB
	// Button is the face of buttons, ButtonText their text.
	Button, ButtonText RGB
	// Selection is the selection's background (the accent), SelectionText
	// its text.
	Selection, SelectionText RGB
	// Tooltip is tooltips' background, TooltipText their text.
	Tooltip, TooltipText RGB
	// Negative, Neutral and Positive color errors, warnings and successes;
	// Link colors links.
	Negative, Neutral, Positive, Link RGB
	// Hover and Focus are the decorations of hovered and focused controls.
	Hover, Focus RGB
}

// Dark reports whether the window's background is dark.
func (s Scheme) Dark() bool { return luma(s.Window) < 128 }

func luma(c RGB) int { return (299*int(c.R) + 587*int(c.G) + 114*int(c.B)) / 1000 }

// BreezeLight and BreezeDark are Plasma's schemes, for what a file does not
// set.
var (
	BreezeLight = Scheme{
		Name:   "Breeze",
		Window: RGB{239, 240, 241}, WindowText: RGB{35, 38, 41}, InactiveText: RGB{112, 125, 138},
		View: RGB{255, 255, 255}, ViewText: RGB{35, 38, 41},
		Header: RGB{222, 224, 226}, HeaderText: RGB{35, 38, 41},
		Button: RGB{252, 252, 252}, ButtonText: RGB{35, 38, 41},
		Selection: RGB{61, 174, 233}, SelectionText: RGB{255, 255, 255},
		Tooltip: RGB{247, 247, 247}, TooltipText: RGB{35, 38, 41},
		Negative: RGB{218, 68, 83}, Neutral: RGB{246, 116, 0}, Positive: RGB{39, 174, 96}, Link: RGB{41, 128, 185},
		Hover: RGB{61, 174, 233}, Focus: RGB{61, 174, 233},
	}
	BreezeDark = Scheme{
		Name:   "Breeze Dark",
		Window: RGB{32, 35, 38}, WindowText: RGB{252, 252, 252}, InactiveText: RGB{161, 169, 177},
		View: RGB{20, 22, 24}, ViewText: RGB{252, 252, 252},
		Header: RGB{39, 44, 49}, HeaderText: RGB{252, 252, 252},
		Button: RGB{41, 44, 48}, ButtonText: RGB{252, 252, 252},
		Selection: RGB{61, 174, 233}, SelectionText: RGB{252, 252, 252},
		Tooltip: RGB{41, 44, 48}, TooltipText: RGB{252, 252, 252},
		Negative: RGB{218, 68, 83}, Neutral: RGB{246, 116, 0}, Positive: RGB{39, 174, 96}, Link: RGB{29, 153, 243},
		Hover: RGB{61, 174, 233}, Focus: RGB{61, 174, 233},
	}
)

// readScheme reads the scheme from kdeglobals, over Breeze.
func readScheme(g *Config) Scheme {
	color := func(group, key string) (RGB, bool) {
		if v, ok := g.Get(group, key); ok {
			return parseRGB(v)
		}
		return RGB{}, false
	}
	s := BreezeLight
	s.Name = ""
	if bg, ok := color("Colors:Window", "BackgroundNormal"); ok && luma(bg) < 128 {
		s = BreezeDark
		s.Name = ""
	}
	set := func(dst *RGB, group, key string) bool {
		if c, ok := color(group, key); ok {
			*dst = c
			return true
		}
		return false
	}
	set(&s.Window, "Colors:Window", "BackgroundNormal")
	set(&s.WindowText, "Colors:Window", "ForegroundNormal")
	set(&s.InactiveText, "Colors:Window", "ForegroundInactive")
	set(&s.View, "Colors:View", "BackgroundNormal")
	set(&s.ViewText, "Colors:View", "ForegroundNormal")
	if !set(&s.Header, "Colors:Header", "BackgroundNormal") {
		s.Header = s.Window
	}
	if !set(&s.HeaderText, "Colors:Header", "ForegroundNormal") {
		s.HeaderText = s.WindowText
	}
	set(&s.Button, "Colors:Button", "BackgroundNormal")
	set(&s.ButtonText, "Colors:Button", "ForegroundNormal")
	set(&s.Selection, "Colors:Selection", "BackgroundNormal")
	set(&s.SelectionText, "Colors:Selection", "ForegroundNormal")
	set(&s.Tooltip, "Colors:Tooltip", "BackgroundNormal")
	set(&s.TooltipText, "Colors:Tooltip", "ForegroundNormal")
	set(&s.Negative, "Colors:View", "ForegroundNegative")
	set(&s.Neutral, "Colors:View", "ForegroundNeutral")
	set(&s.Positive, "Colors:View", "ForegroundPositive")
	set(&s.Link, "Colors:View", "ForegroundLink")
	set(&s.Hover, "Colors:View", "DecorationHover")
	set(&s.Focus, "Colors:View", "DecorationFocus")
	return s
}
