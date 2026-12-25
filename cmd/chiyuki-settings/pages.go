package main

import (
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/Kasull-454/libchiyuki/kde"
	"github.com/Kasull-454/libchiyuki/kirigo"
)

// modulePage is the page of a module that opens in its own window: what
// it does, whether Plasma uses it, and the button that opens it.
func modulePage(m module, title, explain, notInUse string) *kirigo.Page {
	var failed string
	return &kirigo.Page{
		Title: tr(title),
		Key:   "module-" + title,
		Content: func(c *ui.Context, pc *kirigo.PageContext) {
			ui.Text(c, tr(explain)).TextColor(pc.Palette.ViewText)
			if !m.installed() {
				kirigo.InlineMessage(c, pc, kirigo.Warning, tr("missing", "plugin", m.plugin))
				return
			}
			if !m.inUse() {
				kirigo.InlineMessage(c, pc, kirigo.Information, tr(notInUse))
			}
			if failed != "" {
				kirigo.InlineMessage(c, pc, kirigo.Error, failed)
			}
			ui.Row(c).Children(func() {
				if ui.Button(c, tr("open")).Clicked() {
					failed = ""
					if err := m.open(); err != nil {
						failed = tr("openFailed", "error", err.Error())
					}
				}
			})
		},
	}
}

// appsPage shows chiyukiappsrc: [General], then each app's group.
func (s *settings) appsPage() *kirigo.Page {
	return &kirigo.Page{
		Title: tr("apps"),
		Key:   "apps",
		Content: func(c *ui.Context, pc *kirigo.PageContext) {
			ks := kde.Current()
			ui.Text(c, tr("appsExplain")).TextColor(pc.Palette.ViewText)
			kirigo.InlineMessage(c, pc, kirigo.Information, tr("readOnly"))
			kirigo.FormLayout(c, pc, func(f *kirigo.Form) {
				prefsRows(c, pc, f, tr("allApps"), ks.Prefs(""))
				for _, id := range ks.PrefsApps() {
					prefsRows(c.Key(id), pc, f, tr("oneApp", "id", id), ks.Prefs(id))
				}
			})
		},
	}
}

// prefsRows are a section of the form with the choices in p.
func prefsRows(c *ui.Context, pc *kirigo.PageContext, f *kirigo.Form, title string, p kde.Prefs) {
	value := func(text string) {
		ui.Text(c, text).TextColor(pc.Palette.ViewText)
	}
	orUnset := func(v string) string {
		if v == "" {
			return tr("unset")
		}
		return v
	}
	f.Section(title)
	f.Row(tr("widgetStyle"), func() { value(orUnset(p.Style)) })
	f.Row(tr("scale"), func() { value(orUnset(strings.ToUpper(p.Scale))) })
	f.Row(tr("icons"), func() { value(orUnset(p.Icons)) })
	f.Row(tr("themeColors"), func() { value(orUnset(p.ThemeColors)) })
	f.Row(tr("layout"), func() {
		if p.Layout == nil {
			value(tr("unset"))
		} else {
			value(p.Layout.String())
		}
	})
	f.Row(tr("hidden"), func() {
		if len(p.Hidden) == 0 {
			value(tr("none"))
		} else {
			b := make([]byte, len(p.Hidden))
			for i, x := range p.Hidden {
				b[i] = byte(x)
			}
			value(string(b))
		}
	})
	f.Row(tr("globalMenu"), func() {
		if p.NoGlobalMenu {
			value(tr("off"))
		} else {
			value(tr("on"))
		}
	})
}
