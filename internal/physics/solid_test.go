package physics

import (
	"math"
	"slices"
	"testing"
)

// walked steps a body for so many ticks with an input, and gives how high
// it got over the ground.
func walked(p *Player, ticks int, in Input) (top float64) {
	w := arena()
	for range ticks {
		p.Step(w, in)
		top = math.Max(top, p.Pos[1]-ground)
	}
	return top
}

// wallAt is a wall 4 wide, half a block deep and high up, 3 blocks along
// +X of the middle.
func wallAt(up, yaw float64) []Solid {
	return []Solid{{At: [3]float64{67, ground, 64}, Top: ground + up, Yaw: yaw, Deep: 0.5, Wide: 4}}
}

// A wall stops a body that walks, sprints with haste or is thrown at it,
// and lets it slide along when it stands across the way.
func TestAWallStopsABody(t *testing.T) {
	for _, in := range []Input{{Forward: 1}, {Forward: 1, Sprint: true, Haste: 2}, {Forward: 1, Sprint: true, Haste: 2, Push: [2]float64{0.35, 0}, PushDrop: 1}} {
		p := Spawn(arena(), 64, 64)
		in.Solids = wallAt(2, 0)
		if up := walked(&p, 120, in); up > 0 || math.Abs(p.Pos[0]-(67-0.25-HalfWidth)) > 1e-6 {
			t.Errorf("%+v: it went %v up, and stands at %v", in, up, p.Pos)
		}
	}
	p := Spawn(arena(), 64, 64)
	walked(&p, 180, Input{Forward: 1, Solids: wallAt(2, math.Pi/4)})
	if p.Pos[0] < 70 || p.Pos[1] != ground {
		t.Errorf("it did not slide along a wall across its way: %v", p.Pos)
	}
}

// A body goes round a pillar it walks into beside its middle, and is let
// out of one that stands on it.
func TestAPillarLetsABodyRoundAndOut(t *testing.T) {
	pillar := []Solid{{At: [3]float64{67, ground, 64.3}, Top: ground + 2.5, Radius: 1.5}}
	p := Spawn(arena(), 64, 64)
	walked(&p, 180, Input{Forward: 1, Solids: pillar})
	if p.Pos[0] < 72 {
		t.Errorf("it is held at %v", p.Pos)
	}
	p = Spawn(arena(), 67, 64)
	walked(&p, 1, Input{Solids: pillar})
	if d := math.Hypot(p.Pos[0]-67, p.Pos[2]-64.3); d < 1.5+HalfWidth-1e-6 {
		t.Errorf("it is still in the pillar, %v from the middle", d)
	}
}

// A pillar that rises under a body carries it up. There the body stands,
// walks and jumps, and it falls as it walks off or as the pillar goes.
func TestAPillarCarriesABody(t *testing.T) {
	w := arena()
	p := Spawn(w, 64, 64)
	pillar := []Solid{{At: [3]float64{64.5, ground, 64}, Top: ground, Radius: 1.5}}
	for pillar[0].Top < ground+2.5 {
		pillar[0].Top = math.Min(ground+2.5, pillar[0].Top+0.15)
		p.Step(w, Input{Solids: pillar})
		if p.Pos[1] != pillar[0].Top || !p.OnGround {
			t.Fatalf("the top is at %v and the body at %v, on the ground %v", pillar[0].Top, p.Pos[1], p.OnGround)
		}
	}
	if up := walked(&p, 20, Input{Solids: pillar, Jump: true}); up < 4 {
		t.Errorf("a jump from the top got to %v", up)
	}
	walked(&p, 40, Input{Solids: pillar})
	if p.Pos[1] != ground+2.5 || !p.OnGround {
		t.Errorf("it came down at %v", p.Pos)
	}
	// A blow's step does not go over the edge.
	walked(&p, 60, Input{Solids: pillar, Push: [2]float64{0.1, 0}, PushDrop: 1})
	if p.Pos[1] != ground+2.5 {
		t.Errorf("a blow's step went over the edge: %v", p.Pos)
	}
	off := p
	walked(&off, 60, Input{Forward: 1, Solids: pillar})
	if off.Pos[1] != ground || off.Pos[0] < 67 {
		t.Errorf("walking off it ended at %v", off.Pos)
	}
	walked(&p, 60, Input{})
	if p.Pos[1] != ground || !p.OnGround {
		t.Errorf("with the pillar gone it is at %v", p.Pos)
	}
}

// A body walks over a knee-high wall as over a step, and a tall one is not
// climbed by a jump that only gets near its top.
func TestALowWallIsAStep(t *testing.T) {
	p := Spawn(arena(), 64, 64)
	if up := walked(&p, 90, Input{Forward: 1, Solids: wallAt(0.75, 0)}); up != 0.75 || p.Pos[0] < 70 || p.Pos[1] != ground {
		t.Errorf("it went %v up and is at %v", up, p.Pos)
	}
	p = Spawn(arena(), 64, 64)
	walked(&p, 200, Input{Forward: 1, Jump: true, Solids: wallAt(4, 0)})
	if p.Pos[0] > 67 {
		t.Errorf("it is over a wall 4 high: %v", p.Pos)
	}
}

// A haste makes the walk and the sprint faster by its share, and one that
// is not a sane number does nothing.
func TestHasteIsASpeed(t *testing.T) {
	far := func(in Input) float64 {
		p := Spawn(arena(), 20, 64)
		walked(&p, 30, in)
		from := p.Pos[0]
		walked(&p, 60, in)
		return p.Pos[0] - from
	}
	for _, sprint := range []bool{false, true} {
		plain := far(Input{Forward: 1, Sprint: sprint})
		if got := far(Input{Forward: 1, Sprint: sprint, Haste: 1.4}); math.Abs(got-1.4*plain) > 0.01 {
			t.Errorf("sprint %v: %v in a second, want 1.4 times %v", sprint, got, plain)
		}
		for _, bad := range []float64{0, -1, 0.5, 3, math.NaN(), math.Inf(1)} {
			if got := far(Input{Forward: 1, Sprint: sprint, Haste: bad}); got != plain {
				t.Errorf("a haste of %v goes %v, want %v", bad, got, plain)
			}
		}
	}
}

// A solid of numbers that are none does nothing.
func TestASolidOfNoNumbers(t *testing.T) {
	nan := math.NaN()
	a, b := Spawn(arena(), 64, 64), Spawn(arena(), 64, 64)
	walked(&a, 60, Input{Forward: 1})
	walked(&b, 60, Input{Forward: 1, Solids: slices.Concat(wallAt(nan, 0), wallAt(2, nan), []Solid{{At: [3]float64{nan, nan, nan}, Radius: 1, Top: ground + 2}})})
	if a != b {
		t.Errorf("%v and %v", a.Pos, b.Pos)
	}
}
