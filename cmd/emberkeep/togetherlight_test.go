package main

import (
	"testing"

	"github.com/TysonLabs/emberkeep/cmd/internal/impact"
	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// A mix of two friends is fainter and has fewer small pieces; one the player
// had either half of shows in full, whoever's skill it came of (#479).
func TestAFriendsMixIsFainter(t *testing.T) {
	for _, c := range []struct {
		name      string
		who, with int
		faint     bool
	}{{"mine", me, 2, false}, {"the other half is mine", 2, me, false}, {"two friends", 2, 3, true}} {
		g, _ := partGame()
		g.hear([]proto.Event{
			proto.Mixed{Mix: "fire_whirl", Who: c.who, With: c.with, Pos: g.player.Pos, At: 100},
			proto.Spot{ID: 8, Who: c.who, Family: progress.FireStaff, Skill: 1, Mix: "fire_whirl", At: g.player.Pos, Radius: 4.5, From: 100, Until: 100.8},
			proto.Shot{ID: 9, Who: c.who, Family: progress.Bow, From: g.player.Pos, Dir: [3]float64{1}, Speed: 30, Range: 17, At: 100, Mix: "fire_whirl"},
		})
		v := g.volleyAt(100.1)
		if len(v.spots) != 1 || len(v.shots) != 1 || len(v.parts.puffs) != 1 {
			t.Fatalf("%s: %+v", c.name, v)
		}
		if v.spots[0].faint != c.faint || v.shots[0].friend != c.faint || v.parts.puffs[0].faint != c.faint {
			t.Errorf("%s: spot %v, shot %v, puff %v, want %v", c.name, v.spots[0].faint, v.shots[0].friend, v.parts.puffs[0].faint, c.faint)
		}
		if few := v.spots[0].some(48) < 48 && v.shots[0].some(9) < 9; few != c.faint {
			t.Errorf("%s: %d and %d small pieces", c.name, v.spots[0].some(48), v.shots[0].some(9))
		}
	}
	// A mix of long ago lends nothing to one of two friends now.
	g, _ := partGame()
	g.hear([]proto.Event{
		proto.Mixed{Mix: "fire_whirl", Who: 2, With: me, Pos: g.player.Pos, At: 90},
		proto.Spot{ID: 8, Who: 2, Family: progress.FireStaff, Skill: 1, Mix: "fire_whirl", At: g.player.Pos, Radius: 4.5, From: 100, Until: 100.8},
	})
	if v := g.volleyAt(100.1); !v.spots[0].faint {
		t.Error("a friends' mix shows as the player's own")
	}
}

// On Low every mix has half of its small pieces, and in reduced motion they
// hold still where they are full; its shape on the ground stays.
func TestAMixOnLowAndHeldStill(t *testing.T) {
	was := impact.CurrentQuality()
	defer impact.SetQuality(was)
	for _, m := range combat.BuiltMixes() {
		for _, q := range []impact.Quality{impact.High, impact.Low} {
			impact.SetQuality(q)
			g, _ := partGame()
			g.settings.ReducedMotion = true
			g.hear([]proto.Event{proto.Spot{ID: 8, Who: me, Mix: m.ID, At: g.player.Pos, Radius: 4.5, From: 100, Until: 100.8}})
			s := g.volleyAt(100.1).spots[0]
			want := 24
			if q == impact.Low {
				want = 12
			}
			if !s.still || s.some(24) != want || s.radius != 4.5 {
				t.Errorf("%s at %v: %+v, %d pieces", m.ID, q, s, s.some(24))
			}
		}
	}
}

// The Old Keeper is everyone's: what he puts on the ground is never as faint
// as a friend's, and his rings say at once where they reach in reduced
// motion.
func TestTheOldKeepersLightIsNeverFaint(t *testing.T) {
	g, _ := partGame()
	g.hear([]proto.Event{
		proto.Spot{ID: 8, Skill: giantSkill, At: g.player.Pos, Radius: 8, From: 100, Until: 102, Patch: true},
		proto.Spot{ID: 9, Skill: giantSkill, At: [3]float64{900, 0, 900}, Radius: 6, From: 100, Until: 106, Patch: true, Heal: true},
	})
	for _, s := range g.volleyAt(100.1).spots {
		if s.faint {
			t.Errorf("faint: %+v", s)
		}
	}
	if spread(0.1, true) != 1 || spread(0.1, false) >= 0.9 || spread(1, false) != 1 {
		t.Error("a ring does not run out as it should")
	}
}
