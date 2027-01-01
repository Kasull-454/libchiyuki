package kirigo

import (
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"

	"github.com/Kasull-454/libchiyuki/appmenu"
	"github.com/Kasull-454/libchiyuki/controls"
	"github.com/Kasull-454/libchiyuki/glass"
	"github.com/Kasull-454/libchiyuki/kde"
	"github.com/Kasull-454/libchiyuki/plasma"
)

// Action is something the user does: an entry of the global drawer, or a
// button of a page's header.
type Action struct {
	Text string
	// Icon is a freedesktop icon name (as "document-save"), from the icon
	// theme; "" or a name the theme lacks shows the text alone.
	Icon string
	// Checked marks the drawer's entry of what the app shows, and a
	// header button that is on.
	Checked bool
	// Do runs when the action is triggered.
	Do func()

	// SVG is drawn in place of Icon, in its own colors (currentColor the
	// text's), as a system's logo.
	SVG *ui.SVG
	// Subtitle is a second line under the drawer entry's text, as a
	// folder or a status.
	Subtitle string
	// Menu builds the action's menu, drawn in the window: the drawer
	// entry's context menu, and the header button's own menu where the
	// action has no Do (else its context menu).
	Menu func(m *ui.Menu)
	// Heading makes the drawer entry a section's title, which is not
	// chosen: with Icon and Do it has a small button at its end, as "add",
	// labeled Subtitle; with Menu, a button opening it.
	Heading bool
	// Key tells drawer entries apart across frames where they move, as
	// tabs reordered; "" is the entry's place.
	Key string
}

// Page is a page of the row: a header with its title and actions, over its
// content.
type Page struct {
	Title   string
	Actions []Action
	// Leading are actions before the title, after the back or menu
	// button: a tool of the page itself, as a toggle for its toolbar.
	Leading []Action
	// Content builds the page's content, in a column that scrolls.
	Content func(c *ui.Context, p *PageContext)
	// Key tells pages apart where titles repeat; "" is the title.
	Key string
	// Bare gives Content the whole column under the header, without the
	// scroll and the margins: for a view that fills the page, as a
	// terminal or a map.
	Bare bool
	// Background is the page's color in place of the scheme's view, under
	// its header too, which then draws none: a terminal's background, so
	// that header and content are one surface. Zero is the scheme's.
	Background ui.Color

	// Width is the page's width in grid units (as App.ColumnWidth) where it
	// is the last of the row with columns before it: the column just before
	// takes the rest, at least ColumnWidth, as a list beside its detail. 0
	// is the rest, as before. Where the window has no room for both, the
	// page narrows down to MinWidth (0: 20 grid units), then the row shows
	// it alone.
	Width, MinWidth float32
	// Resizable puts a handle on the page's left edge, over the separator,
	// where it is beside the column before: dragging it changes Width,
	// between MinWidth and what leaves ColumnWidth to that column, and a
	// double click gives back the width it had first. OnResize gets the
	// new Width when the drag ends, for the app to keep it.
	Resizable bool
	OnResize  func(width float32)

	// Closable puts a button at the end of the page's actions that closes
	// it, a side view, with the pages after it; then OnClose runs, for the
	// app to clear what the view showed. It is not on the first page, nor
	// where the window is narrow: the back button does it there.
	// CloseLabel is the button's text ("": "Chiudi vista laterale", "Close
	// side view" in English).
	Closable   bool
	OnClose    func()
	CloseLabel string

	// firstWidth is Width as the row first showed the page, for the double
	// click.
	firstWidth float32
}

// closeLabel is the text of the page's close button, in the app's
// language.
func (p *Page) closeLabel() string {
	if p.CloseLabel != "" {
		return p.CloseLabel
	}
	if english() {
		return "Close side view"
	}
	return "Chiudi vista laterale"
}

// english reports whether the app shows English, among the languages it
// says it is written in (mygo.App.SetLanguages, or its catalogs). An app
// that says none is English to MyGO, but not here, as the Chiyuki apps
// are written in Italian.
func english() bool {
	langs := mygo.App.Languages()
	if len(langs) == 1 && langs[0] == "en" {
		return false
	}
	return strings.HasPrefix(i18n.Locale(), "en")
}

func (p *Page) key() string {
	if p.Key != "" {
		return p.Key
	}
	return p.Title
}

// PageContext is what a page's content knows of where it is.
type PageContext struct {
	App *App
	// Width is the page's width, and Wide whether it is wide enough for
	// two columns of its own (a form's labels beside their fields).
	Width float32
	Wide  bool
	// Palette is the app's colors, and Style how its widgets are drawn.
	Palette Palette
	Style   Style
}

// PageStack is the pages of the row, the first at the left: Kirigami's
// PageRow.
type PageStack struct{ pages []*Page }

// Push adds a page at the end.
func (s *PageStack) Push(p *Page) { s.pages = append(s.pages, p) }

// Pop removes the last page, but not the first.
func (s *PageStack) Pop() {
	if len(s.pages) > 1 {
		s.pages = s.pages[:len(s.pages)-1]
	}
}

// PopTo removes the pages after page i.
func (s *PageStack) PopTo(i int) {
	if i >= 0 && i < len(s.pages) {
		s.pages = s.pages[:i+1]
	}
}

// PushAfter removes the pages after from, then pushes p: what a page does
// when it opens another, as a list opens the detail of a row.
func (s *PageStack) PushAfter(from *Page, p *Page) {
	for i, q := range s.pages {
		if q == from {
			s.pages = s.pages[:i+1]
			break
		}
	}
	s.Push(p)
}

// ReplaceAll makes p the only page: what the global drawer's entries do.
func (s *PageStack) ReplaceAll(p *Page) { s.pages = []*Page{p} }

// Depth is the number of pages; Top the last one.
func (s *PageStack) Depth() int { return len(s.pages) }

func (s *PageStack) Top() *Page {
	if len(s.pages) == 0 {
		return nil
	}
	return s.pages[len(s.pages)-1]
}

// App is a Kirigami-like application window: Kirigami's
// ApplicationWindow, with a GlobalDrawer and a PageRow.
type App struct {
	Title string
	// Drawer is the global drawer's entries; none hides the drawer.
	Drawer []Action
	// Pages is the row of pages.
	Pages PageStack
	// Settings, where not nil, are the app's settings: "Impostazioni &
	// info" at the bottom of the sidebar opens them in their own window
	// (OpenSettings), with the app's About page last.
	Settings *Settings
	// Tabs, where not nil, is a tab bar under the header of the main view,
	// the row's first page, as wide as it, as one bar with the header: the
	// side pages after it have none. nil is no tabs.
	Tabs *TabBar
	// Units are the layout's sizes; zero is DefaultUnits.
	Units Units
	// ColumnWidth and DrawerWidth are in grid units: 0 is 20 and 14.
	ColumnWidth, DrawerWidth float32
	// Menu is the app's menu: in Plasma's Global Menu, in the application
	// menu button of the header ("N" in KWin's layout) and, where the
	// layout has no such button, in a menu button of the last page's
	// header. Its shortcuts work while it is hidden. Set it before
	// NewWindow, or call SetMenu.
	Menu *mygo.Menu
	// MenuAtEnd puts the app's menu button back where it was before
	// v0.5.10: at the end of the last page's header, or among the window's
	// buttons where KWin's layout has "N". By default it is first in the
	// header of the main view, the first page shown, wide or narrow, with
	// the sidebar expanded, collapsed or closed; never among the window's
	// buttons nor in the sidebar. Where the window is narrow the drawer's
	// button comes after it, with its own icon (sidebar-expand), so the two
	// are not the same three lines.
	MenuAtEnd bool
	// MenuAtStart, with MenuAtEnd, puts the menu button at the start where
	// the window is wide alone; MenuAlwaysAtStart, the default now, wins
	// over MenuAtEnd. They are for the apps made before v0.5.10.
	//
	// MenuAtStart puts the app's menu button, where the window is wide, at
	// the start of the first page's header, the top left of the pages
	// beside the sidebar, also where KWin's layout has it among the
	// window's buttons ("N"); with Sidebar.ToggleAt ToggleHeader the
	// sidebar's top left has the collapse button. Where the window is
	// narrow it stays where it is without.
	MenuAtStart       bool
	MenuAlwaysAtStart bool
	// Window is the window, once NewWindow made it (or the app set it).
	Window *mygo.Window
	// Style is how the app draws its widgets; nil is the user's choice
	// (StyleFor).
	Style *Style
	// AppID names the app's group in chiyukiappsrc ([App][AppID]); "" is the
	// app's name (mygo.App.Name).
	AppID string

	// Sidebar is how the drawer looks where the window is wide: its
	// header, its footer, and whether it collapses to its icons.
	Sidebar Sidebar
	// HeaderCenter builds what stays centered in the window over the
	// pages' headers, HeaderCenterWidth DIPs wide (0: 20 grid units), as a
	// search field; where the window is narrow it takes the place of the
	// last page's title.
	HeaderCenter      func(c *ui.Context)
	HeaderCenterWidth float32
	// Frame runs at the start of every frame, before the drawer and the
	// pages are built: the app sets them for what it shows now there (the
	// drawer's entries, a page's title). Overlay builds what goes over the
	// whole window at its end, as the app's dialogs.
	Frame, Overlay func(c *ui.Context)

	drawerOpen bool
	// firstShown is the first page the row shows, this frame.
	firstShown int
	// toasts are the messages to show (Notify), asking the question over
	// the window (Ask).
	toastMu sync.Mutex
	toasts  []ui.Toast
	asking  *Confirm
	// collapsedRead tells that the sidebar's collapse was read from
	// chiyukiappsrc, collapsedKept what it has there.
	collapsedRead, collapsedKept bool
	// resizing is the page whose handle the pointer drags.
	resizing *Page
	bar      controls.Bar
	// theme is MyGO's theme in the style, made from base for style.
	theme struct {
		base  *ui.Theme
		style Style
		t     *ui.Theme
	}
	// glass is the window where the style was translucent when NewWindow
	// made it.
	glass *glass.Window
	// seeThrough draws as a translucent, blurred window would, without
	// one: for the tests' snapshots.
	seeThrough bool
}

// NewWindow makes the app's window, its content the app's view (or
// o.Content, a view that builds a.View in it): frameless,
// as the app draws its headers and the window's buttons, with GTK's menu
// bar hidden (its shortcuts still work). Where the style is translucent
// (Style.Translucent) the window is too, blurred behind by KWin (package
// glass).
func (a *App) NewWindow(o mygo.WindowOptions) *mygo.Window {
	if o.Title == "" {
		o.Title = a.Title
	}
	if o.MinWidth == 0 {
		o.MinWidth = 360
	}
	if o.MinHeight == 0 {
		o.MinHeight = 320
	}
	if o.Content == nil {
		o.Content = ui.View(a.View) // an app's own view calls a.View in it
	}
	if l := a.pref(prefLanguage); l != "" { // the language chosen in Aspetto
		mygo.App.SetLocale(l)
	}
	o.Frameless = true
	o.AutoHideMenuBar = true
	if st := a.CurrentStyle(); st.Translucent() {
		a.glass = glass.NewWindow(o, glass.Options{Radius: int(st.WindowRadius + 0.5)})
		a.Window = a.glass.Window
	} else {
		a.Window = mygo.NewWindow(o)
	}
	a.Window.OnClosed(a.CloseSettings) // the settings go with the window
	return a.Window
}

// SetMenu sets the app's menu (Menu), or removes it for nil; after
// changing the menu's items, call it again for Plasma to show them.
func (a *App) SetMenu(m *mygo.Menu) {
	same := m == a.Menu
	a.Menu = m
	if a.Window == nil {
		return
	}
	if e := appmenu.ForWindow(a.Window, m); e != nil && same {
		e.Update()
	}
	a.Window.Invalidate()
}

func (a *App) units() Units {
	if a.Units.GridUnit == 0 {
		return DefaultUnits
	}
	return a.Units
}

// Palette is the app's colors, as the color scheme has them now.
func (a *App) Palette() Palette { return plasma.Current() }

// CurrentStyle is how the app draws its widgets now: Style, or the
// user's choice, with the transparency chosen (kde.Settings.Transparency):
// opaque, every surface full and no lights (Style.Opaque).
func (a *App) CurrentStyle() Style {
	return withTransparency(a.rawStyle(), kde.Current().Transparency)
}

// styledTheme is the color scheme's MyGO theme in style st, made again
// only when either changes.
func (a *App) styledTheme(st Style) *ui.Theme {
	base := plasma.CurrentTheme()
	if a.theme.t == nil || a.theme.base != base || a.theme.style != st {
		a.theme.base, a.theme.style, a.theme.t = base, st, st.Theme(base)
	}
	return a.theme.t
}

// opacity is how opaque a background of opacity op is drawn: opaque in a
// window that is not translucent, and no less than 0.9 where KWin does not
// blur behind it, so that the text reads.
func (a *App) opacity(op float32) float32 {
	switch {
	case a.seeThrough:
		return op
	case a.glass == nil || op >= 1:
		return 1
	case !a.glass.Blurred():
		return max(op, 0.9)
	}
	return op
}

// View is the app's view: give it to a window as ui.View(app.View) where
// NewWindow does not make the window.
func (a *App) View(c *ui.Context) {
	p := a.Palette()
	st := a.CurrentStyle()
	a.syncBlur()
	c.SetTheme(a.styledTheme(st))
	u := a.units()
	c.Root().Background(ui.Transparent)
	if a.Frame != nil {
		a.Frame(c)
	}
	defer a.confirmDialog(c, p, st, u) // over the app's overlay
	if a.Overlay != nil {
		defer a.Overlay(c)
	}
	a.showToasts(c)
	a.keepCollapsed()

	var win controls.Window
	if a.Window != nil {
		win = a.Window
	}
	a.bar.Window = win
	// The icons at rest in the header's text, fainter: Plasma's inactive
	// text is all but lost on glass. The rest Plasma's.
	a.bar.Colors = controls.Colors{Text: p.HeaderText, Muted: p.HeaderText.Alpha(0.75)}
	a.bar.HeaderH = u.HeaderHeight
	a.bar.AppMenu = a.Menu
	a.bar.KDEMenu = nil // the bar's own
	a.bar.AppID = a.AppID

	w, _ := c.Size()
	colW := a.ColumnWidth
	if colW == 0 {
		colW = 20
	}
	colW *= u.GridUnit
	drawerW := a.DrawerWidth
	if drawerW == 0 {
		drawerW = 14
	}
	drawerW *= u.GridUnit
	wide := w >= colW*2
	fullDrawerW := drawerW
	if wide && a.sidebarCollapsed(false) {
		drawerW = a.collapsedWidth(u)
	}
	hasDrawer := len(a.Drawer) > 0 || len(a.Sidebar.Bottom) > 0 || a.Settings != nil && !a.Settings.NoSidebarEntry
	// Where the window is wide, the app's menu leaves the window's buttons
	// for the start of the pages: the sidebar's top left keeps its own.
	a.bar.NoAppMenuButton = a.menuAtStart(wide)
	if wide {
		a.drawerOpen = false
	}

	frame := ui.Row(c).Fill().AlignItems(ui.Stretch)
	if a.glass != nil {
		frame.Radius(a.glass.Radius()).Clip()
	} else if !a.seeThrough {
		frame.Background(p.Window)
	}
	frame.Children(func() {
		if a.glass != nil || a.seeThrough {
			st.lights(c) // under the pages, through their glass
		}
		left := true // the window's left buttons go in the first header
		if wide && hasDrawer {
			a.drawer(c, p, st, u, drawerW, false)
			left = false
		}
		pages := a.Pages.pages
		avail := w
		if wide && hasDrawer {
			avail -= drawerW
		}
		lay := rowLayout(pages, wide, avail, colW, u.GridUnit)
		first := max(0, len(pages)-lay.n)
		a.firstShown = first
		for i := first; i < len(pages); i++ {
			last := i == len(pages)-1
			width := colW
			switch {
			case last:
				width = lay.last // 0: the last takes the rest
			case i == len(pages)-2 && lay.last > 0:
				width = 0 // the last has its width: the one before takes the rest
			}
			back := !wide && i > 0
			var h *handle
			if last && lay.n > 1 && lay.last > 0 && pages[i].Resizable {
				h = &handle{min: lay.min, max: avail - colW, shown: lay.last}
			}
			a.column(c, p, st, u, pages[i], i, width, left && i == first, last, back, hasDrawer && !wide && i == first && i == 0, wide, h)
		}
		if len(pages) == 0 {
			ui.Column(c).Grow(1)
		}
	})
	if wide && a.HeaderCenter != nil {
		a.headerCenter(c, u, w)
	}
	if !wide && hasDrawer && a.drawerOpen {
		a.overlayDrawer(c, p, st, u, min(fullDrawerW, w*0.85))
	}
}

// header is a page's or the drawer's header: draggable, with the window's
// buttons on its sides where they go.
func (a *App) header(c *ui.Context, p Palette, st Style, u Units, bg ui.Color, left, right, line bool, fill func()) {
	padL, padR := float32(u.LargeSpacing), float32(u.LargeSpacing)
	if left {
		padL = a.bar.LeftPad(padL)
	}
	if right {
		padR = a.bar.RightPad(padR)
	}
	row := ui.Row(c).Height(u.HeaderHeight).Shrink(0).Padding(0, padR, 0, padL).Gap(u.SmallSpacing).Background(bg)
	if line { // else the bar under it draws the line
		row.BorderWidth(0, 0, 1, 0).BorderColor(st.separator(p))
	}
	row = a.bar.TitleBar(row)
	row.Children(func() {
		if left {
			a.bar.Left(c)
		}
		fill()
		if right {
			a.bar.Right(c)
		}
	})
}

// column is a page of the row.
func (a *App) column(c *ui.Context, p Palette, st Style, u Units, pg *Page, i int, width float32, left, right, back, menu, wide bool, h *handle) {
	col := ui.Column(c.Key("kirigo-page-" + pg.key())).AlignItems(ui.Stretch).Shrink(0).
		Background(a.pageBackground(p, st, pg)).
		Transition(ui.ElementTransition{
			Enter:     &ui.Motion{X: 48},
			Exit:      &ui.Motion{X: 48},
			Animation: &snappy,
		})
	if width > 0 {
		col.Width(width)
	} else {
		col.Grow(1).MinWidth(0)
	}
	if !right { // the separator before the next page
		col.BorderWidth(0, 1, 0, 0).BorderColor(st.separator(p))
	}
	col.Children(func() {
		if h != nil {
			a.resizeHandle(c, p, u, pg, *h)
		}
		headerBg := p.Header.Alpha(a.opacity(st.HeaderOpacity))
		if st.Seamless {
			headerBg = ui.Transparent // the page's own background, with no seam: Header and View differ in most schemes
		}
		if pg.Background != (ui.Color{}) {
			headerBg = ui.Transparent // the page's own color, under its header too
		}
		tabs := a.Tabs != nil && len(a.Tabs.Tabs) > 0 && i == 0
		a.header(c, p, st, u, headerBg, left, right, !tabs, func() {
			atStart := a.menuAtStart(wide)
			if a.menuAlways() && i == a.firstShown {
				a.appMenuButton(c, p, st, u) // first, before the back and drawer buttons
			}
			if back {
				if a.iconButton(c, p, st, u, "go-previous", "Indietro").Clicked() {
					a.Pages.PopTo(i - 1)
				}
			} else if menu {
				icon, label := "application-menu", "Menu"
				if a.menuAlways() && a.Menu != nil {
					icon, label = "sidebar-expand", drawerLabel()
				}
				if a.iconButton(c, p, st, u, icon, label).Clicked() {
					a.drawerOpen = !a.drawerOpen
				}
			}
			if atStart && !a.menuAlways() && i == a.firstShown {
				a.appMenuButton(c, p, st, u)
			}
			a.actions(c, p, st, u, pg, pg.Leading, "lead")
			if right && !wide && a.HeaderCenter != nil {
				ui.Row(c).Grow(1).Shrink(1).MinWidth(0).AlignItems(ui.Center).Children(func() { a.HeaderCenter(c) })
			} else {
				ui.Text(c, pg.Title).FontSize(15).Bold().TextColor(p.HeaderText).Grow(1).Shrink(1).Ellipsis("…").
					Padding(0, 0, 0, u.SmallSpacing)
			}
			a.actions(c, p, st, u, pg, pg.Actions, "action")
			if pg.Closable && wide && i > 0 {
				if a.iconButton(c.Key("kirigo-close-"+pg.key()), p, st, u, "window-close", pg.closeLabel()).Clicked() {
					a.Pages.PopTo(i - 1)
					if pg.OnClose != nil {
						pg.OnClose()
					}
				}
			}
			if right && !atStart {
				a.appMenuButton(c, p, st, u)
			}
		})
		if tabs {
			a.tabBar(c, p, st, u, headerBg)
		}
		cw := width
		if cw == 0 {
			cw, _ = c.Size()
		}
		pc := &PageContext{App: a, Width: cw, Wide: wide && cw >= 26*u.GridUnit, Palette: p, Style: st}
		if pg.Bare {
			ui.Column(c).Grow(1).MinHeight(0).AlignItems(ui.Stretch).Children(func() {
				if pg.Content != nil {
					pg.Content(c, pc)
				}
			})
			return
		}
		ui.Scroll(c).Grow(1).Padding(u.LargeSpacing * 2).Gap(u.LargeSpacing * 1.5).Children(func() {
			if pg.Content != nil {
				pg.Content(c, pc)
			}
		})
	})
}

// menuAlways reports whether the app's menu button is always first in the
// main view's header: unless MenuAtEnd.
func (a *App) menuAlways() bool { return !a.MenuAtEnd || a.MenuAlwaysAtStart }

// menuAtStart reports whether the app's menu button goes at the start of
// the first page's header: always (menuAlways), else where the window is
// wide with MenuAtStart.
func (a *App) menuAtStart(wide bool) bool { return a.menuAlways() || a.MenuAtStart && wide }

// drawerLabel is the narrow window's drawer button's text, where the app's
// menu has the three lines (menuAlways).
func drawerLabel() string {
	if english() {
		return "Show sidebar"
	}
	return "Mostra la barra laterale"
}

// appMenuButton is the app's menu button in a page's header, where the
// window's buttons have none.
func (a *App) appMenuButton(c *ui.Context, p Palette, st Style, u Units) {
	if a.Menu == nil || a.bar.Shows(kde.AppMenu) {
		return
	}
	if e := a.iconButton(c.Key("kirigo-app-menu"), p, st, u, "application-menu", "Menu dell'applicazione"); e.Clicked() && a.Window != nil {
		r := e.Bounds()
		go controls.OpenAppMenu(a.Window, a.Menu, a.bar.KDEMenu, r.X, r.Y+r.H)
	}
}

// actions draws a page's header buttons: kind tells Leading ("lead") and
// Actions ("action") apart in their keys.
func (a *App) actions(c *ui.Context, p Palette, st Style, u Units, pg *Page, acts []Action, kind string) {
	for k, act := range acts {
		ac := c.Key("kirigo-" + kind + "-" + pg.key() + "-" + itoa(k))
		var e ui.Element
		if act.SVG != nil || Icon(act.Icon, u.IconSmall) != nil {
			e = a.actionButton(ac, p, st, u, act)
		} else {
			e = ui.Button(ac, act.Text)
		}
		if act.Checked { // a toggle that is on, as a toolbar shown
			st.Pressed.paint(e, st.hover(p))
		}
		switch {
		case act.Menu != nil && act.Do == nil:
			e.PopoverMenuButton(act.Menu)
		case act.Menu != nil:
			e.PopoverMenu(act.Menu)
		}
		if act.Do != nil && e.Clicked() {
			act.Do()
		}
	}
}

// actionButton is iconButton for an action: its SVG, else its icon.
func (a *App) actionButton(c *ui.Context, p Palette, st Style, u Units, act Action) ui.Element {
	if act.SVG == nil {
		return a.iconButton(c, p, st, u, act.Icon, act.Text)
	}
	e := ui.ButtonBase(c).Size(30, 30).Radius(st.ButtonRadius).Center().TextColor(p.HeaderText).
		Label(act.Text).Tooltip(act.Text).Cursor(ui.CursorPointer)
	if e.Pressed() {
		st.Pressed.paint(e, st.hover(p))
	} else if e.Hovered() {
		st.Hovered.paint(e, st.hover(p))
	}
	e.Children(func() { ui.Image(c, act.SVG).Size(u.IconSmall, u.IconSmall).TextColor(p.HeaderText) })
	return e
}

// pageBackground is page pg's color: its own, else the scheme's view, as
// opaque as the style makes the pages.
func (a *App) pageBackground(p Palette, st Style, pg *Page) ui.Color {
	if pg.Background != (ui.Color{}) {
		return pg.Background
	}
	return p.View.Alpha(a.opacity(st.ViewOpacity))
}

// Opacity is how opaque the pages are drawn now: the style's, in a window
// that is translucent, 1 in one that is not, as the pages' own colors
// (Page.Background) should be.
func (a *App) Opacity() float32 { return a.opacity(a.CurrentStyle().ViewOpacity) }

// iconButton is a quiet button with a theme icon, as Kirigami's toolbar
// buttons.
func (a *App) iconButton(c *ui.Context, p Palette, st Style, u Units, icon, label string) ui.Element {
	e := ui.ButtonBase(c).Size(30, 30).Radius(st.ButtonRadius).Center().TextColor(p.HeaderText).
		Label(label).Tooltip(label).Cursor(ui.CursorPointer)
	if e.Pressed() {
		st.Pressed.paint(e, st.hover(p))
	} else if e.Hovered() {
		st.Hovered.paint(e, st.hover(p))
	}
	e.Children(func() {
		if svg := Icon(icon, u.IconSmall); svg != nil {
			ui.Icon(c, svg).Size(u.IconSmall, u.IconSmall)
		} else {
			ui.Text(c, label)
		}
	})
	return e
}

// drawer is the global drawer as a sidebar, or inside the overlay.
func (a *App) drawer(c *ui.Context, p Palette, st Style, u Units, width float32, overlay bool) {
	bg := p.Window // opaque over the pages
	if !overlay {
		bg = bg.Alpha(a.opacity(st.DrawerOpacity))
	}
	d := ui.Column(c.Key("kirigo-drawer")).Shrink(0).AlignItems(ui.Stretch).Background(bg)
	if !a.sidebarCollapsed(overlay) || !a.Sidebar.KeepButtons {
		d.Width(width) // else as wide as its header, the window's buttons in it
	}
	if !overlay {
		d.BorderWidth(0, 1, 0, 0).BorderColor(st.separator(p))
	}
	collapsed := a.sidebarCollapsed(overlay)
	d.Children(func() {
		a.header(c, p, st, u, ui.Transparent, !collapsed || a.Sidebar.KeepButtons, false, true, func() {
			a.sidebarHead(c, p, st, u, collapsed)
		})
		ui.Scroll(c).Grow(1).Padding(u.MediumSpacing).Gap(2).Children(func() {
			for i, act := range a.Drawer {
				key := act.Key
				if key == "" {
					key = itoa(i)
				}
				dc := c.Key("kirigo-entry-" + key)
				if act.Heading {
					a.drawerHeading(dc, p, st, u, act, collapsed, i == 0)
					continue
				}
				a.drawerEntry(c, dc, p, st, u, act, collapsed)
			}
		})
		a.sidebarBottom(c, p, st, u, collapsed)
		a.sidebarFooter(c, p, st, u, collapsed)
	})
}

// drawerEntry is an entry of the drawer, made in dc (its key), its
// children in c: its icon, text and subtitle, lit where Checked;
// collapsed, the icon alone.
func (a *App) drawerEntry(c, dc *ui.Context, p Palette, st Style, u Units, act Action, collapsed bool) {
	// Collapsed, the entries keep their height: the icons stay
	// where they were, beside nothing.
	h := float32(34)
	if act.Subtitle != "" {
		h = 46
	}
	row := ui.ButtonBase(dc).Height(h).Radius(st.FrameRadius).Padding(0, u.LargeSpacing).
		Label(act.Text).Cursor(ui.CursorPointer)
	if collapsed {
		row.Padding(0).Center().Tooltip(act.Text)
	}
	// The muted lines in the text's color, fainter: the scheme's
	// inactive text can be all but lost on a translucent drawer.
	fg, muted := p.Text, p.Text.Alpha(0.7)
	if act.Checked {
		fg = st.selectedText(p)
		muted = fg.Alpha(0.75)
	}
	switch {
	case act.Checked:
		st.Selected.paint(row, st.accent(p))
	case row.Pressed():
		st.Pressed.paint(row, st.hover(p))
	case row.Hovered():
		st.Hovered.paint(row, st.hover(p))
	}
	row.Transition(ui.ElementTransition{Colors: true, Duration: 120 * time.Millisecond})
	row.Children(func() {
		inner := ui.Row(c).Gap(u.LargeSpacing).AlignItems(ui.Center).Grow(1).MinWidth(0)
		if collapsed {
			inner.Justify(ui.Center) // the icon alone
		}
		inner.Children(func() {
			if act.SVG != nil {
				ui.Image(c, act.SVG).Size(u.IconSmall, u.IconSmall).TextColor(fg).Shrink(0)
			} else if svg := Icon(act.Icon, u.IconSmall); svg != nil {
				ui.Icon(c, svg).Size(u.IconSmall, u.IconSmall).TextColor(fg).Shrink(0)
			}
			if collapsed {
				return
			}
			ui.Column(c).Grow(1).Shrink(1).MinWidth(0).Gap(1).Children(func() {
				ui.Text(c, act.Text).TextColor(fg).SingleLine().Ellipsis("…")
				if act.Subtitle != "" {
					ui.Text(c, act.Subtitle).FontSize(11.5).TextColor(muted).SingleLine().Ellipsis("…")
				}
			})
		})
	})
	if act.Menu != nil {
		row.PopoverMenu(act.Menu)
	}
	if row.Clicked() {
		a.drawerOpen = false
		if act.Do != nil {
			act.Do()
		}
	}
}

// drawerHeading is a section's title among the drawer's entries, with
// the action's small button at its end when it has an icon and Do; a
// collapsed drawer shows the title alone, in the middle.
func (a *App) drawerHeading(c *ui.Context, p Palette, st Style, u Units, act Action, collapsed, first bool) {
	top := float32(u.LargeSpacing * 1.5)
	if first {
		top = u.SmallSpacing
	}
	if collapsed {
		// The title alone, in the middle: the sections stay where they
		// were.
		ui.Row(c).Height(28).Shrink(0).AlignItems(ui.Center).Justify(ui.Center).Padding(top, u.SmallSpacing, 0, u.SmallSpacing).Children(func() {
			ui.Text(c, act.Text).FontSize(12).Bold().TextColor(p.Text.Alpha(0.7)).SingleLine().Ellipsis("…").Shrink(1).MinWidth(0)
		})
		return
	}
	ui.Row(c).Height(28).Shrink(0).AlignItems(ui.Center).Padding(top, u.SmallSpacing, 0, u.LargeSpacing).Children(func() {
		ui.Text(c, act.Text).FontSize(12).Bold().TextColor(p.Text.Alpha(0.7)).Grow(1).SingleLine().Ellipsis("…")
		if act.Do != nil && (act.SVG != nil || Icon(act.Icon, u.IconSmall) != nil) {
			e := a.actionButton(c, p, st, u, Action{Text: act.Subtitle, Icon: act.Icon, SVG: act.SVG})
			e.Size(24, 24)
			if e.Clicked() {
				act.Do()
			}
		}
		if act.Menu != nil {
			a.iconButton(c.Key("menu"), p, st, u, "overflow-menu", act.Text).Size(24, 24).PopoverMenuButton(act.Menu)
		}
	})
}

// overlayDrawer is the drawer over a narrow window, with a scrim that
// closes it.
func (a *App) overlayDrawer(c *ui.Context, p Palette, st Style, u Units, width float32) {
	ui.Box(c.Key("kirigo-scrim")).Absolute().Top(0).Left(0).Fill().Background(ui.RGBA(0, 0, 0, 0.35)).
		Transition(ui.ElementTransition{Enter: &ui.Motion{}, Exit: &ui.Motion{}}).
		OnClick(func() { a.drawerOpen = false })
	ui.Row(c.Key("kirigo-overlay")).Absolute().Top(0).Left(0).Bottom(0).AlignItems(ui.Stretch).
		Shadow(0, 0, 24, 0, ui.RGBA(0, 0, 0, 0.35)).
		Transition(ui.ElementTransition{Enter: &ui.Motion{X: -width, Opacity: 1}, Exit: &ui.Motion{X: -width, Opacity: 1},
			Animation: &snappy}).
		Children(func() { a.drawer(c, p, st, u, width, true) })
}

var snappy = ui.Snappy

func itoa(i int) string { return strconv.Itoa(i) }
