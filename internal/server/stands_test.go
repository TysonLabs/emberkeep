package server

import (
	"bytes"
	"slices"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/build"
	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/fitting"
	"github.com/TysonLabs/emberkeep/internal/gear"
	"github.com/TysonLabs/emberkeep/internal/loot"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/world"
)

var fineStand = world.Fitting{ID: fitting.ArmourStand, At: [3]uint8{8, 0, 8}, Turn: 1}

// bogHelm is a spare piece.
var bogHelm = gear.Piece{Slot: loot.Helm, Tier: loot.BogHide, Rarity: loot.Epic, Numbers: loot.Numbers{Defense: 9}}

// putStand places a stand at a block, and gives its place.
func putStand(t *testing.T, s *Server, who int, at [3]int) gear.Place {
	t.Helper()
	if s.Handle(who, proto.PlaceFitting{Cell: at, Fitting: fineStand}) != 1 {
		t.Fatal("the stand was not placed")
	}
	return gear.Place{Home: at, Fitting: fineStand}
}

// dress puts a piece on a stand, and fails when it is refused.
func dress(t *testing.T, s *Server, who int, at gear.Place, piece uint32) {
	t.Helper()
	s.Events(who)
	s.Handle(who, proto.StandAct{Do: proto.StandShow, At: at, Piece: piece})
	if g := lastGear(t, s, who); g.Refused != proto.Kept || g.Act != proto.ActStand || !g.Kit.OnStand(piece) {
		t.Fatalf("showing piece %d: act %v, refused %v, stands %+v", piece, g.Act, g.Refused, g.Kit.Stands)
	}
}

func standsIn(events []proto.Event) (out []proto.Stand) {
	for _, e := range events {
		if st, ok := e.(proto.Stand); ok {
			out = append(out, st)
		}
	}
	return out
}

func isBare(e proto.Stand) bool {
	return e.Gear == [loot.Slots]gear.Shown{} && e.Weapon == progress.NoWeapon
}

// Everyone sees what a stand shows, also who joins later, and nobody but its
// owner changes it.
func TestAStandIsSeenByAllAndDressedByItsOwner(t *testing.T) {
	t.Parallel()
	s := newServer(t, 3)
	ann, bob := join(t, s, "Ann"), join(t, s, "Bob")
	at := putStand(t, s, ann.who, own(s, ann.who))
	helm := give(s, ann.who, bogHelm)
	bow := give(s, ann.who, gear.Piece{Slot: loot.MainHand, Line: gear.Ranged, Type: progress.Bow})
	pass(s, 0.05)
	s.Events(bob.who)

	dress(t, s, ann.who, at, helm)
	dress(t, s, ann.who, at, bow)
	pass(s, 0.05)
	want := proto.Stand{Who: ann.who, At: at, Weapon: progress.Bow}
	want.Gear[loot.Helm].Tier = loot.BogHide
	if got := standsIn(s.Events(bob.who)); !slices.Equal(got, []proto.Stand{want}) {
		t.Fatalf("Bob was told %+v, want %+v", got, want)
	}
	pass(s, 0.05)
	if got := standsIn(s.Events(bob.who)); len(got) != 0 {
		t.Errorf("Bob was told again: %+v", got)
	}
	s.Leave(ann.who)
	if got := standsIn(joinEvents(t, s, "Cat")); !slices.Equal(got, []proto.Stand{want}) {
		t.Errorf("Cat was told %+v, want %+v", got, want)
	}

	his := give(s, bob.who, bogHelm)
	for name, r := range map[string]proto.StandAct{
		"puts on":    {Do: proto.StandShow, At: at, Piece: his},
		"takes off":  {Do: proto.StandTake, At: at, Piece: helm},
		"clears":     {Do: proto.StandClear, At: at},
		"no such do": {Do: proto.StandDos, At: at},
	} {
		s.Events(bob.who)
		s.Handle(bob.who, r)
		if g := lastGear(t, s, bob.who); g.Refused != proto.NotThat || len(g.Kit.Stands) != 0 {
			t.Errorf("Bob %s: refused %v, stands %+v", name, g.Refused, g.Kit.Stands)
		}
	}
	if k := s.players[ann.who-1].kit; !k.OnStand(helm) || !k.OnStand(bow) {
		t.Errorf("Ann's stands are %+v", k.Stands)
	}
}

// The server believes nothing of a request: the stand must be there, be a
// stand, and the piece spare and on that stand. Not in a fight either.
func TestWhatAStandRefuses(t *testing.T) {
	t.Parallel()
	s := newServer(t, 1)
	ann := join(t, s, "Ann")
	cell := own(s, ann.who)
	at := putStand(t, s, ann.who, cell)
	barrel := [3]int{cell[0] + 2, cell[1], cell[2]}
	if s.Handle(ann.who, proto.PlaceFitting{Cell: barrel, Fitting: fineBarrel}) != 1 {
		t.Fatal("the barrel was not placed")
	}
	helm := give(s, ann.who, bogHelm)
	turned := at
	turned.Fitting.Turn = 2
	for name, r := range map[string]proto.StandAct{
		"a barrel":            {At: gear.Place{Home: barrel, Fitting: fineBarrel}, Piece: helm},
		"a stand not there":   {At: gear.Place{Home: barrel, Fitting: fineStand}, Piece: helm},
		"a stand turned":      {At: turned, Piece: helm},
		"out of the world":    {At: gear.Place{Home: [3]int{-1, 0, 0}, Fitting: fineStand}, Piece: helm},
		"no piece":            {At: at, Piece: 9999},
		"a worn piece":        {At: at, Piece: s.at(ann.who).kit.Worn[loot.Chest]},
		"take what is not on": {Do: proto.StandTake, At: at, Piece: helm},
	} {
		s.Events(ann.who)
		s.Handle(ann.who, r)
		if g := lastGear(t, s, ann.who); g.Refused != proto.NotThat || len(g.Kit.Stands) != 0 {
			t.Errorf("%s: refused %v, stands %+v", name, g.Refused, g.Kit.Stands)
		}
	}
	show := proto.StandAct{At: at, Piece: helm}
	s.Handle(ann.who, proto.Stance{Fighting: true})
	s.Handle(ann.who, proto.Strike{})
	s.Events(ann.who)
	s.Handle(ann.who, show)
	if g := lastGear(t, s, ann.who); g.Refused != proto.NotFighting {
		t.Errorf("in a fight: %v", g.Refused)
	}
	pass(s, combat.SwordAndShield.Skills[0].Act.HitTime()+0.05)
	dress(t, s, ann.who, at, helm)
	dress(t, s, ann.who, at, helm) // a request that comes twice
	s.Handle(ann.who, proto.BreakDown{Piece: helm})
	if g := lastGear(t, s, ann.who); g.Refused != proto.NotThat || !g.Kit.OnStand(helm) {
		t.Errorf("salvage of a shown piece: %v", g.Refused)
	}
	s.Handle(ann.who, proto.StandAct{Do: proto.StandTake, At: at, Piece: helm})
	if g := lastGear(t, s, ann.who); g.Refused != proto.Kept || g.Kit.OnStand(helm) {
		t.Errorf("taking it off: %v", g.Refused)
	}
	dress(t, s, ann.who, at, helm)
	s.Handle(ann.who, proto.StandAct{Do: proto.StandClear, At: at})
	if g := lastGear(t, s, ann.who); g.Refused != proto.Kept || len(g.Kit.Stands) != 0 {
		t.Errorf("clearing it: %v, %+v", g.Refused, g.Kit.Stands)
	}
}

// Whatever way a stand goes, its pieces are back in the pack, over its size
// too, also for an owner who is away; and when it is put back it is bare.
func TestAStandThatGoesGivesEverythingBack(t *testing.T) {
	t.Parallel()
	for name, way := range map[string]struct {
		gone, back func(s *Server, who int, at gear.Place)
		away       bool
	}{
		"taken": {gone: func(s *Server, who int, at gear.Place) {
			s.Handle(who, proto.TakeFitting{Cell: at.Home, Fitting: at.Fitting})
		}, back: func(s *Server, who int, at gear.Place) {
			s.Handle(who, proto.PlaceFitting{Cell: at.Home, Fitting: at.Fitting})
		}},
		"broken and undone": {gone: func(s *Server, who int, at gear.Place) {
			s.Handle(who, proto.EditStep{})
			s.Handle(who, proto.Break{Cell: at.Home, Size: 1})
		}, back: func(s *Server, who int, at gear.Place) { s.Handle(who, proto.Undo{}) }},
		"undone and done again": {gone: func(s *Server, who int, at gear.Place) {
			s.Handle(who, proto.Undo{})
		}, back: func(s *Server, who int, at gear.Place) { s.Handle(who, proto.Redo{}) }},
		"cleared while the owner is away": {gone: func(s *Server, who int, at gear.Place) {
			s.world.ClearFittings(at.Home[0], at.Home[1], at.Home[2])
		}, back: func(s *Server, who int, at gear.Place) {
			s.world.AddFitting(at.Home[0], at.Home[1], at.Home[2], at.Fitting)
		}, away: true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			s := newServer(t, 2)
			ann, bob := join(t, s, "Ann"), join(t, s, "Bob")
			at := putStand(t, s, ann.who, own(s, ann.who))
			helm := give(s, ann.who, bogHelm)
			boots := give(s, ann.who, gear.Piece{Slot: loot.Boots, Tier: loot.BogHide})
			dress(t, s, ann.who, at, helm)
			dress(t, s, ann.who, at, boots)
			for len(s.players[ann.who-1].kit.Pack()) < s.gearTuning().PackSize {
				give(s, ann.who, gear.Piece{Slot: loot.Helm, Line: gear.Melee})
			}
			all := len(s.players[ann.who-1].kit.Pieces)
			pass(s, 0.05)
			if way.away {
				s.Leave(ann.who)
			}
			s.Events(bob.who)
			s.Snapshot()

			way.gone(s, ann.who, at)
			if s.isStand(at) {
				t.Fatal("the stand is still there")
			}
			pass(s, 0.05)
			k := s.players[ann.who-1].kit
			if len(k.Stands) != 0 || len(k.Pieces) != all || len(k.Pack()) != s.gearTuning().PackSize+2 || !s.Changed() {
				t.Errorf("%d pieces of %d, %d in the pack, stands %+v, to save %v", len(k.Pieces), all, len(k.Pack()), k.Stands, s.Changed())
			}
			if got := standsIn(s.Events(bob.who)); len(got) != 1 || !isBare(got[0]) || got[0].At != at {
				t.Errorf("Bob was told %+v, want a bare stand", got)
			}
			if !way.away {
				if g := lastGear(t, s, ann.who); !g.Kit.Equal(k) {
					t.Error("Ann was not told her gear")
				}
			}
			way.back(s, ann.who, at)
			if !s.isStand(at) {
				t.Fatal("the stand did not come back")
			}
			pass(s, 0.05)
			if k := s.players[ann.who-1].kit; len(k.Stands) != 0 || len(k.Pieces) != all {
				t.Errorf("a stand that is put back has gear on: %+v", k.Stands)
			}
		})
	}
}

// A copy of a dressed stand is an empty stand, and the first keeps its gear.
func TestACopyOfAStandIsEmpty(t *testing.T) {
	t.Parallel()
	s := newServer(t, 1)
	ann := join(t, s, "Ann")
	at := putStand(t, s, ann.who, own(s, ann.who))
	helm := give(s, ann.who, bogHelm)
	dress(t, s, ann.who, at, helm)
	pass(s, 0.05)
	all := len(s.at(ann.who).kit.Pieces)

	chunk := [3]int{at.Home[0] / world.ChunkSize, at.Home[1] / world.ChunkSize, at.Home[2] / world.ChunkSize}
	shape, err := build.ReadBlueprint(build.TakeBox(s.world, chunk, at.Home, [3]int{at.Home[0] + 1, at.Home[1] + 1, at.Home[2] + 1}))
	if err != nil || shape == nil || shape.Fittings != 1 {
		t.Fatalf("the copy is %+v, %v", shape, err)
	}
	s.at(ann.who).clipboard = shape
	to := [3]int{at.Home[0] + 2, at.Home[1], at.Home[2]}
	if s.Handle(ann.who, proto.Stamp{Slot: build.Clipboard, At: to}) == 0 {
		t.Fatal("the copy was not placed")
	}
	pass(s, 0.05)
	if n := s.world.CountFittings(at.Home, [3]int{to[0] + 1, to[1] + 1, to[2] + 1}); n != 2 {
		t.Fatalf("there are %d stands, want 2", n)
	}
	k := s.at(ann.who).kit
	if len(k.Stands) != 1 || k.Stands[0].Place != at || len(k.Pieces) != all {
		t.Errorf("after a copy the stands are %+v, of %d pieces", k.Stands, len(k.Pieces))
	}
}

// A saved world has its stands dressed. One that is not there when it is
// loaded, with its owner away, gives its pieces back.
func TestStandsAreSaved(t *testing.T) {
	t.Parallel()
	s := newServer(t, 1)
	ann := join(t, s, "Ann")
	at := putStand(t, s, ann.who, own(s, ann.who))
	helm := give(s, ann.who, bogHelm)
	dress(t, s, ann.who, at, helm)
	load := func() *Server {
		t.Helper()
		var buf bytes.Buffer
		if _, err := s.Snapshot().WriteTo(&buf); err != nil {
			t.Fatal(err)
		}
		l, err := Load(&buf, 1)
		if err != nil {
			t.Fatal(err)
		}
		pass(l, 0.05)
		return l
	}
	l := load()
	if !l.players[0].kit.OnStand(helm) {
		t.Errorf("after loading the stands are %+v", l.players[0].kit.Stands)
	}
	if got := standsIn(joinEvents(t, l, "Ann")); len(got) != 1 || got[0].At != at {
		t.Errorf("after loading Ann is told %+v", got)
	}
	s.world.ClearFittings(at.Home[0], at.Home[1], at.Home[2])
	l = load()
	if k := l.players[0].kit; len(k.Stands) != 0 {
		t.Errorf("a stand that is not in the world has %+v", k.Stands)
	} else if _, ok := k.Piece(helm); !ok {
		t.Error("the helm is lost")
	}
}

// The most stands with gear on is the keeper's own count.
func TestTheMostStandsWithGearOn(t *testing.T) {
	t.Parallel()
	s := newServer(t, 1)
	ann := join(t, s, "Ann")
	cell := own(s, ann.who)
	for i := range gear.MaxStands + 1 {
		at := putStand(t, s, ann.who, [3]int{cell[0], cell[1] + 4*i, cell[2]})
		id := give(s, ann.who, bogHelm)
		if i < gear.MaxStands {
			dress(t, s, ann.who, at, id)
			continue
		}
		s.Events(ann.who)
		s.Handle(ann.who, proto.StandAct{At: at, Piece: id})
		if g := lastGear(t, s, ann.who); g.Refused != proto.StandsFull || len(g.Kit.Stands) != gear.MaxStands {
			t.Errorf("one more: refused %v, %d stands", g.Refused, len(g.Kit.Stands))
		}
	}
}
