package server

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// TestTravelFromAnywhere: the training grounds and the workshop are reached
// from anywhere on the land (protocol 9), and straight from each other, and
// home is where she left the land.
func TestTravelFromAnywhere(t *testing.T) {
	t.Parallel()
	s := newServer(t, 1)
	ann := join(t, s, "Ann")
	ann.hear()
	far := atHearth(s, ann.who)
	far[0] += 3 * HearthReach
	s.Handle(ann.who, proto.Moved{Pos: far, Yaw: 1})
	s.Events(ann.who)

	s.Handle(ann.who, proto.Travel{To: proto.Workshop})
	if e, _ := entered(t, s, ann.who, s.Workshop(ann.who)); e.World != proto.Workshop {
		t.Fatalf("from far from her hearth she was told %+v", e)
	}
	// Not to her workshop again.
	s.Handle(ann.who, proto.Travel{To: proto.Workshop})
	if len(s.Events(ann.who)) != 0 {
		t.Error("she went to the workshop she is in")
	}
	s.Handle(ann.who, proto.Travel{To: proto.Grounds})
	if e, _ := entered(t, s, ann.who, s.Grounds()); e.World != proto.Grounds {
		t.Fatalf("from her workshop she was told %+v", e)
	}
	s.Handle(ann.who, proto.Travel{To: proto.Grounds})
	if len(s.Events(ann.who)) != 0 {
		t.Error("she went to the grounds she is in")
	}
	s.Handle(ann.who, proto.Travel{To: proto.Workshop})
	entered(t, s, ann.who, s.Workshop(ann.who))
	// Home, after two other worlds, is where she left the land.
	s.Handle(ann.who, proto.Travel{To: proto.Land})
	e, _ := entered(t, s, ann.who, s.World())
	if e.World != proto.Land || math.Abs(e.At[0]-far[0]) > 1e-9 || math.Abs(e.At[2]-far[2]) > 1e-9 || e.Yaw != 1 {
		t.Fatalf("home she was told %+v, she left at %v", e, far)
	}
}

// TestPieceSizes: PlacePiece and BreakPiece take a cube of 1, 2 or 4 small
// cubes on each side, lined up, and no other size.
func TestPieceSizes(t *testing.T) {
	t.Parallel()
	s := newServer(t, 1)
	ann := join(t, s, "Ann")
	ann.hear()
	hers := own(s, 1)
	hers[1]++
	for _, size := range []int{0, 3, 8, -1} {
		if n := s.Handle(1, proto.PlacePiece{Cell: hers, Sub: [3]int{0, 0, 0}, Size: size, Block: world.Brick}); n != 0 {
			t.Errorf("size %d changed %d blocks", size, n)
		}
	}
	ann.hear()
	if n := s.Handle(1, proto.PlacePiece{Cell: hers, Sub: [3]int{5, 1, 6}, Size: 4, Block: world.Brick}); n != 1 {
		t.Fatalf("a 1/2 cube changed %d blocks", n)
	}
	ann.hear()
	part := s.World().PartAt(hers[0], hers[1], hers[2])
	if part == nil || part.Left() != 64 || !part.Has(4, 0, 4) || !part.Has(7, 3, 7) {
		t.Fatal("the 1/2 cube is not the lined-up corner of the block")
	}
	if n := s.Handle(1, proto.BreakPiece{Cell: hers, Sub: [3]int{7, 3, 7}, Size: 2}); n != 1 {
		t.Fatalf("a 1/4 break changed %d blocks", n)
	}
	// A Part never changes: the edit stored a new one.
	if part = s.World().PartAt(hers[0], hers[1], hers[2]); part == nil || part.Left() != 56 {
		t.Fatalf("a 1/4 break left %+v, want 56 pieces", part)
	}
	ann.hear()
}
