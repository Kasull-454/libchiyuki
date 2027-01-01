package kirigo

import (
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/Kasull-454/libchiyuki/controls"
)

// Sidebar is the global drawer where the window is wide: what goes at its
// top and bottom, and whether it collapses to its icons, as the sidebars
// of KDE's apps (Discover, System Settings) do.
type Sidebar struct {
	// Bottom are entries at the drawer's bottom, under the others, as
	// they look: where the main window has "Impostazioni & info"
	// (App.Settings, after these) and the settings' window "Informazioni".
	Bottom []Action
	// Header builds the drawer's header, in place of the app's title;
	// Footer builds what goes at its bottom, above the collapse button.
	// collapsed tells whether the sidebar shows its icons alone.
	Header, Footer func(c *ui.Context, collapsed bool)
	// Collapsible puts a button at the bottom that collapses the sidebar
	// to its icons and expands it again; Collapsed is whether it is
	// collapsed now (the app may set it, or Toggle).
	Collapsible bool
	Collapsed   bool
	// NoToggle leaves out the collapse button: the app collapses the
	// sidebar itself (Toggle), as from a button of the header.
	NoToggle bool
	// KeepButtons keeps the window's buttons of the left side (KWin's
	// layout, as the window's menu) in the drawer's header while it is
	// collapsed, before the app's Header: the collapsed sidebar is then as
	// wide as that header, not CollapsedWidth.
	KeepButtons bool
	// CollapsedWidth is the collapsed sidebar's width in grid units: 0
	// is 3, an icon with its margins.
	CollapsedWidth float32

	// Logo is the app's logo at the top of the drawer, drawn in the
	// accent; LogoIcons are icon theme names tried first ("distributor-
	// logo"), drawn in their own colors. Where the sidebar is
	// Collapsible, the logo collapses and expands it (ToggleLogo).
	Logo      *ui.SVG
	LogoIcons []string
	// LogoImage is the app's own icon, in its colors, where it is not in
	// the icon theme (as the PNG the app sets as its window's icon,
	// ui.DecodeImage): it comes after LogoIcons, before Logo.
	LogoImage ui.ImageSource
	// LogoSize is the logo's size: 0 is 20.
	LogoSize float32
	// Title and Subtitle are written beside the logo while the sidebar is
	// expanded: Title "" is the app's Title. Header, when set, takes their
	// place, after the logo.
	Title, Subtitle string
	// ToggleAt is where the button that collapses and expands the sidebar
	// is: ToggleFooter (the default), ToggleHeader, ToggleLogo, or
	// ToggleNone for the app's own (Toggle).
	ToggleAt ToggleAt
	// OnToggle is called once the sidebar collapsed or expanded, by its
	// button or Toggle. kiriGO keeps the choice itself, in chiyukiappsrc
	// ([App][id] SidebarCollapsed), unless NoRemember: then OnToggle is
	// where the app keeps it.
	OnToggle   func(collapsed bool)
	NoRemember bool
	// CollapseLabel and ExpandLabel are the collapse button's tooltips, in
	// the app's language: "" is Italian. ToggleIcon is its icon where the
	// icon theme has no sidebar-collapse and sidebar-expand.
	CollapseLabel, ExpandLabel string
	ToggleIcon                 *ui.SVG
}

// ToggleAt is where a Sidebar's collapse button is.
type ToggleAt int

const (
	// ToggleFooter is a button at the drawer's bottom.
	ToggleFooter ToggleAt = iota
	// ToggleHeader is a button at the drawer's top, after the window's
	// buttons, as Dolphin's and SiC-tty's.
	ToggleHeader
	// ToggleLogo is the Logo itself, as StratoTanker's.
	ToggleLogo
	// ToggleNone leaves the button out: the app calls Toggle.
	ToggleNone
)

// Toggle collapses the sidebar, or expands it, and tells OnToggle.
func (s *Sidebar) Toggle() {
	s.Collapsed = !s.Collapsed
	if s.OnToggle != nil {
		s.OnToggle(s.Collapsed)
	}
}

// hasLogo reports whether the app gave the sidebar a logo, of any kind.
func (s *Sidebar) hasLogo() bool {
	return s.Logo != nil || len(s.LogoIcons) > 0 || s.LogoImage != nil
}

// toggleAt is where the collapse button is, NoToggle and a logo counted.
func (s *Sidebar) toggleAt() ToggleAt {
	switch {
	case !s.Collapsible || s.NoToggle:
		return ToggleNone
	case s.ToggleAt == ToggleFooter && s.hasLogo():
		return ToggleLogo // the logo is the button, where the app gave one
	}
	return s.ToggleAt
}

// toggleLabel is the collapse button's theme icon and tooltip.
func (s *Sidebar) toggleLabel(collapsed bool) (icon, label string) {
	if collapsed {
		icon, label = "sidebar-expand", "Estendi la barra laterale"
		if s.ExpandLabel != "" {
			label = s.ExpandLabel
		}
		return icon, label
	}
	icon, label = "sidebar-collapse", "Riduci la barra laterale"
	if s.CollapseLabel != "" {
		label = s.CollapseLabel
	}
	return icon, label
}

// toggleButton is the collapse button: the theme's icon, else ToggleIcon.
func (a *App) toggleButton(c *ui.Context, p Palette, st Style, u Units, collapsed bool) ui.Element {
	s := &a.Sidebar
	icon, label := s.toggleLabel(collapsed)
	if s.ToggleIcon == nil || Icon(icon, u.IconSmall) != nil {
		return a.iconButton(c, p, st, u, icon, label)
	}
	e := ui.ButtonBase(c).Size(30, 30).Radius(st.ButtonRadius).Center().TextColor(p.HeaderText).
		Label(label).Tooltip(label).Cursor(ui.CursorPointer)
	if e.Pressed() {
		st.Pressed.paint(e, st.hover(p))
	} else if e.Hovered() {
		st.Hovered.paint(e, st.hover(p))
	}
	e.Children(func() { ui.Icon(c, s.ToggleIcon).Size(u.IconSmall, u.IconSmall) })
	return e
}

// sidebarHead is the drawer's header after the window's buttons: the
// collapse button where it goes at the top, the logo, then the title and
// subtitle, or the app's Header.
func (a *App) sidebarHead(c *ui.Context, p Palette, st Style, u Units, collapsed bool) {
	s := &a.Sidebar
	at := s.toggleAt()
	if at == ToggleHeader {
		if a.toggleButton(c.Key("kirigo-sidebar-toggle"), p, st, u, collapsed).Clicked() {
			s.Toggle()
		}
	}
	if s.hasLogo() {
		a.sidebarLogo(c, p, st, at == ToggleLogo, collapsed)
	}
	if s.Header != nil {
		s.Header(c, collapsed)
		return
	}
	if collapsed {
		return
	}
	title := s.Title
	if title == "" {
		title = a.Title
	}
	ui.Column(c).Grow(1).Shrink(1).MinWidth(0).Padding(0, 0, 0, u.SmallSpacing).Children(func() {
		ui.Text(c, title).FontSize(15).Bold().TextColor(p.HeaderText).SingleLine().Ellipsis("…")
		if s.Subtitle != "" {
			ui.Text(c, s.Subtitle).FontSize(11.5).TextColor(p.HeaderText.Alpha(0.7)).SingleLine().Ellipsis("…")
		}
	})
}

// sidebarLogo is the logo, a button that collapses and expands the
// sidebar where toggles.
func (a *App) sidebarLogo(c *ui.Context, p Palette, st Style, toggles, collapsed bool) {
	s := &a.Sidebar
	size := s.LogoSize
	if size == 0 {
		size = 20
	}
	draw := func() {
		if len(s.LogoIcons) > 0 {
			if svg := controls.ThemeIcon(int(size+0.5), s.LogoIcons...); svg != nil {
				ui.Image(c, svg).Size(size, size)
				return
			}
		}
		if s.LogoImage != nil {
			ui.Image(c, s.LogoImage).Size(size, size)
			return
		}
		if s.Logo != nil {
			ui.Icon(c, s.Logo).Size(size, size).TextColor(p.Accent)
		}
	}
	box := max(size+12, 32)
	if !toggles {
		ui.Row(c.Key("kirigo-sidebar-logo")).Size(box, box).Shrink(0).Center().Children(draw)
		return
	}
	_, label := s.toggleLabel(collapsed)
	b := ui.ButtonBase(c.Key("kirigo-sidebar-logo")).Size(box, box).Radius(st.ButtonRadius).Center().Shrink(0).
		Label(label).Tooltip(label).Cursor(ui.CursorPointer)
	if b.Pressed() {
		st.Pressed.paint(b, st.hover(p))
	} else if b.Hovered() {
		st.Hovered.paint(b, st.hover(p))
	}
	b.Children(draw)
	if b.Clicked() {
		s.Toggle()
	}
}

func (a *App) collapsedWidth(u Units) float32 {
	w := a.Sidebar.CollapsedWidth
	if w == 0 {
		w = 3
	}
	return w * u.GridUnit
}

// sidebarCollapsed is whether the drawer shows its icons alone.
func (a *App) sidebarCollapsed(overlay bool) bool {
	return !overlay && a.Sidebar.Collapsible && a.Sidebar.Collapsed
}

// sidebarFooter is the drawer's footer and its collapse button.
func (a *App) sidebarFooter(c *ui.Context, p Palette, st Style, u Units, collapsed bool) {
	toggle := a.Sidebar.toggleAt() == ToggleFooter
	if a.Sidebar.Footer == nil && !toggle {
		return
	}
	f := ui.Column(c.Key("kirigo-drawer-footer")).Shrink(0).Padding(u.MediumSpacing).Gap(u.SmallSpacing).
		BorderWidth(1, 0, 0, 0).BorderColor(st.separator(p))
	if collapsed {
		f.AlignItems(ui.Center)
	} else {
		f.AlignItems(ui.Stretch)
	}
	f.Children(func() {
		if a.Sidebar.Footer != nil {
			a.Sidebar.Footer(c, collapsed)
		}
		if !toggle {
			return
		}
		if a.toggleButton(c, p, st, u, collapsed).AlignSelf(ui.End).Clicked() {
			a.Sidebar.Toggle()
		}
	})
}

// headerCenter is HeaderCenter, centered in the window over the headers,
// whatever the drawer's width: only its own box takes the pointer, so the
// headers stay draggable around it.
func (a *App) headerCenter(c *ui.Context, u Units, w float32) {
	cw := a.HeaderCenterWidth
	if cw == 0 {
		cw = u.GridUnit * 20
	}
	cw = min(cw, w-2*u.GridUnit)
	// Over the headers, a title bar as they are: its room moves the window.
	row := ui.Row(c.Key("kirigo-header-center")).Absolute().Top(0).Left((w - cw) / 2).Width(cw).Height(u.HeaderHeight).
		AlignItems(ui.Center).Justify(ui.Center)
	a.bar.TitleBar(row).Children(func() { a.HeaderCenter(c) })
}

// sidebarBottom are the entries at the drawer's bottom: Sidebar.Bottom,
// then the settings' (App.Settings).
func (a *App) sidebarBottom(c *ui.Context, p Palette, st Style, u Units, collapsed bool) {
	acts := a.Sidebar.Bottom
	if a.Settings != nil && !a.Settings.NoSidebarEntry {
		acts = append(acts[:len(acts):len(acts)], a.settingsEntry())
	}
	if len(acts) == 0 {
		return
	}
	ui.Column(c.Key("kirigo-drawer-bottom")).Shrink(0).Padding(u.MediumSpacing).Gap(2).AlignItems(ui.Stretch).Children(func() {
		for i, act := range acts {
			key := act.Key
			if key == "" {
				key = itoa(i)
			}
			a.drawerEntry(c, c.Key("kirigo-bottom-"+key), p, st, u, act, collapsed)
		}
	})
}

// keepCollapsed keeps the sidebar's collapse in chiyukiappsrc ([App][id]
// SidebarCollapsed), as the user leaves it: read at the first frame, written
// when it changes in a window (not in tests, which have none). NoRemember
// leaves it to the app (OnToggle).
func (a *App) keepCollapsed() {
	s := &a.Sidebar
	if !s.Collapsible || s.NoRemember {
		return
	}
	if !a.collapsedRead {
		a.collapsedRead = true
		if v := strings.ToLower(a.pref(prefCollapsed)); v != "" {
			s.Collapsed = v == "true"
		}
		a.collapsedKept = s.Collapsed
		return
	}
	if s.Collapsed != a.collapsedKept && a.Window != nil {
		a.collapsedKept = s.Collapsed
		a.setPref(prefCollapsed, strconv.FormatBool(s.Collapsed))
	}
}
