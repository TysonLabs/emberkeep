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
