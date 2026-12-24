package server

import (
	"math"
	"regexp"
	"testing"

	"github.com/TysonLabs/emberkeep/data"
	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// fullDraw is a full draw of the Bow's arrow, in ms (#341): its whole
// harm at its whole speed.
var fullDraw = int(combat.Of(progress.Bow).Basic.Draw.Full * 1000)

// atLevel gives a harm at a weapon level, for a level 1 keeper (#367).
func atLevel(harm, level int) int {
	return int(math.Round(float64(harm) * (1 + progress.Built().Power.WeaponHarm*float64(level-1))))
}

// fullDrawn gives an arrow's harm after a full draw's bonus (#366).
func fullDrawn(harm int) int {
	return int(math.Round(float64(harm) * combat.Of(progress.Bow).Basic.Draw.FullBonus))
}

// masterInRun starts a Sparring run with one keeper holding a family's
// weapon at level 10, with picks, in the fight, beside the first creature.
func masterInRun(t *testing.T, f progress.Type, tw progress.Twists) (s *Server, ann int, foe *thing) {
	t.Helper()
	s, who := sparGrounds(t, 1)
	ann = who[0]
	p := s.players[ann-1]
	p.char.Hand = f
	p.char.Weapons[f].Level = progress.MaxLevel
	p.char.Weapons[f].Twists = tw
	s.Handle(ann, proto.Spar{Act: proto.SparStart})
	for i := 0; s.spar.phase != proto.SparFight && i < 5; i++ {
		passTo(s, s.spar.until+0.01) // the banner, then the spawn cue
	}
	foe = s.spar.foes[0]
	foe.health = 1000 // one blow must not beat it
	s.Handle(ann, proto.Moved{Pos: [3]float64{foe.pos[0] - 2, foe.pos[1], foe.pos[2]}, Yaw: 0})
	return s, ann, foe
}

// picked gives a set of picks with one Twist.
func picked(at, choice int) (tw progress.Twists) {
	tw.Picks[at] = uint8(choice)
	return tw
}

// A Twist changes a real skill (#477): Fan of Five looses five arrows where
// Triple Shot looses three, a friend is told of each with the Twist it is
// drawn with, and it lasts through a restart. A pick above the weapon's
// level counts for nothing.
func TestATwistChangesARealSkill(t *testing.T) {
	t.Parallel()
	const triple = 3 // its place in the weapon
	loose := func(s *Server, ann, bob int) []proto.Shot {
		s.Handle(ann, proto.Stance{Fighting: true})
		s.Events(bob)
		s.Handle(ann, proto.Strike{Skill: triple, Yaw: math.Pi})
		pass(s, combat.Of(progress.Bow).Pick(triple).Act.HitTime()+0.05)
		return events[proto.Shot](s, bob)
	}
	s, ann, bob, _ := armed(t, progress.Bow, 6, 0)
	w := &s.at(ann.who).char.Weapons[progress.Bow]
	w.Level = 7
	if got := loose(s, ann.who, bob.who); len(got) != 3 || got[0].Twist != 0 {
		t.Fatalf("Triple Shot told Bob of %d shots: %+v", len(got), got)
	}
	s.Handle(ann.who, proto.PickTwist{Type: progress.Bow, At: 2, Choice: 2})
	if got := lastProgress(t, s, ann.who); got.Character.Weapons[progress.Bow].Twists.Picks[2] != 2 || !s.Changed() {
		t.Fatalf("the pick was told as %+v, saved %v", got.Character.Weapons[progress.Bow].Twists, s.Changed())
	}
	want := proto.TwistLook(2, 2)
	if got := loose(s, ann.who, bob.who); len(got) != 5 || got[0].Twist != want {
		t.Fatalf("Fan of Five told Bob of %d shots: %+v", len(got), got)
	}

	s = saveAndLoad(t, s)
	who, err := s.Join(hello("Ann"))
	if err != nil {
		t.Fatal(err)
	}
	friend, err := s.Join(hello("Bob"))
	if err != nil {
		t.Fatal(err)
	}
	seen := events[proto.Outfit](s, friend)
	if len(seen) != 1 || seen[0].Who != who || seen[0].Twists != picked(2, 2) {
		t.Errorf("after a restart Bob is told %+v", seen)
	}
	if got := loose(s, who, friend); len(got) != 5 {
		t.Errorf("after a restart Ann looses %d arrows, want 5", len(got))
	}

	s.at(who).char.Weapons[progress.Bow].Level = 6
	if got := loose(s, who, friend); len(got) != 3 {
		t.Errorf("at level 6 she looses %d arrows, want 3", len(got))
	}
}

// Come Here pulls a creature in; Shield Bang itself leaves it where it is.
func TestComeHerePullsCreaturesIn(t *testing.T) {
	t.Parallel()
	bang := combat.SwordAndShield.Pick(3)
	for _, tw := range []progress.Twists{{}, picked(2, 1)} {
		s, ann, foe := masterInRun(t, progress.SwordShield, tw)
		foe.brain.speed, foe.brain.ready = 1e-9, s.now+60 // it does not walk or attack
		p := s.players[ann-1]
		s.Handle(ann, proto.Moved{Pos: [3]float64{foe.pos[0] - 5, foe.pos[1], foe.pos[2]}, Yaw: 0})
		before := flat(foe.pos, p.pos)
		s.Handle(ann, proto.Strike{Skill: 3, Yaw: 0})
		pass(s, bang.Act.HitTime()+0.01)
		came := before - flat(foe.pos, p.pos)
		if pulled := tw != (progress.Twists{}); pulled && came < 1 || !pulled && math.Abs(came) > 0.1 {
			t.Errorf("%+v: from %.1f blocks away it came %.2f nearer", tw, before, came)
		}
	}
}

// The first pick of a place is made anywhere outside a fight; another in
// its place only beside a hearth, for free. One that is not built, not
// open or not there is refused, and changes nothing.
func TestATwistIsChangedAtAHearth(t *testing.T) {
	t.Parallel()
	s := newServer(t, 1)
	s.weapons = unbuilt(t, `"change": {"move": {"trap": {"pin_s": 1.5, "radius_blocks": 1, "seconds": 8}}}`) // Parting Gift
	ann := join(t, s, "Ann")
	ann.hear()
	near := atHearth(s, ann.who)
	far := near
	far[0] += 3 * HearthReach
	p := s.at(ann.who)
	p.char.Weapons[progress.Bow].Level = 5
	stand := func(at [3]float64) { s.Handle(ann.who, proto.Moved{Pos: at}) }
	pick := func(at, choice int) int {
		s.Snapshot() // clears what is to be saved
		was := p.char
		s.Handle(ann.who, proto.PickTwist{Type: progress.Bow, At: at, Choice: choice})
		got := lastProgress(t, s, ann.who).Character // told either way
		if got != p.char || s.Changed() != (p.char != was) {
			t.Errorf("pick %d of place %d: told %+v, saved %v", choice, at, got.Weapons[progress.Bow], s.Changed())
		}
		if at < 0 || at >= progress.Perks {
			return 0
		}
		return int(p.char.Weapons[progress.Bow].Twists.Picks[at])
	}
	stand(far)
	for _, c := range []struct {
		say              string
		from             [3]float64
		at, choice, want int
	}{
		{"above her level", far, 2, 1, 0},
		{"one not built", far, 1, 1, 0},
		{"no such choice", far, 0, 3, 0},
		{"no such place", far, 9, 1, 0},
		{"her first, far from home", far, 0, 1, 1},
		{"a change, far from home", far, 0, 2, 1},
		{"a change, at her hearth", near, 0, 2, 2},
		{"the same again", near, 0, 2, 2},
		{"back again, still free", near, 0, 1, 1},
	} {
		stand(c.from)
		if got := pick(c.at, c.choice); got != c.want {
			t.Errorf("%s: picked %d, want %d", c.say, got, c.want)
		}
	}
	// The Hearthyard's hearth does as well as her own.
	if x, y, z, ok := s.land.KeepHearth(); !ok {
		t.Error("the Hearthyard has no hearth")
	} else {
		p.pos = [3]float64{float64(x) + 4, float64(y), float64(z)}
		if got := pick(0, 2); got != 2 {
			t.Error("a Twist was not changed in the Hearthyard")
		}
	}
	// Away from the land there is none.
	toGrounds(s, ann.who, ringSpot(0))
	s.Events(ann.who)
	if got := pick(0, 1); got != 2 {
		t.Error("a Twist was changed in the training grounds")
	}
	if got := pick(1, 2); got != 2 {
		t.Error("a first Twist was refused in the training grounds")
	}
}

// Not in a fight: during a blow, in a Sparring run or in a dungeon.
func TestATwistIsNotPickedInAFight(t *testing.T) {
	t.Parallel()
	s, who := sparGrounds(t, 1)
	p := s.at(who[0])
	p.char.Weapons[progress.SwordShield].Level = progress.MaxLevel
	pick := proto.PickTwist{Type: progress.SwordShield, At: 1, Choice: 2}
	none := func(where string, s *Server, who int) {
		t.Helper()
		s.Handle(who, pick)
		if got := s.at(who).char.Weapons[progress.SwordShield].Twists; got != (progress.Twists{}) {
			t.Errorf("%s she picked %+v", where, got)
		}
	}
	s.Handle(who[0], proto.Stance{Fighting: true})
	s.Handle(who[0], proto.Strike{Skill: 1, Yaw: 0})
	if len(p.blows) != 1 {
		t.Fatal("no blow")
	}
	none("during a blow", s, who[0])
	pass(s, combat.SwordAndShield.Pick(1).Act.HitTime()+0.05)
	s.Handle(who[0], proto.Spar{Act: proto.SparStart})
	none("in a Sparring run", s, who[0])

	d := newServer(t, 1)
	bo := join(t, d, "Bo")
	bo.hear()
	d.at(bo.who).char.Weapons[progress.SwordShield].Level = progress.MaxLevel
	goDungeon(t, d, bo.who, "root_cellar")
	none("in a dungeon", d, bo.who)
}

// The old perks do nothing any more: a keeper who has them hits as one who
// has none, and their old requests are answered and keep nothing. Each
// still leaves a free pick, whatever the weapon's level.
func TestOldPerksOnlyLeaveFreePicks(t *testing.T) {
	t.Parallel()
	slam := combat.SwordAndShield.Pick(1)
	s, ann, _, dummy := armed(t, progress.SwordShield, 2, 0)
	w := &s.at(ann.who).char.Weapons[progress.SwordShield]
	w.Level, w.Perks, w.Mastery = 2, [progress.Perks]uint8{1, 2, 1, 2}, 1
	s.Handle(ann.who, proto.Strike{Skill: 1, Yaw: 0})
	pass(s, slam.Act.HitTime()+0.05)
	if got, want := dummy.most-dummy.health, atLevel(slam.Harm, 2); got != want {
		t.Errorf("the slam took %d, want %d", got, want)
	}
	old := *w
	s.Snapshot()
	s.Events(ann.who)
	for _, r := range []proto.Request{proto.PickPerk{Family: progress.SwordShield, At: 0, Choice: 2}, proto.PickMastery{Family: progress.SwordShield, Choice: 1}} {
		s.Handle(ann.who, r)
		if got := lastProgress(t, s, ann.who); got.Character.Weapons[progress.SwordShield] != old || s.Changed() {
			t.Errorf("%T changed %+v", r, got.Character.Weapons[progress.SwordShield])
		}
	}
	s.Handle(ann.who, proto.PickTwist{Type: progress.SwordShield, At: 3, Choice: 2})
	if w.Twists != picked(3, 2) || w.Perks != old.Perks {
		t.Errorf("the free pick at level 2: %+v", *w)
	}
}

// unbuilt gives the game's weapons without one Twist's change, as a Twist
// that is not built yet is written.
func unbuilt(t *testing.T, change string) map[progress.Type]*combat.Weapon {
	t.Helper()
	cut := regexp.MustCompile(`,\s*` + regexp.QuoteMeta(change))
	out := map[progress.Type]*combat.Weapon{}
	n := 0
	for _, f := range progress.AllBuilt() {
		name := combat.WeaponFile(f)
		b, err := data.Weapons.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		n += len(cut.FindAll(b, -1))
		if out[f], err = combat.ReadWeapon(name, cut.ReplaceAll(b, nil)); err != nil {
			t.Fatal(err)
		}
	}
	if n != 1 {
		t.Fatalf("%s is there %d times", change, n)
	}
	return out
}
