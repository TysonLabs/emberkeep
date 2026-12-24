package mesh

import (
	"testing"

	"github.com/TysonLabs/emberkeep/internal/world"
)

// A wall under a long banner that hangs a block out from it is lit by the
// sky as the wall beside the banner is: no black stripe runs down it.
// Before light came in from the side it was as dark as a cavern.
func TestAWallUnderABannerIsNotDark(t *testing.T) {
	w := new(world.World)
	for x := 20; x < 60; x++ {
		for y := range 100 {
			w.Set(x, y, 40, world.KeepStone)
		}
	}
	for x := 36; x < 44; x++ {
		for y := 60; y < 95; y++ {
			w.Set(x, y, 42, world.Banner)
			w.Set(x, y, 41, world.Banner)
		}
	}
	sky := func(x, y int) uint8 {
		l := NewLighter(w, x/world.ChunkSize, y/world.ChunkSize, 1)
		return l.At([3]float32{float32(x) + 0.5, float32(y) + 0.5, 41}, 4)[0]
	}
	for _, y := range []int{5, 30, 50} {
		if under, beside := sky(40, y), sky(24, y); int(under) < int(beside)*85/100 {
			t.Errorf("at height %d the sky's light is %d under the banner and %d beside it", y, under, beside)
		}
	}
}

// The view and a moving figure use Darkness and SunAt rather than a chunk's
// cached corner light. They must take the same light from beside a banner as
// the wall and its detail do, or walking under it turns on cave fog and makes
// the player's figure dark against a lit wall.
func TestMovingThingsTakeLightFromBesideABanner(t *testing.T) {
	w := new(world.World)
	for x := 20; x < 60; x++ {
		for y := range 100 {
			w.Set(x, y, 40, world.KeepStone)
		}
	}
	for x := 36; x < 44; x++ {
		for y := 60; y < 95; y++ {
			w.Set(x, y, 41, world.Banner)
			w.Set(x, y, 42, world.Banner)
		}
	}
	if d := Darkness(w, 40.5, 5, 41.5); d != 0 {
		t.Errorf("the view under the banner is %g dark, want 0", d)
	}
	if s := SunAt(w, 40.5, 5, 41.5); s != 1 {
		t.Errorf("a moving figure under the banner has %g of the sun, want 1", s)
	}
}

// Light from the side fades in a tunnel: at its mouth it is light, and a
// dozen blocks in it is as dark as ever.
func TestLightFromTheSideFadesInATunnel(t *testing.T) {
	w := new(world.World)
	for x := 32; x < 96; x++ {
		for z := 30; z < 50; z++ {
			for y := range 60 {
				if z < 38 || z >= 42 || y < 10 || y >= 14 {
					w.Set(x, y, z, world.Stone)
				}
			}
		}
	}
	dark := func(x int) float32 { return cornerOf(w, x, 10, 40).dark }
	if d := dark(33); d > 0.2 {
		t.Errorf("a block in from the mouth it is dark: %g", d)
	}
	if a, b := dark(35), dark(38); a > b {
		t.Errorf("it gets lighter further in: %g, then %g", a, b)
	}
	if d := dark(44); d != 1 {
		t.Errorf("a dozen blocks in the dark is %g, want 1", d)
	}
}
