package physics

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/world"
)

// hopped steps a body that hops up blocks and is pushed ahead for its
// first 24 ticks, and gives how high it got.
func hopped(w *world.World, p *Player, up, push float64) (top float64) {
	from := p.Pos[1]
	p.Step(w, Input{Hop: up, Push: [2]float64{push, 0}, PushDrop: 1})
	for i := range 200 {
		in := Input{PushDrop: 1}
		if i < 24 {
			in.Push[0] = push
		}
		p.Step(w, in)
		top = math.Max(top, p.Pos[1]-from)
	}
	return top
}

// A move that goes up (#480) throws the body as high as it says, carries
// it along through the air, and puts it down again.
func TestAHopGoesUpAndAlong(t *testing.T) {
	w := arena()
	for _, up := range []float64{1, 3, 5} {
		p := Spawn(w, 64, 64)
		p.Step(w, Input{})
		if top := hopped(w, &p, up, 0.2); math.Abs(top-up) > 0.1 {
			t.Errorf("a hop of %v went %.2f up", up, top)
		}
		if !p.OnGround || p.Pos[1] != ground || p.Pos[0] < 68.5 {
			t.Errorf("a hop of %v ended at %v", up, p.Pos)
		}
	}
}

// In the air there is no second hop, and one that is not a sane number
// does nothing.
func TestAHopNeedsTheGroundAndANumber(t *testing.T) {
	w := arena()
	p := Spawn(w, 64, 64)
	p.Step(w, Input{})
	top := 0.0
	for range 40 {
		p.Step(w, Input{Hop: 2})
		top = math.Max(top, p.Pos[1]-ground)
	}
	if math.Abs(top-2) > 0.1 {
		t.Errorf("hops asked for in the air went %.2f up", top)
	}
	for _, up := range []float64{-1, math.NaN(), math.Inf(1), maxHop + 1} {
		p := Spawn(w, 64, 64)
		p.Step(w, Input{})
		if top := hopped(w, &p, up, 0); top > 0 {
			t.Errorf("a hop of %v went %.2f up", up, top)
		}
	}
}

// A hop's way ahead stops before a drop, as a dash's does.
func TestAHopDoesNotGoOverADrop(t *testing.T) {
	w := arena()
	fill(w, 66, 0, 0, 128, ground, 128, world.Air)
	p := Spawn(w, 64, 64)
	p.Step(w, Input{})
	hopped(w, &p, 3, 0.2)
	if p.Pos[1] != ground {
		t.Errorf("the hop went over the edge: %v", p.Pos)
	}
}
