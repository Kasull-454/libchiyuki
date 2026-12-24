// Package appmenu shows a MyGO window's menu where KDE Plasma shows the
// menus of its apps: in the Global Menu widget of a panel, and in the
// "application menu" button of KWin's title bars. It is what Qt does for
// Plasma's apps:
//
//   - the menu is published on the session bus as a com.canonical.dbusmenu
//     object, which Plasma reads and whose items it triggers;
//   - the window tells KWin where it is: on Wayland with the
//     org_kde_kwin_appmenu protocol, on X11 with the
//     _KDE_NET_WM_APPMENU_SERVICE_NAME and _KDE_NET_WM_APPMENU_OBJECT_PATH
//     properties.
//
// The menu is a mygo.Menu, the same an app gives Window.SetMenu: give it
// both, with WindowOptions.AutoHideMenuBar, and GTK's menu bar stays
// hidden while its shortcuts keep working.
//
// Items with a Click or a submenu are shown, and of the roles without a
// Click those the package performs itself: quit, close, minimize and
// togglefullscreen (the editing roles act on web pages, which a native
// window has not). Checkbox and radio items toggle as in GTK's menus.
package appmenu

import (
	"strings"
	"sync"

	"github.com/godbus/dbus/v5"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/i18n"
)

// Menu is a window's menu, published on the session bus.
type Menu struct {
	win  *mygo.Window
	menu *mygo.Menu
	conn *dbus.Conn
	path dbus.ObjectPath

	// run runs a function on the main thread: mygo.RunOnMain, or the
	// tests' own.
	run func(func())

	mu       sync.Mutex
	revision uint32
	ids      map[*mygo.MenuItem]int32
	items    map[int32]*mygo.MenuItem
	next     int32
	closed   bool

	native *nativeMenu
}

// Export publishes menu as w's menu, for Plasma's global menu and KWin's
// application menu button. Call it on the main thread, once the window is
// made; it returns an error where there is no session bus.
func Export(w *mygo.Window, menu *mygo.Menu) (*Menu, error) {
	conn, err := dbus.ConnectSessionBus()
	if err != nil {
		return nil, err
	}
	m := newMenu(conn, w, menu, mygo.RunOnMain)
	if err := m.serve(); err != nil {
		conn.Close()
		return nil, err
	}
	m.native = attach(w, m.Service(), string(m.path))
	w.OnClosed(m.Close)
	return m, nil
}

var lastPath struct {
	sync.Mutex
	n int
}

func newMenu(conn *dbus.Conn, w *mygo.Window, menu *mygo.Menu, run func(func())) *Menu {
	lastPath.Lock()
	lastPath.n++
	n := lastPath.n
	lastPath.Unlock()
	return &Menu{
		win: w, menu: menu, conn: conn, run: run,
		path:  dbus.ObjectPath("/MenuBar/" + itoa(n)),
		ids:   map[*mygo.MenuItem]int32{},
		items: map[int32]*mygo.MenuItem{},
		next:  1, revision: 1,
	}
}

// Service and Path are where the menu is on the session bus.
func (m *Menu) Service() string { return m.conn.Names()[0] }

func (m *Menu) Path() string { return string(m.path) }

// Menu is the menu shown.
func (m *Menu) Menu() *mygo.Menu { return m.menu }

// Update tells Plasma that the menu changed: items added, removed,
// relabeled, enabled or checked.
func (m *Menu) Update() {
	m.mu.Lock()
	m.revision++
	rev := m.revision
	closed := m.closed
	m.mu.Unlock()
	if !closed && m.conn != nil {
		m.conn.Emit(m.path, iface+".LayoutUpdated", rev, int32(0))
	}
}

// SetMenu shows another menu.
func (m *Menu) SetMenu(menu *mygo.Menu) {
	m.mu.Lock()
	m.menu = menu
	m.mu.Unlock()
	m.Update()
}

// Close withdraws the menu.
func (m *Menu) Close() {
	m.mu.Lock()
	if m.closed {
		m.mu.Unlock()
		return
	}
	m.closed = true
	m.mu.Unlock()
	m.native.release()
	m.conn.Close()
}

// Available reports whether Plasma shows apps' menus: whether its menu
// service (kded's appmenu module) runs on the session bus. A window's own
// menu button is then still useful where no panel has a Global Menu
// widget, which the bus does not tell.
func Available() bool {
	conn, err := dbus.SessionBus()
	if err != nil {
		return false
	}
	var has bool
	err = conn.BusObject().Call("org.freedesktop.DBus.NameHasOwner", 0, "com.canonical.AppMenu.Registrar").Store(&has)
	return err == nil && has
}

// roleLabels are the labels of the roles the package performs, Italian
// and English.
var roleLabels = map[mygo.MenuRole][2]string{
	mygo.RoleQuit:             {"Esci", "Quit"},
	mygo.RoleClose:            {"Chiudi la finestra", "Close Window"},
	mygo.RoleMinimize:         {"Riduci a icona", "Minimize"},
	mygo.RoleToggleFullScreen: {"Schermo intero", "Full Screen"},
}

var roleKeys = map[mygo.MenuRole]string{
	mygo.RoleQuit:             "CmdOrCtrl+Q",
	mygo.RoleClose:            "CmdOrCtrl+W",
	mygo.RoleToggleFullScreen: "F11",
}

// roleDefault is the label MyGO gives a role, which an app did not choose.
func roleDefault(r mygo.MenuRole) string {
	defaultsMu.Lock()
	defer defaultsMu.Unlock()
	if l, ok := defaults[r]; ok {
		return l
	}
	m := mygo.NewMenu([]*mygo.MenuItem{{Role: r}})
	l := m.Items()[0].Label
	defaults[r] = l
	return l
}

var (
	defaultsMu sync.Mutex
	defaults   = map[mygo.MenuRole]string{}
)

func label(it *mygo.MenuItem) string {
	_, known := roleLabels[it.Role]
	if it.Label != "" && (!known || it.Label != roleDefault(it.Role)) {
		return it.Label
	}
	if l, ok := roleLabels[it.Role]; ok {
		if strings.HasPrefix(strings.ToLower(i18n.Locale()), "it") {
			return l[0]
		}
		return l[1]
	}
	return ""
}

func accelerator(it *mygo.MenuItem) string {
	if it.Accelerator != "" || it.Label != "" {
		return it.Accelerator
	}
	return roleKeys[it.Role]
}

// shown tells whether the package shows an item: separators, items with a
// label, but not roles it cannot perform.
func shown(it *mygo.MenuItem) bool {
	if it.Type == mygo.MenuItemSeparator {
		return true
	}
	if it.Role != "" && it.Click == nil && len(it.Submenu) == 0 {
		if _, ok := roleLabels[it.Role]; !ok {
			return false
		}
	}
	return label(it) != ""
}

// perform does the item's Click, or its role's work.
func (m *Menu) perform(it *mygo.MenuItem) {
	if it.Click == nil {
		switch it.Role {
		case mygo.RoleQuit:
			mygo.App.Quit()
			return
		case mygo.RoleClose:
			m.win.Close()
			return
		case mygo.RoleMinimize:
			m.win.Minimize()
			return
		case mygo.RoleToggleFullScreen:
			m.win.ToggleFullScreen()
			return
		}
	}
	if it.Click != nil {
		it.Click(it, m.win)
	}
}

// shortcut is an accelerator ("CmdOrCtrl+Shift+N") as dbusmenu's shortcut
// property: [["Control", "Shift", "N"]].
func shortcut(acc string) [][]string {
	if acc == "" {
		return nil
	}
	var keys []string
	for _, p := range strings.Split(acc, "+") {
		switch strings.ToLower(p) {
		case "cmdorctrl", "commandorcontrol", "ctrl", "control":
			keys = append(keys, "Control")
		case "alt", "option":
			keys = append(keys, "Alt")
		case "shift":
			keys = append(keys, "Shift")
		case "super", "meta", "cmd", "command":
			keys = append(keys, "Super")
		case "":
			keys = append(keys, "+") // "Ctrl++"
		default:
			keys = append(keys, p)
		}
	}
	return [][]string{keys}
}

func itoa(n int) string {
	if n < 10 {
		return string(rune('0' + n))
	}
	return itoa(n/10) + string(rune('0'+n%10))
}

// The menus ForWindow exported, by window.
var (
	forMu  sync.Mutex
	forWin = map[*mygo.Window]*Menu{}
	failed = map[*mygo.Window]bool{} // where Export failed: not again
)

// ForWindow is w's exported menu, menu: exported once, at the first call,
// and shown again (SetMenu) when a later call gives another menu; nil
// removes it. It is what package controls and kirigo call each frame, so an
// app gives its menu to them and has it in Plasma by default. It returns
// nil where the menu cannot be exported (no session bus).
func ForWindow(w *mygo.Window, menu *mygo.Menu) *Menu {
	if w == nil {
		return nil
	}
	forMu.Lock()
	m := forWin[w]
	if menu == nil {
		delete(forWin, w)
		forMu.Unlock()
		if m != nil {
			m.Close()
		}
		return nil
	}
	if m != nil {
		forMu.Unlock()
		if m.Menu() != menu {
			m.SetMenu(menu)
		}
		return m
	}
	if failed[w] {
		forMu.Unlock()
		return nil
	}
	forMu.Unlock()
	m, err := Export(w, menu)
	forMu.Lock()
	defer forMu.Unlock()
	if err != nil {
		debugf("export: %v", err)
		failed[w] = true
		w.OnClosed(func() {
			forMu.Lock()
			delete(failed, w)
			forMu.Unlock()
		})
		return nil
	}
	forWin[w] = m
	w.OnClosed(func() {
		forMu.Lock()
		delete(forWin, w)
		forMu.Unlock()
	})
	return m
}
