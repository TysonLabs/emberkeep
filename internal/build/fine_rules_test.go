package build

import (
	"slices"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/fitting"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// What the red team of #459 part 5 found, each as a test
// (docs/fine-building.md, "What the red team changed").

// kinds is every fitting of the shipped catalogue.
func kinds(t *testing.T) []fitting.Spec {
	t.Helper()
	c, err := fitting.Shipped()
	if err != nil {
		t.Fatal(err)
	}
	return c.All()
}

var lampAt4 = world.Fitting{ID: world.LitFitting, At: [3]uint8{4, 4, 4}}

// blueprintOf makes a shape of what do builds in the chunk (0, 0, 0).
func blueprintOf(t *testing.T, do func(w *world.World)) *Shape {
	t.Helper()
	w := new(world.World)
	do(w)
	s, err := ReadBlueprint(TakeBlueprint(w, [3]int{}))
	if err != nil || s == nil {
		t.Fatalf("no blueprint: %v", err)
	}
	return s
}

// No part of a fitting is over land that is not the player's, placed by hand
// or by a stamp, however it is turned.
func TestNoFittingHangsOverTheBorder(t *testing.T) {
	mine := func(x, _, _ int) bool { return x < 40 }
	placed, refused := 0, 0
	for _, s := range kinds(t) {
		for turn := range uint8(4) {
			for x := 34; x < 42; x++ {
				f := world.Fitting{ID: s.ID, At: [3]uint8{8, 8, 8}, Turn: turn}
				home := [3]int{x, 40, 40}
				_, hi := s.Box(home, f)
				over := hi[0] > 40*world.Voxels
				w := new(world.World)
				got := CanPlaceFitting(w, home, f, Rules{May: mine})
				if over && got != NotYours || !over && got != Allowed {
					t.Errorf("%s, turn %d, from block %d, up to voxel %d of the border at %d: %d", s.Name, turn, x, hi[0], 40*world.Voxels, got)
				}
				shape := blueprintOf(t, func(w *world.World) { w.AddFitting(5, 5, 5, f) })
				p := StampPlan(w, shape, Copy{At: home}, Rules{May: mine})
				p.Do(w)
				if n := len(w.Fittings(x, 40, 40)); (n == 0) != over || over && p.LeftOut != 1 {
					t.Errorf("%s, turn %d, from block %d: a stamp put down %d and left out %d", s.Name, turn, x, n, p.LeftOut)
				}
				if over {
					refused++
				} else {
					placed++
				}
			}
		}
	}
	if placed == 0 || refused == 0 {
		t.Errorf("%d placed and %d refused: the test shows nothing", placed, refused)
	}
}

// A place, a fill, a stamp and a small cube keep the fittings that are
// there, and the plan says which cells it leaves for them.
func TestPlacingKeepsFittings(t *testing.T) {
	made := func() *world.World {
		w := new(world.World)
		w.AddFitting(40, 40, 40, lampAt4)
		return w
	}
	here := func(name string, w *world.World) {
		t.Helper()
		if len(w.Fittings(40, 40, 40)) != 1 || w.At(40, 40, 40) != world.Air {
			t.Errorf("%s: the lamp is gone, or its block is filled", name)
		}
	}
	w := made()
	p := PlanPlace(w, [3]int{40, 40, 40}, DefaultSize, world.Stone, nil)
	if e := p.Do(w, world.Stone); e.Changed != 7 || !slices.Equal(p.Held, [][3]int{{40, 40, 40}}) || p.Refused() {
		t.Errorf("a place of 2 blocks beside a lamp: %d changed, held %v", e.Changed, p.Held)
	}
	here("a place", w)
	if p := PlanPlace(w, [3]int{40, 40, 40}, 1, world.Stone, nil); !p.Refused() || p.Changes() {
		t.Error("a place on the lamp alone is not shown as refused")
	}

	w = made()
	if e := FillBox(w, [3]int{40, 40, 40}, [3]int{42, 41, 41}, world.Stone); e.Changed != 1 {
		t.Errorf("a fill changed %d blocks", e.Changed)
	}
	here("a fill", w)

	w = made()
	wall := blueprintOf(t, func(w *world.World) { w.Set(4, 4, 4, world.Stone); w.Set(5, 4, 4, world.Stone) })
	plan := StampPlan(w, wall, Copy{At: [3]int{41, 40, 40}}, Rules{})
	if e := plan.Do(w); e.Changed != 1 || !slices.Equal(plan.Barred, [][3]int{{40, 40, 40}}) {
		t.Errorf("a stamp over the lamp changed %d, barred %v", e.Changed, plan.Barred)
	}
	here("a stamp of blocks", w)

	// A stamp of a fitting alone adds it to what is there; again, nothing.
	cat := world.Fitting{ID: 10, At: [3]uint8{8, 0, 8}}
	alone := blueprintOf(t, func(w *world.World) { w.AddFitting(4, 4, 4, cat) })
	for i, want := range []int{1, 0} {
		p := StampPlan(w, alone, Copy{At: [3]int{40, 40, 40}}, Rules{})
		if e := p.Do(w); e.Changed != want || len(w.Fittings(40, 40, 40)) != 2 || p.LeftOut != 0 {
			t.Errorf("stamp %d of a cat beside the lamp: %d changed, %d there", i, e.Changed, len(w.Fittings(40, 40, 40)))
		}
	}

	// Small cubes go round the anchor, so they never bury the lamp.
	w = made()
	n := 0
	for i := range 8 {
		n += PlacePiecesIf(w, Piece{Cell: [3]int{40, 40, 40}, Sub: [3]int{i % 2 * 4, i / 4 * 4, i / 2 % 2 * 4}}, 4, world.Stone, nil).Changed
	}
	if n != world.AllPieces-1 || len(w.Fittings(40, 40, 40)) != 1 || w.HasPiece(40, 40, 40, 2, 2, 2) {
		t.Errorf("%d small cubes went in, %d fittings are left", n, len(w.Fittings(40, 40, 40)))
	}
}

// Stamps stop adding fittings at the plot's limit, say so, and still place
// the blocks; what they add is what the plan said. Undo and redo keep to
// the limit too.
func TestStampsAndUndoKeepToThePlotsLimit(t *testing.T) {
	room := blueprintOf(t, func(w *world.World) {
		for i := range 500 {
			w.AddFitting(i%24, 0, i/24, world.Fitting{ID: 10, At: [3]uint8{8, 0, 8}})
		}
		w.Set(0, 9, 0, world.Stone)
	})
	if room.Fittings != 500 {
		t.Fatalf("the room has %d fittings", room.Fittings)
	}
	w := new(world.World)
	for i := range 10 {
		at := Copy{At: [3]int{40 + i%4*32, 40, 40 + i/4*32}}
		had := FittingsOn(w, nil)
		p := StampPlan(w, room, at, Rules{Fittings: had})
		p.Do(w)
		now := FittingsOn(w, nil)
		want := min(had+room.Fittings, MaxPlotFittings)
		if now != want || p.LeftOut != had+room.Fittings-want || p.Full != (p.LeftOut > 0) {
			t.Fatalf("stamp %d: %d fittings, want %d; %d left out, full %v", i, now, want, p.LeftOut, p.Full)
		}
		if corner := [3]int{at.At[0] - 12, 49, at.At[2] - 10}; w.At(corner[0], corner[1], corner[2]) != world.Stone {
			t.Errorf("stamp %d: its block is missing", i)
		}
	}
	// All but the six full stamps on the other columns.
	mine := func(x, _ int) bool { return x < 56 }
	if n := FittingsOn(w, mine); n != MaxPlotFittings-6*room.Fittings {
		t.Errorf("%d are counted on one part of the land, want %d", n, MaxPlotFittings-6*room.Fittings)
	}

	// Taken out, others placed up to the limit, then undone: they do not all
	// come back.
	w = new(world.World)
	cell := [3]int{40, 40, 40}
	w.AddFitting(40, 40, 40, lampAt4)
	_, s := Record(w, [][3]int{cell}, func() Edit { return TakeFittingIf(w, cell, lampAt4, nil) })
	if s.Back(w, Rules{Fittings: MaxPlotFittings}).Changed != 0 || s.Back(w, Rules{Fittings: MaxPlotFittings - 1}).Changed != 1 {
		t.Error("undo does not keep to the plot's limit")
	}
}

// One held input can take a fitting and put it somewhere else. At the plot
// limit, undo must take the new one first so there is room to restore the old
// one; otherwise one press loses both.
func TestUndoMovesAFittingOnAFullPlot(t *testing.T) {
	a, b := [3]int{40, 40, 40}, [3]int{41, 40, 40}
	w := new(world.World)
	if !w.AddFitting(a[0], a[1], a[2], lampAt4) {
		t.Fatal("the fitting was refused")
	}
	_, s := Record(w, [][3]int{a, b}, func() Edit {
		w.TakeFitting(a[0], a[1], a[2], lampAt4)
		w.AddFitting(b[0], b[1], b[2], lampAt4)
		return Edit{Changed: 2}
	})
	if e := s.Back(w, Rules{Fittings: MaxPlotFittings}); e.Changed != 2 || len(w.Fittings(a[0], a[1], a[2])) != 1 || len(w.Fittings(b[0], b[1], b[2])) != 0 {
		t.Fatalf("undo at the plot limit changed %d blocks; fittings at old/new homes: %d/%d", e.Changed, len(w.Fittings(a[0], a[1], a[2])), len(w.Fittings(b[0], b[1], b[2])))
	}
}

// A mirrored stamp is the mirror image of a plain one, blocks, small
// cubes and fittings, at every turn.
func TestAStampIsMirrored(t *testing.T) {
	src := fineRoom(t)
	s, err := ReadBlueprint(TakeBlueprint(src, [3]int{1, 1, 1}))
	if err != nil {
		t.Fatal(err)
	}
	lo, hi := [3]int{64, 32, 64}, [3]int{96, 64, 96}
	for turn := range 4 {
		at := [3]int{80, 40, 80}
		got, want := new(world.World), new(world.World)
		c := Copy{At: at, Turn: turn, Mirror: true}
		plan := StampPlan(got, s, c, Rules{})
		plan.Do(got)
		// Turned on, a flip west to east is one north to south.
		Stamp(want, s, Copy{At: at, Turn: turn}, Rules{})
		MirrorBox(want, lo, hi, turn%2*2)
		a, _ := ReadBlueprint(TakeBlueprint(got, [3]int{2, 1, 2}))
		b, _ := ReadBlueprint(TakeBlueprint(want, [3]int{2, 1, 2}))
		x, y := new(world.World), new(world.World)
		Stamp(x, a, Copy{At: at}, Rules{})
		Stamp(y, b, Copy{At: at}, Rules{})
		if !x.Same(y) || got.CountFittings(lo, hi) != 2 {
			t.Errorf("turn %d: the mirrored stamp is not the mirror image", turn)
		}
		for _, q := range plan.Cells {
			if got.At(q[0], q[1], q[2]) == world.Air && len(got.Fittings(q[0], q[1], q[2])) == 0 {
				t.Errorf("turn %d: the plan has %v, and nothing is there", turn, q)
			}
		}
	}
}

// Undo works where water has run in or out since: water is nobody's edit.
func TestUndoAfterWaterMoved(t *testing.T) {
	c := [3]int{40, 40, 40}
	w := new(world.World)
	w.Set(40, 40, 40, world.Stone)
	_, s := Record(w, [][3]int{c}, func() Edit { return BreakIf(w, c, 1, nil) })
	w.Set(40, 40, 40, world.Water) // it ran in
	if s.Back(w, Rules{}).Changed != 1 || w.At(40, 40, 40) != world.Stone {
		t.Fatal("the bank did not come back")
	}
	if s.Again(w, Rules{}).Changed != 1 || w.At(40, 40, 40) != world.Air {
		t.Fatal("it was not broken again")
	}
	w.Set(40, 40, 40, world.Water)
	w.AddFitting(40, 40, 40, lampAt4) // somebody's, since
	if s.Back(w, Rules{}).Changed != 0 {
		t.Error("undo took away what was placed since")
	}

	// A lamp placed in air that is water now: the lamp goes, the water stays.
	w = new(world.World)
	_, s = Record(w, [][3]int{c}, func() Edit { return PlaceFittingIf(w, c, lampAt4, Rules{}) })
	w.Set(40, 40, 40, world.Water)
	if e := s.Back(w, Rules{}); e.Changed != 1 || !e.GlowChanged || w.At(40, 40, 40) != world.Water || len(w.Fittings(40, 40, 40)) != 0 {
		t.Errorf("undoing the lamp: %+v, %v", e, w.At(40, 40, 40))
	}
}

// Somebody who stands on half a block is not in its way: only small cubes
// that are not there now count.
func TestABodyOnHalfABlockIsNotInTheWay(t *testing.T) {
	half := func(more bool) *Shape {
		return blueprintOf(t, func(w *world.World) {
			w.Set(5, 5, 5, world.Stone)
			if !more {
				w.Carve(5, 5, 5, func(_, y, _ int) bool { return y >= world.Parts/2 })
			}
			w.Set(9, 5, 9, world.Brick)
		})
	}
	chunk := [3]int{1, 1, 1}
	on := Box{Min: [3]float64{37.2, 37.5, 37.2}, Max: [3]float64{37.8, 39.3, 37.8}}
	low := on
	low.Min[1] = 37.4 // a little into it already
	if half(false).InTheWay(nil, chunk, on) {
		t.Error("half a block is in the way of who stands on it")
	}
	if half(false).InTheWay(half(false), chunk, low) {
		t.Error("cubes that are there now are in the way")
	}
	if !half(false).InTheWay(nil, chunk, low) || !half(true).InTheWay(half(false), chunk, on) {
		t.Error("cubes that come into a body are not in the way")
	}
}

// Every edit that takes a lamp's light away, or lets light by, lists the
// chunks it reached; one that does not, does not; and of those listed only
// the ones with changed faces must be drawn at once.
func TestTheChunksOfAClickNearALamp(t *testing.T) {
	corner := [3]int{63, 63, 63} // a chunk's last block, so 8 chunks are in reach
	near := func(b world.BlockID) *world.World {
		w := new(world.World)
		w.AddFitting(corner[0], corner[1], corner[2], lampAt4)
		w.Set(61, 61, 61, b)
		w.Carve(61, 61, 61, func(x, _, _ int) bool { return x == 0 })
		return w
	}
	inside := Piece{Cell: [3]int{61, 61, 61}, Sub: [3]int{4, 4, 4}}
	last := Piece{Cell: [3]int{61, 61, 61}}
	filled := func(w *world.World) *world.World {
		for i := 1; i < 64; i++ {
			PlacePieceIf(w, Piece{Cell: last.Cell, Sub: [3]int{0, i / 8, i % 8}}, world.Stone, nil)
		}
		return w
	}
	for _, r := range []struct {
		name     string
		w        *world.World
		do       func(w *world.World) Edit
		all, now int
		glow     bool
	}{
		{"a small cube off a chipped block", near(world.Stone), func(w *world.World) Edit { return BreakPieceIf(w, inside, nil) }, 1, 1, false},
		{"paint", near(world.Stone), func(w *world.World) Edit { return PaintIf(w, inside, 1, world.Brick, nil) }, 1, 1, false},
		{"the cube that makes a block whole", filled(near(world.Stone)), func(w *world.World) Edit { return PlacePieceIf(w, last, world.Stone, nil) }, 8, 1, false},
		{"a whole block", near(world.Stone), func(w *world.World) Edit { return PlaceIf(w, [3]int{62, 62, 62}, 1, world.Stone, nil) }, 8, 1, false},
		{"a whole block at the corner of its chunk", near(world.Stone), func(w *world.World) Edit { return PlaceIf(w, [3]int{64, 64, 64}, 1, world.Stone, nil) }, 8, 4, false},
		{"taking the lamp", near(world.Stone), func(w *world.World) Edit { return TakeFittingIf(w, corner, lampAt4, nil) }, 8, 1, true},
		{"replacing glowing cubes", near(world.EmberOre), func(w *world.World) Edit {
			return ReplaceBox(w, [3]int{60, 60, 60}, [3]int{62, 62, 62}, world.EmberOre, world.Stone)
		}, 8, 1, true},
	} {
		e := r.do(r.w)
		if e.Changed == 0 || len(e.Chunks) != r.all || len(e.Now()) != r.now || len(e.Now())+len(e.Later) != len(e.Chunks) || e.GlowChanged != r.glow {
			t.Errorf("%s: %d chunks, %d of them now, light %v; want %d, %d, %v (%+v)", r.name, len(e.Chunks), len(e.Now()), e.GlowChanged, r.all, r.now, r.glow, e)
		}
	}
	// A block that somebody else's old save or a stamp left with a buried
	// anchor: the last cube takes the lamp, and its light with it.
	w := near(world.Stone)
	c := w.CubesAt(63, 63, 63)
	for i := range c {
		c[i] = world.Stone
	}
	*c.At(0, 0, 0) = world.Air
	w.PutCubes(63, 63, 63, c)
	if e := PlacePieceIf(w, Piece{Cell: corner}, world.Stone, nil); len(w.Fittings(63, 63, 63)) != 0 || !e.GlowChanged || len(e.Chunks) != 8 {
		t.Errorf("burying a lamp: %+v", e)
	}
}

func BenchmarkFittingsOn(b *testing.B) {
	w := new(world.World)
	for i := range 12 * MaxPlotFittings {
		w.AddFitting(i%160*4, 40+i/160/160*4, i/160%160*4, world.Fitting{ID: 10, At: [3]uint8{uint8(i % 16), 0, 8}})
	}
	for b.Loop() {
		FittingsOn(w, func(x, z int) bool { return x < 300 })
	}
}
