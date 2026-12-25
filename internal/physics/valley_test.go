package physics

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/hexgrid"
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

// TestAPlayerCanCrossTheLandOnFoot walks and swims a tour of the generated
// land with the real terrain, trees and roads: from the player's hearth
// along the road into the Heart, into a pond, and back home across
// country. The Heart's middle is the Keep's Crag, a cliff 60 m high, until
// part K2 of docs/keep.md brings the Causeway up to it.
// Each leg has time for the distance at walking speed twice over.
func TestAPlayerCanCrossTheLandOnFoot(t *testing.T) {
	const seed = 1
	land := worldgen.New(seed, 1)
	w := land.Generate()
	g := land.Grid()
	heartX, heartZ := g.Centre(hexgrid.Hex{})
	homeX, homeZ := g.Centre(hexgrid.Old.Place(1))

	// The middle of the nearest deep pond to the heart: the average of the
	// deep columns within 40 blocks of the nearest one.
	nearX, nearZ, best := 0.0, 0.0, math.Inf(1)
	for z := 0; z < world.WorldSizeZ; z++ {
		for x := 0; x < world.WorldSizeX; x++ {
			if land.KindAt(x, z) != worldgen.Plot {
				continue
			}
			if d := math.Hypot(float64(x)-heartX, float64(z)-heartZ); d < best && worldgen.Height(seed, x, z) < worldgen.WaterLevel-4 {
				nearX, nearZ, best = float64(x), float64(z), d
			}
		}
	}
	if math.IsInf(best, 1) {
		t.Fatal("the placed land has no deep water")
	}
	var pondX, pondZ, wet float64
	for z := int(nearZ) - 40; z <= int(nearZ)+40; z++ {
		for x := int(nearX) - 40; x <= int(nearX)+40; x++ {
			if math.Hypot(float64(x)-nearX, float64(z)-nearZ) <= 12 && worldgen.Height(seed, x, z) < worldgen.WaterLevel-4 {
				pondX, pondZ, wet = pondX+float64(x), pondZ+float64(z), wet+1
			}
		}
	}
	pondX, pondZ = pondX/wet, pondZ/wet

	// Start a few blocks from the hearth, clear of its stones.
	p := Spawn(w, homeX+6, homeZ)
	legs := []struct {
		name string
		x, z float64
		swim bool // the leg must end in the water
	}{
		{"home to the border, along the road's line", (homeX + heartX) / 2, (homeZ + heartZ) / 2, false},
		{"into the nearest pond", pondX, pondZ, true},
		{"back home across country", homeX + 6, homeZ, false},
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

// TestAPlayerCanWalkDownAWayIn walks down each way in of a player's plot
// into the caverns (#368), and back up out of them, on foot: each leg has
// time for the distance at walking speed twice over.
func TestAPlayerCanWalkDownAWayIn(t *testing.T) {
	land := worldgen.New(1, 1)
	w := land.Generate()
	ways := land.WaysIn(hexgrid.Old.Place(1))
	if len(ways) == 0 {
		t.Fatal("plot 1 has no way in")
	}
	for _, way := range ways {
		top, end := way[0], way[1]
		p := Spawn(w, top[0], top[2])
		for _, leg := range []struct {
			name string
			to   [3]float64
		}{{"down", end}, {"back up", top}} {
			distance := math.Hypot(leg.to[0]-p.Pos[0], leg.to[2]-p.Pos[2])
			limit := int(2 * distance / walkSpeed / Tick)
			if ticks := walkTo(t, w, &p, leg.to[0], leg.to[2], limit); ticks < 0 {
				t.Fatalf("way in from %v, %s: stuck at %v after %d ticks", top, leg.name, p.Pos, limit)
			}
			if math.Abs(p.Pos[1]-leg.to[1]) > 3 {
				t.Errorf("way in from %v, %s: the feet are at %.1f, want about %.0f", top, leg.name, p.Pos[1], leg.to[1])
			}
		}
	}
}
