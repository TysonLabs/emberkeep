package main

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/progress"
)

// The Bow's draw (#341): the clip holds while the button is down and grows
// with the draw, the bar fills and glints at the full draw, and letting go
// tells the server how long it was drawn, once.
func TestTheBowIsDrawnAndLetGo(t *testing.T) {
	g, asked := comboGame(t)
	g.wield(progress.Bow)
	bow := combat.Of(progress.Bow).Basic
	g.click()
	if !g.draw.on || len(strikes(*asked)) != 0 {
		t.Fatalf("pressing did not start a draw, or told the server at once: %+v", strikes(*asked))
	}
	if c, ok := g.chargeNow(); !ok || c.share != 0 {
		t.Errorf("the bar at the start: %+v %v", c, ok)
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
	if c, ok := g.chargeNow(); !ok || c.share != 1 {
		t.Errorf("the bar at the full draw: %+v %v", c, ok)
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
	if _, ok := g.chargeNow(); ok {
		t.Error("the bar shows after the arrow was let go")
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

// Menus pause both animate and fightWork in the real loop, but opening one
// still lets the drawn arrow go at once.
func TestOpeningAMenuLoosesTheDraw(t *testing.T) {
	g, asked := comboGame(t)
	g.wield(progress.Bow)
	g.click()
	g.drawWork(true, 0.2)
	g.escape()
	g.looseForMenu()

	got := strikes(*asked)
	if !g.menu.open || g.draw.on || len(got) != 1 || got[0].Draw != 200 {
		t.Fatalf("opening the menu left draw %v and struck %+v", g.draw.on, got)
	}
}
