package server

import (
	"math"
	"slices"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
	"github.com/TysonLabs/emberkeep/internal/zones/zonefile"
)

// The daily bounties of a Home world (#549): it has no giant Keep, so its
// board has a list of its own.

// homeDay gives a day a server's board offers a bounty.
func homeDay(t *testing.T, s *Server, id string) int64 {
	t.Helper()
	for day := int64(20000); day < 20100; day++ {
		if slices.Contains(s.offers(day), id) {
			return day
		}
	}
	t.Fatalf("no day offers %q", id)
	return 0
}

// homeBoard gives a Home land a quest board beside the hearth, if it has none
// of its own, and gives a floor to stand on before it.
func homeBoard(t *testing.T, s *Server) [3]float64 {
	t.Helper()
	if _, ok := s.board(); !ok {
		cx, cz := s.land.Grid().Centre(hexgrid.Hex{})
		x, z := int(cx)+8, int(cz)+8
		s.testBoard = &[3]float64{float64(x) + 0.5, float64(s.land.Ground(x, z) + 1), float64(z) + 0.5}
	}
	at, _ := s.board()
	for d := 1; d < int(s.keepBounties().BoardReach); d++ {
		for _, o := range [][2]int{{0, d}, {0, -d}, {d, 0}, {-d, 0}} {
			x, z := int(math.Floor(at[0]))+o[0], int(math.Floor(at[2]))+o[1]
			for y := int(at[1]) + 3; y >= int(at[1])-3; y-- {
				if s.standable(x, y, z) {
					return [3]float64{float64(x) + 0.5, float64(y), float64(z) + 0.5}
				}
			}
		}
	}
	t.Fatal("no floor in front of the board")
	return [3]float64{}
}

// Every bounty a Home world's board offers, on many days, seeds and sizes of
// party, can be done there: a site of its zone, which the land has, holds the
// creature, and all its sites together enough of them. The board never offers
// fewer than three.
func TestEveryBountyOfAHomeWorldCanBeDoneThere(t *testing.T) {
	t.Parallel()
	for _, seed := range []uint32{1, 7, 99, 4021} {
		for players := 1; players <= worldgen.MaxPlayers; players++ {
			s := &Server{land: worldgen.FreshHome(seed, players)}
			for day := int64(20000); day < 20060; day++ {
				o := s.offers(day)
				if len(o) != s.keepBounties().Groups {
					t.Fatalf("seed %d for %d: day %d offers %v", seed, players, day, o)
				}
				for _, id := range o {
					b, _ := s.keepBounties().Bounty(id)
					if !slices.ContainsFunc(s.land.Zones(), func(z zonefile.Placing) bool { return z.ID == b.Goal.Zone }) {
						t.Fatalf("seed %d for %d: %s is in %q, which the land has not", seed, players, id, b.Goal.Zone)
					}
					least := 0
					for _, pk := range sitesOf(s, b.Goal.Zone) {
						for _, k := range pk.kind {
							if b.Goal.Creature == "" || b.Goal.Creature == k.ID {
								least += k.Count[0]
							}
						}
					}
					if least < b.Goal.Count {
						t.Fatalf("seed %d for %d: %s asks for %d, and its zone has %d", seed, players, id, b.Goal.Count, least)
					}
				}
			}
		}
	}
}

// A Home land whose zones have no creatures offers nothing, rather than what
// cannot be done; an Old one's board does not ask.
func TestABoardOffersOnlyWhatItsLandHas(t *testing.T) {
	t.Parallel()
	s := &Server{land: worldgen.FreshHome(7, 4), testKinds: map[string]int{}}
	if o := s.offers(20000); len(o) != 0 {
		t.Errorf("a land with no creatures offers %v", o)
	}
	old := &Server{land: worldgen.Fresh(7, 4), testKinds: map[string]int{}}
	for day := int64(20000); day < 20060; day++ {
		if o := old.offers(day); !slices.Equal(o, old.keepBounties().Offers(day)) || old.pocketsMade {
			t.Fatalf("an Old world offers %v on day %d", o, day)
		}
	}
}

// A keeper in a Home world is told the day's bounties, takes one at the
// board, beats its creatures in the zone with their own weapon, and is paid at
// the board. A bounty of the giant Keep is not to be had.
func TestAHomeBountyIsPlayedAndPaid(t *testing.T) {
	t.Parallel()
	const id = "meadow_sprouts"
	s := homeServer(t, 1)
	day := homeDay(t, s, id)
	s.clock = func() int64 { return day }
	who, err := s.Join(hello("Ann"))
	if err != nil {
		t.Fatal(err)
	}
	told := events[proto.KeepLedger](s, who)
	if len(told) != 1 || !slices.Equal(told[0].Offers, s.offers(day)) || !slices.Contains(told[0].Offers, id) {
		t.Fatalf("on joining she is told %+v", told)
	}
	ann, p := &client{who: who}, s.at(who)
	board := homeBoard(t, s)
	stepTo(s, ann, board)
	s.Handle(who, proto.BountyAct{Act: proto.BountyTake, ID: "garden_sweep"})
	if ns := keepNotes(s, who); !hasKeepNote(ns, proto.NoteNotOffered, "garden_sweep") {
		t.Errorf("she took a bounty of the giant Keep: %+v", ns)
	}
	s.Handle(who, proto.BountyAct{Act: proto.BountyTake, ID: id})
	if ns := keepNotes(s, who); !hasKeepNote(ns, proto.NoteTook, id) {
		t.Fatalf("she could not take the bounty: %+v", ns)
	}

	p.char.Hand = progress.SwordShield // a lesson gives it
	p.safeUntil = math.Inf(1)          // the fight is not what is tried here
	b, _ := s.keepBounties().Bounty(id)
	counted, done := 0, false
	for _, pk := range sitesOf(s, b.Goal.Zone) {
		if done || !slices.ContainsFunc(pk.kind, func(k pocketKind) bool { return k.ID == b.Goal.Creature }) {
			continue
		}
		approach(t, s, ann, pk)
		s.Handle(who, proto.Stance{Fighting: true})
		for range 400 {
			var left []*thing
			for _, sl := range pk.slots {
				if sl.thing != nil && sl.kindID == b.Goal.Creature {
					left = append(left, sl.thing)
				}
			}
			to := nearestThing(left, p.pos)
			if to == nil || done {
				break
			}
			at := [3]float64{to.pos[0] - 1.5, to.pos[1], to.pos[2]}
			stepTo(s, ann, at)
			s.Handle(who, proto.Strike{Skill: 0, Yaw: 0})
			pass(s, 0.7)
			for _, n := range keepNotes(s, who) {
				if n.ID == id {
					counted, done = n.Count, n.Note == proto.NoteDone
				}
			}
		}
	}
	if !done || counted != b.Goal.Count {
		t.Fatalf("her defeats counted %d of %d, done %v", counted, b.Goal.Count, done)
	}

	stepTo(s, ann, board)
	s.Events(who)
	s.Handle(who, proto.BountyAct{Act: proto.BountyClaim, ID: id})
	var claimed bool
	var paid []proto.Progress
	var found []proto.Found
	for _, e := range s.Events(who) {
		switch e := e.(type) {
		case proto.KeepNote:
			claimed = claimed || e.Note == proto.NoteClaimed
		case proto.Progress:
			paid = append(paid, e)
		case proto.Found:
			found = append(found, e)
		}
	}
	if !claimed || len(paid) != 1 || paid[0].For != proto.XPBounty || paid[0].XP != b.Reward.XP || len(found) != 1 {
		t.Fatalf("the claim: claimed %v, progress %+v, found %+v", claimed, paid, found)
	}
}

// A creature of a zone counts for each keeper once, for a friend near, and
// for no bounty of another zone or creature. In an Old world a zone's
// creatures count on nothing, as before.
func TestAZonesCreatureCountsOnItsBounties(t *testing.T) {
	t.Parallel()
	s, who := partyOfN(t, 2, Config{})
	day := int64(20000)
	s.clock = func() int64 { return day }
	ann, bo := s.at(who[0]), s.at(who[1])
	bo.pos = ann.pos
	for _, p := range []*player{ann, bo} {
		p.ledger = p.ledger.Today(day)
		for _, id := range []string{"bog_sweep", "bog_blobs", "bog_mages", "crags_sweep", "garden_sweep"} {
			p.ledger, _ = p.ledger.Take(id)
		}
	}
	s.countZoneDefeat([]*player{ann}, "bubbling_bog", "barf_blob")
	for _, p := range []*player{ann, bo} {
		for id, want := range map[string]int{"bog_sweep": 1, "bog_blobs": 1, "bog_mages": 0, "crags_sweep": 0, "garden_sweep": 0} {
			if tk, _ := p.ledger.Taken(id); tk.Count != want {
				t.Errorf("%s has %d on %s, want %d", p.name, tk.Count, id, want)
			}
		}
	}
	var old []string
	for _, b := range s.keepBounties().List {
		old = append(old, b.ID)
		if b.Goal.Zone != "" {
			t.Errorf("%s of an Old world is of a zone", b.ID)
		}
	}
	for day := int64(0); day < 60; day++ {
		if slices.ContainsFunc(s.offers(day), func(id string) bool { return !slices.Contains(old, id) }) {
			t.Fatalf("an Old world offers %v", s.offers(day))
		}
	}
}
