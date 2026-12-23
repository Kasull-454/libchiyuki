package appmenu

import (
	"reflect"
	"testing"

	"github.com/egoist/mygo"
)

func testMenu() (*Menu, *mygo.Menu, *int) {
	clicks := 0
	click := func(*mygo.MenuItem, *mygo.Window) { clicks++ }
	mm := mygo.NewMenu([]*mygo.MenuItem{
		{Label: "File", Submenu: []*mygo.MenuItem{
			{Label: "Nuovo_file", Accelerator: "CmdOrCtrl+Shift+N", Click: click},
			mygo.Separator(),
			{Role: mygo.RoleQuit},
			{Role: mygo.RoleUndo}, // a role it cannot perform: not shown
		}},
		{Label: "Vista", Submenu: []*mygo.MenuItem{
			{Label: "Barra", Type: mygo.MenuItemCheckbox, Click: click},
			{ID: "a", Label: "A", Type: mygo.MenuItemRadio, Checked: true, Click: click},
			{ID: "b", Label: "B", Type: mygo.MenuItemRadio, Click: click},
		}},
	})
	m := newMenu(nil, nil, mm, func(fn func()) { fn() })
	return m, mm, &clicks
}

func TestLayout(t *testing.T) {
	m, _, _ := testMenu()
	l, ok := m.layout(0, -1, nil)
	if !ok || len(l.Children) != 2 {
		t.Fatalf("root: %+v", l)
	}
	file := l.Children[0].Value().(layout)
	if file.Props["label"].Value() != "File" || file.Props["children-display"].Value() != "submenu" {
		t.Errorf("File props %v", file.Props)
	}
	if len(file.Children) != 3 {
		t.Fatalf("File has %d children, want 3 (undo left out)", len(file.Children))
	}
	item := file.Children[0].Value().(layout)
	if item.Props["label"].Value() != "Nuovo__file" {
		t.Errorf("label %v, want the underscore escaped", item.Props["label"])
	}
	if sc := item.Props["shortcut"].Value(); !reflect.DeepEqual(sc, [][]string{{"Control", "Shift", "N"}}) {
		t.Errorf("shortcut %v", sc)
	}
	if file.Children[1].Value().(layout).Props["type"].Value() != "separator" {
		t.Error("second item is not a separator")
	}
	if q := file.Children[2].Value().(layout).Props["label"].Value(); q != "Esci" && q != "Quit" {
		t.Errorf("quit label %v", q)
	}
	if only, _ := m.layout(0, 1, []string{"label"}); len(only.Children[0].Value().(layout).Children) != 0 {
		t.Error("depth 1 went deeper")
	}
}

func TestTrigger(t *testing.T) {
	m, mm, clicks := testMenu()
	m.layout(0, -1, nil) // number the items
	vista := mm.Items()[1].Submenu
	m.trigger(vista[0])
	if !vista[0].Checked || *clicks != 1 {
		t.Errorf("checkbox: checked %v, clicks %d", vista[0].Checked, *clicks)
	}
	m.trigger(mm.ItemByID("b"))
	if mm.ItemByID("a").Checked || !mm.ItemByID("b").Checked {
		t.Errorf("radio: a %v, b %v", mm.ItemByID("a").Checked, mm.ItemByID("b").Checked)
	}
	if m.revision < 3 {
		t.Errorf("revision %d, want bumped by each trigger", m.revision)
	}
}
