package physics

import (
	"testing"

	"github.com/TysonLabs/emberkeep/internal/world"
)

// Keepers swim in flowing water as in still water (#388), and only below
// its surface: shallow flowing water is drawn low, and a keeper standing in
// it is not in water above that.
func TestSwimsInFlowingWater(t *testing.T) {
	w := arena()
	fill(w, 40, ground, 40, 70, ground+11, 90, world.Falling)
	fill(w, 40, ground+11, 40, 70, ground+12, 90, world.Flow7)
	p := Player{Pos: [3]float64{55, ground + 6, 64}}
	run(t, w, &p, Input{}, 10)
	if !p.Swimming {
		t.Fatal("not swimming in deep flowing water")
	}
	surface := float64(ground+11) + 7.0/8
	for i := 0; i < 400; i++ {
		p.Step(w, Input{Jump: true})
		if i > 200 && (p.Pos[1] > surface || p.Pos[1]+Height < surface) {
			t.Fatalf("tick %d: feet at %v with the surface at %v", i, p.Pos[1], surface)
		}
	}
}

func TestShallowFlowingWaterIsOnlyAsDeepAsItIs(t *testing.T) {
	w := arena()
	fill(w, 40, ground, 40, 70, ground+1, 90, world.Flow1) // an eighth deep
	p := Player{Pos: [3]float64{55, ground, 64}, OnGround: true}
	if p.waterAt(w, 0.2) {
		t.Error("0.2 above the ground is in water an eighth deep")
	}
	if !p.waterAt(w, 0.1) {
		t.Error("0.1 above the ground is out of water an eighth deep")
	}
	fill(w, 40, ground, 40, 70, ground+1, 90, world.Flow4)
	if got := p.depth(w); got != 0.5 {
		t.Errorf("the feet are %v under water half a block deep, want 0.5", got)
	}
}
