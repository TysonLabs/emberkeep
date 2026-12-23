package physics

import (
	"math"
	"math/rand/v2"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/world"
)

// put makes a block of the small cubes for which has says true, each of the
// type that of gives.
func put(t *testing.T, w *world.World, x, y, z int, has func(sx, sy, sz int) bool, of func(sx, sy, sz int) world.BlockID) {
	t.Helper()
	c := new(world.Cubes)
	for sy := range world.Parts {
		for sz := range world.Parts {
			for sx := range world.Parts {
				if has(sx, sy, sz) {
					*c.At(sx, sy, sz) = of(sx, sy, sz)
				}
			}
		}
	}
	if !w.PutCubes(x, y, z, c) {
		t.Fatal("the cubes were refused")
	}
}

func stripes(sx, sy, sz int) world.BlockID {
	return []world.BlockID{world.Planks, world.Brick, world.Plaster}[(sx+sy+sz)%3]
}

// A mixed block with every cube is as solid as a whole block: a body stands
// on it, climbs one, and is stopped flush by two.
func TestAFullMixedBlockIsAsSolidAsAWholeOne(t *testing.T) {
	w := arena()
	all := func(_, _, _ int) bool { return true }
	for z := 60; z < 70; z++ {
		put(t, w, 66, ground, z, all, stripes)
		put(t, w, 67, ground, z, all, stripes)
		for y := ground; y < ground+4; y++ {
			put(t, w, 68, y, z, all, stripes)
		}
	}
	p := Spawn(w, 64, 64.5)
	run(t, w, &p, Input{Forward: 1}, 90)
	if !near(p.Pos[1], ground+1) || !p.OnGround || math.Abs(p.Pos[0]+HalfWidth-68) > 0.01 {
		t.Errorf("the body is at %v, want on the step and against the wall", p.Pos)
	}
	if s := Spawn(w, 66.5, 64.5); !near(s.Pos[1], ground+1) {
		t.Errorf("a body put on mixed blocks stands at %.3f", s.Pos[1])
	}
}

// A mixed block with gaps stops a body where its cubes are: she stands at
// the height of the lower slab and goes under the upper one.
func TestAMixedBlockWithGapsStopsABodyWhereItsCubesAre(t *testing.T) {
	w := arena()
	for z := 60; z < 70; z++ {
		for x := 66; x < 80; x++ {
			put(t, w, x, ground, z, func(_, sy, _ int) bool { return sy < 3 }, stripes)
			// Room for a body and no more: 2.95 blocks over the slab's top.
			put(t, w, x, ground+3, z, func(_, sy, _ int) bool { return sy >= 3 }, stripes)
		}
	}
	p := Spawn(w, 64, 64.5)
	run(t, w, &p, Input{Forward: 1}, 60)
	if math.Abs(p.Pos[1]-(ground+3.0/8)) > 1e-6 || p.Pos[0] < 68 {
		t.Errorf("between the slabs the body is at %v", p.Pos)
	}
	run(t, w, &p, Input{Jump: true}, 5)
	if p.Pos[1]+Height > ground+3+3.0/8+1e-6 {
		t.Errorf("a jump took the head to %.3f, into the slab", p.Pos[1]+Height)
	}
}

// What the cubes are of makes no difference, and nor does a fitting: over
// rough ground of the same shape a body goes the same way to the last bit,
// and is never inside a cube.
func TestABodyMeetsTheShapeAndNotTheTypes(t *testing.T) {
	r := rand.New(rand.NewPCG(5, 459))
	for trial := range 12 {
		plain, mixed := arena(), arena()
		for range 160 {
			x, y, z := 58+r.IntN(14), ground+r.IntN(3), 58+r.IntN(14)
			salt, tall := r.IntN(8), 1+r.IntN(8)
			has := func(sx, sy, sz int) bool { return sy < tall && (sx+salt*sz)%5 != 0 }
			put(t, plain, x, y, z, has, func(_, _, _ int) world.BlockID { return world.Stone })
			put(t, mixed, x, y, z, has, stripes)
			mixed.AddFitting(x, y, z, world.Fitting{ID: 7, At: [3]uint8{0, 15, 0}})
			mixed.AddFitting(x, y+1, z, world.Fitting{ID: world.LitFitting})
		}
		a, b := Spawn(plain, 64.5, 64.5), Spawn(mixed, 64.5, 64.5)
		for tick := range 600 {
			in := Input{Forward: 1, Yaw: float64(tick/40) * 1.3, Jump: tick%50 < 4, Sprint: tick%3 == 0, Roll: tick%130 == 0}
			a.Step(plain, in)
			b.Step(mixed, in)
			if a != b {
				t.Fatalf("trial %d, tick %d: %+v on one type and %+v on several", trial, tick, a, b)
			}
			if blocked(mixed, b.Pos) {
				t.Fatalf("trial %d, tick %d: inside a cube at %v", trial, tick, b.Pos)
			}
		}
	}
}
