package physics

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/world"
)

// JumpHeight is the way a body really jumps, and Stands knows the ground of
// its start and end and the air between.
func TestAJumpIsAsJumpHeightSays(t *testing.T) {
	w := arena()
	p := Player{Pos: [3]float64{4.5, ground, 4.5}}
	p.Step(w, Input{})
	if on, wet := Stands(w, p.Pos); !on || wet {
		t.Fatal("it does not stand on the floor")
	}
	air := 0
	for i := 1; i < 60; i++ {
		p.Step(w, Input{Jump: i == 1})
		if on, _ := Stands(w, p.Pos); on {
			break
		}
		air++
		if got := p.Pos[1] - ground; math.Abs(got-JumpHeight(float64(i)*Tick)) > 0.35 {
			t.Errorf("tick %d: it is %.2f up, want %.2f", i, got, JumpHeight(float64(i)*Tick))
		}
	}
	if air < 25 || air > 40 {
		t.Errorf("%d ticks in the air", air)
	}
	if JumpHeight(5) > JumpHeight(4)-100 || math.Abs(JumpHeight(5)-(JumpHeight(4)-maxFall)) > 1e-9 {
		t.Errorf("a long fall: %v, %v", JumpHeight(4), JumpHeight(5))
	}
	// A wall beside a body in the air is no ground, and no place off the
	// world is.
	w.Set(5, 12, 4, world.Stone)
	for _, at := range [][3]float64{{5 - HalfWidth, 12.4, 4.5}, {1e300, 1, 1}, {math.NaN(), 1, 1}, {1, -1e300, 1}, {1, 1, math.Inf(1)}} {
		if on, wet := Stands(w, at); on || wet {
			t.Errorf("at %v: ground %v, water %v", at, on, wet)
		}
	}
}
