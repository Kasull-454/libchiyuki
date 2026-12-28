// Command chiyuki-settings, Chiyuki Settings, is where the user sets the
// Chiyuki look in one place, as darkly-settings and klassy-settings do for
// theirs: the libchiyuki apps' choices (chiyukiappsrc), and the Qt application
// style's and the KWin window decoration's settings, which open in their
// own window (kcmshell6).
package main

import (
	"embed"
	"io/fs"
	"log"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"

	"github.com/Kasull-454/libchiyuki/kirigo"
)

// AppID names the app: its desktop file and its group in chiyukiappsrc.
const AppID = "chiyuki-settings"

//go:embed locales/*.json
var locales embed.FS

// icon is the window's icon. Its source is Chiyuki Look & Feel's
// icons/chiyuki-settings: the SiC gem, with KDE's gear as a drilled brake
// disc and, over it, the C as the caliper: an arc round the disc's centre
// and two straight arms reaching in, their tips rounded round it too, as
// MuseoModerno's C, low and long.
//
//go:embed icons/chiyuki-settings-256.png
var icon []byte

var catalog = func() *i18n.Catalog {
	sub, err := fs.Sub(locales, "locales")
	if err != nil {
		panic(err)
	}
	c, err := i18n.NewCatalog(sub, "en")
	if err != nil {
		panic(err)
	}
	return c
}()

// tr is the message key in the app's language, with its arguments as
// key, value pairs.
func tr(key string, args ...string) string {
	var m map[string]any
	if len(args) > 0 {
		m = map[string]any{}
		for i := 0; i+1 < len(args); i += 2 {
			m[args[i]] = args[i+1]
		}
	}
	return catalog.Format(i18n.Locale(), key, m)
}

// section is an entry of the drawer and the page it opens. Its icon is an
// action icon, drawn in one color as kiriGO draws them: the "preferences-"
// ones of Breeze are in color, and come out as a blot.
type section struct {
	key, title, icon string
	page             func() *kirigo.Page
	// subtitle is the entry's second line, read every frame.
	subtitle func() string
}

type settings struct {
	app     kirigo.App
	current string
	// collapse is the menu's entry that collapses the sidebar.
	collapse *mygo.MenuItem
}

func (s *settings) sections() (chiyuki, plasma []section, about section) {
	chiyuki = []section{
		{"apps", tr("apps"), "window-duplicate", s.appsPage, func() string {
			return tr("styleNow", "name", styleName(s.app.CurrentStyle().Name))
		}},
	}
	module := func(key, icon string, m *module, explain, notInUse string) section {
		return section{key, tr(key), icon,
			func() *kirigo.Page { return modulePage(m, key, explain, notInUse) },
			func() string { return tr(m.status().label()) }}
	}
	plasma = []section{
		module("style", "draw-brush", styleModule, "styleExplain", "styleNotInUse"),
		module("decoration", "window", decorationModule, "decorationExplain", "decorationNotInUse"),
	}
	about = section{"about", tr("about"), "help-about", aboutPage, nil}
	return
}

// show opens section key in the page row.
func (s *settings) show(key string) {
	s.current = key
	clear(moduleActions)
	chiyuki, plasma, about := s.sections()
	for _, sec := range append(append(chiyuki, plasma...), about) {
		if sec.key == key {
			s.app.Pages.ReplaceAll(sec.page())
		}
	}
	s.drawer()
	if s.app.Window != nil {
		s.app.Window.Invalidate()
	}
}

// drawer builds the drawer's entries, in two sections: the Chiyuki apps,
// then Plasma's modules; each with its status under it.
func (s *settings) drawer() {
	chiyuki, plasma, about := s.sections()
	d := s.app.Drawer[:0]
	entry := func(sec section) kirigo.Action {
		a := kirigo.Action{Text: sec.title, Icon: sec.icon, Checked: sec.key == s.current, Key: sec.key,
			Do: func() { s.show(sec.key) }}
		if sec.subtitle != nil {
			a.Subtitle = sec.subtitle()
		}
		return a
	}
	d = append(d, kirigo.Action{Text: tr("sectionChiyuki"), Heading: true, Key: "h-chiyuki"})
	for _, sec := range chiyuki {
		d = append(d, entry(sec))
	}
	d = append(d, kirigo.Action{Text: tr("sectionPlasma"), Heading: true, Key: "h-plasma"})
	for _, sec := range plasma {
		d = append(d, entry(sec))
	}
	d = append(d, kirigo.Action{Text: tr("sectionApp"), Heading: true, Key: "h-app"}, entry(about))
	s.app.Drawer = d
}

// frame runs before each frame is built: the drawer's statuses, the
// module page's header, the menu's collapse entry.
func (s *settings) frame(*ui.Context) {
	s.drawer()
	for _, set := range moduleActions {
		set()
	}
	if s.collapse != nil && s.collapse.Checked != s.app.Sidebar.Collapsed {
		s.collapse.SetChecked(s.app.Sidebar.Collapsed)
		s.app.SetMenu(s.app.Menu)
	}
}

// menu is the app's menu, in Plasma's Global Menu and in the header.
func (s *settings) menu() *mygo.Menu {
	s.collapse = &mygo.MenuItem{ID: "collapse", Label: tr("collapse"), Type: mygo.MenuItemCheckbox,
		Accelerator: "CmdOrCtrl+B", Checked: s.app.Sidebar.Collapsed,
		Click: func(it *mygo.MenuItem, w *mygo.Window) {
			s.app.Sidebar.Collapsed = it.Checked
			w.Invalidate()
		}}
	return mygo.NewMenu([]*mygo.MenuItem{
		{Label: tr("appName"), Submenu: []*mygo.MenuItem{{Role: mygo.RoleQuit}}},
		{Label: tr("menuView"), Submenu: []*mygo.MenuItem{s.collapse, mygo.Separator(), {Role: mygo.RoleToggleFullScreen}}},
		{Label: tr("menuHelp"), Submenu: []*mygo.MenuItem{
			{Label: tr("about"), Click: func(*mygo.MenuItem, *mygo.Window) { s.show("about") }},
		}},
	})
}

// newSettings is the app's state before its window: the first page, the
// drawer, a sidebar that collapses to its icons as System Settings' does.
func newSettings() *settings {
	s := &settings{}
	s.app.Title = tr("appName")
	s.app.AppID = AppID
	s.app.Sidebar = kirigo.Sidebar{Collapsible: true, KeepButtons: true,
		CollapseLabel: tr("collapse"), ExpandLabel: tr("expand")}
	// The app's icon at the top of the sidebar, left of its name, is the
	// button that collapses it (kiriGO's ToggleLogo, given a logo).
	if img, err := ui.DecodeImage(icon); err == nil {
		s.app.Sidebar.LogoImage, s.app.Sidebar.LogoSize = img, 24
	}
	s.app.Frame = s.frame
	s.show("apps")
	return s
}

func aboutPage() *kirigo.Page {
	return &kirigo.Page{
		Title: tr("about"),
		Content: func(c *ui.Context, pc *kirigo.PageContext) {
			kirigo.PlaceholderMessage(c, pc, "preferences-desktop-theme-global", tr("appName"), tr("aboutExplain"))
		},
	}
}

func main() {
	mygo.App.SetName(AppID)
	s := newSettings()
	mygo.App.WhenReady(func() {
		s.app.Menu = s.menu()
		w := s.app.NewWindow(mygo.WindowOptions{Width: 1000, Height: 640})
		if err := w.SetIcon(icon); err != nil {
			log.Print(err)
		}
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
