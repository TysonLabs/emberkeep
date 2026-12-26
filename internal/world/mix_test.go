package world

import (
	"bytes"
	"errors"
	"math/rand/v2"
	"slices"
	"testing"
)

// fineWorld is a world with a chipped block, blocks of 2, 3 and 16 types,
// one of several types with every cube, and fittings in air and in a gap.
func fineWorld() *World {
	w := new(World)
	w.Set(1, 1, 1, Stone)
	w.Carve(1, 1, 1, func(_, y, _ int) bool { return y > 3 })
	fill := func(x, y, z int, at func(x, y, z int) BlockID) {
		c := new(Cubes)
		for i := range c {
			c[i] = at(i%Parts, i/(Parts*Parts), i/Parts%Parts)
		}
		if !w.PutCubes(x, y, z, c) {
			panic("the cubes were refused")
		}
	}
	fill(3, 1, 1, func(x, y, z int) BlockID { return []BlockID{Planks, Brick}[(x+y+z)%2] })
	fill(4, 1, 1, func(x, y, z int) BlockID { return []BlockID{Stone, Air, Brick, Plaster}[x%4] })
	sixteen := []BlockID{Grass, Dirt, Stone, Sand, Log, Leaves, Planks, Brick, Slate, RoofTile, Plaster, Timber, Crate, Iron, KeepStone, CustomBase + 5}
	fill(5, 1, 1, func(x, y, z int) BlockID { return sixteen[(x+2*y+5*z)%16] })
	w.AddFitting(1, 1, 1, Fitting{ID: 7, At: [3]uint8{8, 8, 8}, Turn: 3})
	w.AddFitting(1, 9, 1, Fitting{ID: LitFitting, At: [3]uint8{15, 0, 15}, Mirror: true})
	w.AddFitting(1, 9, 1, Fitting{ID: 7, At: [3]uint8{0, 0, 0}})
	return w
}

// Any order of edits that ends in the same cubes gives the same world and
// the same bytes: the main type is the most common, the lowest ID in a tie.
func TestTheSameCubesAreAlwaysStoredTheSame(t *testing.T) {
	r := rand.New(rand.NewPCG(4, 59))
	types := []BlockID{Stone, Planks, Brick, Plaster, CustomBase + 1}
	for trial := range 40 {
		var want Cubes
		for i := range want {
			if r.IntN(3) > 0 {
				want[i] = types[r.IntN(1+trial%len(types))]
			}
		}
		a, b := new(World), new(World)
		if !a.PutCubes(9, 9, 9, &want) {
			t.Fatal("refused")
		}
		for _, i := range r.Perm(AllPieces) {
			x, y, z := i%Parts, i/(Parts*Parts), i/Parts%Parts
			if want[i] == Air {
				continue
			}
			// Built of the wrong type first, half of the time, and painted.
			first := want[i]
			if i%2 == 0 {
				first = Brick
			}
			if !b.AddPiece(9, 9, 9, x, y, z, first) || first != want[i] && !b.PaintCube(9, 9, 9, x, y, z, want[i]) {
				t.Fatalf("trial %d: cube %d was refused", trial, i)
			}
		}
		if !a.Same(b) || !bytes.Equal(a.AppendChunk(nil, 0, 0, 0), b.AppendChunk(nil, 0, 0, 0)) {
			t.Fatalf("trial %d: the same cubes, built another way, are another world", trial)
		}
		if *b.CubesAt(9, 9, 9) != want {
			t.Fatalf("trial %d: the cubes read back are others", trial)
		}
		count := map[BlockID]int{}
		for _, k := range want {
			if k != Air {
				count[k]++
			}
		}
		main := a.At(9, 9, 9)
		for k, n := range count {
			if n > count[main] || n == count[main] && k < main {
				t.Fatalf("trial %d: the main type is %v (%d), and there are %d of %v", trial, main, count[main], n, k)
			}
		}
		if p := a.PartAt(9, 9, 9); p.Mixed() != (len(count) > 1) {
			t.Fatalf("trial %d: mixed %v with %d types", trial, p.Mixed(), len(count))
		}
	}
}

func TestAMixedBlockThatIsFullCovers(t *testing.T) {
	w := fineWorld()
	if !w.Covers(3, 1, 1) || w.Covers(4, 1, 1) || w.PartAt(3, 1, 1) == nil {
		t.Error("a full block of two types does not cover, or one with gaps does")
	}
	// Painted back to one type it is a whole block again.
	for i := range AllPieces {
		w.PaintCube(3, 1, 1, i%Parts, i/(Parts*Parts), i/Parts%Parts, Brick)
	}
	if w.At(3, 1, 1) != Brick || w.PartAt(3, 1, 1) != nil {
		t.Error("a block painted all in brick is not a whole brick block")
	}
	// A take leaves the other types as they are.
	if !w.TakePiece(5, 1, 1, 0, 0, 0) || w.CubeAt(5, 1, 1, 0, 0, 0) != Air || w.CubeAt(5, 1, 1, 7, 0, 0) != fineWorld().CubeAt(5, 1, 1, 7, 0, 0) {
		t.Error("taking a cube changed another")
	}
}

func TestCubesThatCannotBeAreRefused(t *testing.T) {
	w := fineWorld()
	if w.AddPiece(4, 1, 1, 1, 0, 0, Water) || w.AddPiece(4, 1, 1, 1, 0, 0, Torch) || w.PaintCube(4, 1, 1, 0, 0, 0, Lantern) || w.PaintCube(4, 1, 1, 1, 0, 0, Brick) {
		t.Error("a cube of water, of a torch, or painted where none is, was taken")
	}
	w.TakePiece(5, 1, 1, 0, 0, 0)
	if w.AddPiece(5, 1, 1, 0, 0, 0, MossStone) {
		t.Errorf("a block took more than %d types", MaxKinds)
	}
	if want := fineWorld(); want.TakePiece(5, 1, 1, 0, 0, 0) && !w.Same(want) {
		t.Error("a refused cube changed the world")
	}
}

// Fine blocks and fittings survive the chunk's two forms, a clone and the
// form of one block; and one changed bit is refused or is another world.
func TestAFineChunkSurvivesTheCodec(t *testing.T) {
	w := fineWorld()
	for _, data := range [][]byte{w.AppendChunk(nil, 0, 0, 0), w.AppendRuns(nil, 0, 0, 0)} {
		got := new(World)
		if err := got.LoadChunk(0, 0, 0, data); err != nil {
			t.Fatal(err)
		}
		if !got.Same(w) || !w.Same(got) {
			t.Error("the chunk read back is not the chunk written")
		}
	}
	c := w.Clone()
	if !c.Same(w) {
		t.Fatal("a clone differs")
	}
	c.TakeFitting(1, 9, 1, Fitting{ID: 7})
	c.PaintCube(3, 1, 1, 0, 0, 0, Slate)
	if !w.Same(fineWorld()) {
		t.Error("a change to a clone changed the world")
	}
	cells := new(World)
	for x := range ChunkSize {
		for y := range ChunkSize {
			data := w.AppendCell(nil, x, y, 1)
			if err := cells.LoadCell(x, y, 1, data); err != nil {
				t.Fatal(err)
			}
			if err := cells.LoadCell(x, y, 1, append(data, 0)); !errors.Is(err, ErrChunkData) {
				t.Fatalf("a block with a byte after it: %v", err)
			}
		}
	}
	if !cells.Same(w) {
		t.Error("the world written block by block is another world")
	}
	data := w.AppendRuns(nil, 0, 0, 0)
	for i := range data {
		for bit := range 8 {
			bad := bytes.Clone(data)
			bad[i] ^= 1 << bit
			got := new(World)
			if err := got.LoadChunk(0, 0, 0, bad); err == nil && got.Same(w) {
				t.Fatalf("byte %d, bit %d changed, and the chunk reads the same: two forms of one world", i, bit)
			}
		}
	}
}

func TestFittingsKeepTheirRules(t *testing.T) {
	w := new(World)
	f := Fitting{ID: 7, At: [3]uint8{8, 0, 8}}
	if !w.AddFitting(5, 5, 5, f) || w.AddFitting(5, 5, 5, f) || w.AddFitting(-1, 5, 5, f) || w.AddFitting(6, 5, 5, Fitting{}) || w.AddFitting(6, 5, 5, Fitting{ID: FittingEnd}) {
		t.Fatal("the first fitting was refused, or a wrong one was not")
	}
	// Water comes and goes without taking it; a block put there takes it,
	// and so does breaking a block that holds one.
	w.Set(5, 5, 5, Flow3)
	w.Set(5, 5, 5, Air)
	if len(w.Fittings(5, 5, 5)) != 1 {
		t.Error("water washed a fitting away")
	}
	w.Set(5, 5, 5, Stone)
	if len(w.Fittings(5, 5, 5)) != 0 || w.AddFitting(5, 5, 5, f) {
		t.Error("a fitting is inside a whole block")
	}
	w.Carve(5, 5, 5, func(_, y, _ int) bool { return y > 3 })
	if !w.AddFitting(5, 5, 5, f) {
		t.Error("a half block took no fitting")
	}
	w.Set(5, 5, 5, Air)
	if len(w.Fittings(5, 5, 5)) != 0 || w.Chunk(0, 0, 0) != nil && len(w.fittings) != 0 {
		t.Error("a broken block left its fitting")
	}
	// The limits: MaxFittings a block, MaxFittingsCell a cell.
	n := 0
	for i := range 2 * MaxFittingsCell {
		if w.AddFitting(i/20%FittingCell, 40, i/20/FittingCell, Fitting{ID: 1, At: [3]uint8{uint8(i % 16), uint8(i % 20 / 16)}}) {
			n++
		}
	}
	if got := len(w.Fittings(0, 40, 0)); got != MaxFittings || n != w.CountFittings([3]int{}, [3]int{WorldSizeX, WorldSizeY, WorldSizeZ}) {
		t.Errorf("%d fittings in one block, %d added", got, n)
	}
	for i := range 2 * MaxFittingsCell {
		w.AddFitting(i%FittingCell, 41+i/256, i/FittingCell%FittingCell, Fitting{ID: 2})
	}
	if got := w.CountFittings([3]int{0, 32, 0}, [3]int{FittingCell, 32 + FittingCell, FittingCell}); got != MaxFittingsCell {
		t.Errorf("%d fittings in one cell, want %d", got, MaxFittingsCell)
	}
	if err := new(World).LoadChunk(0, 1, 0, w.AppendChunk(nil, 0, 1, 0)); err != nil {
		t.Errorf("a full cell does not load: %v", err)
	}
	if w.StoredChunks() == nil {
		t.Error("a chunk of air with fittings is not listed, so it would not be saved")
	}
}

// An open door is the shut one to add, take and sort, and only its open bit
// tells the two apart in the bytes of a chunk and of a cell.
func TestAnOpenFittingIsTheSameFitting(t *testing.T) {
	shut := Fitting{ID: 7, At: [3]uint8{8, 0, 8}, Turn: 3, Mirror: true}
	open := shut
	open.Open = true
	low, high := Fitting{ID: 7, At: [3]uint8{0, 0, 8}}, Fitting{ID: 7, At: [3]uint8{12, 0, 8}}
	read := func(door Fitting) ([]Fitting, []byte) {
		w := new(World)
		for _, f := range []Fitting{high, door, low} {
			if !w.AddFitting(5, 5, 5, f) {
				t.Fatalf("%+v was not added", f)
			}
		}
		data := w.AppendChunk(nil, 0, 0, 0)
		got := new(World)
		if err := got.LoadChunk(0, 0, 0, data); err != nil {
			t.Fatal(err)
		}
		return got.Fittings(5, 5, 5), data
	}
	a, shutData := read(shut)
	b, openData := read(open)
	if len(a) != 3 || len(b) != 3 {
		t.Fatalf("read %v and %v", a, b)
	}
	for i := range a {
		if !a[i].Is(b[i]) {
			t.Errorf("fitting %d is %+v shut and %+v open: the order changed", i, a[i], b[i])
		}
	}
	if !slices.Contains(a, shut) || !slices.Contains(b, open) || bytes.Equal(shutData, openData) || len(shutData) != len(openData) {
		t.Errorf("the open bit was lost: %v, %v", a, b)
	}
	w := new(World)
	if !w.AddFitting(5, 5, 5, open) || w.AddFitting(5, 5, 5, shut) || !w.TakeFitting(5, 5, 5, shut) || len(w.Fittings(5, 5, 5)) != 0 {
		t.Error("the open door is another than the shut one")
	}
}

func TestALitFittingGivesLight(t *testing.T) {
	w := fineWorld()
	if w.LightAt(1, 9, 1) != GlowReach || w.LightAt(1, 1, 1) != 0 || w.Glowing(0, 0, 0) == 0 || w.Glowing(1, 0, 0) != 0 {
		t.Error("the light of a fitting is wrong")
	}
}

// Four quarter turns, and two mirrors, give the fitting back.
func TestFittingsTurnAndMirrorBack(t *testing.T) {
	f := Fitting{ID: 3, At: [3]uint8{2, 5, 11}, Turn: 1, Mirror: true}
	if f.Turned(1).Turned(3) != f || f.Turned(4) != f || f.Turned(1) == f || f.Mirrored(0).Mirrored(0) != f || f.Mirrored(2).Mirrored(2) != f {
		t.Error("turned all the way round, a fitting is another")
	}
}

// A copied block is turned and mirrored with its cubes and its fittings:
// four turns and two mirrors give it back, and a cube goes where a
// blueprint's block goes.
func TestCopyCellTurnsAndMirrors(t *testing.T) {
	src := fineWorld()
	src.AddFitting(4, 1, 1, Fitting{ID: 9, At: [3]uint8{3, 4, 5}, Turn: 2})
	for x := 1; x <= 5; x++ {
		w := src.Clone()
		at := [3]int{x, 1, 1}
		for range 4 {
			w.CopyCell(at, w, at, 1, NoMirror)
		}
		for _, axis := range []int{0, 2} {
			w.CopyCell(at, w, at, 0, axis)
			w.CopyCell(at, w, at, 0, axis)
		}
		if !w.Same(src) {
			t.Errorf("block %d, turned all the way round and mirrored twice, is another", x)
		}
	}
	w := new(World)
	w.CopyCell([3]int{7, 7, 7}, src, [3]int{4, 1, 1}, 1, NoMirror)
	if w.CubeAt(7, 7, 7, 7, 0, 2) != src.CubeAt(4, 1, 1, 2, 0, 0) || w.CubeAt(7, 7, 7, 7, 0, 1) != Air {
		t.Error("a quarter turn takes a cube to the wrong place")
	}
	if got := w.Fittings(7, 7, 7); len(got) != 1 || got[0] != (Fitting{ID: 9, At: [3]uint8{10, 4, 3}, Turn: 3}) {
		t.Errorf("the fitting turned to %v", got)
	}
}
