package build

import (
	"testing"

	"github.com/TysonLabs/emberkeep/internal/world"
)

// fineRoom is a small build in the chunk (1, 1, 1): a mixed block, a
// chipped one, a whole one, and fittings in air at the edge of it.
func fineRoom(t *testing.T) *world.World {
	t.Helper()
	w := new(world.World)
	c := new(world.Cubes)
	for i := range c {
		c[i] = []world.BlockID{world.Stone, world.Planks, world.Air, world.Brick}[i%8/2]
	}
	w.PutCubes(34, 34, 34, c)
	w.Set(35, 34, 34, world.Brick)
	w.Set(36, 34, 35, world.Stone)
	w.Carve(36, 34, 35, func(x, _, _ int) bool { return x > 2 })
	if !w.AddFitting(38, 36, 37, world.Fitting{ID: 7, At: [3]uint8{3, 0, 5}, Turn: 1}) || !w.AddFitting(34, 34, 34, world.Fitting{ID: world.LitFitting, At: [3]uint8{9, 0, 0}}) {
		t.Fatal("the room was not built")
	}
	return w
}

func TestPaintKeepsTheShape(t *testing.T) {
	w, was := fineRoom(t), fineRoom(t)
	e := PaintIf(w, Piece{Cell: [3]int{34, 34, 34}}, 1, world.Sand, nil)
	if e.Changed != 1 || w.CubeAt(34, 34, 34, 0, 0, 0) != world.Sand || w.CubeAt(34, 34, 34, 1, 0, 0) != world.Stone {
		t.Fatalf("one cube painted: %+v", e)
	}
	e = PaintIf(w, Piece{Cell: [3]int{34, 34, 34}}, 4*Tiny, world.Sand, func(x, _, _ int) bool { return x < 36 })
	if e.Changed == 0 || len(e.Chunks) == 0 {
		t.Fatal("a brush of blocks painted nothing")
	}
	for x := 32; x < 40; x++ {
		for i := range world.AllPieces {
			sx, sy, sz := i%8, i/64, i/8%8
			for z := 34; z < 36; z++ {
				a, b := was.CubeAt(x, 34, z, sx, sy, sz), w.CubeAt(x, 34, z, sx, sy, sz)
				if a != world.Air && x < 36 {
					a = world.Sand
				}
				if a != b {
					t.Fatalf("the cube %d %d %d of block %d: %v, want %v", sx, sy, sz, x, b, a)
				}
			}
		}
	}
	if len(w.Fittings(34, 34, 34)) != 1 {
		t.Error("paint took a fitting away")
	}
	for _, b := range []world.BlockID{world.Air, world.Water, world.Torch} {
		if PaintIf(w, Piece{Cell: [3]int{36, 34, 35}}, Tiny, b, nil).Changed != 0 {
			t.Errorf("painted with %v", b)
		}
	}
}

// A blueprint keeps mixes and fittings, a fitting alone in air too; turned
// four times, a stamp is what was taken.
func TestABlueprintKeepsFineDetail(t *testing.T) {
	src := fineRoom(t)
	s, err := ReadBlueprint(TakeBlueprint(src, [3]int{1, 1, 1}))
	if err != nil || s == nil {
		t.Fatal(err)
	}
	if want := [3]int{39, 37, 38}; [3]int{s.Hi[0] + 32, s.Hi[1] + 32, s.Hi[2] + 32} != want {
		t.Errorf("the shape ends at %v: a fitting in air at the edge is part of it", s.Hi)
	}
	for turn := range 4 {
		w := new(world.World)
		if e := Stamp(w, s, Copy{At: [3]int{80, 40, 80}, Turn: turn}, Rules{}); !e.GlowChanged {
			t.Errorf("turn %d: a lit fitting came and the light did not change", turn)
		}
		if got := w.CountFittings([3]int{64, 32, 64}, [3]int{96, 64, 96}); got != 2 {
			t.Errorf("turn %d: %d fittings, want 2", turn, got)
		}
		back, err := ReadBlueprint(TakeBlueprint(stampedAgain(w, 4-turn), [3]int{2, 1, 2}))
		if err != nil {
			t.Fatal(err)
		}
		same := new(world.World)
		Stamp(same, s, Copy{At: [3]int{80, 40, 80}}, Rules{})
		want, _ := ReadBlueprint(TakeBlueprint(same, [3]int{2, 1, 2}))
		if back.Size(0) != want.Size(0) {
			t.Fatalf("turn %d: size %v, want %v", turn, back.Size(0), want.Size(0))
		}
		a, b := new(world.World), new(world.World)
		Stamp(a, back, Copy{At: [3]int{80, 40, 80}}, Rules{})
		Stamp(b, want, Copy{At: [3]int{80, 40, 80}}, Rules{})
		if !a.Same(b) {
			t.Errorf("turn %d and back is another build", turn)
		}
	}
}

func stampedAgain(w *world.World, turn int) *world.World {
	s, err := ReadBlueprint(TakeBlueprint(w, [3]int{2, 1, 2}))
	if err != nil {
		panic(err)
	}
	out := new(world.World)
	Stamp(out, s, Copy{At: [3]int{80, 40, 80}, Turn: turn}, Rules{})
	return out
}

func TestTheBoxToolsKeepFineDetail(t *testing.T) {
	lo, hi := [3]int{32, 32, 32}, [3]int{48, 48, 48}
	for _, axis := range []int{0, 2} {
		w := fineRoom(t)
		if MirrorBox(w, lo, hi, axis).Changed == 0 || w.Same(fineRoom(t)) || w.CountFittings(lo, hi) != 2 {
			t.Errorf("axis %d: not mirrored, or fittings lost", axis)
		}
		MirrorBox(w, lo, hi, axis)
		if !w.Same(fineRoom(t)) {
			t.Errorf("axis %d: mirrored twice, it is another room", axis)
		}
	}
	w := fineRoom(t)
	ReplaceBox(w, lo, hi, world.Planks, world.Sand)
	if w.CubeAt(34, 34, 34, 2, 0, 0) != world.Sand || w.CubeAt(34, 34, 34, 0, 0, 0) != world.Stone {
		t.Error("replace goes by small cube, in a mixed block too")
	}
	ClearBox(w, lo, hi)
	if !w.Same(new(world.World)) {
		t.Error("a cleared box still holds something")
	}
	if BreakIf(fineRoom(t), [3]int{38, 36, 37}, 2, nil).Changed == 0 {
		t.Error("a brush of blocks does not take the fittings in it")
	}
}

func TestAStepIsUndoneAndRedone(t *testing.T) {
	w, was := fineRoom(t), fineRoom(t)
	cells := [][3]int{{34, 34, 34}, {35, 34, 34}, {38, 36, 37}, {40, 40, 40}}
	e, s := Record(w, cells, func() Edit {
		w.PaintCube(34, 34, 34, 0, 0, 0, world.Sand)
		w.Set(35, 34, 34, world.Air)
		w.TakeFitting(38, 36, 37, w.Fittings(38, 36, 37)[0])
		return Edit{Changed: 3}
	})
	if e.Changed != 3 || len(s.Cells) != 3 {
		t.Fatalf("%d blocks recorded, want the 3 that changed", len(s.Cells))
	}
	now := w.Clone()
	if s.Back(w, Rules{}).Changed != 3 || !w.Same(was) {
		t.Fatal("undone, the build is not what it was")
	}
	if s.Again(w, Rules{}).Changed != 3 || !w.Same(now) {
		t.Fatal("done again, it is not what it became")
	}
	w.Set(35, 34, 34, world.Stone) // changed since: kept
	if s.Back(w, Rules{KeepOut: []Box{{Min: [3]float64{34, 34, 34}, Max: [3]float64{35, 35, 35}}}}); w.At(35, 34, 34) != world.Stone {
		t.Error("undo changed a block somebody changed since")
	}
	if w.CubeAt(34, 34, 34, 0, 0, 0) != world.Stone {
		t.Error("paint is not undone where a body is, and no cube comes back there")
	}
	if s.Back(w, Rules{May: func(int, int, int) bool { return false }}).Changed != 0 {
		t.Error("undo changed land that is not the player's")
	}
}
