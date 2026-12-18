package main

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/fluidity"
	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// frames plays n frames of dt seconds as the game loop does: the body's
// ticks first, then the animation.
func (g *game) frames(n int, dt float64, in physics.Input) {
	for i := 0; i < n; i++ {
		ticks, _ := g.clock.Advance(dt)
		for j := 0; j < ticks; j++ {
			g.tick(in)
		}
		g.animate(dt)
	}
}

// stepGame is a fighter facing yaw that has a blow ready: the slash, or
// the slam with skill 1 aimed.
func stepGame(t *testing.T, yaw float64, skill int) (*game, *[]proto.Request) {
	g, asked := comboGame(t)
	g.turned, g.bodyAim = yaw, yaw
	if skill == 1 {
		g.fight.Aim(1)
	}
	return g, asked
}

// The forward step of each blow at 60 frames a second (#235): the body
// moves the blow's distance along the yaw the blow began with and sent,
// all of it by the hit, even when the body turns during the blow.
func TestEachBlowStepsTheBodyForward(t *testing.T) {
	const fps = 60
	for _, c := range []struct {
		name  string
		skill int
		step  int // the combo's step (#243)
		dist  float64
	}{
		{"slash", 0, combat.StepSlash, 0.5},
		{"slash up", 0, combat.StepSlashBack, 0.4},
		{"finisher", 0, combat.StepFinisher, 0.6},
		{"slam", 1, combat.StepSlash, 0.8},
	} {
		t.Run(c.name, func(t *testing.T) {
			yaw := 0.7
			g, asked := stepGame(t, yaw, c.skill)
			if c.step > 0 {
				// Click in each window: the next step starts at its
				// moment on the combo's clock.
				g.click()
				for n := 1; n <= c.step; n++ {
					g.frames(18, 1.0/fps, physics.Input{}) // 300 ms into the step
					g.click()
					for i := 0; i < fps && len(strikes(*asked)) < n+1; i++ {
						g.frames(1, 1.0/fps, physics.Input{})
					}
				}
				if g.step != c.step || !combat.OnTrack(acting(g)) {
					t.Fatalf("the body does %v at step %d, want the combo at step %d", actName(g), g.step, c.step)
				}
			}
			start := g.player.Pos
			if c.step == 0 {
				g.click()
			}
			act := acting(g)
			g.turned, g.bodyAim = yaw+1, yaw+1 // the body turns: the step does not
			for {
				_, _, _, since := g.anim.Acting()
				// The combo changes clip on its clock (#243): the same blow.
				if (acting(g) != act && !(combat.OnTrack(act) && combat.OnTrack(acting(g)))) || since >= g.blowHit {
					break
				}
				g.frames(1, 1.0/fps, physics.Input{})
			}
			g.frames(1, 1.0/fps, physics.Input{}) // the tick after the hit
			dx, dz := g.player.Pos[0]-start[0], g.player.Pos[2]-start[2]
			if d := math.Hypot(dx, dz); math.Abs(d-c.dist) > 1e-9 {
				t.Errorf("stepped %v by the hit, want %v", d, c.dist)
			}
			if math.Abs(math.Atan2(dz, dx)-yaw) > 1e-9 {
				t.Errorf("stepped towards %v, want the blow's yaw %v", math.Atan2(dz, dx), yaw)
			}
			got := strikes(*asked)
			if s := got[len(got)-1]; s.Yaw != yaw {
				t.Errorf("Strike yaw %v, want the step's %v", s.Yaw, yaw)
			}
			// The position reported to the server includes the step.
			g.report(reportEvery)
			if m, ok := (*asked)[len(*asked)-1].(proto.Moved); !ok || m.Pos != g.player.Pos {
				t.Errorf("reported %+v, want the stepped position %v", (*asked)[len(*asked)-1], g.player.Pos)
			}
			at := g.player.Pos
			g.frames(60, 1.0/fps, physics.Input{})
			if g.player.Pos != at {
				t.Errorf("moved from %v to %v after the hit", at, g.player.Pos)
			}
		})
	}
}

// A wall in the way stops the step flush against it.
func TestAWallStopsTheStep(t *testing.T) {
	g, _ := stepGame(t, 0, 1)
	x := int(math.Floor(g.player.Pos[0])) + 1
	for z := ownZ - 3; z <= ownZ+3; z++ {
		g.valley.Set(x, 11, z, world.Stone)
		g.valley.Set(x, 12, z, world.Stone)
	}
	g.click()
	g.frames(60, 1.0/60, physics.Input{})
	if want := float64(x) - physics.HalfWidth; math.Abs(g.player.Pos[0]-want) > 1e-9 || g.player.Pos[1] != 11 {
		t.Errorf("at %v, want flush at the wall, x %v", g.player.Pos, want)
	}
}

// The step stops at the edge of a drop taller than step.max_drop_blocks,
// and carries on off one no taller.
func TestALedgeStopsTheStep(t *testing.T) {
	for _, c := range []struct {
		drop  int
		stops bool
	}{{1, false}, {2, true}} {
		g, _ := stepGame(t, 0, 1)
		edge := int(math.Floor(g.player.Pos[0])) + 1
		for x := edge; x <= ownX+12; x++ {
			for z := ownZ - 12; z <= ownZ+12; z++ {
				g.valley.Set(x, 10, z, world.Air)
				g.valley.Set(x, 10-c.drop, z, world.Stone)
			}
		}
		g.player.Pos[0] = float64(edge) - 0.1 // a step from the edge
		g.tick(physics.Input{})
		g.click()
		g.frames(90, 1.0/60, physics.Input{})
		over := g.player.Pos[0] > float64(edge)+physics.HalfWidth
		if c.stops && (over || g.player.Pos[1] != 11) {
			t.Errorf("drop %d: at %v, want stopped at the edge", c.drop, g.player.Pos)
		}
		if !c.stops && (!over || g.player.Pos[1] != float64(11-c.drop)) {
			t.Errorf("drop %d: at %v, want past the edge on the floor below", c.drop, g.player.Pos)
		}
	}
}

// A roll that cancels the blow stops the step where it is: the roll moves
// the body, the step no more.
func TestARollStopsTheStep(t *testing.T) {
	g, _ := stepGame(t, 0, 1)
	twin, _ := stepGame(t, 0, 1)
	g.click()
	twin.click()
	g.frames(12, 1.0/60, physics.Input{}) // 200 ms: the slam's step is under way
	twin.frames(12, 1.0/60, physics.Input{})
	if g.player.Pos == twin.player.Pos && g.player.Pos[0] <= ownX+0.5 {
		t.Fatal("the step had not begun")
	}
	g.frames(1, 1.0/60, physics.Input{Roll: true})
	if g.stepping.On() {
		t.Fatal("the roll left the step going")
	}
	// The roll alone, from where the step had got to.
	twin.stepping.Stop()
	twin.frames(1, 1.0/60, physics.Input{Roll: true})
	g.frames(40, 1.0/60, physics.Input{})
	twin.frames(40, 1.0/60, physics.Input{})
	if g.player.Pos != twin.player.Pos {
		t.Errorf("at %v, want %v: the roll alone", g.player.Pos, twin.player.Pos)
	}
}

// The server can put the player down between frames. The step stops with
// that event, before the next frame's physics ticks move the downed body.
func TestGoingDownStopsTheStepBeforeTheNextTick(t *testing.T) {
	g, _ := stepGame(t, 0, 1)
	g.click()
	g.frames(12, 1.0/60, physics.Input{}) // 200 ms: the slam's step is under way
	if !g.stepping.On() {
		t.Fatal("the step had stopped before the player went down")
	}
	g.spar = &sparring{}
	g.sparDowned(proto.Downed{Who: me, At: 1, UpAt: 2})
	before := g.player.Pos
	g.tick(g.held(physics.Input{}))
	if g.stepping.On() || g.player.Pos != before {
		t.Errorf("downed body stepped from %v to %v; step on %v", before, g.player.Pos, g.stepping.On())
	}
}

// With every step 0 the blows leave the body where it stood.
func TestAStepOfNothingChangesNothing(t *testing.T) {
	off := *fluidity.MustBuiltIn()
	off.Step.SlashBlocks, off.Step.SlashBackBlocks, off.Step.SlamBlocks, off.Step.FinisherBlocks = 0, 0, 0, 0
	fluidity.Use(&off)
	t.Cleanup(func() { fluidity.Use(nil) })
	for _, skill := range []int{0, 1} {
		g, _ := stepGame(t, 0.3, skill)
		start := g.player.Pos
		g.click()
		g.frames(30, 1.0/60, physics.Input{})
		g.click() // slash up for the slash
		g.frames(30, 1.0/60, physics.Input{})
		g.click() // the finisher
		g.frames(90, 1.0/60, physics.Input{})
		if g.player.Pos != start {
			t.Errorf("skill %d: at %v, want %v", skill, g.player.Pos, start)
		}
	}
}
