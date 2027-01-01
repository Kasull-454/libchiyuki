// Command chiyuki-makeup, Chiyuki MakeUp (it was kiriGO-cfg), is the
// editor of chiyukiappsrc, the choices the libchiyuki apps share: it reads
// the file, lets the user change [General] and each app's group, shows
// where each value comes from, previews it, and shows the file. The
// choices with options write to the file at once (kde.WritePref), and the
// apps' Aspetto shows them as "Chiyuki MakeUp"; the window buttons'
// letters, for now, stay in memory.
package main

import (
	_ "embed"
	"log"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/Kasull-454/libchiyuki/kirigo"
)

// AppID names the app: its group in chiyukiappsrc, too.
const AppID = "chiyuki-makeup"

// name is the app's name, as the menu shows it.
const name = "Chiyuki MakeUp"

// icon is the window's icon. Its source is Chiyuki Look & Feel's
// icons/chiyuki-makeup: the sliders of Plasma's System Settings, styled,
// with a sparkle.
//
//go:embed icons/chiyuki-makeup-256.png
var icon []byte

type cfg struct {
	app   kirigo.App
	st    *state
	saved string // the file as read, to tell the changes
	group string // the group shown
	note  string // a message for the group shown, cleared on leaving it
	// menu are the menu's apps, read once "Aggiungi app" shows; readBuild
	// tells a program built with libchiyuki (isChiyuki; tests fake it).
	menu      []menuApp
	readBuild func(path string) bool
}

func newCfg() *cfg {
	s := &cfg{st: load(), readBuild: isChiyuki}
	s.saved = s.st.ini()
	s.app.Title = name
	s.app.AppID = AppID
	// The app's icon at the top of the sidebar, left of its name: the
	// button that collapses it to its icons and expands it again.
	s.app.Sidebar = kirigo.Sidebar{Collapsible: true, KeepButtons: true}
	if img, err := ui.DecodeImage(icon); err == nil {
		s.app.Sidebar.LogoImage, s.app.Sidebar.LogoSize = img, 24
	}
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
			{Label: name, Submenu: []*mygo.MenuItem{{Role: mygo.RoleQuit}}},
		})
		w := s.app.NewWindow(mygo.WindowOptions{Width: 1000, Height: 640})
		if err := w.SetIcon(icon); err != nil {
			log.Print(err)
		}
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
