package main

import (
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
