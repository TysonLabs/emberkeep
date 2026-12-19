package main

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// lockedFighter is a fighter in third person in fighting mode, as #284
// plays it: the mouse captured, the reticle in the middle of the screen.
func lockedFighter() *game {
	g := fighter()
	g.mode, g.third = fighting, true
	g.tick(physics.Input{}) // on the ground
	return g
}

// In third-person fighting mode the mouse is captured as Tab says, as in
// build mode (#284), and a menu frees it.
func TestFightingModeCapturesTheMouseInThirdPerson(t *testing.T) {
	g := lockedFighter()
	if !g.wantsMouse(true, false) || g.wantsMouse(false, false) {
		t.Error("in third-person fighting mode the mouse is not captured as Tab says")
	}
	g.at.menu = true
	if g.wantsMouse(true, false) {
		t.Error("with a menu open the mouse is captured")
	}
}

// With the mouse captured a press acts at once: the left button swings and
// the right puts the aimed skill away. There is no tap rule.
func TestACapturedPressActsAtOnce(t *testing.T) {
	g := lockedFighter()
	none := func() int { t.Fatal("the bar was asked with the mouse captured"); return -1 }
	if hit, away := g.fightButtons(true, [2]bool{true, false}, [2]bool{true, false}, none); !hit || away {
		t.Errorf("a left press gives %v %v, want a swing", hit, away)
	}
	// A press let go before the frame still counts (takeClicks).
	if hit, away := g.fightButtons(true, [2]bool{true, false}, [2]bool{}, none); !hit || away {
		t.Errorf("a left press let go within the frame gives %v %v, want a swing", hit, away)
	}
	// Held, it does not swing again by itself.
	if hit, away := g.fightButtons(true, [2]bool{}, [2]bool{true, false}, none); hit || away {
		t.Errorf("a held left button gives %v %v, want nothing", hit, away)
	}
	if hit, away := g.fightButtons(true, [2]bool{false, true}, [2]bool{false, true}, none); hit || !away {
		t.Errorf("a right press gives %v %v, want a put away", hit, away)
	}
}

// A press held across a mode change or a menu does not act until both
// buttons have been let go.
func TestAPressHeldAcrossAModeChangeDoesNotSwing(t *testing.T) {
	g := lockedFighter()
	g.changingMode = true
	if hit, _ := g.fightButtons(true, [2]bool{true, false}, [2]bool{true, false}, nil); hit {
		t.Error("the press that changed the mode swung")
	}
	if hit, _ := g.fightButtons(true, [2]bool{}, [2]bool{true, false}, nil); hit || !g.changingMode {
		t.Error("the held button swung, or ended the hold-off while down")
	}
	g.clicks = [2]bool{}
	g.fightButtons(true, [2]bool{}, [2]bool{}, nil) // let go
	if hit, _ := g.fightButtons(true, [2]bool{true, false}, [2]bool{true, false}, nil); !hit {
		t.Error("the next press after letting go did not swing")
	}
}

// With the mouse freed by Tab a click on the world does nothing, and a
// click on a skill's slot of the fighting bar aims that skill (#81).
func TestWithTheMouseFreeOnlyTheBarTakesClicks(t *testing.T) {
	g := lockedFighter()
	off := func() int { return -1 }
	if hit, away := g.fightButtons(false, [2]bool{true, false}, [2]bool{true, false}, off); hit || away {
		t.Errorf("a free click on the world gives %v %v, want nothing", hit, away)
	}
	if _, aimed := g.fight.Aimed(); aimed != 0 {
		t.Errorf("a free click on the world aimed %d", aimed)
	}
	slam := func() int { return 1 } // the slot after the basic attack's
	if hit, away := g.fightButtons(false, [2]bool{true, false}, [2]bool{true, false}, slam); hit || away {
		t.Errorf("a free click on the slam's slot gives %v %v, want nothing", hit, away)
	}
	if _, aimed := g.fight.Aimed(); aimed != 1 || g.onSlot != 2 {
		t.Errorf("a free click on the slam's slot aimed %d on slot %d, want the slam on 2", aimed, g.onSlot)
	}
	// Tab locks the mouse again: the bar is not pressed any more.
	g.fightButtons(true, [2]bool{}, [2]bool{}, nil)
	if g.onSlot != 0 {
		t.Errorf("captured, the bar's slot %d is still pressed", g.onSlot)
	}
}

// slamKey runs a frame of the skill keys with only the slam's key (1).
func slamKey(g *game, pressed, down bool, dt float64) bool {
	n := len(g.fight.Weapon().Skills)
	p, d := make([]bool, n), make([]bool, n)
	p[0], d[0] = pressed, down
	return g.skillKeys(p, d, dt)
}

// A tap of a skill's key aims it, as before: letting go fires nothing, the
// attack button fires it, and another tap puts it away.
func TestATapOfASkillKeyOnlyAims(t *testing.T) {
	g := lockedFighter()
	if slamKey(g, true, true, 0.01) {
		t.Fatal("the press fired")
	}
	if slamKey(g, false, true, 0.1) {
		t.Fatal("holding fired")
	}
	if slamKey(g, false, false, 0.01) {
		t.Error("letting go of a tap fired")
	}
	if _, aimed := g.fight.Aimed(); aimed != 1 {
		t.Fatalf("after a tap %d is aimed, want the slam", aimed)
	}
	slamKey(g, true, false, 0.01) // tapped again, let go within the frame
	if _, aimed := g.fight.Aimed(); aimed != 0 {
		t.Errorf("a second tap left %d aimed, want it put away", aimed)
	}
}

// Held, a skill's key aims it, and letting it go fires it (#284,
// skill-shot rules "Aiming").
func TestLettingGoOfAHeldSkillKeyFiresIt(t *testing.T) {
	g := lockedFighter()
	slamKey(g, true, true, 0.01)
	for i := 0; i < 30; i++ {
		if slamKey(g, false, true, 0.01) {
			t.Fatal("holding fired")
		}
	}
	if !slamKey(g, false, false, 0.01) {
		t.Fatal("letting go of a held key did not fire")
	}
	// Fired through the attack button's path, the slam is used.
	g.click()
	if _, n := g.fight.Aimed(); n != 0 {
		t.Errorf("after firing %d is still aimed", n)
	}
	if left, _ := g.fight.Waiting(1); !(left > 0) {
		t.Error("the slam fired but does not wait")
	}
	if slamKey(g, false, false, 0.01) {
		t.Error("a key already let go fired again")
	}
}

// The interval ending at the release is still time the key was held: the
// preceding frame observed it down. Exactly 0.25 s therefore fires, rather
// than being mistaken for a short tap because its last interval was lost.
func TestAKeyHeldForTheThresholdFiresOnRelease(t *testing.T) {
	g := lockedFighter()
	slamKey(g, true, true, 0.01)
	for i := 0; i < 24; i++ {
		if slamKey(g, false, true, 0.01) {
			t.Fatal("holding fired")
		}
	}
	if !slamKey(g, false, false, 0.01) {
		t.Fatal("a key held for exactly 0.25 s did not fire on release")
	}
}

// A right click or Esc while the key is held cancels: letting go fires
// nothing, and no cooldown is spent.
func TestACancelWhileTheKeyIsHeldFiresNothing(t *testing.T) {
	for _, how := range []string{"right click", "Esc"} {
		g := lockedFighter()
		slamKey(g, true, true, 0.01)
		slamKey(g, false, true, 0.5)
		switch how {
		case "right click":
			if _, away := g.fightButtons(true, [2]bool{false, true}, [2]bool{false, true}, nil); !away {
				t.Fatal("the right press put nothing away")
			}
			g.fight.PutAway() // as fightWork does with away
		case "Esc":
			g.escape()
		}
		if slamKey(g, false, false, 0.01) {
			t.Errorf("%s: letting go after the cancel fired", how)
		}
		if _, n := g.fight.Aimed(); n != 0 {
			t.Errorf("%s: %d is still aimed", how, n)
		}
		if left, _ := g.fight.Waiting(1); left != 0 {
			t.Errorf("%s: the cancel spent the cooldown: %v s", how, left)
		}
	}
}

// Esc with a skill aimed cancels the aim and opens no menu; the next Esc
// opens the menu.
func TestEscCancelsAnAimedSkillFirst(t *testing.T) {
	g := lockedFighter()
	g.tryAim(1)
	g.escape()
	if _, n := g.fight.Aimed(); n != 0 || g.menu.open {
		t.Fatalf("after Esc %d is aimed and the menu open is %v, want nothing aimed and no menu", n, g.menu.open)
	}
	if left, _ := g.fight.Waiting(1); left != 0 {
		t.Errorf("Esc spent the cooldown: %v s", left)
	}
	g.escape()
	if !g.menu.open {
		t.Error("the next Esc did not open the menu")
	}
}

// placedGame is a locked fighter on a flat floor, with the camera on its
// boom behind it looking along +x and down at pitch degrees.
func placedGame(t *testing.T, yaw, pitch float64) *game {
	t.Helper()
	g := lockedFighter()
	g.cam.Yaw, g.cam.Pitch = float32(yaw*deg), float32(pitch*deg)
	g.aim()
	return g
}

// A placed shape lands on the ground under the reticle, held to the
// skill's range from the middle of the body; past the range or above the
// horizon it lands at the range along the camera's way (#284).
func TestAPlacedShapeLandsUnderTheReticleHeldToRange(t *testing.T) {
	g := placedGame(t, 0, -30)
	fx, fy, fz := g.cam.Forward()
	from := [3]float64{float64(g.cam.X), float64(g.cam.Y), float64(g.cam.Z)}
	top := g.player.Pos[1] // the floor's top is the level of the feet
	k := (top - from[1]) / float64(fy)
	want := [2]float64{from[0] + float64(fx)*k, from[2] + float64(fz)*k}
	body := g.player.Pos
	if d := math.Hypot(want[0]-body[0], want[1]-body[2]); d < 1 || d > 10 {
		t.Fatalf("the reticle's ground is %.2f blocks from the body: the test's floor does not hold it", d)
	}
	x, z := g.placedAt(20)
	if math.Hypot(x-want[0], z-want[1]) > 1e-3 {
		t.Errorf("in range it lands at %.3f, %.3f, want under the reticle at %.3f, %.3f", x, z, want[0], want[1])
	}
	// Past the range: at the range, along the camera's way (+x).
	x, z = g.placedAt(1)
	if math.Abs(x-(body[0]+1)) > 1e-6 || math.Abs(z-body[2]) > 1e-6 {
		t.Errorf("past the range it lands at %.3f, %.3f, want 1 block along +x from %.3f, %.3f", x, z, body[0], body[2])
	}
	// Above the horizon: at the range, along the camera's way (+z).
	g = placedGame(t, 90, 10)
	x, z = g.placedAt(6)
	if math.Abs(x-body[0]) > 1e-5 || math.Abs(z-(body[2]+6)) > 1e-5 {
		t.Errorf("above the horizon it lands at %.3f, %.3f, want 6 blocks along +z from %.3f, %.3f", x, z, body[0], body[2])
	}
	// Level with the horizon counts as above it.
	g = placedGame(t, 0, 0)
	if x, z = g.placedAt(6); math.Abs(x-(body[0]+6)) > 1e-5 || math.Abs(z-body[2]) > 1e-5 {
		t.Errorf("level it lands at %.3f, %.3f, want 6 blocks along +x", x, z)
	}
}

// A block in the way of the reticle's line is where the shape lands, when
// it is in range.
func TestAPlacedShapeLandsOnABlockInTheWay(t *testing.T) {
	g := placedGame(t, 0, -30)
	body := g.player.Pos
	open, _ := g.placedAt(20) // on the open floor
	wx := int(math.Floor(open)) - 1
	for y := 11; y < 20; y++ {
		g.valley.Set(wx, y, int(math.Floor(body[2])), world.Stone) // a wall before that spot
	}
	x, z := g.placedAt(20)
	if math.Abs(x-float64(wx)) > 1e-6 || math.Abs(z-body[2]) > 1e-6 {
		t.Errorf("with a wall at x %d it lands at %.3f, %.3f, want on the wall's near face", wx, x, z)
	}
}
