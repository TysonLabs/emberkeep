package server

import (
	"math"

	"github.com/TysonLabs/emberkeep/internal/homehex"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/rack"
)

// The Starter Weapon Rack in the courtyard (#609). A keeper who has no weapon
// yet takes their first from it, each keeper their own. Pip's Lessons unlock
// the others.

const (
	// RackNear is how far from the rack's middle, in blocks, one may take
	// from it, and RackHigh how far over or under its foot. The game shows
	// its prompt a little nearer.
	RackNear = homehex.RackWide/2 + 3.0
	RackHigh = 2.0
)

// arrivalAct answers an ArrivalAct. Only taking from the rack is built.
func (s *Server) arrivalAct(p *player, r proto.ArrivalAct) {
	if r.Act == proto.ArrivalTake {
		s.takeFromRack(p, r.Type)
	}
}

// takeFromRack gives a keeper their first weapon and puts it in their hand.
// They hear their Gear and Progress, as for any new weapon. Nothing happens,
// and nothing is told, for a weapon that is not on the rack, for a keeper who
// is not by it, and for one who has a weapon.
func (s *Server) takeFromRack(p *player, f progress.Type) {
	if !rack.Has(f) || !s.byRack(p) || p.char.Armed() {
		return
	}
	if _, ok := s.giveWeapon(p, f); !ok || p.lent || p.char.Hand == f {
		return
	}
	// In their hand was a weapon they found and have not unlocked: it goes
	// in the pack. A weapon that a quest lent stays until its step is done.
	s.dropBlows(p)
	s.takeUp(p, f)
	p.toldGear(proto.ActNone, 0, proto.Kept)
	p.toldProgress(0, f)
}

// byRack says whether a keeper stands by the rack.
func (s *Server) byRack(p *player) bool {
	at, ok := s.land.StarterRack()
	return ok && p.here && p.in == proto.Land && !p.down &&
		flat(p.pos, at) <= RackNear && math.Abs(p.pos[1]-at[1]) <= RackHigh
}
