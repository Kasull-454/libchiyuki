package main

import (
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/Kasull-454/libchiyuki/kde"
	"github.com/Kasull-454/libchiyuki/kirigo"
)

// groupPage is a group's choices, a section after another, with the
// actions that open the preview and the file beside it.
func (s *cfg) groupPage(group string) *kirigo.Page {
	var pg *kirigo.Page
	pg = &kirigo.Page{
		Title: title(group),
		Key:   "group-" + group,
		Actions: []kirigo.Action{
			{Text: "Anteprima", Icon: "view-preview", Do: func() { s.app.Pages.PushAfter(pg, s.previewPage(group)) }},
			{Text: "Il file", Icon: "text-x-generic", Do: func() { s.app.Pages.PushAfter(pg, s.filePage()) }},
		},
		Content: func(c *ui.Context, pc *kirigo.PageContext) {
			kirigo.InlineMessage(c, pc, kirigo.Information, "Le scelte si salvano subito in "+prefsFile+" e le app le mostrano come «Chiyuki MakeUp»; i pulsanti della finestra, per ora, restano in memoria.")
			if s.dirty() {
				kirigo.InlineMessage(c, pc, kirigo.Warning, "Ci sono modifiche non ancora salvate: le vedi in «Il file».")
			}
			if s.note != "" {
				kirigo.InlineMessage(c, pc, kirigo.Error, s.note)
			}
			kirigo.FormLayout(c, pc, func(f *kirigo.Form) {
				section := ""
				for _, k := range keys {
					if k.section != section {
						section = k.section
						f.Section(section)
					}
					f.Row(k.label, func() {
						ui.Column(c).Gap(4).AlignItems(ui.Start).Children(func() {
							s.field(c.Key(group+k.name), pc, group, k)
							if k.name == "Transparency" {
								s.transparencyNote(c, pc)
							}
						})
					})
				}
			})
		},
	}
	return pg
}

// inheritLabel is the first choice of a field: what it gets unset.
func (s *cfg) inheritLabel(group string, k key) string {
	if v, from, ok := s.st.inherited(group, k); ok {
		return "Eredita: " + k.labelOf(v) + " (da " + from + ")"
	}
	return "Come in KDE"
}

// field is the control of k in group: a choice among its values, or the
// button letters, typed, after the choice of setting them.
func (s *cfg) field(c *ui.Context, pc *kirigo.PageContext, group string, k key) {
	inherit := s.inheritLabel(group, k)
	cur := s.st.get(group, k)
	if k.letters() {
		const custom = "Personalizzati"
		sel := inherit
		if cur != nil {
			sel = custom
		}
		ui.Select(c.Key("mode"), &sel, []string{inherit, custom}).MinWidth(180)
		switch {
		case sel == inherit && cur != nil:
			s.change(group, k, nil)
		case sel == custom && cur == nil:
			v, _, _ := s.st.inherited(group, k)
			s.st.set(group, k, &v)
		}
		if v := s.st.get(group, k); v != nil {
			ui.TextInput(c.Key("letters"), v).Width(110).Font("monospace")
			if !validLetters(*v) {
				ui.Text(c, "lettere sconosciute").TextColor(pc.Palette.Negative)
			}
		}
		return
	}
	labels := []string{inherit}
	sel := inherit
	for _, o := range k.options {
		labels = append(labels, o.label)
		if cur != nil && *cur == o.value {
			sel = o.label
		}
	}
	before := sel
	ui.Select(c, &sel, labels).MinWidth(220)
	if sel == before {
		return
	}
	if sel == inherit {
		s.change(group, k, nil)
		return
	}
	for _, o := range k.options {
		if o.label == sel {
			if k.soon[o.value] {
				s.note = o.label + ": kiriGO non ha ancora questo stile."
				return
			}
			v := o.value
			s.change(group, k, &v)
		}
	}
}

// change sets k in group, or unsets it for nil; a key that writes goes to
// the file at once, and holds for the open apps at their next look.
func (s *cfg) change(group string, k key, v *string) {
	if !k.writes {
		s.st.set(group, k, v)
		return
	}
	value := ""
	if v != nil {
		value = *v
	}
	if err := kde.WritePref(group, k.name, value); err != nil {
		s.note = "Non riesco a scrivere " + prefsFile + ": " + err.Error()
		return
	}
	s.st.set(group, k, v)
	s.saved = load().ini() // what the file has now
}

// fromLabel says where a choice in use comes from.
func fromLabel(from string) string {
	switch from {
	case kde.FromApp:
		return "dall'app"
	case kde.FromPrefs:
		return "dalle preferenze"
	}
	return "dal sistema"
}

// transparencyNote is the transparency in use here, where it comes from,
// and whether it waits for the next start.
func (s *cfg) transparencyNote(c *ui.Context, pc *kirigo.PageContext) {
	ks := kde.Current()
	in := "Di sistema"
	if ks.Transparency == kde.TransparencyOpaque {
		in = "Opaca"
	}
	ui.Text(c, "In uso qui: "+in+", "+fromLabel(ks.TransparencyFrom)+".").FontSize(12).TextColor(pc.Palette.MutedText)
	if s.app.NeedsRestartForTransparency() {
		ui.Text(c, "Vale dal prossimo avvio: una finestra nata opaca resta opaca.").FontSize(12).TextColor(pc.Palette.Neutral)
	}
}

// effective is the value group gets for k, and whether anyone sets it.
func (s *cfg) effective(group string, k key) (string, bool) {
	if v := s.st.get(group, k); v != nil {
		return *v, true
	}
	v, _, ok := s.st.inherited(group, k)
	return v, ok
}

func keyNamed(name string) key {
	for _, k := range keys {
		if k.name == name {
			return k
		}
	}
	panic("no key " + name)
}

// previewPage shows group's choices as an app would wear them: a card in
// its style, and a title bar with its buttons.
func (s *cfg) previewPage(group string) *kirigo.Page {
	return &kirigo.Page{
		Title: "Anteprima: " + title(group),
		Key:   "preview",
		Content: func(c *ui.Context, pc *kirigo.PageContext) {
			ks := kde.Current()
			style := kirigo.StyleFor(ks, "")
			if v, ok := s.effective(group, keyNamed("Style")); ok {
				if f, ok := kirigo.Styles[v]; ok {
					style = f(ks)
				}
			}
			left, right := ks.Layout.Left, ks.Layout.Right
			if v, ok := s.effective(group, keyNamed("ButtonsOnLeft")); ok {
				left = kde.ParseButtons(v)
			}
			if v, ok := s.effective(group, keyNamed("ButtonsOnRight")); ok {
				right = kde.ParseButtons(v)
			}
			hidden := ""
			if v, ok := s.effective(group, keyNamed("HiddenButtons")); ok {
				hidden = v
			}
			inStyle := *pc
			inStyle.Style = style
			kirigo.Card(c, &inStyle, func() {
				kirigo.Heading(c, &inStyle, "Stile "+keyNamed("Style").labelOf(style.Name), 3)
				ui.Row(c).Height(36).Gap(4).Padding(0, 8).AlignItems(ui.Center).Radius(style.ButtonRadius).
					Background(pc.Palette.Header).Children(func() {
					buttons(c, pc, style, left, hidden)
					ui.Text(c, "Un'app libchiyuki").Grow(1).TextAlign(ui.Center).TextColor(pc.Palette.HeaderText)
					buttons(c, pc, style, right, hidden)
				})
				ui.Text(c, "Le lettere sono quelle di KWin; i pulsanti nascosti sono sbiaditi.").TextColor(pc.Palette.MutedText)
			})
		},
	}
}

// buttons are a side's buttons as letters on chips, the hidden ones faint.
func buttons(c *ui.Context, pc *kirigo.PageContext, st kirigo.Style, side []kde.Button, hidden string) {
	for i, b := range side {
		if b == kde.Spacer {
			ui.Box(c.Key(i)).Width(10)
			continue
		}
		chip := ui.Box(c.Key(i)).Size(24, 24).Center().Radius(st.ButtonRadius).Background(pc.Palette.Text.Alpha(0.1))
		for j := 0; j < len(hidden); j++ {
			if kde.Button(hidden[j]) == b {
				chip.Opacity(0.3)
			}
		}
		chip.Children(func() { ui.Text(c, string(rune(b))).Font("monospace").TextColor(pc.Palette.HeaderText) })
	}
}

// filePage shows the file the state would write.
func (s *cfg) filePage() *kirigo.Page {
	return &kirigo.Page{
		Title: "Il file",
		Key:   "file",
		Content: func(c *ui.Context, pc *kirigo.PageContext) {
			ui.Text(c, "Le scelte come stanno in ~/.config/"+prefsFile+": le scelte sono già salvate, cambiando solo la loro riga e tenendo commenti e chiavi che non conosce; i pulsanti della finestra, per ora, restano in memoria.").
				TextColor(pc.Palette.MutedText)
			kirigo.Card(c, pc, func() {
				ui.Text(c, s.st.ini()).Font("monospace").TextColor(pc.Palette.ViewText)
			})
		},
	}
}

// addPage adds an app's group: one of the Chiyuki apps found in the menu
// (built with libchiyuki), one found searching the menu, or one by its
// identifier, typed.
func (s *cfg) addPage() *kirigo.Page {
	var id, query, failed string
	if s.menu == nil {
		s.menu = menuApps(s.readBuild)
	}
	add := func(id string) {
		if s.st.addApp(id) {
			s.show(appGroup(id))
		} else {
			failed = "Manca l'identificativo, o l'app c'è già."
		}
	}
	// row is an app of the menu, with the button that adds it.
	row := func(c *ui.Context, pc *kirigo.PageContext, a menuApp) {
		ui.Row(c.Key("app-"+a.ID)).Gap(10).AlignItems(ui.Center).Padding(4, 0).Children(func() {
			if svg := kirigo.Icon(a.Icon, 22); svg != nil {
				ui.Image(c, svg).Size(22, 22).Shrink(0)
			} else {
				ui.Box(c).Size(22, 22).Shrink(0)
			}
			ui.Column(c).Grow(1).Shrink(1).MinWidth(0).Gap(1).Children(func() {
				ui.Text(c, a.Name).TextColor(pc.Palette.ViewText).SingleLine().Ellipsis("…")
				ui.Text(c, a.ID).FontSize(12).TextColor(pc.Palette.Text.Alpha(0.6)).SingleLine().Ellipsis("…")
			})
			if ui.Button(c.Key("add-"+a.ID), "Aggiungi").Clicked() {
				add(a.ID)
			}
		})
	}
	return &kirigo.Page{
		Title: "Aggiungi app",
		Key:   "add",
		Content: func(c *ui.Context, pc *kirigo.PageContext) {
			ui.Text(c, "Le scelte di un'app valgono al posto di quelle di Tutte le app. Il suo identificativo è quello del suo .desktop, il suo Bar.AppID.").
				TextColor(pc.Palette.ViewText)
			if failed != "" {
				kirigo.InlineMessage(c, pc, kirigo.Error, failed)
			}
			var found []menuApp
			for _, a := range s.menu {
				if a.Chiyuki && !slices.Contains(s.st.apps, a.ID) {
					found = append(found, a)
				}
			}
			kirigo.Heading(c, pc, "App Chiyuki nel menu", 3)
			if len(found) == 0 {
				ui.Text(c, "Nessun'altra: quelle fatte con libchiyuki ci sono già tutte.").FontSize(12.5).TextColor(pc.Palette.Text.Alpha(0.65))
			}
			for _, a := range found {
				row(c, pc, a)
			}

			kirigo.Heading(c, pc, "Cerca nel menu", 3)
			ui.TextInput(c.Key("search"), &query).Placeholder("Nome o identificativo").Label("Cerca un'app del menu").FillWidth()
			if q := strings.ToLower(strings.TrimSpace(query)); q != "" {
				n := 0
				for _, a := range s.menu {
					if slices.Contains(s.st.apps, a.ID) || !strings.Contains(strings.ToLower(a.Name), q) && !strings.Contains(strings.ToLower(a.ID), q) {
						continue
					}
					if n++; n > 20 {
						ui.Text(c, "…e altre: scrivi di più.").FontSize(12.5).TextColor(pc.Palette.Text.Alpha(0.65))
						break
					}
					row(c, pc, a)
				}
				if n == 0 {
					ui.Text(c, "Nessuna app del menu si chiama così.").FontSize(12.5).TextColor(pc.Palette.Text.Alpha(0.65))
				}
			}

			kirigo.Heading(c, pc, "Per identificativo", 3)
			ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
				ui.TextInput(c.Key("id"), &id).Placeholder("org.example.app").Grow(1)
				if ui.PrimaryButton(c, "Aggiungi").Clicked() {
					add(id)
				}
			})
		},
	}
}
