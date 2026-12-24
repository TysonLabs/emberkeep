package main

import (
	"testing"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// A mix shows where it was each time, and is named on screen with its line
// only when the server says it is found.
func TestAMixIsShownAndNamed(t *testing.T) {
	g, _ := partGame()
	mixed := proto.Mixed{Mix: "fire_whirl", Who: me, With: me + 1, Pos: g.player.Pos, At: 100}
	g.hear([]proto.Event{mixed, proto.CodexNote{What: proto.CodexFound, Entry: "fire_whirl", At: 100}, mixed,
		proto.CodexNote{What: proto.CodexFound, Entry: "no_mix", At: 100}})
	if ts := g.gear.toasts; g.gear.big != "New mix! Fire Whirl" || len(ts) != 1 || ts[0].hint != "Spin in the fire and up it goes!" || len(g.levels.banners) != 0 {
		t.Errorf("banner %q, toasts %+v, others %+v", g.gear.big, ts, g.levels.banners)
	}
	if len(g.volleyAt(100.1).parts.puffs) != 2 {
		t.Error("a mix shows nothing where it was")
	}
}

// What is told of a mix is drawn as its own: no fire of the skill it was.
func TestAMixesSpotsAndShots(t *testing.T) {
	g, _ := partGame()
	g.hear([]proto.Event{
		proto.Spot{ID: 7, Who: me, Family: progress.FireStaff, Skill: 1, At: g.player.Pos, Radius: 2.5, From: 99, Until: 103},
		proto.SpotEnded{ID: 7, Why: proto.SpotUsed, At: 100},
		proto.Spot{ID: 8, Who: me, Family: progress.FireStaff, Skill: 1, Mix: "fire_whirl", At: g.player.Pos, Radius: 4.5, From: 100, Until: 100.8},
		proto.Shot{ID: 9, Who: me, Family: progress.Bow, From: g.player.Pos, Dir: [3]float64{1}, Speed: 30, Range: 20, At: 99.9},
		proto.Shot{ID: 9, Who: me, Family: progress.Bow, From: g.player.Pos, Dir: [3]float64{1}, Speed: 30, Range: 17, At: 100, Mix: "golden_arrow"},
	})
	v := g.volleyAt(100.1)
	if len(v.spots) != 1 || v.spots[0].mix != "fire_whirl" || spotAbility(v.spots[0]) != "" {
		t.Errorf("spots %+v", v.spots)
	}
	if len(v.shots) != 1 || v.shots[0].mix != "golden_arrow" {
		t.Errorf("shots %+v", v.shots)
	}
}

// A mix's shape has the mix's look and not the Twist's of the skill it came
// of (#482); an arrow keeps its Twist's look with the mix's over it (#481).
func TestAMixOfATwistHasTheMixesLook(t *testing.T) {
	g, _ := partGame()
	popcorn, bent := proto.TwistLook(0, 2), proto.TwistLook(2, 1)
	g.hear([]proto.Event{
		proto.Spot{ID: 7, Who: me, Family: progress.FireStaff, Skill: 1, Twist: popcorn, At: g.player.Pos, Radius: 2.5, From: 99, Until: 103},
		proto.Spot{ID: 8, Who: me, Family: progress.FireStaff, Skill: 1, Twist: popcorn, Patch: true, Mix: "fire_whirl", At: g.player.Pos, Radius: 4.5, From: 100, Until: 100.8},
		proto.Shot{ID: 9, Who: me, Family: progress.Bow, Skill: 3, Twist: bent, From: g.player.Pos, Dir: [3]float64{1}, Speed: 30, Range: 17, At: 100, Mix: "golden_arrow"},
	})
	v := g.volleyAt(100.1)
	if len(v.spots) != 2 || len(v.shots) != 1 {
		t.Fatalf("%d spots and %d shots", len(v.spots), len(v.shots))
	}
	for _, s := range v.spots {
		if s.mix == "" && s.tw.id != "popcorn" || s.mix != "" && (s.tw.id != "" || s.look != "" || spotAbility(s) != "") {
			t.Errorf("a spot of %q is drawn as %q, %q and %q", s.mix, s.tw.id, s.look, spotAbility(s))
		}
	}
	if s := v.shots[0]; s.mix != "golden_arrow" || s.look != "boomerangs" {
		t.Errorf("the arrow is of %q and %q", s.mix, s.look)
	}
}

// Recall Arrow can pass through a mix and then turn home. Its server-owned
// turn changes its path, not the mix look carried by the shot.
func TestATurnedShotKeepsItsMix(t *testing.T) {
	g, _ := partGame()
	g.hear([]proto.Event{
		proto.Shot{ID: 9, Who: me, Family: progress.Bow, Skill: 3, From: g.player.Pos, Dir: [3]float64{1}, Speed: 30, Range: 20, At: 100, Mix: "golden_arrow"},
		proto.ShotTurned{ID: 9, How: proto.ShotReturns, Pos: [3]float64{g.player.Pos[0] + 4, g.player.Pos[1], g.player.Pos[2]}, Dir: [3]float64{-1}, Speed: 30, Range: 4, At: 100.1},
	})
	v := g.volleyAt(100.1)
	if len(v.shots) != 1 || v.shots[0].mix != "golden_arrow" {
		t.Fatalf("turned shots %+v", v.shots)
	}
}

// Tab beside a straw keeper asks it for its skill; elsewhere, and in a
// run, it does not.
func TestTabAsksAStrawKeeper(t *testing.T) {
	g, sent := sparrer()
	n := len(combat.Of(progress.FireStaff).Skills)
	straw := proto.Laid{ID: 4, What: proto.LaidStandIn, Type: progress.FireStaff, Skill: 1, Pos: [3]float64{proto.SparX - 10, 8, proto.SparZ}, Until: 1e9}
	bad := straw
	bad.ID, bad.Skill = 5, n+1
	g.hear([]proto.Event{straw, bad})
	if len(g.parts.straws) != 1 {
		t.Fatalf("straw keepers %+v", g.parts.straws)
	}
	g.player.Pos = [3]float64{proto.SparX - 6, 8, proto.SparZ}
	if w := g.promptWord(); w != "Guide" {
		t.Errorf("away from it the prompt says %q", w)
	}
	g.player.Pos[0] = proto.SparX - 8
	if w := g.promptWord(); w != "Ask for Burning Ground" {
		t.Errorf("beside it the prompt says %q", w)
	}
	g.pressTab()
	asked := 0
	for _, r := range sent.asked {
		if r == (proto.Touch{ID: 4}) {
			asked++
		}
	}
	if asked != 1 || g.at.menu {
		t.Errorf("Tab beside it: asked %d times, the Guide open %v", asked, g.at.menu)
	}
	g.spar = &sparring{}
	if len(g.strawsAt()) != 0 || g.askStraw() {
		t.Error("they are there in a run")
	}
}
