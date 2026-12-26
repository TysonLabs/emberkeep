package main

import (
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// keeperOnTheLand gives a game on the land, as a keeper walking to the Keep.
func keeperOnTheLand(t *testing.T) *game {
	t.Helper()
	g := &game{valley: new(world.World), at: travel{realm: proto.Land}}
	g.vitals = vitals{health: playerMost, most: playerMost}
	g.fight.Hold(combat.SwordAndShield)
	g.link = &said{}
	setNow(g, 0)
	return g
}

func TestAWardsBannerNamesItAndItsLevels(t *testing.T) {
	g := keeperOnTheLand(t)
	g.hear([]proto.Event{proto.WardState{Name: "Garden Ward", Levels: [2]int{1, 3}}})
	if g.ward == nil || g.ward.name != "Garden Ward" {
		t.Fatalf("the ward is %+v", g.ward)
	}
	if len(g.wardBanners) != 1 || g.wardBanners[0].kind != wardEnter ||
		g.wardBanners[0].say != "Garden Ward" || g.wardBanners[0].line != "Enemy levels 1 to 3" {
		t.Fatalf("the banners are %+v", g.wardBanners)
	}
	g.hear([]proto.Event{proto.WardState{Name: "Garden Ward", Levels: [2]int{1, 3}}})
	if len(g.wardBanners) != 1 {
		t.Errorf("the same ward again shows %d banners", len(g.wardBanners))
	}
	g.hear([]proto.Event{proto.WardState{Name: "Bad", Levels: [2]int{5, 2}}})
	if g.ward.name != "Garden Ward" {
		t.Errorf("a ward with its levels upside down was taken: %+v", g.ward)
	}
	if wardLine(8, 8) != "Enemy level 8" {
		t.Errorf("one level reads %q", wardLine(8, 8))
	}
	g.hear([]proto.Event{proto.WardState{}})
	if g.ward != nil || len(g.wardBanners) != 1 {
		t.Errorf("walking out leaves the ward %+v, banners %d", g.ward, len(g.wardBanners))
	}
}

func TestTravelForgetsAWardsBanner(t *testing.T) {
	g := keeperOnTheLand(t)
	g.hear([]proto.Event{proto.WardState{Name: "Garden Ward", Levels: [2]int{1, 3}}})
	if g.ward == nil || len(g.wardBanners) != 1 {
		t.Fatalf("before travel the ward is %+v, banners %+v", g.ward, g.wardBanners)
	}
	g.hear([]proto.Event{proto.Entered{World: proto.Grounds}})
	if g.ward != nil || len(g.wardBanners) != 0 {
		t.Errorf("after travel the ward is %+v, banners %+v", g.ward, g.wardBanners)
	}
}

func TestDownedInAWardWaitsForAFriendThenWakesByTheHearth(t *testing.T) {
	g := keeperOnTheLand(t)
	g.hear([]proto.Event{proto.WardState{Name: "Spire Court", Levels: [2]int{8, 10}}})
	g.hear([]proto.Event{proto.Downed{Who: me, At: 10}})
	if !g.downed() {
		t.Fatal("a keeper downed in a ward is not down")
	}
	g.hear([]proto.Event{proto.Revive{Who: me, Share: 0.25, Rate: 0.5, At: 11}})
	if rv, ok := g.revivesShown()[me]; !ok || rv.share != 0.25 {
		t.Fatalf("a friend's help shows %+v %v", rv, ok)
	}
	g.hear([]proto.Event{proto.Downed{Who: me + 1, At: 12}})
	if g.ward.body.fallenOf(me+1) == nil {
		t.Error("a friend down in the ward is not marked")
	}
	g.hear([]proto.Event{proto.Up{Who: me, Health: playerMost}, proto.WardState{Home: true}})
	if g.downed() || g.ward != nil {
		t.Fatalf("woken by the hearth: down %v, ward %+v", g.downed(), g.ward)
	}
	if n := len(g.wardBanners); n == 0 || g.wardBanners[n-1].kind != wardHome {
		t.Errorf("waking by the hearth shows %+v", g.wardBanners)
	}
	if g.revivesShown() != nil {
		t.Error("revives still show out of the ward")
	}
}

// A -ward-wait picture from a start in no ward (a roof, a wall top) gives
// up with a word on where to start, instead of waiting for ever; in a
// ward, or before the land is drawn, it keeps waiting (#451).
func TestAWardWaitFromNoWardGivesUp(t *testing.T) {
	old := wardWait
	wardWait = 4
	t.Cleanup(func() { wardWait = old })
	clock := 100.0
	g := &game{wall: func() float64 { return clock }}
	if err := g.wardWaitOver(false); err != nil {
		t.Fatalf("before the land is drawn: %v", err)
	}
	if err := g.wardWaitOver(true); err != nil {
		t.Fatalf("as the land is drawn: %v", err)
	}
	clock += wardWaitMost - 1
	if err := g.wardWaitOver(true); err != nil {
		t.Fatalf("within the wait: %v", err)
	}
	clock += 2
	if err := g.wardWaitOver(true); err == nil || !strings.Contains(err.Error(), "-x 736 -z 861") {
		t.Errorf("past the wait in no ward: %v", err)
	}
	g.ward = &wardShown{name: "Garden Ward"}
	if err := g.wardWaitOver(true); err != nil {
		t.Errorf("in a ward: %v", err)
	}
}

// On the open land a keeper who is down has a bubble (#609), whose ring runs
// out until it opens, and fills another while a friend helps.
func TestABubbleShowsItsTimeAndTheHelp(t *testing.T) {
	g := keeperOnTheLand(t)
	g.hear([]proto.Event{proto.WardState{Name: "Garden Ward", Levels: [2]int{1, 3}}})
	if len(g.bubblesNow()) != 0 {
		t.Fatal("a bubble shows with nobody down")
	}
	g.others = map[int]*other{me + 1: {name: "Bo", shown: [3]float64{3, 0, 0}}}
	g.hear([]proto.Event{proto.Downed{Who: me, At: 0, UpAt: 12}, proto.Downed{Who: me + 1, At: 0, UpAt: 12}})
	setNow(g, 3)
	g.hear([]proto.Event{proto.Revive{Who: me + 1, Share: 0.5, At: 3}})
	all := g.bubblesNow()
	if len(all) != 2 {
		t.Fatalf("%d bubbles, want the player's and Bo's", len(all))
	}
	for i, b := range all {
		if b.left < 0.74 || b.left > 0.76 || b.size != 1 {
			t.Errorf("bubble %d has %v of its time left and is %v grown, want 0.75 and 1", i, b.left, b.size)
		}
	}
	if all[0].revived != 0 || all[1].revived != 0.5 {
		t.Errorf("helped up %v and %v, want 0 and 0.5", all[0].revived, all[1].revived)
	}
	if g.friendNear() {
		t.Error("Bo is down and counts as one who may help")
	}
	g.hear([]proto.Event{proto.Up{Who: me + 1, Pos: [3]float64{3, 0, 0}, Health: 50}})
	if n := len(g.bubblesNow()); n != 1 || !g.friendNear() {
		t.Errorf("with Bo up there are %d bubbles, a friend near %v", n, g.friendNear())
	}
	g.hear([]proto.Event{proto.Up{Who: me, Health: playerMost}})
	if n := len(g.bubblesNow()); n != 0 {
		t.Errorf("with both up there are %d bubbles", n)
	}
}

func TestADungeonHasNoBubbles(t *testing.T) {
	g, _ := delver(t)
	g.hear([]proto.Event{proto.Downed{Who: me, At: 0}})
	if !g.downed() || len(g.bubblesNow()) != 0 || g.inBubble() {
		t.Errorf("down %v in a dungeon, with %d bubbles", g.downed(), len(g.bubblesNow()))
	}
}

func TestBubbleGoneOnReconnect(t *testing.T) {
	g := keeperOnTheLand(t)
	friend := proto.Player{Who: me + 1, Name: "Bo"}
	g.hear([]proto.Event{proto.WardState{Name: "Garden Ward"}, friend,
		proto.Downed{Who: friend.Who, UpAt: 12}, proto.Revive{Who: friend.Who, Share: 0.5},
		proto.Gone{Who: friend.Who}, friend})
	if len(g.bubblesNow()) != 0 || len(g.ward.revives) != 0 {
		t.Fatal("Bo returned standing but still has a bubble or revive ring")
	}
}
