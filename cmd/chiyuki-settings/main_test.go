package main

import (
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/Kasull-454/libchiyuki/kde"
	"github.com/Kasull-454/libchiyuki/kirigo"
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

	s := newSettings()
	tt := ui.NewTester(s.app.View, 1100, 700)
	tt.Frame()
	texts := tt.Texts()
	for _, want := range []string{tr("apps"), tr("style"), tr("decoration"), tr("allApps"), tr("sectionChiyuki"), tr("sectionPlasma"), tr("styleNow", "name", "Breeze"), "L", "FS", tr("oneApp", "id", "kirigo"), tr("off")} {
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
	if !slices.Contains(tt.Texts(), tr(decorationModule.status().label())) {
		t.Errorf("no decoration status under its entry: %v", tt.Texts())
	}
	s.app.Sidebar.Toggle()
	tt.Frame()
	if slices.Contains(tt.Texts(), tr("decorationExplain")) == false || slices.Contains(tt.Texts(), tr("sectionChiyuki")) == false {
		t.Errorf("collapsed sidebar: %v", tt.Texts())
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

// TestSnapshots writes the window wide, with the sidebar open and
// collapsed, and narrow, in each kiriGO style, to $SNAP_OUT.
func TestSnapshots(t *testing.T) {
	out := os.Getenv("SNAP_OUT")
	if out == "" {
		t.Skip("SNAP_OUT not set")
	}
	for name, mk := range kirigo.Styles {
		st := mk(kde.Current())
		for _, v := range []struct {
			suffix    string
			w         int
			collapsed bool
		}{{"wide", 1000, false}, {"collapsed", 1000, true}, {"narrow", 420, false}} {
			s := newSettings()
			s.app.Style = &st
			s.app.Sidebar.Collapsed = v.collapsed
			s.show("decoration")
			tt := ui.NewTester(s.app.View, v.w, 640)
			tt.Frame()
			tt.Frame()
			f, err := os.Create(filepath.Join(out, "chiyuki-settings-"+name+"-"+v.suffix+".png"))
			if err != nil {
				t.Fatal(err)
			}
			png.Encode(f, tt.Image())
			f.Close()
		}
	}
}
