package physics

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/world"
)

// pushes steps the player n ticks, each pushed by d, and fails the test if
// the body is ever inside a solid block.
func pushes(t *testing.T, w *world.World, p *Player, d [2]float64, drop float64, n int) {
	t.Helper()
	run(t, w, p, Input{Push: d, PushDrop: drop}, n)
}

// A blow's step (#235) moves the body on the ground by what it is given.
func TestAPushMovesTheBodyOnTheGround(t *testing.T) {
	w := arena()
	p := Spawn(w, 64, 64)
	p.Step(w, Input{})
	pushes(t, w, &p, [2]float64{0.01, 0.02}, 1, 10)
	if !near(p.Pos[0], 64.1) || !near(p.Pos[2], 64.2) || p.Pos[1] != ground {
		t.Errorf("at %v, want (64.1, %d, 64.2)", p.Pos, ground)
	}
	if p.Vel != [3]float64{} {
		t.Errorf("speed %v: a step is moved, not thrown", p.Vel)
	}
}

// The step stops flush at a wall and slides along it, like walking, and
// does not climb even a one-block step.
func TestAPushStopsAtAWallAndSlides(t *testing.T) {
	w := arena()
	fill(w, 65, ground, 0, 66, ground+1, 128, world.Stone) // one block high: walking climbs it
	p := Spawn(w, 64, 64)
	p.Step(w, Input{})
	pushes(t, w, &p, [2]float64{0.05, 0.05}, 1, 20)
	if !near(p.Pos[0], 65-HalfWidth) {
		t.Errorf("x = %v, want flush at the wall, %v", p.Pos[0], 65-HalfWidth)
	}
	if !near(p.Pos[2], 65) {
		t.Errorf("z = %v, want 65: the step slides along the wall", p.Pos[2])
	}
	if p.Pos[1] != ground {
		t.Errorf("height %v: a step never climbs", p.Pos[1])
	}
}

// At a ledge taller than the step's drop the step stops at the edge; off a
// drop no taller it carries on, and the body goes down as walking does.
func TestAPushStopsAtATallLedge(t *testing.T) {
	for _, c := range []struct {
		name   string
		drop   int // how far below the floor beyond is
		passes bool
	}{
		{"1 block", 1, true},
		{"2 blocks", 2, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			w := &world.World{}
			fill(w, 0, ground-3, 0, 128, ground-c.drop, 128, world.Stone) // low floor
			fill(w, 0, ground-3, 0, 65, ground, 128, world.Stone)         // high floor to x = 65
			p := Spawn(w, 64.5, 64)
			p.Step(w, Input{})
			pushes(t, w, &p, [2]float64{0.05, 0}, 1, 30)
			pushes(t, w, &p, [2]float64{}, 1, 60) // and settle
			if c.passes {
				if !near(p.Pos[0], 66) || p.Pos[1] != float64(ground-c.drop) {
					t.Errorf("at %v, want past the edge at x 66 on the floor below", p.Pos)
				}
				return
			}
			if p.Pos[0] > 65+HalfWidth || p.Pos[1] != ground {
				t.Errorf("at %v, want stopped at the edge (x <= %v) on the high floor", p.Pos, 65+HalfWidth)
			}
		})
	}
}

// A roll, water and the air take no step; nor does a push of nothing or of
// numbers that are not finite.
func TestAPushIsNotMadeWhenItShouldNotBe(t *testing.T) {
	w := arena()
	p := Spawn(w, 64, 64)
	p.Step(w, Input{})
	p.Step(w, Input{Roll: true})
	before := p
	q := before
	p.Step(w, Input{Push: [2]float64{0.3, 0}, PushDrop: 1})
	q.Step(w, Input{})
	if p.Pos != q.Pos {
		t.Errorf("rolling: at %v, want %v as with no push", p.Pos, q.Pos)
	}

	p = Spawn(w, 64, 64)
	p.Step(w, Input{Jump: true})
	p.Step(w, Input{})
	q = p
	p.Step(w, Input{Push: [2]float64{0.3, 0}, PushDrop: 1})
	q.Step(w, Input{})
	if p.Pos != q.Pos {
		t.Errorf("in the air: at %v, want %v as with no push", p.Pos, q.Pos)
	}

	for _, d := range [][2]float64{{}, {math.NaN(), 0}, {math.Inf(1), 0}} {
		p = Spawn(w, 64, 64)
		p.Step(w, Input{})
		q = p
		p.Step(w, Input{Push: d, PushDrop: 1})
		q.Step(w, Input{})
		if p.Pos != q.Pos {
			t.Errorf("push %v: at %v, want %v", d, p.Pos, q.Pos)
		}
	}
}

// Shallow water only makes the body wade, rather than setting Swimming,
// but a blow's step is not made in any water.
func TestAPushIsNotMadeWhileWading(t *testing.T) {
	w := arena()
	fill(w, 60, ground, 60, 68, ground+1, 68, world.Water)
	p := Spawn(w, 64, 64)
	p.Step(w, Input{})
	if p.Swimming || !p.waterAt(w, 0.2) {
		t.Fatalf("swimming %v, feet in water %v: want shallow water", p.Swimming, p.waterAt(w, 0.2))
	}
	before := p.Pos
	p.Step(w, Input{Push: [2]float64{0.3, 0}, PushDrop: 1})
	if p.Pos != before {
		t.Errorf("at %v, want no push from %v while wading", p.Pos, before)
	}
}

// Water round the feet makes the walk slower, but not for a sure-footed body.
func TestSureFeetAreNotSlowInShallowWater(t *testing.T) {
	far := func(water world.BlockID, sure bool) float64 {
		w := arena()
		fill(w, 56, ground, 56, 90, ground+1, 72, water)
		p := Spawn(w, 60, 64)
		start := p.Pos
		for range 60 {
			p.Step(w, Input{Forward: 1, Sure: sure})
		}
		return math.Hypot(p.Pos[0]-start[0], p.Pos[2]-start[2])
	}
	dry, slow, sure := far(world.Air, false), far(world.Water, false), far(world.Water, true)
	if slow > dry*0.9 || math.Abs(sure-dry) > 0.01 {
		t.Errorf("in a second %.2f blocks dry, %.2f in water and %.2f in water with sure feet", dry, slow, sure)
	}
}
