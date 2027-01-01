package kirigo

import (
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/Kasull-454/libchiyuki/kde"
)

// Settings is the app's settings, the same in every kiriGO app: an entry
// at the bottom of the main window's sidebar, "Impostazioni & info", opens
// them in a window of their own, a kiriGO window with the sections in its
// sidebar and "Informazioni", the app's About page, at its bottom.
type Settings struct {
	// Label and Icon are the sidebar's entry: "" is "Impostazioni & info"
	// ("Settings & info" in English) and "configure".
	Label, Icon string
	// NoSidebarEntry leaves that entry out: the settings open from the
	// app's menu alone (OpenSettings), for an app whose sidebar only
	// navigates its views.
	NoSidebarEntry bool
	// Sections are the app's sections, in their order. kiriGO puts its
	// own "Aspetto" (AppearanceKey) after the first, as "Generale" comes
	// first in the Chiyuki apps, then "Aspetto", then the others.
	Sections []SettingsSection
	// NoAppearance leaves kiriGO's Aspetto out; Appearance builds the
	// app's own rows after its standard ones (as a terminal's colors), in
	// the same form.
	NoAppearance bool
	Appearance   func(c *ui.Context, pc *PageContext, f *Form)
	// About is the last section, at the sidebar's bottom.
	About About
	// Width and Height are the window's first size: 0 is 900 and 660. The
	// window keeps the size the user gives it.
	Width, Height float32
	// OnClose is told the window closed, for the app to apply what it
	// keeps until then.
	OnClose func()

	current string
	// colorMode and scaleMode are the Aspetto section's choices of colors
	// and of the window buttons ("system" or "custom"); installed the KDE
	// schemes, read once the window opens.
	colorMode, scaleMode string
	installed []kde.NamedScheme
	app       *App
	win       *mygo.Window
	pages     map[string]*Page
}

// SettingsSection is a section of the settings: an entry of the window's
// sidebar, and its page.
type SettingsSection struct {
	// Key tells the section, for OpenSettings: "" is the title.
	Key, Title, Icon string
	// Content builds the page, as a Page's: a FormLayout, its groups
	// (Form.Section) and rows.
	Content func(c *ui.Context, pc *PageContext)
	// Bare gives Content the whole page, as Page.Bare.
	Bare bool
}

func (s SettingsSection) key() string {
	if s.Key != "" {
		return s.Key
	}
	return s.Title
}

// AboutKey is the About section's key, for OpenSettings: "Informazioni su
// Nome" in the app's menu opens it.
const AboutKey = "kirigo-about"

// About is the app's About page, the settings' last section.
type About struct {
	// Image is the app's icon, 64 DIPs; else Icon, a theme icon's name;
	// else the sidebar's LogoImage.
	Image ui.ImageSource
	Icon  string
	// Name is the app's: "" is App.Title. Tagline is a line under it;
	// Version "" is mygo.App.Version().
	Name, Tagline, Version string
	// License and Website are rows under it ("MIT", a URL).
	License, Website string
	// Credits are what the app is made with; MyGO and libchiyuki follow.
	Credits []Credit
	// Content builds more, under the credits.
	Content func(c *ui.Context, pc *PageContext)
}

// Credit is a row of the credits: a name, what it gives or its license,
// and its address.
type Credit struct{ Name, What, URL string }

// settingsTexts are the settings' words, in the app's language.
type settingsWords struct{ entry, title, about, credits, version, license, website string }

func settingsTexts() settingsWords {
	if english() {
		return settingsWords{"Settings & info", "Settings", "About", "Credits", "Version", "License", "Website"}
	}
	return settingsWords{"Impostazioni & info", "Impostazioni", "Informazioni", "Riconoscimenti", "Versione", "Licenza", "Sito"}
}

// settingsEntry is the main sidebar's entry that opens the settings.
func (a *App) settingsEntry() Action {
	s := a.Settings
	label, icon := s.Label, s.Icon
	if label == "" {
		label = settingsTexts().entry
	}
	if icon == "" {
		icon = "configure"
	}
	return Action{Key: "kirigo-settings", Text: label, Icon: icon, Do: func() { a.OpenSettings("") }}
}

// newSettingsWindow makes the settings' window; tests replace it. It is
// set in init: NewWindow's view opens the settings.
var newSettingsWindow func(k *App, o mygo.WindowOptions) *mygo.Window

func init() {
	newSettingsWindow = func(k *App, o mygo.WindowOptions) *mygo.Window { return k.NewWindow(o) }
}

// OpenSettings opens the settings' window at section key: "" is the one
// shown last (else the first), AboutKey the About page. Where the window
// is open, it shows that section and comes to the front. The app's menu
// calls it: "Impostazioni…" (Ctrl+,) with "", "Informazioni su Nome" with
// AboutKey.
func (a *App) OpenSettings(key string) {
	s := a.Settings
	if s == nil {
		return
	}
	if key != "" {
		s.current = key
	}
	k := a.settingsApp()
	if s.win == nil { // a window anew: the choices as the files have them now
		s.colorMode, s.scaleMode, s.installed = "", "", nil
	}
	if s.win != nil {
		s.win.Focus()
		s.win.Invalidate()
		return
	}
	w, h := s.Width, s.Height
	if w == 0 {
		w = 900
	}
	if h == 0 {
		h = 660
	}
	s.win = newSettingsWindow(k, mygo.WindowOptions{
		Title: settingsTexts().title + " – " + a.aboutName(), Width: int(w), Height: int(h),
		MinWidth: 560, MinHeight: 440, StateKey: "kirigo-settings",
	})
	if s.win != nil {
		win := s.win
		win.OnClosed(func() {
			if s.win == win {
				s.win = nil
			}
			if s.OnClose != nil {
				s.OnClose()
			}
		})
	}
}

// CloseSettings closes the settings' window, where it is open. The main
// window's closing does it.
func (a *App) CloseSettings() {
	if s := a.Settings; s != nil && s.win != nil {
		s.win.Close()
	}
}

// SettingsOpen reports whether the settings' window is open.
func (a *App) SettingsOpen() bool { return a.Settings != nil && a.Settings.win != nil }

// aboutName is the app's name, as the About page says it.
func (a *App) aboutName() string {
	if a.Settings != nil && a.Settings.About.Name != "" {
		return a.Settings.About.Name
	}
	return a.Title
}

// settingsApp is the settings' window's kiriGO app, made once: the app's
// style and colors, the sections in its sidebar and About at its bottom.
func (a *App) settingsApp() *App {
	s := a.Settings
	if s.app == nil {
		s.app = &App{}
	}
	k := s.app
	words := settingsTexts()
	k.Title = words.title
	k.AppID, k.Style, k.Units = a.AppID, a.Style, a.Units
	k.Sidebar.Title = words.title
	k.Frame = func(*ui.Context) { a.syncSettings() }
	a.syncSettings()
	return k
}

// syncSettings makes the settings' window show the section chosen: its
// entry lit, its page.
func (a *App) syncSettings() {
	s := a.Settings
	k := s.app
	words := settingsTexts()
	cur := s.current
	sections := a.settingsSections()
	found := cur == AboutKey
	for _, sec := range sections {
		found = found || sec.key() == cur
	}
	if !found {
		cur = AboutKey
		if len(sections) > 0 {
			cur = sections[0].key()
		}
		s.current = cur
	}
	k.Drawer = k.Drawer[:0]
	for _, sec := range sections {
		key := sec.key()
		k.Drawer = append(k.Drawer, Action{
			Key: "kirigo-settings-" + key, Text: sec.Title, Icon: sec.Icon, Checked: key == cur,
			Do: func() { s.current = key; a.syncSettings() },
		})
	}
	k.Sidebar.Bottom = []Action{{
		Key: AboutKey, Text: words.about, Icon: "help-about", Checked: cur == AboutKey,
		Do: func() { s.current = AboutKey; a.syncSettings() },
	}}
	if s.pages == nil {
		s.pages = map[string]*Page{}
	}
	pg := s.pages[cur]
	if pg == nil {
		pg = &Page{Key: "kirigo-settings-" + cur}
		s.pages[cur] = pg
	}
	if cur == AboutKey {
		pg.Title, pg.Content, pg.Bare = words.about, a.aboutPage, false
	} else {
		for _, sec := range sections {
			if sec.key() == cur {
				pg.Title, pg.Content, pg.Bare = sec.Title, sec.Content, sec.Bare
			}
		}
	}
	if k.Pages.Top() != pg {
		k.Pages.ReplaceAll(pg)
	}
}

// settingsSections are the sections in the window's sidebar: the app's,
// with kiriGO's Aspetto after the first.
func (a *App) settingsSections() []SettingsSection {
	s := a.Settings
	if s.NoAppearance {
		return s.Sections
	}
	out := make([]SettingsSection, 0, len(s.Sections)+1)
	if len(s.Sections) > 0 {
		out = append(out, s.Sections[0])
	}
	out = append(out, a.appearanceSection())
	if len(s.Sections) > 1 {
		out = append(out, s.Sections[1:]...)
	}
	return out
}

// aboutPage is the About section: the app's icon, name, tagline and
// version, then its license, website and credits.
func (a *App) aboutPage(c *ui.Context, pc *PageContext) {
	ab := a.Settings.About
	p := pc.Palette
	words := settingsTexts()
	version := ab.Version
	if version == "" {
		version = mygo.App.Version()
	}
	ui.Column(c).Gap(8).AlignItems(ui.Center).Padding(16, 0).Children(func() {
		switch {
		case ab.Image != nil:
			ui.Image(c, ab.Image).Size(64, 64)
		case Icon(ab.Icon, 64) != nil:
			ui.Image(c, Icon(ab.Icon, 64)).Size(64, 64)
		case a.Sidebar.LogoImage != nil:
			ui.Image(c, a.Sidebar.LogoImage).Size(64, 64)
		}
		ui.Text(c, a.aboutName()).FontSize(19).Bold().TextColor(p.Text)
		if ab.Tagline != "" {
			ui.Text(c, ab.Tagline).TextColor(p.Text.Alpha(0.7))
		}
		if version != "" {
			ui.Text(c, words.version+" "+version).FontSize(12).TextColor(p.Text.Alpha(0.6))
		}
	})
	credits := append(ab.Credits[:len(ab.Credits):len(ab.Credits)],
		Credit{"MyGO", "MIT", "https://github.com/egoist/mygo"},
		Credit{"libchiyuki", "MIT", "https://github.com/Kasull-454/libchiyuki"},
	)
	FormLayout(c, pc, func(f *Form) {
		if ab.License != "" || ab.Website != "" {
			f.Section(a.aboutName())
			if ab.License != "" {
				f.Row(words.license, func() { ui.Text(c, ab.License) })
			}
			if ab.Website != "" {
				f.Row(words.website, func() { ui.Link(c, ab.Website, ab.Website) })
			}
		}
		f.Section(words.credits)
		for i, cr := range credits {
			f.Row(cr.Name, func() {
				ui.Column(c.Key(i)).Gap(2).AlignItems(ui.Start).Shrink(1).MinWidth(0).Children(func() {
					if cr.What != "" {
						ui.Text(c, cr.What).FontSize(12.5).TextColor(p.Text.Alpha(0.7))
					}
					if cr.URL != "" {
						ui.Link(c, cr.URL, cr.URL).FontSize(12.5)
					}
				})
			})
		}
	})
	if ab.Content != nil {
		ab.Content(c, pc)
	}
}
