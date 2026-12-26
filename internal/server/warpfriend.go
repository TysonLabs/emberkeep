package server

import (
	"slices"

	"github.com/TysonLabs/emberkeep/internal/proto"
)

// Warp to a teammate (#609, docs/onboarding_and_coop.md 4.3): the Warp of
// waystones.go to a friend of one's party who is on the land, from anywhere
// on it. One stands beside where the friend is as the server hears of it, or
// near the last safe ground they stood on when there is no room for another
// there: they swim, fall or stand on a pole. It does not matter that the
// friend is in a fight or knocked out: that is when they want help. The
// keeper who asks may not be in one.

const (
	friendFall = 8    // the ground under a friend in the air is at most so far down
	friendBack = 40.0 // and their last safe ground is no further than this
	// friendMark is how far from a danger mark one arrives at least: less
	// than warpMark, or the friend of a great creature could not be reached.
	friendMark = 1.0
)

// warpFriend gives the friend a Warp is to, or the note that says why not.
func (s *Server) warpFriend(p *player, who int) (f *player, note int) {
	f = s.at(who)
	switch {
	case f == nil || f == p || !slices.Contains(partyOf(p), f):
		return nil, proto.WarpNobody
	case f.in != proto.Land:
		return nil, proto.WarpNoPlace // a dungeon, the grounds, a workshop or a scene
	}
	return f, -1
}

// besideFriend finds where a keeper who travels to a friend stands: on the
// friend's floor, or below them when they are in the air or on a pole, or by
// their last safe ground. That may be outside the room they are in now: they
// stood there a moment ago, so it is no way into anywhere new.
func (s *Server) besideFriend(p, f *player) (at [3]float64, ok bool) {
	near := func(to [3]float64, floor int) bool {
		at, ok = s.warpSpot(p, to, floor, func(at [3]float64) bool { return s.landing(to, at) })
		return ok
	}
	if near(f.pos, warpFloor) || near(f.pos, friendFall) {
		return at, true
	}
	return at, f.safeSpot != nil && flat(*f.safeSpot, f.pos) <= friendBack && near(*f.safeSpot, warpFloor)
}

// landing says whether one may arrive at a place beside another: firm and
// dry, away from every danger mark, and with no wall or floor between the two,
// so that nobody lands in a room beyond it.
func (s *Server) landing(from, at [3]float64) bool {
	if !s.firm(at) || slices.ContainsFunc(s.things, func(t *thing) bool {
		return t.in == proto.Land && t.brain.winding() && t.brain.inside(at, friendMark)
	}) {
		return false
	}
	_, _, wall := solidBetween(s.world, chest(from), chest(at))
	return !wall
}
