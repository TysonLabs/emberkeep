package physics

import (
	"math"
	"testing"
)

// Nothing a body does takes it over an arena's edge (#670), a circle's or a
// box's: a walk, a jump, a roll, a push, a hop, a leap or a blink.
func TestNothingTakesABodyOverAnEdge(t *testing.T) {
	w := arena()
	for name, e := range map[string]Edge{
		"circle": {At: [2]float64{8, 8}, Radius: 5},
		"box":    {At: [2]float64{8, 8}, Half: [2]float64{5, 4}},
	} {
		for yaw := 0.0; yaw < 2*math.Pi; yaw += math.Pi / 7 {
			p := Spawn(w, 8, 8)
			cos, sin := math.Cos(yaw), math.Sin(yaw)
			for tick := range 400 {
				before := p.Pos
				in := Input{Forward: 1, Yaw: yaw, Jump: tick%50 == 0}
				switch tick {
				case 100:
					p.Vel = [3]float64{40 * cos, 6, 40 * sin} // thrown
				case 200:
					p.Pos[0], p.Pos[2] = p.Pos[0]+6*cos, p.Pos[2]+6*sin // a blink
				}
				p.Step(w, in)
				p.Enclose(w, before, e)
				if !e.Holds(p.Pos[0], p.Pos[2], 0) {
					t.Fatalf("%s, yaw %.2f, tick %d: out at %v", name, yaw, tick, p.Pos)
				}
			}
			// It rests at the edge, and does not shake there.
			at := p.Pos
			for range 60 {
				before := p.Pos
				p.Step(w, Input{Forward: 1, Yaw: yaw})
				p.Enclose(w, before, e)
			}
			if name == "circle" && math.Hypot(p.Pos[0]-at[0], p.Pos[2]-at[2]) > 0.05 {
				t.Errorf("yaw %.2f: at rest it went from %v to %v", yaw, at, p.Pos)
			}
		}
	}
}

// A body whose game hears of the edge late comes in bit by bit and never goes
// further out, and one that a warp put far away is let be.
func TestABodyOutsideAnEdgeIsDrawnIn(t *testing.T) {
	w := arena()
	e := Edge{At: [2]float64{8, 8}, Radius: 3}
	p := Spawn(w, 13, 8)
	off := func() float64 { return math.Hypot(p.Pos[0]-8, p.Pos[2]-8) }
	for tick := 0; !e.Holds(p.Pos[0], p.Pos[2], 0); tick++ {
		before, was := p.Pos, off()
		p.Step(w, Input{Forward: 1}) // still running away
		p.Enclose(w, before, e)
		if step := was - off(); step <= 0 || step > edgePull+1e-9 || tick > 200 {
			t.Fatalf("tick %d: %v closer", tick, step)
		}
	}
	p = Spawn(w, 8+3+edgeReach+1, 8)
	before := p.Pos
	if p.Enclose(w, before, e); p.Pos != before {
		t.Errorf("one far away was moved to %v", p.Pos)
	}
}
