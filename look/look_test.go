package look

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// app embeds Palette, as SiC-tty's palette does.
type app struct {
	Palette
	extra ui.Color
}

func TestEmbeddedPalette(t *testing.T) {
	a := &app{Palette: *Build(true, nil).Pal}
	if got := Colors(a).Look(); got != &a.Palette {
		t.Error("an embedding palette does not give its own Palette")
	}
}

func TestBuildFollowsAccent(t *testing.T) {
	pink := Build(false, nil).Pal.Accent
	blue := ui.RGB(61, 174, 233)
	got := Build(false, &blue).Pal.Accent
	if got == pink {
		t.Error("Plasma's accent ignored")
	}
	if _, _, h := Oklch(got); h < 200 || h > 260 {
		t.Errorf("accent hue %v, want Plasma's blue", h)
	}
}
