package kirigo

import (
	"strconv"

	"github.com/egoist/mygo/ui"
)

// Tab is a tab of a TabBar.
type Tab struct {
	Title string
	// Icon is a freedesktop icon name; "" is none.
	Icon string
	// Key tells tabs apart where titles repeat, and across frames where
	// they move; "" is the title and the place.
	Key string
	// Pinned tabs have no close button, and stay before the others when
	// dragged.
	Pinned bool
}

// TabBar is the open documents of the main view as tabs, under its header
// (App.Tabs): one is Active, the others wait. It does not hold what they
// show: the app keeps that by index, and hears of the changes from the
// callbacks. The shortcuts (Ctrl+T, Ctrl+W, Ctrl+Tab, Ctrl+Shift+Tab) are
// the app's, in its menu, calling Select, Next, Prev and Close.
type TabBar struct {
	Tabs   []Tab
	Active int
	// OnNew is the "+" button at the end; nil leaves it out.
	OnNew func()
	// OnClose is told the tab closing, before it leaves Tabs; nil leaves
	// the tabs' close buttons out.
	OnClose func(i int)
	// OnSelect is told the tab chosen; Active is already it.
	OnSelect func(i int)
	// OnMove is told a tab dragged from one place to another, after Tabs
	// moved it; nil leaves the tabs where they are.
	OnMove func(from, to int)
	// MaxWidth and MinWidth are a tab's widest and narrowest, in DIPs: 0
	// is 220 and 72. Tabs narrow down to MinWidth, then the row scrolls.
	MaxWidth, MinWidth float32

	// shown is the tab the row scrolled to last; told the one OnSelect
	// was told of, as the bar's keys and clicks set Active.
	shown, told int
}

func (t *TabBar) key(i int) string {
	if k := t.Tabs[i].Key; k != "" {
		return k
	}
	return t.Tabs[i].Title + "#" + strconv.Itoa(i)
}

// Select chooses tab i.
func (t *TabBar) Select(i int) {
	if i < 0 || i >= len(t.Tabs) {
		return
	}
	t.Active, t.told = i, i
	if t.OnSelect != nil {
		t.OnSelect(i)
	}
}

// Next and Prev choose the tab after and before the active one, round.
func (t *TabBar) Next() { t.Select((t.Active + 1) % max(len(t.Tabs), 1)) }
func (t *TabBar) Prev() { t.Select((t.Active + len(t.Tabs) - 1) % max(len(t.Tabs), 1)) }

// Close closes tab i, unless it is Pinned or the last one; where it was
// the active tab, the one after it (else before) is chosen.
func (t *TabBar) Close(i int) {
	if i < 0 || i >= len(t.Tabs) || t.Tabs[i].Pinned || len(t.Tabs) == 1 {
		return
	}
	if t.OnClose != nil {
		t.OnClose(i)
	}
	t.Tabs = append(t.Tabs[:i], t.Tabs[i+1:]...)
	switch {
	case t.Active > i:
		t.Active--
	case t.Active >= len(t.Tabs):
		t.Active = len(t.Tabs) - 1
	}
	t.Select(t.Active)
}

// Move moves tab from to place to, the active tab staying the same tab: a
// pinned tab stays among the pinned ones, the others after them.
func (t *TabBar) Move(from, to int) {
	n := len(t.Tabs)
	if from < 0 || from >= n || to < 0 || to >= n || from == to || t.Tabs[from].Pinned != t.Tabs[to].Pinned {
		return
	}
	tab := t.Tabs[from]
	copy(t.Tabs[from:], t.Tabs[from+1:]) // out
	copy(t.Tabs[to+1:], t.Tabs[to:n-1])  // room
	t.Tabs[to] = tab
	switch a := t.Active; {
	case a == from:
		t.Active = to
	case from < a && a <= to:
		t.Active--
	case to <= a && a < from:
		t.Active++
	}
	if t.OnMove != nil {
		t.OnMove(from, to)
	}
}

// tabDrag is a tab being dragged, for Drop.
type tabDrag struct {
	bar *TabBar
	i   int
}

// tabTexts are the bar's buttons' labels, in the app's language.
func tabTexts() (closeTab, newTab string) {
	if english() {
		return "Close tab", "New tab"
	}
	return "Chiudi la scheda", "Nuova scheda"
}

// tabBar draws a.Tabs under the main view's header, as one bar with it:
// bg is the header's color, under the tabs too, and the line under the
// bar goes under the tabs, not under the header. The active tab is the
// page's color (the page's own, under it: the header's is not painted
// there), with the separator's edges and the style's top corners, as if
// it were the page reaching up; the others are clear.
func (a *App) tabBar(c *ui.Context, p Palette, st Style, u Units, bg ui.Color) {
	t := a.Tabs
	if t == nil || len(t.Tabs) == 0 {
		return
	}
	t.Active = max(0, min(t.Active, len(t.Tabs)-1))
	h := u.TabBarHeight
	if h == 0 {
		h = 36
	}
	band := float32(6) // the header's color over the tabs
	maxW, minW := t.MaxWidth, t.MinWidth
	if maxW == 0 {
		maxW = 220
	}
	if minW == 0 {
		minW = 72
	}
	sep := st.separator(p)
	rad := st.ButtonRadius
	closeText, newText := tabTexts()
	// lined is a piece of the bar in the header's color, the line under it.
	lined := func(e ui.Element) ui.Element {
		return e.Background(bg).BorderWidth(0, 0, 1, 0).BorderColor(sep)
	}

	closing, moving, adding := -1, [2]int{-1, -1}, false
	// Part of the title bar: the room beside the tabs moves the window.
	a.bar.TitleBar(ui.Row(c.Key("kirigo-tabbar")).Height(h).Shrink(0).AlignItems(ui.Stretch)).Children(func() {
		lined(ui.Box(c).Width(u.LargeSpacing).Shrink(0))
		sc := ui.ScrollHorizontal(c.Key("kirigo-tabbar-scroll")).Grow(1).Shrink(1).MinWidth(0).AlignItems(ui.Stretch)
		// A scrolling row does not narrow what it holds: the tabs share the
		// row's width as last laid out, down to minW, then it scrolls.
		tabW := minW
		if vw := sc.Bounds().W; vw > 0 {
			n := float32(len(t.Tabs))
			tabW = max(minW, min(maxW, (vw-2*(n-1))/n))
		}
		sc.Children(func() {
			tabs := ui.TabsBase(c, &t.Active, len(t.Tabs))
			tabs.List.Grow(1).Shrink(1).AlignItems(ui.Stretch).Children(func() {
				for i, tab := range t.Tabs {
					if i > 0 {
						lined(ui.Box(c).Width(2).Shrink(0))
					}
					on := i == t.Active
					key := t.key(i)
					slot := ui.Column(c.Key("kirigo-tab-"+key)).Width(tabW).Shrink(0).
						AlignItems(ui.Stretch).Padding(band, 0, 0, 0)
					if on {
						// The header's color over the tab and in its corners,
						// the page's under it.
						slot.Draw(func(pt *ui.Painter, r ui.Rect) {
							pt.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W, H: band}, bg, 0)
							pt.Fill(ui.Rect{X: r.X, Y: r.Y + band, W: rad, H: rad}, bg, 0)
							pt.Fill(ui.Rect{X: r.X + r.W - rad, Y: r.Y + band, W: rad, H: rad}, bg, 0)
						})
					} else {
						lined(slot)
					}
					if t.OnMove != nil {
						if d, ok := ui.Drop[tabDrag](slot); ok && d.bar == t {
							moving = [2]int{d.i, i}
						}
					}
					slot.Children(func() {
						e := tabs.Tab(i).Grow(1).MinWidth(0).Padding(0, 6, 0, 10).Gap(6).AlignItems(ui.Center).
							Radius(rad, rad, 0, 0).Cursor(ui.CursorPointer).Tooltip(tab.Title)
						if t.OnMove != nil {
							e.Drag(tabDrag{t, i})
						}
						if on && t.shown != i { // newly chosen: in sight
							e.ScrollIntoView()
							t.shown = i
						}
						switch {
						case on && st.Seamless:
							// No lines to draw it with: the style's tint, as a
							// button on.
							st.Pressed.paint(e, st.hover(p))
						case on:
							e.BorderWidth(1, 1, 0, 1).BorderColor(sep)
						case e.Hovered():
							st.Hovered.paint(e, st.hover(p))
						}
						e.Children(func() {
							if svg := Icon(tab.Icon, u.IconSmall); svg != nil {
								ui.Icon(c, svg).Size(u.IconSmall, u.IconSmall).TextColor(p.HeaderText).Shrink(0)
							}
							col := p.HeaderText
							if !on {
								col = col.Alpha(0.7)
							}
							ui.Text(c, tab.Title).TextColor(col).SingleLine().Ellipsis("…").Grow(1).Shrink(1).MinWidth(0)
							if t.OnClose != nil && !tab.Pinned && len(t.Tabs) > 1 {
								x := ui.ButtonBase(c.Key("kirigo-tab-close-"+key)).Size(20, 20).Radius(rad).Center().Shrink(0).
									Label(closeText).Tooltip(closeText).Cursor(ui.CursorPointer)
								if x.Hovered() {
									st.Hovered.paint(x, st.hover(p))
								}
								x.Children(func() {
									if svg := Icon("window-close", 12); svg != nil {
										ui.Icon(c, svg).Size(12, 12).TextColor(p.HeaderText)
									} else {
										ui.Text(c, "✕").FontSize(11).TextColor(p.HeaderText)
									}
								})
								if x.Clicked() {
									closing = i
								}
							}
						})
					})
				}
				lined(ui.Box(c).Grow(1).MinWidth(0)) // the rest of the row, as the header
			})
		})
		if t.OnNew != nil {
			lined(ui.Row(c).Shrink(0).AlignItems(ui.Center).Padding(0, 0, 0, u.SmallSpacing)).Children(func() {
				b := ui.ButtonBase(c.Key("kirigo-tab-new")).Size(28, 28).Radius(rad).Center().
					Label(newText).Tooltip(newText).Cursor(ui.CursorPointer)
				if b.Hovered() {
					st.Hovered.paint(b, st.hover(p))
				}
				b.Children(func() {
					if svg := Icon("tab-new", u.IconSmall); svg != nil {
						ui.Icon(c, svg).Size(u.IconSmall, u.IconSmall).TextColor(p.HeaderText)
					} else {
						ui.Text(c, "+").FontSize(16).TextColor(p.HeaderText)
					}
				})
				if b.Clicked() {
					adding = true
				}
			})
		}
		lined(ui.Box(c).Width(u.LargeSpacing).Shrink(0))
	})
	// What the bar did, once it is built: the tabs change under it.
	switch {
	case closing >= 0:
		t.Close(closing)
	case moving[0] >= 0:
		t.Move(moving[0], moving[1])
	case t.Active != t.told: // a click or a key chose it
		t.Select(t.Active)
	}
	if adding {
		t.OnNew()
	}
}
