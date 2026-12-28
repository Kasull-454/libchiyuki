package kde

import (
	"slices"
	"sync"
)

// NamedScheme is a ready color scheme an app or the user can choose: its
// stable ID ("nord"), its name as written ("Nord"), and its colors.
type NamedScheme struct {
	ID, Name string
	Scheme   Scheme
}

// Schemes are the ready color schemes: Breeze and Breeze Dark as KDE has
// them, then schemes made from well-known terminal themes (Nord, Gruvbox,
// Rosé Pine, Catppuccin, Dracula, Tokyo Night, Solarized, One Half). The
// list is the same at every call; the IDs do not change.
func Schemes() []NamedScheme { return slices.Clone(readySchemes()) }

var readySchemes = sync.OnceValue(func() []NamedScheme {
	out := make([]NamedScheme, 0, 2+len(termThemes))
	out = append(out,
		NamedScheme{ID: "breeze", Name: "Breeze", Scheme: BreezeLight},
		NamedScheme{ID: "breeze-dark", Name: "Breeze Dark", Scheme: BreezeDark},
	)
	for _, t := range termThemes {
		sc := termScheme(t.c)
		sc.Name = t.name
		out = append(out, NamedScheme{ID: t.id, Name: t.name, Scheme: sc})
	}
	return out
})

// SchemeByID is the ready scheme of an ID, as Schemes lists it.
func SchemeByID(id string) (Scheme, bool) {
	if n, ok := namedByID(id); ok {
		return n.Scheme, true
	}
	return Scheme{}, false
}

func namedByID(id string) (NamedScheme, bool) {
	for _, n := range readySchemes() {
		if n.ID == id {
			return n, true
		}
	}
	return NamedScheme{}, false
}

func rgbOf(v uint32) RGB { return RGB{uint8(v >> 16), uint8(v >> 8), uint8(v)} }

// termScheme is the color scheme of a terminal theme, as SiC-tty's
// windows follow their terminal's theme (its termLook):
//
//   - the view is the terminal's background, the window a little darker
//     (dark themes) or lighter (light ones) in its hue, the header as the
//     window;
//   - the text is the foreground, the inactive text 40% of the way to
//     the background;
//   - the accent (selection, hover, focus) is the most vivid of blue and
//     magenta, normal or bright, with white or black text on it;
//   - negative, positive, neutral and link are red, green, yellow, blue;
//   - buttons are the background 8% toward the text, tooltips the view.
//
// Every text is then made to read on what it sits on: 4.5 for text, 3 for
// the inactive text and the state colors.
func termScheme(c [22]uint32) Scheme {
	ansi := func(i int) RGB { return rgbOf(c[i]) }
	bg, fg := rgbOf(c[16]), rgbOf(c[17])
	dark := luma(bg) < 128

	accent := ansi(4)
	if dark {
		accent = ansi(12)
	}
	for _, i := range []int{12, 4, 13, 5} {
		if chroma(ansi(i)) > chroma(accent)+0.015 {
			accent = ansi(i)
		}
	}

	window := shade(bg, -0.03)
	if !dark {
		// Lighter, short of white: a cream keeps its tint.
		l, _, _ := oklab(bg)
		window = shade(bg, max(min(0.03, 0.985-l), 0))
	}
	text := readable(fg, window, 4.5)
	viewText := readable(fg, bg, 4.5)
	button := mix(bg, fg, 0.08)
	state := func(color RGB) RGB { return readable(color, bg, 3) }

	return Scheme{
		Window: window, WindowText: text,
		InactiveText: readable(mix(text, window, 0.4), window, 3),
		View:         bg, ViewText: viewText,
		Header: window, HeaderText: text,
		Button: button, ButtonText: readable(fg, button, 4.5),
		Selection: accent, SelectionText: onColor(accent),
		Tooltip: bg, TooltipText: viewText,
		Negative: state(ansi(1)), Neutral: state(ansi(3)), Positive: state(ansi(2)), Link: state(ansi(4)),
		Hover: accent, Focus: accent,
	}
}
