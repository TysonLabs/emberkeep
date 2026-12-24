package main

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/fluidity"
	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/view"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// offLine gives how far a place is from the reticle's line, in blocks.
func offLine(g *game, at [3]float64) float64 {
	fx, fy, fz := g.cam.Forward()
	dir := [3]float64{float64(fx), float64(fy), float64(fz)}
	to := minus(at, [3]float64{float64(g.cam.X), float64(g.cam.Y), float64(g.cam.Z)})
	k := dot3(to, dir)
	return math.Sqrt(max(0, dot3(to, to)-k*k))
}

// bothViews runs a test in first and in third person, on a flat floor, with
// the camera turned and tilted, in degrees.
func bothViews(t *testing.T, yaw, pitch float64, f func(t *testing.T, g *game)) {
	for name, third := range map[string]bool{"first person": false, "third person": true} {
		t.Run(name, func(t *testing.T) {
			g := placedGame(t, yaw, pitch)
			g.third = third
			g.aim()
			f(t, g)
		})
	}
}

func near3(a, b [3]float64, by float64) bool { return dist(a, b) <= by }

// Up, down and level, the place aimed at is on the reticle's line (#505).
func TestTheReticlesPlaceIsOnItsLine(t *testing.T) {
	for _, pitch := range []float64{-70, -30, -8, 0, 12, 35, 75} {
		bothViews(t, 20, pitch, func(t *testing.T, g *game) {
			at := g.reticle(24, false)
			if off := offLine(g, at); off > 0.01 && dist(at, g.chestNow()) < 23.9 {
				t.Errorf("at %v° the place is %.3f blocks off the reticle's line", pitch, off)
			}
			fx, fy, fz := g.cam.Forward()
			if d := dot3(minus(at, g.chestNow()), [3]float64{float64(fx), float64(fy), float64(fz)}); d < reticleNear {
				t.Errorf("at %v° the place is %.2f blocks ahead of the body", pitch, d)
			}
		})
	}
}

// A block ahead is what is aimed at, on the face the player sees.
func TestTheReticleStopsAtAWall(t *testing.T) {
	bothViews(t, 0, 10, func(t *testing.T, g *game) {
		x := int(g.player.Pos[0]) + 9
		for y := 11; y < 30; y++ {
			g.valley.Set(x, y, int(math.Floor(g.player.Pos[2])), world.Stone)
		}
		at := g.reticle(24, false)
		if math.Abs(at[0]-float64(x)) > 1e-4 || offLine(g, at) > 0.01 {
			t.Errorf("it aims at %.2f, want the wall's face at x %d", at, x)
		}
	})
}

// A creature on a tower is aimed at where the reticle is on it, not at what
// is behind it, and the way there goes up.
func TestTheReticleIsOnACreatureUpHigh(t *testing.T) {
	bothViews(t, 0, 0, func(t *testing.T, g *game) {
		foot := [3]float64{g.player.Pos[0] + 12, g.player.Pos[1] + 9, g.player.Pos[2]}
		g.things = map[int]*seen{5: {kind: proto.Dummy, pos: foot}}
		// Look at its middle.
		for range 4 {
			at := [3]float64{float64(g.cam.X), float64(g.cam.Y), float64(g.cam.Z)}
			way := minus([3]float64{foot[0], foot[1] + physics.Height/2, foot[2]}, at)
			g.cam.Pitch = float32(math.Atan2(way[1], math.Hypot(way[0], way[2])))
			g.aim()
		}
		at := g.reticle(24, false)
		if !near3(at, [3]float64{foot[0], foot[1] + physics.Height/2, foot[2]}, 0.4) {
			t.Errorf("it aims at %.2f, want the middle of the one at %.2f", at, foot)
		}
	})
}

// What stands between the camera and the body is not aimed at, and a wall right
// before the body is.
func TestTheReticleLooksPastWhatIsBeforeTheBody(t *testing.T) {
	g := placedGame(t, 0, -5)
	pos := g.player.Pos
	g.things = map[int]*seen{5: {kind: proto.Dummy, pos: [3]float64{pos[0] - 4, pos[1], pos[2]}}}
	g.things[5].pos[1] += 1.5 // up in the camera's line
	at := g.reticle(24, false)
	if at[0] < pos[0]+reticleNear {
		t.Errorf("it aims at %.2f, behind the body at %.2f", at, pos)
	}
	g.things = nil
	x := int(math.Floor(pos[0] + physics.HalfWidth + 0.05))
	for y := 11; y < 20; y++ {
		g.valley.Set(x, y, int(math.Floor(pos[2])), world.Stone)
	}
	at = g.reticle(24, false)
	if math.Abs(at[0]-float64(x)) > 1e-4 || offLine(g, at) > 0.01 {
		t.Errorf("with its nose to a wall it aims at %.2f, want the wall's face at x %d", at, x)
	}
}

// A block close before the eyes, with nothing under it, is aimed at in first
// person: a shot along the line of sight would pass under it.
func TestTheReticleIsOnABlockCloseBeforeTheEyes(t *testing.T) {
	for _, c := range []struct{ ahead, pitch float64 }{{0.75, 0}, {0.5, 0}, {0.5, -40}, {0.75, 15}} {
		g := placedGame(t, 0, c.pitch)
		g.third = false
		cell := [3]int{int(math.Floor(g.player.Pos[0])) + 1, int(math.Floor(g.eye[1])), int(math.Floor(g.player.Pos[2]))}
		g.player.Pos[0] = float64(cell[0]) - c.ahead
		g.eye[0] = g.player.Pos[0]
		g.aim()
		g.valley.Set(cell[0], cell[1], cell[2], world.Stone)
		chest := g.chestNow()
		way := minus(g.reticle(24, false), chest)
		far := math.Sqrt(dot3(way, way))
		for i := range way {
			way[i] /= far
		}
		if hit, _, _, ok := view.PickPoint(g.valley, chest, way, 24); !ok || hit != cell {
			t.Errorf("%v ahead at %v°: the shot meets %v (%v), want the block at %v", c.ahead, c.pitch, hit, ok, cell)
		}
	}
}

// keeps says whether a press waits.
func keeps(g *game) bool { kept, _ := g.chain.Kept(); return kept }

// A press kept during a blow starts the next one before the camera is moved
// for the frame: it is still aimed at what the turned view shows.
func TestAKeptShotIsAimedWithTheTurnedView(t *testing.T) {
	g, asked := aimGame(t, true, 0)
	g.third = true
	g.fight.Hold(combat.Of(progress.FireStaff))
	g.aim()
	act := g.fight.Weapon().Basic.Act
	if g.chain.Click(combat.Going{Act: act, Since: act.Length()}, 0, false, fluidity.Tuned()); !keeps(g) {
		t.Fatal("the press is not kept")
	}
	*asked = nil
	g.cam.Yaw += math.Pi / 2
	g.aimFromCamera()
	g.releaseKept()
	g.aim() // as the frame goes on
	want := g.reticle(g.fight.Weapon().Basic.Shot.Range, false)
	for _, r := range *asked {
		if s, ok := r.(proto.Strike); ok {
			if !near3(s.Target, want, 1e-6) {
				t.Errorf("it is aimed at %.2f, and the reticle is on %.2f", s.Target, want)
			}
			return
		}
	}
	t.Fatal("no Strike")
}

// Every blow that shoots tells the server the place under the reticle, and no
// other does.
func TestAStrikeThatShootsTellsThePlace(t *testing.T) {
	g := placedGame(t, 0, 25)
	for _, f := range progress.AllBuilt() {
		w := combat.Of(f)
		for n := 0; n <= len(w.Skills); n++ {
			s := &w.Basic
			if n > 0 {
				s = w.Pick(n)
			}
			at := g.aimsAt(s)
			if want := s.Shot != nil || s.Held != nil; want != (at != [3]float64{}) {
				t.Errorf("%s %d: aimed at %.1f, and shoots or is held: %v", f.ID(), n, at, want)
			}
			if s.Shot != nil && at[1] <= g.chestNow()[1] {
				t.Errorf("%s %d: looking up it aims at %.1f", f.ID(), n, at)
			}
		}
	}
}
