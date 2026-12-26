package main

import (
	"slices"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/progress"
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

func TestDuelMendRestoresOverheadBar(t *testing.T) {
	g, _ := duelRing(t)
	g.hear([]proto.Event{
		proto.Duel{Run: 1, Phase: proto.DuelFighting, Teams: [2][2]int{{me}, {me + 1}}, Until: 90},
		proto.Vitals{Who: me + 1, Health: 100, Most: 100},
		proto.PlayerHurt{Who: me + 1, Keeper: me, Health: 60, Harm: 40},
		proto.Mended{Who: me + 1, By: me + 1, Health: 80, Heal: 20},
	})
	if got := g.duel.health[me+1]; got != [2]int{80, 100} {
		t.Fatalf("healed rival shows %v", got)
	}
}

func TestDuelCountdownStopsDash(t *testing.T) {
	g, _ := duelRing(t)
	g.stepping = combat.MoveStep(&combat.Move{Blocks: 3, Seconds: 0.5}, 0)
	g.hear([]proto.Event{
		proto.Duel{Run: 1, Phase: proto.DuelCounting, Teams: [2][2]int{{me}, {me + 1}}, Until: 3},
		proto.Up{Who: me, Pos: g.player.Pos, Health: 100},
	})
	if g.stepping.On() {
		t.Fatal("dash still pushes the keeper after placement")
	}
}

func TestDuelCountdownClosesSparScreen(t *testing.T) {
	g, _ := duelRing(t)
	e := proto.Duel{Run: 1, Phase: proto.DuelAsked, Teams: [2][2]int{{me}, {me + 1}}, Until: 15}
	g.hear([]proto.Event{e})
	g.toggleGuide()
	g.sparFromGuide()
	if !g.sparUI.open() {
		t.Fatal("ready screen did not open")
	}
	e.Phase = proto.DuelCounting
	g.hear([]proto.Event{e})
	if g.sparUI.open() {
		t.Fatal("ready screen still covers countdown")
	}
}

func TestDuelAnswerReportsReturnToSand(t *testing.T) {
	for _, phase := range []int{proto.DuelAsked, proto.DuelOver} {
		g, link := duelRing(t)
		g.hear([]proto.Event{proto.Duel{Run: 1, Phase: phase, Teams: [2][2]int{{me + 1}, {me}}, Until: 15}})
		g.reported = [3]float64{proto.SparX + 13, 8, proto.SparZ}
		g.player.Pos[0] = proto.SparX + 12
		g.pressUse()
		if len(link.asked) != 2 {
			t.Fatalf("phase %d: sent %v", phase, link.asked)
		}
		if moved, ok := link.asked[0].(proto.Moved); !ok || moved.Pos != g.player.Pos {
			t.Fatal("answer precedes return to sand")
		}
	}
}

func TestDuelPromptMatchesUse(t *testing.T) {
	g, _ := duelRing(t)
	hand := proto.Spot{ID: 70, Who: me + 1, Family: progress.StormRod, Skill: stormBlink, At: g.player.Pos, Radius: 2, Until: 3}
	g.hear([]proto.Event{hand, proto.Duel{Run: 1, Phase: proto.DuelAsked, Teams: [2][2]int{{me + 1}, {me}}, Until: 15}})
	if got := g.promptWord(); got != "" {
		t.Fatalf("F accepts but also prompts %q", got)
	}
	g.pressUse()
	if got := g.promptWord(); got != "Take my hand!" {
		t.Fatalf("after accepting, F prompts %q", got)
	}
}

func TestDuelClearsExpiredRingEffects(t *testing.T) {
	g, _ := duelRing(t)
	e := proto.Duel{Run: 1, Phase: proto.DuelCounting, Teams: [2][2]int{{me, me + 2}, {me + 1, me + 3}}, Until: 3}
	spot := proto.Spot{ID: 70, Who: me + 1, Family: progress.StormRod, Skill: stormBlink, At: g.player.Pos, Radius: 2, Until: 3}
	g.hear([]proto.Event{spot, e})
	if len(g.spots) != 0 {
		t.Error("old spot survives countdown")
	}
	e.Phase = proto.DuelFighting
	g.hear([]proto.Event{e, spot, proto.PlayerHurt{Who: me + 1, Keeper: me, Harm: 10}})
	if len(g.spots) != 0 {
		t.Error("eliminated keeper's spot survives")
	}
	g.stepping = combat.MoveStep(&combat.Move{Blocks: 3, Seconds: 0.5}, 0)
	g.hear([]proto.Event{proto.PlayerHurt{Who: me, Keeper: me + 3, Harm: 10}})
	if g.stepping.On() {
		t.Error("eliminated keeper continues dashing")
	}
	spot.Who = me + 3
	e.Phase = proto.DuelOver
	g.hear([]proto.Event{spot, e})
	if len(g.spots) != 0 {
		t.Error("spot survives round")
	}
}
