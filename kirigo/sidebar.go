package kirigo

import "github.com/egoist/mygo/ui"

// Sidebar is the global drawer where the window is wide: what goes at its
// top and bottom, and whether it collapses to its icons, as the sidebars
// of KDE's apps (Discover, System Settings) do.
type Sidebar struct {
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
}

// Toggle collapses the sidebar, or expands it.
func (s *Sidebar) Toggle() { s.Collapsed = !s.Collapsed }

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
	toggle := a.Sidebar.Collapsible && !a.Sidebar.NoToggle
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
		icon, label := "sidebar-collapse", "Riduci la barra laterale"
		if collapsed {
			icon, label = "sidebar-expand", "Estendi la barra laterale"
		}
		if a.iconButton(c, p, st, u, icon, label).AlignSelf(ui.End).Clicked() {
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
	ui.Row(c.Key("kirigo-header-center")).Absolute().Top(0).Left((w - cw) / 2).Width(cw).Height(u.HeaderHeight).
		AlignItems(ui.Center).Justify(ui.Center).Children(func() { a.HeaderCenter(c) })
}
