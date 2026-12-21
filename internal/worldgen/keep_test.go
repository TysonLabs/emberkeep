package worldgen

import (
	"math"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	"github.com/TysonLabs/emberkeep/internal/keep"
	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/view"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// underKeep reports whether a column is under the Keep of the tests' land:
// on its Crag, where the land's own shape gives way to the Keep's.
func underKeep(x, z int) bool {
	s := three.keepSite()
	r := keep.MustShipped().Crag.Radius + 1
	dx, dz := x-s.X, z-s.Z
	return dx*dx+dz*dz < r*r
}

// Package keep knows the lowest the land at the heart's middle can be, so
// a plan is checked against the top of the world without the layout. It
// is the layout's.
func TestTheKeepKnowsTheLowestLand(t *testing.T) {
	if keep.LowestGround != dry {
		t.Errorf("keep.LowestGround %d, the layout's dry %d", keep.LowestGround, dry)
	}
}

// Every column of the Keep's stone is in the Heart, by the land's own test
// of the Heart (KindAt), with one player or all; and the Crag stands
// inside the Rim Road, which goes all the way round it
// (TestRoadsJoinEveryPlacedNeighbour).
func TestTheKeepFitsTheHeart(t *testing.T) {
	for _, l := range []Land{New(testSeed, 1), New(testSeed, MaxPlayers)} {
		if n := l.KeepOutside(); n != 0 {
			t.Errorf("with %d players, %d columns of the Keep's stone are outside the Heart", l.Players, n)
		}
	}
	if r := keep.MustShipped().Crag.Radius; float64(r) >= RimRoad-roadHalfWidth-maxShoulder {
		t.Errorf("the Crag's radius %d reaches the Rim Road at %g", r, RimRoad)
	}
}

// The Keep stands in the Heart as the land is made: the Crag, the curtain
// with its gate, the corner towers, the Spire and the Great Hall, at the
// same heights in every world.
func TestTheKeepStandsInTheHeart(t *testing.T) {
	w := land()
	p := keep.MustShipped()
	s := three.keepSite()
	base := p.Base()
	at := func(x, y, z int) world.BlockID { return w.At(s.X+x, base+y, s.Z+z) }
	if base != keep.LowestGround+p.Crag.Height {
		t.Errorf("the Crag's top is at %d, want %d", base, keep.LowestGround+p.Crag.Height)
	}
	if at(0, -1, 0) != world.Stone || at(-100, -1, 100) != world.Stone || at(-100, -100, 100) != world.Stone {
		t.Error("no Crag under the Keep")
	}
	// The Spire's ring up to block 510, the Great Hall's west wall, and
	// the open floor of the hall.
	if at(0, 202, -88-27) != world.Stone || at(-79, 40, -20) != world.Stone || at(0, 1, 0) != world.Air {
		t.Error("the Spire or the Great Hall is not there")
	}
	// The curtain's wall on the south side, the gate open in it, and the
	// east corner tower.
	if at(60, 45, 200) != world.Stone || at(0, 1, 200) != world.Air || at(0, 40, 200) != world.Stone || at(231-19, 100, 0) != world.Stone {
		t.Error("the curtain, its gate or the east tower is not there")
	}
	// Nothing over the Heartfire's block.
	for x := -30; x < 30; x++ {
		for z := -88 - 30; z < -88+30; z++ {
			if w.At(s.X+x, keep.Heartfire, s.Z+z) != world.Air {
				t.Fatalf("stone in the Heartfire's block at %d, %d", x, z)
			}
		}
	}
	if rev := three.KeepRev(); !strings.HasPrefix(rev, p.Rev()+"/heart-") || rev != New(testSeed+1, 9).KeepRev() {
		t.Errorf("KeepRev %q is not the plan's and the same for every land with the same Heart", rev)
	}
}

// Nobody may build, break or chip the Keep: the heart is nobody's.
func TestNobodyMayEditTheKeep(t *testing.T) {
	full := New(testSeed, MaxPlayers)
	s := full.keepSite()
	base := keep.MustShipped().Base()
	for _, c := range [][3]int{{-79, 40, -20}, {0, 202, -88 - 27}, {0, -1, 0}, {0, 1, 0}, {140, -1, 0}} {
		for player := 1; player <= MaxPlayers+1; player++ {
			if full.MayEdit(player, s.X+c[0], base+c[1], s.Z+c[2]) {
				t.Fatalf("player %d may edit the Keep at %v", player, c)
			}
		}
	}
}

// Restamp makes the heart again as the land makes it now: a world saved
// with another Keep, or none, gets this one. What players built outside the
// heart stays.
func TestRestampMakesTheHeartAgain(t *testing.T) {
	l := New(testSeed, 2)
	w := l.Generate()
	s := l.keepSite()
	base := keep.MustShipped().Base()
	// An older Keep: a hole in the Great Hall's wall, a block that is not
	// the Keep's, and a chipped one.
	for y := base; y < base+20; y++ {
		w.Set(s.X-79, y, s.Z-20, world.Air)
	}
	w.Set(s.X, base+5, s.Z, world.Brick)
	if w.Carve(s.X-30, base-1, s.Z+60, func(sx, sy, sz int) bool { return sy > 3 }) == 0 {
		t.Fatal("the test could not chip the Crag")
	}
	// A player's tower on their own land.
	px, pz := l.Grid().Centre(hexgrid.Place(1))
	tx, tz := int(px)+20, int(pz)
	ty := l.Ground(tx, tz)
	for y := ty; y < ty+6; y++ {
		w.Set(tx, y, tz, world.Brick)
	}
	x0, z0, x1, z1 := l.Restamp(w)
	if x0 > s.X-300 || x1 < s.X+300 || z0 > s.Z-300 || z1 < s.Z+300 {
		t.Errorf("Restamp gave the box %d,%d to %d,%d, not the Heart's", x0, z0, x1, z1)
	}
	fresh := l.Generate()
	for y := ty; y < ty+6; y++ {
		fresh.Set(tx, y, tz, world.Brick)
	}
	if !w.Same(fresh) {
		t.Error("after Restamp the world is not the land's with the player's tower")
	}
}

// The Spire's top can be seen over the curtain from where player 1 starts,
// due south of the Keep and facing its gate (docs/keep.md "Built so far"):
// lines from the keeper's eye to the top of the Spire's middle reach the
// Spire before any other block.
func TestTheSpireIsSeenFromPlayerOnesStart(t *testing.T) {
	l := New(testSeed, 1)
	w := l.Generate()
	p, s := keep.MustShipped(), l.keepSite()
	var spire keep.Tower
	for _, tw := range p.Towers {
		if tw.Name == "spire" {
			spire = tw
		}
	}
	g := l.Grid()
	hx, hz := g.Centre(hexgrid.Hex{})
	x, z := g.Centre(hexgrid.Place(1))
	d := math.Hypot(hx-x, hz-z)
	x, z = x+(hx-x)/d*9, z+(hz-z)/d*9 // where the server starts player 1
	eye := [3]float64{x, float64(l.Ground(int(x), int(z))) + physics.EyeHeight, z}
	ax, az := float64(s.X+spire.At[0]), float64(s.Z+spire.At[1])
	seen := 0
	for y := p.Base() + p.Top() - 1; y > p.Base(); y-- {
		dir := [3]float64{ax - eye[0], float64(y) + 0.5 - eye[1], az - eye[2]}
		n := math.Sqrt(dir[0]*dir[0] + dir[1]*dir[1] + dir[2]*dir[2])
		for i := range dir {
			dir[i] /= n
		}
		hit, _, ok := view.Pick(w, eye, dir, n+1)
		if !ok || math.Hypot(float64(hit[0])+0.5-ax, float64(hit[2])+0.5-az) > float64(spire.Radius)+1 {
			break
		}
		seen++
	}
	if seen < 6 {
		t.Errorf("from player 1's start %d blocks of the Spire's top are seen, want at least 6 (3 m)", seen)
	}
	t.Logf("from player 1's start, %.0f blocks away, the top %d blocks of the Spire are seen", math.Hypot(ax-x, az-z), seen)
}
