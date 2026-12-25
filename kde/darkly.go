package kde

import (
	"strconv"
	"strings"
)

// Darkly are the options of the Darkly application style (darklyrc) that
// Chiyuki apps follow when they draw as Darkly does.
type Darkly struct {
	// CornerRadius rounds frames, selections and buttons, in pixels.
	CornerRadius int
	// SidebarOpacity, ViewOpacity, ToolBarOpacity and MenuOpacity are the
	// opacity of sidebars, views, tool bars and menus, in percent: below
	// 100 they are translucent, blurred behind by KWin.
	SidebarOpacity, ViewOpacity, ToolBarOpacity, MenuOpacity int
}

// DarklyDefaults are Darkly's own: 9-pixel corners, all opaque.
var DarklyDefaults = Darkly{CornerRadius: 9, SidebarOpacity: 100, ViewOpacity: 100, ToolBarOpacity: 100, MenuOpacity: 100}

// readDarkly reads darklyrc over Darkly's defaults: the corners from
// [Common], the opacities from [Style] (Dolphin's sidebar and view are
// Darkly's only ones). A value out of range is the default.
func readDarkly(c *Config) Darkly {
	d := DarklyDefaults
	num := func(dst *int, group, key string, lo, hi int) {
		v, ok := c.Get(group, key)
		if !ok {
			return
		}
		if n, err := strconv.Atoi(strings.TrimSpace(v)); err == nil && n >= lo && n <= hi {
			*dst = n
		}
	}
	num(&d.CornerRadius, "Common", "CornerRadius", 1, 16)
	num(&d.SidebarOpacity, "Style", "DolphinSidebarOpacity", 0, 100)
	num(&d.ViewOpacity, "Style", "DolphinViewOpacity", 0, 100)
	num(&d.ToolBarOpacity, "Style", "ToolBarOpacity", 0, 100)
	num(&d.MenuOpacity, "Style", "MenuOpacity", 0, 100)
	return d
}
