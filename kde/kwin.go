package kde

import (
	"log"
	"os"
	"os/exec"
)

// KWin's actions on the active window, by the names of their global
// shortcuts. They work with no shortcut assigned.
const (
	ActionKeepAbove     = "Window Above Other Windows"
	ActionKeepBelow     = "Window Below Other Windows"
	ActionOnAllDesktops = "Window On All Desktops"
	ActionWindowMenu    = "Window Operations Menu"
	ActionShade         = "Window Shade"
)

// NeedsKWin reports whether window state must go through KWin: under
// Plasma on Wayland, where GTK3 cannot ask for keep above, keep below or
// all desktops. On X11 (or GDK_BACKEND=x11) GTK's own request works, and
// running KWin's toggle as well would undo it.
func NeedsKWin() bool {
	return IsPlasma() && os.Getenv("WAYLAND_DISPLAY") != "" && os.Getenv("GDK_BACKEND") != "x11"
}

// InvokeKWin runs one of KWin's window actions (the Action constants) as if
// its shortcut were pressed: it applies to the active window, which is the
// app's when one of its buttons was just clicked. It returns at once, and
// reports whether it could start the call: false outside Plasma or without
// gdbus or qdbus.
func InvokeKWin(action string) bool {
	if !IsPlasma() {
		return false
	}
	var cmd *exec.Cmd
	switch {
	case lookPath("gdbus"):
		cmd = exec.Command("gdbus", "call", "--session", "--dest", "org.kde.kglobalaccel",
			"--object-path", "/component/kwin", "--method", "org.kde.kglobalaccel.Component.invokeShortcut",
			action)
	case lookPath("qdbus6"):
		cmd = exec.Command("qdbus6", "org.kde.kglobalaccel", "/component/kwin", "invokeShortcut", action)
	case lookPath("qdbus"):
		cmd = exec.Command("qdbus", "org.kde.kglobalaccel", "/component/kwin", "invokeShortcut", action)
	default:
		return false
	}
	go func() {
		if out, err := cmd.CombinedOutput(); err != nil {
			log.Printf("chiyuki: kwin %q: %v: %s", action, err, out)
		}
	}()
	return true
}

func lookPath(name string) bool {
	_, err := exec.LookPath(name)
	return err == nil
}
