package main

import (
	"math"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// frostGame gives a game with the Frost Staff in hand, one Twist picked.
func frostGame(t *testing.T, id string) (*game, *[]proto.Request, int) {
	t.Helper()
	g, asked, _, _ := steelGame(t, id)
	f, pick, _ := steelFX("twist-" + id)
	if f != progress.FrostStaff {
		t.Fatalf("%s is a Twist of %v", id, f)
	}
	return g, asked, proto.TwistLook(pick.At, pick.Choice)
}

// The end of a Ski Jump throws the player's own body, and nobody else's.
func TestTheSkiJumpThrowsItsKeeper(t *testing.T) {
	g, _, look := frostGame(t, "ski-jump")
	e := proto.Spot{ID: 5, Who: 2, Family: progress.FrostStaff, Skill: 1, Twist: look, At: g.player.Pos, Radius: 1, Patch: true, Follow: me + 1, Yaw: 0.5, Until: 200}
	g.hear([]proto.Event{e})
	if g.stepping.On() {
		t.Fatal("another keeper's jump throws the player")
	}
	e.ID, e.Follow = 6, me
	g.hear([]proto.Event{e})
	if !g.stepping.On() || g.stepping.Hop() <= 0 {
		t.Fatal("the player is not thrown")
	}
	if len(g.spots) != 2 {
		t.Errorf("%d spots are drawn, want both", len(g.spots))
	}
}

// A Shield Charge on a live Frost Path is longer, and one beside it is not.
func TestAChargeSlidesOnTheIce(t *testing.T) {
	g, _, _ := frostGame(t, "thin-ice")
	g.wield(progress.SwordShield)
	var charge *combat.Skill
	for i := range g.fight.Weapon().Skills {
		if s := &g.fight.Weapon().Skills[i]; s.ID == "shield_charge" {
			charge = s
		}
	}
	g.blowYaw = 0
	g.hear([]proto.Event{proto.Status{Who: me, What: proto.StatusHaste, At: 100}}) // the time first
	now := g.sclock.server(g.now())
	path := proto.Spot{ID: 9, Who: 2, Family: progress.FrostStaff, Skill: 1, At: g.player.Pos, Length: 10, Width: 3, Yaw: math.Pi / 2, From: now - 1, Until: now + 3}
	if got := g.slideMove(charge); got != charge {
		t.Error("it slides with no ice")
	}
	g.hear([]proto.Event{path})
	if got := g.slideMove(charge); got.Move.Blocks <= charge.Move.Blocks {
		t.Errorf("on the ice it goes %v blocks", got.Move.Blocks)
	}
	g.spots = nil
	path.At[0] += 30
	g.hear([]proto.Event{path})
	if got := g.slideMove(charge); got != charge {
		t.Error("it slides on ice 30 blocks away")
	}
	g.spots = nil
	path.At[0], path.From, path.Until = g.player.Pos[0], now-5, now-0.01
	g.hear([]proto.Event{path})
	if got := g.slideMove(charge); got != charge {
		t.Error("it slides on ice that has melted")
	}
}

// Every skill, Twist and the mastery can be staged for a picture.
func TestTheFrostStaffIsStaged(t *testing.T) {
	w := combat.Of(progress.FrostStaff)
	var names []string
	for _, s := range w.Skills {
		names = append(names, strings.ReplaceAll(s.ID, "_", "-"))
	}
	for at := range progress.TwistMastery + 1 {
		for _, c := range w.Choices(at) {
			names = append(names, "twist-"+strings.ReplaceAll(c.ID, "_", "-"))
		}
	}
	if len(names) != 14 {
		t.Fatalf("%d to stage, want 14: %v", len(names), names)
	}
	for _, name := range names {
		g, _, _ := frostGame(t, "ski-jump")
		g.progress.Character.Weapons[progress.FrostStaff].Twists = progress.Twists{}
		showSkillFX(g, name)
		if len(g.spots) == 0 {
			t.Errorf("%s shows nothing", name)
		}
		if want := name == "twist-bookshelf"; (len(g.parts.laid) > 0) != want {
			t.Errorf("%s: %d walls", name, len(g.parts.laid))
		}
		if id, twist := strings.CutPrefix(name, "twist-"); twist {
			for _, s := range g.spots {
				if got := twistID(s.Family, s.Twist); got != strings.ReplaceAll(id, "-", "_") {
					t.Errorf("%s: a spot of %q", name, got)
				}
			}
		}
	}
}

// Ice comes from the staff outwards, all of it is there soon, and it melts
// from the edges in; with reduced motion it stands still.
func TestIceGrowsAndMelts(t *testing.T) {
	at := func(age float64) spotLook { return spotLook{age: age, life: 4} }
	if s := at(0.1); s.here(0, 0) != 1 || s.here(1, 0) != 0 {
		t.Error("it does not come from the staff outwards")
	}
	if s := at(0.4); s.here(1, 1) != 1 {
		t.Error("it is not all there")
	}
	if s := at(3.75); s.here(0, 1) >= s.here(0, 0) {
		t.Error("it does not melt from the edges in")
	}
	if s := at(4); s.here(0, 0) != 0 {
		t.Error("it does not go")
	}
	if s := (spotLook{age: 0, life: 4, still: true}); s.here(1, 1) != 1 {
		t.Error("it moves with reduced motion")
	}
}

// Only the shatter of a stamp has the effect of one: a stamp that still
// counts would shatter in its keeper's eyes as it lands.
func TestAStampThatCountsDoesNotShatter(t *testing.T) {
	s := spotLook{family: progress.FrostStaff, skill: 5, radius: 4, life: 3}
	if got := spotAbility(s); got != "" {
		t.Errorf("it plays %q as it counts", got)
	}
	s.patch = true
	if got := spotAbility(s); got != "frost_shatter" {
		t.Errorf("it shatters with %q", got)
	}
}
