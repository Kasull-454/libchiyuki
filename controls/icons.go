package controls

import (
	"os"
	"sync"

	"github.com/egoist/mygo/ui"

	"github.com/Kasull-454/libchiyuki/kde"
)

// icon is a window button's icon: on 16, stroked in the text's color.
func icon(shapes string) *ui.SVG {
	return ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.35" stroke-linecap="round" stroke-linejoin="round">` + shapes + `</svg>`))
}

// The icons of the specification (window-controls/README.md); keep below,
// all desktops and the two menus are new, drawn the same way: the window's
// menu (M) a window with a chevron, as no icon theme names one, the
// application menu (N) three lines.
var (
	keepAboveIcon   = icon(`<circle cx="8" cy="8" r="5.6"/><circle cx="8" cy="8" r="1.3" fill="currentColor"/>`)
	minimizeIcon    = icon(`<path d="M3.5 8h9"/>`)
	maximizeIcon    = icon(`<rect x="3.5" y="3.5" width="9" height="9" rx="1.5"/>`)
	restoreIcon     = icon(`<rect x="3.5" y="5.5" width="7" height="7" rx="1.2"/><path d="M5.5 3.5h5.5a1.5 1.5 0 0 1 1.5 1.5v5.5"/>`)
	closeIcon       = icon(`<path d="M4.2 4.2l7.6 7.6M11.8 4.2l-7.6 7.6"/>`)
	keepBelowIcon   = icon(`<circle cx="8" cy="8" r="5.6"/><path d="M5.6 8h4.8"/>`)
	allDesktopsIcon = icon(`<rect x="2.6" y="2.6" width="4.4" height="4.4" rx="1"/><rect x="9" y="2.6" width="4.4" height="4.4" rx="1"/><rect x="2.6" y="9" width="4.4" height="4.4" rx="1"/><rect x="9" y="9" width="4.4" height="4.4" rx="1"/>`)
	menuIcon        = icon(`<rect x="2.5" y="3" width="11" height="10" rx="1.8"/><path d="M2.5 6h11M5.5 8.8l2.5 2 2.5-2"/>`)
	appMenuIcon     = icon(`<path d="M3.5 5h9M3.5 8h9M3.5 11h9"/>`)
)

// IconSource is where the buttons take their icons from. The button itself,
// its size, shape and colors, is the Chiyuki one either way.
type IconSource int

const (
	// ThemeIcons are the icon theme's (window-close-symbolic and the
	// like), as GTK's buttons and Klassy's "system icon theme" option
	// show; a button whose icon the theme lacks keeps the Chiyuki one.
	ThemeIcons IconSource = iota
	// ChiyukiIcons are the specification's own.
	ChiyukiIcons
)

// ThemeColors is how the buttons color the icon theme's icons.
type ThemeColors int

const (
	// FollowDecoration does what the KWin decoration does: the
	// MyGOterial decoration's "Colour all theme icons like the button
	// text" option under it (kde.Settings.RecolorThemeIcons), the text's
	// color elsewhere.
	FollowDecoration ThemeColors = iota
	// RecolorIcons draws them in the button's text color, keeping only
	// their shape; close stays red.
	RecolorIcons
	// OwnColors draws them in the colors the theme gives them.
	OwnColors
)

// themeNames are the names a button's icon has in icon themes, best first.
var themeNames = map[*ui.SVG][]string{
	closeIcon:       {"window-close-symbolic", "window-close"},
	minimizeIcon:    {"window-minimize-symbolic", "window-minimize"},
	maximizeIcon:    {"window-maximize-symbolic", "window-maximize"},
	restoreIcon:     {"window-restore-symbolic", "window-restore"},
	keepAboveIcon:   {"window-keep-above-symbolic", "window-keep-above"},
	keepBelowIcon:   {"window-keep-below-symbolic", "window-keep-below"},
	allDesktopsIcon: {"window-pin-symbolic", "window-pin"},
	appMenuIcon:     {"application-menu-symbolic", "application-menu", "open-menu-symbolic"},
}

// iconTheme is the icon theme's name; tests replace it.
var iconTheme = func() string { return kde.Current().IconTheme }

var parsed sync.Map // path → *ui.SVG, or nil where it does not parse

// ThemeIcon is the icon theme's icon of the first of names it has, at size
// pixels, nil where it has none MyGO can draw: show it with ui.Icon, in the
// text's color whatever colors the theme gives it, or with ui.Image in its
// own colors.
func ThemeIcon(size int, names ...string) *ui.SVG {
	path := kde.LookupIcon(iconTheme(), names, size, 1)
	if path == "" {
		return nil
	}
	if v, ok := parsed.Load(path); ok {
		svg, _ := v.(*ui.SVG)
		return svg
	}
	var svg *ui.SVG
	if data, err := os.ReadFile(path); err == nil {
		svg, _ = ui.ParseSVG(data)
	}
	if svg == nil {
		parsed.Store(path, (*ui.SVG)(nil))
		return nil
	}
	parsed.Store(path, svg)
	return svg
}

// themed is the icon theme's version of a Chiyuki icon at size pixels, or
// the Chiyuki icon where the theme has none MyGO can draw; fromTheme tells
// which.
func themed(own *ui.SVG, size int) (svg *ui.SVG, fromTheme bool) {
	names := themeNames[own]
	if names == nil {
		return own, false
	}
	if svg := ThemeIcon(size, names...); svg != nil {
		return svg, true
	}
	return own, false
}
