package main

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The game draws Ding's echo in beads because it flies slower than a small ball:
// the data must keep it so, and its ring faster.
func TestWardingBellTellsTheEchoFromTheRing(t *testing.T) {
	b := combat.Of(progress.WardingBell).Basic
	e, ok := combat.Own[combat.BellEcho](&b)
	if !ok || e.Speed >= littleSpeed || b.Shot.Speed < littleSpeed {
		t.Errorf("the ring flies at %v and its echo at %v: want them on two sides of %v", b.Shot.Speed, e.Speed, littleSpeed)
	}
}

// The skills are drawn by their places: these are the ones of the file.
func TestWardingBellPlacesAreItsSkills(t *testing.T) {
	w := combat.Of(progress.WardingBell)
	for place, id := range map[int]string{bellBigBell: "big_bell", bellMyOwn: "my_own_bell", bellRingBack: "ring_back", bellLullaby: "lullaby", bellEvening: "evening_song"} {
		if got := w.Pick(place); got == nil || got.ID != id {
			t.Errorf("place %d is not %s", place, id)
		}
	}
}

// Gift Wrap's present goes to the nearest friend, as the server gives its
// ward; a shot that is sent back is no present, and nor is another weapon's.
func TestWardingBellPresentGoesToTheNearestFriend(t *testing.T) {
	g := castGame(t)
	c := &g.progress.Character
	w := &c.Weapons[progress.WardingBell]
	w.Unlocked, w.Level = true, progress.MaxLevel
	g.wield(progress.WardingBell)
	at := g.player.Pos
	for who, d := range map[int]float64{me + 1: 7, me + 2: 3} {
		g.hear([]proto.Event{proto.Player{Who: who, Name: "Bob", Pos: [3]float64{at[0] + d, at[1], at[2]}}})
	}
	stop := proto.LobStopped{Thing: 9, By: me, Pos: up(at, 1), At: g.sclock.server(g.now())}
	bellGift(g, stop)
	if n := len(g.blowSpots); n != 0 {
		t.Fatalf("with no Twist there are %d presents", n)
	}
	w.Twists.Picks[2] = 2
	back := stop
	back.Back = true
	bellGift(g, back)
	bellGift(g, stop)
	if len(g.blowSpots) != 1 || g.blowSpots[0].who != me+2 || !g.blowSpots[0].look.heal {
		t.Fatalf("the presents: %+v, want one for %d", g.blowSpots, me+2)
	}
	if d := dist(g.blowSpots[0].look.tw.from, stop.Pos); d > 1e-9 || math.IsNaN(d) {
		t.Errorf("it starts %.1f from where the shot stopped", d)
	}
}

// Player numbers are join order, not visibility or authority. Every client
// sees a Gift Wrap caught by an earlier keeper, and its present goes to the
// nearest friend who is up, as the server's nearestFriend does.
func TestWeaponWardingBellPresentMatchesTheServer(t *testing.T) {
	oldMe := me
	me = 3
	t.Cleanup(func() { me = oldMe })

	g := fighter()
	from := g.player.Pos
	from[0] += 6
	twists := progress.Twists{}
	twists.Picks[2] = 2 // Gift Wrap
	g.others = map[int]*other{
		1: {shown: from, weapon: progress.WardingBell, twists: twists},
		2: {shown: [3]float64{from[0] - 1, from[1], from[2]}},
	}
	g.spar = &sparring{fallen: map[int]*fall{2: {}}}

	bellGift(g, proto.LobStopped{Thing: 9, By: 1, Pos: up(from, 1)})
	if len(g.blowSpots) != 1 || g.blowSpots[0].who != me {
		t.Fatalf("the presents are %+v, want one for the nearest friend who is up (%d)", g.blowSpots, me)
	}
}
