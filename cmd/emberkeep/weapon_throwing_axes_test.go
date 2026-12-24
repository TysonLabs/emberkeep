package main

import (
	"math"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// cleaverGame gives a game with the Throwing Axes in hand, one Twist picked.
func cleaverGame(t *testing.T, id string) *game {
	t.Helper()
	g, _, _, _ := steelGame(t, id)
	if g.inHand() != progress.ThrowingAxes {
		t.Fatalf("%s puts %v in hand", id, g.inHand())
	}
	return g
}

// A Sidestep Toss slides the player to the side they walk, and to the right
// when they stand still; any other throw leaves them where they are.
func TestASidestepSlidesToTheSideTheyWalk(t *testing.T) {
	for _, c := range []struct{ walks, side float64 }{{1, 1}, {0, 1}, {-1, -1}} {
		g := cleaverGame(t, "butterfingers")
		w := g.fight.Weapon()
		g.moveWas = [2]float64{1, c.walks}
		if g.beginStep(0, 0, w.Pick(cleaverChops)); g.stepping.On() {
			t.Error("a Chop Chop moves the player")
		}
		g.beginStep(0, 0, w.Pick(cleaverSide))
		if !g.stepping.On() {
			t.Fatalf("walking %v: no slide", c.walks)
		}
		var x, z float64
		for range 200 {
			dx, dz := g.stepping.Advance(0.01)
			x, z = x+dx, z+dz
		}
		sin, cos := math.Sincos(g.blowYaw)
		along, right := x*cos+z*sin, -x*sin+z*cos
		if math.Abs(right-5*c.side) > 0.1 || math.Abs(along) > 0.1 {
			t.Errorf("walking %v: it slides %.2f to the right and %.2f ahead", c.walks, right, along)
		}
	}
}

// Every skill, Twist and the mastery can be staged for a picture, and what
// is told is drawn as the Twist it is of.
func TestTheThrowingAxesAreStaged(t *testing.T) {
	w := combat.Of(progress.ThrowingAxes)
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
		g := cleaverGame(t, "tea-tray")
		g.progress.Character.Weapons[progress.ThrowingAxes].Twists = progress.Twists{}
		showSkillFX(g, name)
		if len(g.spots)+len(g.flights) == 0 {
			t.Errorf("%s shows nothing", name)
		}
		v := g.volleyAt(g.sclock.server(g.now()))
		for _, s := range v.shots {
			if id, ok := strings.CutPrefix(name, "twist-"); ok && s.look != strings.ReplaceAll(id, "-", "_") {
				t.Errorf("%s: a shot of %q", name, s.look)
			}
		}
	}
}

// A sink falls until its server says it lands, and never jumps on its way;
// with reduced motion it stands there.
func TestTheSinkFalls(t *testing.T) {
	k, ok := combat.Own[combat.CleaverSink](combat.Of(progress.ThrowingAxes).Twisted(progress.Twists{Mastery: 1}).Pick(cleaverStorm))
	if !ok {
		t.Fatal("the mastery has no sink")
	}
	s := spotLook{life: k.Falls + sinkStays}
	was, _ := sinkHigh(s)
	if was < 6 {
		t.Errorf("it starts %.1f blocks up", was)
	}
	for s.age = 0.02; s.age < s.life; s.age += 0.02 {
		high, landed := sinkHigh(s)
		if high > was || (high > 0) != (s.age < k.Falls-1e-9) || (landed < 0) != (s.age < k.Falls-1e-9) {
			t.Fatalf("%.2f s: it is %.2f up, from %.2f, landed %.2f", s.age, high, was, landed)
		}
		was = high
	}
	if high, landed := sinkHigh(spotLook{life: s.life, still: true}); high != 0 || landed < 0 {
		t.Error("it falls with reduced motion")
	}
}

// An egg sits on the head it landed on.
func TestAnEggSitsOnTheHead(t *testing.T) {
	g := cleaverGame(t, "sunny-side-up")
	g.sees(proto.Thing{ID: 77, Kind: proto.Sproutling, Pos: g.player.Pos, Health: 9, Most: 9})
	g.things[77].beast.top = 3.25
	cleaverHears(g, proto.Spot{ID: 901, Family: progress.ThrowingAxes, Skill: cleaverPans, Chase: 77})
	if got := eggHigh(901); got != 3.25 {
		t.Errorf("it sits %.2f up, want 3.25", got)
	}
	if got := eggHigh(902); got == 3.25 {
		t.Error("another egg sits on the same head")
	}
}
