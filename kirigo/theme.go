// Package kirigo, kiriGO, is a Kirigami-like layer over MyGO's ui, for Chiyuki apps on
// KDE Plasma 6: an application window with a global drawer and a row of
// pages that shows them side by side when the window is wide and one at a
// time, with a back button, when it is narrow; the color scheme and icon
// theme of Plasma; and the app's menu in Plasma's global menu and in the
// header (package appmenu).
//
// It is a trial: the names follow Kirigami's (ApplicationWindow,
// GlobalDrawer, PageRow, Units…) where they mean the same.
package kirigo

import (
	"github.com/egoist/mygo/ui"

	"github.com/Kasull-454/libchiyuki/controls"
	"github.com/Kasull-454/libchiyuki/plasma"
)

// Units are the sizes of the layout, as Kirigami.Units, in DIPs.
type Units struct {
	// GridUnit is the unit of widths: a column is ColumnWidth of them.
	GridUnit float32
	// SmallSpacing, MediumSpacing and LargeSpacing space elements apart.
	SmallSpacing, MediumSpacing, LargeSpacing float32
	// IconSmall and IconMedium are the sizes of icons in rows and in
	// toolbars.
	IconSmall, IconMedium float32
	// HeaderHeight is the height of the pages' and the drawer's headers;
	// TabBarHeight the tab bar's under the main view's (App.Tabs): 0 is 36.
	HeaderHeight, TabBarHeight float32
}

// DefaultUnits are Kirigami's, with Chiyuki's 44-pixel headers. The
// corners are the style's (Style).
var DefaultUnits = Units{
	GridUnit: 18, SmallSpacing: 4, MediumSpacing: 6, LargeSpacing: 8,
	IconSmall: 16, IconMedium: 22, HeaderHeight: 44, TabBarHeight: 36,
}

// Palette is the color scheme in MyGO colors (package plasma's).
type Palette = plasma.Palette

// Icon is an icon of the icon theme by its freedesktop name (as
// "go-previous"), its "-symbolic" version first, at size DIPs; nil where the
// theme has neither.
func Icon(name string, size float32) *ui.SVG {
	if name == "" {
		return nil
	}
	return controls.ThemeIcon(int(size+0.5), name+"-symbolic", name)
}
