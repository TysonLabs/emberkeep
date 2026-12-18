package world

import "testing"

func TestAddPieceStartsABlockInTheAir(t *testing.T) {
	w := new(World)
	if !w.AddPiece(10, 20, 30, 1, 2, 3, Brick) {
		t.Fatal("a piece was not added to air")
	}
	if w.At(10, 20, 30) != Brick {
		t.Fatalf("the block is %v, want brick", w.At(10, 20, 30))
	}
	p := w.PartAt(10, 20, 30)
	if p == nil || p.Left() != 1 || !p.Has(1, 2, 3) || p.Has(0, 0, 0) {
		t.Fatalf("the block holds %v, want just the one piece", p)
	}
	if w.Covers(10, 20, 30) {
		t.Error("a block of one piece hides what is behind it")
	}
	if w.AddPiece(10, 20, 30, 1, 2, 3, Brick) {
		t.Error("the same piece was added twice")
	}
	if w.AddPiece(10, 20, 30, 0, 0, 0, Stone) {
		t.Error("a stone piece went into a brick block")
	}
	if !w.AddPiece(10, 20, 30, 0, 0, 0, Brick) || w.PartAt(10, 20, 30).Left() != 2 {
		t.Error("a second brick piece was not added")
	}
}

func TestAddPieceRefusals(t *testing.T) {
	w := new(World)
	w.Set(5, 5, 5, Stone)
	w.Set(6, 5, 5, Water)
	for _, c := range []struct {
		name       string
		x, y, z    int
		sx, sy, sz int
		b          BlockID
	}{
		{"into a whole block", 5, 5, 5, 0, 0, 0, Stone},
		{"into water", 6, 5, 5, 0, 0, 0, Stone},
		{"of water", 7, 5, 5, 0, 0, 0, Water},
		{"of air", 7, 5, 5, 0, 0, 0, Air},
		{"of an unknown type", 7, 5, 5, 0, 0, 0, BlockID(250)},
		{"outside its block", 7, 5, 5, Parts, 0, 0, Stone},
		{"at a negative place", 7, 5, 5, 0, -1, 0, Stone},
		{"outside the world", -1, 5, 5, 0, 0, 0, Stone},
	} {
		if w.AddPiece(c.x, c.y, c.z, c.sx, c.sy, c.sz, c.b) {
			t.Errorf("a piece was added %s", c.name)
		}
	}
	if w.At(6, 5, 5) != Water || w.At(7, 5, 5) != Air || w.PartAt(5, 5, 5) != nil {
		t.Error("a refused piece changed the world")
	}
}

func TestEveryPieceMakesAWholeBlock(t *testing.T) {
	w := new(World)
	n := 0
	for sy := 0; sy < Parts; sy++ {
		for sz := 0; sz < Parts; sz++ {
			for sx := 0; sx < Parts; sx++ {
				if !w.AddPiece(3, 4, 5, sx, sy, sz, Planks) {
					t.Fatalf("piece %d was not added", n)
				}
				n++
			}
		}
	}
	if w.At(3, 4, 5) != Planks || w.PartAt(3, 4, 5) != nil || !w.Covers(3, 4, 5) {
		t.Fatal("a block with every piece is not a whole block")
	}
	whole := new(World)
	whole.Set(3, 4, 5, Planks)
	if !w.Same(whole) {
		t.Error("a block built from pieces differs from a placed one")
	}
}

func TestTakePieceDownToAir(t *testing.T) {
	w := new(World)
	w.AddPiece(1, 1, 1, 4, 4, 4, Sand)
	w.AddPiece(1, 1, 1, 4, 5, 4, Sand)
	if w.TakePiece(1, 1, 1, 0, 0, 0) {
		t.Error("a piece that is not there was taken")
	}
	if !w.TakePiece(1, 1, 1, 4, 4, 4) || w.PartAt(1, 1, 1).Left() != 1 {
		t.Fatal("a piece was not taken")
	}
	if !w.TakePiece(1, 1, 1, 4, 5, 4) || w.At(1, 1, 1) != Air || w.PartAt(1, 1, 1) != nil {
		t.Fatal("a block with no pieces left is not air")
	}
	// From a whole block, a take leaves every other piece.
	w.Set(2, 2, 2, Stone)
	if !w.TakePiece(2, 2, 2, 7, 7, 7) || w.PartAt(2, 2, 2).Left() != AllPieces-1 {
		t.Error("taking one piece from a whole block did not leave the rest")
	}
}

func TestFirmAtHalfThePieces(t *testing.T) {
	w := new(World)
	w.Set(0, 0, 0, Stone)
	if !w.Firm(0, 0, 0) || w.Firm(1, 0, 0) {
		t.Fatal("a whole block is not firm, or air is")
	}
	w.Set(1, 0, 0, Water)
	if w.Firm(1, 0, 0) {
		t.Error("water is firm")
	}
	// Fill a block one piece at a time: firm from half of them on.
	for i := 0; i < AllPieces; i++ {
		sx, sz, sy := i%Parts, i/Parts%Parts, i/(Parts*Parts)
		w.AddPiece(2, 0, 0, sx, sy, sz, Brick)
		if want := 2*(i+1) >= AllPieces; w.Firm(2, 0, 0) != want {
			t.Fatalf("with %d pieces, firm is %v", i+1, !want)
		}
	}
}

func TestAPieceBuiltBlockSurvivesTheCodec(t *testing.T) {
	w := new(World)
	w.AddPiece(33, 34, 35, 0, 7, 2, Leaves)
	data := w.AppendChunk(nil, 1, 1, 1)
	got := new(World)
	if err := got.LoadChunk(1, 1, 1, data); err != nil {
		t.Fatal(err)
	}
	if !got.Same(w) || !got.HasPiece(33, 34, 35, 0, 7, 2) || got.HasPiece(33, 34, 35, 0, 0, 0) {
		t.Error("a block of one piece changed in the codec")
	}
}
