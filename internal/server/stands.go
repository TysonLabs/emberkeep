package server

import (
	"slices"

	"github.com/TysonLabs/emberkeep/internal/fitting"
	"github.com/TysonLabs/emberkeep/internal/gear"
	"github.com/TysonLabs/emberkeep/internal/loot"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// Armour stands (#604). A stand is a fitting (fitting.ArmourStand) and nothing
// more: a blueprint, a copy and Undo know only that. What it shows is marked in
// its owner's kit (gear.Stand). A stand can go in many ways, and none of them
// has to know about gear: each Tick looks whether the stands with gear on are
// still there, for keepers who are away too, and one that is not loses its mark.
// Its pieces are then in the pack again.

// isStand says whether the land has an armour stand at a place.
func (s *Server) isStand(at gear.Place) bool {
	return at.Fitting.ID == fitting.ArmourStand && at.OK() &&
		slices.Contains(s.world.Fittings(at.Home[0], at.Home[1], at.Home[2]), at.Fitting)
}

// mayDress says whether a keeper may change what is on the stand at a place:
// one on their own land. It is the one rule of where a stand may be used.
func (s *Server) mayDress(p *player, at gear.Place) bool {
	return s.isStand(at) && s.land.MayEdit(p.number, at.Home[0], at.Home[1], at.Home[2])
}

// standRequest changes what is on a stand, and answers with the keeper's gear.
// Like the hearth it works from anywhere, but in a dungeon and in a fight.
func (s *Server) standRequest(p *player, r proto.StandAct) {
	answer := func(why proto.Refusal) { p.toldGear(proto.ActStand, r.Piece, why) }
	switch {
	case inDungeon(p.in):
		answer(proto.NotDungeon)
		return
	case !s.mayPick(p):
		answer(proto.NotFighting)
		return
	case !s.mayDress(p, r.At):
		answer(proto.NotThat)
		return
	}
	kit, err := p.kit, error(nil)
	switch r.Do {
	case proto.StandShow:
		kit, err = kit.Show(r.At, r.Piece)
	case proto.StandTake:
		if !slices.Contains(onStand(kit.StandAt(r.At)), r.Piece) {
			err = gear.ErrNoPiece
			break
		}
		kit, err = kit.Unshow(r.Piece)
	case proto.StandClear:
		kit = kit.KeepStands(func(at gear.Place) bool { return at != r.At })
	default:
		err = gear.ErrNoPiece
	}
	if err != nil {
		answer(refusal(err))
		return
	}
	if !kit.Equal(p.kit) {
		p.kit, s.dirty = kit, true // nothing worn changes
	}
	answer(proto.Kept)
}

// onStand gives the pieces on a stand.
func onStand(st gear.Stand) []uint32 {
	return slices.DeleteFunc(slices.Clone(st.On[:]), func(id uint32) bool { return id == 0 })
}

// standsOf gives what others see on a keeper's stands.
func standsOf(p *player) []proto.Stand {
	var out []proto.Stand
	for _, st := range p.kit.Stands {
		e := proto.Stand{Who: p.number, At: st.Place, Gear: p.kit.Seen(st), Weapon: progress.NoWeapon}
		if w, ok := p.kit.Piece(st.On[loot.MainHand]); ok {
			e.Weapon, _ = w.WeaponType()
		}
		out = append(out, e)
	}
	return out
}

// tellStands takes the gear off the stands that are gone, and tells everyone
// here of each stand that shows something else than they were told.
func (s *Server) tellStands() {
	for _, p := range s.players {
		if len(p.kit.Stands) == 0 && len(p.standsTold) == 0 {
			continue
		}
		if kit := p.kit.KeepStands(s.isStand); len(kit.Stands) != len(p.kit.Stands) {
			p.kit, s.dirty = kit, true
			if p.here {
				p.toldGear(proto.ActNone, 0, proto.Kept)
			}
		}
		now := standsOf(p)
		if slices.Equal(now, p.standsTold) {
			continue
		}
		for _, was := range p.standsTold {
			if !slices.ContainsFunc(now, func(e proto.Stand) bool { return e.At == was.At }) {
				s.tellEveryone(proto.Stand{Who: p.number, At: was.At, Weapon: progress.NoWeapon})
			}
		}
		for _, e := range now {
			if !slices.Contains(p.standsTold, e) {
				s.tellEveryone(e)
			}
		}
		p.standsTold = now
	}
}

// toldStands queues for a keeper who joins what every stand shows. What
// changed since the last Tick is told at the next.
func (s *Server) toldStands(p *player) {
	for _, o := range s.players {
		for _, e := range o.standsTold {
			p.out = append(p.out, e)
		}
	}
}
