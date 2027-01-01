// Package controls draws the Chiyuki window buttons (CSD) in a MyGO app,
// in the layout of the KDE settings: the buttons, their order and their
// side follow kwinrc, and change while the app runs.
//
// The look follows "Chiyuki Look & Feel/window-controls": quiet buttons,
// 28×26 at 100%, 16-pixel icons, a red close on hover. The icons are the
// icon theme's, as GTK's, unless Bar.Icons asks for the Chiyuki ones.
package controls

import (
	"context"
	"math"
	"runtime"
	"strconv"
	"strings"
	"sync"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"

	"github.com/Kasull-454/libchiyuki/appmenu"
	"github.com/Kasull-454/libchiyuki/kde"
	"github.com/Kasull-454/libchiyuki/plasma"
)

// Own tells whether the app draws the window buttons itself: on Linux and
// Windows. macOS keeps its traffic lights.
var Own = runtime.GOOS != "darwin"

// Sizes at 100%, in logical pixels.
const (
	ButtonW, ButtonH = 28, 26
	IconSize         = 16
	Gap              = 2
	Radius           = 6
	// GroupMargin is the space between a group and the header's content.
	// It does not scale.
	GroupMargin = 6
	// SpacerW is the width of a spacer ("_" in KWin's layout).
	SpacerW = 10
)

// Scales are the sizes the settings offer, by their key.
var Scales = map[string]float32{"s": 0.8, "m": 1, "l": 1.25, "xl": 1.5}

// Colors are the tokens the buttons use, from the app's palette. A field
// left zero is Plasma's (package plasma): an app that gives no colors
// wears the color scheme and the accent of System Settings.
type Colors struct {
	Muted  ui.Color // icon at rest
	Text   ui.Color // icon on hover
	Hover  ui.Color // background on hover (the rows' hover veil)
	Accent ui.Color // icon of a toggle that is on
	Danger ui.Color // close's background on hover
}

// Window is what the buttons act on: a *mygo.Window, or a fake in tests.
type Window interface {
	IsMinimizable() bool
	IsMaximizable() bool
	IsResizable() bool
	IsClosable() bool
	IsMaximized() bool
	IsAlwaysOnTop() bool
	SetAlwaysOnTop(bool)
	Minimize()
	Maximize()
	Unmaximize()
	Close()
	Invalidate()
	OnClosed(func()) (off func())
}

var _ Window = (*mygo.Window)(nil)

// Bar is a window's buttons in a header. The app draws Left at the start of
// its header and Right at its end; each draws nothing when its side has no
// buttons.
type Bar struct {
	Window Window
	Colors Colors
	// Scale is the buttons' size (Scales); 0 is 100%.
	Scale float32
	// HeaderH is the header's height, which sets the space around the
	// outer buttons.
	HeaderH float32
	// Labels are the tooltips; nil is the library's own, in Italian or
	// English after the app's locale.
	Labels *Labels
	// MenuIcon is the window menu's icon ("M"), as the app's icon; nil is
	// a generic menu glyph.
	MenuIcon *ui.SVG
	// Icons is where the icons come from: the icon theme (the default) or
	// the Chiyuki ones.
	Icons IconSource
	// ThemeColors is how the icon theme's icons are colored: as the KWin
	// decoration does (the default), always in the text's color with a red
	// close, or in the theme's own colors.
	ThemeColors ThemeColors
	// Layout overrides the KDE layout, when not nil.
	Layout *kde.Layout
	// AppMenu is the app's menu. By default the bar puts it where KDE
	// apps have theirs: in the window (Window.SetMenu, whose bar
	// WindowOptions.AutoHideMenuBar hides, for its shortcuts), in Plasma's
	// Global Menu (package appmenu) and in the application menu button
	// ("N" in KWin's layout), which opens KDE's own menu. nil leaves the
	// button out.
	AppMenu *mygo.Menu
	// NoGlobalMenu keeps AppMenu out of Plasma's Global Menu: the button
	// then opens MyGO's menu.
	NoGlobalMenu bool
	// KDEMenu opens AppMenu as KDE does; nil is the bar's own (the menu
	// exported for the window).
	KDEMenu MenuShower
	// AppID names the app's group in chiyukiappsrc ([App][AppID]); "" is the
	// app's name (mygo.App.Name).
	AppID string
	// WindowMenuButton draws the window menu button ("M" in KWin's
	// layout). By default it is left out: a right click on the title bar
	// (TitleBar) opens KWin's window menu, as on KDE's title bars.
	WindowMenuButton bool
	// NoAppMenuButton leaves the application menu button ("N") out of the
	// bar, where the app draws its own elsewhere, as kiriGO at the start of
	// its pages (kirigo.App.MenuAtStart).
	NoAppMenuButton bool
}

// prefs are the user's choices in chiyukiappsrc for this app. A field the app
// sets in the Bar wins over them, except the hidden buttons, which are
// always left out.
func (b *Bar) prefs() kde.Prefs {
	id := b.AppID
	if id == "" {
		id = mygo.App.Name()
	}
	return kde.Current().Prefs(id)
}

// colors are the bar's colors, Plasma's where the app left one zero.
func (b *Bar) colors() Colors {
	c := b.Colors
	var zero ui.Color
	if c.Muted != zero && c.Text != zero && c.Hover != zero && c.Accent != zero && c.Danger != zero {
		return c
	}
	p := plasma.Current()
	if c.Muted == zero {
		c.Muted = p.MutedText
	}
	if c.Text == zero {
		c.Text = p.HeaderText
	}
	if c.Hover == zero {
		c.Hover = p.Text.Alpha(0.08)
	}
	if c.Accent == zero {
		c.Accent = p.Accent
	}
	if c.Danger == zero {
		c.Danger = p.Negative
	}
	return c
}

// windowState is what the library keeps for a window it draws the
// buttons of: its watch of the KDE settings and the menu it installed.
type windowState struct {
	menu *mygo.Menu
}

var integrated sync.Map // *mygo.Window → *windowState

// integrate gives a window, once, what KDE apps have by default: a redraw
// when the KDE settings change (the buttons' layout, the colors, the
// icons), and the app's menu in the window and in Plasma. It runs on the
// main thread, in the frame.
func (b *Bar) integrate() {
	w, ok := b.Window.(*mygo.Window)
	if !ok || w == nil {
		return
	}
	v, loaded := integrated.LoadOrStore(w, &windowState{})
	st := v.(*windowState)
	if !loaded {
		// The app's group of chiyukiappsrc chooses its color scheme too.
		id := b.AppID
		if id == "" {
			id = mygo.App.Name()
		}
		kde.SetAppID(id)
		ctx, cancel := context.WithCancel(context.Background())
		kde.Watch(ctx, func(kde.Settings) { mygo.RunOnMain(w.Invalidate) })
		w.OnClosed(func() {
			cancel()
			integrated.Delete(w)
		})
	}
	if runtime.GOOS == "linux" && b.AppMenu != st.menu {
		st.menu = b.AppMenu
		w.SetMenu(b.AppMenu) // its shortcuts, with the bar hidden
	}
	if b.KDEMenu == nil && b.AppMenu != nil && !b.NoGlobalMenu && !b.prefs().NoGlobalMenu && kde.IsPlasma() {
		if m := appmenu.ForWindow(w, b.AppMenu); m != nil {
			b.KDEMenu = m
		}
	}
}

// TitleBar makes e the window's title bar, as KDE's are: dragging it moves
// the window, a double click maximizes it, and a right click opens KWin's
// window menu (move, resize, keep above, desktops, more actions…).
func (b *Bar) TitleBar(e ui.Element) ui.Element {
	// The right click through ContextMenu, not RightClicked: RightClicked
	// makes e take clicks, and MyGO moves the window only from an element
	// that takes none. The menu built is empty, so MyGO shows none.
	return e.DragWindow().ContextMenu(func(*ui.Menu) { windowMenu() })
}

// windowMenu opens KWin's window menu, on Plasma; tests replace it.
var windowMenu = func() {
	if kde.IsPlasma() {
		go kde.InvokeKWin(kde.ActionWindowMenu)
	}
}

// Header is the window's header, a title bar as KDE's: a row HeaderH
// high, padded as LeftPad and RightPad say (lead and end are the app's
// own paddings where a side has no buttons), that moves the window when
// dragged, maximizes it at a double click and opens KWin's window menu at
// a right click (TitleBar). Its children start with Left and end with
// Right:
//
//	bar.Header(c, 16, 10).Gap(10).Children(func() {
//		bar.Left(c)
//		// ...the header's content...
//		ui.Spacer(c)
//		bar.Right(c)
//	})
func (b *Bar) Header(c *ui.Context, lead, end float32) ui.Element {
	row := ui.Row(c).Height(b.HeaderH).Shrink(0).AlignItems(ui.Center).
		Padding(0, b.RightPad(end), 0, b.LeftPad(lead))
	return b.TitleBar(row)
}

// MenuShower opens a menu as the desktop does, at a point of the window in
// DIPs, or fails: *appmenu.Menu.
type MenuShower interface {
	ShowAt(x, y float32) error
}

// OpenAppMenu opens an app's menu under a button whose bottom left corner
// is (x, y) in the window: KDE's menu where kde can show it, else MyGO's
// popup under the pointer. Call it off the main thread.
func OpenAppMenu(w *mygo.Window, menu *mygo.Menu, kde MenuShower, x, y float32) {
	if kde != nil && kde.ShowAt(x, y) == nil {
		return
	}
	if menu != nil {
		menu.Popup(w)
	}
}

// Supported reports whether the library draws a button. Context help and
// shade are left out, and the application menu, which a Bar draws only
// when it has an AppMenu.
func Supported(b kde.Button) bool {
	switch b {
	case kde.Menu, kde.Minimize, kde.Maximize, kde.Close, kde.KeepAbove:
		return true
	case kde.KeepBelow, kde.OnAllDesktops:
		// Only KWin can do these from a GTK3 window.
		return kde.IsPlasma()
	}
	return false
}

// layout is the bar's layout, without what the library cannot draw.
func (b *Bar) layout() kde.Layout {
	p := b.prefs()
	l := kde.Current().Layout
	if b.Layout != nil {
		l = *b.Layout
	} else if p.Layout != nil {
		l = *p.Layout
	}
	l = l.Filter(func(x kde.Button) bool {
		if x == kde.Menu && !b.WindowMenuButton {
			return false // a right click on the title bar opens it
		}
		if x == kde.AppMenu && b.NoAppMenuButton {
			return false
		}
		return !p.Hides(x) && (Supported(x) || x == kde.AppMenu && b.AppMenu != nil)
	})
	if b.Window != nil {
		l = l.Filter(func(x kde.Button) bool {
			switch x {
			case kde.Minimize:
				return b.Window.IsMinimizable()
			case kde.Maximize:
				return b.Window.IsMaximizable() && b.Window.IsResizable()
			case kde.Close:
				return b.Window.IsClosable()
			}
			return true
		})
	}
	// A spacer toward the header's content with no button past it, as
	// "M_N" without the application menu, only widens the gap there.
	for len(l.Left) > 0 && l.Left[len(l.Left)-1] == kde.Spacer {
		l.Left = l.Left[:len(l.Left)-1]
	}
	for len(l.Right) > 0 && l.Right[0] == kde.Spacer {
		l.Right = l.Right[1:]
	}
	return l
}

// Shows reports whether the bar draws button x on either side.
func (b *Bar) Shows(x kde.Button) bool {
	l := b.layout()
	for _, side := range [][]kde.Button{l.Left, l.Right} {
		for _, y := range side {
			if y == x {
				return true
			}
		}
	}
	return false
}

func (b *Bar) scale() float32 {
	if b.Scale > 0 {
		return b.Scale
	}
	if s, ok := Scales[b.prefs().Scale]; ok {
		return s
	}
	return 1
}

func (b *Bar) px(v float32) float32 { return float32(math.Round(float64(v * b.scale()))) }

// height is the buttons' height: their size rounded to a whole pixel of
// the header's parity, so that the space above them, and beside the outer
// one, is a whole pixel too.
func (b *Bar) height() float32 {
	h := int(math.Round(float64(ButtonH * b.scale())))
	if hh := int(b.HeaderH); hh > 0 && (hh-h)%2 != 0 {
		h++
	}
	return float32(h)
}

// edge is the space between the outer button and the header's edge: the
// space above the buttons, so that the corner button sits as far from the
// side as from the top.
func (b *Bar) edge() float32 {
	return max(0, b.HeaderH-b.height()) / 2
}

// LeftPad is the header's padding at its start: the edge space when the
// left side has buttons, else the app's own (fallback).
func (b *Bar) LeftPad(fallback float32) float32 {
	if !Own || len(b.layout().Left) == 0 {
		return fallback
	}
	return b.edge()
}

// RightPad is the header's padding at its end, as LeftPad.
func (b *Bar) RightPad(fallback float32) float32 {
	if !Own || len(b.layout().Right) == 0 {
		return fallback
	}
	return b.edge()
}

// Left draws the buttons of the header's start.
func (b *Bar) Left(c *ui.Context) { b.group(c, "left", b.layout().Left, true) }

// Right draws the buttons of the header's end.
func (b *Bar) Right(c *ui.Context) { b.group(c, "right", b.layout().Right, false) }

func (b *Bar) group(c *ui.Context, side string, buttons []kde.Button, left bool) {
	if b.Window != nil {
		b.integrate()
	}
	if !Own || b.Window == nil || len(buttons) == 0 {
		return
	}
	labels := b.Labels
	if labels == nil {
		labels = DefaultLabels()
	}
	row := ui.Row(c.Key("chiyuki-controls-" + side)).Gap(b.px(Gap)).AlignItems(ui.Center).Shrink(0)
	if left {
		row.Margin(0, GroupMargin, 0, 0)
	} else {
		row.Margin(0, 0, 0, GroupMargin)
	}
	row.Children(func() {
		for i, x := range buttons {
			b.button(c.Key(side+"-"+string(rune(x))+"-"+strconv.Itoa(i)), x, labels)
		}
	})
}

// state is what the library remembers of a window: keep below and all
// desktops, which a GTK3 window cannot read back.
type state struct{ below, allDesktops bool }

var states sync.Map // Window → *state

func stateOf(w Window) *state {
	if s, ok := states.Load(w); ok {
		return s.(*state)
	}
	s, loaded := states.LoadOrStore(w, &state{})
	if !loaded {
		w.OnClosed(func() { states.Delete(w) })
	}
	return s.(*state)
}

func (b *Bar) button(c *ui.Context, x kde.Button, l *Labels) {
	w := b.Window
	if x == kde.Spacer {
		ui.Box(c).Size(b.px(SpacerW), b.height()).Shrink(0)
		return
	}
	if x == kde.Close {
		e := b.base(c, l.Close, closeIcon)
		if e.Hovered() || e.Pressed() {
			e.Background(b.colors().Danger).TextColor(ui.RGB(255, 255, 255))
		}
		if e.Clicked() {
			w.Close()
		}
		return
	}

	label, icon, on := "", (*ui.SVG)(nil), false
	st := stateOf(w)
	switch x {
	case kde.Menu:
		label, icon = l.WindowMenu, menuIcon
		if b.MenuIcon != nil {
			icon = b.MenuIcon
		}
	case kde.AppMenu:
		label, icon = l.AppMenu, appMenuIcon
	case kde.Minimize:
		label, icon = l.Minimize, minimizeIcon
	case kde.Maximize:
		label, icon = l.Maximize, maximizeIcon
		if w.IsMaximized() {
			label, icon = l.Restore, restoreIcon
		}
	case kde.KeepAbove:
		on = w.IsAlwaysOnTop()
		label, icon = pick(on, l.NoKeepAbove, l.KeepAbove), keepAboveIcon
	case kde.KeepBelow:
		on = st.below
		label, icon = pick(on, l.NoKeepBelow, l.KeepBelow), keepBelowIcon
	case kde.OnAllDesktops:
		on = st.allDesktops
		label, icon = pick(on, l.NotOnAllDesktops, l.OnAllDesktops), allDesktopsIcon
	}
	e := b.base(c, label, icon)
	if e.Pressed() {
		e.Background(b.colors().Hover.Alpha(0.12))
	} else if e.Hovered() {
		e.Background(b.colors().Hover).TextColor(b.colors().Text)
	}
	if on {
		e.TextColor(b.colors().Accent)
	}
	if x == kde.Maximize {
		e.MaximizeButton()
	}
	if !e.Clicked() {
		return
	}
	switch x {
	case kde.Menu:
		kde.InvokeKWin(kde.ActionWindowMenu)
	case kde.AppMenu:
		if mw, ok := w.(*mygo.Window); ok {
			r := e.Bounds()
			// Not in the frame: KDE's menu waits for KWin, MyGO's for the
			// menu to close.
			go OpenAppMenu(mw, b.AppMenu, b.KDEMenu, r.X, r.Y+r.H)
		}
	case kde.Minimize:
		w.Minimize()
	case kde.Maximize:
		if w.IsMaximized() {
			w.Unmaximize()
		} else {
			w.Maximize()
		}
	case kde.KeepAbove:
		// Where GTK cannot keep the window above, KWin does it, and the
		// window's setting only records it, for the button to show.
		if kde.NeedsKWin() {
			kde.InvokeKWin(kde.ActionKeepAbove)
		}
		w.SetAlwaysOnTop(!on)
		if !on {
			st.below = false // KWin keeps a window above or below, not both
		}
	case kde.KeepBelow:
		if kde.InvokeKWin(kde.ActionKeepBelow) {
			st.below = !on
			if st.below && w.IsAlwaysOnTop() {
				w.SetAlwaysOnTop(false)
			}
		}
	case kde.OnAllDesktops:
		if kde.InvokeKWin(kde.ActionOnAllDesktops) {
			st.allDesktops = !on
		}
	}
	w.Invalidate()
}

// recolorThemeIcons tells whether theme icons take the text's color.
func (b *Bar) recolorThemeIcons() bool {
	switch b.ThemeColors {
	case RecolorIcons:
		return true
	case OwnColors:
		return false
	}
	switch b.prefs().ThemeColors {
	case "recolor":
		return true
	case "own":
		return false
	}
	return kde.Current().RecolorThemeIcons
}

// base is a quiet button with an icon and a tooltip.
func (b *Bar) base(c *ui.Context, label string, icon *ui.SVG) ui.Element {
	own := icon
	fromTheme := false
	if b.Icons == ThemeIcons && b.prefs().Icons != "chiyuki" && icon != b.MenuIcon {
		icon, fromTheme = themed(icon, int(b.px(IconSize)))
	}
	ownColors := fromTheme && !b.recolorThemeIcons()
	rest := b.colors().Muted
	if own == closeIcon && fromTheme && !ownColors {
		rest = b.colors().Danger // recolored theme icons keep close red
	}
	e := ui.ButtonBase(c).Size(b.px(ButtonW), b.height()).Radius(b.px(Radius)).Center().
		TextColor(rest).Label(label).Tooltip(label).Cursor(ui.CursorPointer)
	e.Children(func() {
		if ownColors {
			ui.Image(c, icon).Size(b.px(IconSize), b.px(IconSize))
		} else {
			ui.Icon(c, icon).Size(b.px(IconSize), b.px(IconSize))
		}
	})
	return e
}

func pick(on bool, yes, no string) string {
	if on {
		return yes
	}
	return no
}

// Labels are the buttons' tooltips.
type Labels struct {
	WindowMenu, AppMenu             string
	Minimize, Maximize, Restore     string
	Close                           string
	KeepAbove, NoKeepAbove          string
	KeepBelow, NoKeepBelow          string
	OnAllDesktops, NotOnAllDesktops string
}

// Italian are the tooltips in Italian.
var Italian = Labels{
	WindowMenu: "Menu della finestra", AppMenu: "Menu dell'applicazione",
	Minimize: "Riduci a icona", Maximize: "Ingrandisci", Restore: "Ripristina",
	Close:     "Chiudi",
	KeepAbove: "Tieni sopra le altre finestre", NoKeepAbove: "Non tenere più sopra",
	KeepBelow: "Tieni sotto le altre finestre", NoKeepBelow: "Non tenere più sotto",
	OnAllDesktops: "Su tutti i desktop", NotOnAllDesktops: "Solo su questo desktop",
}

// English are the tooltips in English.
var English = Labels{
	WindowMenu: "Window menu", AppMenu: "Application menu",
	Minimize: "Minimize", Maximize: "Maximize", Restore: "Restore",
	Close:     "Close",
	KeepAbove: "Keep above other windows", NoKeepAbove: "Do not keep above",
	KeepBelow: "Keep below other windows", NoKeepBelow: "Do not keep below",
	OnAllDesktops: "On all desktops", NotOnAllDesktops: "Only on this desktop",
}

// DefaultLabels are the library's tooltips in the app's locale: Italian,
// or English for any other language.
func DefaultLabels() *Labels {
	if strings.HasPrefix(strings.ToLower(i18n.Locale()), "it") {
		return &Italian
	}
	return &English
}
