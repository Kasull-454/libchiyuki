package kirigo

import "github.com/egoist/mygo/ui"

// Card is a rounded, translucent box for a piece of content, as
// Kirigami.Card; fill builds its content.
func Card(c *ui.Context, pc *PageContext, fill func()) ui.Element {
	u := pc.App.units()
	p := pc.Palette
	e := ui.Column(c).Padding(u.LargeSpacing * 1.5).Gap(u.MediumSpacing)
	pc.Style.card(e, p)
	e.Children(fill)
	return e
}

// Heading is a title in the content, level 1 (largest) to 4.
func Heading(c *ui.Context, pc *PageContext, text string, level int) ui.Element {
	size := map[int]float32{1: 22, 2: 18, 3: 15, 4: 13}[level]
	if size == 0 {
		size = 15
	}
	return ui.Text(c, text).FontSize(size).Bold().TextColor(pc.Palette.ViewText)
}

// MessageType is an InlineMessage's kind.
type MessageType int

const (
	Information MessageType = iota
	Positive
	Warning
	Error
)

// InlineMessage is a message in the content, tinted after its kind, as
// Kirigami.InlineMessage.
func InlineMessage(c *ui.Context, pc *PageContext, kind MessageType, text string) ui.Element {
	u := pc.App.units()
	p := pc.Palette
	color, icon := pc.Style.accent(p), "dialog-information"
	switch kind {
	case Positive:
		color, icon = p.Positive, "dialog-positive"
	case Warning:
		color, icon = p.Neutral, "dialog-warning"
	case Error:
		color, icon = p.Negative, "dialog-error"
	}
	e := ui.Row(c).Gap(u.LargeSpacing).Padding(u.LargeSpacing, u.LargeSpacing*1.5).Radius(pc.Style.FrameRadius).
		AlignItems(ui.Center)
	pc.Style.Message.paint(e, color)
	e.Children(func() {
		if svg := Icon(icon, u.IconMedium); svg != nil {
			ui.Icon(c, svg).Size(u.IconMedium, u.IconMedium).TextColor(color)
		}
		ui.Text(c, text).TextColor(p.ViewText).Grow(1).Shrink(1)
	})
	return e
}

// PlaceholderMessage fills an empty page: a large icon, a title and an
// explanation, centered, as Kirigami.PlaceholderMessage.
func PlaceholderMessage(c *ui.Context, pc *PageContext, icon, text, explanation string) ui.Element {
	u := pc.App.units()
	p := pc.Palette
	e := ui.Column(c).Grow(1).Center().Gap(u.LargeSpacing).Padding(u.GridUnit * 2).MinHeight(u.GridUnit * 14)
	e.Children(func() {
		if svg := Icon(icon, 64); svg != nil {
			ui.Icon(c, svg).Size(64, 64).TextColor(p.MutedText).Opacity(0.6)
		}
		ui.Text(c, text).FontSize(18).Bold().TextColor(p.ViewText).TextAlign(ui.Center)
		if explanation != "" {
			ui.Text(c, explanation).TextColor(p.MutedText).TextAlign(ui.Center).MaxWidth(u.GridUnit * 20)
		}
	})
	return e
}

// FormLayout lays out labeled fields, as Kirigami.FormLayout: labels at
// the right of a column beside their fields where the page is wide, above
// them where it is narrow. fill adds the rows with FormRow and
// FormSection.
func FormLayout(c *ui.Context, pc *PageContext, fill func(f *Form)) ui.Element {
	u := pc.App.units()
	f := &Form{c: c, pc: pc, labelW: u.GridUnit * 9}
	e := ui.Column(c).Gap(u.LargeSpacing * 1.5).AlignItems(ui.Stretch)
	if pc.Wide {
		e.MaxWidth(u.GridUnit * 34).AlignSelf(ui.Center).FillWidth()
	}
	e.Children(func() { fill(f) })
	return e
}

// Form is a FormLayout being built.
type Form struct {
	c      *ui.Context
	pc     *PageContext
	labelW float32
}

// Row is a field with its label.
func (f *Form) Row(label string, field func()) {
	c, pc := f.c, f.pc
	u := pc.App.units()
	if pc.Wide {
		ui.Row(c).Gap(u.LargeSpacing * 1.5).AlignItems(ui.Center).Children(func() {
			ui.Text(c, label).TextColor(pc.Palette.ViewText).Width(f.labelW).Shrink(0).TextAlign(ui.End)
			ui.Row(c).Grow(1).Shrink(1).Gap(u.SmallSpacing).AlignItems(ui.Center).Children(field)
		})
		return
	}
	ui.Column(c).Gap(u.SmallSpacing).AlignItems(ui.Stretch).Children(func() {
		ui.Text(c, label).TextColor(pc.Palette.MutedText)
		ui.Row(c).Gap(u.SmallSpacing).AlignItems(ui.Center).Children(field)
	})
}

// Section is a title over the rows that follow.
func (f *Form) Section(title string) {
	c, pc := f.c, f.pc
	u := pc.App.units()
	ui.Row(c).Padding(u.LargeSpacing, 0, 0, 0).Children(func() {
		Heading(c, pc, title, 3)
	})
}

// Setting is a row of a settings' page: the label beside the control, and
// under the control the detail, a line or two in the muted text that says
// what the choice does.
func (f *Form) Setting(label, detail string, control func()) {
	c, pc := f.c, f.pc
	u := pc.App.units()
	f.Row(label, func() {
		ui.Column(c.Key("kirigo-setting-" + label)).Gap(u.SmallSpacing).AlignItems(ui.Start).Shrink(1).MinWidth(0).Children(func() {
			ui.Row(c).Gap(u.LargeSpacing).AlignItems(ui.Center).Children(control)
			if detail != "" {
				ui.Text(c, detail).FontSize(12).TextColor(pc.Palette.Text.Alpha(0.65)).LineHeight(1.35)
			}
		})
	})
}

// Segmented chooses one of a few values (up to four or five; more go in a
// ui.Select): value is one of ids, shown as labels, and set is told the
// one the user chooses.
func Segmented(c *ui.Context, key string, value string, ids, labels []string, set func(id string)) ui.Element {
	i := 0
	for k, id := range ids {
		if id == value {
			i = k
		}
	}
	e := ui.Segmented(c.Key("kirigo-segmented-"+key), &i, labels...)
	// The choice lands after this frame's build, in i: take it then.
	e.OnChange(func() {
		if i >= 0 && i < len(ids) && set != nil {
			set(ids[i])
		}
	})
	return e
}
