package kde

import "strings"

// Button is a window button, by the letter KWin stores in kwinrc
// ([org.kde.kdecoration2] ButtonsOnLeft / ButtonsOnRight).
type Button byte

const (
	Menu          Button = 'M' // the window's menu (KWin draws the app icon)
	AppMenu       Button = 'N' // the application menu
	OnAllDesktops Button = 'S'
	ContextHelp   Button = 'H'
	Minimize      Button = 'I'
	Maximize      Button = 'A'
	Close         Button = 'X'
	KeepAbove     Button = 'F'
	KeepBelow     Button = 'B'
	Shade         Button = 'L'
	Spacer        Button = '_'
)

// Layout is the window buttons on each side of a title bar, in order from
// left to right.
type Layout struct {
	Left, Right []Button
}

// ChiyukiLayout is the Chiyuki schema: keep above, minimize, maximize and
// close on the right. It is the layout outside KDE, or when kwinrc has none.
var ChiyukiLayout = Layout{Right: []Button{KeepAbove, Minimize, Maximize, Close}}

// ParseButtons reads a KWin button string ("_FIAX") into buttons, leaving
// out letters it does not know.
func ParseButtons(s string) []Button {
	out := []Button{}
	for i := 0; i < len(s); i++ {
		switch b := Button(s[i]); b {
		case Menu, AppMenu, OnAllDesktops, ContextHelp, Minimize, Maximize,
			Close, KeepAbove, KeepBelow, Shade, Spacer:
			out = append(out, b)
		}
	}
	return out
}

// String is the layout's KWin form, "left|right".
func (l Layout) String() string {
	var b strings.Builder
	for _, x := range l.Left {
		b.WriteByte(byte(x))
	}
	b.WriteByte('|')
	for _, x := range l.Right {
		b.WriteByte(byte(x))
	}
	return b.String()
}

// Filter keeps only the buttons keep accepts (and spacers between them),
// and drops spacers left at either end of a side, or doubled. Apps use it
// to leave out what they cannot draw.
func (l Layout) Filter(keep func(Button) bool) Layout {
	return Layout{Left: filterSide(l.Left, keep), Right: filterSide(l.Right, keep)}
}

func filterSide(in []Button, keep func(Button) bool) []Button {
	out := []Button{}
	for _, b := range in {
		if b == Spacer {
			if len(out) > 0 && out[len(out)-1] != Spacer {
				out = append(out, b)
			}
			continue
		}
		if keep(b) {
			out = append(out, b)
		}
	}
	for len(out) > 0 && out[len(out)-1] == Spacer {
		out = out[:len(out)-1]
	}
	return out
}

// readLayout reads the layout from kwinrc, or the Chiyuki one where kwinrc
// sets neither side.
func readLayout(kwinrc *Config) Layout {
	const g = "org.kde.kdecoration2"
	left, okL := kwinrc.Get(g, "ButtonsOnLeft")
	right, okR := kwinrc.Get(g, "ButtonsOnRight")
	if !okL && !okR {
		return ChiyukiLayout
	}
	// KWin's own defaults for a side that is not written.
	if !okL {
		left = "MS"
	}
	if !okR {
		right = "HIAX"
	}
	return Layout{Left: ParseButtons(left), Right: ParseButtons(right)}
}
