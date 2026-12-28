package kde

import (
	"slices"
	"strings"
)

// PrefsFile is the file of the choices of the libchiyuki apps. It was
// chiyukirc, which the Chiyuki Qt style used too; the style now has
// chiyukistylerc, so that neither rewrites the other's file.
const PrefsFile = "chiyukiappsrc"

// Prefs are the choices the user makes, in chiyukiappsrc, for all Chiyuki apps
// or for one. An empty field is no choice: the app's own, then KDE's.
//
//	[General]
//	Style=breeze
//	Scale=l
//	Icons=chiyuki
//	ThemeColors=recolor
//	ButtonsOnRight=IAX
//	HiddenButtons=FS
//	GlobalMenu=false
//	ColorScheme=nord
//	Transparency=opaque
//
//	[App][org.example.app]
//	HiddenButtons=
//
// A key in an app's group overrides the same key in [General].
type Prefs struct {
	// Style is how kiriGO apps draw their widgets, by its key ("breeze").
	// The key is not checked here: kiriGO knows its styles.
	Style string
	// Scale is the buttons' size, by its key ("s", "m", "l", "xl").
	Scale string
	// Icons is where the icons come from: "theme" or "chiyuki".
	Icons string
	// ThemeColors is how the theme's icons are colored: "decoration",
	// "recolor" or "own".
	ThemeColors string
	// Layout is the buttons' layout in Chiyuki apps, over KWin's: a side
	// chiyukiappsrc does not set is KWin's. nil where it sets neither.
	Layout *Layout
	// Hidden are the buttons left out of every layout.
	Hidden []Button
	// NoGlobalMenu keeps the app's menu out of Plasma's Global Menu.
	NoGlobalMenu bool
	// ColorScheme is the color scheme the apps wear over Plasma's: a ready
	// scheme's ID ("nord"), an installed KDE scheme ("BreezeDark"), the
	// path of a .colors file, or "plasma" for Plasma's (LookupScheme).
	ColorScheme string
	// Transparency is how see-through kiriGO windows are: "system" or
	// "opaque" (ParseTransparency); "" is no choice.
	Transparency string
}

// prefsLayer is one group of chiyukiappsrc: nil is a key it does not set.
type prefsLayer struct {
	style, scale, icons, themeColors *string
	transparency                     *string
	colorScheme                      *string // as written: KDE names keep their case
	left, right, hidden              *[]Button
	globalMenu                       *bool
}

// chiyukiPrefs are chiyukiappsrc's groups: [General] and one per app.
type chiyukiPrefs struct {
	general prefsLayer
	apps    map[string]prefsLayer
}

const appGroupPrefix = "App]["

func readPrefs(c *Config) chiyukiPrefs {
	p := chiyukiPrefs{general: readLayer(c, "General"), apps: map[string]prefsLayer{}}
	for g := range c.groups {
		if id, ok := strings.CutPrefix(g, appGroupPrefix); ok && id != "" && !strings.Contains(id, "][") {
			p.apps[id] = readLayer(c, g)
		}
	}
	return p
}

func readLayer(c *Config, g string) prefsLayer {
	var l prefsLayer
	word := func(key string, allowed ...string) *string {
		v, ok := c.Get(g, key)
		if !ok {
			return nil
		}
		v = strings.ToLower(strings.TrimSpace(v))
		for _, a := range allowed {
			if v == a {
				return &v
			}
		}
		if len(allowed) == 0 && v != "" {
			return &v
		}
		return nil
	}
	buttons := func(key string) *[]Button {
		v, ok := c.Get(g, key)
		if !ok {
			return nil
		}
		b := ParseButtons(strings.TrimSpace(v))
		return &b
	}
	l.style = word("Style")
	l.scale = word("Scale")
	l.icons = word("Icons", "theme", "chiyuki")
	l.themeColors = word("ThemeColors", "decoration", "recolor", "own")
	l.transparency = word("Transparency", "system", "opaque")
	l.left, l.right = buttons("ButtonsOnLeft"), buttons("ButtonsOnRight")
	l.hidden = buttons("HiddenButtons")
	if v, ok := c.Get(g, "ColorScheme"); ok {
		v = strings.TrimSpace(v)
		l.colorScheme = &v
	}
	if v, ok := c.Get(g, "GlobalMenu"); ok {
		switch strings.ToLower(strings.TrimSpace(v)) {
		case "true":
			t := true
			l.globalMenu = &t
		case "false":
			f := false
			l.globalMenu = &f
		}
	}
	return l
}

// over is l with the keys o sets taken from o.
func (l prefsLayer) over(o prefsLayer) prefsLayer {
	if o.style != nil {
		l.style = o.style
	}
	if o.scale != nil {
		l.scale = o.scale
	}
	if o.icons != nil {
		l.icons = o.icons
	}
	if o.themeColors != nil {
		l.themeColors = o.themeColors
	}
	if o.left != nil {
		l.left = o.left
	}
	if o.right != nil {
		l.right = o.right
	}
	if o.hidden != nil {
		l.hidden = o.hidden
	}
	if o.globalMenu != nil {
		l.globalMenu = o.globalMenu
	}
	if o.colorScheme != nil {
		l.colorScheme = o.colorScheme
	}
	if o.transparency != nil {
		l.transparency = o.transparency
	}
	return l
}

// Prefs are the user's choices for the app app (its identifier, or its
// name): [General] of chiyukiappsrc, with the app's group over it.
func (s Settings) Prefs(app string) Prefs {
	l := s.prefs.general
	if a, ok := s.prefs.apps[app]; ok && app != "" {
		l = l.over(a)
	}
	var p Prefs
	if l.style != nil {
		p.Style = *l.style
	}
	if l.scale != nil {
		p.Scale = *l.scale
	}
	if l.icons != nil {
		p.Icons = *l.icons
	}
	if l.themeColors != nil {
		p.ThemeColors = *l.themeColors
	}
	if l.left != nil || l.right != nil {
		lay := s.Layout
		if l.left != nil {
			lay.Left = *l.left
		}
		if l.right != nil {
			lay.Right = *l.right
		}
		p.Layout = &lay
	}
	if l.hidden != nil {
		p.Hidden = *l.hidden
	}
	p.NoGlobalMenu = l.globalMenu != nil && !*l.globalMenu
	if l.colorScheme != nil {
		p.ColorScheme = *l.colorScheme
	}
	if l.transparency != nil {
		p.Transparency = *l.transparency
	}
	return p
}

// PrefsApps are the apps that have a group in chiyukiappsrc, sorted.
func (s Settings) PrefsApps() []string {
	ids := make([]string, 0, len(s.prefs.apps))
	for id := range s.prefs.apps {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	return ids
}

// Hides reports whether the user hid button b.
func (p Prefs) Hides(b Button) bool {
	for _, h := range p.Hidden {
		if h == b {
			return true
		}
	}
	return false
}
