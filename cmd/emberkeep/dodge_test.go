package main

import (
	"testing"

	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/creature"
	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The game tells the server each dodge roll that starts, with no blow under
// way too, and none that does not (#635).
func TestEveryDodgeRollIsTold(t *testing.T) {
	g, asked := comboGame(t)
	told := func() (n int) {
		for _, r := range *asked {
			if r == proto.Request(proto.Motion{What: proto.MotionRoll}) {
				n++
			}
		}
		return n
	}
	g.tick(physics.Input{Roll: true})
	if told() != 1 {
		t.Fatalf("told %d rolls, want 1: %+v", told(), *asked)
	}
	g.play(600)
	g.tick(physics.Input{Roll: true}) // too soon: the body does not roll
	if told() != 1 {
		t.Errorf("a roll that did not start was told")
	}
	for range int(physics.RollGap / physics.Tick) {
		g.tick(physics.Input{})
	}
	if g.tick(physics.Input{Roll: true}); told() != 2 {
		t.Errorf("told %d rolls, want 2", told())
	}
}

// A critical blow shows larger, in its own gold and with a !, and the double
// harm of a weak spot wins over it.
func TestACriticalBlowPopsInGold(t *testing.T) {
	creatureModelsForTest(t)
	g, _ := partGame()
	g.sees(proto.Thing{ID: 9, Kind: proto.Sproutling, Pos: [3]float64{ownX + 8, 11, ownZ}, Health: 100, Most: 100})
	last := func(e proto.Hurt) mark {
		e.ID, e.Harm, e.Health = 9, 12, 50
		g.hear([]proto.Event{e})
		m := g.things[9].marks
		return m[len(m)-1]
	}
	plain, _, _ := markStyle(last(proto.Hurt{By: me}))
	theirs, _, _ := markStyle(last(proto.Hurt{By: me + 1}))
	size, ink, words := markStyle(last(proto.Hurt{By: me, Crit: proto.CritJump}))
	if size <= plain || ink != critInk || words != "-12!" {
		t.Errorf("a crit is %q, %v high in %v", words, size, ink)
	}
	if other, ink, _ := markStyle(last(proto.Hurt{By: me + 1, Crit: proto.CritJump})); other <= theirs || other >= size || ink != critInk {
		t.Errorf("another's crit is %v high in %v", other, ink)
	}
	if _, ink, words := markStyle(last(proto.Hurt{By: me, Weak: true, Crit: proto.CritJump})); ink != ui.Gold || words != "-12 ×2!" {
		t.Errorf("a crit in the glow is %q in %v", words, ink)
	}
	for _, odd := range []int{-1, proto.CritCounter + 50} {
		if m := last(proto.Hurt{By: me, Crit: odd}); m.crit {
			t.Errorf("crit %d of no kind shows as one", odd)
		}
	}
}

// A creature whose poise is broken wears its look for it, and one with none
// has the mark over its head, in place of the marks of a held one.
func TestAStaggeredCreatureShowsIt(t *testing.T) {
	r := ringWith(t, proto.GoblinScavenger)
	b := r.things[5].beast
	t.Cleanup(func() { b.kind.Looks = nil })
	at := r.clock
	r.hear([]proto.Event{
		proto.Status{Thing: 5, What: proto.StatusHeld, Until: at + 1, At: at},
		proto.Status{Thing: 5, What: proto.StatusStaggered, Until: at + 1, At: at},
	})
	if f := r.at(at + 0.1); f.Look != "" {
		t.Errorf("with no look it wears %q", f.Look)
	}
	if m := r.volleyAt(at + 0.1).parts.minds; len(m) != 1 || !m[0].reels || !m[0].stopped {
		t.Fatalf("its mark: %+v", m)
	}
	b.kind.Looks = map[string]creature.Look{creature.StaggeredLook: {}}
	if f := r.at(at + 0.2); f.Look != creature.StaggeredLook {
		t.Errorf("it wears %q", f.Look)
	}
	if m := r.volleyAt(at + 0.2).parts.minds; len(m) != 1 || m[0].reels {
		t.Errorf("with a look it has the mark too: %+v", m)
	}
	if f := r.at(at + 1.1); f.Look != "" || len(r.volleyAt(at+1.1).parts.minds) != 0 {
		t.Errorf("after it: look %q", f.Look)
	}
}

// A keeper who jumps or rolls the tick after they land has told the server
// of the ground between.
func TestGroundBeforeNextJumpOrRollIsTold(t *testing.T) {
	for _, in := range []physics.Input{{Jump: true}, {Roll: true}} {
		g, asked := comboGame(t)
		g.tick(physics.Input{Jump: true})
		for !g.player.OnGround {
			g.report(physics.Tick)
			g.tick(physics.Input{})
		}
		ground := g.player.Pos
		*asked = nil
		g.tick(in)
		if len(*asked) == 0 {
			t.Fatal("missed the landing before takeoff")
		}
		if m, ok := (*asked)[0].(proto.Moved); !ok || m.Pos != ground {
			t.Errorf("first report after landing: %+v", (*asked)[0])
		}
	}
}
