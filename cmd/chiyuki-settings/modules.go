package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/Kasull-454/libchiyuki/kde"
)

// module is a KDE settings module (a KCM, a Qt plugin) that the app opens
// with kcmshell6, in its own window: a MyGO window cannot hold Qt widgets.
type module struct {
	// plugin is the module's path among Qt's plugins, without ".so".
	plugin string
	// inUse tells whether Plasma uses what the module configures.
	inUse func() bool

	// cache is the module's status, read again at most every statusEvery:
	// the drawer shows it every frame.
	cache struct {
		sync.Mutex
		status  moduleStatus
		checked time.Time
	}
}

// moduleStatus is what the drawer and the module's page say of it.
type moduleStatus int

const (
	moduleInUse moduleStatus = iota
	moduleNotInUse
	moduleMissing
)

const statusEvery = 2 * time.Second

// status is whether the module is installed and Plasma uses it.
func (m *module) status() moduleStatus {
	m.cache.Lock()
	defer m.cache.Unlock()
	if now := time.Now(); m.cache.checked.IsZero() || now.Sub(m.cache.checked) >= statusEvery {
		m.cache.checked = now
		switch {
		case !m.installed():
			m.cache.status = moduleMissing
		case !m.inUse():
			m.cache.status = moduleNotInUse
		default:
			m.cache.status = moduleInUse
		}
	}
	return m.cache.status
}

// label is the status, as the drawer's subtitle.
func (s moduleStatus) label() string {
	return [...]string{"statusInUse", "statusNotInUse", "statusMissing"}[s]
}

// The modules' plugins. The decoration is still named MyGOterial: when it
// is renamed, only this table changes.
var (
	styleModule = &module{
		plugin: "kstyle_config/chiyukistyleconfig",
		inUse: func() bool {
			return strings.EqualFold(strings.TrimSpace(kde.Current().WidgetStyle), "Chiyuki")
		},
	}
	decorationModule = &module{
		plugin: "org.kde.kdecoration3.kcm/mygoterialdecoration_kcm",
		inUse: func() bool {
			v, _ := kde.ReadConfig("kwinrc").Get("org.kde.kdecoration2", "library")
			return strings.TrimSpace(v) == "mygoterialdecoration"
		},
	}
)

// pluginDirs are where Qt 6 looks for plugins: QT_PLUGIN_PATH, the user's
// prefix, then the system's.
func pluginDirs() []string {
	var dirs []string
	for _, d := range filepath.SplitList(os.Getenv("QT_PLUGIN_PATH")) {
		if d != "" {
			dirs = append(dirs, d)
		}
	}
	if h, err := os.UserHomeDir(); err == nil {
		dirs = append(dirs, filepath.Join(h, ".local/lib64/qt6/plugins"), filepath.Join(h, ".local/lib/qt6/plugins"))
	}
	return append(dirs, "/usr/lib64/qt6/plugins", "/usr/lib/qt6/plugins", "/usr/lib/x86_64-linux-gnu/qt6/plugins")
}

// installed reports whether the module's plugin and kcmshell6 are there.
func (m *module) installed() bool {
	if _, err := exec.LookPath("kcmshell6"); err != nil {
		return false
	}
	for _, d := range pluginDirs() {
		if _, err := os.Stat(filepath.Join(d, m.plugin+".so")); err == nil {
			return true
		}
	}
	return false
}

// open starts kcmshell6 on the module, without waiting for it.
func (m *module) open() error {
	cmd := exec.Command("kcmshell6", m.plugin)
	if err := cmd.Start(); err != nil {
		return err
	}
	go cmd.Wait()
	return nil
}
