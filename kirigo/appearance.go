package kirigo

import (
	"errors"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"

	"github.com/Kasull-454/libchiyuki/controls"
	"github.com/Kasull-454/libchiyuki/kde"
)

// AppearanceKey is the settings' "Aspetto" section's key, for
// OpenSettings: the same in every app, after the first of the app's own
// ("Generale"). Its choices are the app's, in chiyukiappsrc ([App][id]):
// the language, the window buttons' size, the transparency and the color
// scheme, with a gallery of the ready and installed schemes.
const AppearanceKey = "kirigo-appearance"

// The keys of chiyukiappsrc the Aspetto section writes.
const (
	prefStyle        = "Style"
	prefLanguage     = "Language"
	prefScale        = "Scale"
	prefTransparency = "Transparency"
	prefColorScheme  = "ColorScheme"
	prefCollapsed    = "SidebarCollapsed"
)

// appearanceWords are the section's words, in the app's language.
type appearanceWords struct {
	title, language, system, custom                                  string
	style, styleSystem, styleKirigo                                  string
	buttons, buttonsDetail                                           string
	transparency, translucent, opaque, transparencyDetail, nextStart string
	colors, colorsLabel, ready, installed, imported, importScheme    string
	importTitle, fromPrefs, fromPlasma, fromApp, breezeAuto          string
	chooseBelow, noInstalled, fromHere                               string
	makeup, managed                                                  string
}

func appearanceTexts() appearanceWords {
	if english() {
		return appearanceWords{
			"Appearance", "Language", "System", "Custom",
			"Style", "Style, colors, window buttons and transparency as the system's (Plasma, Chiyuki MakeUp).",
			"kiriGO's style, in Breeze's colors as light or dark as the system: change the colors below.",
			"Window buttons", "S 80%, M 100%, L 125%, XL 150%. «System» follows the choice for every Chiyuki app (Chiyuki MakeUp), else KDE's.",
			"Transparency", "See-through", "Opaque", "«System» follows the choice for every Chiyuki app, else the style's.", "From the next start.",
			"Colors", "Color scheme", "Ready", "Installed", "Imported", "Import a scheme…",
			"Import a KDE color scheme (.colors)", "The one chosen for every Chiyuki app: ", "Plasma's: ", "The app's own: ",
			"Breeze, as light or dark as the system.", "Choose a scheme below, or import one.", "No KDE color scheme installed.", "Chosen for this app: ",
			"Chiyuki MakeUp", "Managed by Chiyuki MakeUp, for every Chiyuki app: ",
		}
	}
	return appearanceWords{
		"Aspetto", "Lingua", "Sistema", "Personalizzato",
		"Stile", "Stile, colori, pulsanti della finestra e trasparenza come il sistema (Plasma, Chiyuki MakeUp).",
		"Lo stile di kiriGO, con i colori di Breeze chiari o scuri come il sistema: i colori si cambiano qui sotto.",
		"Pulsanti della finestra", "S 80%, M 100%, L 125%, XL 150%. «Sistema» segue la scelta per tutte le app Chiyuki (Chiyuki MakeUp), se no quella di KDE.",
		"Trasparenza", "Trasparente", "Opaca", "«Sistema» segue la scelta per tutte le app Chiyuki, se no quella dello stile.", "Vale dal prossimo avvio.",
		"Colori", "Schema colori", "Pronti", "Installati", "Importato", "Importa uno schema…",
		"Importa uno schema colori di KDE (.colors)", "Quello scelto per tutte le app Chiyuki: ", "Quello di Plasma: ", "Quello dell'app: ",
		"Breeze, chiaro o scuro come il sistema.", "Scegli uno schema qui sotto, o importane uno.", "Nessuno schema colori di KDE installato.", "Scelto per quest'app: ",
		"Chiyuki MakeUp", "Gestito da Chiyuki MakeUp, per tutte le app Chiyuki: ",
	}
}

// appID is the app's group name in chiyukiappsrc.
func (a *App) appID() string {
	if a.AppID != "" {
		return a.AppID
	}
	return mygo.App.Name()
}

// pref is the app's own value of key in chiyukiappsrc ([App][id]), ""
// where it inherits.
func (a *App) pref(key string) string {
	v, _ := kde.ReadConfig(kde.PrefsFile).Get("App]["+a.appID(), key)
	return strings.TrimSpace(v)
}

// general is the value of key for every Chiyuki app ([General] of
// chiyukiappsrc), as Chiyuki MakeUp sets it: "" where it sets none.
func general(key string) string {
	v, _ := kde.ReadConfig(kde.PrefsFile).Get("General", key)
	return strings.TrimSpace(v)
}

// inherit is the first choice of a row, the app's choice taken away: the
// system's, or Chiyuki MakeUp's where it manages the key for every app.
func inherit(w appearanceWords, key string) string {
	if general(key) != "" {
		return w.makeup
	}
	return w.system
}

// managedNote is the row's note where Chiyuki MakeUp manages the key and
// the app does not choose: what it chose, by its label.
func (a *App) managedNote(w appearanceWords, key string, label func(string) string) (string, bool) {
	g := general(key)
	if g == "" || a.pref(key) != "" {
		return "", false
	}
	return w.managed + label(g), true
}

// setPref writes key in the app's group of chiyukiappsrc, or removes it for
// "", and says where that failed.
func (a *App) setPref(key, value string) {
	// The settings' window, where it is open, is where the user chose.
	shown := a
	if a.Settings != nil && a.Settings.win != nil && a.Settings.app != nil {
		shown = a.Settings.app
		a.Settings.win.Invalidate()
	}
	if err := kde.WritePref("App]["+a.appID(), key, value); err != nil {
		shown.NotifyError(err)
	}
	if a.Window != nil {
		a.Window.Invalidate()
	}
}

// appearanceSection is the settings' Aspetto section.
func (a *App) appearanceSection() SettingsSection {
	return SettingsSection{Key: AppearanceKey, Title: appearanceTexts().title, Icon: "preferences-desktop-theme", Content: a.appearancePage}
}

// languages are the languages the app is written in, where it says more
// than English alone.
func languages() []string {
	langs := mygo.App.Languages()
	if len(langs) < 2 {
		return nil
	}
	return langs
}

// styleNames are kiriGO's styles as the Stile row offers them.
var styleNames = [][2]string{{"breeze", "Breeze"}, {"darkly", "Darkly"}, {"aurora", "Aurora"}}

// styleLabel is a style's name as the Stile row shows it.
func styleLabel(v string) string {
	for _, n := range styleNames {
		if strings.EqualFold(n[0], v) {
			return n[1]
		}
	}
	return v
}

// systemColors reports whether the app's ColorScheme is no choice of
// colors: none, Plasma's, or the Breeze a kiriGO style starts with.
func systemColors(v string) bool {
	return v == "" || strings.EqualFold(v, kde.FromPlasma) || strings.EqualFold(v, kde.SchemeBreezeAuto)
}

// appearancePage is the Aspetto section, as SiC-tty's: the style (the
// system's, or one of kiriGO's), the language, the window buttons and the
// transparency, then the colors, the system's or chosen in a gallery, or
// imported. The choices are the app's, in chiyukiappsrc; then the app's
// own rows (Settings.Appearance).
func (a *App) appearancePage(c *ui.Context, pc *PageContext) {
	s := a.Settings
	w := appearanceTexts()
	cur := kde.Current()
	style := strings.ToLower(a.pref(prefStyle))
	if s.colorMode == "" {
		s.colorMode, s.scaleMode = "system", "system"
		if !systemColors(a.pref(prefColorScheme)) {
			s.colorMode = "custom"
		}
		if a.pref(prefScale) != "" {
			s.scaleMode = "custom"
		}
	}
	FormLayout(c, pc, func(f *Form) {
		// The style first: "Sistema" takes every choice back to the
		// system's; one of kiriGO's starts in Breeze as the system is.
		ids, labels := []string{""}, []string{inherit(w, prefStyle)}
		for _, n := range styleNames {
			ids, labels = append(ids, n[0]), append(labels, n[1])
		}
		detail := w.styleSystem
		if style != "" {
			detail = w.styleKirigo
		} else if note, ok := a.managedNote(w, prefStyle, styleLabel); ok {
			detail = note
		}
		f.Setting(w.style, detail, func() {
			Segmented(c, "style", style, ids, labels, func(id string) {
				a.setPref(prefStyle, id)
				if id == "" {
					for _, k := range []string{prefColorScheme, prefScale, prefTransparency} {
						a.setPref(k, "")
					}
					s.colorMode, s.scaleMode = "system", "system"
					return
				}
				// Breeze as the system is, unless the app or Chiyuki MakeUp
				// chose the colors.
				if systemColors(a.pref(prefColorScheme)) && general(prefColorScheme) == "" {
					a.setPref(prefColorScheme, kde.SchemeBreezeAuto)
				}
			})
		})
		if langs := languages(); langs != nil {
			ids, labels := []string{""}, []string{w.system}
			for _, l := range langs {
				ids, labels = append(ids, l), append(labels, i18n.Autonym(l))
			}
			f.Setting(w.language, "", func() {
				Segmented(c, "language", a.pref(prefLanguage), ids, labels, func(id string) {
					a.setPref(prefLanguage, id)
					mygo.App.SetLocale(id)
				})
			})
		}
		if controls.Own {
			detail := w.buttonsDetail
			if note, ok := a.managedNote(w, prefScale, strings.ToUpper); ok {
				detail = note
			}
			f.Setting(w.buttons, detail, func() {
				Segmented(c, "scale-mode", s.scaleMode, []string{"system", "custom"}, []string{inherit(w, prefScale), w.custom}, func(id string) {
					s.scaleMode = id
					if id == "system" {
						a.setPref(prefScale, "")
					} else if a.pref(prefScale) == "" {
						a.setPref(prefScale, "m")
					}
				})
				if s.scaleMode == "custom" {
					Segmented(c, "scale", strings.ToLower(a.pref(prefScale)), []string{"s", "m", "l", "xl"},
						[]string{"S", "M", "L", "XL"}, func(id string) { a.setPref(prefScale, id) })
				}
			})
		}
		detail = w.transparencyDetail
		if note, ok := a.managedNote(w, prefTransparency, func(v string) string {
			if strings.EqualFold(v, "opaque") {
				return w.opaque
			}
			return w.translucent
		}); ok {
			detail = note
		}
		if a.NeedsRestartForTransparency() {
			detail = w.nextStart
		}
		f.Setting(w.transparency, detail, func() {
			Segmented(c, "transparency", strings.ToLower(a.pref(prefTransparency)), []string{"", "system", "opaque"},
				[]string{inherit(w, prefTransparency), w.translucent, w.opaque}, func(id string) { a.setPref(prefTransparency, id) })
		})

		f.Section(w.colors)
		chosen := a.pref(prefColorScheme)
		detail = w.fromPlasma + schemeName(cur)
		switch {
		case s.colorMode == "custom" && systemColors(chosen):
			detail = w.chooseBelow
		case s.colorMode == "custom":
			detail = w.fromHere + schemeName(cur)
		case strings.EqualFold(chosen, kde.SchemeBreezeAuto):
			detail = w.breezeAuto
		case cur.SchemeFrom == kde.FromPrefs && general(prefColorScheme) != "" && systemColors(chosen):
			detail = w.managed + schemeName(cur)
		case cur.SchemeFrom == kde.FromPrefs:
			detail = w.fromPrefs + schemeName(cur)
		case cur.SchemeFrom == kde.FromApp:
			detail = w.fromApp + schemeName(cur)
		}
		f.Setting(w.colorsLabel, detail, func() {
			Segmented(c, "colors", s.colorMode, []string{"system", "custom"}, []string{inherit(w, prefColorScheme), w.custom}, func(id string) {
				s.colorMode = id
				if id == "system" {
					// The system's, or Chiyuki MakeUp's; Breeze as the
					// system is where the app has a kiriGO style.
					v := ""
					if style != "" && general(prefColorScheme) == "" {
						v = kde.SchemeBreezeAuto
					}
					a.setPref(prefColorScheme, v)
				}
			})
		})
		swatches(c, pc)
		if s.colorMode == "custom" {
			a.schemeGallery(c, pc, w)
		}
		if s.Appearance != nil {
			s.Appearance(c, pc, f)
		}
	})
}

// swatches are the colors of the scheme in use, as Fattura's Actor shows
// them: window, view, text, accent, positive, neutral, negative, link.
func swatches(c *ui.Context, pc *PageContext) {
	p := pc.Palette
	u := pc.App.units()
	ui.Row(c.Key("kirigo-swatches")).Gap(u.MediumSpacing).Padding(0, 0, 0, u.GridUnit*9+u.LargeSpacing*1.5).Children(func() {
		for i, col := range []ui.Color{p.Window, p.View, p.Text, p.Accent, p.Positive, p.Neutral, p.Negative, p.Link} {
			ui.Box(c.Key(i)).Size(20, 20).Radius(10).Background(col).Border(1, p.Text.Alpha(0.25))
		}
	})
}

// schemeName is the scheme in use's name, as the note says it.
func schemeName(s kde.Settings) string {
	if s.Scheme.Name != "" {
		return s.Scheme.Name
	}
	if s.ColorScheme != "" {
		return s.ColorScheme
	}
	return "Breeze"
}

// schemeGallery is the schemes to choose from, as tiles: the ready ones,
// the KDE schemes installed, the one imported; and "Importa uno schema…",
// a .colors file chosen with the system's dialog.
func (a *App) schemeGallery(c *ui.Context, pc *PageContext, w appearanceWords) {
	s := a.Settings
	u := pc.App.units()
	if s.installed == nil {
		s.installed = kde.InstalledSchemes()
		if s.installed == nil {
			s.installed = []kde.NamedScheme{} // read, none: not again
		}
	}
	chosen := a.pref(prefColorScheme)
	group := func(title string, schemes []kde.NamedScheme, empty string, value func(kde.NamedScheme) string) {
		ui.Column(c.Key("kirigo-schemes-" + title)).Gap(u.MediumSpacing).AlignItems(ui.Stretch).Children(func() {
			ui.Text(c, title).FontSize(12).Bold().TextColor(pc.Palette.Text.Alpha(0.7))
			if len(schemes) == 0 {
				ui.Text(c, empty).FontSize(12).TextColor(pc.Palette.Text.Alpha(0.6))
				return
			}
			ui.Row(c).Gap(u.LargeSpacing * 1.5).Wrap().Children(func() {
				for _, n := range schemes {
					v := value(n)
					if a.schemeTile(c.Key("kirigo-scheme-"+title+"-"+n.ID), c, pc, n, strings.EqualFold(chosen, v)) {
						a.setPref(prefColorScheme, v)
					}
				}
			})
		})
	}
	id := func(n kde.NamedScheme) string { return n.ID }
	group(w.ready, kde.Schemes(), "", id)
	group(w.installed, s.installed, w.noInstalled, id)
	if filepath.IsAbs(chosen) { // a .colors file imported
		if n, ok := kde.LookupScheme(chosen); ok {
			group(w.imported, []kde.NamedScheme{n}, "", func(kde.NamedScheme) string { return chosen })
		}
	}
	ui.Row(c).Children(func() {
		if ui.Button(c.Key("kirigo-scheme-import"), w.importScheme).Clicked() {
			win := pc.App.Window
			go func() {
				paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{Parent: win, Title: w.importTitle,
					Filters: []mygo.FileFilter{{Name: "KDE (.colors)", Extensions: []string{"colors"}}}})
				mygo.RunOnMain(func() {
					if err != nil {
						pc.App.NotifyError(err)
						return
					}
					if len(paths) > 0 {
						if _, ok := kde.LookupScheme(paths[0]); !ok {
							pc.App.NotifyError(errors.New(w.importTitle + ": " + filepath.Base(paths[0])))
							return
						}
						a.setPref(prefColorScheme, paths[0])
					}
				})
			}()
		}
	})
}

// schemeTile previews a scheme, its window around its view, with its text,
// selection and accents; it reports a click.
func (a *App) schemeTile(kc, c *ui.Context, pc *PageContext, n kde.NamedScheme, chosen bool) bool {
	p := pc.Palette
	st := pc.Style
	k := n.Scheme
	rgb := func(c kde.RGB) ui.Color { return ui.RGB(c.R, c.G, c.B) }
	const tileW, tileH = 124, 78
	tile := ui.ButtonBase(kc).Column().Width(tileW).Gap(6).AlignItems(ui.Stretch).
		Label(n.Name).Tooltip(n.Name).Cursor(ui.CursorPointer)
	clicked := tile.Clicked()
	hovered := tile.Hovered()
	tile.Children(func() {
		ui.Box(c).Children(func() {
			ui.Column(c).Size(tileW, tileH).Radius(st.FrameRadius+4).Background(rgb(k.Window)).
				Border(1, rgb(k.WindowText).Alpha(0.18)).Padding(8).Children(func() {
				ui.Column(c).Grow(1).Radius(st.FrameRadius).Background(rgb(k.View)).Padding(6, 8).
					Justify(ui.SpaceBetween).Children(func() {
					ui.Row(c).AlignItems(ui.Center).Gap(4).Children(func() {
						ui.Text(c, "Aa").FontSize(17).TextColor(rgb(k.ViewText)).Grow(1)
						ui.Box(c).Size(14, 10).Radius(3).Background(rgb(k.Selection))
						ui.Box(c).Size(5, 12).Radius(1.5).Background(rgb(k.Focus))
					})
					ui.Row(c).Gap(3).Children(func() {
						for _, col := range []kde.RGB{k.Negative, k.Neutral, k.Positive, k.Link, k.Header, k.Button, k.Hover, k.InactiveText} {
							ui.Box(c).Size(8, 8).Radius(4).Background(rgb(col))
						}
					})
				})
			})
			switch {
			case chosen:
				ui.Box(c).Absolute().Top(-4).Left(-4).Right(-4).Bottom(-4).Radius(st.FrameRadius+8).Border(2, st.accent(p))
			case hovered:
				ui.Box(c).Absolute().Top(-4).Left(-4).Right(-4).Bottom(-4).Radius(st.FrameRadius+8).Border(1, st.hover(p).Alpha(0.6))
			}
		})
		label := ui.Text(c, n.Name).FontSize(12.5).TextColor(p.Text.Alpha(0.7)).TextAlign(ui.Center).SingleLine().Ellipsis("…")
		if chosen {
			label.TextColor(p.Text).Bold()
		}
	})
	return clicked
}
