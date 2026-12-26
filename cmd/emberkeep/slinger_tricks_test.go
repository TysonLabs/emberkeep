package main

import (
	"testing"

	"github.com/TysonLabs/emberkeep/internal/creature"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The rocket bursts on whoever stands anywhere across its strip.
func TestTheRocketStopsAtTheEdgeOfItsStrip(t *testing.T) {
	g := &game{}
	w := &attacking{attack: creature.AcornBazooka}
	for side, want := range map[float64]bool{0: true, 1: true, -1: true, 1.6: false} {
		g.player.Pos = [3]float64{10, 0, side}
		if got := g.rocketMeets(w, 10); got != want {
			t.Errorf("%v to the side: %v", side, got)
		}
		if g.rocketMeets(w, 5) {
			t.Errorf("%v to the side: it bursts five blocks short", side)
		}
	}
}

// Beaten before his giant acorn is back, he takes it with him; beaten by it,
// it still bursts.
func TestAReturningAcornGoesWithHim(t *testing.T) {
	for _, early := range []bool{true, false} {
		b := &beast{home: batted{big: true, at: 1, from: [3]float64{8, 0, 0}}}
		at := b.home.lands()
		if early {
			at -= 0.05
		}
		g := &game{things: map[int]*seen{1: {beast: b, kind: proto.AcornSlinger}}}
		g.vanish(proto.Vanished{ID: 1, At: at, Fade: true})
		if b.home.big == early {
			t.Errorf("early %v: it still comes: %v", early, b.home.big)
		}
	}
}
