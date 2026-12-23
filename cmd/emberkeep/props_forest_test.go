package main

import (
	"reflect"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/detail"
	"github.com/TysonLabs/emberkeep/internal/world"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
)

// forestWood gives a level lawn 64 blocks square, half of it (x under 32)
// with a roof of leaves ten blocks up, and the floor over it.
func forestWood(t *testing.T) (*world.World, *forest) {
	t.Helper()
	w := new(world.World)
	for z := 0; z < 64; z++ {
		for x := 0; x < 64; x++ {
			w.Set(x, 20, z, world.Grass)
			if x < 32 {
				w.Set(x, 31, z, world.Leaves)
			}
		}
	}
	lib, err := detail.ShippedPieces()
	if err != nil {
		t.Fatal(err)
	}
	return w, newForest(w, lib, func() detail.Quality { return detail.High }, nil)
}

func TestTheForestFloorLiesUnderLeavesOnly(t *testing.T) {
	w, f := forestWood(t)
	under := append(f.plan(0, 0), f.plan(0, 1)...)
	if len(under) < 100 {
		t.Fatalf("%d things on 2,048 blocks of floor, want a wood's floor", len(under))
	}
	if open := append(f.plan(1, 0), f.plan(1, 1)...); len(open) != 0 {
		t.Errorf("%d things on the open lawn, the first %+v", len(open), open[0])
	}
	for _, th := range under {
		if th.y != 20 || w.At(th.x, th.y, th.z) != world.Grass || pick(world.Grass, th.x, th.z) != nil {
			t.Errorf("%+v does not lie on free grass", th)
		}
	}
	// Fell the wood, pave it, or build a floor under the leaves: nothing lies there.
	for name, change := range map[string]func(x, z int){
		"felled":   func(x, z int) { w.Set(x, 31, z, world.Air) },
		"paved":    func(x, z int) { w.Set(x, 31, z, world.Leaves); w.Set(x, 20, z, world.Planks) },
		"built on": func(x, z int) { w.Set(x, 20, z, world.Grass); w.Set(x, 25, z, world.Planks) },
	} {
		for z := 0; z < 32; z++ {
			for x := 0; x < 32; x++ {
				w.Set(x, 20, z, world.Grass)
				w.Set(x, 25, z, world.Air)
				w.Set(x, 31, z, world.Leaves)
				change(x, z)
			}
		}
		if got := f.plan(0, 0); len(got) != 0 {
			t.Errorf("%s: %d things still lie there", name, len(got))
		}
	}
	// Nothing in the mist.
	_, f = forestWood(t)
	f.grows = func(x, z int) bool { return z >= 16 }
	for _, th := range f.plan(0, 0) {
		if th.z < 16 {
			t.Fatalf("%+v lies on fogged land", th)
		}
	}
}

func TestTheForestFloorIsTheSameEveryTime(t *testing.T) {
	_, a := forestWood(t)
	_, b := forestWood(t)
	pa, ca := a.sculpt(a.plan(0, 0))
	pb, cb := b.sculpt(b.plan(0, 0))
	if len(pa) == 0 || !reflect.DeepEqual(pa, pb) || !reflect.DeepEqual(ca, cb) {
		t.Errorf("two floors of the same wood differ, or are empty (%d numbers)", len(pa))
	}
}

// forestPatchFaces is the most faces one patch of floor may have.
const forestPatchFaces = 12_000

func TestTheForestFloorOfTheRealWoods(t *testing.T) {
	land := worldgen.New(1, 1)
	w := land.Generate()
	lib, err := detail.ShippedPieces()
	if err != nil {
		t.Fatal(err)
	}
	f := newForest(w, lib, func() detail.Quality { return detail.High }, nil)
	most, count := 0, map[string]int{}
	for pz := 38; pz <= 47; pz++ { // the Heartwood and player 1's land
		for px := 24; px <= 31; px++ {
			things := f.plan(px, pz)
			pos, _ := f.sculpt(things)
			most = max(most, len(pos)/18)
			for _, th := range things {
				count[th.piece]++
				if lib.Piece(th.piece) == nil {
					t.Fatalf("%q is not in data/pieces", th.piece)
				}
				if w.At(th.x, th.y+1, th.z) != world.Air {
					t.Errorf("%+v is inside a block", th)
				}
				if th.piece == "trees_fallen_log" {
					for i := -2; i < 2; i++ {
						x, z := th.x+i, th.z
						if th.turn&1 == 1 {
							x, z = th.x, th.z+i
						}
						if w.At(x, th.y, z) != world.Grass || w.At(x, th.y+1, z) != world.Air {
							t.Errorf("a fallen log at %d, %d does not lie flat on the floor", th.x, th.z)
						}
					}
				}
			}
		}
	}
	t.Logf("at most %d faces a patch; %v", most, count)
	if most > forestPatchFaces {
		t.Errorf("a patch of floor has %d faces, over %d", most, forestPatchFaces)
	}
	for _, name := range []string{"trees_fallen_log", "trees_stump", "trees_fern", "trees_bluebells", "trees_acorns", "trees_glowcaps", "trees_sapling"} {
		if count[name] == 0 {
			t.Errorf("no %s in 80 patches of woods", name)
		}
	}
}

// With Detail at Low or Off no floor is drawn, and what was made is let go.
func TestTheForestFloorFollowsTheDetailSetting(t *testing.T) {
	_, f := forestWood(t)
	for q, want := range map[detail.Quality]bool{detail.Off: false, detail.Low: false, detail.Medium: true, detail.High: true, detail.Ultra: true} {
		f.quality = func() detail.Quality { return q }
		if f.shown() != want {
			t.Errorf("at %v the floor is shown: %v, want %v", q, !want, want)
		}
	}
	f.quality = func() detail.Quality { return detail.Off }
	f.patches[[2]int{0, 0}] = &forestPatch{}
	f.trim(5, 5)
	if len(f.patches) != 0 {
		t.Error("the floor was kept with Detail off")
	}
}

// An edit has the patch over it sculpted again, and no other.
func TestAnEditSculptsItsForestFloorAgain(t *testing.T) {
	_, f := forestWood(t)
	f.patches[[2]int{0, 0}], f.patches[[2]int{1, 0}] = &forestPatch{}, &forestPatch{}
	f.forget([][3]int{{0, 1, 0}})
	if !f.patches[[2]int{0, 0}].stale || f.patches[[2]int{1, 0}].stale {
		t.Error("want the edited patch stale and its neighbour not")
	}
}
