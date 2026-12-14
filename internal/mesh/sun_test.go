package mesh

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/world"
)

func TestSunAt(t *testing.T) {
	w := new(world.World)
	for x := 0; x < 64; x++ {
		for z := 0; z < 64; z++ {
			if x < 32 {
				w.Set(x, 30, z, world.Stone)
			}
		}
	}
	if got := SunAt(w, 8.5, 12, 8.5); got != 0 {
		t.Errorf("under a roof: sun %v, want 0", got)
	}
	if got := SunAt(w, 60.5, 12, 60.5); got != 1 {
		t.Errorf("in the open: sun %v, want 1", got)
	}
	// SunAt is also used near the top of the character. Unlike terrain
	// corner lighting, it must not skip a ceiling less than shadowStart away.
	low := new(world.World)
	for x := 0; x < 32; x++ {
		for z := 0; z < 32; z++ {
			low.Set(x, 14, z, world.Stone)
		}
	}
	if got := SunAt(low, 8.5, 13.6, 8.5); got != 0 {
		t.Errorf("just under a low roof: sun %v, want 0", got)
	}
	dir, sky, direct := Sun()
	if l := math.Sqrt(float64(dir[0]*dir[0] + dir[1]*dir[1] + dir[2]*dir[2])); math.Abs(l-1) > 1e-5 || dir[1] <= 0 {
		t.Errorf("the sun's direction %v is not a unit vector pointing up", dir)
	}
	for c := 0; c < 3; c++ {
		if sky[c] <= 0 || direct[c] <= 0 || sky[c]+direct[c] > 1.25 {
			t.Errorf("light colours %v and %v", sky, direct)
		}
	}
}
