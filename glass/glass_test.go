package glass

import "testing"

func TestRoundedRegion(t *testing.T) {
	rects := roundedRegion(10, 20, 100, 60, 12)
	area := 0
	for _, r := range rects {
		if r[2] <= 0 || r[3] <= 0 || r[0] < 10 || r[1] < 20 || r[0]+r[2] > 110 || r[1]+r[3] > 80 {
			t.Fatalf("rect %v outside the window", r)
		}
		area += r[2] * r[3]
	}
	// A rounded rectangle's area: the box less (4 - π) r² for the corners.
	want := 100*60 - 124 // (4 - π) × 12²
	if d := area - want; d < -40 || d > 40 {
		t.Errorf("area %d, want about %d", area, want)
	}
	if got := roundedRegion(0, 0, 50, 40, 0); len(got) != 1 || got[0] != [4]int{0, 0, 50, 40} {
		t.Errorf("square: %v", got)
	}
}
