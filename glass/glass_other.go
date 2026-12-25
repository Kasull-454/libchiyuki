//go:build !(linux && (amd64 || arm64))

package glass

// Elsewhere there is no KWin: the window is only transparent, and the
// view draws it with square corners.
type native struct{}

func attach(*Window) *native { return nil }

func (*native) update(bool) {}
