package physics

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/world"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
)

// walkTo steers the player towards the column (x, z) the way a person would:
// straight at it, sidestepping when something is in the way, jumping only
// when stuck, and swimming up in water. It returns the ticks taken, or -1 if
// the player is not within 3 blocks after limit ticks.
func walkTo(t *testing.T, w *world.World, p *Player, x, z float64, limit int) int {
	t.Helper()
	mark, sidestep, side := p.Pos, 0, 1.0
	for i := 0; i < limit; i++ {
		if math.Hypot(x-p.Pos[0], z-p.Pos[2]) < 3 {
			return i
		}
		if i%30 == 29 {
			if math.Hypot(p.Pos[0]-mark[0], p.Pos[2]-mark[2]) < 1.5 {
				sidestep, side = 45, -side
			}
			mark = p.Pos
		}
		in := Input{Forward: 1, Yaw: math.Atan2(z-p.Pos[2], x-p.Pos[0]), Jump: p.Swimming}
		if sidestep > 0 {
			sidestep--
			in.Right, in.Jump = side, true
		}
		p.Step(w, in)
		if blocked(w, p.Pos) {
			t.Fatalf("tick %d: inside a block at %v", i, p.Pos)
		}
	}
	return -1
}

// TestAPlayerCanCrossTheValleyOnFoot walks and swims a tour of the generated
// valley with the real terrain and trees: from the start on the south shore
// into the lake, across it, and round the hills on both sides. Each leg has
// time for the distance at walking speed twice over.
func TestAPlayerCanCrossTheValleyOnFoot(t *testing.T) {
	const seed = 1
	w := worldgen.Generate(seed)

	// The middle of the lake: the average of every column under water.
	var lakeX, lakeZ, wet float64
	for z := 0; z < world.WorldSizeZ; z++ {
		for x := 0; x < world.WorldSizeX; x++ {
			if worldgen.Height(seed, x, z) < worldgen.WaterLevel-4 {
				lakeX, lakeZ, wet = lakeX+float64(x), lakeZ+float64(z), wet+1
			}
		}
	}
	if wet == 0 {
		t.Fatal("the valley has no deep water")
	}
	lakeX, lakeZ = lakeX/wet, lakeZ/wet

	p := Spawn(w, world.WorldSizeX/2-30, world.WorldSizeZ/5)
	legs := []struct {
		name string
		x, z float64
		swim bool // the leg must end in the water
	}{
		{"shore to the middle of the lake", lakeX, lakeZ, true},
		{"across the lake to the north hills", lakeX, world.WorldSizeZ * 0.66, false},
		{"to the west hills", world.WorldSizeX * 0.25, world.WorldSizeZ * 0.5, false},
		{"to the east hills", world.WorldSizeX * 0.75, world.WorldSizeZ * 0.45, false},
		{"back to the start", world.WorldSizeX/2 - 30, world.WorldSizeZ / 5, false},
	}
	for _, leg := range legs {
		distance := math.Hypot(leg.x-p.Pos[0], leg.z-p.Pos[2])
		limit := int(2 * distance / walkSpeed / Tick)
		ticks := walkTo(t, w, &p, leg.x, leg.z, limit)
		if ticks < 0 {
			t.Fatalf("%s: stuck at %v, %.0f blocks short after %d ticks", leg.name, p.Pos, math.Hypot(leg.x-p.Pos[0], leg.z-p.Pos[2]), limit)
		}
		// A swimmer bobs at the surface, so "in the water" means the feet.
		if wet := p.waterAt(w, 0.2); leg.swim != wet {
			t.Errorf("%s: feet in water = %v at %v, want %v", leg.name, wet, p.Pos, leg.swim)
		}
		t.Logf("%s: %.0f blocks in %.1f s", leg.name, distance, float64(ticks)*Tick)
	}
}
