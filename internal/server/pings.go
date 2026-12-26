package server

import (
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// Signs for the party (#609): Follow me!, Look here! and Need heal!, given
// without typing (Ping) and shown to every keeper of the party in the same
// world, the one who gave it among them (Pinged). Nothing of them is saved.
//
// A sign is over the keeper who gives it, so the server says where; only
// Look here! has a place of its own, no further from them than PingReach. A
// keeper who is down may call for help too. The wait until the next sign is
// the keeper's own: leaving the party or the server does not end it.

// ping shows a keeper's sign to their party, if it may be given now.
func (s *Server) ping(p *player, r proto.Ping) {
	if r.What < 0 || r.What >= proto.Pings || len(partyOf(p)) < 2 || s.now < p.pingAgain {
		return
	}
	at := p.pos
	if r.What == proto.PingLook {
		if !finite(r.At[0], r.At[1], r.At[2]) || !(dist3(r.At, p.pos) <= proto.PingReach) {
			return
		}
		at = r.At
	}
	p.pingAgain = s.now + proto.PingAgain
	s.tellParties() // a new member must recognize the caller before Pinged
	for _, o := range partyOf(p) {
		if o.here && o.in == p.in {
			o.out = append(o.out, proto.Pinged{Who: p.number, What: r.What, At: at, Until: s.now + proto.PingShown})
		}
	}
}

// tellFriends tells each keeper the health of the others in their party, as
// they join it and whenever it changes, wherever each of them is. A run and a
// ward tell those in them of each blow too; this is for the friend at home,
// in another world or just come.
func (s *Server) tellFriends() {
	for _, p := range s.players {
		if !p.here {
			continue
		}
		told := [len(p.friendsTold)]proto.Vitals{}
		if p.party != nil {
			for i, o := range p.party.members {
				if o == p {
					continue
				}
				told[i] = o.vitals()
				if told[i] != p.friendsTold[i] {
					p.out = append(p.out, told[i])
				}
			}
		}
		p.friendsTold = told
	}
}
