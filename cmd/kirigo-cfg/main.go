// Command kirigo-cfg, kiriGO-cfg, is a dummy of the editor of chiyukiappsrc,
// the choices the libchiyuki apps share: it reads the file, lets the user
// change [General] and each app's group, shows where each value comes
// from, previews it, and shows the file it would write. It writes
// nothing: the changes stay in memory.
package main

import (
	"log"

	"github.com/egoist/mygo"

	"github.com/Kasull-454/libchiyuki/kirigo"
)

// AppID names the app: its group in chiyukiappsrc, too.
const AppID = "kirigo-cfg"

type cfg struct {
	app   kirigo.App
	st    *state
	saved string // the file as read, to tell the changes
	group string // the group shown
	note  string // a message for the group shown, cleared on leaving it
}

func newCfg() *cfg {
	s := &cfg{st: load()}
	s.saved = s.st.ini()
	s.app.Title = "kiriGO-cfg"
	s.app.AppID = AppID
	s.show(general)
	return s
}

// dirty reports whether the state differs from the file.
func (s *cfg) dirty() bool { return s.st.ini() != s.saved }

func title(group string) string {
	if group == general {
		return "Tutte le app"
	}
	return group[len("App]["):]
}

// show opens group's page ("" is the page that adds an app), and rebuilds
// the drawer.
func (s *cfg) show(group string) {
	s.group, s.note = group, ""
	if group == "" {
		s.app.Pages.ReplaceAll(s.addPage())
	} else {
		s.app.Pages.ReplaceAll(s.groupPage(group))
	}
	s.app.Drawer = []kirigo.Action{{Text: "Tutte le app", Icon: "preferences-desktop-theme-global",
		Checked: group == general, Do: func() { s.show(general) }}}
	for _, id := range s.st.apps {
		g := appGroup(id)
		s.app.Drawer = append(s.app.Drawer, kirigo.Action{Text: id, Icon: "application-x-executable",
			Checked: group == g, Do: func() { s.show(g) }})
	}
	s.app.Drawer = append(s.app.Drawer, kirigo.Action{Text: "Aggiungi app…", Icon: "list-add",
		Checked: group == "", Do: func() { s.show("") }})
	if s.app.Window != nil {
		s.app.Window.Invalidate()
	}
}

func main() {
	mygo.App.SetName(AppID)
	s := newCfg()
	mygo.App.WhenReady(func() {
		s.app.Menu = mygo.NewMenu([]*mygo.MenuItem{
			{Label: "kiriGO-cfg", Submenu: []*mygo.MenuItem{{Role: mygo.RoleQuit}}},
		})
		s.app.NewWindow(mygo.WindowOptions{Width: 1000, Height: 640})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
