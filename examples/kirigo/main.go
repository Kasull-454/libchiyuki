// Command kirigo is a trial of package kirigo: a Kirigami-like window with a
// global drawer, a row of pages, and a menu in Plasma's Global Menu and in
// the header's application menu button.
package main

import (
	"fmt"
	"log"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/Kasull-454/libchiyuki/kirigo"
)

type demo struct {
	app      kirigo.App
	formulas bool
	compact  bool
	notify   bool
	name     string
	section  string
}

type gem struct{ name, formula, note string }

var gems = []gem{
	{"Moissanite", "SiC", "Carburo di silicio: più brillante del diamante, quasi altrettanto duro."},
	{"Diamante", "C", "Carbonio in reticolo cubico: il più duro dei minerali."},
	{"Zaffiro", "Al₂O₃", "Corindone blu: il colore viene da tracce di ferro e titanio."},
	{"Smeraldo", "Be₃Al₂Si₆O₁₈", "Berillo verde, colorato dal cromo."},
	{"Ametista", "SiO₂", "Quarzo viola, per il ferro e le radiazioni naturali."},
	{"Topazio", "Al₂SiO₄(F,OH)₂", "Silicato di alluminio e fluoro."},
}

func (d *demo) home() *kirigo.Page {
	var home *kirigo.Page
	home = &kirigo.Page{
		Title: "Gemme",
		Actions: []kirigo.Action{{Text: "Aggiorna", Icon: "view-refresh", Do: func() {
			if d.app.Window != nil {
				d.app.Window.Invalidate()
			}
		}}},
		Content: func(c *ui.Context, pc *kirigo.PageContext) {
			kirigo.InlineMessage(c, pc, kirigo.Information, "Una prova di libchiyuki/kirigo (kiriGO): allarga e stringi la finestra.")
			for i, g := range gems {
				card := kirigo.Card(c.Key(i), pc, func() {
					ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
						kirigo.Heading(c, pc, g.name, 3).Grow(1)
						if d.formulas {
							ui.Text(c, g.formula).TextColor(pc.Palette.MutedText)
						}
					})
					if !d.compact {
						ui.Text(c, g.note).TextColor(pc.Palette.ViewText)
					}
				}).Cursor(ui.CursorPointer)
				if card.Hovered() {
					card.Border(1, pc.Palette.Accent.Alpha(0.6))
				}
				if card.Clicked() {
					d.app.Pages.PushAfter(home, d.detail(g))
				}
			}
		},
	}
	return home
}

func (d *demo) detail(g gem) *kirigo.Page {
	return &kirigo.Page{
		Title: g.name,
		Key:   "gem-" + g.name,
		Actions: []kirigo.Action{{Text: "Chiudi", Icon: "window-close", Do: func() {
			d.app.Pages.PopTo(0)
		}}},
		Content: func(c *ui.Context, pc *kirigo.PageContext) {
			kirigo.Heading(c, pc, g.name, 1)
			ui.Text(c, "Formula: "+g.formula).TextColor(pc.Palette.MutedText)
			ui.Text(c, g.note).TextColor(pc.Palette.ViewText)
			kirigo.InlineMessage(c, pc, kirigo.Positive, "Pagina aperta accanto all'elenco: Kirigami la chiama PageRow.")
			ui.Text(c, fmt.Sprintf("Larghezza della pagina: %.0f DIP (larga: %v)", pc.Width, pc.Wide)).TextColor(pc.Palette.MutedText)
		},
	}
}

func (d *demo) settings() *kirigo.Page {
	return &kirigo.Page{
		Title: "Impostazioni",
		Content: func(c *ui.Context, pc *kirigo.PageContext) {
			kirigo.FormLayout(c, pc, func(f *kirigo.Form) {
				f.Section("Elenco")
				f.Row("Formule", func() {
					if ui.Switch(c, &d.formulas).Changed() {
						d.syncMenu()
					}
				})
				f.Row("Compatto", func() {
					if ui.Switch(c, &d.compact).Changed() {
						d.syncMenu()
					}
				})
				f.Section("Account")
				f.Row("Nome", func() { ui.TextInput(c, &d.name).Grow(1) })
				f.Row("Notifiche", func() { ui.Switch(c, &d.notify) })
			})
			kirigo.InlineMessage(c, pc, kirigo.Information, "Le stesse voci sono nel menu Visualizza: nel menu globale di Plasma e nel pulsante del menu dell'applicazione.")
		},
	}
}

func (d *demo) about() *kirigo.Page {
	return &kirigo.Page{
		Title: "Informazioni",
		Content: func(c *ui.Context, pc *kirigo.PageContext) {
			kirigo.PlaceholderMessage(c, pc, "help-about", "libchiyuki · kiriGO",
				"Finestra, cassetto globale e pagine alla Kirigami, in Go con MyGO, sfocati da KWin.")
		},
	}
}

func (d *demo) drawer() {
	entries := []struct {
		text, icon, key string
		page            func() *kirigo.Page
	}{
		{"Gemme", "folder-favorites", "home", d.home},
		{"Impostazioni", "configure", "settings", d.settings},
		{"Informazioni", "help-about", "about", d.about},
	}
	d.app.Drawer = d.app.Drawer[:0]
	for _, e := range entries {
		d.app.Drawer = append(d.app.Drawer, kirigo.Action{
			Text: e.text, Icon: e.icon, Checked: d.section == e.key,
			Do: func() {
				d.section = e.key
				d.app.Pages.ReplaceAll(e.page())
				d.drawer()
			},
		})
	}
}

// menu is the app's menu: File, Visualizza, Aiuto.
func (d *demo) menu() *mygo.Menu {
	refresh := func(*mygo.MenuItem, *mygo.Window) {
		if d.app.Window != nil {
			d.app.Window.Invalidate()
		}
	}
	return mygo.NewMenu([]*mygo.MenuItem{
		{Label: "File", Submenu: []*mygo.MenuItem{
			{Label: "Torna alle gemme", Accelerator: "CmdOrCtrl+Home", Click: func(*mygo.MenuItem, *mygo.Window) {
				d.app.Drawer[0].Do()
			}},
			{Label: "Impostazioni…", Accelerator: "CmdOrCtrl+,", Click: func(*mygo.MenuItem, *mygo.Window) {
				d.app.Drawer[1].Do()
			}},
			mygo.Separator(),
			{Role: mygo.RoleQuit},
		}},
		{Label: "Visualizza", Submenu: []*mygo.MenuItem{
			{ID: "formulas", Label: "Mostra le formule", Type: mygo.MenuItemCheckbox, Checked: d.formulas,
				Click: func(it *mygo.MenuItem, w *mygo.Window) { d.formulas = it.Checked; refresh(it, w) }},
			mygo.Separator(),
			{ID: "full", Label: "Schede complete", Type: mygo.MenuItemRadio, Checked: !d.compact,
				Click: func(it *mygo.MenuItem, w *mygo.Window) { d.compact = false; refresh(it, w) }},
			{ID: "compact", Label: "Schede compatte", Type: mygo.MenuItemRadio, Checked: d.compact,
				Click: func(it *mygo.MenuItem, w *mygo.Window) { d.compact = true; refresh(it, w) }},
			mygo.Separator(),
			{Role: mygo.RoleToggleFullScreen},
		}},
		{Label: "Aiuto", Submenu: []*mygo.MenuItem{
			{Label: "Informazioni", Click: func(*mygo.MenuItem, *mygo.Window) { d.app.Drawer[2].Do() }},
		}},
	})
}

// syncMenu puts the settings' switches in the menu, for Plasma to show
// them.
func (d *demo) syncMenu() {
	m := d.app.Menu
	if m == nil {
		return
	}
	if it := m.ItemByID("formulas"); it != nil && it.Checked != d.formulas {
		it.SetChecked(d.formulas)
		d.app.SetMenu(m)
	}
	if it := m.ItemByID("compact"); it != nil && it.Checked != d.compact {
		it.SetChecked(d.compact)
		m.ItemByID("full").SetChecked(!d.compact)
		d.app.SetMenu(m)
	}
}

func main() {
	d := &demo{formulas: true, section: "home"}
	d.app.Title = "Chiyuki"
	d.app.Pages.Push(d.home())
	d.drawer()
	mygo.App.WhenReady(func() {
		d.app.Menu = d.menu()
		d.app.NewWindow(mygo.WindowOptions{Width: 1000, Height: 640})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
