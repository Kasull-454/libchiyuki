package kde

import (
	"context"
	"os"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"time"
)

// RGB is a color from kdeglobals.
type RGB struct{ R, G, B uint8 }

// Settings are the KDE settings a Chiyuki app follows.
type Settings struct {
	// Plasma is whether the session is KDE Plasma.
	Plasma bool
	// Layout is the window buttons' layout: KWin's under Plasma, the
	// Chiyuki one elsewhere.
	Layout Layout
	// Accent is the accent color: kdeglobals' AccentColor, or the color
	// scheme's selection. HasAccent is false where neither is set.
	Accent    RGB
	HasAccent bool
	// ColorScheme is the color scheme's name (as "BreezeDark").
	ColorScheme string
	// IconTheme is the icon theme's name (as "breeze"): kdeglobals' under
	// Plasma, GTK's elsewhere (LookupIcon finds its icons).
	IconTheme string
	// Scheme is the color scheme's colors: the app's (SetScheme), the
	// user's for Chiyuki apps (chiyukiappsrc ColorScheme), else Plasma's
	// (Breeze outside Plasma). SchemeFrom tells which: FromApp, FromPrefs
	// or FromPlasma.
	Scheme     Scheme
	SchemeFrom string
	// Transparency is how see-through kiriGO windows are: the app's
	// (SetTransparency), the user's for Chiyuki apps (chiyukiappsrc
	// Transparency), else the system's. TransparencyFrom tells which:
	// FromApp, FromPrefs or FromSystem.
	Transparency     Transparency
	TransparencyFrom string
	// RecolorThemeIcons tells whether the window buttons draw the icon
	// theme's icons in the text's color (true) or in their own colors.
	// Under the MyGOterial KWin decoration it is its "Colour all theme
	// icons like the button text" option, so the app's buttons match the
	// decoration's; elsewhere true.
	RecolorThemeIcons bool
	// WidgetStyle is Plasma's application style (kdeglobals' widgetStyle,
	// as "Breeze" or "Darkly"); "" outside Plasma.
	WidgetStyle string
	// Darkly are the Darkly style's options (darklyrc), its defaults
	// where the file has none.
	Darkly Darkly
	// BreezeNG are the Breeze NG style's options (breezengrc), its
	// defaults where the file has none.
	BreezeNG BreezeNG

	// prefs are the user's choices from chiyukiappsrc (Settings.Prefs).
	prefs chiyukiPrefs
}

// readRecolorThemeIcons is the MyGOterial decoration's choice when KWin uses
// it (its default is the theme's own colors), true otherwise.
func readRecolorThemeIcons(kwin *Config) bool {
	if lib, _ := kwin.Get("org.kde.kdecoration2", "library"); lib != "mygoterialdecoration" {
		return true
	}
	v, _ := ReadConfig("kdecoration_mygoterialrc").Get("Windeco", "ForceColorizeSystemIcons")
	return strings.EqualFold(strings.TrimSpace(v), "true")
}

// IsPlasma reports whether the session is KDE Plasma.
func IsPlasma() bool {
	return strings.Contains(strings.ToUpper(os.Getenv("XDG_CURRENT_DESKTOP")), "KDE")
}

// Read reads the settings from the config files, without the cache.
func Read() Settings {
	s := Settings{Plasma: IsPlasma(), Layout: ChiyukiLayout, Scheme: BreezeLight, RecolorThemeIcons: true}
	s.IconTheme = readIconTheme(s.Plasma)
	s.prefs = readPrefs(ReadConfig(PrefsFile))
	s.Darkly = readDarkly(ReadConfig("darklyrc"))
	s.BreezeNG = readBreezeNG(ReadConfig("breezengrc"))
	if s.Plasma {
		readPlasma(&s)
	}
	applyScheme(&s)
	applyTransparency(&s)
	return s
}

// readPlasma reads what Plasma's files set: KWin's layout, the color
// scheme and the accent, the widget style.
func readPlasma(s *Settings) {
	kwin := ReadConfig("kwinrc")
	s.Layout = readLayout(kwin)
	s.RecolorThemeIcons = readRecolorThemeIcons(kwin)
	g := ReadConfig("kdeglobals")
	s.ColorScheme, _ = g.Get("General", "ColorScheme")
	if v, ok := g.Get("KDE", "widgetStyle"); ok {
		s.WidgetStyle = strings.TrimSpace(v)
	}
	s.Scheme = readScheme(g)
	s.Scheme.Name = s.ColorScheme
	if v, ok := g.Get("General", "AccentColor"); ok {
		s.Accent, s.HasAccent = parseRGB(v)
	}
	if !s.HasAccent {
		if v, ok := g.Get("Colors:Selection", "BackgroundNormal"); ok {
			s.Accent, s.HasAccent = parseRGB(v)
		}
	}
}

// parseRGB reads "r,g,b" (or "r,g,b,a") or "#rrggbb".
func parseRGB(v string) (RGB, bool) {
	v = strings.TrimSpace(v)
	if strings.HasPrefix(v, "#") && len(v) == 7 {
		r, ok1 := hexByte(v[1:3])
		g, ok2 := hexByte(v[3:5])
		b, ok3 := hexByte(v[5:7])
		return RGB{r, g, b}, ok1 && ok2 && ok3
	}
	p := strings.Split(v, ",")
	if len(p) < 3 {
		return RGB{}, false
	}
	var c [3]uint8
	for i := range c {
		n, err := strconv.Atoi(strings.TrimSpace(p[i]))
		if err != nil || n < 0 || n > 255 {
			return RGB{}, false
		}
		c[i] = uint8(n)
	}
	return RGB{c[0], c[1], c[2]}, true
}

// The cache of Current: read again when a watched file changes, checked at
// most once every checkEvery, so that a UI can call Current every frame.
const checkEvery = 500 * time.Millisecond

var cache struct {
	sync.Mutex
	settings Settings
	stamp    string
	checked  time.Time
	read     bool
}

// watched are the files the settings come from.
var watched = []string{"kwinrc", "kdeglobals", "kdecoration_mygoterialrc", "gtk-3.0/settings.ini", "gtk-4.0/settings.ini", PrefsFile, "darklyrc", "breezengrc"}

// stamp is the size and time of the watched files, to tell a change.
func stamp() string {
	var b strings.Builder
	for _, name := range watched {
		for _, p := range configPaths(name) {
			if fi, err := os.Stat(p); err == nil {
				b.WriteString(p)
				b.WriteByte(' ')
				b.WriteString(strconv.FormatInt(fi.ModTime().UnixNano(), 10))
				b.WriteByte(' ')
				b.WriteString(strconv.FormatInt(fi.Size(), 10))
				b.WriteByte(';')
			}
		}
	}
	return b.String()
}

// Current returns the settings, read again only when their files change.
// It is cheap to call every frame.
func Current() Settings {
	cache.Lock()
	defer cache.Unlock()
	now := time.Now()
	if cache.read && now.Sub(cache.checked) < checkEvery {
		return cache.settings
	}
	cache.checked = now
	if st := stamp(); !cache.read || st != cache.stamp {
		cache.settings, cache.stamp, cache.read = Read(), st, true
	}
	return cache.settings
}

// Refresh makes the next Current read the files again, without waiting
// for its check: for a tool that has just written chiyukiappsrc. SetScheme
// and SetAppID call it.
func Refresh() {
	cache.Lock()
	cache.read = false
	cache.Unlock()
}

// Equal reports whether two settings are the same.
func (s Settings) Equal(o Settings) bool {
	return s.Plasma == o.Plasma && s.Layout.String() == o.Layout.String() &&
		s.Accent == o.Accent && s.HasAccent == o.HasAccent && s.ColorScheme == o.ColorScheme &&
		s.IconTheme == o.IconTheme && s.WidgetStyle == o.WidgetStyle && s.Darkly == o.Darkly && s.BreezeNG == o.BreezeNG && s.Scheme == o.Scheme && s.SchemeFrom == o.SchemeFrom && s.Transparency == o.Transparency && s.TransparencyFrom == o.TransparencyFrom && s.RecolorThemeIcons == o.RecolorThemeIcons &&
		reflect.DeepEqual(s.prefs, o.prefs)
}

// Watch calls fn, on its own goroutine, whenever the settings change, until
// ctx is done. Apps use it to redraw (mygo.Window.Invalidate) when the
// layout is changed in System Settings while they are in the background.
func Watch(ctx context.Context, fn func(Settings)) {
	last := Current()
	go func() {
		t := time.NewTicker(time.Second)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				if s := Current(); !s.Equal(last) {
					last = s
					fn(s)
				}
			}
		}
	}()
}
