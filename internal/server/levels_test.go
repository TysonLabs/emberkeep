package server

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// Levels give power (#367 part 1): a level 10 keeper with a level 10
// weapon does 1.63 times the harm with every blow of every family, a hit,
// a shot and a spot alike.
func TestLevelsMakeEveryBlowHarder(t *testing.T) {
	t.Parallel()
	times := progress.Built().Harm(maxed(), 0)
	more := func(h int) int { return int(math.Round(float64(h) * times)) }
	bow, staff, censer := combat.Of(progress.Bow), combat.Of(progress.FireStaff), combat.Of(progress.EmberCenser)
	slam := combat.SwordAndShield.Skills[0]
	for _, c := range []struct {
		name       string
		f          progress.Type
		skill      int
		spot       bool
		wait       float64
		was, want  int // the harm at level 1 and at level 10
		drawn, hit bool
	}{
		{name: "Shield Slam", f: progress.SwordShield, skill: 1, wait: slam.Act.HitTime(), was: slam.Harm, want: more(slam.Harm)},
		{name: "Quick Shot", f: progress.Bow, wait: 2, was: fullDrawn(bow.Basic.Harm), want: fullDrawn(more(bow.Basic.Harm)), drawn: true},
		{name: "Rain of Arrows", f: progress.Bow, skill: 1, spot: true, wait: 4, was: 4 * bow.Skills[0].Harm, want: 4 * more(bow.Skills[0].Harm)},
		{name: "Lantern Bolt", f: progress.FireStaff, wait: 2, was: staff.Basic.Harm, want: more(staff.Basic.Harm)},
		{name: "Burning Ground", f: progress.FireStaff, skill: 1, spot: true, wait: 6, was: 8 * staff.Skills[0].Harm, want: 8 * more(staff.Skills[0].Harm)},
		{name: "Hearth-Mend", f: progress.EmberCenser, wait: 2, was: censer.Basic.Harm, want: more(censer.Basic.Harm)},
	} {
		for _, top := range []bool{false, true} {
			s, ann, _, dummy := armed(t, c.f, 4, 0)
			if top {
				s.at(ann.who).char = maxedIn(c.f)
				s.at(ann.who).char.Loadout[c.f] = [progress.BarSlots]uint8{1} // Rain of Arrows is not on the Bow's own bar at this level
			}
			r := proto.Strike{Skill: c.skill, Yaw: 0}
			if c.spot {
				r.Point = dummy.pos
			}
			if c.drawn {
				r.Draw = fullDraw
			}
			s.Handle(ann.who, r)
			pass(s, c.wait)
			want := c.was
			if top {
				want = c.want
			}
			if got := dummy.most - dummy.health; got != want {
				t.Errorf("%s at level 10 %v: took %d, want %d", c.name, top, got, want)
			}
		}
	}
}

// maxed gives a keeper at level 10 with every weapon at level 10.
func maxed() progress.Character {
	c := progress.New()
	c.Level = progress.MaxLevel
	for f := range c.Weapons {
		c.Weapons[f].Level = progress.MaxLevel
	}
	return c
}

// maxedIn gives maxed with a family in hand.
func maxedIn(f progress.Type) progress.Character {
	c := maxed()
	c.Hand = f
	return c
}

// A keeper level gained gives more health at once (#367 part 1): outside
// a run the keeper is whole at the new most, in a Sparring run the health
// is added to what they have, and the most is kept on joining again.
func TestAKeeperLevelGivesHealth(t *testing.T) {
	t.Parallel()
	per := progress.Built().Power.KeeperHealth
	s := newServer(t, 1)
	ann := join(t, s, "Ann")
	ann.hear()
	p := s.at(ann.who)
	p.health = 40 // whatever it was, outside a run a level makes them whole
	s.gained(p, p.char.Gain(s.tuning(), s.tuning().KeeperXP[0]), xpFrom{})
	if p.char.Level != 2 || p.most() != playerMost+per || p.health != p.most() {
		t.Fatalf("level %d: health %d / %d, want %d / %d", p.char.Level, p.health, p.most(), playerMost+per, playerMost+per)
	}
	if v := lastVitals(t, s, ann.who); v.Most != playerMost+per || v.Health != playerMost+per {
		t.Errorf("told %+v", v)
	}
	// On joining again the level's health is there from the start.
	s.Leave(ann.who)
	loaded := saveAndLoad(t, s)
	var told []proto.Vitals
	for _, e := range joinEvents(t, loaded, "Ann") {
		if v, ok := e.(proto.Vitals); ok {
			told = append(told, v)
		}
	}
	if len(told) != 1 || told[0].Most != playerMost+per || told[0].Health != playerMost+per {
		t.Errorf("joining again told %+v, want %d", told, playerMost+per)
	}
}

func TestAKeeperLevelInARunAddsTheHealth(t *testing.T) {
	t.Parallel()
	per := progress.Built().Power.KeeperHealth
	s, who := sparGrounds(t, 2)
	ann, bob := who[0], who[1]
	s.Handle(ann, proto.Spar{Act: proto.SparStart})
	if s.spar == nil {
		t.Fatal("no run")
	}
	s.Events(ann)
	s.Events(bob)
	p := s.at(ann)
	p.health = 30
	s.gained(p, p.char.Gain(s.tuning(), s.tuning().KeeperXP[0]), xpFrom{})
	if p.most() != playerMost+per || p.health != 30+per {
		t.Fatalf("in a run: health %d / %d, want %d / %d", p.health, p.most(), 30+per, playerMost+per)
	}
	if v := lastVitals(t, s, bob); v.Who != ann || v.Health != 30+per || v.Most != playerMost+per {
		t.Errorf("Bob was told %+v", v)
	}
	// A keeper who is down stays down: the level waits for them to get up.
	q := s.at(bob)
	q.down, q.health = true, 0
	s.gained(q, q.char.Gain(s.tuning(), s.tuning().KeeperXP[0]), xpFrom{})
	if q.health != 0 || q.most() != playerMost+per {
		t.Errorf("a downed keeper: health %d / %d", q.health, q.most())
	}
	// A gain with no keeper level gives no health.
	most := p.most()
	s.gained(p, p.char.Gain(s.tuning(), 1), xpFrom{})
	if p.most() != most {
		t.Errorf("a gain without a keeper level changed the most health: %d, was %d", p.most(), most)
	}
}

// lastVitals gives the last Vitals a player was told.
func lastVitals(t *testing.T, s *Server, who int) proto.Vitals {
	t.Helper()
	var got []proto.Vitals
	for _, e := range s.Events(who) {
		if v, ok := e.(proto.Vitals); ok {
			got = append(got, v)
		}
	}
	if len(got) == 0 {
		t.Fatal("no Vitals was told")
	}
	return got[len(got)-1]
}

// Enemy levels (#367 part 2): a keeper whose keeper level is below a
// creature's does 15% less harm for each level between them, never less
// than 25%, whatever the blow; at or above it, full harm.
func TestAKeeperBelowAnEnemyDoesLessHarm(t *testing.T) {
	t.Parallel()
	slam := combat.SwordAndShield.Skills[0]
	for _, c := range []struct {
		keeper, enemy int
		share         float64
	}{{1, 0, 1}, {3, 3, 1}, {1, 3, 0.7}, {1, 10, 0.25}, {9, 10, 0.85}} {
		s, ann, _, dummy := armed(t, progress.SwordShield, 2, 0)
		s.at(ann.who).char.Level = c.keeper
		dummy.level = c.enemy
		harm := progress.Built().Harm(s.at(ann.who).char, progress.SwordShield)
		s.Handle(ann.who, proto.Strike{Skill: 1, Yaw: 0})
		pass(s, slam.Act.HitTime()+0.05)
		levelled := int(math.Round(float64(slam.Harm) * harm))
		want := int(math.Round(float64(levelled) * c.share))
		if got := dummy.most - dummy.health; got != want {
			t.Errorf("keeper level %d against level %d: took %d, want %d", c.keeper, c.enemy, got, want)
		}
	}
	// A shot's harm goes through the same rule where it lands.
	s, ann, _, dummy := armed(t, progress.FireStaff, 4, 0)
	dummy.level = 3
	s.Handle(ann.who, proto.Strike{Skill: 0, Yaw: 0})
	pass(s, 2)
	bolt := combat.Of(progress.FireStaff).Basic.Harm
	if got, want := dummy.most-dummy.health, int(math.Round(float64(bolt)*0.7)); got != want {
		t.Errorf("a bolt at level 1 against level 3 took %d, want %d", got, want)
	}
}

// Every dungeon foe and the end boss come out with their level from the
// file, and the games are told it (#367 part 2); Sparring creatures are
// level 1.
func TestEnemiesHaveTheirLevels(t *testing.T) {
	t.Parallel()
	s := newServer(t, 2)
	ann := join(t, s, "Ann")
	r := goDungeon(t, s, ann.who, "root_cellar")
	pass(s, dungeonBanner+sparCue+0.1)
	if len(r.foes) == 0 {
		t.Fatal("no foes came out")
	}
	for _, f := range r.foes {
		if f.level != 1 || f.said().Level != 1 {
			t.Errorf("a %d in the cellar's first room is level %d, told %d", f.kind, f.level, f.said().Level)
		}
	}
	s, _, r = arenaServer(t)
	boss := r.delve.boss.t
	if boss.level != 10 || boss.said().Level != 10 {
		t.Errorf("the end boss is level %d, told %d", boss.level, boss.said().Level)
	}
	for _, sd := range r.delve.boss.seedlings {
		if sd.level != s.endOf().FoeLevel {
			t.Errorf("a seedling is level %d, want the end's %d", sd.level, s.endOf().FoeLevel)
		}
	}
	sp, who := sparGrounds(t, 1)
	sp.Handle(who[0], proto.Spar{Act: proto.SparStart})
	pass(sp, sparBanner+0.1)
	if sp.spar == nil || len(sp.spar.foes) == 0 {
		t.Fatal("no Sparring wave")
	}
	for _, f := range sp.spar.foes {
		if f.level != sparLevel {
			t.Errorf("a Sparring creature is level %d", f.level)
		}
	}
}
