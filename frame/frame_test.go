package frame

import "testing"

func TestStyleDefaults(t *testing.T) {
	s := Style{Class: "SiC-tty 2"}
	if s.class() != "sictty2" || s.radius() != 14 || s.barMid() != 30 {
		t.Errorf("class %q radius %d barMid %d", s.class(), s.radius(), s.barMid())
	}
}
