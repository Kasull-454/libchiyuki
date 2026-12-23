//go:build !(linux && (amd64 || arm64))

package appmenu

import (
	"errors"

	"github.com/egoist/mygo"
)

// Elsewhere there is no KWin to tell.
type nativeMenu struct{}

func attach(*mygo.Window, string, string) *nativeMenu { return nil }

func (*nativeMenu) release() {}

func debugf(string, ...any) {}

// ShowAt needs Plasma: elsewhere it fails, and Menu.Popup shows MyGO's menu.
func (m *Menu) ShowAt(x, y float32) error { return errors.New("appmenu: not on Plasma") }
