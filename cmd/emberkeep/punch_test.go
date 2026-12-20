package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/cmd/internal/impact"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// Light and punch (issue #205): the Screen shake setting, the creature's
// hit on the player, and the flashes of light of big hits.

func TestScreenShakeIsOnByDefaultAndOffKeepsTheHitStop(t *testing.T) {
	g := fighter()
	if !g.picked(setScreenShake) || !g.shakes() {
		t.Fatal("Screen shake is not on by default")
	}
	g.things = map[int]*seen{7: {health: 100, most: 100, struck: neverHit}}
	g.setScreenShake(false)
	g.hurts(proto.Hurt{ID: 7, By: me, Harm: 10, Health: 90})
	if g.impact.Now() != 0 || g.impact.Holding() == 0 {
		t.Errorf("with Screen shake off a hit shakes %v px and holds %v s; want no shake and the hold", g.impact.Now(), g.impact.Holding())
	}
	g.impact = impact.Felt{}
	g.feel(impact.Ground)
	if g.impact.Now() != 0 || g.impact.Holding() == 0 {
		t.Error("with Screen shake off a slam in the ground shook or did not hold")
	}
	// Turned off during a shake, it stops the shake at once and keeps
	// the hold.
	g.setScreenShake(true)
	g.impact = impact.Felt{}
	g.feel(impact.Heavy)
	if g.impact.Now() == 0 {
		t.Fatal("with Screen shake on a slam does not shake")
	}
	g.setScreenShake(false)
	if g.impact.Now() != 0 || g.impact.Holding() == 0 {
		t.Errorf("turning Screen shake off left %v px of shake, %v s of hold", g.impact.Now(), g.impact.Holding())
	}
}

func TestReducedMotionShowsScreenShakeOffAndGreyed(t *testing.T) {
	g := fighter()
	g.setReducedMotion(true)
	if g.picked(setScreenShake) || g.usable(setScreenShake) {
		t.Errorf("with reduced motion Screen shake shows %v, usable %v; want Off and greyed", g.picked(setScreenShake), g.usable(setScreenShake))
	}
	g.pick(setScreenShake, false)
	if g.settings.NoShake {
		t.Error("a greyed Screen shake changed")
	}
	g.feel(impact.Ground)
	if g.impact.Now() != 0 || g.impact.Holding() != 0 {
		t.Error("with reduced motion a slam is felt")
	}
	// Reduced motion off gives Screen shake its own choice back.
	g.setReducedMotion(false)
	if !g.picked(setScreenShake) || !g.usable(setScreenShake) {
		t.Error("reduced motion off did not give Screen shake back")
	}
	g.setScreenShake(false)
	g.setReducedMotion(true)
	g.setReducedMotion(false)
	if g.picked(setScreenShake) {
		t.Error("Screen shake off did not stay off through reduced motion")
	}
}

func TestTheKeysPassOverAGreyedScreenShake(t *testing.T) {
	g := fighter()
	g.escape()
	g.choose(rowSettings)
	g.press(menuKeys{down: true})
	if g.menu.set.row != setScreenShake {
		t.Fatalf("Down went to row %d, want Screen shake", g.menu.set.row)
	}
	g.press(menuKeys{left: true})
	if !g.settings.NoShake || g.picked(setScreenShake) {
		t.Fatal("Left did not pick Off")
	}
	g.press(menuKeys{choose: true})
	if g.settings.NoShake {
		t.Fatal("Enter did not turn Screen shake on")
	}
	g.press(menuKeys{up: true})
	g.press(menuKeys{choose: true}) // reduced motion on
	if !g.settings.ReducedMotion {
		t.Fatal("Enter did not turn reduced motion on")
	}
	g.press(menuKeys{down: true})
	if g.menu.set.row != setCameraView {
		t.Errorf("Down went to row %d, want Camera view past the greyed Screen shake", g.menu.set.row)
	}
	g.press(menuKeys{up: true})
	if g.menu.set.row != setReducedMotion {
		t.Errorf("Up went to row %d, want Reduced motion past the greyed Screen shake", g.menu.set.row)
	}
}

func TestScreenShakeIsKeptAndAnOlderFileGivesItOn(t *testing.T) {
	path := filepath.Join(t.TempDir(), "Emberkeep", settingsFile)
	g := fighter()
	g.keepAt = path
	g.setScreenShake(false)
	b, err := os.ReadFile(path)
	if err != nil || string(b) != `{"reduced_motion":false,"screen_shake_off":true,"third_person":false,"seen_sparring_card":false}` {
		t.Errorf("the file holds %q, %v", b, err)
	}
	if got := loadSettings(path); !got.NoShake {
		t.Error("Screen shake off was not kept")
	}
	// A file from before the setting has no screen_shake_off: Screen
	// shake is on, and the other settings are read as they were.
	if err := os.WriteFile(path, []byte(`{"reduced_motion":false,"third_person":true,"seen_sparring_card":true}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := loadSettings(path); got.NoShake || !got.ThirdPerson || !got.SeenSparringCard {
		t.Errorf("an older file gives %+v", got)
	}
}

func TestTheScreenShakeDescriptionIsInTheGuide(t *testing.T) {
	doc, err := os.ReadFile("../../docs/ui.md")
	if err != nil {
		t.Fatal(err)
	}
	if screenShakeDescription != "Shakes the view a little when big hits land." || !strings.Contains(string(doc), screenShakeDescription) {
		t.Errorf("the pane says %q; the UI guide must say the same", screenShakeDescription)
	}
}

func TestACreaturesHitShakesThePlayerAndDoesNotHold(t *testing.T) {
	g := fighter()
	g.vitals = vitals{health: 100, most: 100}
	g.sparHurt(proto.PlayerHurt{Who: me, By: 7, Harm: 12, Health: 88, At: 1})
	if g.impact.Now() != 3 || g.impact.Holding() != 0 {
		t.Errorf("a creature's hit shakes %v px and holds %v s; want 3 px and none", g.impact.Now(), g.impact.Holding())
	}
	g.impact = impact.Felt{}
	g.sparHurt(proto.PlayerHurt{Who: me + 1, By: 7, Harm: 12, Health: 88, At: 1})
	if g.impact.Now() != 0 {
		t.Error("a hit on another player shook this one's view")
	}
	g.setScreenShake(false)
	g.sparHurt(proto.PlayerHurt{Who: me, By: 7, Harm: 12, Health: 76, At: 2})
	if g.impact.Now() != 0 {
		t.Error("with Screen shake off a creature's hit shook the view")
	}
}

func TestBigHitsLightTheirPlace(t *testing.T) {
	g := fighter()
	feet := [3]float64{90, 11, 90}
	g.sees(proto.Thing{ID: 1, Kind: proto.Sproutling, Pos: feet, Health: 30, Most: 30})
	g.creatureEvent(proto.Landed{ID: 1, At: 1})
	g.glows.Pass(0.001)
	if s := g.glows.Shown(); len(s) != 1 || s[0].Core != [3]float32{1, 0x8A / 255.0, 0x24 / 255.0} || s[0].At[0] != 90 {
		t.Fatalf("a creature's attack landing shows %+v, want one orange light at the creature", s)
	}
	g.hurts(proto.Hurt{ID: 1, By: me, Harm: 5, Health: 25})
	if g.glows.Count() != 2 {
		t.Errorf("a swing on a creature leaves %d lights, want 2", g.glows.Count())
	}
	// Reduced motion keeps the light: it is not motion.
	g.setReducedMotion(true)
	g.hurts(proto.Hurt{ID: 1, By: me, Harm: 5, Health: 20})
	if g.glows.Count() != 3 {
		t.Errorf("with reduced motion a swing leaves %d lights, want 3", g.glows.Count())
	}
	g.glows.Pass(1)
	if g.glows.Count() != 0 {
		t.Errorf("after a second %d lights still shine", g.glows.Count())
	}
}

func TestTheMiddleOfAShape(t *testing.T) {
	s := &impact.Shape{Side: 0.5, Squares: [][3]float32{{0, 11, 0}, {1, 11, 0}, {0, 11, 2}, {1, 11, 2}}}
	if got := middle(s); got != [3]float64{0.75, 11, 1.25} {
		t.Errorf("middle = %v", got)
	}
	if got := middle(nil); got != [3]float64{} {
		t.Errorf("middle of nothing = %v", got)
	}
}

func TestASlamWithNoGroundStartsNoLightAtTheWorldOrigin(t *testing.T) {
	g := fighter()
	g.mode = fighting
	g.fight.Aim(1)
	if !g.attack() {
		t.Fatal("the slam did not start")
	}
	// The player may start a blow while airborne. With no floor near the
	// hit there is no ground shape, and therefore nowhere to put its light.
	g.valley = new(world.World)
	act, _, _, _ := g.anim.Acting()
	for elapsed := 0.0; elapsed < act.HitTime()+0.05; elapsed += 1.0 / 60 {
		g.animate(1.0 / 60)
	}
	if g.glows.Count() != 0 {
		t.Errorf("a slam with no ground started %d lights", g.glows.Count())
	}
}

// TestTheHarmThePlayerTakesShows checks #168 item 2: a creature's hit on
// this player shows its harm over the health bar, in danger red, for
// markTime; a hit on another player, or one with no harm, shows nothing.
func TestTheHarmThePlayerTakesShows(t *testing.T) {
	g := fighter()
	g.wall = func() float64 { return 50 } // not raylib's clock: no window here
	g.vitals = vitals{health: 100, most: 100}
	g.sparHurt(proto.PlayerHurt{Who: me + 1, By: 7, Harm: 12, Health: 88, At: 1})
	g.sparHurt(proto.PlayerHurt{Who: me, By: 7, Harm: 0, Health: 100, At: 1})
	if len(g.vitals.marks) != 0 {
		t.Fatalf("a hit on another player, or with no harm, showed %d marks", len(g.vitals.marks))
	}
	g.sparHurt(proto.PlayerHurt{Who: me, By: 7, Harm: 12, Health: 88, At: g.sclock.server(g.now())})
	if len(g.vitals.marks) != 1 || g.vitals.marks[0].harm != 12 {
		t.Fatalf("this player's hit showed %+v", g.vitals.marks)
	}

	var v vitals
	v.takeHarm(8, 0)
	v.takeHarm(5, 0)
	if len(v.marks) != 2 || v.marks[0].side == v.marks[1].side {
		t.Errorf("two hits close together do not stand apart: %+v", v.marks)
	}
	v.takeHarm(3, markTime) // heard after its time: never shown
	if len(v.marks) != 2 {
		t.Error("a hit heard after its time was shown")
	}
	v.takeHarm(4, 0.5)
	if m := v.marks[2]; m.age != 0.5 {
		t.Errorf("a hit heard 0.5 s late starts at %v s", m.age)
	}
	v.pass(markTime - 0.45)
	if len(v.marks) != 2 {
		t.Errorf("after %v s, %d marks show; want the two fresh ones", markTime-0.45, len(v.marks))
	}
	v.pass(0.5)
	if len(v.marks) != 0 {
		t.Errorf("after markTime the marks still show: %+v", v.marks)
	}
}
