package appmenu

import (
	"strconv"
	"strings"

	"github.com/godbus/dbus/v5"
	"github.com/godbus/dbus/v5/introspect"
	"github.com/godbus/dbus/v5/prop"

	"github.com/egoist/mygo"
)

// The com.canonical.dbusmenu interface, version 3, as libdbusmenu and
// Plasma's libdbusmenuqt speak it.
const iface = "com.canonical.dbusmenu"

const introspection = `<interface name="com.canonical.dbusmenu">
  <property name="Version" type="u" access="read"/>
  <property name="TextDirection" type="s" access="read"/>
  <property name="Status" type="s" access="read"/>
  <property name="IconThemePath" type="as" access="read"/>
  <method name="GetLayout">
    <arg type="i" name="parentId" direction="in"/>
    <arg type="i" name="recursionDepth" direction="in"/>
    <arg type="as" name="propertyNames" direction="in"/>
    <arg type="u" name="revision" direction="out"/>
    <arg type="(ia{sv}av)" name="layout" direction="out"/>
  </method>
  <method name="GetGroupProperties">
    <arg type="ai" name="ids" direction="in"/>
    <arg type="as" name="propertyNames" direction="in"/>
    <arg type="a(ia{sv})" name="properties" direction="out"/>
  </method>
  <method name="GetProperty">
    <arg type="i" name="id" direction="in"/>
    <arg type="s" name="name" direction="in"/>
    <arg type="v" name="value" direction="out"/>
  </method>
  <method name="Event">
    <arg type="i" name="id" direction="in"/>
    <arg type="s" name="eventId" direction="in"/>
    <arg type="v" name="data" direction="in"/>
    <arg type="u" name="timestamp" direction="in"/>
  </method>
  <method name="EventGroup">
    <arg type="a(isvu)" name="events" direction="in"/>
    <arg type="ai" name="idErrors" direction="out"/>
  </method>
  <method name="AboutToShow">
    <arg type="i" name="id" direction="in"/>
    <arg type="b" name="needUpdate" direction="out"/>
  </method>
  <method name="AboutToShowGroup">
    <arg type="ai" name="ids" direction="in"/>
    <arg type="ai" name="updatesNeeded" direction="out"/>
    <arg type="ai" name="idErrors" direction="out"/>
  </method>
  <signal name="ItemsPropertiesUpdated">
    <arg type="a(ia{sv})" name="updatedProps"/>
    <arg type="a(ias)" name="removedProps"/>
  </signal>
  <signal name="LayoutUpdated">
    <arg type="u" name="revision"/>
    <arg type="i" name="parent"/>
  </signal>
  <signal name="ItemActivationRequested">
    <arg type="i" name="id"/>
    <arg type="u" name="timestamp"/>
  </signal>
</interface>`

// layout is an item and its children: (ia{sv}av).
type layout struct {
	ID       int32
	Props    map[string]dbus.Variant
	Children []dbus.Variant
}

// itemProps is an item's properties: (ia{sv}).
type itemProps struct {
	ID    int32
	Props map[string]dbus.Variant
}

// event is one of EventGroup's: (isvu).
type event struct {
	ID        int32
	EventID   string
	Data      dbus.Variant
	Timestamp uint32
}

// server is the exported object; its methods are dbusmenu's.
type server struct{ m *Menu }

func (m *Menu) serve() error {
	s := &server{m}
	if err := m.conn.Export(s, m.path, iface); err != nil {
		return err
	}
	props := prop.Map{iface: {
		"Version":       {Value: uint32(3), Writable: false, Emit: prop.EmitFalse},
		"TextDirection": {Value: "ltr", Writable: false, Emit: prop.EmitFalse},
		"Status":        {Value: "normal", Writable: false, Emit: prop.EmitFalse},
		"IconThemePath": {Value: []string{}, Writable: false, Emit: prop.EmitFalse},
	}}
	if _, err := prop.Export(m.conn, m.path, props); err != nil {
		return err
	}
	node := introspect.Node{
		Name: string(m.path),
		Interfaces: []introspect.Interface{
			introspect.IntrospectData,
			prop.IntrospectData,
		},
	}
	intro := introspect.NewIntrospectable(&node)
	return m.conn.Export(rawIntrospectable{string(intro), string(m.path)}, m.path, "org.freedesktop.DBus.Introspectable")
}

// rawIntrospectable answers Introspect with dbusmenu's interface among the
// standard ones.
type rawIntrospectable struct{ base, path string }

func (r rawIntrospectable) Introspect() (string, *dbus.Error) {
	xml := string(r.base)
	if i := strings.LastIndex(xml, "</node>"); i >= 0 {
		xml = xml[:i] + introspection + "\n</node>"
	}
	return xml, nil
}

// id is an item's number, given once for the item's life.
func (m *Menu) id(it *mygo.MenuItem) int32 {
	if id, ok := m.ids[it]; ok {
		return id
	}
	id := m.next
	m.next++
	m.ids[it] = id
	m.items[id] = it
	return id
}

// children are the items under id: the menu's for 0.
func (m *Menu) children(id int32) ([]*mygo.MenuItem, bool) {
	if id == 0 {
		if m.menu == nil {
			return nil, true
		}
		return m.menu.Items(), true
	}
	it, ok := m.items[id]
	if !ok {
		return nil, false
	}
	return it.Submenu, true
}

// props are an item's dbusmenu properties, those in names or all.
func (m *Menu) props(it *mygo.MenuItem, names []string) map[string]dbus.Variant {
	p := map[string]dbus.Variant{}
	if it == nil {
		p["children-display"] = dbus.MakeVariant("submenu")
		return filter(p, names)
	}
	if it.Type == mygo.MenuItemSeparator {
		p["type"] = dbus.MakeVariant("separator")
		if it.Hidden {
			p["visible"] = dbus.MakeVariant(false)
		}
		return filter(p, names)
	}
	p["label"] = dbus.MakeVariant(strings.ReplaceAll(label(it), "_", "__"))
	if it.Disabled {
		p["enabled"] = dbus.MakeVariant(false)
	}
	if it.Hidden {
		p["visible"] = dbus.MakeVariant(false)
	}
	if it.ToolTip != "" {
		p["accessible-desc"] = dbus.MakeVariant(it.ToolTip)
	}
	switch it.Type {
	case mygo.MenuItemCheckbox:
		p["toggle-type"] = dbus.MakeVariant("checkmark")
		p["toggle-state"] = dbus.MakeVariant(state(it.Checked))
	case mygo.MenuItemRadio:
		p["toggle-type"] = dbus.MakeVariant("radio")
		p["toggle-state"] = dbus.MakeVariant(state(it.Checked))
	}
	if len(it.Submenu) > 0 {
		p["children-display"] = dbus.MakeVariant("submenu")
	}
	if sc := shortcut(accelerator(it)); sc != nil {
		p["shortcut"] = dbus.MakeVariant(sc)
	}
	return filter(p, names)
}

func state(on bool) int32 {
	if on {
		return 1
	}
	return 0
}

func filter(p map[string]dbus.Variant, names []string) map[string]dbus.Variant {
	if len(names) == 0 {
		return p
	}
	out := map[string]dbus.Variant{}
	for _, n := range names {
		if v, ok := p[n]; ok {
			out[n] = v
		}
	}
	return out
}

// layout is the tree under id, depth levels deep (-1 all of them).
func (m *Menu) layout(id int32, depth int32, names []string) (layout, bool) {
	var it *mygo.MenuItem
	if id != 0 {
		var ok bool
		if it, ok = m.items[id]; !ok {
			return layout{}, false
		}
	}
	l := layout{ID: id, Props: m.props(it, names), Children: []dbus.Variant{}}
	if depth == 0 {
		return l, true
	}
	kids, _ := m.children(id)
	for _, k := range kids {
		if !shown(k) {
			continue
		}
		child, _ := m.layout(m.id(k), depth-1, names)
		l.Children = append(l.Children, dbus.MakeVariant(child))
	}
	return l, true
}

// onMain runs fn on the main thread, where the menu's items may change,
// and waits for it.
func (s *server) onMain(fn func()) {
	done := make(chan struct{})
	s.m.run(func() {
		defer close(done)
		fn()
	})
	<-done
}

func (s *server) GetLayout(parentID, depth int32, names []string) (rev uint32, l layout, err *dbus.Error) {
	m := s.m
	ok := false
	s.onMain(func() {
		m.mu.Lock()
		defer m.mu.Unlock()
		rev = m.revision
		l, ok = m.layout(parentID, depth, names)
	})
	if !ok {
		return 0, layout{}, dbus.MakeFailedError(errUnknown(parentID))
	}
	return rev, l, nil
}

func (s *server) GetGroupProperties(ids []int32, names []string) (out []itemProps, err *dbus.Error) {
	m := s.m
	s.onMain(func() {
		m.mu.Lock()
		defer m.mu.Unlock()
		if len(ids) == 0 { // every item
			for id := range m.items {
				ids = append(ids, id)
			}
		}
		for _, id := range ids {
			if id == 0 {
				out = append(out, itemProps{0, m.props(nil, names)})
			} else if it, ok := m.items[id]; ok {
				out = append(out, itemProps{id, m.props(it, names)})
			}
		}
	})
	if out == nil {
		out = []itemProps{}
	}
	return out, nil
}

func (s *server) GetProperty(id int32, name string) (v dbus.Variant, err *dbus.Error) {
	m := s.m
	found := false
	s.onMain(func() {
		m.mu.Lock()
		defer m.mu.Unlock()
		var it *mygo.MenuItem
		if id != 0 {
			if it = m.items[id]; it == nil {
				return
			}
		}
		v, found = m.props(it, []string{name})[name]
	})
	if !found {
		return dbus.Variant{}, dbus.MakeFailedError(errUnknown(id))
	}
	return v, nil
}

func (s *server) Event(id int32, eventID string, data dbus.Variant, timestamp uint32) *dbus.Error {
	if eventID != "clicked" {
		return nil
	}
	m := s.m
	m.mu.Lock()
	it := m.items[id]
	m.mu.Unlock()
	if it == nil {
		return dbus.MakeFailedError(errUnknown(id))
	}
	// Not waited for: the item may open a dialog that runs a loop.
	go m.run(func() { m.trigger(it) })
	return nil
}

func (s *server) EventGroup(events []event) ([]int32, *dbus.Error) {
	bad := []int32{}
	for _, e := range events {
		if err := s.Event(e.ID, e.EventID, e.Data, e.Timestamp); err != nil {
			bad = append(bad, e.ID)
		}
	}
	return bad, nil
}

func (s *server) AboutToShow(id int32) (bool, *dbus.Error) { return false, nil }

func (s *server) AboutToShowGroup(ids []int32) ([]int32, []int32, *dbus.Error) {
	return []int32{}, []int32{}, nil
}

// trigger toggles a checkbox or radio item, as GTK's menus do, then
// performs it. It runs on the main thread.
func (m *Menu) trigger(it *mygo.MenuItem) {
	if it.Disabled || it.Type == mygo.MenuItemSeparator || len(it.Submenu) > 0 {
		return
	}
	switch it.Type {
	case mygo.MenuItemCheckbox:
		it.SetChecked(!it.Checked)
	case mygo.MenuItemRadio:
		for _, o := range m.radioGroup(it) {
			if o != it && o.Checked {
				o.SetChecked(false)
			}
		}
		it.SetChecked(true)
	}
	m.perform(it)
	m.Update()
}

// radioGroup is the run of radio items around it in its menu.
func (m *Menu) radioGroup(it *mygo.MenuItem) []*mygo.MenuItem {
	var siblings []*mygo.MenuItem
	var find func([]*mygo.MenuItem) bool
	find = func(items []*mygo.MenuItem) bool {
		for _, x := range items {
			if x == it {
				siblings = items
				return true
			}
			if find(x.Submenu) {
				return true
			}
		}
		return false
	}
	m.mu.Lock()
	if m.menu != nil {
		find(m.menu.Items())
	}
	m.mu.Unlock()
	var group []*mygo.MenuItem
	for _, x := range siblings {
		if x.Type == mygo.MenuItemRadio {
			group = append(group, x)
			continue
		}
		if contains(group, it) {
			break
		}
		group = group[:0]
	}
	return group
}

func contains(items []*mygo.MenuItem, it *mygo.MenuItem) bool {
	for _, x := range items {
		if x == it {
			return true
		}
	}
	return false
}

type errUnknown int32

func (e errUnknown) Error() string { return "no menu item " + strconv.Itoa(int(e)) }
