package main

import (
	"testing"

	"github.com/TysonLabs/emberkeep/cmd/internal/impact"
	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

func TestOnlyThePlayersOwnHitsAreFelt(t *testing.T) {
	g := fighter()
	g.things = map[int]*seen{7: {health: 100, most: 100, struck: neverHit}}
	g.hurts(proto.Hurt{ID: 7, By: me + 1, Harm: 10, Health: 90})
	if g.impact.Now() != 0 || g.impact.Holding() != 0 {
		t.Error("another player's hit is felt")
	}
	g.blow = 0
	g.hurts(proto.Hurt{ID: 7, By: me, Harm: 10, Health: 80})
	if g.impact.Now() != impact.Feels[impact.Light].Shake {
		t.Errorf("the player's swing shakes %v px", g.impact.Now())
	}
	g.impact = impact.Felt{}
	g.blow = 1
	g.hurts(proto.Hurt{ID: 7, By: me, Harm: 25, Health: 55})
	if g.impact.Now() != impact.Feels[impact.Heavy].Shake {
		t.Errorf("the player's slam shakes %v px", g.impact.Now())
	}
}

func TestASlamIsFeltInTheGroundWhenItLands(t *testing.T) {
	g := fighter()
	g.mode = fighting
	g.fight.Aim(1)
	if !g.attack() || g.blow != 1 {
		t.Fatal("the slam did not start")
	}
	act, _, _, _ := g.anim.Acting()
	for t0 := 0.0; t0 < act.HitTime()+0.05; t0 += 1.0 / 60 {
		g.animate(1.0 / 60)
	}
	if g.impact.Now() == 0 {
		t.Error("a slam that landed shook nothing")
	}
	// A swing that meets nothing is not felt.
	g = fighter()
	g.mode = fighting
	if !g.attack() || g.blow != 0 {
		t.Fatal("the swing did not start")
	}
	for t0 := 0.0; t0 < pose.Slash.HitTime()+0.05; t0 += 1.0 / 60 {
		g.animate(1.0 / 60)
	}
	if g.impact.Now() != 0 {
		t.Error("a swing at the air shook the view")
	}
}
