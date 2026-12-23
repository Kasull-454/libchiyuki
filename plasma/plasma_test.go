package plasma

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/Kasull-454/libchiyuki/kde"
)

func TestPaletteOf(t *testing.T) {
	s := kde.Settings{Plasma: true, Scheme: kde.BreezeDark, Accent: kde.RGB{R: 200, G: 100, B: 50}, HasAccent: true}
	p := PaletteOf(s)
	if !p.Dark || p.Accent != ui.RGB(200, 100, 50) {
		t.Errorf("palette %+v", p)
	}
	th := p.Theme()
	if th.Accent != p.Accent || th.Background != p.Window || !th.Dark {
		t.Errorf("theme %+v", th)
	}
}

func TestWithAccentKeepsOtherColors(t *testing.T) {
	base := ui.DarkTheme()
	got := WithAccent(base)
	if got.Background != base.Background || got.Text != base.Text {
		t.Error("WithAccent changed more than the accent")
	}
}
