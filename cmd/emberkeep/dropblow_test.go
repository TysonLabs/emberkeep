package main

import (
	"testing"

	"github.com/TysonLabs/emberkeep/cmd/internal/figure"
	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// droppedBlow has a game start a slam, give it up at a time into it with
// drop, and play on past the hit. It gives whether the slam was still
// playing after the drop, how many pieces it threw up, whether it was
// felt, and how long the slam then waits.
func droppedBlow(t *testing.T, at float64, drop func(g *game)) (playing bool, thrown int, felt bool, wait float64) {
	t.Helper()
	g := fighter()
	g.mode = fighting
	g.tick(physics.Input{}) // on the ground
	g.fight.Aim(1)
	if !g.attack() || g.blow != 1 {
		t.Fatal("the slam did not start")
	}
	for k := 0.0; k < at; k += 1.0 / 120 {
		g.animate(1.0 / 120)
	}
	drop(g)
	act, _, _, _ := g.anim.Acting()
	playing = act == pose.Slam
	for k := at; k < pose.Slam.HitTime()+0.1; k += 1.0 / 120 {
		g.animate(1.0 / 120)
		felt = felt || g.impact.Holding() > 0 || g.impact.Now() > 0
		thrown = max(thrown, len(g.thrown.Pieces()))
	}
	wait, _ = g.fight.Waiting(1)
	return playing, thrown, felt, wait
}

// A blow the server gives up before its hit ends in the striker's game
// too (#246): putting the weapon away, or going down in Sparring, stops
// the blow's animation, shows no hit, and the slam costs no wait, as a
// roll does (#202). After the hit, the blow plays on.
func TestADroppedBlowEndsInTheStrikersGame(t *testing.T) {
	was := models
	models = figure.Shapes()
	t.Cleanup(func() { models = was })
	hit := pose.Slam.HitTime()
	ways := map[string]func(g *game){
		"put away": func(g *game) { g.changeMode() },
		"down": func(g *game) {
			g.spar = &sparring{}
			g.hear([]proto.Event{proto.Downed{Who: me, At: 1, UpAt: 4}})
			if !g.downed() {
				t.Fatal("the player is not down")
			}
		},
	}
	for name, drop := range ways {
		playing, thrown, felt, wait := droppedBlow(t, hit-0.1, drop)
		if playing || thrown != 0 || felt || wait != 0 {
			t.Errorf("%s before the hit: playing %v, %d pieces, felt %v, waits %v s", name, playing, thrown, felt, wait)
		}
		if playing, _, _, wait = droppedBlow(t, hit+0.02, drop); !playing || !(wait > 0) {
			t.Errorf("%s after the hit: playing %v, waits %v s", name, playing, wait)
		}
	}
}
