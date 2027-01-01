package kirigo

import "github.com/egoist/mygo"

// MenuItems are the app's own entries of its menu, for StandardMenu: each
// list goes first in its menu, before kiriGO's entries.
type MenuItems struct {
	// File has the app's actions (new, open, refresh…); Edit, where not
	// empty, is its own menu; View the app's ways of showing; Help its help.
	File, Edit, View, Help []*mygo.MenuItem
}

// menuWords are the standard menu's words, in the app's language.
type menuWords struct{ file, edit, view, help, settings, about, quit, sidebar, fullScreen string }

func menuTexts() menuWords {
	if english() {
		return menuWords{"File", "Edit", "View", "Help", "Settings…", "About ", "Quit", "Collapse or expand the sidebar", "Full screen"}
	}
	return menuWords{"File", "Modifica", "Visualizza", "Aiuto", "Impostazioni…", "Informazioni su ", "Esci", "Riduci o estendi la barra laterale", "Schermo intero"}
}

// StandardMenu is the app's menu as every kiriGO app has it, with the
// app's own entries (items) first in each:
//
//   - File: the app's, then "Impostazioni…" (Ctrl+,) where the app has
//     Settings, then "Esci" (Ctrl+Q);
//   - Modifica: the app's, where it has some;
//   - Visualizza: the app's, then "Riduci o estendi la barra laterale"
//     (Ctrl+B) where the sidebar is Collapsible, and "Schermo intero"
//     (F11);
//   - Aiuto: the app's, then "Informazioni su Nome", which opens the
//     settings' About page, where the app has Settings.
//
// Set the app's Settings and Sidebar before, and give the menu to Menu
// (or SetMenu).
func (a *App) StandardMenu(items MenuItems) *mygo.Menu {
	w := menuTexts()
	sep := func(list []*mygo.MenuItem) []*mygo.MenuItem {
		if len(list) > 0 {
			return append(list, mygo.Separator())
		}
		return list
	}
	redraw := func() {
		if a.Window != nil {
			a.Window.Invalidate()
		}
	}
	var menus []*mygo.MenuItem

	file := sep(append([]*mygo.MenuItem(nil), items.File...))
	if a.Settings != nil {
		file = append(file, &mygo.MenuItem{Label: w.settings, Accelerator: "CmdOrCtrl+,",
			Click: func(*mygo.MenuItem, *mygo.Window) { a.OpenSettings("") }}, mygo.Separator())
	}
	file = append(file, &mygo.MenuItem{Label: w.quit, Role: mygo.RoleQuit, Accelerator: "CmdOrCtrl+Q"})
	menus = append(menus, &mygo.MenuItem{Label: w.file, Submenu: file})

	if len(items.Edit) > 0 {
		menus = append(menus, &mygo.MenuItem{Label: w.edit, Submenu: items.Edit})
	}

	view := sep(append([]*mygo.MenuItem(nil), items.View...))
	if a.Sidebar.Collapsible {
		view = append(view, &mygo.MenuItem{Label: w.sidebar, Accelerator: "CmdOrCtrl+B",
			Click: func(*mygo.MenuItem, *mygo.Window) { a.Sidebar.Toggle(); redraw() }})
	}
	view = append(view, &mygo.MenuItem{Label: w.fullScreen, Role: mygo.RoleToggleFullScreen, Accelerator: "F11"})
	menus = append(menus, &mygo.MenuItem{Label: w.view, Submenu: view})

	help := append([]*mygo.MenuItem(nil), items.Help...)
	if a.Settings != nil {
		help = append(sep(help), &mygo.MenuItem{Label: w.about + a.aboutName(),
			Click: func(*mygo.MenuItem, *mygo.Window) { a.OpenSettings(AboutKey) }})
	}
	if len(help) > 0 {
		menus = append(menus, &mygo.MenuItem{Label: w.help, Submenu: help})
	}
	return mygo.NewMenu(menus)
}
