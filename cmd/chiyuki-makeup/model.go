package main

import (
	"slices"
	"sort"
	"strings"

	"github.com/Kasull-454/libchiyuki/kde"
	"github.com/Kasull-454/libchiyuki/kirigo"
)

// prefsFile is the file of the libchiyuki apps' choices.
const prefsFile = kde.PrefsFile

// general is the group of all apps; an app's is "App][id".
const general = "General"

func appGroup(id string) string { return "App][" + id }

// option is a value a key can take, and its label.
type option struct{ value, label string }

// key is a choice of chiyukiappsrc.
type key struct {
	name, label, section string
	// options are the values; none is a key of window-button letters,
	// typed.
	options []option
	// soon are values kiriGO does not have yet: shown, not usable.
	soon map[string]bool
	// writes saves the key in the file at once (kde.WritePref): every key
	// with options. The keys of button letters stay in memory, for now:
	// for them an empty value ("HiddenButtons=") is not an unset one, and
	// WritePref takes "" for unset.
	writes bool
}

// letters reports whether the key takes KWin's button letters.
func (k key) letters() bool { return len(k.options) == 0 }

func (k key) labelOf(v string) string {
	for _, o := range k.options {
		if o.value == v {
			return o.label
		}
	}
	if v == "" && k.letters() {
		return "nessuno"
	}
	return v
}

// styleOptions are kiriGO's styles, then Chiyuki's, which is not there yet.
func styleOptions() []option {
	names := make([]string, 0, len(kirigo.Styles))
	for n := range kirigo.Styles {
		names = append(names, n)
	}
	sort.Strings(names)
	var opts []option
	for _, n := range names {
		opts = append(opts, option{n, strings.ToUpper(n[:1]) + n[1:]})
	}
	if _, ok := kirigo.Styles["chiyuki"]; !ok {
		opts = append(opts, option{"chiyuki", "Chiyuki (in arrivo)"})
	}
	return opts
}

// keys are the choices, in the order of the page and of the file.
var keys = []key{
	{name: "Style", label: "Stile", section: "Aspetto", writes: true, options: styleOptions(), soon: map[string]bool{"chiyuki": true}},
	{name: "Transparency", label: "Trasparenza", section: "Aspetto", writes: true, options: []option{
		{"system", "Di sistema"}, {"opaque", "Opaca"}}},
	{name: "Scale", label: "Grandezza dei pulsanti", section: "Aspetto", writes: true, options: []option{
		{"s", "Piccoli"}, {"m", "Medi"}, {"l", "Grandi"}, {"xl", "Molto grandi"}}},
	{name: "Icons", label: "Icone", section: "Icone", writes: true, options: []option{
		{"theme", "Dal tema"}, {"chiyuki", "Di Chiyuki"}}},
	{name: "ThemeColors", label: "Colori delle icone", section: "Icone", writes: true, options: []option{
		{"decoration", "Come la decorazione"}, {"recolor", "Del colore del testo"}, {"own", "I loro colori"}}},
	{name: "ButtonsOnLeft", label: "A sinistra", section: "Pulsanti della finestra"},
	{name: "ButtonsOnRight", label: "A destra", section: "Pulsanti della finestra"},
	{name: "HiddenButtons", label: "Nascosti", section: "Pulsanti della finestra"},
	{name: "GlobalMenu", label: "Menu globale", section: "Menu", writes: true, options: []option{
		{"true", "Sì"}, {"false", "No"}}},
}

// state is chiyukiappsrc as the app edits it: per group, per key, the
// value, nil where the key is not set (inherited). An empty value is set:
// "HiddenButtons=" hides nothing. The keys that write (key.writes) are in
// the file too; the others only here, for now.
type state struct {
	groups map[string]map[string]*string
	apps   []string
	dirty  bool
}

// load reads the file's groups, through its cascade.
func load() *state {
	cfg := kde.ReadConfig(prefsFile)
	s := &state{groups: map[string]map[string]*string{}}
	read := func(g string) {
		vals := map[string]*string{}
		for _, k := range keys {
			if v, ok := cfg.Get(g, k.name); ok {
				v = strings.TrimSpace(v)
				if !k.letters() {
					v = strings.ToLower(v)
				}
				vals[k.name] = &v
			}
		}
		s.groups[g] = vals
	}
	read(general)
	for _, id := range kde.Current().PrefsApps() {
		s.addApp(id)
		read(appGroup(id))
	}
	return s
}

// addApp adds an app's group, empty; false where it has one.
func (s *state) addApp(id string) bool {
	id = strings.TrimSpace(id)
	if id == "" || slices.Contains(s.apps, id) {
		return false
	}
	s.apps = append(s.apps, id)
	slices.Sort(s.apps)
	if s.groups[appGroup(id)] == nil {
		s.groups[appGroup(id)] = map[string]*string{}
	}
	return true
}

// get is the value group sets for k, nil where it does not.
func (s *state) get(group string, k key) *string { return s.groups[group][k.name] }

// set sets k in group, or unsets it for nil.
func (s *state) set(group string, k key, v *string) {
	if s.groups[group] == nil {
		s.groups[group] = map[string]*string{}
	}
	if v == nil {
		delete(s.groups[group], k.name)
	} else {
		s.groups[group][k.name] = v
	}
	s.dirty = true
}

// inherited is what group gets for k where it does not set it, and where
// from: [General] for an app, else KDE (or the app's own).
func (s *state) inherited(group string, k key) (value, from string, ok bool) {
	if group != general {
		if v := s.get(general, k); v != nil {
			return *v, "Tutte le app", true
		}
	}
	return "", "KDE", false
}

// validLetters reports whether v has only KWin's button letters.
func validLetters(v string) bool { return len(kde.ParseButtons(v)) == len(v) }

// ini is the file the state would write: [General], then each app's
// group, with only the keys they set. The real writer will change only
// the lines that changed, keeping comments and the keys it does not know.
func (s *state) ini() string {
	var b strings.Builder
	write := func(g string) {
		vals := s.groups[g]
		if len(vals) == 0 {
			return
		}
		if b.Len() > 0 {
			b.WriteByte('\n')
		}
		b.WriteString("[" + g + "]\n")
		for _, k := range keys {
			if v := vals[k.name]; v != nil {
				b.WriteString(k.name + "=" + *v + "\n")
			}
		}
	}
	write(general)
	for _, id := range s.apps {
		write(appGroup(id))
	}
	if b.Len() == 0 {
		return "# vuoto: tutto come in KDE\n"
	}
	return b.String()
}
