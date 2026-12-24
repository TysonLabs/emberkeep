package main

import (
	"os"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/cmd/internal/figure"
	"github.com/TysonLabs/emberkeep/cmd/internal/impact"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

func TestTheWeaponTipIsCurrentBeforeAbilityEffectsAreTracked(t *testing.T) {
	b, err := os.ReadFile("main.go")
	if err != nil {
		t.Fatal(err)
	}
	src := string(b)
	tip := strings.Index(src, "g.followTrails(float64(rl.GetFrameTime()), sc.arms, who)")
	track := strings.Index(src, "sc.volley = g.volleyNow(")
	if tip < 0 || track < 0 || tip > track {
		t.Fatal("the frame tracks gathers before updating the weapon tip they follow")
	}
}

// The game tells the effects whose each spot is and its weapon's level:
// the player's own from their character, another's not known. A friend's
// fill is faint, but not their mending near the player (#479).
func TestTheGameTellsWhoseEachEffectIs(t *testing.T) {
	g := fighter()
	g.wall = func() float64 { return 100 }
	g.progress.Character.Weapons[progress.EmberCenser].Level = 7
	now := g.sclock.server(g.now())
	far := g.player.Pos
	far[0] += 30
	spot := func(id, who int, at [3]float64, heal bool) {
		g.learnSpot(proto.Spot{ID: id, Who: who, Family: progress.EmberCenser, Skill: 1, At: at, Radius: 3, From: now, Until: now + 5, Heal: heal})
	}
	spot(1, me, g.player.Pos, true)
	spot(2, me+1, g.player.Pos, true)
	spot(3, me+1, far, true)
	spot(4, me+1, g.player.Pos, false)
	want := map[int]struct {
		friend, faint bool
		level         int
	}{1: {false, false, 7}, 2: {true, false, 0}, 3: {true, true, 0}, 4: {true, true, 0}}
	seen := 0
	for _, s := range g.volleyAt(now + 0.1).spots {
		if w, ok := want[s.id]; ok {
			seen++
			if s.friend != w.friend || s.faint != w.faint || s.level != w.level {
				t.Errorf("spot %d: friend %v, faint %v, level %d; want %+v", s.id, s.friend, s.faint, s.level, w)
			}
		}
	}
	if seen != len(want) {
		t.Errorf("%d spots of %d", seen, len(want))
	}
}

// Another keeper's skill gathers from its start, and a blow given up
// takes its gather away. A basic attack gathers nothing.
func TestAFriendsSkillGathersUntilItIsGivenUp(t *testing.T) {
	g := fighter()
	g.wall = func() float64 { return 100 }
	who := me + 1
	g.others = map[int]*other{who: {}}
	place, s := skillNamed(progress.FireStaff, "fire_ring")
	gathers := func() (n int) {
		for _, l := range g.volleyAt(g.sclock.server(g.now()) + 0.05).spots {
			if l.ability == "gather_fire_staff" && l.friend && l.timed && l.hitAt == s.Act.HitTime() {
				n++
			}
		}
		return n
	}
	g.hear([]proto.Event{proto.Blow{Who: who, Family: progress.FireStaff, Seed: 1}})
	if n := gathers(); n != 0 {
		t.Errorf("a basic attack gathers %d times", n)
	}
	g.hear([]proto.Event{proto.Blow{Who: who, Family: progress.FireStaff, Skill: place, Seed: 2}})
	if n := gathers(); n != 1 {
		t.Fatalf("%d gathers, want 1", n)
	}
	g.tipAt(who, [3]float64{3, 4, 5}, true) // as drawn
	for i := range 12 {
		g.trackAbilities(g.volleyAt(g.sclock.server(g.now()) + float64(i)/60))
		g.thrown.Pass(1.0 / 60)
	}
	near := 0
	for _, m := range g.thrown.Motes() {
		if dist(m.Pos, [3]float64{3, 4, 5}) < 0.5 {
			near++
		}
	}
	if near == 0 {
		t.Error("the gather is not at the staff's tip")
	}
	g.hear([]proto.Event{proto.BlowCancelled{Who: who, Seed: 2}})
	if n := gathers(); n != 0 {
		t.Error("a blow given up still gathers")
	}
}

// Four casters show every one's effect with room to spare, on Low.
func TestFourCastersKeepUnderTheCapsOnLow(t *testing.T) {
	was := impact.CurrentQuality()
	t.Cleanup(func() { impact.SetQuality(was) })
	impact.SetQuality(impact.Low)
	g := fighter()
	at := 100.0
	g.wall = func() float64 { return at }
	for _, c := range casts {
		for _, id := range c.skills {
			if _, s := skillNamed(c.family, id); s == nil {
				t.Errorf("%s has no %s", c.family.ID(), id)
			}
		}
	}
	last, most := 0.0, 0
	const dt = 1.0 / 60
	for flown := 0.0; flown < 8; flown += dt {
		at = 100 + flown
		last = castersAt(g, 4, flown, last)
		g.trackAbilities(g.volleyAt(g.sclock.server(g.now())))
		g.thrown.Pass(dt)
		n, _ := g.thrown.AbilityMotes()
		most = max(most, n)
	}
	if _, room := g.thrown.AbilityMotes(); most == 0 || most >= room {
		t.Errorf("at most %d motes of %d", most, room)
	}
	if len(g.others) != 3 {
		t.Errorf("%d friends, want 3", len(g.others))
	}
}

// A bow has no tip in the right hand: its gather is where the string is
// held, in third person and in first.
func TestABowGathersWhereItsStringIsHeld(t *testing.T) {
	was, had := models, starters
	models, starters = figure.Shapes(), figure.StarterItems(false)
	t.Cleanup(func() { models, starters = was, had })
	g := fighter()
	g.mode = fighting
	g.wield(progress.Bow)
	arms, body := g.viewmodel(g.cam), g.ownBody()
	if arms == nil {
		t.Fatal("no arms in first person")
	}
	g.followTrails(1.0/60, nil, body)
	want, ok := body.BowNock()
	if got, kept := g.tips[me]; !ok || !kept || got != want {
		t.Errorf("third person: the tip is %v (%v), want the nock %v (%v)", got, kept, want, ok)
	}
	g.followTrails(1.0/60, arms, nil)
	want, ok = arms.BowNock()
	if got, kept := g.tips[me]; !ok || !kept || got != want {
		t.Errorf("first person: the tip is %v (%v), want the nock %v (%v)", got, kept, want, ok)
	}
}
