package main

import (
	"slices"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/castmodel"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
)

// In the last lesson (#467) the lantern is held as in a fight, with nothing
// in hand too, and he who comes is the one of the quest: one of him, who
// kneels to listen and says his words in the quest's talk.
func TestTheLessonsLanternAndItsKeeper(t *testing.T) {
	at := 100.0
	g := giantGame(&at)
	g.at.realm, g.mode = proto.Scene, building
	link := &said{}
	g.link = link
	g.hear([]proto.Event{proto.Lantern{Full: 0.75, At: at}})
	if !g.lanternShown() || g.giantAsks() {
		t.Error("three panes show, and the key does nothing yet")
	}
	g.hear([]proto.Event{proto.Lantern{Full: 1, At: at}})
	if line, key := g.lanternWords(); line != "Hold the key!" || !key || !g.giantKeyFree() {
		t.Errorf("the lantern says %q", line)
	}
	g.giantKeyWork(true)
	if len(link.asked) != 1 || link.asked[0] != (proto.HoldKey{On: true}) {
		t.Errorf("asked %v", link.asked)
	}
	q := quest.Built().Quest("better_together")
	if act, _ := stepAct(&q.Steps[q.Calls()], "lantern"); act != 0 {
		t.Error("the lantern has a second key")
	}

	g.hear([]proto.Event{
		proto.KeyHeld{Who: me, On: true, From: at, Until: at + 8, At: at},
		theKeeper(proto.OldKeeperComes, 100, 102.4),
		theKeeper(proto.OldKeeperStands, 102.4, 105.9),
		proto.CastAt{Who: "old_keeper", Shown: true, Awake: true, Pos: [3]float64{12, 5, 10}},
	})
	at = 130 // he waits, however long they take
	folk := g.folkNow(0.1)
	if n := len(slices.DeleteFunc(slices.Clone(folk), func(s castSpot) bool { return s.Who != "old_keeper" })); n != 1 {
		t.Fatalf("%d of him", n)
	}
	i := slices.IndexFunc(folk, func(s castSpot) bool { return s.Who == "old_keeper" })
	if folk[i].Key != "giant" || folk[i].Rest != castmodel.Kneel {
		t.Errorf("he is %+v", folk[i])
	}
	if says, _ := g.giantSays(); says != "" || g.giantAsks() {
		t.Errorf("he says %q beside the quest's talk", says)
	}
}
