package server

import (
	"bytes"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/world"
)

func TestTinyPiecesOnOwnLandOnly(t *testing.T) {
	t.Parallel()
	s := newServer(t, 2)
	ann, bob := join(t, s, "Ann"), join(t, s, "Bob")
	ann.hear()
	bob.hear()
	hers, his := own(s, 1), own(s, 2)
	// own gives a cell just above the ground; one higher is surely air.
	hers[1]++
	his[1]++

	if n := s.Handle(1, proto.PlacePiece{Cell: hers, Sub: [3]int{3, 0, 3}, Size: 1, Block: world.Brick}); n != 1 {
		t.Fatalf("a piece on her own land changed %d blocks", n)
	}
	ann.hear()
	bob.hear()
	if !bob.world.HasPiece(hers[0], hers[1], hers[2], 3, 0, 3) || bob.world.PartAt(hers[0], hers[1], hers[2]).Left() != 1 {
		t.Fatal("Bob does not see her piece")
	}
	// Another type into her brick block, a bad place in the grid, and land
	// that is not hers are all refused.
	for _, r := range []proto.Request{
		proto.PlacePiece{Cell: hers, Sub: [3]int{4, 0, 3}, Size: 1, Block: world.Stone},
		proto.PlacePiece{Cell: hers, Sub: [3]int{world.Parts, 0, 0}, Size: 1, Block: world.Brick},
		proto.PlacePiece{Cell: his, Sub: [3]int{0, 0, 0}, Size: 1, Block: world.Brick},
		proto.BreakPiece{Cell: hers, Sub: [3]int{0, 0, 0}, Size: 1},
	} {
		if n := s.Handle(1, r); n != 0 {
			t.Errorf("%#v changed %d blocks", r, n)
		}
	}
	// Bob may not take her piece.
	if n := s.Handle(2, proto.BreakPiece{Cell: hers, Sub: [3]int{3, 0, 3}, Size: 1}); n != 0 {
		t.Error("Bob took a piece from her land")
	}
	// A refused request sends the game the true chunk, so a copy that
	// added the piece itself is put right.
	ann.world.AddPiece(his[0], his[1], his[2], 0, 0, 0, world.Brick)
	s.Handle(1, proto.PlacePiece{Cell: his, Sub: [3]int{0, 0, 0}, Size: 1, Block: world.Brick})
	ann.hear() // checks her copy against the server's
	bob.hear()

	// The piece is kept when the world is saved and loaded.
	var saved bytes.Buffer
	if _, err := s.Snapshot().WriteTo(&saved); err != nil {
		t.Fatal(err)
	}
	loaded, err := Load(bytes.NewReader(saved.Bytes()), 0)
	if err != nil {
		t.Fatal(err)
	}
	if !loaded.World().Same(s.World()) || !loaded.World().HasPiece(hers[0], hers[1], hers[2], 3, 0, 3) {
		t.Error("the piece was not saved")
	}

	if n := s.Handle(1, proto.BreakPiece{Cell: hers, Sub: [3]int{3, 0, 3}, Size: 1}); n != 1 {
		t.Fatalf("taking her piece changed %d blocks", n)
	}
	ann.hear()
	bob.hear()
	if bob.world.At(hers[0], hers[1], hers[2]) != world.Air {
		t.Error("her last piece taken, the block is not air")
	}
}
