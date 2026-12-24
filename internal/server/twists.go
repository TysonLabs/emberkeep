package server

import (
	"math"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The Twists (#477): the server keeps each keeper's picks and fights with
// the skills they make (combat.Weapon.Twisted). They took the place of the
// 15% perks, whose requests change nothing now.

// pickTwist keeps a PickTwist when it may be kept, and tells the keeper
// their progress either way. The first pick of a place is made anywhere
// outside a fight. One in place of another is as free, and is made beside a
// hearth.
func (s *Server) pickTwist(p *player, r proto.PickTwist) {
	c := p.char
	if s.mayPick(p) && c.PickTwist(s.tuning(), r.Type, r.At, r.Choice) == nil && c != p.char &&
		s.weaponOf(r.Type).Offers(combat.Pick{At: r.At, Choice: r.Choice}) &&
		(p.char.Weapons[r.Type].Twists.At(r.At) == 0 || s.byHearth(p)) {
		p.char, s.dirty = c, true
	}
	p.toldProgress(0, p.char.Hand)
}

// byHearth says whether a player stands beside a hearth: their own, a
// friend's or the Hearthyard's.
func (s *Server) byHearth(p *player) bool {
	if p.in != proto.Land {
		return false
	}
	for _, h := range s.land.Hearths() {
		if math.Hypot(p.pos[0]-h[0], p.pos[2]-h[1]) <= HearthReach {
			return true
		}
	}
	return false
}

// held gives the weapon in a player's hand, with their Twists.
func (s *Server) held(p *player) *combat.Weapon {
	return s.weaponOf(p.char.Hand).Twisted(p.char.TwistsOn(s.tuning(), p.char.Hand))
}

// twistLook gives the number a Shot or a Spot tells the games of the Twist its
// skill has, 0 for none.
func twistLook(k *combat.Skill) int {
	if k == nil || k.Twist.Choice == 0 {
		return 0
	}
	return proto.TwistLook(k.Twist.At, k.Twist.Choice)
}
