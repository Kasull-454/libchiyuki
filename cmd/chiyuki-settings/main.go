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

// section is an entry of the drawer and the page it opens.
type section struct {
	key, title, icon string
	page             func() *kirigo.Page
}

type settings struct {
	app     kirigo.App
	current string
}

func (s *settings) sections() []section {
	return []section{
		{"apps", tr("apps"), "preferences-desktop-theme-global", s.appsPage},
		{"style", tr("style"), "preferences-desktop-theme-applications", func() *kirigo.Page { return modulePage(styleModule, "style", "styleExplain", "styleNotInUse") }},
		{"decoration", tr("decoration"), "preferences-desktop-theme-windowdecorations", func() *kirigo.Page {
			return modulePage(decorationModule, "decoration", "decorationExplain", "decorationNotInUse")
		}},
		{"about", tr("about"), "help-about", aboutPage},
	}
}

// show opens section key in the page row.
func (s *settings) show(key string) {
	s.current = key
	s.app.Drawer = s.app.Drawer[:0]
	for _, sec := range s.sections() {
		if sec.key == key {
			s.app.Pages.ReplaceAll(sec.page())
		}
		s.app.Drawer = append(s.app.Drawer, kirigo.Action{
			Text: sec.title, Icon: sec.icon, Checked: sec.key == key,
			Do: func() { s.show(sec.key) },
		})
	}
	if s.app.Window != nil {
		s.app.Window.Invalidate()
	}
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
	s := &settings{}
	s.app.Title = tr("appName")
	s.show("apps")
	mygo.App.WhenReady(func() {
		s.app.Menu = mygo.NewMenu([]*mygo.MenuItem{
			{Label: tr("appName"), Submenu: []*mygo.MenuItem{{Role: mygo.RoleQuit}}},
		})
		w := s.app.NewWindow(mygo.WindowOptions{Width: 960, Height: 620})
		if err := w.SetIcon(icon); err != nil {
			log.Print(err)
		}
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
