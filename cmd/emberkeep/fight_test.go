package main

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/cmd/internal/impact"
	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/world"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
)

// fighter gives a game with a player on their own land, on a stone floor
// whose top is at a height of 11, holding the first weapon.
func fighter() *game {
	w := new(world.World)
	for x := ownX - 12; x <= ownX+12; x++ {
		for z := ownZ - 12; z <= ownZ+12; z++ {
			w.Set(x, 10, z, world.Stone)
		}
	}
	g := &game{valley: w, land: worldgen.New(1, 1), eye: [3]float64{ownX + 0.5, 11 + physics.EyeHeight, ownZ + 0.5}}
	g.player.Pos = [3]float64{ownX + 0.5, 11, ownZ + 0.5}
	g.fight.Hold(combat.SwordAndShield)
	return g
}

// pass lets time pass for the body and the waits.
func (g *game) pass(seconds float64) {
	for t := 0.0; t < seconds; t += 1.0 / 60 {
		g.fight.Advance(1.0 / 60)
		g.anim.Advance(pose.Input{Ground: true}, 1.0/60)
	}
}

func TestTheModeChanges(t *testing.T) {
	g := fighter()
	if g.mode != building {
		t.Fatal("a game does not start in build mode")
	}
	g.target = target{ok: true}
	g.changeMode()
	if g.mode != fighting || g.target.ok {
		t.Fatalf("mode %v, and a block is still aimed at: %v", g.mode, g.target.ok)
	}
	if g.preview() != nil {
		t.Error("a block is framed in fighting mode")
	}
	// Back on the player's own land, with a skill put away.
	g.fight.Aim(1)
	g.changeMode()
	if _, n := g.fight.Aimed(); g.mode != building || n != 0 || g.saidFor != 0 {
		t.Fatalf("mode %v, skill %d aimed, said %q", g.mode, n, g.said)
	}
	// Away from it, build mode is refused, and the player is told.
	g.changeMode()
	g.player.Pos[0], g.player.Pos[2] = world.WorldSizeX/2, world.WorldSizeZ/2 // the heart
	if g.ownLand() {
		t.Fatal("the heart is the player's own land")
	}
	g.changeMode()
	if g.mode != fighting || g.said == "" || !(g.saidFor > 0) {
		t.Errorf("away from home: mode %v, said %q for %v s", g.mode, g.said, g.saidFor)
	}
	// What is said goes away.
	g.passLines(sayTime + 0.1)
	if g.saidFor != 0 {
		t.Errorf("the line still shows for %v s", g.saidFor)
	}
}

func TestTheModeChangeWaitsForHeldButtonsToBeReleased(t *testing.T) {
	g := fighter()
	g.hold[0] = holdRepeat{held: true, wait: 0.1}
	g.changeMode()
	if left, right := g.modeButtons(true, false); left || right {
		t.Fatal("the button held across the mode change was accepted")
	}
	if g.hold != [2]holdRepeat{} {
		t.Error("a held build action can still repeat after the mode change")
	}
	if left, right := g.modeButtons(false, false); left || right {
		t.Fatal("releasing the held button acted")
	}
	if left, right := g.modeButtons(true, false); !left || right {
		t.Error("a new press after the release was not accepted")
	}
}

func TestAClickSwingsAndAnAimedClickSlams(t *testing.T) {
	g := fighter()
	g.mode = fighting
	if !g.attack() {
		t.Fatal("a click started nothing")
	}
	if act, _, _, _ := g.anim.Acting(); act != pose.Slash {
		t.Fatalf("a click started %+v", act)
	}
	// In the middle of a blow, a click starts nothing and an aim is kept.
	g.fight.Aim(1)
	if g.attack() {
		t.Error("a blow started in the middle of another")
	}
	if _, n := g.fight.Aimed(); n != 1 {
		t.Error("the aim was lost")
	}
	if left, _ := g.fight.Waiting(1); left != 0 {
		t.Error("the slam waits, and was not used")
	}
	g.pass(pose.Slash.Length() + 0.05)
	if !g.free() {
		t.Fatal("the body is not free after the swing")
	}
	if !g.attack() {
		t.Fatal("the aimed click started nothing")
	}
	if act, _, _, _ := g.anim.Acting(); act != pose.Slam {
		t.Fatalf("the aimed click started %+v", act)
	}
	if left, _ := g.fight.Waiting(1); left != combat.SwordAndShield.Skills[0].Wait {
		t.Errorf("the slam waits %v s", left)
	}
	// While it waits its key aims nothing, and a click swings.
	g.pass(pose.Slam.Length() + 0.05)
	if g.fight.Aim(1) {
		t.Error("the slam was aimed while it waits")
	}
	if !g.attack() {
		t.Fatal("a click started nothing after the slam")
	}
	if act, _, _, _ := g.anim.Acting(); act != pose.Slash {
		t.Errorf("a click while the slam waits started %+v", act)
	}
	// After the wait it can be aimed again.
	g.pass(combat.SwordAndShield.Skills[0].Wait)
	if !g.fight.Aim(1) {
		t.Error("the slam was not aimed after its wait")
	}
	// A body that flies or swims starts nothing.
	g.flying = true
	if g.free() || g.attack() {
		t.Error("a flying body struck")
	}
	g.flying, g.player.Swimming = false, true
	if g.free() || g.attack() {
		t.Error("a swimming body struck")
	}
	if _, n := g.fight.Aimed(); n != 1 {
		t.Error("the aim was lost by a click that started nothing")
	}
}

func TestTheShapeOnTheGround(t *testing.T) {
	g := fighter()
	if g.cover() != nil {
		t.Error("a shape shows in build mode")
	}
	g.mode = fighting
	if g.cover() != nil {
		t.Error("a shape shows with nothing aimed and no blow")
	}
	// The aimed slam: in front of the body, on the floor.
	g.fight.Aim(1)
	g.turned = 0 // facing +X
	s := g.cover()
	if s == nil || len(s.Squares) == 0 || s.Colour != impact.WithShare(impact.Friendly, impact.AimFill) || s.Side != impact.Step {
		t.Fatalf("the aimed slam shows %+v", s)
	}
	// It is a straight strip: as long as the slam reaches, and as wide as
	// it is, on both sides of the facing line.
	far, left, right := 0.0, 0.0, 0.0
	for _, q := range s.Squares {
		if q[1] != 11 {
			t.Fatalf("a square is at a height of %v, and the floor is at 11", q[1])
		}
		dx, dz := float64(q[0])+impact.Step/2-g.eye[0], float64(q[2])+impact.Step/2-g.eye[2]
		if dx < 0 || !pose.Slam.Hits(pose.Slam.Reach, dx, dz) {
			t.Fatalf("the square at %v, %v is not in front and in reach", dx, dz)
		}
		far, left, right = math.Max(far, dx), math.Min(left, dz), math.Max(right, dz)
	}
	if far < pose.Slam.Reach-impact.Step {
		t.Errorf("the shape ends at %v, and the slam reaches %v", far, pose.Slam.Reach)
	}
	if half := pose.Slam.Wide / 2; right < half-impact.Step || left > -half+impact.Step {
		t.Errorf("the shape goes from %v to %v across, and the slam is %v wide", left, right, pose.Slam.Wide)
	}
	// A step up is covered at its own height; a deep pit and what is past
	// the edge of the ground are left out.
	whole := len(s.Squares)
	g.valley.Set(ownX+2, 11, ownZ, world.Stone)
	for y := 0; y <= 10; y++ {
		g.valley.Set(ownX+1, y, ownZ+1, world.Air)
	}
	s = g.cover()
	step, pit := false, false
	for _, q := range s.Squares {
		x, z := int(math.Floor(float64(q[0])+impact.Step/2)), int(math.Floor(float64(q[2])+impact.Step/2))
		if x == ownX+2 && z == ownZ {
			step = step || q[1] == 12
			if q[1] != 12 {
				t.Errorf("the step is covered at %v", q[1])
			}
		}
		pit = pit || (x == ownX+1 && z == ownZ+1)
	}
	if !step || pit || len(s.Squares) >= whole {
		t.Errorf("a step covered: %v; a pit covered: %v; %d squares of %d", step, pit, len(s.Squares), whole)
	}
	// A blow under way shows its own shape, bright when it lands.
	g = fighter()
	g.mode = fighting
	g.attack()
	if s := g.cover(); s == nil || s.Colour != impact.WithShare(impact.Friendly, impact.BlowFill) {
		t.Fatalf("a swing under way shows %+v", s)
	}
	g.pass(pose.Slash.HitTime() + 0.02)
	if s := g.cover(); s == nil || s.Colour != impact.WithShare(impact.Friendly, impact.HitFill) {
		t.Errorf("at the hit the shape is %+v", s)
	}
	g.pass(pose.Slash.Length())
	if g.cover() != nil {
		t.Error("the shape stays after the blow")
	}
	// Nothing shows for a body that flies.
	g.fight.Aim(1)
	g.flying = true
	if g.cover() != nil {
		t.Error("a shape shows under a flying body")
	}
}

// TestTheShapeFlashesOnRelease checks issue #167: the pale line of the
// player's own shape is the normal width while a skill is aimed, wide when
// it is released, and back to normal after the hold and the fade. A cancel
// gives no flash.
func TestTheShapeFlashesOnRelease(t *testing.T) {
	g := fighter()
	g.mode = fighting
	g.fight.Aim(1)
	if s := g.cover(); s == nil || s.Pale != impact.EdgeWidth {
		t.Fatalf("the aimed slam shows a pale line %v, want the normal pale line", paleOf(s))
	}
	// A cancel: right-click and Esc both put the aim away. Nothing
	// shows, so nothing flashes.
	g.fight.PutAway()
	if s := g.cover(); s != nil {
		t.Fatalf("a cancelled aim shows %+v", paleOf(s))
	}
	// The release: the slam fires, and its line is wide at once.
	g.fight.Aim(1)
	if !g.attack() {
		t.Fatal("the aimed click started nothing")
	}
	if s := g.cover(); s == nil || s.Pale != impact.ReleaseLine || impact.ReleaseLine <= impact.EdgeWidth {
		t.Fatalf("at the release the slam shows a pale line %v, want a pale line %v wide", paleOf(s), impact.ReleaseLine)
	}
	g.pass(impact.ReleaseHold + impact.ReleaseFade + 0.02)
	if s := g.cover(); s == nil || s.Pale != impact.EdgeWidth {
		t.Errorf("after the flash the slam shows a pale line %v, want the normal pale line", paleOf(s))
	}
	// The swing has no aim: it flashes on its press.
	g.pass(pose.Slam.Length())
	if !g.attack() {
		t.Fatal("a click started nothing")
	}
	if s := g.cover(); s == nil || s.Pale != impact.ReleaseLine {
		t.Errorf("at its press the swing shows a pale line %v, want a pale line %v wide", paleOf(s), impact.ReleaseLine)
	}
}

// paleOf gives the width of a shape's pale line, or -1 for no shape.
func paleOf(s *impact.Shape) float32 {
	if s == nil {
		return -1
	}
	return s.Pale
}

func TestTheGroundNearTheFeet(t *testing.T) {
	w := new(world.World)
	w.Set(5, 10, 5, world.Stone)
	w.Set(5, 20, 5, world.Stone) // a roof
	w.Set(6, 10, 6, world.Leaves)
	w.Set(7, 10, 7, world.Water)
	for _, c := range []struct {
		name    string
		x, z    int
		feet    float64
		want    float32
		wantHas bool
	}{
		{"the floor under the feet", 5, 5, 11, 11, true},
		{"from a step above", 5, 5, 13, 11, true},
		{"from too far above", 5, 5, 15.5, 0, false},
		{"under a roof the floor counts, not the roof", 5, 5, 11.5, 11, true},
		{"leaves are not ground", 6, 6, 11, 0, false},
		{"water is", 7, 7, 11, 11, true},
		{"nothing there", 9, 9, 11, 0, false},
		{"at the bottom of the world", 5, 5, 0, 0, false},
	} {
		got, has := floorNear(w, c.x, c.z, c.feet)
		if got != c.want || has != c.wantHas {
			t.Errorf("%s: %v, %v; want %v, %v", c.name, got, has, c.want, c.wantHas)
		}
	}
}

// Issue #83: pressing the slam's key while it waits must not aim it. The
// steps are the playtest's: fighting mode, 1, a click, then 1 again while
// the slot counts down.
func TestTheSlamsKeyDoesNothingWhileItWaits(t *testing.T) {
	g := fighter()
	g.mode = fighting
	if !g.fight.Aim(1) || !g.attack() {
		t.Fatal("the slam could not be aimed and used")
	}
	wait := combat.SwordAndShield.Skills[0].Wait
	for _, after := range []float64{0.5, wait / 2, wait - 0.2} {
		g.pass(after - g.waited(1))
		if left, _ := g.fight.Waiting(1); left <= 0 {
			t.Fatalf("at %v s the slam no longer waits", after)
		}
		if g.fight.Aim(1) {
			t.Errorf("at %v s, while it waits, 1 aims the slam", after)
		}
		if s, _ := g.fight.Aimed(); s != nil {
			t.Errorf("at %v s, while it waits, a skill shows as aimed", after)
		}
	}
	// Once the wait is over, 1 aims it again.
	g.pass(1)
	if !g.fight.Aim(1) {
		t.Error("the slam cannot be aimed after its wait")
	}
}

// waited gives how long skill n has waited so far.
func (g *game) waited(n int) float64 {
	left, _ := g.fight.Waiting(n)
	return g.fight.Weapon().Skills[n-1].Wait - left
}
