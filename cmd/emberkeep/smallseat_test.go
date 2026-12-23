package main

import (
	"testing"

	"github.com/TysonLabs/emberkeep/internal/detail"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/world"
)

const testBear = 11 // Rag Bear

// putSmall stands a small thing on the game's floor with its front to the
// player at -x, and gives its voxels.
func putSmall(t *testing.T, g *game, floor [3]int, id int) detail.FittingShape {
	t.Helper()
	spec := smallKinds().Spec(world.FittingID(id))
	home, f := besides(spec, [3]int{(floor[0] - 2) * world.Voxels, floor[1] * world.Voxels, floor[2] * world.Voxels}, [3]int{0, 1, 0},
		world.Fitting{ID: spec.ID, Turn: 1})
	if !g.valley.AddFitting(home[0], home[1], home[2], f) {
		t.Fatalf("no %s", spec.Name)
	}
	return smallShape(spec, home, f)
}

// A toy goes on the part of a chair or a bed that is pointed at, at that
// part's height, and not on the floor behind it nor up at the height of the
// highest part (#459).
func TestAToySitsOnTheSeatThatIsPointedAt(t *testing.T) {
	for _, c := range []struct {
		name string
		id   int
		// at is what is pointed at, in voxels from the piece's box, with its
		// front at x 0; up is the heights it may sit at.
		at [3]float64
		up []int
	}{
		{"Chair seat", 60, [3]float64{5, 13, 6.5}, []int{13}},
		{"Chair back", 60, [3]float64{11.5, 20, 6.5}, []int{12, 13}},
		{"Armchair seat", 61, [3]float64{10, 14, 14}, []int{15}}, // on the open book there
		{"Blue Bed", 58, [3]float64{25, 11, 12}, []int{10, 11}},
		{"Table", 59, [3]float64{8, 18, 17}, []int{18}},
	} {
		for view, eye := range map[string][3]float64{"front": {-7, 3.2, 0.5}, "above": {-2.5, 6, 0.4}} {
			t.Run(c.name+" from "+view, func(t *testing.T) {
				g, floor, link := smallGame(t, testBear)
				on := putSmall(t, g, floor, c.id)
				lo, hi := on.Lo, on.Hi
				var to [3]float64
				for a := range to {
					to[a] = (float64(lo[a]) + c.at[a]) / world.Voxels
				}
				g.point(atf(floor, eye[0], eye[1], eye[2]), to)
				p, ok := g.smallSpot()
				if !ok || p.why != "" {
					t.Fatalf("it does not go there: %v %q", ok, p.why)
				}
				l, h := p.spec.Box(p.home, p.f)
				up := false
				for _, y := range c.up {
					up = up || l[1]-lo[1] == y
				}
				if !up {
					t.Errorf("it sits %d voxels up, want %v", l[1]-lo[1], c.up)
				}
				if l[0] >= hi[0] || h[0] <= lo[0] || l[2] >= hi[2] || h[2] <= lo[2] {
					t.Errorf("it is at %v to %v, beside the piece at %v to %v", l, h, lo, hi)
				}
				// None of it is in the chair's back.
				if c.id == 60 {
					for x := l[0]; x < h[0]; x++ {
						for y := l[1]; y < h[1]; y++ {
							for z := l[2]; z < h[2]; z++ {
								if on.Solid([3]int{x, y, z}) {
									t.Fatalf("it is in the chair at %d %d %d", x-lo[0], y-lo[1], z-lo[2])
								}
							}
						}
					}
				}
				if e := g.placeSmall(); e.Changed != 1 || len(link.asked) != 1 || link.asked[0] != proto.Request(proto.PlaceFitting{Cell: p.home, Fitting: p.f}) {
					t.Fatalf("placed %+v, asked %#v", e, link.asked)
				}
				// The toy is what is pointed at then, so a left click takes it
				// and not what it sits on.
				for a := range to {
					to[a] = float64(l[a]+h[a]) / 2 / world.Voxels
				}
				g.point(g.rayFrom, to)
				if s, ok := g.smallFirst(); !ok || s.f.ID != testBear {
					t.Errorf("pointed at the bear, %+v is first", s)
				}
			})
		}
	}
}
