package main

import (
	"math"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// stormGame gives a game with the Storm Rod in hand, one Twist picked.
func stormGame(t *testing.T, id string) (*game, *[]proto.Request, int) {
	t.Helper()
	g, asked, _, _ := steelGame(t, id)
	f, pick, _ := steelFX("twist-" + id)
	if f != progress.StormRod {
		t.Fatalf("%s is a Twist of %v", id, f)
	}
	g.hear([]proto.Event{proto.Status{Who: me, What: proto.StatusHaste, At: 100}}) // the time
	return g, asked, proto.TwistLook(pick.At, pick.Choice)
}

// The skills are drawn by their places: these are the ones of the file.
func TestStormRodPlacesAreItsSkills(t *testing.T) {
	w := combat.Of(progress.StormRod)
	for place, id := range map[int]string{stormLeap: "leapfrog", stormBlink: "blink", stormSocks: "static_socks", stormVane: "weather_vane", stormJoin: "join_the_stars"} {
		if got := w.Pick(place); got == nil || got.ID != id {
			t.Errorf("place %d is not %s", place, id)
		}
	}
}

// A hand held out is taken with the key, once, and only by a friend who is
// near it: never by who offers it.
func TestAFriendsHandIsTakenWithTheKey(t *testing.T) {
	g, asked, look := stormGame(t, "take-my-hand")
	now := g.sclock.server(g.now())
	hand := proto.Spot{ID: 70, Who: me, Family: progress.StormRod, Skill: stormBlink, Twist: look, At: g.player.Pos, Radius: 2, From: now, Until: now + 3}
	g.hear([]proto.Event{hand})
	if w := g.promptWord(); w == "Take my hand!" {
		t.Error("their own hand is offered to them")
	}
	hand.ID, hand.Who, hand.At[0] = 71, me+1, hand.At[0]+9
	g.hear([]proto.Event{hand})
	if w := g.promptWord(); w == "Take my hand!" {
		t.Error("a hand 9 blocks away is offered")
	}
	hand.ID, hand.At = 72, g.player.Pos
	g.hear([]proto.Event{hand})
	if w := g.promptWord(); w != "Take my hand!" {
		t.Fatalf("the prompt says %q", w)
	}
	touches := func() (ids []int) {
		for _, r := range *asked {
			if e, ok := r.(proto.Touch); ok {
				ids = append(ids, e.ID)
			}
		}
		return ids
	}
	g.pressTab()
	if ids := touches(); len(ids) != 1 || ids[0] != 72 {
		t.Fatalf("the key asks for %v, want 72", ids)
	}
	if _, use := g.weaponUses(); use != nil {
		t.Error("the same hand can be taken twice")
	}
}

// The server accepts a friend whose body overlaps the edge of the hand's
// circle, so their game must offer the key there too.
func TestStormRodSkillOffersAHandAtTheBodyEdge(t *testing.T) {
	g, _, look := stormGame(t, "take-my-hand")
	now := g.sclock.server(g.now())
	hand := proto.Spot{ID: 73, Who: me + 1, Family: progress.StormRod, Skill: stormBlink, Twist: look, At: g.player.Pos, Radius: 2, From: now, Until: now + 3}
	hand.At[0] += hand.Radius + physics.HalfWidth/2
	g.hear([]proto.Event{hand})
	if word, use := g.weaponUses(); word != "Take my hand!" || use == nil {
		t.Errorf("an overlapping hand offers %q, %v", word, use != nil)
	}
}

// Who took a hand is moved by their own game, and nobody else is.
func TestATakenHandMovesTheFriend(t *testing.T) {
	g, _, look := stormGame(t, "take-my-hand")
	now := g.sclock.server(g.now())
	e := proto.Spot{ID: 5, Who: 2, Family: progress.StormRod, Skill: stormBlink, Twist: look, At: g.player.Pos, Radius: 0.6, Follow: me + 1, Inner: 8, From: now, Until: now + 0.35}
	g.hear([]proto.Event{e})
	if g.stepping.On() {
		t.Fatal("another friend's hand moves the player")
	}
	e.ID, e.Follow, e.Inner = 6, me, math.Inf(1)
	g.hear([]proto.Event{e})
	if g.stepping.On() {
		t.Fatal("a hand with no end moves the player")
	}
	e.ID, e.Inner = 7, 8
	g.hear([]proto.Event{e})
	if !g.stepping.On() {
		t.Fatal("the player is not moved")
	}
}

// The rod is out of its keeper's hands while it stands in the ground, and
// back in them after.
func TestAPlantedRodIsNotInTheHand(t *testing.T) {
	g, _, look := stormGame(t, "windy-day")
	now := g.sclock.server(g.now())
	in := physics.Input{}
	if g.weaponMoves(in); rodPlanted[&g.anim] {
		t.Fatal("planted with no vane")
	}
	g.hear([]proto.Event{proto.Spot{ID: 8, Who: me, Family: progress.StormRod, Skill: stormVane, Twist: look, At: g.player.Pos, Radius: 5, From: now, Until: now + 6}})
	if g.weaponMoves(in); !rodPlanted[&g.anim] {
		t.Error("it is in the hand while it stands there")
	}
	if m, ok := carried(progress.StormRod, 1, &g.anim); !ok || m.main != nil {
		t.Error("the rod is drawn twice")
	}
	g.spots = nil
	if g.weaponMoves(in); rodPlanted[&g.anim] {
		t.Error("it never comes back")
	}
}

// Lightning is never dark in the middle, only ever fades after its one dip,
// and with reduced motion does not dip at all: nothing flashes.
func TestLightningDoesNotFlash(t *testing.T) {
	for _, still := range []bool{false, true} {
		rises, was := 0, 1.0
		for age := 0.0; age < 0.4; age += 0.005 {
			lit := stormLit(age, still)
			if age < 0.2 && lit < 0.5 {
				t.Errorf("still %v: dark at %.3f s", still, age)
			}
			if lit > was+1e-9 {
				rises++
			}
			was = lit
		}
		if want := map[bool]int{false: 1, true: 0}[still]; rises != want || was != 0 {
			t.Errorf("still %v: it brightens %d times and ends at %v", still, rises, was)
		}
	}
}

// Lightning starts and ends where the hits are.
func TestAZigzagMeetsBothEnds(t *testing.T) {
	a, b := [3]float64{1, 2, 3}, [3]float64{6, 3, -2}
	for _, to := range [][3]float64{b, a, up(a, 2)} {
		p := zigzag(a, to, 0.5, 0.3, 7)
		if len(p) < 4 || p[0] != a || p[len(p)-1] != to {
			t.Errorf("%v to %v: %v", a, to, p)
		}
		for _, q := range p {
			if !finite(q[0], q[1], q[2]) {
				t.Errorf("a kink at %v", q)
			}
		}
	}
}

// Every skill, Twist and the mastery can be staged for a picture.
func TestTheStormRodIsStaged(t *testing.T) {
	w := combat.Of(progress.StormRod)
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
		g, _, _ := stormGame(t, "windy-day")
		g.progress.Character.Weapons[progress.StormRod].Twists = progress.Twists{}
		showSkillFX(g, name)
		if name == "twist-forgot-something" {
			if len(g.parts.laid) != 1 {
				t.Errorf("%s leaves %d stars", name, len(g.parts.laid))
			}
			continue
		}
		if len(g.spots) == 0 {
			t.Errorf("%s shows nothing", name)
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
