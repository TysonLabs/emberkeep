package server

import (
	"testing"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The training grounds lend any weapon that is built (#469): it can be
// changed, it is not theirs, and it goes back as they leave.
func TestAWeaponIsTriedInTheGrounds(t *testing.T) {
	t.Parallel()
	s, ann, p := bare(t)
	s.Handle(ann.who, proto.SetWeapon{Family: progress.FireStaff})
	if p.char.Hand != progress.NoWeapon {
		t.Fatal("a locked staff is held outside the grounds")
	}
	s.giveWeapon(p, progress.SwordShield)
	s.Handle(ann.who, proto.Travel{To: proto.Grounds})
	for _, f := range []progress.Type{progress.FireStaff, progress.Bow} {
		s.Handle(ann.who, proto.SetWeapon{Family: f})
		pass(s, 0.5)
		if p.char.Hand != f || p.char.Has(f) || !p.trying {
			t.Fatalf("they hold %v, want to try %v", p.char.Hand, f)
		}
	}
	s.Handle(ann.who, proto.Stance{Fighting: true})
	s.Handle(ann.who, proto.Strike{Draw: 1000})
	if len(p.blows) == 0 && len(s.shots) == 0 {
		t.Error("a tried bow shoots nothing")
	}
	pass(s, 2)
	s.Handle(ann.who, proto.SetWeapon{Family: progress.SwordShield})
	if p.char.Hand != progress.SwordShield || p.lent || p.trying {
		t.Errorf("back at their own they hold %v, lent %v", p.char.Hand, p.lent)
	}
	s.Handle(ann.who, proto.SetWeapon{Family: progress.Bow})
	s.Handle(ann.who, proto.Travel{To: proto.Land})
	if p.char.Hand != progress.SwordShield || p.lent {
		t.Errorf("home again they hold %v", p.char.Hand)
	}
}

// Sparring is played with one's own weapon, and a weapon a quest lends is
// not changed for one to try.
func TestATriedWeaponGoesBeforeSparring(t *testing.T) {
	t.Parallel()
	s, ann, p := bare(t)
	s.giveWeapon(p, progress.SwordShield)
	s.Handle(ann.who, proto.Travel{To: proto.Grounds})
	s.lend(p, progress.EmberCenser)
	s.Handle(ann.who, proto.SetWeapon{Family: progress.Bow})
	if p.char.Hand != progress.EmberCenser {
		t.Fatalf("a quest's weapon was changed for %v", p.char.Hand)
	}
	s.takeBack(p)
	s.Handle(ann.who, proto.SetWeapon{Family: progress.Bow})
	p.pos = [3]float64{proto.SparX, p.pos[1], proto.SparZ}
	s.Handle(ann.who, proto.Spar{Act: proto.SparStart})
	if s.spar == nil || p.char.Hand != progress.SwordShield {
		t.Errorf("in Sparring they hold %v (run %v)", p.char.Hand, s.spar != nil)
	}
	s.Handle(ann.who, proto.SetWeapon{Family: progress.Bow})
	if p.char.Hand != progress.SwordShield {
		t.Error("a weapon is tried in the middle of Sparring")
	}
}

// Config.AllWeapons gives every built weapon at its level, with all of its
// skills up to it.
func TestAServerThatGivesAllWeapons(t *testing.T) {
	t.Parallel()
	s, err := New(Config{Seed: 1, Capacity: 1, AllWeapons: 8})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Join(hello("Ann")); err != nil {
		t.Fatal(err)
	}
	p := s.players[0]
	for _, f := range progress.AllBuilt() {
		if !p.char.Has(f) || p.char.Weapons[f].Level != 8 {
			t.Errorf("%s: %+v", f.ID(), p.char.Weapons[f])
		}
		s.Handle(1, proto.SetWeapon{Family: f})
		if p.char.Hand != f || combat.Of(f) == nil {
			t.Errorf("%s is not held: %v", f.ID(), p.char.Hand)
		}
	}
}
