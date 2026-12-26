package main

import (
	"testing"

	"github.com/TysonLabs/emberkeep/cmd/internal/figure"
	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// Hearth-Mend (#343) is a shot, not a swing: the censer lays no blade
// trail and shows no melee shape on the ground, and the server is told of
// a plain Strike, which throws the orb.
func TestTheHearthMendIsAShotNotASwing(t *testing.T) {
	was := models
	models = figure.Shapes()
	t.Cleanup(func() { models = was })
	g, asked := comboGame(t)
	g.wield(progress.EmberCenser)
	wave := combat.Of(progress.EmberCenser).Basic
	g.click()
	if act, _, _, _ := g.anim.Acting(); act != wave.Act {
		t.Fatalf("the censer plays %v", act)
	}
	for at := 0.0; at < wave.Act.HitTime()+0.1; at += 1.0 / 60 {
		g.animate(1.0 / 60)
		if g.swinging(&g.anim, g.inHand()) {
			t.Fatalf("the censer lays a blade trail at %.2f s", at)
		}
		if g.cover() != nil {
			t.Fatalf("the wave shows a melee shape at %.2f s", at)
		}
	}
	if got := strikes(*asked); len(got) != 1 || got[0].Skill != 0 || got[0].Point != ([3]float64{}) {
		t.Errorf("the wave struck %+v", got)
	}
}

// A friend's heal shows +n over them in sky blue and a ring at their feet, and
// changes nothing of this player's own health (#606).
func TestAFriendsHealShowsOverThem(t *testing.T) {
	g := fighter()
	g.vitals = vitals{health: 60, most: 100}
	g.others = map[int]*other{me + 1: {shown: [3]float64{4, 0, 0}}}
	g.hear([]proto.Event{proto.Mended{Who: me + 1, By: me, Heal: 12, Health: 90}})
	m := g.markedThings()[-(me + 1)]
	if m == nil || len(m.marks) != 1 {
		t.Fatalf("no number over the friend: %+v", m)
	}
	if _, ink, words := markStyle(m.marks[0]); words != "+12" || ink != ui.Sky {
		t.Errorf("it says %q in %v", words, ink)
	}
	if len(g.blowSpots) != 1 || !g.blowSpots[0].look.heal || g.vitals.health != 60 || len(g.vitals.marks) != 0 {
		t.Errorf("rings %+v, own %+v", g.blowSpots, g.vitals)
	}
	g.ageMended(markTime)
	if len(g.mended) != 0 {
		t.Error("the number stays")
	}
}

func TestHearthMendMarksLeaveWithKeeper(t *testing.T) {
	g := fighter()
	g.others = map[int]*other{me + 1: {}, me + 2: {}}
	g.hear([]proto.Event{
		proto.Mended{Who: me + 1, By: me, Heal: 12},
		proto.Mended{Who: me + 2, By: me, Heal: 12},
		proto.Gone{Who: me + 1},
	})
	if len(g.blowSpots) != 1 || g.blowSpots[0].who != me+2 || len(g.mended) != 1 || g.mended[me+2] == nil {
		t.Fatalf("rings %v, marks %v", g.blowSpots, g.mended)
	}
}
