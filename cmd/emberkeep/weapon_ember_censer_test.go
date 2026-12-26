package main

import (
	"testing"

	"github.com/TysonLabs/emberkeep/cmd/internal/figure"
	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/progress"
)

// Hearth-Mend (#343) is a shot, not a swing: the censer lays no blade
// trail and shows no melee shape on the ground, and the server is told of
// a plain Strike, which throws the wave.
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
