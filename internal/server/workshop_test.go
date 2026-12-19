package server

import (
	"testing"

	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/workshop"
	"github.com/TysonLabs/emberkeep/internal/world"
)

func TestAWorkshopIsTheOwnersAlone(t *testing.T) {
	s := newServer(t, 2)
	ann, bob := join(t, s, "Ann"), join(t, s, "Bob")
	ann.hear()
	bob.hear()
	land := s.World()

	// Not from away from the hearth.
	far := atHearth(s, ann.who)
	far[0] += 3 * HearthReach
	s.Handle(ann.who, proto.Moved{Pos: far, Yaw: 1})
	s.Handle(ann.who, proto.Travel{To: proto.Workshop})
	if s.at(ann.who).in != proto.Land {
		t.Fatal("she went to her workshop from away from her hearth")
	}
	stood := atHearth(s, ann.who)
	s.Events(ann.who)
	bob.hear()
	s.Handle(ann.who, proto.Travel{To: proto.Workshop})
	e, _ := entered(t, s, ann.who, s.Workshop(ann.who))
	if e.World != proto.Workshop || e.At != workshop.Start {
		t.Fatalf("she was told %+v", e)
	}
	bob.take(s.Events(bob.who))
	if _, seen := bob.others[ann.who]; seen {
		t.Error("Bob still sees her on the land")
	}

	// She builds in the room, with every brush, and not outside it.
	in := [3]int{workshop.Min + 3, workshop.Floor, workshop.Min + 3}
	if n := s.Handle(ann.who, proto.Place{Cell: in, Size: 2, Block: world.Brick}); n != 8 {
		t.Fatalf("a group of 8 in the room changed %d", n)
	}
	if n := s.Handle(ann.who, proto.PlacePiece{Cell: [3]int{in[0], in[1] + 2, in[2]}, Sub: [3]int{1, 0, 1}, Block: world.Stone}); n != 1 {
		t.Fatalf("a piece in the room changed %d", n)
	}
	for _, r := range []proto.Request{
		proto.Break{Cell: [3]int{in[0], workshop.Floor - 1, in[2]}, Size: 1}, // the floor
		proto.Place{Cell: [3]int{workshop.Min - 1, workshop.Floor, in[2]}, Size: 1, Block: world.Brick},
		proto.Place{Cell: [3]int{in[0], workshop.Floor + workshop.Height, in[2]}, Size: 1, Block: world.Brick},
	} {
		if n := s.Handle(ann.who, r); n != 0 {
			t.Errorf("%#v outside the room changed %d", r, n)
		}
	}
	if w := s.Workshop(ann.who); w.At(in[0], in[1], in[2]) != world.Brick || land.At(in[0], in[1], in[2]) == world.Brick && land == w {
		t.Fatal("the brick is not in her workshop")
	}
	// Bob is told nothing of it, and his land is untouched.
	if evs := s.Events(bob.who); len(evs) != 0 {
		t.Errorf("Bob was told %d things of her workshop", len(evs))
	}
	if s.dirty {
		// Snapshot clears dirty; only the land is saved.
		s.Snapshot()
	}
	s.Handle(ann.who, proto.Place{Cell: [3]int{in[0] + 4, in[1], in[2]}, Size: 1, Block: world.Brick})
	if s.dirty {
		t.Error("building in a workshop marked the land to be saved")
	}

	// Home again, where she stood; the workshop is kept for next time.
	s.Events(ann.who) // the chunks of what she built
	s.Handle(ann.who, proto.Travel{To: proto.Grounds})
	if s.at(ann.who).in == proto.Grounds {
		t.Fatal("she went from her workshop to the grounds")
	}
	s.Handle(ann.who, proto.Travel{To: proto.Land})
	if e, _ := entered(t, s, ann.who, land); e.World != proto.Land || e.At != stood {
		t.Fatalf("home at %v, she stood at %v", e.At, stood)
	}
	s.Handle(ann.who, proto.Travel{To: proto.Workshop})
	entered(t, s, ann.who, s.Workshop(ann.who))
	if s.Workshop(ann.who).At(in[0], in[1], in[2]) != world.Brick {
		t.Error("her workshop was not kept")
	}

	// Bob's own workshop is another, empty one; they never meet there.
	atHearth(s, bob.who)
	s.Events(bob.who) // Ann's coming and going on the land
	s.Handle(bob.who, proto.Travel{To: proto.Workshop})
	_, rest := entered(t, s, bob.who, s.Workshop(bob.who))
	for _, ev := range rest {
		if pl, ok := ev.(proto.Player); ok && pl.Who == ann.who {
			t.Error("Bob met her in his workshop")
		}
	}
	if s.Workshop(bob.who).At(in[0], in[1], in[2]) != world.Air {
		t.Error("Bob's workshop holds her brick")
	}
	if evs := s.Events(ann.who); len(evs) != 0 {
		t.Errorf("she was told %d things when Bob came to his workshop", len(evs))
	}

	// A player who leaves in the workshop comes back on the land.
	s.Leave(ann.who)
	if p := s.players[ann.who-1]; p.in != proto.Land || p.pos != stood {
		t.Errorf("after leaving she is in %d at %v", p.in, p.pos)
	}
}
