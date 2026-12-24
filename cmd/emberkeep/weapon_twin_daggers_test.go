package main

import (
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// daggersGame gives a game with the Twin Daggers in hand, one Twist picked.
func daggersGame(t *testing.T, id string) (*game, int) {
	t.Helper()
	g, _, _, _ := steelGame(t, id)
	f, pick, _ := steelFX("twist-" + id)
	if f != progress.TwinDaggers {
		t.Fatalf("%s is a Twist of %v", id, f)
	}
	return g, proto.TwistLook(pick.At, pick.Choice)
}

// A hop of Burglar's Dance throws the dancer's own body, and nobody else's;
// the copies of Behind You throw nobody: that dash is the blow's own.
func TestBurglarsDanceHopsItsKeeper(t *testing.T) {
	g, _ := daggersGame(t, "boo")
	e := proto.Spot{ID: 5, Who: me + 1, Family: progress.TwinDaggers, Skill: 5, At: g.player.Pos, Length: 4, Width: 1, Patch: true, Yaw: 0.5, Until: 200}
	g.hear([]proto.Event{e})
	if g.stepping.On() {
		t.Fatal("another keeper's hop throws the player")
	}
	run := e
	run.ID, run.Who, run.Skill = 6, me, 1
	g.hear([]proto.Event{run})
	if g.stepping.On() {
		t.Fatal("the copies of a run throw the player")
	}
	e.ID, e.Who = 7, me
	g.hear([]proto.Event{e})
	if !g.stepping.On() || g.stepping.Hop() <= 0 {
		t.Fatal("the dancer does not hop")
	}
	if len(g.spots) != 3 {
		t.Errorf("%d spots are drawn, want all three", len(g.spots))
	}
}

// A cut leaves a gold cross, Little Boo's a violet one, a Calling Card's pop
// a large one; a hit with another weapon, or a burn, none.
func TestTheDaggersLeaveACross(t *testing.T) {
	g, look := daggersGame(t, "calling-card")
	g.hear([]proto.Event{proto.Status{Who: me, What: proto.StatusHaste, At: 100}}) // the time first
	g.sees(proto.Thing{ID: 9, Kind: proto.Sproutling, Pos: g.player.Pos, Health: 60, Most: 60})
	hit := func(by, cause int) string {
		g.blowSpots = nil
		g.hear([]proto.Event{proto.Hurt{ID: 9, By: by, Harm: 6, Health: 50, Cause: cause}})
		if len(g.blowSpots) == 0 {
			return ""
		}
		return g.blowSpots[0].look.look
	}
	for _, c := range []struct {
		by, cause int
		want      string
	}{{me, proto.CauseBlow, cutCross}, {me, proto.CauseSpot, booCross}, {me, proto.CauseBurn, ""}, {me + 7, proto.CauseBlow, ""}} {
		if got := hit(c.by, c.cause); got != c.want {
			t.Errorf("a hit by %d of cause %d leaves %q, want %q", c.by, c.cause, got, c.want)
		}
	}
	now := g.sclock.server(g.now())
	g.learnSpot(proto.Spot{ID: 5, Who: me, Family: progress.TwinDaggers, Skill: 1, Twist: look, At: g.player.Pos, Radius: 1, Patch: true, Chase: 9, From: now - 1, Until: now + 3})
	if got := hit(me, proto.CauseSpot); got != cardCross {
		t.Errorf("a card that pops leaves %q", got)
	}
	g.wield(progress.SwordShield)
	if got := hit(me, proto.CauseBlow); got != "" {
		t.Errorf("a sword leaves %q", got)
	}
}

// Every skill, Twist and the mastery can be staged for a picture.
func TestTheTwinDaggersAreStaged(t *testing.T) {
	w := combat.Of(progress.TwinDaggers)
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
		g, _ := daggersGame(t, "boo")
		g.progress.Character.Weapons[progress.TwinDaggers].Twists = progress.Twists{}
		showSkillFX(g, name)
		if len(g.spots) == 0 {
			t.Errorf("%s shows nothing", name)
		}
		if want := name == "twist-lucky-button"; (len(g.parts.laid) > 0) != want {
			t.Errorf("%s: %d gold buttons", name, len(g.parts.laid))
		}
	}
}

// With reduced motion nothing of the daggers comes, goes or flies: it is
// there, whole.
func TestTheDaggersStandStill(t *testing.T) {
	s := spotLook{age: 0.01, life: 3, still: true}
	if in, left := s.ofDaggers(0.3, 0.3); in != 1 || left != 1 {
		t.Errorf("still: %v in, %v left", in, left)
	}
	s.still = false
	if in, left := s.ofDaggers(0.3, 0.3); in > 0.1 || left != 1 {
		t.Errorf("new: %v in, %v left", in, left)
	}
	s.age = 2.99
	if in, left := s.ofDaggers(0.3, 0.3); in != 1 || left > 0.1 {
		t.Errorf("nearly over: %v in, %v left", in, left)
	}
}
