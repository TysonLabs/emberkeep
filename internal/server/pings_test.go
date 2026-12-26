package server

import (
	"math"
	"slices"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/proto"
)

// fourPing gives a party of three (Ann, Bo and Cy) and Di, who is in none.
func fourPing(t *testing.T) (*Server, []int) {
	t.Helper()
	s, who := partyOfN(t, 4, Config{})
	s.Handle(who[3], proto.PartyAct{Act: proto.PartyLeave})
	for _, w := range who {
		s.Events(w)
	}
	return s, who
}

// all gives the events of one kind.
func all[E proto.Event](events []proto.Event) (out []E) {
	for _, e := range events {
		if v, ok := e.(E); ok {
			out = append(out, v)
		}
	}
	return out
}

func TestAPingIsSeenByThePartyAlone(t *testing.T) {
	t.Parallel()
	s, who := fourPing(t)
	ann := s.at(who[0])
	spot := [3]float64{ann.pos[0] + 20, ann.pos[1] + 3, ann.pos[2] - 8}
	for what, at := range [][3]float64{ann.pos, spot, ann.pos} {
		// The place of a sign over the keeper is the server's to say.
		if n := s.Handle(who[0], proto.Ping{What: what, At: spot}); n != 0 {
			t.Errorf("sign %d changed %d blocks", what, n)
		}
		want := []proto.Pinged{{Who: who[0], What: what, At: at, Until: s.now + proto.PingShown}}
		for i, w := range who {
			got := all[proto.Pinged](s.Events(w))
			if i == 3 && len(got) != 0 {
				t.Errorf("Di, in no party, was told %+v", got)
			} else if i < 3 && !slices.Equal(got, want) {
				t.Errorf("sign %d: keeper %d was told %+v, want %+v", what, i, got, want)
			}
		}
		passTo(s, s.now+proto.PingAgain+0.01)
	}
	// In another world a place says nothing.
	s.Handle(who[2], proto.Travel{To: proto.Grounds})
	if s.at(who[2]).in == ann.in {
		t.Fatal("Cy did not travel")
	}
	s.Handle(who[0], proto.Ping{What: proto.PingHeal})
	if a, b, c := all[proto.Pinged](s.Events(who[0])), all[proto.Pinged](s.Events(who[1])), all[proto.Pinged](s.Events(who[2])); len(a) != 1 || len(b) != 1 || len(c) != 0 {
		t.Errorf("with Cy in the grounds Ann, Bo and Cy were told %v, %v, %v", a, b, c)
	}
	// Alone there is nobody to tell.
	s.Handle(who[3], proto.Ping{What: proto.PingFollow})
	if got := all[proto.Pinged](s.Events(who[3])); len(got) != 0 {
		t.Errorf("a keeper alone was told %+v", got)
	}
	if s.at(who[3]).pingAgain != 0 {
		t.Error("a sign nobody saw made them wait")
	}
}

func TestAPingWaitsItsTurn(t *testing.T) {
	t.Parallel()
	s, who := fourPing(t)
	pings := func(by int) int {
		s.Handle(by, proto.Ping{What: proto.PingHeal})
		n := len(all[proto.Pinged](s.Events(who[1])))
		s.Events(who[0])
		return n
	}
	if pings(who[0]) != 1 || pings(who[0]) != 0 {
		t.Fatal("two signs at once are not one")
	}
	if pings(who[2]) != 1 {
		t.Error("Cy waits for Ann's sign")
	}
	// Leaving the party, or the server, does not end the wait.
	s.Handle(who[0], proto.PartyAct{Act: proto.PartyLeave})
	s.Leave(who[0])
	join(t, s, "Ann")
	s.Handle(who[1], proto.PartyAct{Act: proto.PartyInvite, Who: who[0]})
	s.Handle(who[0], proto.PartyAct{Act: proto.PartyJoin, Who: who[1]})
	if !slices.Contains(partyOf(s.at(who[1])), s.at(who[0])) {
		t.Fatal("Ann is not back in the party")
	}
	if pings(who[0]) != 0 {
		t.Error("leaving and coming back ended the wait")
	}
	passTo(s, s.now+proto.PingAgain+0.01)
	if pings(who[0]) != 1 {
		t.Error("after the wait there is no sign")
	}
}

func TestAPingFromAHostileGameSaysNothing(t *testing.T) {
	t.Parallel()
	s, who := fourPing(t)
	p := s.at(who[0]).pos
	far := p
	far[0] += proto.PingReach + 1
	for _, r := range []proto.Ping{
		{What: -1}, {What: proto.Pings}, {What: 1 << 40},
		{What: proto.PingLook, At: [3]float64{math.NaN(), p[1], p[2]}},
		{What: proto.PingLook, At: [3]float64{p[0], math.Inf(1), p[2]}},
		{What: proto.PingLook, At: [3]float64{math.MaxFloat64, p[1], -math.MaxFloat64}},
		{What: proto.PingLook, At: far},
	} {
		s.Handle(who[0], r)
		for _, w := range who {
			if got := all[proto.Pinged](s.Events(w)); len(got) != 0 {
				t.Errorf("%+v told %+v", r, got)
			}
		}
	}
	// None of them used the turn, and what a sign over the keeper says of a
	// place is not read.
	s.Handle(who[0], proto.Ping{What: proto.PingFollow, At: [3]float64{math.NaN()}})
	if got := all[proto.Pinged](s.Events(who[1])); len(got) != 1 || got[0].At != p {
		t.Errorf("Follow me! told %+v", got)
	}
}

// One of four leaves in the middle of their own sign: the others hear that
// they are gone and are a party of three, and go on with their signs.
func TestOneLeavesInTheMiddleOfAPing(t *testing.T) {
	t.Parallel()
	s, who := partyOfN(t, 4, Config{})
	s.Handle(who[1], proto.Ping{What: proto.PingFollow})
	s.Handle(who[2], proto.Ping{What: proto.PingHeal})
	s.Tick(0.05)
	s.Leave(who[1])
	s.Handle(who[1], proto.Ping{What: proto.PingHeal}) // still on its way when they left
	s.Tick(0.05)
	left := []int{who[0], who[2], who[3]}
	for _, w := range left {
		told := s.Events(w)
		if n := len(all[proto.Pinged](told)); n != 2 {
			t.Errorf("keeper %d was told of %d signs, want 2", w, n)
		}
		if g := all[proto.Gone](told); len(g) != 1 || g[0].Who != who[1] {
			t.Errorf("keeper %d was told %v left", w, g)
		}
		if p := lastParty(told); p == nil || !slices.Equal(whoOf(p.Members), left) {
			t.Errorf("keeper %d has the party %+v", w, p)
		}
	}
	s.Handle(who[0], proto.Ping{What: proto.PingHeal})
	for _, w := range left {
		if n := len(all[proto.Pinged](s.Events(w))); n != 1 {
			t.Errorf("after it keeper %d was told of %d signs", w, n)
		}
	}
}

// A party hears each friend's health as they join and whenever it changes,
// wherever they are; nobody else does.
func TestThePartyHearsEachFriendsHealth(t *testing.T) {
	t.Parallel()
	s, who := partyOfN(t, 4, Config{})
	s.Handle(who[3], proto.PartyAct{Act: proto.PartyLeave})
	s.Tick(0.05)
	for _, w := range who {
		s.Events(w)
	}
	of := func(w int) []proto.Vitals {
		return slices.DeleteFunc(all[proto.Vitals](s.Events(w)), func(v proto.Vitals) bool { return v.Who == w })
	}
	s.Tick(0.05)
	for _, w := range who {
		if got := of(w); len(got) != 0 {
			t.Errorf("with nothing new keeper %d was told %+v", w, got)
		}
	}
	bo := s.at(who[1])
	s.Handle(who[1], proto.Travel{To: proto.Grounds})
	for _, w := range who {
		s.Events(w)
	}
	for _, health := range []int{40, 0, 60} {
		bo.health = health
		s.Tick(0.05)
		want := []proto.Vitals{{Who: who[1], Health: health, Most: bo.most()}}
		if a, c, d := of(who[0]), of(who[2]), of(who[3]); !slices.Equal(a, want) || !slices.Equal(c, want) || len(d) != 0 {
			t.Errorf("at %d health Ann, Cy and Di were told %+v, %+v, %+v", health, a, c, d)
		}
	}
	// Di joins again, and hears of all three at once.
	s.Handle(who[0], proto.PartyAct{Act: proto.PartyInvite, Who: who[3]})
	s.Handle(who[3], proto.PartyAct{Act: proto.PartyJoin, Who: who[0]})
	got := of(who[3])
	if len(got) != 3 || !slices.Contains(got, proto.Vitals{Who: who[1], Health: 60, Most: bo.most()}) {
		t.Errorf("on joining Di was told %+v", got)
	}
	if got := of(who[0]); len(got) != 1 || got[0].Who != who[3] {
		t.Errorf("as Di joined Ann was told %+v", got)
	}
}

func TestPingAfterJoiningFollowsTheRoster(t *testing.T) {
	t.Parallel()
	s, who := fourPing(t)
	s.Handle(who[0], proto.PartyAct{Act: proto.PartyInvite, Who: who[3]})
	s.Handle(who[3], proto.PartyAct{Act: proto.PartyJoin, Who: who[0]})
	s.Handle(who[0], proto.Ping{What: proto.PingHeal})
	var roster []int
	for _, e := range s.Events(who[3]) {
		switch v := e.(type) {
		case proto.Party:
			roster = whoOf(v.Members)
		case proto.Pinged:
			if !slices.Contains(roster, v.Who) {
				t.Fatal("the new member cannot recognize the caller yet")
			}
			return
		}
	}
	t.Fatal("no sign for the new member")
}
