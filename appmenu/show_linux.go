//go:build linux && (amd64 || arm64)

package appmenu

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"sync"
	"time"

	"github.com/godbus/dbus/v5"

	"github.com/egoist/mygo"

	"github.com/Kasull-454/libchiyuki/internal/gtk"
)

// ShowAt opens the menu as Plasma opens its apps' menus, with the menu
// KWin's application menu button shows (kded's appmenu module, drawn by
// Qt in the Plasma style), its top left corner at (x, y) in the window's
// DIPs: under the button that opens it. It waits for kded to be asked, and
// returns an error where it cannot be: outside Plasma, or where the
// window's place on the screen is unknown. Call it off the main thread;
// on an error, Menu.Popup shows MyGO's menu instead.
//
// A Wayland window does not know where it is on the screen: KWin tells,
// through a script it runs for the call (org.kde.kwin.Scripting).
func (m *Menu) ShowAt(x, y float32) error {
	if m.conn == nil {
		return errors.New("appmenu: no session bus")
	}
	gx, gy, err := m.origin()
	if err != nil {
		return err
	}
	debugf("showMenu at %d,%d", gx+int(x), gy+int(y))
	call := m.conn.Object("org.kde.kappmenu", "/KAppMenu").Call("org.kde.kappmenu.showMenu", 0,
		int32(gx+int(x)), int32(gy+int(y)), m.Service(), m.path, int32(-1))
	return call.Err
}

// origin is where the window's content is on the screen, in the
// coordinates kded takes: logical pixels on Wayland, device pixels on X11
// (which kded divides by its scale).
func (m *Menu) origin() (x, y int, err error) {
	win := m.win.NativeHandle()
	if win == 0 || !gtk.Load() {
		return 0, 0, errors.New("appmenu: no native window")
	}
	var backend gtk.Backend
	var ox, oy, scale int
	var ok bool
	mygo.RunOnMain(func() {
		backend = gtk.BackendOf(win)
		ox, oy, scale, ok = gtk.ContentOrigin(win)
	})
	switch backend {
	case gtk.X11:
		if !ok {
			return 0, 0, errors.New("appmenu: no X11 window")
		}
		return ox * scale, oy * scale, nil
	case gtk.Wayland:
		return m.kwinOrigin()
	}
	return 0, 0, errors.New("appmenu: neither Wayland nor X11")
}

// The scripts' answers, by token.
var (
	answersMu sync.Mutex
	answers   = map[string]chan [2]int{}
	lastToken int
	receivers sync.Map // *dbus.Conn → struct{}: where the receiver is exported
)

// receiver takes the scripts' answers.
type receiver struct{}

// Origin is the script's answer: the window's content, "" where it found
// no window of the app.
func (receiver) Origin(token, x, y string) *dbus.Error {
	answersMu.Lock()
	ch := answers[token]
	delete(answers, token)
	answersMu.Unlock()
	if ch == nil {
		return nil
	}
	xi, err1 := strconv.Atoi(x)
	yi, err2 := strconv.Atoi(y)
	if err1 != nil || err2 != nil {
		close(ch)
		return nil
	}
	ch <- [2]int{xi, yi}
	return nil
}

const receiverPath = "/org/chiyuki/AppMenu"

// script finds the app's window, the active one or its first, and tells
// where its content is (clientGeometry, without KWin's frame).
const script = `(function () {
	const pid = %d;
	let w = workspace.activeWindow;
	if (!w || w.pid !== pid) {
		w = workspace.windowList().find(c => c.pid === pid && c.normalWindow && c.caption === %q)
			|| workspace.windowList().find(c => c.pid === pid && c.normalWindow);
	}
	const g = w ? w.clientGeometry : null;
	callDBus(%q, %q, "org.chiyuki.AppMenu", "Origin", %q,
		g ? String(Math.round(g.x)) : "", g ? String(Math.round(g.y)) : "");
})();`

// kwinOrigin asks KWin where the window is.
func (m *Menu) kwinOrigin() (x, y int, err error) {
	if _, loaded := receivers.LoadOrStore(m.conn, struct{}{}); !loaded {
		if err := m.conn.Export(receiver{}, receiverPath, "org.chiyuki.AppMenu"); err != nil {
			return 0, 0, err
		}
	}
	answersMu.Lock()
	lastToken++
	token := fmt.Sprintf("%d-%d", os.Getpid(), lastToken)
	ch := make(chan [2]int, 1)
	answers[token] = ch
	answersMu.Unlock()
	defer func() {
		answersMu.Lock()
		delete(answers, token)
		answersMu.Unlock()
	}()

	f, err := os.CreateTemp("", "chiyuki-appmenu-*.js")
	if err != nil {
		return 0, 0, err
	}
	defer os.Remove(f.Name())
	fmt.Fprintf(f, script, os.Getpid(), m.win.Title(), m.Service(), receiverPath, token)
	f.Close()

	kwin := m.conn.Object("org.kde.KWin", "/Scripting")
	plugin := "chiyuki-appmenu-" + token
	var id int32
	if err := kwin.Call("org.kde.kwin.Scripting.loadScript", 0, f.Name(), plugin).Store(&id); err != nil {
		return 0, 0, err
	}
	defer kwin.Call("org.kde.kwin.Scripting.unloadScript", 0, plugin)
	if id < 0 {
		return 0, 0, errors.New("appmenu: KWin did not load the script")
	}
	run := m.conn.Object("org.kde.KWin", dbus.ObjectPath("/Scripting/Script"+strconv.Itoa(int(id))))
	if err := run.Call("org.kde.kwin.Script.run", 0).Err; err != nil {
		return 0, 0, err
	}
	select {
	case p, ok := <-ch:
		if !ok {
			return 0, 0, errors.New("appmenu: KWin found no window of the app")
		}
		return p[0], p[1], nil
	case <-time.After(time.Second):
		return 0, 0, errors.New("appmenu: KWin did not answer")
	}
}
