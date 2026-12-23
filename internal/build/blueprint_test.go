package build

import (
	"testing"

	"github.com/TysonLabs/emberkeep/internal/world"
)

// lShape is a blueprint built in a chunk at (1, 1, 1): a stone block, and
// beside it on +x a block of brick with one piece only, at its +x, low-z
// corner. Its box is 2 wide on x, 1 deep, 1 high.
func lShape(t *testing.T) *Shape {
	t.Helper()
	w := new(world.World)
	base := world.ChunkSize
	w.Set(base+5, base+3, base+9, world.Stone)
	w.AddPiece(base+6, base+3, base+9, 7, 0, 0, world.Brick)
	data := TakeBlueprint(w, [3]int{1, 1, 1})
	if data == nil {
		t.Fatal("a chunk with blocks gave no blueprint")
	}
	s, err := ReadBlueprint(data)
	if err != nil || s == nil {
		t.Fatalf("the blueprint does not read back: %v", err)
	}
	return s
}

func TestABlueprintReadsBack(t *testing.T) {
	s := lShape(t)
	if s.Lo != [3]int{5, 3, 9} || s.Hi != [3]int{7, 4, 10} || s.Blocks != 2 {
		t.Errorf("box %v to %v with %d blocks", s.Lo, s.Hi, s.Blocks)
	}
	if s.Size(0) != [3]int{2, 1, 1} || s.Size(1) != [3]int{1, 1, 2} {
		t.Errorf("sizes %v and %v", s.Size(0), s.Size(1))
	}
	if empty := TakeBlueprint(new(world.World), [3]int{1, 1, 1}); empty != nil {
		t.Error("an empty chunk gave a blueprint")
	}
	if s, err := ReadBlueprint(new(world.World).AppendChunk(nil, 0, 0, 0)); s != nil || err != nil {
		t.Errorf("an empty chunk's bytes read as %v, %v", s, err)
	}
	if _, err := ReadBlueprint([]byte{1, 2, 3}); err == nil {
		t.Error("bytes that are no chunk were read")
	}
}

func TestStampCopiesTheShape(t *testing.T) {
	s := lShape(t)
	w := new(world.World)
	at := [3]int{100, 20, 100}
	e := Stamp(w, s, Copy{At: at}, Rules{})
	// 2 wide: the middle leans low, so the stone is at x-1 and the brick at x.
	if e.Changed != 2 || w.At(99, 20, 100) != world.Stone || w.At(100, 20, 100) != world.Brick {
		t.Fatalf("stamped %d: %v %v", e.Changed, w.At(99, 20, 100), w.At(100, 20, 100))
	}
	if p := w.PartAt(100, 20, 100); p == nil || p.Left() != 1 || !p.Has(7, 0, 0) {
		t.Error("the brick piece was not copied as it was")
	}
}

func TestStampTurnsBlocksAndPiecesTogether(t *testing.T) {
	s := lShape(t)
	w := new(world.World)
	at := [3]int{100, 20, 100}
	// A quarter turn: +x goes to +z, and +z to -x.
	if e := Stamp(w, s, Copy{At: at, Turn: 1}, Rules{}); e.Changed != 2 {
		t.Fatalf("stamped %d", e.Changed)
	}
	if w.At(100, 20, 99) != world.Stone || w.At(100, 20, 100) != world.Brick {
		t.Fatalf("turned: %v at z 99, %v at z 100", w.At(100, 20, 99), w.At(100, 20, 100))
	}
	// The piece was at the +x, low-z corner: now it is at +z, high x.
	if p := w.PartAt(100, 20, 100); p == nil || !p.Has(7, 0, 7) || p.Left() != 1 {
		t.Error("the piece did not turn with its block")
	}
	// Four quarter turns are none.
	a, b := new(world.World), new(world.World)
	Stamp(a, s, Copy{At: at}, Rules{})
	Stamp(b, s, Copy{At: at, Turn: 4}, Rules{})
	if !a.Same(b) {
		t.Error("a turn of 4 is not a turn of 0")
	}
}

func TestUndoKeepsAPlacedBlockWhosePiecesChanged(t *testing.T) {
	s := lShape(t)
	w := new(world.World)
	at := [3]int{100, 20, 100}
	_, placed := StampPlaced(w, s, Copy{At: at}, Rules{})
	stone := Piece{Cell: [3]int{99, 20, 100}, Sub: [3]int{0, 0, 0}}
	if e := BreakPieceIf(w, stone, nil); e.Changed != 1 {
		t.Fatalf("changed %d pieces after the stamp", e.Changed)
	}
	if e := placed.Back(w, Rules{}); e.Changed != 1 {
		t.Fatalf("unplaced %d blocks, want only the unchanged block", e.Changed)
	}
	if w.At(stone.Cell[0], stone.Cell[1], stone.Cell[2]) != world.Stone || w.PartAt(stone.Cell[0], stone.Cell[1], stone.Cell[2]) == nil {
		t.Error("undo removed the copied block that was chipped after placement")
	}
	if w.At(100, 20, 100) != world.Air {
		t.Error("undo kept the copied block that had not changed")
	}
}

func TestStampKeepsTheRules(t *testing.T) {
	s := lShape(t)
	at := [3]int{100, 20, 100}

	// A block already there is kept, and the rest is placed.
	w := new(world.World)
	w.Set(99, 20, 100, world.Dirt)
	plan := StampPlan(w, s, Copy{At: at}, Rules{})
	if e := Stamp(w, s, Copy{At: at}, Rules{}); e.Changed != 1 || w.At(99, 20, 100) != world.Dirt || len(plan.Cells) != 1 || len(plan.Barred) != 1 {
		t.Errorf("over dirt: stamped %d, planned %v and barred %v", e.Changed, plan.Cells, plan.Barred)
	}

	// Land that may not be changed is left.
	w = new(world.World)
	notHere := func(x, y, z int) bool { return x != 99 }
	if e := Stamp(w, s, Copy{At: at}, Rules{May: notHere}); e.Changed != 1 || w.At(99, 20, 100) != world.Air {
		t.Error("a block went onto land that may not be changed")
	}

	// A body keeps out the whole stone and the single brick piece too: a
	// body meets pieces one by one, so a piece in it would hold it fast.
	w = new(world.World)
	body := Box{Min: [3]float64{99.2, 20, 99.2}, Max: [3]float64{100.8, 23, 100.8}}
	if e := Stamp(w, s, Copy{At: at}, Rules{KeepOut: []Box{body}}); e.Changed != 0 || w.At(99, 20, 100) != world.Air || w.At(100, 20, 100) != world.Air {
		t.Errorf("with a body there: %v, %v", w.At(99, 20, 100), w.At(100, 20, 100))
	}
	// Beside the body both are placed.
	w = new(world.World)
	aside := Box{Min: [3]float64{97.2, 20, 99.2}, Max: [3]float64{97.8, 23, 99.8}}
	if e := Stamp(w, s, Copy{At: at}, Rules{KeepOut: []Box{aside}}); e.Changed != 2 {
		t.Errorf("beside a body the stamp placed %d", e.Changed)
	}
}

func TestABlueprintInTheWayOfABody(t *testing.T) {
	w := new(world.World)
	w.Set(33, 33, 33, world.Brick)
	shape, err := ReadBlueprint(TakeBlueprint(w, [3]int{1, 1, 1}))
	if err != nil || shape == nil {
		t.Fatal(err)
	}
	in := Box{Min: [3]float64{33.2, 33, 33.2}, Max: [3]float64{33.8, 34.8, 33.8}}
	beside := Box{Min: [3]float64{35.2, 33, 33.2}, Max: [3]float64{35.8, 34.8, 33.8}}
	if !shape.InTheWay(nil, [3]int{1, 1, 1}, beside, in) {
		t.Error("a body in the block is not in the way")
	}
	if shape.InTheWay(nil, [3]int{1, 1, 1}, beside) {
		t.Error("a body beside the block is in the way")
	}
}

// A blueprint is never packed (#429): it goes into the gzipped save.
func TestABlueprintIsNeverPacked(t *testing.T) {
	w := new(world.World)
	for y := 0; y < world.ChunkSize; y++ {
		for x := 0; x < world.ChunkSize; x++ {
			w.Set(x, y, 7, world.Brick) // a wall: packed, it would be shorter
			w.Set(x, y, 20+x%3, world.Planks)
		}
	}
	data := TakeBlueprint(w, [3]int{})
	if len(data) == 0 || data[0] != 5 {
		t.Fatalf("the blueprint is in form %v", data[:1])
	}
	if sent := w.AppendChunk(nil, 0, 0, 0); sent[0] != 6 {
		t.Fatalf("the test chunk is not one that is sent packed (form %d)", sent[0])
	}
}
