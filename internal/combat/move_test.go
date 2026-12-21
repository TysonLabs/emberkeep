package combat_test

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/world"
)

const floor = 10

// ground gives an empty world with a stone floor whose top is at floor.
func ground() *world.World {
	w := &world.World{}
	for x := 0; x < 128; x++ {
		for z := 0; z < 128; z++ {
			w.Set(x, floor-1, z, world.Stone)
		}
	}
	return w
}

// dash runs a dash's step through physics in fixed ticks, as a game
// does (#371 S4), and gives where the body ends.
func dash(w *world.World, m *combat.Move, yaw float64) [3]float64 {
	p := physics.Spawn(w, 64.5, 64.5)
	p.Step(w, physics.Input{})
	s := combat.MoveStep(m, yaw)
	for range int(math.Ceil(m.Seconds/physics.Tick)) + 10 {
		in := physics.Input{Yaw: yaw, PushDrop: 1}
		if s.On() {
			in.Push[0], in.Push[1] = s.Advance(physics.Tick)
		}
		p.Step(w, in)
	}
	return p.Pos
}

// A dash moves its blocks at an even speed over its seconds, forward or
// back, the same each time: it is made in physics ticks only.
func TestADashMovesItsBlocksInTicks(t *testing.T) {
	w := ground()
	charge := &combat.Move{Blocks: 8, Seconds: 0.4}
	at := dash(w, charge, 0)
	if math.Abs(at[0]-72.5) > 1e-6 || math.Abs(at[2]-64.5) > 1e-6 {
		t.Errorf("a charge of 8 ended at %v, want x 72.5", at)
	}
	if again := dash(w, charge, 0); again != at {
		t.Errorf("the same dash ended at %v, then %v", at, again)
	}
	leap := &combat.Move{Blocks: 6, Seconds: 0.35, Back: true}
	if at := dash(w, leap, 0); math.Abs(at[0]-58.5) > 1e-6 {
		t.Errorf("a leap back of 6 facing +x ended at %v, want x 58.5", at)
	}
	s := combat.MoveStep(charge, 0)
	half, _ := s.Advance(0.2)
	if math.Abs(half-4) > 1e-6 {
		t.Errorf("half its time moved %v blocks, want 4: an even speed", half)
	}
}

// A dash stops at a wall, and at a drop of more than a block: the body
// stays at the edge.
func TestADashStopsAtWallsAndDrops(t *testing.T) {
	w := ground()
	for z := 0; z < 128; z++ {
		for y := floor; y < floor+3; y++ {
			w.Set(68, y, z, world.Stone)
		}
	}
	if at := dash(w, &combat.Move{Blocks: 8, Seconds: 0.4}, 0); at[0] > 68 || at[0] < 67 {
		t.Errorf("a charge into a wall at x 68 ended at %v", at)
	}
	w = ground()
	for x := 68; x < 128; x++ {
		for z := 0; z < 128; z++ {
			w.Set(x, floor-1, z, world.Air)
		}
	}
	if at := dash(w, &combat.Move{Blocks: 8, Seconds: 0.4}, 0); at[0] > 68.5 || at[1] != floor {
		t.Errorf("a charge over a deep drop at x 68 ended at %v, want at its edge", at)
	}
	if s := combat.MoveStep(nil, 0); s.On() {
		t.Error("no dash moves")
	}
}
