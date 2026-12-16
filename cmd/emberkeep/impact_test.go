package main

import (
	"testing"

	"github.com/TysonLabs/emberkeep/internal/flycam"
	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

func TestAHitHoldsTheBodyThenLetsItGo(t *testing.T) {
	var m impact
	if got := m.pass(0.016); got != 0.016 {
		t.Errorf("with no hit the body moves %v of 0.016 s", got)
	}
	m.kick(lightHit) // holds 40 ms
	if got := m.pass(0.016); got != 0 {
		t.Errorf("in the hold the body moves %v s", got)
	}
	if got := m.pass(0.016); got != 0 {
		t.Errorf("in the hold the body moves %v s", got)
	}
	if got := m.pass(0.016); !near(got, 0.008, 1e-9) {
		t.Errorf("the frame the hold ends the body moves %v s, want the 8 ms after it", got)
	}
	if got := m.pass(0.016); got != 0.016 {
		t.Errorf("after the hold the body moves %v s", got)
	}
}

func TestTheShakeFadesAndAHarderHitTakesOver(t *testing.T) {
	var m impact
	m.kick(heavyHit)
	if m.now() != 5 {
		t.Fatalf("a heavy hit shakes %v px, want 5", m.now())
	}
	m.pass(0.08) // half of 160 ms
	if !near(m.now(), 2.5, 1e-9) {
		t.Errorf("half way the shake is %v px, want 2.5", m.now())
	}
	m.kick(lightHit) // 2 px: softer than what is left
	if !near(m.now(), 2.5, 1e-9) {
		t.Errorf("a softer hit cut the shake to %v px", m.now())
	}
	m.kick(groundHit)
	if m.now() != 6 {
		t.Errorf("a harder hit shakes %v px, want 6", m.now())
	}
	m.pass(0.2)
	if m.now() != 0 {
		t.Errorf("after its time the shake is %v px", m.now())
	}
	cam := flycam.Camera{Yaw: 1, Pitch: 0.2}
	if got := m.shaken(cam, fieldOfView); got != cam {
		t.Errorf("with no shake the camera moved to %+v", got)
	}
	m.kick(groundHit)
	m.pass(0.01)
	got := m.shaken(cam, fieldOfView)
	if got == cam {
		t.Error("a shake does not move the camera")
	}
	// 6 px of 720 is under a degree: the view only trembles.
	if d := max(abs32(got.Yaw-cam.Yaw), abs32(got.Pitch-cam.Pitch)); d > 0.02 {
		t.Errorf("the shake turns the view %v rad", d)
	}
}

func TestTheShakeDoesNotTurnTheCameraPastStraightUp(t *testing.T) {
	cam := flycam.Camera{}
	cam.Look(0, 10) // the furthest up the camera permits
	var m impact
	m.kick(groundHit) // its first sample shakes upward
	if got := m.shaken(cam, fieldOfView); got.Pitch > cam.Pitch {
		t.Errorf("the shake turned the camera past its upper limit: %v to %v", cam.Pitch, got.Pitch)
	}
}

func abs32(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}

func TestOnlyThePlayersOwnHitsAreFelt(t *testing.T) {
	g := fighter()
	g.things = map[int]*seen{7: {health: 100, most: 100, struck: neverHit}}
	g.hurts(proto.Hurt{ID: 7, By: me + 1, Harm: 10, Health: 90})
	if g.impact.now() != 0 || g.impact.hold != 0 {
		t.Error("another player's hit is felt")
	}
	g.blow = 0
	g.hurts(proto.Hurt{ID: 7, By: me, Harm: 10, Health: 80})
	if g.impact.now() != hitFeel[lightHit].shake {
		t.Errorf("the player's swing shakes %v px", g.impact.now())
	}
	g.impact = impact{}
	g.blow = 1
	g.hurts(proto.Hurt{ID: 7, By: me, Harm: 25, Health: 55})
	if g.impact.now() != hitFeel[heavyHit].shake {
		t.Errorf("the player's slam shakes %v px", g.impact.now())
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
	if g.impact.now() == 0 {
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
	if g.impact.now() != 0 {
		t.Error("a swing at the air shook the view")
	}
}
