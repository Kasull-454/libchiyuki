package kirigo

import "github.com/egoist/mygo/ui"

// layout is how the row shows its pages: n columns, the last last DIPs
// wide (0 the rest), and min how narrow its handle lets it be.
type layout struct {
	n         int
	last, min float32
}

// rowLayout lays out pages in avail DIPs (the window less the sidebar),
// colW a column, gu a grid unit. Where the last page has its Width, the
// column before takes the rest: the row drops columns before it narrows the
// last, but with one column before it narrows it down to MinWidth, then shows
// it alone.
func rowLayout(pages []*Page, wide bool, avail, colW, gu float32) layout {
	if !wide || len(pages) == 0 {
		return layout{n: 1}
	}
	lp := pages[len(pages)-1]
	if lp.Width <= 0 || len(pages) < 2 {
		return layout{n: max(1, min(len(pages), int(avail/colW)))}
	}
	if lp.firstWidth == 0 {
		lp.firstWidth = lp.Width
	}
	want := lp.Width * gu
	minW := lp.MinWidth
	if minW == 0 {
		minW = 20
	}
	minW = min(minW*gu, want)
	k := min(len(pages)-1, max(0, int((avail-want)/colW)))
	if k < 1 && avail-colW >= minW {
		k = 1
	}
	if k < 1 {
		return layout{n: 1}
	}
	return layout{n: k + 1, last: min(want, avail-float32(k)*colW), min: minW}
}

// handle is what a page's resize handle may do: the page between min and
// max DIPs, now shown DIPs wide.
type handle struct{ min, max, shown float32 }

// resizeHandle is the handle on page pg's left edge, over the separator:
// dragging it sets pg.Width, a double click gives back its first one.
func (a *App) resizeHandle(c *ui.Context, p Palette, u Units, pg *Page, h handle) {
	e := ui.Box(c.Key("kirigo-resize-" + pg.key())).Absolute().Top(0).Bottom(0).Left(-3).Width(6).
		Cursor(ui.CursorResizeEW)
	held := false
	switch dx, _, ok := e.Dragged(); {
	case ok:
		held = true
		a.resizing = pg
		if dx != 0 { // dragging left widens the page
			pg.Width = max(h.min, min(h.max, h.shown-dx)) / u.GridUnit
		}
	case a.resizing == pg:
		a.resizing = nil
		if pg.OnResize != nil {
			pg.OnResize(pg.Width)
		}
	}
	if e.DoubleClicked() && pg.firstWidth > 0 && pg.Width != pg.firstWidth {
		pg.Width = pg.firstWidth
		if pg.OnResize != nil {
			pg.OnResize(pg.Width)
		}
	}
	// Read now, not in Draw: a page leaving is drawn in later passes, where
	// e is stale.
	lit := held || e.Hovered()
	e.Draw(func(pt *ui.Painter, r ui.Rect) {
		if lit {
			pt.Fill(ui.Rect{X: r.X + 2, Y: r.Y, W: 1, H: r.H}, p.Accent, 0) // over the separator
		}
	})
}
