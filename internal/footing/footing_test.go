package footing

import (
	"math"
	"math/rand/v2"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// land gives a world whose ground at x, z is height(x, z), over a small
// piece of it round the column 50, 50.
func land(height func(x, z int) int) *world.World {
	w := &world.World{}
	for x := 20; x < 80; x++ {
		for z := 20; z < 80; z++ {
			for y := range height(x, z) {
				w.Set(x, y, z, world.Stone)
			}
		}
	}
	return w
}

func circle(at [3]float64, r float64) combat.Area {
	return combat.Area{Form: combat.Circle, At: at, Radius: r}
}

// round gives a circle's outline.
func round(at [3]float64, r float64, n int) (out []Point) {
	for i := range n {
		s, c := math.Sincos(2 * math.Pi * float64(i) / float64(n))
		out = append(out, Point{at[0] + r*c, at[2] + r*s})
	}
	return out
}

func lay(w *world.World, at [3]float64, r float64) *Patch {
	return Lay(w, at, Point{at[0] - r, at[2] - r}, Point{at[0] + r, at[2] + r})
}

// The fault of #506: on a slope of one in one a body at the far end of a
// long shape is on it, and the flat rule passes it by.
func TestAShapeReachesABodyUpAndDownASlope(t *testing.T) {
	w := land(func(x, _ int) int { return x })
	at := [3]float64{50.5, 50, 50.5}
	for _, side := range []float64{-1, 1} {
		a := combat.Area{Form: combat.Strip, At: at, Length: 12, Width: 2}
		if side < 0 {
			a.Facing = math.Pi
		}
		x := 50.5 + 8*side
		body := [3]float64{x, math.Floor(x), 50.5}
		if a.Inside(body, 0.3) {
			t.Fatal("the flat rule reaches it already: the test shows nothing")
		}
		if !Inside(w, a, body, 0.3) {
			t.Errorf("a body at %v on the slope is in the shape, and was not hit", body)
		}
		body[1] += Step + 1
		if Inside(w, a, body, 0.3) {
			t.Errorf("a body %v high over the slope was hit", Step+1)
		}
	}
}

func TestAShapeDoesNotClimbAWallOrFallDownACliff(t *testing.T) {
	w := land(func(x, _ int) int {
		switch {
		case x == 53 || x == 54:
			return 18 // a wall 8 high, with ground behind it
		case x < 47:
			return 4 // a cliff 6 deep
		}
		return 10
	})
	k := From(w, [3]float64{50.5, 10, 50.5})
	for _, c := range []struct {
		x    int
		h    float64
		on   bool
		what string
	}{
		{50, 10, true, "the middle"}, {52, 10, true, "the wall's foot"}, {53, 0, false, "the wall's top"},
		{56, 10, true, "behind the wall"}, {47, 10, true, "the cliff's edge"}, {46, 0, false, "under the cliff"},
	} {
		h, on := k.Column(c.x, 50)
		if on != c.on || on && h != c.h {
			t.Errorf("%s: %v %v, want %v %v", c.what, h, on, c.h, c.on)
		}
	}
	// A body half over the cliff's edge stands on the ground above.
	if !Inside(w, circle([3]float64{50.5, 10, 50.5}, 4), [3]float64{46.9, 10, 50.5}, 0.3) {
		t.Error("a body that hangs over the edge by half was passed by")
	}
	if Inside(w, circle([3]float64{50.5, 10, 50.5}, 6), [3]float64{45.5, 4, 50.5}, 0.3) {
		t.Error("a body under the cliff was hit")
	}
}

// Indoors: a roof overhead and the floor under this one stay out of it, and
// the floor's edge is the shape's.
func TestAShapeStaysOnItsFloor(t *testing.T) {
	w := land(func(_, _ int) int { return 10 })
	for x := 45; x < 60; x++ {
		for z := 45; z < 60; z++ {
			w.Set(x, 16, z, world.Planks)
			w.Set(x, 24, z, world.Planks)
		}
	}
	for _, c := range [][2]float64{{10, 10}, {17, 17}, {25, 25}} {
		k := From(w, [3]float64{50.5, c[0], 50.5})
		if h, on := k.Column(52, 52); !on || h != c[1] {
			t.Errorf("a shape at %v lies at %v %v", c[0], h, on)
		}
	}
	k := From(w, [3]float64{50.5, 17, 50.5})
	if h, on := k.Column(44, 50); on {
		t.Errorf("past the floor's edge it lies at %v, 7 below", h)
	}
}

// With no ground under its middle a shape is flat at its own height, as it
// was before.
func TestAShapeHighInTheAirIsFlat(t *testing.T) {
	w := land(func(_, _ int) int { return 10 })
	at := [3]float64{50.5, 30, 50.5}
	if !Inside(w, circle(at, 3), [3]float64{51.5, 31, 50.5}, 0.3) || Inside(w, circle(at, 3), [3]float64{51.5, 34, 50.5}, 0.3) {
		t.Error("a shape in the air does not reach as high and as low as before")
	}
	n := 0
	lay(w, at, 3).Cut(round(at, 3, 24), 0.05, func(p [][3]float64) {
		n++
		if p[0][1] != 30.05 {
			t.Errorf("drawn at %v", p[0][1])
		}
	})
	if n != 1 {
		t.Errorf("%d pieces", n)
	}
}

// rough is a land of slopes, steps, walls, pits and chipped blocks, the
// same for the same seed.
func rough(seed uint64) *world.World {
	r := rand.New(rand.NewPCG(seed, 5))
	bx, bz := r.Float64()*1.5-0.7, r.Float64()*1.5-0.7
	odd := map[[2]int]int{}
	for range 60 {
		odd[[2]int{40 + r.IntN(22), 40 + r.IntN(22)}] = r.IntN(14) - 6
	}
	delete(odd, [2]int{50, 50})
	h := func(x, z int) int {
		return max(1, 60+int(bx*float64(x-50)+bz*float64(z-50))+odd[[2]int{x, z}])
	}
	w := land(h)
	for range 60 {
		x, z, n := 40+r.IntN(22), 40+r.IntN(22), r.IntN(8)
		w.Carve(x, h(x, z)-1, z, func(sx, sy, sz int) bool { return sy > (sx+sz+n)%8 })
	}
	return w
}

// What is drawn is what is hit: over a rough land, a place on the ground is
// under the drawn shape exactly when a small body that stands there is hit,
// and the shape there is as high as the ground.
func TestWhatIsDrawnIsWhatIsHit(t *testing.T) {
	for seed := range uint64(12) {
		w := rough(seed)
		k := From(w, [3]float64{50.5, 62, 50.5})
		if !k.on {
			t.Fatalf("seed %d: no ground at the middle", seed)
		}
		at := [3]float64{50.5, k.h, 50.5}
		const reach, lift = 6.0, 0.05
		p := lay(w, at, reach+0.5)
		type tri [3][3]float64
		var tris []tri
		p.Cut(round(at, reach, 90), lift, func(o [][3]float64) {
			for i := 1; i+1 < len(o); i++ {
				tris = append(tris, tri{o[0], o[i], o[i+1]})
			}
		})
		r := rand.New(rand.NewPCG(seed, 9))
		hits := 0
		for range 3000 {
			x, z := 50.5+(r.Float64()*2-1)*reach, 50.5+(r.Float64()*2-1)*reach
			if math.Abs(math.Hypot(x-50.5, z-50.5)-reach) < 0.02 {
				continue // the outline has corners, the circle none
			}
			drawn, y := 0, 0.0
			for _, q := range tris {
				if q[0][1] == q[1][1] && q[1][1] == q[2][1] && holds(q, x, z) {
					drawn, y = drawn+1, q[0][1]-lift
				}
			}
			feet, stands := standsAt(w, p, x, z)
			hit := stands && Inside(w, circle(at, reach), [3]float64{x, feet, z}, 0)
			if hit != (drawn == 1) || drawn > 1 {
				t.Fatalf("seed %d at %v, %v: hit %v, drawn %d times", seed, x, z, hit, drawn)
			}
			if hit {
				hits++
				if math.Abs(y-feet) > 1e-9 {
					t.Fatalf("seed %d at %v, %v: drawn at %v over ground at %v", seed, x, z, y, feet)
				}
			}
		}
		if hits < 500 {
			t.Errorf("seed %d: only %d places hit: the land shows too little", seed, hits)
		}
	}
}

// standsAt gives the ground at a point by looking at the pieces of the
// world themselves, down from the column's ground, to check the patch by.
func standsAt(w *world.World, p *Patch, x, z float64) (float64, bool) {
	bx, bz := int(math.Floor(x)), int(math.Floor(z))
	h, on := p.walk.Column(bx, bz)
	if !on {
		return 0, false
	}
	sx, sz := int((x-float64(bx))*8), int((z-float64(bz))*8)
	for s := int(math.Round(h*8)) - 1; float64(s+1)/8 >= h-Step; s-- {
		if w.HasPiece(bx, s>>3, bz, sx, s&7, sz) {
			return float64(s+1) / 8, true
		}
	}
	return 0, false
}

func holds(q [3][3]float64, x, z float64) bool {
	var left, right bool
	for i := range q {
		a, b := q[i], q[(i+1)%3]
		d := (b[0]-a[0])*(z-a[2]) - (b[2]-a[2])*(x-a[0])
		left, right = left || d > 0, right || d < 0
	}
	return left != right
}

// On a stair the shape runs down the front of each step, in front of the
// stone, so its edge has no gap seen from below.
func TestAShapeRunsDownTheSidesOfSteps(t *testing.T) {
	w := land(func(x, _ int) int { return x - 40 })
	at := [3]float64{50.5, 11, 50.5}
	p := lay(w, at, 3)
	sides := 0
	p.Cut([]Point{{48.5, 50.2}, {48.5, 50.4}, {52.5, 50.4}, {52.5, 50.2}}, 0.05, func(o [][3]float64) {
		lo, hi := o[0], o[2]
		if lo[1] == hi[1] {
			return
		}
		sides++
		if math.Abs(hi[1]-lo[1]-1) > 1e-9 || !(lo[0] < hi[0]) {
			t.Errorf("a side from %v to %v", lo, hi)
		}
	})
	if sides != 4 {
		t.Errorf("%d sides of steps, want 4", sides)
	}
	// A wall's side stays bare.
	w = land(func(x, _ int) int { return 10 + 2*min(1, max(0, x-51)) })
	lay(w, [3]float64{50.5, 10, 50.5}, 3).Cut(round([3]float64{50.5, 10, 50.5}, 3, 24), 0.05, func(o [][3]float64) {
		if o[0][1] != o[2][1] {
			t.Error("the shape runs up a side two blocks high")
		}
	})
}

func TestASkillIsPutDownOnTheSlope(t *testing.T) {
	w := land(func(x, _ int) int { return x })
	from := [3]float64{50.5, 50, 50.5}
	if at, ok := Put(w, from, 60.2, 50.5); !ok || at != [3]float64{60.2, 60, 50.5} {
		t.Errorf("put down at %v %v", at, ok)
	}
}

// Put down past a cliff's edge it falls to the ground below, not to hang in
// the air, and in a wall it stays with who put it down.
func TestASkillPutPastAnEdgeFalls(t *testing.T) {
	w := land(func(x, _ int) int { return []int{20, 10, 30}[min(2, max(0, x-52))] })
	from := [3]float64{50.5, 20, 50.5}
	if at, ok := Put(w, from, 53.5, 50.5); !ok || at[1] != 10 {
		t.Errorf("past the edge: %v %v", at, ok)
	}
	if at, ok := Put(w, from, 56.5, 50.5); ok || at[1] != 20 {
		t.Errorf("in the wall: %v %v", at, ok)
	}
}

// A shape whose middle is in a wall or just over an edge still lies on the
// ground by it, and only there.
func TestAShapeWithItsMiddleInAWallOrOverAnEdge(t *testing.T) {
	for _, tall := range []int{2, 18} {
		w := land(func(x, _ int) int {
			if x >= 52 {
				return tall
			}
			return 10
		})
		at := [3]float64{53.5, 10, 50.5}
		if !Inside(w, circle(at, 4), [3]float64{51, 10, 50.5}, 0.3) {
			t.Errorf("ground beside at 10, middle's at %d: a body on it was passed by", tall)
		}
		lay(w, at, 4).Cut(round(at, 4, 24), 0.05, func(o [][3]float64) {
			for _, q := range o {
				if q[0] > 52+1e-9 || q[1] != 10.05 {
					t.Fatalf("middle's ground at %d: drawn at %v", tall, q)
				}
			}
		})
	}
}

func TestWaterIsGroundAtItsTop(t *testing.T) {
	w := land(func(x, _ int) int { return 10 - 6*min(1, max(0, x-51)) })
	for x := 52; x < 70; x++ {
		for z := 30; z < 70; z++ {
			for y := 4; y < 10; y++ {
				w.Set(x, y, z, world.Water)
			}
		}
	}
	k := From(w, [3]float64{50.5, 10, 50.5})
	if h, on := k.Column(55, 50); !on || h != 10 {
		t.Errorf("the pond's top is %v %v", h, on)
	}
}

func BenchmarkInside(b *testing.B) {
	w := land(func(x, _ int) int { return x })
	a := circle([3]float64{50.5, 51, 50.5}, 6)
	for b.Loop() {
		Inside(w, a, [3]float64{55.5, 56, 50.5}, 0.3)
	}
}

func BenchmarkLay(b *testing.B) {
	w := land(func(x, z int) int { return (x + z) / 2 })
	for b.Loop() {
		lay(w, [3]float64{50.5, 51, 50.5}, 5)
	}
}

func BenchmarkCutCircle(b *testing.B) {
	w := land(func(x, z int) int { return (x + z) / 2 })
	at := [3]float64{50.5, 51, 50.5}
	p, o := lay(w, at, 5), round(at, 5, 60)
	for b.Loop() {
		p.Cut(o, 0.05, func([][3]float64) {})
	}
}

// An outline goes down a step it crosses as a line. One that runs along a
// step does not paint its whole side.
func TestAnOutlineIsALineOnAStep(t *testing.T) {
	w := land(func(x, z int) int {
		if x >= 52 {
			return 11
		}
		return 10
	})
	p := Lay(w, [3]float64{50.5, 10, 50.5}, Point{45, 45}, Point{56, 56})
	sides := func(x0, z0, x1, z1 float64) (n int) {
		p.Cut([]Point{{x0, z0}, {x1, z0}, {x1, z1}, {x0, z1}}, 0.05, func(piece [][3]float64) {
			for _, q := range piece {
				if q[1] != piece[0][1] {
					n++
					break
				}
			}
		})
		return n
	}
	if n := sides(50, 50, 54, 50.06); n != 1 {
		t.Errorf("a line over the step has %d pieces on its side, want 1", n)
	}
	if n := sides(51.97, 48, 52.03, 53); n != 0 {
		t.Errorf("a line along the step has %d pieces on its side, want none", n)
	}
	if n := sides(50, 48, 54, 53); n == 0 {
		t.Error("a fill does not go down the step's side")
	}
}

// One who falls, too high for the ground under them to be near, puts a
// skill down on it, and not at the bottom of the world.
func TestASkillPutDownInAFallLandsBelow(t *testing.T) {
	w := land(func(_, _ int) int { return 20 })
	for up, want := range map[float64]bool{6: true, lowest + 2: false} {
		at, ok := Put(w, [3]float64{50.5, 20 + up, 50.5}, 53.5, 50.5)
		if ok != want || ok && at != [3]float64{53.5, 20, 50.5} {
			t.Errorf("from %v up: %v %v", up, at, ok)
		}
	}
}
