package main

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/Kasull-454/libchiyuki/kde"
)

func TestPages(t *testing.T) {
	home := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", home)
	t.Setenv("XDG_CONFIG_DIRS", t.TempDir())
	t.Setenv("XDG_CURRENT_DESKTOP", "GNOME")
	t.Setenv("LANG", "en_US.UTF-8")
	t.Setenv("LC_ALL", "en_US.UTF-8")
	if err := os.WriteFile(filepath.Join(home, "chiyukiappsrc"),
		[]byte("[General]\nScale=l\nHiddenButtons=FS\n\n[App][kirigo]\nGlobalMenu=false\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	kde.Refresh()
	defer kde.Refresh()

	s := &settings{}
	s.app.Title = tr("appName")
	s.show("apps")
	tt := ui.NewTester(s.app.View, 1100, 700)
	tt.Frame()
	texts := tt.Texts()
	for _, want := range []string{tr("apps"), tr("style"), tr("decoration"), tr("allApps"), "L", "FS", tr("oneApp", "id", "kirigo"), tr("off")} {
		if !slices.Contains(texts, want) {
			t.Errorf("apps page: no %q in %v", want, texts)
		}
	}
	if err := tt.Click(tr("decoration")); err != nil {
		t.Fatalf("drawer: %v", err)
	}
	tt.Frame()
	if s.current != "decoration" || !slices.Contains(tt.Texts(), tr("decorationExplain")) {
		t.Errorf("decoration page not shown: %v", tt.Texts())
	}
}

func TestCatalog(t *testing.T) {
	for _, key := range []string{"appName", "style", "decoration", "apps"} {
		if en, it := catalog.Format("en", key, nil), catalog.Format("it", key, nil); en == key || it == key || en == it {
			t.Errorf("%s: en %q, it %q", key, en, it)
		}
	}
	if got := catalog.Format("it", "appName", nil); got != "Impostazioni Chiyuki" {
		t.Errorf("Italian name %q", got)
	}
}
