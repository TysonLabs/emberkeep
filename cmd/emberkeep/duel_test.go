package main

import (
	"slices"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// ring is a player and three others on the sand.
func duelRing(t *testing.T) (*game, *said) {
	g, link := sparrer()
	for i, n := range []string{"Bea", "Cai", "Dot"} {
		g.hear([]proto.Event{proto.Player{Who: me + 1 + i, Name: n, Pos: [3]float64{proto.SparX + float64(i), 8, proto.SparZ + 2}}})
	}
	g.hear([]proto.Event{proto.Player{Who: me + 4, Name: "Far", Pos: [3]float64{proto.SparX + 18, 8, proto.SparZ}}})
	return g, link
}

func duelActs(l *said) (out []proto.DuelAct) {
	for _, r := range l.asked {
		if a, ok := r.(proto.DuelAct); ok {
			out = append(out, a)
		}
	}
	l.asked = nil
	return out
}

func TestTheDuelsKeys(t *testing.T) {
	g, link := duelRing(t)
	if got := g.duelMates(); !slices.Equal(got, []int{me + 1, me + 2, me + 3}) {
		t.Fatalf("may ask %v", got)
	}
	g.duel.equal = true
	g.duelAsk(me+2, 2)
	if got := duelActs(link); len(got) != 1 || got[0] != (proto.DuelAct{Act: proto.DuelAsk, Who: me + 2, Size: 2, EqualGear: true}) {
		t.Fatalf("asks %+v", got)
	}
	asked := proto.Duel{Run: 1, Phase: proto.DuelAsked, Teams: [2][2]int{{me + 1}, {me}}, Until: 15}
	g.hear([]proto.Event{asked})
	if g.duelWord() != "Accept" || g.promptWord() != "" {
		t.Fatalf("F is %q, the prompt %q", g.duelWord(), g.promptWord())
	}
	at := g.player.Pos
	g.player.Pos[0] += 12.5
	if g.duelWord() != "" || g.useDuel() {
		t.Fatal("says yes from off the sand, where the server does not hear it")
	}
	g.player.Pos = at
	g.pressUse()
	g.pressUse() // once is enough; the second opens nothing of the duel
	g.duelNo()
	want := []proto.DuelAct{{Act: proto.DuelAccept, Who: me + 1}, {Act: proto.DuelDecline, Who: me + 1}}
	if got := duelActs(link); !slices.Equal(got, want) {
		t.Fatalf("tells %+v", got)
	}
	g.at.menu = false
	over := asked
	over.Phase, over.Until, over.Score = proto.DuelOver, 40, [2]int{1, 0}
	g.hear([]proto.Event{over})
	g.pressUse()
	if got := duelActs(link); !slices.Equal(got, []proto.DuelAct{{Act: proto.DuelRematch}}) {
		t.Fatalf("a rematch tells %+v", got)
	}
	over.Until = 0
	g.hear([]proto.Event{over})
	if g.duel.on {
		t.Fatal("the duel goes on after its last word")
	}
}

func TestARoundOfADuel(t *testing.T) {
	g, link := duelRing(t)
	e := proto.Duel{Run: 1, Phase: proto.DuelCounting, Teams: [2][2]int{{me, me + 1}, {me + 2, me + 3}}, Until: 3}
	g.hear([]proto.Event{e})
	if g.duelCount() != 3 || g.held(physics.Input{Forward: 1}).Forward != 0 || !g.duelBars() {
		t.Fatal("the countdown does not hold the player")
	}
	g.duelNo()
	if got := duelActs(link); len(got) != 0 {
		t.Fatalf("N in a round tells %+v", got)
	}
	e.Phase, e.From, e.Until = proto.DuelFighting, 3, 93
	g.hear([]proto.Event{e, proto.Vitals{Who: me, Health: 100, Most: 100}})
	if g.duelBars() || !g.rowShown(rowLeaveSpar) {
		t.Fatal("the player may not fight, or not leave")
	}
	// A rival's effects show whole; a teammate's stay faint, and so do all
	// of them once it is over.
	if g.faint(me) || !g.faint(me+1) || g.faint(me+2) || g.faint(me+3) || !g.faint(me+4) {
		t.Fatal("the wrong effects are faint")
	}
	g.hear([]proto.Event{proto.PlayerHurt{Who: me, Harm: 9, At: 3, Keeper: me + 2}})
	if !g.duelBars() || g.downed() {
		t.Fatal("one who is out may strike, or lies down")
	}
	g.escape()
	g.choose(rowLeaveSpar)
	if got := duelActs(link); !slices.Equal(got, []proto.DuelAct{{Act: proto.DuelLeave}}) {
		t.Fatalf("leaving tells %+v", got)
	}
	e.Phase = proto.DuelOver
	g.hear([]proto.Event{e})
	if !g.faint(me+2) || g.duelBars() {
		t.Fatal("the round goes on after its end")
	}
	// A watcher may not strike during a round, and everyone is a friend.
	e.Phase, e.Teams = proto.DuelFighting, [2][2]int{{me + 1}, {me + 2}}
	g.hear([]proto.Event{e})
	if !g.duelBars() || !g.faint(me+1) {
		t.Fatal("a watcher is in the round")
	}
	g.sparReset()
	if g.duelBars() || g.duel.on {
		t.Fatal("the duel follows the player home")
	}
	for _, bad := range []proto.Duel{{Phase: 9}, {Phase: -1}} {
		g.hear([]proto.Event{bad})
	}
	if g.duel.on {
		t.Fatal("a phase the game does not know")
	}
}
