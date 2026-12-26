package main

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/proto"
)

func warpsAsked(l *said) (out []proto.Warp) {
	for _, r := range l.asked {
		if w, ok := r.(proto.Warp); ok {
			out = append(out, w)
		}
	}
	return out
}

// farOff puts a friend so many blocks from the player.
func farOff(g *game, who int, away float64) [3]float64 {
	at := g.player.Pos
	at[0] += away
	g.others[who].pos, g.others[who].shown = at, at
	return at
}

// The card of a friend of the party has Warp, and of another keeper not.
func TestAFriendsCardHasWarp(t *testing.T) {
	g, link := trio(t)
	g.hear([]proto.Event{threeOf(me, me+1)})
	g.rpg.world.off = [mapGroups]bool{}
	pic := planWorldMap(1024, 600).pic
	friends := 0
	for _, m := range g.mapMarks() {
		if m.kind != mapFriend {
			continue
		}
		friends++
		r, button, travel := cardRoom(mapSeen{marks: []mapMark{m}}, 2, pic)
		if mine := m.name == "Bo"; m.warp != mine || (travel.W > 0) != mine {
			t.Errorf("%s: warp %v, a button %+v", m.name, m.warp, travel)
		} else if mine && (travel.Y+travel.H > button.Y || button.H > 0 && button.Y+button.H > r.Y+r.H || travel.Y < r.Y+36) {
			t.Errorf("card %+v has %+v over %+v", r, travel, button)
		}
		g.openRPG(rpgMap)
		g.warpMark(m)
		if m.warp == (g.rpg.open == rpgMap) {
			t.Errorf("%s: the Map is open %v", m.name, g.rpg.open == rpgMap)
		}
		g.closeRPG()
	}
	if w := warpsAsked(link); friends != 2 || len(w) != 1 || w[0] != (proto.Warp{Who: me + 1}) {
		t.Errorf("of %d friends asked %+v", friends, w)
	}
}

// The prompt comes to one far from their whole party, for a while; the key
// goes to the first friend who is up.
func TestWarpToParty(t *testing.T) {
	g, link := trio(t)
	shows := func(what string, want bool) {
		t.Helper()
		g.passPartyWarp()
		if g.partyWarpShown() != want {
			t.Errorf("%s: it shows %v", what, !want)
		}
	}
	shows("side by side", false)
	g.pressPartyWarp()
	farOff(g, me+1, 300)
	shows("one is near", false)
	farOff(g, me+2, 200)
	tall := g.partyRoom().H
	shows("both are far", true)
	if g.partyRoom().H <= tall {
		t.Error("the prompt has no room of its own")
	}
	g.hear([]proto.Event{proto.Vitals{Who: me + 1, Health: 0, Most: 100}})
	if len(warpsAsked(link)) != 0 {
		t.Fatal("the key works beside a friend")
	}
	g.pressPartyWarp()
	g.pressPartyWarp() // once is enough
	if w := warpsAsked(link); len(w) != 1 || w[0] != (proto.Warp{Who: me + 2}) {
		t.Fatalf("asked %+v", w)
	}
	shows("while the server answers", false)
	g.hear([]proto.Event{proto.WarpNote{Note: proto.WarpDanger, Who: me + 2}})
	if g.said != "Finish the fight first!" {
		t.Errorf("it says %q", g.said)
	}
	shows("refused", true)
	setNow(g, g.now()+partyWarpShow)
	shows("long after", false)
	g.pressPartyWarp()
	if len(warpsAsked(link)) != 2 {
		t.Error("the key stops with the prompt")
	}
	g.hear([]proto.Event{proto.WarpNote{Note: proto.WarpNoPlace, Who: me + 1}})
	if g.said != "You cannot warp to Keeper right now" {
		t.Errorf("it says %q", g.said)
	}
	farOff(g, me+2, 5)
	shows("one is near again", false)
	farOff(g, me+2, 200)
	shows("and far again", true)
	g.at.realm = proto.Workshop
	shows("in the workshop", false)
	g.at.realm = proto.Land
	g.hear([]proto.Event{threeOf(me)})
	shows("alone", false)
}

// A jump to a friend swirls at both ends for everyone who sees it; getting up
// or a step beside a friend does not.
func TestAWarpToAFriendSwirls(t *testing.T) {
	g, _ := trio(t)
	beside := farOff(g, me+1, 300)
	beside[2] += 2
	g.hear([]proto.Event{proto.Up{Who: me + 2, Pos: beside, Health: 10}})
	if n := len(g.waystones.swirls); n != 2 {
		t.Fatalf("%d swirls", n)
	}
	beside[2]++
	g.hear([]proto.Event{proto.Up{Who: me + 2, Pos: beside, Health: 10}})
	g.hear([]proto.Event{proto.Up{Who: me + 1, Pos: [3]float64{g.player.Pos[0] + 150, g.player.Pos[1], g.player.Pos[2]}, Health: 10}})
	if n := len(g.waystones.swirls); n != 2 {
		t.Errorf("a step or a jump to nobody swirls: %d", n)
	}
}

// A creature made stronger or weaker for the party (#609) keeps the share its
// bar shows, and that of the trail of a blow.
func TestAScaledCreaturesBarKeepsItsShare(t *testing.T) {
	g := fighter()
	foe := proto.Thing{ID: 7, Kind: proto.Dummy, Pos: g.player.Pos, Health: 100, Most: 100}
	g.hear([]proto.Event{foe})
	th := g.things[7]
	g.hear([]proto.Event{proto.Hurt{ID: 7, Health: 60}})
	bar := func() (now, trail float64) {
		return float64(th.health) / float64(th.most), th.trail() / float64(th.most)
	}
	now, trail := bar()
	if now != 0.6 || trail != 1 {
		t.Fatalf("after the blow the bar is at %v with its trail to %v", now, trail)
	}
	for _, most := range []int{110, 150, 130, 100} {
		foe.Most, foe.Health = most, most*6/10
		g.hear([]proto.Event{foe})
		if n, tr := bar(); math.Abs(n-now) > 0.01 || math.Abs(tr-trail) > 0.01 {
			t.Errorf("of %d the bar is at %v with its trail to %v", most, n, tr)
		}
	}
}
