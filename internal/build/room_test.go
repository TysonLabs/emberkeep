package build

import (
	"testing"

	"github.com/TysonLabs/emberkeep/internal/world"
)

func TestMirrorBoxFlipsBlocksAndTheirSmallCubes(t *testing.T) {
	w := new(world.World)
	lo, hi := [3]int{32, 32, 32}, [3]int{64, 64, 64}
	w.Set(33, 32, 40, world.Brick)  // near the low x side
	w.Set(40, 33, 50, world.Planks) // off the middle
	// A block with one small cube, at the low corner of its grid.
	w.PutPieces(36, 32, 36, world.Stone, func(sx, sy, sz int) bool { return sx == 0 && sy == 0 && sz == 0 })
	e := MirrorBox(w, lo, hi, 0)
	if e.Changed == 0 {
		t.Fatal("nothing changed")
	}
	if w.At(33, 32, 40) != world.Air || w.At(62, 32, 40) != world.Brick {
		t.Errorf("the brick did not go to the other side: %v %v", w.At(33, 32, 40), w.At(62, 32, 40))
	}
	if w.At(55, 33, 50) != world.Planks {
		t.Error("the planks did not move to the mirrored place")
	}
	p := w.PartAt(59, 32, 36)
	if p == nil || !p.Has(world.Parts-1, 0, 0) || p.Has(0, 0, 0) {
		t.Error("the small cube was not mirrored in its block")
	}
	// Twice is as before.
	MirrorBox(w, lo, hi, 0)
	if w.At(33, 32, 40) != world.Brick || w.At(62, 32, 40) != world.Air || w.PartAt(36, 32, 36) == nil {
		t.Error("mirroring twice did not give the build back")
	}
	// On z.
	MirrorBox(w, lo, hi, 2)
	if w.At(33, 32, 55) != world.Brick {
		t.Error("mirroring on z did not move the brick")
	}
	if e := MirrorBox(w, lo, hi, 1); e.Changed != 0 {
		t.Error("mirroring on y did something")
	}
}

func TestMirrorBoxDoesNothingToAnAlreadyMirroredBox(t *testing.T) {
	w := new(world.World)
	lo, hi := [3]int{32, 32, 32}, [3]int{64, 64, 64}
	w.Set(34, 32, 40, world.Brick)
	w.Set(61, 32, 40, world.Brick)
	w.PutPieces(36, 32, 36, world.Stone, func(sx, sy, sz int) bool { return sx == 0 && sy == 0 && sz == 0 })
	w.PutPieces(59, 32, 36, world.Stone, func(sx, sy, sz int) bool { return sx == world.Parts-1 && sy == 0 && sz == 0 })
	before := w.AppendChunk(nil, 1, 1, 1)
	if e := MirrorBox(w, lo, hi, 0); e.Changed != 0 {
		t.Fatalf("an unchanged mirror reported %d changed blocks", e.Changed)
	}
	after := w.AppendChunk(nil, 1, 1, 1)
	if string(after) != string(before) {
		t.Fatal("an unchanged mirror changed the box")
	}
}

func TestClearBoxEmptiesOnlyTheBox(t *testing.T) {
	w := new(world.World)
	w.Set(40, 40, 40, world.Brick)
	w.Set(40, 31, 40, world.Stone) // the floor, below the box
	if e := ClearBox(w, [3]int{32, 32, 32}, [3]int{64, 64, 64}); e.Changed != 1 {
		t.Errorf("cleared %d blocks", e.Changed)
	}
	if w.At(40, 40, 40) != world.Air || w.At(40, 31, 40) != world.Stone {
		t.Error("the box was not cleared, or the floor was")
	}
}

func TestFillAndReplaceABox(t *testing.T) {
	w := new(world.World)
	lo, hi := [3]int{40, 40, 40}, [3]int{43, 41, 42} // 3 by 1 by 2
	w.Set(40, 40, 40, world.Brick)
	if e := FillBox(w, lo, hi, world.Planks); e.Changed != 5 {
		t.Errorf("filled %d cells, want 5", e.Changed)
	}
	if w.At(40, 40, 40) != world.Brick || w.At(42, 40, 41) != world.Planks || w.At(43, 40, 40) != world.Air {
		t.Error("the fill changed a block or left the box")
	}
	if e := FillBox(w, lo, hi, world.Water); e.Changed != 0 {
		t.Error("filled with a block nobody may place")
	}
	// A brick with one small cube keeps its shape as stone.
	w.PutPieces(41, 40, 40, world.Brick, func(sx, sy, sz int) bool { return sx == 0 && sy == 0 && sz == 0 })
	if e := ReplaceBox(w, lo, hi, world.Brick, world.Stone); e.Changed != 2 {
		t.Errorf("replaced %d blocks, want 2", e.Changed)
	}
	if w.At(40, 40, 40) != world.Stone || w.At(42, 40, 41) != world.Planks {
		t.Error("the replace missed a brick or changed planks")
	}
	if p := w.PartAt(41, 40, 40); w.At(41, 40, 40) != world.Stone || p == nil || !p.Has(0, 0, 0) || p.Has(1, 0, 0) {
		t.Error("the small cube lost its shape")
	}
	if e := ReplaceBox(w, lo, hi, world.Air, world.Stone); e.Changed != 0 {
		t.Error("air was replaced")
	}
}

func TestTakeBoxKeepsOnlyTheBox(t *testing.T) {
	w := new(world.World)
	chunk := [3]int{1, 1, 1}
	w.Set(40, 33, 40, world.Brick)
	w.Set(50, 33, 50, world.Planks)
	data := TakeBox(w, chunk, [3]int{38, 32, 38}, [3]int{45, 40, 45})
	s, err := ReadBlueprint(data)
	if err != nil || s == nil || s.Blocks != 1 || s.Block != world.Brick {
		t.Fatalf("the copy is %+v, %v", s, err)
	}
	if TakeBox(w, chunk, [3]int{60, 60, 60}, [3]int{62, 62, 62}) != nil {
		t.Error("an empty box gave a copy")
	}
	if l, h, ok := Within([3]int{30, 30, 30}, [3]int{40, 70, 35}, [3]int{32, 32, 32}, [3]int{64, 64, 64}); !ok || l != [3]int{32, 32, 32} || h != [3]int{40, 64, 35} {
		t.Errorf("Within gave %v %v %v", l, h, ok)
	}
	if _, _, ok := Within([3]int{0, 0, 0}, [3]int{5, 5, 5}, [3]int{32, 32, 32}, [3]int{64, 64, 64}); ok {
		t.Error("a box outside the room is within it")
	}
}
