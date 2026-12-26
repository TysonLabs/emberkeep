package main

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The Bow's draw (#341): the clip holds while the button is down and grows
// with the draw, the ring closes and glints at the full draw, and letting go
// tells the server how long it was drawn, once.
func TestTheBowIsDrawnAndLetGo(t *testing.T) {
	g, asked := comboGame(t)
	g.wield(progress.Bow)
	bow := combat.Of(progress.Bow).Basic
	g.click()
	if !g.draw.on || len(strikes(*asked)) != 0 {
		t.Fatalf("pressing did not start a draw, or told the server at once: %+v", strikes(*asked))
	}
	if c, ok := g.ringNow(); ok {
		t.Errorf("the ring shows at the press: %+v", c)
	}
	glinted := false
	for held := 0.0; held < bow.Draw.Full+0.3; held += 1.0 / 60 {
		g.drawWork(true, 1.0/60)
		g.animate(1.0 / 60)
		if g.draw.glint > 0 {
			glinted = true
		}
		if _, _, _, since := g.anim.Acting(); since > bow.Act.WindUp+1e-6 {
			t.Fatalf("the held clip went past its wind-up: %.3f s", since)
		}
	}
	if !glinted {
		t.Error("a full draw did not glint")
	}
	if c, ok := g.ringNow(); !ok || c.share != 1 {
		t.Errorf("the ring at the full draw: %+v %v", c, ok)
	}
	g.drawWork(false, 1.0/60)
	got := strikes(*asked)
	if len(got) != 1 || got[0].Skill != 0 {
		t.Fatalf("letting go struck %+v", got)
	}
	if want := int(math.Round((bow.Draw.Full + 0.3) * 1000)); math.Abs(float64(got[0].Draw-want)) > 40 {
		t.Errorf("drawn %d ms, want about %d", got[0].Draw, want)
	}
	if g.draw.on {
		t.Error("the draw goes on after the arrow was let go")
	}
	if _, ok := g.ringNow(); ok {
		t.Error("the ring shows after the arrow was let go")
	}
}

// A dodge while drawing gives the draw up: no arrow, and nothing told.
func TestADodgeDropsTheDraw(t *testing.T) {
	g, asked := comboGame(t)
	g.wield(progress.Bow)
	g.click()
	g.drawWork(true, 0.2)
	g.dropDraw()
	g.drawWork(false, 1.0/60)
	if g.draw.on || len(strikes(*asked)) != 0 {
		t.Errorf("a dropped draw shot %+v", strikes(*asked))
	}
	if g.anim.Holding() {
		t.Error("the clip is still held after the draw was dropped")
	}
}

// Menus pause both animate and fightWork in the real loop, but one that opens
// (here a talk) still lets the drawn arrow go at once.
func TestOpeningAMenuLoosesTheDraw(t *testing.T) {
	g, asked := comboGame(t)
	g.wield(progress.Bow)
	g.click()
	g.drawWork(true, 0.2)
	g.menu.open = true
	g.looseForMenu()

	got := strikes(*asked)
	if !g.menu.open || g.draw.on || len(got) != 1 || got[0].Draw != 200 {
		t.Fatalf("opening the menu left draw %v and struck %+v", g.draw.on, got)
	}
}

// A right click and Esc give a draw up (#606): no arrow, the server told
// nothing, the bow still out and no menu open. The button still held does not
// start another.
func TestARightClickOrEscCancelsAPowerShot(t *testing.T) {
	for name, cancel := range map[string]func(g *game){
		"a right click": func(g *game) {
			g.clicks = [2]bool{false, true}
			if !g.dropClick() || g.clicks[1] {
				t.Error("the right click was not the draw's own")
			}
		},
		"Esc": func(g *game) { g.escape() },
	} {
		g, asked := comboGame(t)
		g.wield(progress.Bow)
		g.click()
		g.drawWork(true, 0.5)
		if _, ok := g.ringNow(); !ok {
			t.Fatalf("%s: no ring after half a second", name)
		}
		cancel(g)
		g.looseForMenu()
		g.drawWork(true, 0.1)
		g.drawWork(false, 0.1)
		if g.draw.on || len(strikes(*asked)) != 0 || g.menu.open || g.anim.Holding() {
			t.Errorf("%s: drawing %v, struck %+v, menu %v", name, g.draw.on, strikes(*asked), g.menu.open)
		}
		g.escape()
		if !g.menu.open {
			t.Errorf("%s: the next Esc did not open the menu", name)
		}
		g.menu.open = false
	}
	g, _ := comboGame(t)
	g.clicks = [2]bool{false, true}
	if g.wield(progress.Bow); g.dropClick() || !g.clicks[1] {
		t.Error("a right click with no draw was taken")
	}
}

// The ring is for the power shot alone (#606), and it pulses once.
func TestTheChargeRingIsForAPowerShot(t *testing.T) {
	g, _ := comboGame(t)
	g.wield(progress.Bow)
	g.click()
	g.drawWork(true, 0.19)
	if _, ok := g.ringNow(); ok {
		t.Error("the ring shows for a tap")
	}
	g.drawWork(true, 0.31)
	if c, ok := g.ringNow(); !ok || math.Abs(c.share-0.5) > 1e-9 || c.glint != 0 {
		t.Errorf("after 500 ms the ring is %+v, %v", c, ok)
	}
	g.drawWork(true, 0.31)
	pulses, was := 0, 0.0
	for range 120 {
		c, ok := g.ringNow()
		if !ok || c.share != 1 {
			t.Fatalf("the full ring did not hold: %+v %v", c, ok)
		}
		if _, bright := ringPulseOf(c, false); bright > was {
			pulses++
			was = bright
		} else {
			was = bright
		}
		if out, _ := ringPulseOf(c, true); out != 0 {
			t.Fatal("the pulse moves with reduced motion")
		}
		g.drawWork(true, 1.0/60)
	}
	if pulses != 1 {
		t.Errorf("%d pulses, want 1", pulses)
	}
}

// Only a power shot has the thicker trail.
func TestAPowerShotHasItsOwnTrail(t *testing.T) {
	b := &combat.Of(progress.Bow).Basic
	for ms, want := range map[float64]bool{0: false, 199: false, 300: true, 800: true} {
		e := proto.Shot{Family: progress.Bow, Speed: combat.Drawn(b, ms).Shot.Speed}
		if got := powerShot(e); got != want {
			t.Errorf("held %v ms: a power shot's trail: %v, want %v", ms, got, want)
		}
	}
	if powerShot(proto.Shot{Family: progress.Bow, Skill: 6, Speed: 30}) {
		t.Error("a Volley's arrow is a power shot")
	}
}

// A roll before a Volley's arrows leave gives its wait back; one after they
// left does not (#606).
func TestARolledVolleyCostsNoWait(t *testing.T) {
	for ms, back := range map[int]bool{100: true, 260: false} {
		g, asked := comboGame(t)
		g.wield(progress.Bow)
		n := combat.Of(progress.Bow).Signature
		if g.tryAim(n); !g.attack() {
			t.Fatal("the Volley could not be used")
		}
		g.play(ms)
		if left, _ := g.fight.Waiting(n); left <= 0 {
			t.Fatal("the Volley has no wait")
		}
		g.rollCancels()
		if left, _ := g.fight.Waiting(n); (left == 0) != back {
			t.Errorf("a roll after %d ms: %v s of its wait are left", ms, left)
		}
		if got := strikes(*asked); len(got) != 1 || got[0].Skill != n {
			t.Errorf("the server was told %+v", got)
		}
	}
}

// A roll before Arcane Nova's ring gives its wait back; one after it does not
// (#606).
func TestARolledNovaCostsNoWait(t *testing.T) {
	for ms, back := range map[int]bool{200: true, 340: false} {
		g, asked := comboGame(t)
		g.wield(progress.FireStaff)
		n := combat.Of(progress.FireStaff).Signature
		if g.tryAim(n); g.blow != n {
			t.Fatal("the Nova could not be used")
		}
		g.play(ms)
		if left, _ := g.fight.Waiting(n); left <= 0 {
			t.Fatal("the Nova has no wait")
		}
		g.rollCancels()
		if left, _ := g.fight.Waiting(n); (left == 0) != back {
			t.Errorf("a roll after %d ms: %v s of its wait are left", ms, left)
		}
		if got := strikes(*asked); len(got) != 1 || got[0].Skill != n {
			t.Errorf("the server was told %+v", got)
		}
	}
}

// Left Alt frees the pointer: a right click cancels then too.
func TestPowerShotRightClickWithFreePointer(t *testing.T) {
	g, asked := comboGame(t)
	g.wield(progress.Bow)
	g.click()
	g.drawWork(true, 0.5)
	g.clicks[1] = true
	g.dropClick()
	g.drawWork(false, 0.01)
	if g.clicks[1] || len(strikes(*asked)) != 0 {
		t.Fatal("right click with Alt held left the click or fired the arrow")
	}
}

// The time up to the release counts, not only up to the frame before it.
func TestPowerShotCountsTheReleaseFrame(t *testing.T) {
	g, asked := comboGame(t)
	g.wield(progress.Bow)
	g.click()
	for range 47 {
		g.drawWork(true, 1.0/60)
	}
	g.drawWork(false, 1.0/60)
	if got := strikes(*asked); len(got) != 1 || got[0].Draw != 800 {
		t.Fatalf("released after 48 frames at 60 Hz: %+v", got)
	}
}
