package build

import (
	"testing"

	"github.com/TysonLabs/emberkeep/internal/world"
)

func TestPickPieceFindsTheSmallCube(t *testing.T) {
	w := new(world.World)
	w.Set(10, 10, 10, world.Stone)
	// Straight down onto the middle of the block's top.
	hit, before, ok := PickPiece(w, [3]float64{10.55, 14, 10.55}, [3]float64{0, -1, 0}, 10)
	want := Piece{Cell: [3]int{10, 10, 10}, Sub: [3]int{4, 7, 4}}
	if !ok || hit != want {
		t.Fatalf("hit %v, %v, want %v", hit, ok, want)
	}
	if over := (Piece{Cell: [3]int{10, 11, 10}, Sub: [3]int{4, 0, 4}}); before != over {
		t.Errorf("before is %v, want %v", before, over)
	}
	// Through the empty part of a block that holds one piece.
	w.AddPiece(10, 11, 10, 0, 0, 0, world.Stone)
	if hit, _, _ = PickPiece(w, [3]float64{10.55, 14, 10.55}, [3]float64{0, -1, 0}, 10); hit != want {
		t.Errorf("the line stopped at %v, not on the block below", hit)
	}
	// And onto that one piece.
	hit, _, _ = PickPiece(w, [3]float64{10.05, 14, 10.05}, [3]float64{0, -1, 0}, 10)
	if one := (Piece{Cell: [3]int{10, 11, 10}}); hit != one {
		t.Errorf("hit %v, want the one piece %v", hit, one)
	}
	// Too short, no direction, starting inside, or not a number.
	for _, c := range []struct {
		from, dir [3]float64
		reach     float64
	}{
		{[3]float64{10.55, 14, 10.55}, [3]float64{0, -1, 0}, 2},
		{[3]float64{10.55, 14, 10.55}, [3]float64{}, 10},
		{[3]float64{10.55, 10.5, 10.55}, [3]float64{0, -1, 0}, 10},
		{[3]float64{10.55, 14, 10.55}, [3]float64{0, 1, 0}, 10},
	} {
		if _, _, ok := PickPiece(w, c.from, c.dir, c.reach); ok {
			t.Errorf("a line from %v along %v for %v found a piece", c.from, c.dir, c.reach)
		}
	}
}

func TestPlacePieceFollowsTheRules(t *testing.T) {
	w := new(world.World)
	p := Piece{Cell: [3]int{5, 5, 5}, Sub: [3]int{1, 1, 1}}
	none := func(x, y, z int) bool { return false }
	if e := PlacePieceIf(w, p, world.Brick, none); e.Changed != 0 {
		t.Error("a piece went onto land that may not be changed")
	}
	if e := PlacePieceIf(w, p, world.Water, nil); e.Changed != 0 {
		t.Error("a water piece was placed")
	}
	// A body over the piece keeps it out.
	body := Box{Min: [3]float64{5, 5, 5}, Max: [3]float64{5.2, 5.2, 5.2}}
	if e := PlacePieceIf(w, p, world.Brick, nil, body); e.Changed != 0 {
		t.Error("a piece was placed into a body")
	}
	// Beside the body, it goes in.
	beside := Box{Min: [3]float64{5.5, 5, 5}, Max: [3]float64{6, 6, 6}}
	e := PlacePieceIf(w, p, world.Brick, nil, beside)
	if e.Changed != 1 || len(e.Chunks) == 0 || !w.HasPiece(5, 5, 5, 1, 1, 1) {
		t.Fatalf("a piece beside a body was not placed: %+v", e)
	}
	if e := BreakPieceIf(w, p, none); e.Changed != 0 {
		t.Error("a piece was taken from land that may not be changed")
	}
	if e := BreakPieceIf(w, p, nil); e.Changed != 1 || w.At(5, 5, 5) != world.Air {
		t.Error("the piece was not taken")
	}
}

func TestThePieceThatMakesABlockFirmMayNotShutInABody(t *testing.T) {
	w := new(world.World)
	// Fill the bottom half but one piece: the next piece makes it firm.
	var last Piece
	for i := 0; i < world.AllPieces/2; i++ {
		sx, sz, sy := i%world.Parts, i/world.Parts%world.Parts, i/(world.Parts*world.Parts)
		p := Piece{Cell: [3]int{5, 5, 5}, Sub: [3]int{sx, sy, sz}}
		if i == world.AllPieces/2-1 {
			last = p
			break
		}
		w.AddPiece(5, 5, 5, sx, sy, sz, world.Stone)
	}
	// A body in the top half of the block: it does not touch the piece.
	body := Box{Min: [3]float64{5.6, 5.7, 5.6}, Max: [3]float64{6.4, 7.5, 6.4}}
	if CanPlacePiece(w, last, world.Stone, nil, body) {
		t.Error("the piece that makes the block firm was allowed round a body")
	}
	if !CanPlacePiece(w, last, world.Stone, nil) {
		t.Error("with nobody there the piece was refused")
	}
}
