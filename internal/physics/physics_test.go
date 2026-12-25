package physics

import (
	"math"
	"math/rand"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/world"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
)

// ground is the height of the test floor's top surface.
const ground = 10

// arena returns an empty world with a stone floor one block thick over the
// square from (0,0) to (128,128). Its top surface is at y = ground.
func arena() *world.World {
	w := &world.World{}
	fill(w, 0, ground-1, 0, 128, ground, 128, world.Stone)
	return w
}

// fill sets every cell from (x0,y0,z0) up to but not including (x1,y1,z1).
func fill(w *world.World, x0, y0, z0, x1, y1, z1 int, b world.BlockID) {
	for y := y0; y < y1; y++ {
		for z := z0; z < z1; z++ {
			for x := x0; x < x1; x++ {
				w.Set(x, y, z, b)
			}
		}
	}
}

// run steps the player n ticks with the same input and fails the test if the
// body is ever inside a solid block.
func run(t *testing.T, w *world.World, p *Player, in Input, n int) {
	t.Helper()
	for i := 0; i < n; i++ {
		p.Step(w, in)
		if blocked(w, p.Pos) {
			t.Fatalf("tick %d: the player is inside a block at %v", i, p.Pos)
		}
	}
}

func near(a, b float64) bool { return math.Abs(a-b) < 1e-6 }

func TestSpawnStandsOnTheGround(t *testing.T) {
	p := Spawn(arena(), 64, 64)
	if p.Pos != [3]float64{64, ground, 64} {
		t.Errorf("spawned at %v, want feet at height %d", p.Pos, ground)
	}
}

func TestSpawnBesideAWallIsNotInsideIt(t *testing.T) {
	w := arena()
	fill(w, 65, ground, 60, 66, ground+3, 70, world.Stone)
	p := Spawn(w, 64.8, 64) // the column is free but the body overlaps the wall
	if blocked(w, p.Pos) {
		t.Fatalf("spawned inside a block at %v", p.Pos)
	}
	if p.Pos[1] != ground+3 {
		t.Errorf("feet at %v, want lifted to the top of the wall at %d", p.Pos[1], ground+3)
	}
}

func TestFallsAndLandsExactlyOnTheGround(t *testing.T) {
	w := arena()
	p := Player{Pos: [3]float64{64, 40, 64}}
	run(t, w, &p, Input{}, 5)
	if p.OnGround || p.Vel[1] >= 0 {
		t.Fatalf("after 5 ticks in the air: on ground %v, speed %v", p.OnGround, p.Vel[1])
	}
	run(t, w, &p, Input{}, 200)
	if !p.OnGround || p.Pos[1] != ground || p.Vel[1] != 0 {
		t.Errorf("came to rest at height %v, speed %v, on ground %v", p.Pos[1], p.Vel[1], p.OnGround)
	}
}

func TestAFastFallDoesNotPassThroughAThinFloor(t *testing.T) {
	w := arena()
	p := Player{Pos: [3]float64{64, 120, 64}, Vel: [3]float64{0, -maxFall, 0}}
	for i := 0; i < 300; i++ {
		run(t, w, &p, Input{}, 1)
		if p.OnGround && p.Pos[1] != ground {
			t.Fatalf("tick %d: on the ground at height %v, above the floor at %d", i, p.Pos[1], ground)
		}
	}
	if p.Pos[1] != ground {
		t.Errorf("came to rest at height %v, want %d", p.Pos[1], ground)
	}
}

func TestWalkingReachesWalkSpeedInTheFacingDirection(t *testing.T) {
	for _, c := range []struct {
		name     string
		in       Input
		dx, dz   float64 // expected direction
		wantFast float64
	}{
		{"forward facing +X", Input{Forward: 1}, 1, 0, walkSpeed},
		{"forward facing +Z", Input{Forward: 1, Yaw: math.Pi / 2}, 0, 1, walkSpeed},
		{"backward is slower", Input{Forward: -1}, -1, 0, walkSpeed * backFactor},
		{"backward does not sprint", Input{Forward: -1, Sprint: true}, -1, 0, walkSpeed * backFactor},
		{"sideways does not sprint", Input{Right: 1, Sprint: true}, 0, 1, walkSpeed},
		{"backward on a diagonal is part way", Input{Forward: -1, Right: 1}, -math.Sqrt2 / 2, math.Sqrt2 / 2, walkSpeed * (1 - (1-backFactor)*math.Sqrt2/2)},
		{"right facing +X", Input{Right: 1}, 0, 1, walkSpeed},
		{"sprint", Input{Forward: 1, Sprint: true}, 1, 0, sprintSpeed},
		{"diagonal is no faster", Input{Forward: 1, Right: 1}, math.Sqrt2 / 2, math.Sqrt2 / 2, walkSpeed},
	} {
		t.Run(c.name, func(t *testing.T) {
			w := arena()
			p := Spawn(w, 64, 64)
			run(t, w, &p, c.in, 120)
			if !near(p.Vel[0], c.dx*c.wantFast) || !near(p.Vel[2], c.dz*c.wantFast) {
				t.Errorf("velocity (%v, %v), want (%v, %v)", p.Vel[0], p.Vel[2], c.dx*c.wantFast, c.dz*c.wantFast)
			}
			if p.Pos[1] != ground {
				t.Errorf("height changed to %v while walking on flat ground", p.Pos[1])
			}
		})
	}
}

func TestStopsWhenTheKeysAreReleased(t *testing.T) {
	w := arena()
	p := Spawn(w, 64, 64)
	run(t, w, &p, Input{Forward: 1}, 60)
	run(t, w, &p, Input{}, 60)
	if math.Hypot(p.Vel[0], p.Vel[2]) > 1e-6 {
		t.Errorf("still moving at (%v, %v) a second after letting go", p.Vel[0], p.Vel[2])
	}
}

func TestAWallStopsThePlayerFlushAgainstIt(t *testing.T) {
	for _, c := range []struct {
		name string
		yaw  float64
		axis int
		want float64
	}{
		{"+X", 0, 0, 70 - HalfWidth},
		{"-X", math.Pi, 0, 58 + HalfWidth},
		{"+Z", math.Pi / 2, 2, 70 - HalfWidth},
		{"-Z", -math.Pi / 2, 2, 58 + HalfWidth},
	} {
		t.Run(c.name, func(t *testing.T) {
			w := arena()
			// A square room of walls four blocks high around the spawn.
			fill(w, 57, ground, 57, 71, ground+4, 58, world.Stone)
			fill(w, 57, ground, 70, 71, ground+4, 71, world.Stone)
			fill(w, 57, ground, 57, 58, ground+4, 71, world.Stone)
			fill(w, 70, ground, 57, 71, ground+4, 71, world.Stone)
			p := Spawn(w, 64, 64)
			run(t, w, &p, Input{Forward: 1, Sprint: true, Yaw: c.yaw}, 240)
			if !near(p.Pos[c.axis], c.want) {
				t.Errorf("stopped at %v, want %v", p.Pos[c.axis], c.want)
			}
			if p.Pos[1] != ground {
				t.Errorf("height %v, want %d: a four-block wall must not be climbed", p.Pos[1], ground)
			}
		})
	}
}

func TestSlidesAlongAWallHitAtAnAngle(t *testing.T) {
	w := arena()
	fill(w, 70, ground, 0, 71, ground+4, 128, world.Stone)
	p := Spawn(w, 64, 64)
	run(t, w, &p, Input{Forward: 1, Yaw: math.Pi / 4}, 240)
	if !near(p.Pos[0], 70-HalfWidth) {
		t.Errorf("x = %v, want flush against the wall", p.Pos[0])
	}
	if p.Pos[2] < 80 {
		t.Errorf("z = %v: the player should keep sliding along the wall", p.Pos[2])
	}
}

// stairs builds steps that rise by `rise` blocks every 3 blocks along +X,
// starting at x = 70.
func stairs(w *world.World, rise, steps int) {
	for i := 0; i < steps; i++ {
		fill(w, 70+3*i, ground, 0, 128, ground+rise*(i+1), 128, world.Stone)
	}
}

func TestWalksUpOneBlockStepsWithoutJumping(t *testing.T) {
	w := arena()
	stairs(w, 1, 6)
	p := Spawn(w, 64, 64)
	run(t, w, &p, Input{Forward: 1}, 400)
	if p.Pos[1] != ground+6 {
		t.Errorf("height %v, want the top of six steps at %d", p.Pos[1], ground+6)
	}
}

func TestDoesNotWalkUpTwoBlockSteps(t *testing.T) {
	w := arena()
	stairs(w, 2, 3)
	p := Spawn(w, 64, 64)
	run(t, w, &p, Input{Forward: 1}, 400)
	if p.Pos[1] != ground || !near(p.Pos[0], 70-HalfWidth) {
		t.Errorf("at x %v height %v, want stopped at the foot of the first step", p.Pos[0], p.Pos[1])
	}
}

func TestDoesNotStepUpWithoutHeadroom(t *testing.T) {
	w := arena()
	stairs(w, 1, 1)
	// A ceiling that leaves room to stand on the floor but not on the step.
	top := ground + int(math.Ceil(Height))
	fill(w, 60, top, 0, 128, top+1, 128, world.Stone)
	p := Spawn(w, 64, 64)
	p.Pos[1] = ground // Spawn put the player on top of the ceiling
	run(t, w, &p, Input{Forward: 1}, 240)
	if p.Pos[1] != ground || !near(p.Pos[0], 70-HalfWidth) {
		t.Errorf("at x %v height %v, want stopped at the step", p.Pos[0], p.Pos[1])
	}
}

func TestTheEyeGlidesUpAStep(t *testing.T) {
	w := arena()
	stairs(w, 1, 1)
	p := Spawn(w, 64, 64)
	_, last, _ := p.Eye()
	for i := 0; i < 240; i++ {
		p.Step(w, Input{Forward: 1})
		_, eye, _ := p.Eye()
		if rise := eye - last; rise > 0.25 {
			t.Fatalf("tick %d: the eye rose %v blocks in one tick", i, rise)
		}
		last = eye
	}
	if p.Pos[1] != ground+1 || !near(last, ground+1+EyeHeight) {
		t.Errorf("feet at %v, eye at %v: want both settled on the step", p.Pos[1], last)
	}
}

func TestWalksDownOneBlockStepsWithoutLeavingTheGround(t *testing.T) {
	w := arena()
	stairs(w, 1, 6)
	p := Spawn(w, 95, 64) // on the top step, facing back down
	p.Step(w, Input{})
	_, last, _ := p.Eye()
	for i := 0; i < 400 && p.Pos[0] > 64; i++ {
		run(t, w, &p, Input{Forward: 1, Yaw: math.Pi}, 1)
		if !p.OnGround {
			t.Fatalf("tick %d: left the ground at %v while walking down one-block steps", i, p.Pos)
		}
		_, eye, _ := p.Eye()
		if drop := last - eye; drop > 0.25 {
			t.Fatalf("tick %d: the eye dropped %v blocks in one tick", i, drop)
		}
		last = eye
	}
	if p.Pos[1] != ground {
		t.Errorf("height %v at the bottom, want %d", p.Pos[1], ground)
	}
}

func TestFallsFromATwoBlockLedge(t *testing.T) {
	w := arena()
	stairs(w, 2, 1)
	p := Spawn(w, 75, 64)
	p.Step(w, Input{})
	air := 0
	for i := 0; i < 200; i++ {
		before := p.Pos[1]
		run(t, w, &p, Input{Forward: 1, Yaw: math.Pi}, 1)
		if !p.OnGround {
			air++
		}
		if drop := before - p.Pos[1]; drop > 0.6 {
			t.Fatalf("tick %d: dropped %v blocks in one tick, which is a snap, not a fall", i, drop)
		}
	}
	if air < 5 || p.Pos[1] != ground {
		t.Errorf("%d ticks in the air, ended at height %v: want a real fall to %d", air, p.Pos[1], ground)
	}
}

func TestJumpClearsTwoBlocksButNotThree(t *testing.T) {
	w := arena()
	p := Spawn(w, 64, 64)
	p.Step(w, Input{}) // one tick to find the ground underfoot
	peak := 0.0
	p.Step(w, Input{Jump: true})
	for i := 0; i < 120; i++ {
		p.Step(w, Input{})
		peak = math.Max(peak, p.Pos[1]-ground)
	}
	if peak <= 2 || peak >= 3 {
		t.Errorf("a jump rises %v blocks, want more than 2 and less than 3", peak)
	}
	if !p.OnGround || p.Pos[1] != ground {
		t.Errorf("did not land: height %v", p.Pos[1])
	}

	for rise, wantOver := range map[int]bool{2: true, 3: false} {
		w := arena()
		stairs(w, rise, 1)
		p := Spawn(w, 64, 64)
		run(t, w, &p, Input{Forward: 1, Jump: true}, 200)
		run(t, w, &p, Input{}, 60) // let go and land
		if over := p.Pos[1] == float64(ground+rise); over != wantOver {
			t.Errorf("a %d-block ledge: got over = %v, want %v (height %v)", rise, over, wantOver, p.Pos[1])
		}
	}
}

func TestNoJumpInTheAir(t *testing.T) {
	w := arena()
	p := Player{Pos: [3]float64{64, 60, 64}}
	for i := 0; i < 30; i++ {
		p.Step(w, Input{Jump: true})
		if p.Vel[1] > 0 {
			t.Fatalf("tick %d: moving up at %v while falling", i, p.Vel[1])
		}
	}
}

func TestCannotJumpAfterWalkingOffALedge(t *testing.T) {
	w := &world.World{}
	fill(w, 0, ground-1, 0, 70, ground, 128, world.Stone)
	p := Spawn(w, 64, 64)

	for i := 0; i < 120; i++ {
		p.Step(w, Input{Forward: 1})
		if !supported(w, p.Pos) {
			p.Step(w, Input{Jump: true})
			if p.Vel[1] > 0 {
				t.Fatalf("jumped at speed %v after walking off the ledge", p.Vel[1])
			}
			return
		}
	}
	t.Fatal("player did not walk off the ledge")
}

func TestACeilingStopsAJump(t *testing.T) {
	w := arena()
	top := ground + int(math.Ceil(Height)) + 1 // 1.4 blocks of headroom
	fill(w, 0, top, 0, 128, top+1, 128, world.Stone)
	p := Player{Pos: [3]float64{64, ground, 64}}
	highest := 0.0
	for i := 0; i < 60; i++ {
		in := Input{Jump: i == 1}
		p.Step(w, in)
		if blocked(w, p.Pos) {
			t.Fatalf("tick %d: inside a block at %v", i, p.Pos)
		}
		highest = math.Max(highest, p.Pos[1]+Height)
	}
	if !near(highest, float64(top)) {
		t.Errorf("the head reached %v, want it stopped at the ceiling at %d", highest, top)
	}
}

func TestCannotLeaveTheWorld(t *testing.T) {
	for _, c := range []struct {
		name string
		yaw  float64
		axis int
	}{{"-X", math.Pi, 0}, {"-Z", -math.Pi / 2, 2}} {
		t.Run(c.name, func(t *testing.T) {
			w := arena()
			p := Spawn(w, 6, 6)
			run(t, w, &p, Input{Forward: 1, Sprint: true, Jump: true, Yaw: c.yaw}, 300)
			if !near(p.Pos[c.axis], HalfWidth) {
				t.Errorf("at %v, want stopped at the world edge at %v", p.Pos[c.axis], HalfWidth)
			}
		})
	}
	t.Run("the far corner", func(t *testing.T) {
		w := &world.World{}
		p := Player{Pos: [3]float64{world.WorldSizeX - 4, 0, world.WorldSizeZ - 4}}
		run(t, w, &p, Input{Forward: 1, Sprint: true, Yaw: math.Pi / 4}, 300)
		if !near(p.Pos[0], world.WorldSizeX-HalfWidth) || !near(p.Pos[2], world.WorldSizeZ-HalfWidth) || p.Pos[1] != 0 {
			t.Errorf("at %v, want stopped in the corner on the world floor", p.Pos)
		}
	})
}

// pool digs nothing: it stacks water `depth` blocks deep on the arena floor
// from x = 40 to 70, with a stone bank from x = 70 whose top is `bank` blocks
// above the water surface.
func pool(depth, bank int) *world.World {
	w := arena()
	fill(w, 40, ground, 40, 70, ground+depth, 90, world.Water)
	fill(w, 70, ground, 40, 128, ground+depth+bank, 90, world.Stone)
	return w
}

func TestSinksSlowlyAndSwimsUp(t *testing.T) {
	w := pool(12, 1)
	surface := float64(ground + 12)
	p := Player{Pos: [3]float64{55, surface - 6, 64}}
	for i := 0; i < 90; i++ {
		p.Step(w, Input{})
		if !p.Swimming {
			t.Fatalf("tick %d: not swimming while under water", i)
		}
		if p.Vel[1] < -maxSink {
			t.Fatalf("tick %d: sinking at %v, faster than %v", i, p.Vel[1], maxSink)
		}
	}
	if p.Vel[1] >= 0 {
		t.Fatalf("not sinking: speed %v", p.Vel[1])
	}
	low := p.Pos[1]
	run(t, w, &p, Input{Jump: true}, 60)
	if p.Pos[1] <= low+2 {
		t.Errorf("swam up only %v blocks in a second", p.Pos[1]-low)
	}

	// Holding the swim key keeps the head above water and the feet in it.
	for i := 0; i < 300; i++ {
		p.Step(w, Input{Jump: true})
		if i > 120 && (p.Pos[1] > surface || p.Pos[1]+Height < surface) {
			t.Fatalf("tick %d: feet at %v with the surface at %v", i, p.Pos[1], surface)
		}
	}
}

func TestSwimmingIsSlowerThanWalking(t *testing.T) {
	w := pool(12, 1)
	p := Player{Pos: [3]float64{45, ground + 5, 64}}
	run(t, w, &p, Input{Forward: 1}, 60)
	if got := p.Vel[0]; got < 1 || got > walkSpeed*swimFactor+1e-6 {
		t.Errorf("swimming at %v, want between 1 and %v", got, walkSpeed*swimFactor)
	}
}

func TestClimbsOutOfDeepWaterOntoABank(t *testing.T) {
	for bank, wantOut := range map[int]bool{1: true, 2: true, 3: false, 4: false} {
		w := pool(12, bank)
		p := Player{Pos: [3]float64{60, ground + 4, 64}}
		out := false
		for i := 0; i < 600 && !out; i++ {
			run(t, w, &p, Input{Forward: 1, Jump: true}, 1)
			out = p.OnGround && p.Pos[0] > 71 && p.Pos[1] == float64(ground+12+bank)
		}
		if out != wantOut {
			t.Errorf("a bank %d above the water: got out = %v, want %v (at %v)", bank, out, wantOut, p.Pos)
		}
	}
}

func TestWalksOutOfShallowWaterUpABeach(t *testing.T) {
	w := arena()
	fill(w, 40, ground, 40, 70, ground+3, 90, world.Water)
	stairs(w, 1, 5) // the beach rises one block at a time from under the water
	p := Player{Pos: [3]float64{60, ground, 64}}
	run(t, w, &p, Input{Forward: 1}, 300)
	if p.Pos[1] != ground+5 {
		t.Errorf("height %v, want the top of the beach at %d", p.Pos[1], ground+5)
	}
}

func TestFreeLiftsAPlayerOutOfTheGround(t *testing.T) {
	w := arena()
	fill(w, 60, ground, 60, 68, ground+7, 68, world.Stone)
	p := Player{Pos: [3]float64{64, ground + 2.5, 64}}
	p.Free(w)
	if p.Pos[1] != ground+7 {
		t.Errorf("feet at %v, want the top of the block at %d", p.Pos[1], ground+7)
	}
	q := Player{Pos: [3]float64{20, ground + 2.5, 20}}
	q.Free(w)
	if q.Pos[1] != ground+2.5 {
		t.Errorf("a player in open air was moved to %v", q.Pos[1])
	}
}

func TestFreeAndSpawnBringAPlayerIntoTheWorld(t *testing.T) {
	w := arena()
	p := Player{Pos: [3]float64{-50, -20, world.WorldSizeZ + 9}}
	p.Free(w)
	if want := [3]float64{HalfWidth, 0, world.WorldSizeZ - HalfWidth}; p.Pos != want {
		t.Errorf("freed to %v, want %v", p.Pos, want)
	}
	q := Spawn(w, -3, 1e9)
	if blocked(w, q.Pos) || q.Pos[0] != HalfWidth || q.Pos[2] != world.WorldSizeZ-HalfWidth {
		t.Errorf("spawned at %v, want the nearest column inside the world", q.Pos)
	}
}

func TestFreeCopesWithAPositionThatIsNotANumber(t *testing.T) {
	w := arena()
	p := Player{Pos: [3]float64{math.NaN(), math.NaN(), math.Inf(1)}}
	p.Free(w)
	if want := [3]float64{HalfWidth, 0, world.WorldSizeZ - HalfWidth}; p.Pos != want { // no arena floor out there
		t.Errorf("freed to %v, want %v", p.Pos, want)
	}
}

func TestBadInputMovesNothing(t *testing.T) {
	w := arena()
	for _, in := range []Input{
		{Forward: math.NaN()},
		{Forward: 1, Right: math.Inf(1)},
		{Forward: 1, Yaw: math.NaN()},
		{Forward: 1, Yaw: math.Inf(-1)},
	} {
		p := Spawn(w, 64, 64)
		run(t, w, &p, in, 30)
		if p.Pos != [3]float64{64, ground, 64} {
			t.Errorf("input %+v moved the player to %v", in, p.Pos)
		}
	}
	// Input past full tilt is no faster than full tilt.
	p := Spawn(w, 64, 64)
	run(t, w, &p, Input{Forward: 50}, 120)
	if !near(p.Vel[0], walkSpeed) {
		t.Errorf("speed %v with an oversized input, want %v", p.Vel[0], walkSpeed)
	}
}

func TestSameInputsGiveTheSameMovement(t *testing.T) {
	walk := func() Player {
		w := arena()
		stairs(w, 1, 4)
		p := Spawn(w, 64, 64)
		rng := rand.New(rand.NewSource(7))
		for i := 0; i < 600; i++ {
			p.Step(w, Input{Forward: 1, Right: rng.Float64() - 0.5, Yaw: rng.Float64(), Jump: rng.Intn(9) == 0})
		}
		return p
	}
	if a, b := walk(), walk(); a != b {
		t.Errorf("two identical runs ended differently:\n%+v\n%+v", a, b)
	}
}

// TestNeverEntersABlockOnTheLand wanders the generated land with random
// input and checks the body after every tick.
func TestNeverEntersABlockOnTheLand(t *testing.T) {
	land := worldgen.New(1, 2)
	w := land.Generate()
	g := land.Grid()
	heartX, heartZ := g.Centre(hexgrid.Hex{})
	homeX, homeZ := g.Centre(hexgrid.Old.Place(1))
	fogX, fogZ := g.Centre(hexgrid.Old.Place(4))
	starts := [][2]float64{
		{heartX, heartZ},                             // on the heart's hearth
		{homeX + 5, homeZ + 5},                       // beside a player's hearth
		{(heartX + homeX) / 2, (heartZ + homeZ) / 2}, // on the road at a border
		{heartX + 60, heartZ - 40},                   // open country
		{fogX, fogZ},                                 // fogged land
		{fogX + g.Side*0.98, fogZ},                   // the edge of the land
		{3, 3},                                       // where no land is
	}
	for n, at := range starts {
		rng := rand.New(rand.NewSource(int64(n) + 1))
		p := Spawn(w, at[0], at[1])
		if blocked(w, p.Pos) {
			t.Fatalf("start %d: spawned inside a block at %v", n, p.Pos)
		}
		in := Input{}
		for i := 0; i < 6000; i++ {
			if i%45 == 0 {
				in = Input{
					Forward: float64(rng.Intn(3) - 1),
					Right:   float64(rng.Intn(3) - 1),
					Yaw:     rng.Float64() * 2 * math.Pi,
					Jump:    rng.Intn(3) == 0,
					Sprint:  rng.Intn(2) == 0,
				}
			}
			p.Step(w, in)
			if blocked(w, p.Pos) {
				t.Fatalf("start %d tick %d: inside a block at %v", n, i, p.Pos)
			}
			for a := 0; a < 3; a++ {
				if math.IsNaN(p.Pos[a]) || math.IsNaN(p.Vel[a]) {
					t.Fatalf("start %d tick %d: not a number in %+v", n, i, p)
				}
			}
		}
	}
}

func TestClockTurnsFramesIntoWholeTicks(t *testing.T) {
	var c Clock
	total := 0
	for i := 0; i < 144; i++ { // one second of frames at 144 a second
		ticks, into := c.Advance(1.0 / 144)
		if into < 0 || into >= 1 {
			t.Fatalf("frame %d: %v of the way into the next tick", i, into)
		}
		total += ticks
	}
	if total < 59 || total > 60 {
		t.Errorf("%d ticks in one second, want 60", total)
	}

	var slow Clock
	if ticks, _ := slow.Advance(10); ticks != 15 {
		t.Errorf("a 10 second pause ran %d ticks, want it capped at 15", ticks)
	}
	var odd Clock
	for _, dt := range []float64{0, -1, math.NaN()} {
		if ticks, into := odd.Advance(dt); ticks != 0 || into != 0 {
			t.Errorf("a frame time of %v ran %d ticks, %v into the next", dt, ticks, into)
		}
	}
}

// TestStartingAndStoppingAreQuickButNotInstant is the feel of an action
// game: the body answers at once, without a jump in speed.
func TestStartingAndStoppingAreQuickButNotInstant(t *testing.T) {
	w := arena()
	p := Spawn(w, 64, 64)
	run(t, w, &p, Input{}, 2)

	ticks := 0
	for ; p.Vel[0] < 0.9*walkSpeed; ticks++ {
		if ticks > 600 {
			t.Fatal("never reached a run")
		}
		p.Step(w, Input{Forward: 1})
		if ticks == 0 && p.Vel[0] > 0.4*walkSpeed {
			t.Errorf("after one tick the speed is %v: that is a jump in speed", p.Vel[0])
		}
	}
	if s := float64(ticks) * Tick; s < 0.06 || s > 0.16 {
		t.Errorf("reaching a run takes %.2f s, want 0.06 to 0.16", s)
	}

	run(t, w, &p, Input{Forward: 1}, 120)
	ticks = 0
	for ; p.Vel[0] > 0.1*walkSpeed; ticks++ {
		if ticks > 600 {
			t.Fatal("never stopped")
		}
		p.Step(w, Input{})
	}
	if stop := float64(ticks) * Tick; stop < 0.05 || stop > 0.14 {
		t.Errorf("stopping takes %.2f s, want 0.05 to 0.14", stop)
	}

	// In the air there is far less control than on the ground.
	q := Spawn(w, 64, 64)
	q.Pos[1] += 40
	for i := 0; i < 12; i++ {
		q.Step(w, Input{Forward: 1})
	}
	if q.OnGround || q.Vel[0] > 0.5*walkSpeed {
		t.Errorf("after 0.2 s in the air: on the ground %v, speed %v, want well under a run", q.OnGround, q.Vel[0])
	}
}

func TestDodgeRoll(t *testing.T) {
	w := arena()
	ticksOf := func(seconds float64) int { return int(math.Round(seconds / Tick)) }

	// Standing still, a roll goes the way the player faces.
	p := Spawn(w, 64, 64)
	run(t, w, &p, Input{}, 2)
	start := p.Pos
	p.Step(w, Input{Roll: true, Yaw: math.Pi / 2})
	if r := p.Rolling(); !(r > 0 && r < 0.2) {
		t.Fatalf("just after the key, Rolling is %v, want a little above 0", r)
	}
	last, fastest := p.Rolling(), 0.0
	for i := 1; i < ticksOf(rollTime); i++ {
		// Steering, jumping and the roll key are all ignored during a roll.
		p.Step(w, Input{Forward: -1, Right: 1, Jump: true, Roll: true})
		if r := p.Rolling(); i < ticksOf(rollTime)-1 && !(r > last) {
			t.Fatalf("tick %d: Rolling went from %v to %v, want it to rise", i, last, r)
		} else {
			last = r
		}
		fastest = math.Max(fastest, p.Vel[2])
		if p.Pos[1] != ground {
			t.Fatalf("tick %d: left the ground during a roll: height %v", i, p.Pos[1])
		}
	}
	if !near(fastest, rollSpeed) && !(fastest > sprintSpeed+2) {
		t.Errorf("fastest roll speed %v, want near %v", fastest, rollSpeed)
	}
	if dz, dx := p.Pos[2]-start[2], p.Pos[0]-start[0]; dz < 5 || dz > 9 || math.Abs(dx) > 0.3 {
		t.Errorf("the roll moved %v along +Z and %v along X, want 5 to 9 blocks straight along +Z", dz, dx)
	}
	run(t, w, &p, Input{}, 2)
	if p.Rolling() != 0 {
		t.Errorf("Rolling is %v after the roll ended", p.Rolling())
	}

	// RollWait tells how much of the wait is left, for the HUD.
	if wait := p.RollWait(); !(wait > 0 && wait < 1) {
		t.Errorf("RollWait is %v after the roll ended, want part of the wait", wait)
	}

	// The key does nothing until the wait is over.
	run(t, w, &p, Input{}, ticksOf(rollWait-rollTime)-12)
	p.Step(w, Input{Roll: true})
	if p.Rolling() != 0 {
		t.Error("a second roll started before the wait was over")
	}
	run(t, w, &p, Input{}, 20)
	if wait := p.RollWait(); wait != 0 {
		t.Errorf("RollWait is %v once the wait is over, want 0", wait)
	}
	p.Step(w, Input{Roll: true})
	if p.Rolling() == 0 {
		t.Error("no roll after the wait was over")
	}

	// A roll goes the way the player is moving, not the way they face.
	q := Spawn(w, 64, 64)
	run(t, w, &q, Input{}, 2)
	from := q.Pos
	q.Step(w, Input{Roll: true, Right: 1})
	run(t, w, &q, Input{}, ticksOf(rollTime))
	if dz, dx := q.Pos[2]-from[2], q.Pos[0]-from[0]; dz < 5 || math.Abs(dx) > 0.3 {
		t.Errorf("a roll while stepping right moved %v along +Z and %v along X", dz, dx)
	}

	// No roll in the air or in the water.
	a := Spawn(w, 64, 64)
	a.Pos[1] += 30
	a.Step(w, Input{Roll: true})
	if a.Rolling() != 0 {
		t.Error("a roll started in the air")
	}
	// Input that is not a number still lets the roll key through, and the
	// roll goes the way the body faces by default.
	b := Spawn(w, 64, 64)
	run(t, w, &b, Input{}, 2)
	b.Step(w, Input{Roll: true, Forward: math.NaN()})
	if b.Rolling() == 0 || math.IsNaN(b.Vel[0]) {
		t.Errorf("with a bad input: Rolling %v, speed %v", b.Rolling(), b.Vel[0])
	}
}

// corners makes the footprint test Confine takes from a test of one point.
func corners(open func(x, z float64) bool) func(x, z float64) bool {
	return func(x, z float64) bool { return FitsOpen(x, z, open) }
}

func TestConfine(t *testing.T) {
	w := new(world.World)
	for x := 0; x < 40; x++ {
		for z := 0; z < 40; z++ {
			w.Set(x, 0, z, world.Stone)
		}
	}
	// Open ground is where x is under 20.
	open := func(x, z float64) bool { return x < 20 }
	at := func(x, z float64) Player { return Player{Pos: [3]float64{x, 1, z}, Vel: [3]float64{3, 0, 2}} }

	// A step that stays on open ground is kept.
	p := at(10, 10)
	p.Confine(w, [3]float64{9, 1, 9}, corners(open))
	if p != at(10, 10) {
		t.Errorf("a step on open ground was changed: %+v", p)
	}
	// The body counts, not only its middle: its edge may not cross.
	p = at(20-HalfWidth+0.1, 12)
	p.Confine(w, [3]float64{19, 1, 11}, corners(open))
	if p.Pos != [3]float64{19, 1, 12} || p.Vel != [3]float64{0, 0, 2} {
		t.Errorf("a step over the edge: %+v, want to slide along it", p)
	}
	// The same along the other axis.
	openZ := func(x, z float64) bool { return z < 20 }
	p = at(12, 20.2)
	p.Confine(w, [3]float64{11, 1, 19}, corners(openZ))
	if p.Pos != [3]float64{12, 1, 19} || p.Vel != [3]float64{3, 0, 0} {
		t.Errorf("a step over the other edge: %+v", p)
	}
	// Into a corner: neither axis alone is open, so the step is undone.
	p = at(20.1, 20.1)
	p.Confine(w, [3]float64{19, 1, 19}, corners(func(x, z float64) bool { return x < 19.9 && z < 19.9 }))
	if p.Pos != [3]float64{19, 1, 19} || p.Vel != [3]float64{} {
		t.Errorf("a step into a corner: %+v", p)
	}
	// A player who starts off open ground is left alone, to walk back.
	p = at(25, 10)
	p.Confine(w, [3]float64{26, 1, 10}, corners(open))
	if p != at(25, 10) {
		t.Errorf("a player off open ground was moved: %+v", p)
	}
	// Sliding back must not put the body inside a block: where the ground
	// behind is higher, the whole step is undone.
	for y := 1; y < 4; y++ {
		w.Set(18, y, 12, world.Stone)
		w.Set(19, y, 12, world.Stone)
	}
	p = Player{Pos: [3]float64{20.2, 1, 12.5}, Vel: [3]float64{3, -1, 0}}
	p.Confine(w, [3]float64{19, 4, 12.5}, corners(open))
	if p.Pos != [3]float64{19, 4, 12.5} || p.Vel != [3]float64{} || blocked(w, p.Pos) {
		t.Errorf("a slide back into higher ground: %+v", p)
	}
}

// The playground shows an action over a dodge roll for as long as the
// game's roll lasts (issue #202).
func TestThePosePreviewRollsAsLongAsTheGame(t *testing.T) {
	if pose.RollTime != rollTime {
		t.Errorf("pose.RollTime is %v s, the game's roll %v s", pose.RollTime, rollTime)
	}
}

func TestTheBodyStandsOnChippedGroundAtItsHeight(t *testing.T) {
	w := arena()
	// The top half of the ground under the body is chipped away.
	for x := 60; x < 70; x++ {
		for z := 60; z < 70; z++ {
			for sy := world.Parts / 2; sy < world.Parts; sy++ {
				for sz := 0; sz < world.Parts; sz++ {
					for sx := 0; sx < world.Parts; sx++ {
						w.TakePiece(x, ground-1, z, sx, sy, sz)
					}
				}
			}
		}
	}
	p := Spawn(w, 64.5, 64.5)
	run(t, w, &p, Input{}, 60)
	if want := float64(ground) - 0.5; math.Abs(p.Pos[1]-want) > 0.01 || !p.OnGround {
		t.Fatalf("on half-chipped ground the feet are at %.3f, want %.3f", p.Pos[1], want)
	}
	// Walking off the chipped ground onto the whole ground steps up half a
	// block, and back down again.
	run(t, w, &p, Input{Forward: 1}, 60) // yaw 0 walks along +X
	if p.Pos[0] < 71 || math.Abs(p.Pos[1]-float64(ground)) > 0.01 {
		t.Fatalf("off the chipped ground she is at %.2f, %.3f", p.Pos[0], p.Pos[1])
	}
}

func TestPiecesStopTheBodyWhereTheyAre(t *testing.T) {
	w := arena()
	// A wall of blocks across the way built in their far half only: from
	// x 66.5 to 67.
	for z := 60; z < 70; z++ {
		for y := ground; y < ground+4; y++ {
			for sy := 0; sy < world.Parts; sy++ {
				for sz := 0; sz < world.Parts; sz++ {
					for sx := world.Parts / 2; sx < world.Parts; sx++ {
						w.AddPiece(66, y, z, sx, sy, sz, world.Stone)
					}
				}
			}
		}
	}
	p := Spawn(w, 64, 64.5)
	run(t, w, &p, Input{Forward: 1}, 60)
	if front := p.Pos[0] + HalfWidth; math.Abs(front-66.5) > 0.01 {
		t.Errorf("the body stopped with its front at %.3f, want 66.5, against the pieces", front)
	}
}
