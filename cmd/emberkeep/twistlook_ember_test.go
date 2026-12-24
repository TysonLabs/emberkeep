package main

import (
	"testing"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// Every Twist and mastery of the two weapons can be told of and staged for a
// picture, and is known by its own id.
func TestEveryEmberTwistHasAPicture(t *testing.T) {
	if len(emberFXNames) != 18 {
		t.Fatalf("%d Twists and masteries, want 18", len(emberFXNames))
	}
	for _, name := range emberFXNames {
		f, at, choice, ok := emberFX(name)
		if !ok {
			t.Fatalf("%s is not known", name)
		}
		id := emberTwistID(f, proto.TwistLook(at, choice))
		if twistFXName(id) != name {
			t.Errorf("%s was told as %q", name, id)
		}
		if got, err := skillFXFamily(name); err != nil || got != f {
			t.Errorf("-skill-fx %s is of %v, %v", name, got, err)
		}
		if sk := twistedSkill(f, at, choice); sk == nil || !combat.Of(f).Choices(at)[choice-1].Built {
			t.Errorf("%s is not built", name)
		}
	}
	for _, look := range []int{0, -1, 3, 16 * 9, 1<<20 + 1} {
		if id := emberTwistID(progress.FireStaff, look); id != "" {
			t.Errorf("look %d is %q", look, id)
		}
	}
}

// A spot told with a Twist keeps it for its look, and plays the effect that
// goes with it: a ball that rolls and a star that falls are drawn, and do
// not burn the ground they pass.
func TestATwistsSpotKeepsItsLook(t *testing.T) {
	g := &game{}
	spot := func(f progress.Type, place, at, choice int, e proto.Spot) spotLook {
		g.spots = nil
		e.ID, e.Family, e.Skill, e.Twist = 1, f, place, proto.TwistLook(at, choice)
		g.learnSpot(e)
		v := g.volleyAt(e.From)
		if len(v.spots) != 1 {
			t.Fatalf("%d spots", len(v.spots))
		}
		return v.spots[0]
	}
	for _, c := range []struct {
		say  string
		got  spotLook
		id   string
		want string
	}{
		{"Popcorn", spot(progress.FireStaff, 1, 0, 2, proto.Spot{Radius: 2, From: 1, Until: 5}), "popcorn", burningGround},
		{"its pop", spot(progress.FireStaff, 1, 0, 2, proto.Spot{Radius: 2, From: 1, Until: 1.3, Patch: true}), "popcorn", fireballBurst},
		{"the rolling ball", spot(progress.FireStaff, 4, 3, 2, proto.Spot{Length: 8, Width: 3, From: 1, Until: 2, Patch: true, Thick: 1}), "snowball_effect", ""},
		{"a falling star", spot(progress.FireStaff, 5, progress.TwistMastery, 1, proto.Spot{Radius: 1.5, From: 1, Until: 2, Patch: true}), "star_family", ""},
		{"a landed star", spot(progress.FireStaff, 5, progress.TwistMastery, 1, proto.Spot{Radius: 1.5, From: 1, Until: 1.3, Patch: true}), "star_family", fireballBurst},
		{"no Twist", spot(progress.FireStaff, 1, 0, 0, proto.Spot{Radius: 2, From: 1, Until: 5}), "", burningGround},
	} {
		if c.got.tw.id != c.id || spotAbility(c.got) != c.want {
			t.Errorf("%s is %q and plays %q, want %q and %q", c.say, c.got.tw.id, spotAbility(c.got), c.id, c.want)
		}
	}
}

// A Pocket Ember lies where it was left until somebody takes it or its time
// is over. No body walks into it.
func TestAPocketEmberLiesUntilItIsTaken(t *testing.T) {
	g := &game{}
	ember := proto.Laid{ID: 4, What: proto.LaidPickup, Type: progress.EmberCenser, Skill: 2, Twist: proto.TwistLook(1, 2), Pos: [3]float64{1, 2, 3}, Size: [3]float64{1, 1, 1}, From: 1, Until: 21}
	g.partsHear(ember)
	if len(g.solids()) != 0 || len(g.parts.laid) != 0 {
		t.Error("an ember is solid")
	}
	if at := g.embersAt(2); len(at) != 1 || at[0].at != ember.Pos || !at[0].heal {
		t.Fatalf("it is shown as %+v", at)
	}
	g.partsHear(proto.LaidGone{ID: 4, By: 1, At: 3})
	if len(g.embersAt(3)) != 0 {
		t.Error("it lies there after it was taken")
	}
	g.partsHear(ember)
	if len(g.embersAt(21)) != 0 || len(g.parts.embers) != 0 {
		t.Error("it lies there after its time")
	}
	ember.ID, ember.Until = 5, 0
	g.partsHear(ember)
	if len(g.parts.embers) != 0 {
		t.Error("one with no time was kept")
	}
}

// An aimed Fuse shows where it will go off; another strip has no such end.
func TestAnAimedFuseShowsItsEnd(t *testing.T) {
	fuse := twistedSkill(progress.FireStaff, 2, 2)
	end := aimedEnd(fuse, [3]float64{1, 0, 1}, 0)
	if len(end) != 1 || end[0].at[0] != 1+fuse.Spot.Strip.Length || end[0].radius != fuse.Spot.End.Radius || !end[0].aimed {
		t.Errorf("its end is %+v", end)
	}
	if end := aimedEnd(twistedSkill(progress.FireStaff, 2, 1), [3]float64{}, 0); end != nil {
		t.Errorf("the curtain ends at %+v", end)
	}
}
