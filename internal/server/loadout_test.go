package server

import (
	"testing"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// piercing is the place of Piercing Arrow, the Bow's level-6 skill
// (#371), in the weapon: found by its id, as later parts add skills
// before it.
var piercing = func() int {
	for i, s := range combat.Of(progress.Bow).Skills {
		if s.ID == "piercing_arrow" {
			return i + 1
		}
	}
	return -1
}()

// struck says whether a Strike of skill n was taken: the others are told
// of a Blow.
func struck(t *testing.T, s *Server, ann, bob *client, n int) bool {
	t.Helper()
	s.Events(bob.who)
	s.Handle(ann.who, proto.Strike{Skill: n, Yaw: 0})
	for _, b := range events[proto.Blow](s, bob.who) {
		if b.Skill == n {
			s.dropBlows(s.at(ann.who))
			return true
		}
	}
	return false
}

// A skill above the keeper's weapon level is refused, however the game
// asks for it (#371).
func TestALockedSkillIsRefused(t *testing.T) {
	t.Parallel()
	s, ann, bob, _ := armed(t, progress.Bow, 6, 0)
	p := s.at(ann.who)
	if got := combat.Of(progress.Bow).Pick(piercing); got == nil || got.Level != 6 {
		t.Fatalf("the Bow's Piercing Arrow is %+v", got)
	}
	p.char.Loadout[progress.Bow] = [progress.BarSlots]uint8{6} // off the default bar (#606)
	p.char.Weapons[progress.Bow].Level = 5
	if struck(t, s, ann, bob, piercing) {
		t.Fatal("Piercing Arrow was used at weapon level 5")
	}
	if !struck(t, s, ann, bob, 1) {
		t.Fatal("Rain of Arrows was refused")
	}
	p.char.Weapons[progress.Bow].Level = 6
	if !struck(t, s, ann, bob, piercing) {
		t.Fatal("Piercing Arrow was refused at weapon level 6")
	}
}

// A skill unlocked but not on the keeper's fighting bar is refused (#371).
// The Bow is given five skills, as it has once every part of #371 is
// built: at level 8 the fifth is off the default bar.
func TestAStrikeOutsideTheLoadoutIsRefused(t *testing.T) {
	t.Parallel()
	s, ann, bob, _ := armed(t, progress.Bow, 6, 0)
	bow := *combat.Of(progress.Bow)
	bow.Skills, bow.Signature = nil, 0
	for _, l := range []int{1, 2, 4, 6, 8} {
		sk := combat.Of(progress.Bow).Skills[0]
		sk.Level = l
		bow.Skills = append(bow.Skills, sk)
	}
	s.weapons = map[progress.Type]*combat.Weapon{progress.Bow: &bow}
	p := s.at(ann.who)
	p.char.Weapons[progress.Bow].Level = 8
	if struck(t, s, ann, bob, 5) {
		t.Fatal("the fifth skill was used off the bar")
	}
	if !struck(t, s, ann, bob, 4) {
		t.Fatal("a skill on the default bar was refused")
	}
	// Put on the bar in place of the fourth.
	s.Handle(ann.who, proto.PickLoadout{Family: progress.Bow, Slots: [progress.BarSlots]uint8{1, 2, 4, 8}})
	if !struck(t, s, ann, bob, 5) {
		t.Fatal("the fifth skill was refused once on the bar")
	}
	if struck(t, s, ann, bob, 4) {
		t.Fatal("the skill taken off the bar was used")
	}
}

// PickLoadout keeps a loadout outside a fight, and refuses one with a
// locked skill, a skill twice, or a skill the weapon does not have.
func TestALoadoutIsPickedOutsideAFight(t *testing.T) {
	t.Parallel()
	s := newServer(t, 1)
	ann := join(t, s, "Ann")
	ann.hear()
	p := s.at(ann.who)
	p.char.Hand = progress.Bow
	p.char.Weapons[progress.Bow].Level = 5
	pick := func(slots ...uint8) [progress.BarSlots]uint8 {
		var out [progress.BarSlots]uint8
		copy(out[:], slots)
		s.Handle(ann.who, proto.PickLoadout{Family: progress.Bow, Slots: out})
		return lastProgress(t, s, ann.who).Character.Loadout[progress.Bow]
	}
	if got := pick(6, 1); got != ([progress.BarSlots]uint8{}) {
		t.Fatalf("a locked skill was kept: %v", got)
	}
	p.char.Weapons[progress.Bow].Level = 6
	s.Snapshot()
	if got := pick(6, 1); got != [progress.BarSlots]uint8{6, 1, 0, 0} || !s.Changed() {
		t.Fatalf("kept %v, saved %v", got, s.Changed())
	}
	// 3 is a perk level: no skill is ever there.
	for _, bad := range [][]uint8{{6, 6}, {3}, {1, 3}} {
		if got := pick(bad...); got != [progress.BarSlots]uint8{6, 1, 0, 0} {
			t.Errorf("%v: kept %v", bad, got)
		}
	}
	s.Handle(ann.who, proto.PickLoadout{Family: progress.Types, Slots: [progress.BarSlots]uint8{1}})
	// During a blow: refused.
	s.Handle(ann.who, proto.Stance{Fighting: true})
	s.Handle(ann.who, proto.Strike{Skill: 1, Yaw: 0})
	if got := pick(1, 6); got != [progress.BarSlots]uint8{6, 1, 0, 0} {
		t.Fatalf("a loadout during a blow was kept: %v", got)
	}
	// It is saved with the world.
	loaded := saveAndLoad(t, s)
	if got := loaded.players[0].char.Loadout[progress.Bow]; got != [progress.BarSlots]uint8{6, 1, 0, 0} {
		t.Errorf("loaded %v", got)
	}
}

// Piercing Arrow (#371) flies past the basic arrow's range and hits with
// its own harm, made more by the weapon's level.
func TestPiercingArrowFliesFarAndHits(t *testing.T) {
	t.Parallel()
	pa := combat.Of(progress.Bow).Pick(piercing)
	far := combat.Of(progress.Bow).Basic.Shot.Range + 2 // past the basic arrow's reach
	s, ann, _, dummy := armed(t, progress.Bow, far, 0)
	s.at(ann.who).char.Weapons[progress.Bow].Level = 6
	s.at(ann.who).char.Loadout[progress.Bow] = [progress.BarSlots]uint8{6} // off the default bar (#606)
	s.Handle(ann.who, proto.Strike{Skill: piercing, Yaw: 0})
	pass(s, pa.Act.HitTime()+far/pa.Shot.Speed+0.2)
	// Its harm grows with the weapon's level, as every skill's (#367).
	want := s.levelled(s.at(ann.who), pa, progress.Bow).Harm
	if want <= pa.Harm {
		t.Fatalf("level 6 gives harm %d, not more than %d", want, pa.Harm)
	}
	if got := dummy.most - dummy.health; got != want {
		t.Errorf("a dummy %.0f blocks away took %d, want %d", far, got, want)
	}
}
