package main

import (
	"slices"
	"testing"

	"github.com/TysonLabs/emberkeep/cmd/internal/figure"
	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// castGame is a game holding the Fire Staff.
func castGame(t *testing.T) *game {
	t.Helper()
	was := models
	models = figure.Shapes()
	t.Cleanup(func() { models = was })
	g := fighter()
	g.wield(progress.FireStaff)
	return g
}

// Burning Ground's cast bar (#342) fills over the staff's raise, from the
// click to the moment its flames start, and hides then; Fire Bolt, which
// is not cast, shows no bar.
func TestBurningGroundFillsACastBar(t *testing.T) {
	g := castGame(t)
	rolledCast(t, g, -1)
	if _, ok := g.chargeNow(); ok {
		t.Error("the cast bar shows after the flames started")
	}

	g = castGame(t)
	if !g.attack() {
		t.Fatal("fire bolt did not start")
	}
	if _, ok := g.chargeNow(); ok {
		t.Error("fire bolt shows a cast bar")
	}
}

// rolledCast casts Burning Ground and, at rollAt seconds into it (below
// 0: never), starts a dodge roll; it plays on past the cast's end and
// gives what the game told the server. It checks the bar fills while it
// casts.
func rolledCast(t *testing.T, g *game, rollAt float64) (asked []proto.Request) {
	t.Helper()
	g.link = linkFunc(func(r proto.Request) { asked = append(asked, r) })
	g.mode = fighting
	g.tick(physics.Input{}) // on the ground
	if !g.fight.Aim(1) || !g.attack() {
		t.Fatal("burning ground did not start")
	}
	bg := combat.Of(progress.FireStaff).Skills[0]
	last := -1.0
	for at := 0.0; at < bg.Act.HitTime()+0.1; at += 1.0 / 120 {
		if rollAt >= 0 && at >= rollAt && g.player.Rolling() == 0 {
			g.tick(physics.Input{Roll: true})
		}
		if c, ok := g.chargeNow(); ok {
			if c.share < last {
				t.Fatalf("the cast bar went back from %v to %v", last, c.share)
			}
			last = c.share
		}
		g.animate(1.0 / 120)
	}
	if rollAt < 0 && !(last > 0.9) {
		t.Errorf("the cast bar reached only %v", last)
	}
	return asked
}

// A dodge during the cast cancels it (#342; Codex tiebreak, as a melee
// blow's #202): the bar hides, the server is told so no flames start, and
// the skill costs no wait. A dodge after the flames changes nothing.
func TestADodgeCancelsTheCast(t *testing.T) {
	g := castGame(t)
	asked := rolledCast(t, g, 0.3)
	if !slices.Contains(asked, proto.Request(proto.Roll{})) {
		t.Errorf("a dodge in the cast told the server %v, with no Roll", asked)
	}
	if left, _ := g.fight.Waiting(1); left != 0 {
		t.Errorf("a cancelled cast waits %v s", left)
	}
	if _, ok := g.chargeNow(); ok {
		t.Error("the cast bar shows after the dodge")
	}

	late := castGame(t)
	hit := combat.Of(progress.FireStaff).Skills[0].Act.HitTime()
	asked = rolledCast(t, late, hit+0.02)
	if slices.Contains(asked, proto.Request(proto.Roll{})) {
		t.Error("a dodge after the flames started told the server of a Roll")
	}
	if left, _ := late.fight.Waiting(1); !(left > 0) {
		t.Error("burning ground that landed does not wait")
	}
}
