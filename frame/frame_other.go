//go:build !(linux && (amd64 || arm64))

package frame

import "github.com/egoist/mygo"

// Rounds tells that the windows are transparent and the view draws their
// rounded shape: elsewhere the system rounds them.
func Rounds() bool { return false }

// New makes a window with Options(o, s).
func New(o mygo.WindowOptions, s Style) *mygo.Window { return mygo.NewWindow(Options(o, s)) }
