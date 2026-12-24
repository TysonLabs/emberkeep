package server

import (
	"slices"

	"github.com/TysonLabs/emberkeep/internal/dungeon"
	"github.com/TysonLabs/emberkeep/internal/gear"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// Parties (#326). A party is one to four keepers on the server who start
// a dungeon run together. A keeper is in a party of their own until they
// join another: a member invites a keeper here (PartyInvite), and the
// invited keeper joins (PartyJoin), unless the party is in a dungeon run:
// nobody joins a run that has started (NoteStarted). The party stays
// together between runs; a keeper leaves it with PartyLeave, by joining
// another, or by leaving the server.
//
// Any member starts a dungeon for the whole party (DungeonGo), but only
// when no two of them hold weapons of one family (NoteFamily): the party
// sorts out its jobs, and the game says nothing else about them. The
// party's size at the start sets the run's difficulty for good.
//
// Each keeper here is told their party, the parties that invited them and
// every other keeper here, with their weapons (Party), whenever any of it
// changes: partyNews says it has, and tellParties tells them.

// party is a party of two or more keepers, or of one who has invited
// others.
type party struct {
	members []*player // in the order they joined
	invited []*player // invited and not yet joined
}

// partyOf gives the keepers of a keeper's party, them among them: only
// them when they have none.
func partyOf(p *player) []*player {
	if p.party == nil {
		return []*player{p}
	}
	return p.party.members
}

// partyRequest does what a keeper asks of the parties, if it may be done.
func (s *Server) partyRequest(p *player, a proto.PartyAct) {
	switch a.Act {
	case proto.PartyInvite:
		o := s.at(a.Who)
		if o == nil || o == p {
			return
		}
		if p.party == nil {
			p.party = &party{members: []*player{p}}
		}
		pt := p.party
		if slices.Contains(pt.members, o) || slices.Contains(pt.invited, o) || len(pt.members) >= dungeon.MaxParty {
			return
		}
		pt.invited = append(pt.invited, o)
		s.partyNews = true
	case proto.PartyJoin:
		o := s.at(a.Who)
		if o == nil || o == p || o.party == nil || !slices.Contains(o.party.invited, p) ||
			len(o.party.members) >= dungeon.MaxParty || s.inRun(p) || inDungeon(p.in) {
			return
		}
		if s.delving(o.party.members) {
			p.out = append(p.out, proto.DungeonNote{Note: proto.NoteStarted, At: s.now})
			return
		}
		s.leaveParty(p)
		pt := o.party
		pt.invited = slices.DeleteFunc(pt.invited, func(x *player) bool { return x == p })
		pt.members = append(pt.members, p)
		p.party = pt
		s.partyNews = true
	case proto.PartyLeave:
		s.leaveParty(p)
	}
}

// delving says whether any of some keepers is in a dungeon run.
func (s *Server) delving(keepers []*player) bool {
	for _, o := range keepers {
		if inDungeon(o.in) {
			return true
		}
	}
	return false
}

// leaveParty takes a keeper out of their party. A party left with one
// keeper and no invitations is none.
func (s *Server) leaveParty(p *player) {
	pt := p.party
	if pt == nil {
		return
	}
	pt.members = slices.DeleteFunc(pt.members, func(x *player) bool { return x == p })
	p.party = nil
	if len(pt.members) == 1 && len(pt.invited) == 0 {
		pt.members[0].party = nil
	}
	s.partyNews = true
}

// forgetInvites drops every invitation to a keeper who left the server.
func (s *Server) forgetInvites(p *player) {
	for _, o := range s.players {
		if pt := o.party; pt != nil && slices.Contains(pt.invited, p) {
			pt.invited = slices.DeleteFunc(pt.invited, func(x *player) bool { return x == p })
			if len(pt.members) == 1 && len(pt.invited) == 0 {
				pt.members[0].party = nil
			}
		}
	}
	s.partyNews = true
}

// partyStart checks that a keeper's party may start a dungeon now, and
// gives its keepers. A keeper in a run starts nothing. A party with a
// keeper in a dungeon run, or in Sparring, does not start; the asker is
// told the adventure already started when it is a dungeon. Two keepers
// with weapons of one family stop the start, and the party is told who. So
// does a keeper with bare hands, and the asker is offered the lesson.
func (s *Server) partyStart(p *player) ([]*player, bool) {
	if s.inRun(p) || inDungeon(p.in) {
		return nil, false
	}
	keepers := partyOf(p)
	if s.delving(keepers) {
		p.out = append(p.out, proto.DungeonNote{Note: proto.NoteStarted, At: s.now})
		return nil, false
	}
	for _, o := range keepers {
		if s.inRun(o) {
			return nil, false
		}
	}
	if o := unarmed(keepers); o != nil {
		s.offerLesson(p, o) // #466
		return nil, false
	}
	for i, a := range keepers {
		for _, b := range keepers[i+1:] {
			if gear.LineOf(a.ownHand()) == gear.LineOf(b.ownHand()) {
				for _, o := range keepers {
					o.out = append(o.out, proto.DungeonNote{Note: proto.NoteFamily, Who: [2]int{a.number, b.number}, At: s.now})
				}
				return nil, false
			}
		}
	}
	return slices.Clone(keepers), true
}

// partyKeeper is a keeper as the party screen shows them.
func partyKeeper(p *player) proto.PartyKeeper {
	return proto.PartyKeeper{Who: p.number, Name: p.name, Weapon: p.char.Hand}
}

// tellParties tells every keeper here their party, if any of it changed.
func (s *Server) tellParties() {
	if !s.partyNews {
		return
	}
	s.partyNews = false
	for _, p := range s.players {
		if !p.here {
			continue
		}
		var e proto.Party
		for _, o := range partyOf(p) {
			e.Members = append(e.Members, partyKeeper(o))
		}
		for _, o := range s.players {
			if !o.here || o == p {
				continue
			}
			k := partyKeeper(o)
			k.Invited = p.party != nil && slices.Contains(p.party.invited, o)
			if len(e.Keepers) < proto.MaxKeepers {
				e.Keepers = append(e.Keepers, k)
			}
			// A party that invited p shows once, by its first keeper.
			if pt := o.party; pt != nil && pt != p.party && pt.members[0] == o && slices.Contains(pt.invited, p) && len(e.Invites) < proto.MaxKeepers {
				e.Invites = append(e.Invites, partyKeeper(o))
			}
		}
		p.out = append(p.out, e)
	}
}
