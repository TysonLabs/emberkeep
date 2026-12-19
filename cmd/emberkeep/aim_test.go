package main

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/fluidity"
	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

const deg = math.Pi / 180

// aimGame is comboGame with the aim twist on (or off, aim false) and the
// cursor's aim at a yaw.
func aimGame(t *testing.T, on bool, yaw float64) (*game, *[]proto.Request) {
	t.Helper()
	if on {
		pose.AimFrom(fluidity.TunedAim)
	} else {
		pose.AimFrom(nil)
	}
	t.Cleanup(func() { pose.AimFrom(nil) })
	g, asked := comboGame(t)
	g.aiml.yaw, g.aiml.seen = yaw, true
	return g, asked
}

func strikeYaw(t *testing.T, asked []proto.Request) float64 {
	t.Helper()
	for _, r := range asked {
		if s, ok := r.(proto.Strike); ok {
			return s.Yaw
		}
	}
	t.Fatal("no Strike")
	return 0
}

// A blow goes toward the aim: its Strike yaw is the aim, and the body
// turns to face it over 100 ms, then holds it while the blow plays, even
// on the move.
func TestABlowGoesTowardTheAim(t *testing.T) {
	g, asked := aimGame(t, true, 90*deg)
	if !g.attack() {
		t.Fatal("no blow")
	}
	if got := strikeYaw(t, *asked); got != 90*deg {
		t.Errorf("the Strike's yaw is %v°, want the aim's 90", got/deg)
	}
	g.play(50)
	if g.turned <= 10*deg || g.turned >= 89*deg {
		t.Errorf("50 ms in, the body faces %v°: want part of the way", g.turned/deg)
	}
	g.play(51)
	if math.Abs(g.turned-90*deg) > 1e-9 {
		t.Errorf("100 ms in, the body faces %v°, want 90", g.turned/deg)
	}
	// Running the other way during the blow: the body keeps the blow's way.
	g.steer(g.bodyAim, true, 0.001)
	g.bodyAim = 180 * deg // as the movement keys would set it
	g.steer(180*deg, true, 0.001)
	if g.bodyAim != 90*deg {
		t.Errorf("during the blow the body would face %v°, want the blow's 90", g.bodyAim/deg)
	}
	g.play(700) // the blow ends: the facing is free again
	g.bodyAim = 180 * deg
	g.steer(180*deg, true, 0.001)
	if g.bodyAim != 180*deg {
		t.Errorf("after the blow the body is held at %v°", g.bodyAim/deg)
	}
}

// Within 20° of the aim a blow does not turn the body, but goes toward
// the aim.
func TestABlowNearTheAimDoesNotTurn(t *testing.T) {
	g, asked := aimGame(t, true, 15*deg)
	g.attack()
	if got := strikeYaw(t, *asked); got != 15*deg {
		t.Errorf("the Strike's yaw is %v°", got/deg)
	}
	if g.aiml.turn.On() {
		t.Error("the body turns for a blow 15° off the aim")
	}
	// The blow lands where the server judges it, the Strike's way, while
	// the body still turns toward it at its usual rate.
	g.play(10)
	if got := g.blowYaw; math.Abs(got-15*deg) > 1e-12 || g.turned >= 15*deg-1e-6 {
		t.Errorf("the blow lands toward %v° with the body at %v°, want 15 and short of it", got/deg, g.turned/deg)
	}
}

// With the limits at 0 a blow goes the way the body faces, as before, and
// the aim neither turns nor holds the body.
func TestTheAimOffLeavesTheBlowAsBefore(t *testing.T) {
	g, asked := aimGame(t, false, 90*deg)
	g.attack()
	if got := strikeYaw(t, *asked); got != 0 {
		t.Errorf("the Strike's yaw is %v°, want the facing's 0", got/deg)
	}
	g.play(100)
	if g.turned != 0 {
		t.Errorf("the body turned to %v°", g.turned/deg)
	}
	g.steer(0, false, 1)
	if g.bodyAim != 0 {
		t.Errorf("standing, the hips turned to %v°", g.bodyAim/deg)
	}
	// First person: the aim is the facing.
	g, _ = aimGame(t, true, 90*deg)
	g.third = false
	if got := g.aimYaw(); got != g.turned {
		t.Errorf("in first person the aim is %v°, want the facing", got/deg)
	}
}

// Standing still in fighting mode the hips turn toward the aim past 45°,
// and stop 20° from it.
func TestTheGameTurnsTheHipsTowardTheAim(t *testing.T) {
	g, _ := aimGame(t, true, 100*deg)
	for i := 0; i < 60; i++ {
		g.steer(g.bodyAim, false, 1.0/60)
	}
	if math.Abs(g.bodyAim-80*deg) > 1e-6 {
		t.Errorf("the hips face %v°, want 80", g.bodyAim/deg)
	}
	g.aiml.yaw = 120 * deg // 40° off: no turn
	g.steer(g.bodyAim, false, 1.0/60)
	if math.Abs(g.bodyAim-80*deg) > 1e-6 {
		t.Errorf("an aim 40° off turned the hips to %v°", g.bodyAim/deg)
	}
}

// Two games show the same twist: the one aiming sends its aim in Moved,
// and the other draws that player's upper body turned as far as its own.
func TestTwoGamesShowTheSameTwist(t *testing.T) {
	a, sent := aimGame(t, true, 75*deg)
	b, _ := aimGame(t, true, 0)
	b.hear([]proto.Event{proto.Player{Who: 7, Name: "A", Pos: a.player.Pos, Yaw: a.turned}, proto.Stanced{Who: 7, Fighting: true}})
	for i := 0; i < 300; i++ {
		a.player.Vel = [3]float64{}
		a.animate(1.0 / 120)
		a.report(1.0 / 120)
		var m *proto.Moved
		for _, r := range *sent {
			if mv, ok := r.(proto.Moved); ok {
				m = &mv
			}
		}
		if m != nil {
			b.hear([]proto.Event{proto.Player{Who: 7, Name: "A", Pos: m.Pos, Yaw: m.Yaw, Aim: m.Aim}})
		}
		b.crowd(1.0 / 120)
	}
	ac, an := a.anim.AimTwist()
	bc, bn := b.others[7].anim.AimTwist()
	if math.Abs(ac-60) > 1e-6 || math.Abs(an-15) > 1e-6 {
		t.Errorf("the aiming game twists %v° and %v°, want 60 and 15", ac, an)
	}
	if math.Abs(ac-bc) > 1e-6 || math.Abs(an-bn) > 1e-6 {
		t.Errorf("the other game draws %v° and %v°, the aiming one %v° and %v°", bc, bn, ac, an)
	}
}

// Starting a spar sends the current aim with the forced position report,
// and keeps the periodic reporter's cache in step with what the server was
// told. Otherwise another game would show the body facing instead of the
// aim indefinitely when the cursor did not move again.
func TestStartingASparReportsTheAim(t *testing.T) {
	g, asked := aimGame(t, true, 75*deg)
	g.report(1) // the ordinary report has already told the server this aim
	*asked = nil

	g.sparStart()
	if len(*asked) < 1 {
		t.Fatal("starting the spar sent no position")
	}
	moved, ok := (*asked)[0].(proto.Moved)
	if !ok {
		t.Fatalf("the first request is %T, want Moved", (*asked)[0])
	}
	if moved.Aim != 75*deg {
		t.Errorf("the forced report's aim is %v°, want 75", moved.Aim/deg)
	}
	before := len(*asked)
	g.report(1)
	if len(*asked) != before {
		t.Error("the periodic reporter corrected a forced report whose cache should already match")
	}
}

// The blow's forward step goes toward the aim, not the way the body faced
// as the blow began (#239's step, fed by the aim).
func TestTheBlowStepsTowardTheAim(t *testing.T) {
	g, _ := aimGame(t, true, 90*deg) // the aim is +z; the body faces +x
	from := g.player.Pos
	g.attack()
	for i := 0; i < 30; i++ {
		g.tick(physics.Input{})
	}
	dx, dz := g.player.Pos[0]-from[0], g.player.Pos[2]-from[2]
	if dz < 0.05 || math.Abs(dx) > dz/4 {
		t.Errorf("the step moved the body %.3f along x and %.3f along z, want toward +z", dx, dz)
	}
}

// The aim is the camera's way in third-person fighting mode (#284): what
// the reticle in the middle of the screen points along. update takes it
// every frame, with the mouse captured or freed by Tab, so a blow goes
// where the camera looks.
func TestTheAimIsTheCameraWay(t *testing.T) {
	for _, captured := range []bool{true, false} {
		g, asked := aimGame(t, true, 90*deg)
		g.cam.Yaw = float32(30 * deg)
		g.update(captured, captured, 0.01)
		if got := g.aimYaw(); math.Abs(got-30*deg) > 1e-6 {
			t.Fatalf("captured %t: the aim is %v°, want the camera's 30°", captured, got/deg)
		}
		g.attack()
		if got := strikeYaw(t, *asked); math.Abs(got-30*deg) > 1e-6 {
			t.Errorf("captured %t: the Strike's yaw is %v°, want the camera's 30°", captured, got/deg)
		}
	}
}

// No stale aim (#271's guarantee, kept by #284): after the camera turns,
// the very next frame's aim, and the next blow, are the new camera way;
// nothing turns the aim back to where it was before the turn.
func TestTheAimFollowsTheCameraWithNoSnapBack(t *testing.T) {
	g, asked := aimGame(t, true, 0)
	g.cam.Yaw = 0
	g.update(true, true, 0.01)
	g.cam.Yaw = float32(90 * deg) // the mouse turned the camera
	g.update(true, true, 0.01)
	if got := g.aimYaw(); math.Abs(got-90*deg) > 1e-6 {
		t.Fatalf("after the turn the aim is %v°, want the camera's 90°", got/deg)
	}
	// Tab frees the mouse, and the camera keeps where it is: so does the aim.
	for i := 0; i < 10; i++ {
		g.update(false, false, 0.01)
	}
	if got := g.aimYaw(); math.Abs(got-90*deg) > 1e-6 {
		t.Fatalf("with the mouse freed the aim is %v°, want the camera's 90°", got/deg)
	}
	g.attack()
	if got := strikeYaw(t, *asked); math.Abs(got-90*deg) > 1e-6 {
		t.Errorf("the Strike's yaw is %v°, want the camera's 90°", got/deg)
	}
}

// Standing still while the mouse turns the camera, the body follows by
// the hip-turn rule (#235), not at once: a small turn twists only the
// upper body, and past stand_turn_start_deg the hips turn round toward
// the camera's way.
func TestStandingTheBodyFollowsTheCameraByTheHipTurn(t *testing.T) {
	g, _ := aimGame(t, true, 0)
	g.cam.Yaw = 0
	g.update(true, true, 0.01)
	g.cam.Yaw = float32(30 * deg) // under the 45° start
	for i := 0; i < 50; i++ {
		g.update(true, true, 0.01)
	}
	if math.Abs(g.bodyAim) > 1e-6 {
		t.Errorf("a 30° turn moved the hips to %v°, want them to stay", g.bodyAim/deg)
	}
	g.cam.Yaw = float32(90 * deg) // past the start
	g.update(true, true, 0.01)
	if g.bodyAim <= 0 || g.bodyAim >= 89*deg {
		t.Errorf("one frame after a 90° turn the hips face %v°, want on their way, not there at once", g.bodyAim/deg)
	}
	for i := 0; i < 100; i++ {
		g.update(true, true, 0.01)
	}
	if d := math.Abs(90*deg - g.bodyAim); d > 20*deg+1e-6 {
		t.Errorf("a second after a 90° turn the hips face %v°, want within 20° of the camera", g.bodyAim/deg)
	}
}

// Out of fighting mode, and in first person, the aim is the way the body
// faces.
func TestTheCameraAimIsOnlyForFightingInThirdPerson(t *testing.T) {
	g, _ := aimGame(t, true, 0)
	g.turned = 1
	g.cam.Yaw = float32(90 * deg)
	g.update(true, true, 0.01)
	g.mode = building
	if got := g.aimYaw(); got != g.turned {
		t.Errorf("building: the aim is %v°, want the body's %v°", got/deg, g.turned/deg)
	}
	g.mode, g.third = fighting, false
	if got := g.aimYaw(); got != g.turned {
		t.Errorf("first person: the aim is %v°, want the body's %v°", got/deg, g.turned/deg)
	}
}
