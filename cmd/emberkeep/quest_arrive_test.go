package main

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/castmodel"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The Old Keeper comes up in a set piece when he was not there before, and
// is just there for a keeper who comes back in the middle.
func TestTheOldKeeperArrives(t *testing.T) {
	for _, c := range []struct {
		realm int
		since float64
		comes bool
	}{{proto.Scene, 30, true}, {proto.Scene, 0.2, false}, {proto.Land, 30, false}} {
		g := &game{}
		g.at.realm, g.entered, g.quests.entered = c.realm, 2, 2
		g.quests.came, g.quests.age = 5, 5+c.since
		g.player.Pos = [3]float64{10, 8, 14}
		e := proto.CastAt{Who: "old_keeper", Shown: true, Awake: true, Pos: [3]float64{10, 8, 10}}
		g.castAt(e)
		e.Sees = 1
		g.player.Pos = [3]float64{14, 8, 10}
		g.castAt(e)
		s := g.folk[0]
		if s.Comes != c.comes {
			t.Errorf("%+v: he comes: %v", c, s.Comes)
		}
		if in := c.realm == proto.Scene; in && (s.Rest != castmodel.Stand || math.Abs(s.Yaw-math.Pi/2) > 1e-9) || !in && s.Yaw != 0 {
			t.Errorf("%+v: he is %s and faces %.2f", c, s.Rest, s.Yaw)
		}
		// He faces +z, so he is drawn further from the keeper, toward -z.
		if at := stoodBack(g.folk)[0].At; c.realm == proto.Scene && (at[2] > 10-arriveBack+0.01 || g.folk[0].At[2] != 10) {
			t.Errorf("%+v: he is drawn at %v, and talked to at %v", c, at, g.folk[0].At)
		}
	}
}
