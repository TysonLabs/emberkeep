package server

import (
	"testing"

	"github.com/TysonLabs/emberkeep/internal/gear"
	"github.com/TysonLabs/emberkeep/internal/loot"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// A piece taken off goes in the pack and is there after a save, also when it
// is asked for twice (#604). A weapon taken off leaves the hands bare, and the
// others are told.
func TestTakingAPieceOff(t *testing.T) {
	t.Parallel()
	s, ann, p := bare(t)
	bob := join(t, s, "Bob")
	s.giveWeapon(p, progress.SwordShield)
	cape := give(s, ann.who, tierPiece(t, loot.Cape, loot.BogHide, loot.Epic, 0))
	s.Handle(ann.who, proto.Equip{Piece: cape})
	most, pieces := p.vitals().Most, len(p.kit.Pieces)
	sword := p.kit.Worn[loot.MainHand]
	s.Events(bob.who)
	for range 2 {
		for _, id := range []uint32{cape, sword} {
			s.Handle(ann.who, proto.TakeOff{Piece: id})
			if g := lastGear(t, s, ann.who); g.Act != proto.ActTakeOff || g.Refused != proto.Kept || g.Piece != id || g.Kit.IsWorn(id) {
				t.Fatalf("taking off %d: %+v", id, g)
			}
		}
	}
	if p.char.Hand != progress.NoWeapon || len(p.kit.Pieces) != pieces || p.vitals().Most >= most {
		t.Errorf("%v in hand, %d of %d pieces, health %+v", p.char.Hand, len(p.kit.Pieces), pieces, p.vitals())
	}
	if w := events[proto.Wielded](s, bob.who); len(w) != 1 || w[0].Family != progress.NoWeapon {
		t.Errorf("Bob was told %+v", w)
	}
	if q := saveAndLoad(t, s).named("Ann"); !q.kit.Equal(p.kit) || q.char.Hand != progress.NoWeapon {
		t.Errorf("loaded %v in hand, worn %v", q.char.Hand, q.kit.Worn)
	}
	s.Handle(ann.who, proto.TakeOff{Piece: 999})
	if g := lastGear(t, s, ann.who); g.Refused != proto.NotThat {
		t.Errorf("a piece she does not have: %+v", g)
	}
}

// With no room in the pack, or while a quest lends a weapon, it stays on.
func TestTakingOffIsRefused(t *testing.T) {
	t.Parallel()
	s, ann, p := bare(t)
	s.giveWeapon(p, progress.SwordShield)
	sword := p.kit.Worn[loot.MainHand]
	s.lend(p, progress.Bow)
	s.Handle(ann.who, proto.TakeOff{Piece: sword})
	if g := lastGear(t, s, ann.who); g.Refused != proto.NotThat || !p.kit.IsWorn(sword) {
		t.Errorf("with a weapon lent: %+v", g)
	}
	p.lent, p.char.Hand = false, progress.SwordShield
	for len(p.kit.Pack()) < gear.Built().PackSize {
		give(s, ann.who, tierPiece(t, loot.Cape, loot.BogHide, loot.Epic, 0))
	}
	was := p.kit
	s.Handle(ann.who, proto.TakeOff{Piece: sword})
	if g := lastGear(t, s, ann.who); g.Refused != proto.PackFull || !p.kit.Equal(was) || p.char.Hand != progress.SwordShield {
		t.Errorf("into a full pack: %+v", g)
	}
}
