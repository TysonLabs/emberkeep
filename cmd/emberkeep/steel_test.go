package main

import (
	"math"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The Twists of the Sword & Shield and the Bow in the game (#481).

// steelGame gives a game with a weapon at its top level, a Twist picked and
// its skill on the bar, and what it tells the server and its clock.
func steelGame(t *testing.T, id string) (g *game, asked *[]proto.Request, clock *float64, place int) {
	t.Helper()
	f, pick, ok := steelFX("twist-" + id)
	if !ok {
		t.Fatalf("no Twist %s", id)
	}
	g, asked = comboGame(t)
	now := 100.0
	g.wall = func() float64 { return now }
	g.progress.Character = progress.New()
	c := &g.progress.Character
	c.Weapons[f].Level = progress.MaxLevel
	c.Weapons[f].Twists.Picks[pick.At] = uint8(pick.Choice)
	place = combat.Of(f).Choice(pick).Skill
	c.Loadout[f] = [progress.BarSlots]uint8{uint8(place)}
	g.wield(f)
	return g, asked, &now, place
}

func rollsTold(asked []proto.Request) (n int) {
	for _, r := range asked {
		if _, ok := r.(proto.Roll); ok {
			n++
		}
	}
	return n
}

// A Spinning Top turns three times, walks at full speed, shows a circle for
// each turn that stays with its keeper, and a roll stops what is left and
// tells the server, with no wait given back.
func TestASpinningTopTurnsAndWalks(t *testing.T) {
	g, asked, clock, place := steelGame(t, "spinning-top")
	sk := g.fight.Weapon().Pick(place)
	g.tryAim(place)
	// Its three circles, and its gather (#479).
	if len(g.blowSpots) != 4 || g.blowSpots[3].look.ability != "gather_sword_shield" || g.attackShare() != 0 {
		t.Fatalf("%d circles, walk share %v", len(g.blowSpots), g.attackShare())
	}
	hit, turns, was := sk.Act.HitTime(), 0, 0.0
	length := 0.0
	for ; length < 3; length += 1.0 / 60 {
		*clock += 1.0 / 60
		g.animate(1.0 / 60)
		act, _, _, since := g.anim.Acting()
		if act == nil {
			break
		}
		if since < was {
			turns++
			if since < hit-1e-6 {
				t.Fatalf("a turn went back before the hit: %v", since)
			}
		}
		was = since
	}
	if want := sk.Act.Length() + 2*sk.TurnEvery(); turns != 2 || math.Abs(length-want) > 0.05 {
		t.Errorf("%d more turns in %.2f s, want 2 in %.2f", turns, length, want)
	}
	if g.turns.s != nil {
		t.Error("the turns go on after the clip")
	}

	g, asked, clock, place = steelGame(t, "spinning-top")
	g.tryAim(place)
	for range int((hit + 0.1) * 60) {
		*clock += 1.0 / 60
		g.animate(1.0 / 60)
	}
	g.player.Pos[0] += 2
	if s := g.volleyAt(g.sclock.server(*clock)).spots; len(s) == 0 || s[0].at != g.player.Pos {
		t.Errorf("the circle is not with its keeper: %+v", s)
	}
	*asked = nil
	g.rollCancels()
	if rollsTold(*asked) != 1 || len(g.blowSpots) != 0 {
		t.Errorf("a roll told %d Rolls and left %d circles", rollsTold(*asked), len(g.blowSpots))
	}
	if left, _ := g.fight.Waiting(place); left <= 0 {
		t.Error("the roll gave the wait back after a turn hit")
	}
}

// After an Eagle Hop one arrow needs no draw.
func TestAnEagleHopReadiesOneArrow(t *testing.T) {
	g, asked, clock, place := steelGame(t, "eagle-hop")
	g.tryAim(place)
	var wings int
	for _, s := range g.blowSpots {
		if s.look.look == "eagle_hop" && !s.look.fxOnly {
			wings++
		}
	}
	if wings != 1 {
		t.Errorf("%d pairs of wings", wings)
	}
	for range 90 {
		*clock += 1.0 / 60
		g.animate(1.0 / 60)
	}
	full := int(combat.Of(progress.Bow).Basic.Draw.Full * 1000)
	loose := func() int {
		*asked = nil
		g.click()
		g.drawWork(true, 1.0/60)
		g.drawWork(false, 1.0/60)
		for range 90 {
			*clock += 1.0 / 60
			g.animate(1.0 / 60)
		}
		s := strikes(*asked)
		if len(s) != 1 {
			t.Fatalf("%d arrows", len(s))
		}
		return s[0].Draw
	}
	if got := loose(); got < full {
		t.Errorf("the first arrow was drawn %d ms of %d", got, full)
	}
	if got := loose(); got > 100 {
		t.Errorf("the second was drawn %d ms", got)
	}
}

// Each look is its own weapon's: the same place and choice is another Twist
// on another weapon.
func TestATwistsLookIsItsOwnWeapons(t *testing.T) {
	of := func(f progress.Type, at, choice int) string {
		tw := progress.Twists{}
		tw.Picks[at] = uint8(choice)
		w := combat.Of(f).Twisted(tw)
		return skillTwist(w.Pick(w.Twists[at][0].Skill))
	}
	if got := of(progress.SwordShield, 1, 2); got != "boing" {
		t.Errorf("Boing is drawn as %q", got)
	}
	if got := of(progress.Bow, 1, 2); got != "eagle_hop" {
		t.Errorf("Eagle Hop is drawn as %q", got)
	}
	if got := skillTwist(combat.Of(progress.Bow).Pick(1)); got != "" {
		t.Errorf("a plain skill is drawn as %q", got)
	}
}

// A parcel shows, and no body meets it; a wall of The Whole Keep is met.
func TestAParcelIsNotSolid(t *testing.T) {
	g, _ := partGame()
	laid := func(id, what int) proto.Laid {
		return proto.Laid{ID: id, Who: me, What: what, Type: progress.Bow, Twist: proto.TwistLook(1, 1), Pos: g.player.Pos, Size: [3]float64{1, 1, 1}, From: 100, Until: 108}
	}
	g.hear([]proto.Event{laid(5, proto.LaidTrap)})
	if l := g.volleyAt(101).parts.laid; len(l) != 1 || l[0].what != proto.LaidTrap || len(g.solids()) != 0 {
		t.Errorf("a parcel: drawn %+v, %d solids", l, len(g.solids()))
	}
	g.hear([]proto.Event{proto.LaidGone{ID: 5}, laid(6, proto.LaidWall)})
	if len(g.volleyAt(101).parts.laid) != 1 || len(g.solids()) != 1 {
		t.Error("the parcel stayed, or a wall is not solid")
	}
}

// A shot that bounces shows a star where it turned, and flies on from there.
func TestARicochetLeavesAStar(t *testing.T) {
	g, _ := partGame()
	at := g.player.Pos
	g.hear([]proto.Event{
		proto.Shot{ID: 9, Who: me, Family: progress.Bow, Skill: 4, Twist: proto.TwistLook(3, 1), From: at, Dir: [3]float64{1, 0, 0}, Speed: 30, Range: 32, At: 99.9},
		proto.ShotTurned{ID: 9, How: proto.ShotBounces, Pos: [3]float64{at[0] + 3, at[1], at[2]}, Dir: [3]float64{-1, 0, 0}, Speed: 30, Range: 12, At: 100},
	})
	v := g.volleyAt(100.1)
	if len(v.parts.puffs) != 1 || !v.parts.puffs[0].star || len(v.shots) != 1 || !atSame(v.shots[0].at, at) || v.shots[0].look != "ricochet" {
		t.Errorf("puffs %+v, shots %+v", v.parts.puffs, v.shots)
	}
}

// An Umbrella is told by its keeper's own Twists, a friend's too.
func TestAFriendsUmbrellaIsAnUmbrella(t *testing.T) {
	g, _ := partGame()
	o := g.others[me+1]
	o.weapon, o.twists = progress.SwordShield, progress.Twists{Picks: [progress.Perks]uint8{0, 1}}
	g.hear([]proto.Event{proto.Guarded{Who: me + 1, From: 100, Until: 103}})
	for _, still := range []bool{false, true} {
		g.settings.ReducedMotion = still
		s := g.volleyAt(100.5).spots
		if len(s) != 1 || s[0].look != "umbrella" || s[0].still != still {
			t.Errorf("reduced motion %v: %+v", still, s)
		}
	}
}

// Holding a weapon finds what the Codex says of it and of its Twists, and
// the Codex names every one of them.
func TestTheCodexTellsOfTheTwists(t *testing.T) {
	g := fighter()
	g.wield(progress.Bow)
	for f, id := range map[progress.Type]string{progress.SwordShield: "twists_of_the_sword", progress.Bow: "twists_of_the_bow"} {
		e := codexBook.Entry(id)
		if e == nil {
			t.Fatalf("no entry %s", id)
		}
		if f == progress.Bow && !g.found[id] {
			t.Errorf("holding the %s does not find %s", f.ID(), id)
		}
		for at := range progress.TwistMastery + 1 {
			for _, c := range combat.Of(f).Choices(at) {
				if !strings.Contains(e.Body, c.Name) {
					t.Errorf("%s does not tell of %s", id, c.Name)
				}
			}
		}
	}
}
