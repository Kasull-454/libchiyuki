package controls

import "github.com/egoist/mygo/ui"

// icon is a window button's icon: on 16, stroked in the text's color.
func icon(shapes string) *ui.SVG {
	return ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.35" stroke-linecap="round" stroke-linejoin="round">` + shapes + `</svg>`))
}

// The icons of the specification (window-controls/README.md); keep below,
// all desktops and the menu are new, drawn the same way.
var (
	keepAboveIcon   = icon(`<circle cx="8" cy="8" r="5.6"/><circle cx="8" cy="8" r="1.3" fill="currentColor"/>`)
	minimizeIcon    = icon(`<path d="M3.5 8h9"/>`)
	maximizeIcon    = icon(`<rect x="3.5" y="3.5" width="9" height="9" rx="1.5"/>`)
	restoreIcon     = icon(`<rect x="3.5" y="5.5" width="7" height="7" rx="1.2"/><path d="M5.5 3.5h5.5a1.5 1.5 0 0 1 1.5 1.5v5.5"/>`)
	closeIcon       = icon(`<path d="M4.2 4.2l7.6 7.6M11.8 4.2l-7.6 7.6"/>`)
	keepBelowIcon   = icon(`<circle cx="8" cy="8" r="5.6"/><path d="M5.6 8h4.8"/>`)
	allDesktopsIcon = icon(`<rect x="2.6" y="2.6" width="4.4" height="4.4" rx="1"/><rect x="9" y="2.6" width="4.4" height="4.4" rx="1"/><rect x="2.6" y="9" width="4.4" height="4.4" rx="1"/><rect x="9" y="9" width="4.4" height="4.4" rx="1"/>`)
	menuIcon        = icon(`<path d="M3.5 5h9M3.5 8h9M3.5 11h9"/>`)
)
