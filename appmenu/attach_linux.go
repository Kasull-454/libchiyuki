//go:build linux && (amd64 || arm64)

package appmenu

import (
	"log"
	"os"
	"runtime"
	"sync"

	"github.com/egoist/mygo"

	"github.com/Kasull-454/libchiyuki/internal/gtk"
	"github.com/Kasull-454/libchiyuki/internal/wl"
)

// KDE's appmenu protocol (plasma-wayland-protocols, appmenu.xml):
//
//	org_kde_kwin_appmenu_manager: create(new_id org_kde_kwin_appmenu, object wl_surface), release() (destructor, v2)
//	org_kde_kwin_appmenu:         set_address(string service_name, string object_path), release() (destructor)
var protocol struct {
	once             sync.Once
	manager, appmenu *wl.Interface
}

func declare() {
	protocol.once.Do(func() {
		p := &protocol
		p.appmenu = wl.Declare("org_kde_kwin_appmenu", 1)
		p.manager = wl.Declare("org_kde_kwin_appmenu_manager", 1)
		p.appmenu.SetRequests(
			wl.Message{Name: "set_address", Signature: "ss", Types: []uintptr{0, 0}},
			wl.Message{Name: "release", Signature: ""},
		)
		p.manager.SetRequests(
			wl.Message{Name: "create", Signature: "no", Types: []uintptr{p.appmenu.Ptr(), wl.Surface}},
			wl.Message{Name: "release", Signature: ""},
		)
	})
}

var managers = map[*wl.Client]uintptr{} // client → org_kde_kwin_appmenu_manager, on the main thread

func debugf(format string, args ...any) {
	if os.Getenv("CHIYUKI_APPMENU_DEBUG") != "" {
		log.Printf("appmenu: "+format, args...)
	}
}

// nativeMenu is the window's side: its org_kde_kwin_appmenu on Wayland.
type nativeMenu struct {
	client  *wl.Client
	appmenu uintptr
	win     uintptr
	x11     bool
}

// attach tells KWin where w's menu is, once w is realized.
func attach(w *mygo.Window, service, path string) *nativeMenu {
	n := &nativeMenu{}
	win := w.NativeHandle()
	if win == 0 || !gtk.Load() {
		return n
	}
	mygo.RunOnMain(func() {
		gtk.WhenRealized(win, func() {
			n.win = win
			switch gtk.BackendOf(win) {
			case gtk.Wayland:
				display, surface := gtk.WaylandSurface(win)
				c := wl.Connect(display)
				if c == nil || surface == 0 {
					debugf("no Wayland surface")
					return
				}
				declare()
				mgr, ok := managers[c]
				if !ok {
					mgr, _ = c.Bind("org_kde_kwin_appmenu_manager", protocol.manager.Ptr(), 1)
					managers[c] = mgr
				}
				if mgr == 0 {
					debugf("the compositor has no org_kde_kwin_appmenu_manager")
					return
				}
				menu := wl.Marshal(mgr, 0, protocol.appmenu.Ptr(), 1, 0, 0, uint64(surface)) // create
				if menu == 0 {
					return
				}
				b1, s := wl.CString(service)
				b2, p := wl.CString(path)
				wl.Marshal(menu, 0, 0, 1, 0, s, p) // set_address
				runtime.KeepAlive(b1)
				runtime.KeepAlive(b2)
				c.Flush()
				n.client, n.appmenu = c, menu
				debugf("Wayland appmenu at %s %s", service, path)
			case gtk.X11:
				gtk.SetStringProperty(win, "_KDE_NET_WM_APPMENU_SERVICE_NAME", service)
				gtk.SetStringProperty(win, "_KDE_NET_WM_APPMENU_OBJECT_PATH", path)
				n.x11 = true
				debugf("X11 appmenu at %s %s", service, path)
			}
		})
	})
	return n
}

func (n *nativeMenu) release() {
	if n != nil && n.appmenu != 0 {
		appmenu, c := n.appmenu, n.client
		n.appmenu = 0
		mygo.RunOnMain(func() {
			wl.Marshal(appmenu, 1, 0, 1, wl.MarshalDestroy) // release
			c.Flush()
		})
	}
}
