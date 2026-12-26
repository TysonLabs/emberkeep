package main

import (
	"slices"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/meadow"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
)

func waystoneGame(t *testing.T) *game {
	t.Helper()
	g := fighter()
	g.land = worldgen.FreshHome(7, 4)
	g.player.Pos = g.land.Waystones()[0].Arrive
	return g
}

func waystonesOnMap(g *game) (ids []string) {
	for _, m := range g.mapMarks() {
		if m.kind == mapWaystone {
			ids = append(ids, m.id)
		}
	}
	return ids
}

// Only lit waystones are on the Map, and the one at home is always lit.
func TestTheMapShowsTheLitWaystones(t *testing.T) {
	g := waystoneGame(t)
	if got := waystonesOnMap(g); !slices.Equal(got, []string{""}) {
		t.Fatalf("a new world has %q", got)
	}
	g.hear([]proto.Event{proto.Waystones{Lit: []string{meadow.ZoneID}, New: meadow.ZoneID, Who: me}})
	if got := waystonesOnMap(g); !slices.Equal(got, []string{"", meadow.ZoneID}) {
		t.Errorf("with the meadow's lit it has %q", got)
	}
	if len(g.gear.toasts) != 1 || len(g.waystones.swirls) != 1 {
		t.Errorf("%d toasts and %d swirls", len(g.gear.toasts), len(g.waystones.swirls))
	}
	// Old news, as on joining, is not shown again.
	g.hear([]proto.Event{proto.Waystones{Lit: []string{meadow.ZoneID}}})
	if len(g.gear.toasts) != 1 {
		t.Error("joining tells of a new one")
	}
}

// F at a lit waystone opens the Map on the whole land, and its card has a
// button for Fast Travel clear of the waypoint's.
func TestAWaystoneOpensTheMap(t *testing.T) {
	g := waystoneGame(t)
	if w := g.promptWord(); w != "Waystone" || promptKey(w) != "F" {
		t.Fatalf("the prompt says %q", w)
	}
	g.pressUse()
	if g.rpg.open != rpgMap || !g.rpg.world.wide {
		t.Fatal("F did not open the Map on the whole land")
	}
	pic := planWorldMap(1024, 600).pic
	for _, m := range g.waystoneMarks() {
		r, button, travel := cardRoom(mapSeen{marks: []mapMark{m}}, 2, pic)
		if travel.W == 0 || travel.Y+travel.H > button.Y || button.Y+button.H > r.Y+r.H || travel.Y < r.Y+36 {
			t.Errorf("card %+v has %+v over %+v", r, travel, button)
		}
	}
	if _, _, travel := cardRoom(mapSeen{marks: []mapMark{{kind: mapHome}}}, 2, pic); travel.W != 0 {
		t.Error("the hearth has a Fast Travel button")
	}
	g.closeRPG()
	g.player.Pos = g.land.Waystones()[1].Arrive
	if w := g.promptWord(); w == "Waystone" {
		t.Error("an unlit one offers travel")
	}
}

// Fast Travel closes the Map; the server's answer moves the keeper with a
// swirl at both ends, or says why not.
func TestFastTravel(t *testing.T) {
	g := waystoneGame(t)
	g.waystones.lit = []string{meadow.ZoneID}
	ask := func() {
		g.openRPG(rpgMap)
		g.fastTravel(g.waystoneMarks()[1])
	}
	ask()
	if g.rpg.open != rpgNone || !g.warping() {
		t.Fatal("the Map is open, or nothing was asked")
	}
	g.hear([]proto.Event{proto.WarpNote{Note: proto.WarpDanger, Waystone: meadow.ZoneID}})
	if g.said != "Finish the fight first!" || g.warping() || len(g.waystones.swirls) != 0 {
		t.Errorf("refused, it says %q", g.said)
	}
	ask()
	to := g.land.Waystones()[1]
	if to.Zone != meadow.ZoneID {
		to = g.land.Waystones()[slices.IndexFunc(g.land.Waystones(), func(w worldgen.Waystone) bool { return w.Zone == meadow.ZoneID })]
	}
	g.hear([]proto.Event{proto.Up{Who: me, Pos: to.Arrive, Health: 10}})
	if g.player.Pos != to.Arrive || g.warping() || len(g.waystones.swirls) != 2 {
		t.Errorf("at %v with %d swirls", g.player.Pos, len(g.waystones.swirls))
	}
	// Getting up after a fall is no journey.
	g.hear([]proto.Event{proto.Up{Who: me, Pos: to.Arrive, Health: 10}})
	if len(g.waystones.swirls) != 2 {
		t.Error("getting up swirls")
	}
}

// A swirl fades, and with Reduced motion nothing in it turns or rises.
func TestTheSwirl(t *testing.T) {
	w := swirl{from: 10}
	if len(w.motes(9.9, false)) != 0 || len(w.motes(10+swirlTime, false)) != 0 {
		t.Error("it shows before or after its time")
	}
	a, b := w.motes(10.2, true), w.motes(10.9, true)
	if a[3].at != b[3].at || a[3].ink.A <= b[3].ink.A {
		t.Error("with Reduced motion it moves, or does not fade")
	}
	if c, d := w.motes(10.2, false), w.motes(10.9, false); c[3].at == d[3].at {
		t.Error("it does not whirl")
	}
}
