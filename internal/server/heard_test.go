package server

import (
	"math"
	"slices"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/gear"
	"github.com/TysonLabs/emberkeep/internal/loot"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// The others hear a keeper jump, land and roll, and hold a skill's button;
// the keeper themself is told nothing back, and what is not one is not
// passed on.
func TestTheOthersHearAKeeperMove(t *testing.T) {
	t.Parallel()
	s, ann, bob, _ := fight(t)
	s.Handle(ann.who, proto.Motion{What: proto.MotionJump})
	s.Handle(ann.who, proto.Motion{What: proto.MotionLand, Force: 7})
	s.Handle(ann.who, proto.Roll{})
	s.Handle(ann.who, proto.Motion{What: proto.MotionRoll})
	s.Handle(ann.who, proto.Motion{What: -1})
	s.Handle(ann.who, proto.Motion{Force: math.NaN()})
	if got := events[proto.Motioned](s, ann.who); len(got) != 0 {
		t.Errorf("Ann was told of herself: %+v", got)
	}
	got := events[proto.Motioned](s, bob.who)
	if len(got) != 3 || got[0].What != proto.MotionJump || got[1].What != proto.MotionLand || got[1].Force != 1 || got[2].What != proto.MotionRoll ||
		got[2].Who != ann.who || got[2].Pos != s.at(ann.who).pos {
		t.Errorf("Bob was told %+v", got)
	}

	s.Handle(ann.who, proto.Hold{Skill: 0, On: true})
	s.Handle(ann.who, proto.Hold{Skill: 99, On: true})
	s.Handle(ann.who, proto.Hold{Skill: 0})
	holds := events[proto.Holding](s, bob.who)
	if len(holds) != 2 || !holds[0].On || holds[1].On || holds[0].Who != ann.who {
		t.Errorf("Bob was told %+v", holds)
	}
}

// A shot says what it ended on, a hurt what it came of.
func TestAShotSaysWhatItHit(t *testing.T) {
	t.Parallel()
	s, ann, bob, dummy := armed(t, progress.Bow, 6, 0)
	s.Handle(ann.who, proto.Strike{Skill: 0, Yaw: 0}) // a tap: a power shot goes on (#606)
	pass(s, 1)
	var ended []proto.ShotEnded
	var hurts []proto.Hurt
	for _, e := range s.Events(bob.who) {
		switch e := e.(type) {
		case proto.ShotEnded:
			ended = append(ended, e)
		case proto.Hurt:
			hurts = append(hurts, e)
		}
	}
	if len(ended) != 1 || ended[0].Hit != proto.HitThing || ended[0].Thing != dummy.id || ended[0].Block != world.Air {
		t.Errorf("it ended %+v", ended)
	}
	if len(hurts) != 1 || hurts[0].Cause != proto.CauseShot {
		t.Errorf("the hurts are %+v", hurts)
	}
	// A wall in the way, and the dummy behind it.
	at := s.at(ann.who).pos
	x, y, z := int(at[0])+4, int(at[1]), int(at[2])
	for dy := range 3 {
		for dz := -2; dz <= 2; dz++ {
			s.blocksOf(s.at(ann.who).in).Set(x, y+dy, z+dz, world.Planks)
		}
	}
	s.Handle(ann.who, proto.Strike{Skill: 0, Yaw: 0, Draw: 10000})
	pass(s, 1)
	if got := events[proto.ShotEnded](s, bob.who); len(got) != 1 || got[0].Hit != proto.HitBlock || got[0].Block != world.Planks || got[0].Thing != 0 {
		t.Errorf("at a wall it ended %+v", got)
	}
	// Turned away from both, it flies out its range.
	s.at(ann.who).pos[1] += 40
	s.Handle(ann.who, proto.Strike{Skill: 0, Yaw: math.Pi, Draw: 10000})
	pass(s, 3)
	if got := events[proto.ShotEnded](s, bob.who); len(got) != 1 || got[0].Hit != proto.HitNothing {
		t.Errorf("in the air it ended %+v", got)
	}
}

// The others hear what a keeper builds, once a Tick however many edits it
// was, and the chunks are still sent once.
func TestTheOthersHearAKeeperBuild(t *testing.T) {
	t.Parallel()
	s := newServer(t, 2)
	ann, bob := join(t, s, "Ann"), join(t, s, "Bob")
	ann.hear()
	at := own(s, ann.who)
	s.Handle(ann.who, proto.Place{Cell: at, Size: 1, Block: world.Brick})
	s.Handle(ann.who, proto.Place{Cell: [3]int{at[0] + 1, at[1], at[2]}, Size: 1, Block: world.Planks})
	s.Tick(0.05)
	got := events[proto.Built](s, bob.who)
	if len(got) != 1 || got[0].Who != ann.who || got[0].What != proto.BuiltPlace || got[0].Block != world.Planks || got[0].Count != 2 ||
		got[0].Pos != [3]float64{float64(at[0]) + 1.5, float64(at[1]) + 0.5, float64(at[2]) + 0.5} {
		t.Errorf("Bob was told %+v", got)
	}
	if got := events[proto.Built](s, ann.who); len(got) != 0 {
		t.Errorf("Ann was told of herself: %+v", got)
	}
	s.Handle(ann.who, proto.Break{Cell: at, Size: 1})
	s.Tick(0.05)
	if got := events[proto.Built](s, bob.who); len(got) != 1 || got[0].What != proto.BuiltBreak || got[0].Block != world.Brick {
		t.Errorf("Bob was told %+v", got)
	}
	s.Handle(ann.who, proto.Break{Cell: at, Size: 1}) // air
	s.Tick(0.05)
	if got := events[proto.Built](s, bob.who); len(got) != 0 {
		t.Errorf("nothing was built, and Bob was told %+v", got)
	}
}

// A Twist is picked at its weapon level and outside a fight, is saved, and
// the others are told of it and of a keepsake worn: as it changes, and as
// they first meet the keeper.
func TestTheOthersSeeTwistsAndKeepsakes(t *testing.T) {
	t.Parallel()
	s := newServer(t, 2)
	ann, bob := join(t, s, "Ann"), join(t, s, "Bob")
	p := s.at(ann.who)
	s.Handle(ann.who, proto.PickTwist{Type: progress.SwordShield, At: 1, Choice: 2})
	if got := lastProgress(t, s, ann.who); got.Character.Weapons[progress.SwordShield].Twists.Picks[1] != 0 {
		t.Error("a Twist was picked before its level")
	}
	p.char.Weapons[progress.SwordShield].Level = progress.MaxLevel
	s.Snapshot()
	s.Handle(ann.who, proto.PickTwist{Type: progress.SwordShield, At: 1, Choice: 2})
	if got := lastProgress(t, s, ann.who); got.Character.Weapons[progress.SwordShield].Twists.Picks[1] != 2 || !s.Changed() {
		t.Error("a Twist was not picked, or is not saved")
	}
	kit := p.kit
	kit.Pieces = append(slices.Clone(kit.Pieces), gear.Piece{ID: kit.Next, Slot: loot.Amulet, Line: gear.Support, Keepsake: "night_light"})
	kit.Worn[loot.Amulet] = kit.Next
	kit.Next++
	p.kit = kit
	s.Tick(0.05)
	s.Tick(0.05)
	want := proto.Outfit{Who: ann.who, Twists: progress.Twists{Picks: [progress.Perks]uint8{0, 2}}, Keepsakes: []string{"night_light"}}
	got := events[proto.Outfit](s, bob.who)
	if len(got) != 1 || !sameOutfit(got[0], want) || got[0].Who != ann.who {
		t.Errorf("Bob was told %+v", got)
	}
	s.Leave(bob.who)
	got = nil
	for _, e := range joinEvents(t, s, "Bob") {
		if o, ok := e.(proto.Outfit); ok {
			got = append(got, o)
		}
	}
	if len(got) != 1 || !sameOutfit(got[0], want) {
		t.Errorf("as he joins Bob is told %+v", got)
	}
}

// The others see the tier of a piece worn (#604), as it is put on and as they
// first meet the keeper; a piece in the pack is nobody's to see.
func TestTheOthersSeeTheTiersWorn(t *testing.T) {
	t.Parallel()
	s := newServer(t, 2)
	ann, bob := join(t, s, "Ann"), join(t, s, "Bob")
	p := s.at(ann.who)
	kit := p.kit
	cape := tierPiece(t, loot.Cape, loot.BogHide, loot.Rare, progress.NoWeapon)
	cape.ID = kit.Next
	kit.Next++
	kit.Pieces = append(slices.Clone(kit.Pieces), cape)
	p.kit = kit
	s.Tick(0.05)
	if got := events[proto.Outfit](s, bob.who); len(got) != 0 {
		t.Errorf("a cape in the pack is seen: %+v", got)
	}
	s.Handle(ann.who, proto.Equip{Piece: cape.ID})
	s.Tick(0.05)
	s.Tick(0.05)
	want := proto.Outfit{Who: ann.who}
	want.Gear[loot.Cape].Tier = loot.BogHide
	if got := events[proto.Outfit](s, bob.who); len(got) != 1 || !sameOutfit(got[0], want) {
		t.Errorf("Bob was told %+v", got)
	}
	s.Leave(bob.who)
	for _, e := range joinEvents(t, s, "Bob") {
		if o, ok := e.(proto.Outfit); ok && sameOutfit(o, want) {
			return
		}
	}
	t.Error("as he joins Bob is not told of the cape")
}

// A keeper who joins is told their own records.
func TestAKeeperIsToldTheirRecords(t *testing.T) {
	t.Parallel()
	s := newServer(t, 1)
	join(t, s, "Ann")
	p := s.named("Ann")
	p.journal, _ = p.journal.Remember("warm")
	p.known, _ = p.known.Find("golden_arrow")
	s.firsts, _ = s.firsts.With("golden_arrow", "Ann")
	s.Leave(p.number)
	told := 0
	for _, e := range joinEvents(t, s, "Ann") {
		switch e := e.(type) {
		case proto.Journal:
			if e.Journal.Equal(p.journal) {
				told++
			}
		case proto.Codex:
			if e.Known.Equal(p.known) {
				told++
			}
		case proto.Firsts:
			if slices.Equal(e.Firsts, s.firsts) {
				told++
			}
		case proto.Looks:
			if !e.Refused {
				told++
			}
		}
	}
	if told != 4 {
		t.Errorf("%d of the four records were told", told)
	}
}
