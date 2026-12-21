package keep

import (
	"testing"

	"github.com/TysonLabs/emberkeep/internal/world"
)

// The Keep is built of its own blocks (K3): none of the land's plain
// stone, and every one of the Keep's blocks somewhere in it.
func TestTheKeepIsBuiltOfItsOwnStone(t *testing.T) {
	p := MustShipped()
	used := map[world.BlockID]int{}
	p.spans(func(x, z, y0, y1 int, b world.BlockID) { used[b]++ })
	if used[world.Stone] > 0 {
		t.Errorf("%d spans of the land's plain stone", used[world.Stone])
	}
	for _, b := range []world.BlockID{world.KeepStone, world.KeepStonePale, world.KeepStoneDark, world.Slate, world.RoofTile, world.Ivy, world.Iron, world.Banner, world.CragRock, world.CragRockDark, world.Flagstone, world.EmberOre, world.LitWindow, world.Lantern, world.Embers, world.Grass} {
		if used[b] == 0 {
			t.Errorf("no %s in the Keep", b.String())
		}
	}
}

// Only the faces of the stone change: a face has darker courses at its
// foot (and ivy here and there), while inside, a wall is one block from
// its foot to its walk.
func TestOnlyTheFacesChange(t *testing.T) {
	w := MustShipped().Walls[0] // the curtain
	cols := map[[2]int][]world.BlockID{}
	w.spans(func(x, z, y0, y1 int, b world.BlockID) {
		if y0 < w.Height && y1 > 0 {
			cols[[2]int{x, z}] = append(cols[[2]int{x, z}], b)
		}
	})
	// The south side runs along z 200, 10 thick: z 195 to 204.
	inside := cols[[2]int{60, 200}]
	if len(inside) != 1 || inside[0] != world.KeepStone {
		t.Errorf("inside the wall: %v, want one span of keep stone", inside)
	}
	feet, ivy := 0, 0
	for x := -100; x < 100; x++ {
		f := cols[[2]int{x, 204}]
		if len(f) == 0 {
			continue
		}
		switch f[0] {
		case world.KeepStoneDark:
			feet++
		case world.Ivy:
			ivy++
		}
	}
	if feet == 0 || ivy == 0 {
		t.Errorf("of the wall's face columns, %d have dark feet and %d ivy; want some of each", feet, ivy)
	}
}

func TestTheLookOfTheShippedKeep(t *testing.T) {
	p := MustShipped()
	w := stamped(t, p)
	base := p.Base()
	at := func(x, y, z int) world.BlockID { return w.At(middle+x, base+y, middle+z) }
	highest := func(x, z int) int {
		for y := world.WorldSizeY - 1; y >= 0; y-- {
			if w.At(middle+x, y, middle+z) != world.Air {
				return y + 1 - base
			}
		}
		return 0
	}
	// A deep window slit: open at the face, lit a block back. The middle
	// east tower (at 146, -50, radius 14, on the middle ward 32 up): its
	// west face, the first row of slits 10 over its base.
	if at(132, 32+10, -50) != world.Air || at(133, 32+10, -50) != world.LitWindow || at(133, 32+9, -50) == world.LitWindow {
		t.Errorf("the slit: face %s, behind %s", at(132, 42, -50).String(), at(133, 42, -50).String())
	}
	// The Great Hall's windows are lit too: stained glass since K6.
	lit := 0
	for x := -50; x < 50; x++ {
		if at(x, 64+16, -11) == world.Air && at(x, 64+16, -12) == world.StainedGlass {
			lit++
		}
	}
	if lit == 0 {
		t.Error("no stained glass set back in the Great Hall's south wall")
	}
	// A turret at the east tower's south-east corner rises over its top
	// (96) with a cone and stands on corbels jutting past its face.
	if top := highest(243, 12); top <= 96+10 {
		t.Errorf("the east tower's turret peaks at %d, want over %d", top, 96+10)
	}
	if at(243, 100, 12) == world.Air || at(246, 100, 15) == world.Air {
		t.Error("no turret at the east tower's corner")
	}
	// The east tower's banner hangs outside its east face, from an iron rod.
	if at(251, 87, 0) != world.Banner || at(251, 88, 0) != world.Iron {
		t.Errorf("the east tower's banner: %s under %s", at(251, 87, 0).String(), at(251, 88, 0).String())
	}
	// The Heartfire's crown: embers in the Spire's brazier, iron round it.
	if at(0, 64+135, -90) != world.Embers || at(8, 64+135, -90) != world.Iron {
		t.Errorf("the crown: %s, %s", at(0, 199, -90).String(), at(8, 199, -90).String())
	}
	// Cones of slate on the outer rings and red tile on the citadel, an
	// iron spike on each tip.
	if at(231, 100, 0) != world.Slate || at(88, 64+84+4, -76) != world.RoofTile || at(0, 64+56+4, -38) != world.RoofTile {
		t.Error("the roofs are not slate and red tile")
	}
	if b := at(231, highest(231, 0)-1, 0); b != world.Iron {
		t.Errorf("the east tower's tip is %s, want iron", b.String())
	}
	// The Crag: grass on top, and a cliff of rock in two shades with
	// seams of ember.
	if at(0, -1, 0) != world.Grass {
		t.Errorf("the Crag's top is %s", at(0, -1, 0).String())
	}
	cliff := map[world.BlockID]int{}
	for y := -140; y < -16; y++ {
		for x := -262; x < 262; x++ {
			for z := 0; z < 262; z += 7 {
				if (2*x+1)*(2*x+1)+(2*z+1)*(2*z+1) > 4*250*250 {
					cliff[at(x, y, z)]++
				}
			}
		}
	}
	for _, b := range []world.BlockID{world.CragRock, world.CragRockDark, world.EmberOre} {
		if cliff[b] == 0 {
			t.Errorf("no %s in the Crag's cliff", b.String())
		}
	}
	// The climb is paved, and lanterns stand on the Causeway's parapet.
	if at(0, -89, 261) != world.Flagstone {
		t.Errorf("the lower gate terrace's floor is %s", at(0, -89, 261).String())
	}
	lanterns := 0
	for z := 262; z < 318; z++ {
		for x := -6; x < 6; x++ {
			for y := -112; y < -80; y++ {
				if at(x, y, z) == world.Lantern {
					lanterns++
				}
			}
		}
	}
	if lanterns < 4 {
		t.Errorf("%d lanterns on the Causeway, want 4 or more", lanterns)
	}
}

// The Crag is a mountain, not a cylinder: its cliff stands in and out with
// the way round and the height, but stays smooth where the roads climb;
// scree lies at its foot, trees stand on its lip, and three waterfalls
// fall into pools on the Chasm's floor.
func TestTheCragIsAMountain(t *testing.T) {
	p := MustShipped()
	w := stamped(t, p)
	base, r := p.Base(), p.Crag.Radius
	at := func(x, y, z int) world.BlockID { return w.At(middle+x, base+y, middle+z) }
	// How far out the cliff stands due east of north-east, at a height.
	edge := func(y int, dirX, dirZ int) int {
		for d := r + cragOut + 1; d > 0; d-- {
			if at(d*dirX, y, d*dirZ).Solid() {
				return d
			}
		}
		return 0
	}
	seen := map[int]bool{}
	for y := -130; y < -10; y += 6 {
		seen[edge(y, 0, -1)] = true // due north
	}
	if len(seen) < 4 {
		t.Errorf("due north the cliff stands at %d distances over 120 blocks of height, want 4 or more", len(seen))
	}
	// Under the climb, between the Causeway and the west guardian's
	// pedestal, over the scree, it is smooth: the Crag's radius.
	for y := -126; y < -90; y += 6 {
		e := 0
		for z := r + cragOut + 1; z > 0; z-- {
			if at(-10, y, z).Solid() {
				e = z
				break
			}
		}
		if want := 261; e != want {
			t.Errorf("under the climb at %d the cliff is at z %d, want %d", y, e, want)
		}
	}
	lip := r + cragOut + 2
	falls := 0
	for _, c := range [][2]int{{0, -lip - 1}, {lip, 0}, {-lip - 1, 0}} {
		if at(c[0], -40, c[1]) == world.Falling && at(c[0], p.Chasm.Floor, c[1]) == world.Water {
			falls++
		}
	}
	if falls != 3 {
		t.Errorf("%d waterfalls into pools, want 3", falls)
	}
	trees, scree := 0, 0
	for x := -r; x < r; x++ {
		for z := -r; z < r; z++ {
			if at(x, 0, z) == world.Log {
				trees++
			}
		}
	}
	for x := -lip; x < lip; x++ {
		if at(x, p.Chasm.Floor+4, -lip+8) != world.Air {
			scree++
		}
	}
	if trees < 4 || scree == 0 {
		t.Errorf("%d trees on the lip and %d columns of scree to the north, want 4 or more and some", trees, scree)
	}
}

// Every block of grass the Keep lays stands on one of the Keep's own
// blocks, so wildlife knows it for the Keep's and leaves it be
// (wildlife.Terrain.Column): no seam of ember ore lies right under it.
func TestTheKeepsGrassStandsOnItsRock(t *testing.T) {
	p := MustShipped()
	w := stamped(t, p)
	reach, grass := p.Reach(), 0
	for x := middle - reach; x < middle+reach; x++ {
		for z := middle - reach; z < middle+reach; z++ {
			for y := p.Base() - p.Crag.Height - 80; y < p.Base(); y++ {
				if w.At(x, y, z) == world.Grass {
					grass++
					if u := w.At(x, y-1, z); !u.Keep() {
						t.Fatalf("grass at %d %d %d stands on %v", x-middle, y-p.Base(), z-middle, u)
					}
				}
			}
		}
	}
	if grass == 0 {
		t.Fatal("no grass on the Crag")
	}
}
