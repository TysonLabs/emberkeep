package world

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"math/rand/v2"
	"runtime"
	"sync"
	"testing"
)

// cubeTypes is more types than one block may hold, two of them painted.
var cubeTypes = []BlockID{Grass, Dirt, Stone, Sand, Log, Leaves, Planks, Brick, Slate, RoofTile, Plaster, Timber, Crate, Iron, KeepStone, MossStone, CustomBase + 5, CustomBase + 1799}

// randomCubes gives small cubes of n types, some of them gone when gaps is
// set. They lie in noise or in stripes.
func randomCubes(r *rand.Rand, n int, gaps bool) *Cubes {
	c, pick := new(Cubes), r.Perm(len(cubeTypes))[:n]
	stripes := r.IntN(2) == 0
	for i := range c {
		k := r.IntN(n)
		if stripes {
			k = (i/Parts + i) % n
		}
		if !gaps || r.IntN(3) > 0 {
			c[i] = cubeTypes[pick[k]]
		}
	}
	return c
}

// randomFine is a world with something of everything in two chunks that
// touch and in one far off: whole blocks, water, torches, chipped blocks,
// blocks of 2 to 16 types with and without gaps, and fittings.
func randomFine(r *rand.Rand) *World {
	w := new(World)
	put := func(x, y, z int, c *Cubes) {
		if !w.PutCubes(x, y, z, c) {
			panic("the cubes were refused")
		}
	}
	for range 400 {
		x, y, z := 20+r.IntN(24), 5+r.IntN(6), r.IntN(12)
		if r.IntN(8) == 0 {
			x, y, z = WorldSizeX-1-r.IntN(3), WorldSizeY-1-r.IntN(3), WorldSizeZ-1-r.IntN(3)
		}
		switch r.IntN(6) {
		case 0:
			w.Set(x, y, z, []BlockID{Water, Flow3, Torch, Air}[r.IntN(4)])
		case 1:
			w.Set(x, y, z, cubeTypes[r.IntN(len(cubeTypes))])
		case 2:
			put(x, y, z, randomCubes(r, 1, true))
		case 3:
			put(x, y, z, randomCubes(r, 2+r.IntN(MaxKinds-1), false))
		case 4:
			put(x, y, z, randomCubes(r, 2+r.IntN(MaxKinds-1), true))
		case 5:
			for range 1 + r.IntN(3) {
				w.AddFitting(x, y, z, Fitting{ID: FittingID(1 + r.IntN(int(FittingEnd)-1)), At: [3]uint8{uint8(r.IntN(Voxels)), uint8(r.IntN(Voxels)), uint8(r.IntN(Voxels))}, Turn: uint8(r.IntN(4)), Mirror: r.IntN(2) == 0})
			}
		}
	}
	return w
}

// The bytes of a world are for good, since saves and blueprints hold them:
// this world is always these bytes. A new form changes the sum.
func TestTheBytesOfAChunkStay(t *testing.T) {
	sum := sha256.New()
	r := rand.New(rand.NewPCG(459, 5))
	for range 5 {
		w := randomFine(r)
		for _, c := range w.StoredChunks() {
			sum.Write(w.AppendRuns(nil, c[0], c[1], c[2]))
		}
		for x := 20; x < 44; x++ {
			sum.Write(w.AppendCell(nil, x, 7, 3))
		}
	}
	if got := hex.EncodeToString(sum.Sum(nil)[:8]); got != "b38c353fbcc6b2f9" {
		t.Errorf("the bytes sum to %s", got)
	}
}

// Whatever is built, it reads back the same from each form, is written
// again as the same bytes, and is refused when it is cut short.
func TestAnyFineWorldSurvivesTheCodec(t *testing.T) {
	r := rand.New(rand.NewPCG(3, 459))
	for trial := range 25 {
		w := randomFine(r)
		sent, saved, cells := new(World), new(World), new(World)
		for _, c := range w.StoredChunks() {
			a, b := w.AppendChunk(nil, c[0], c[1], c[2]), w.AppendRuns(nil, c[0], c[1], c[2])
			if err := errors.Join(sent.LoadChunk(c[0], c[1], c[2], a), saved.LoadChunk(c[0], c[1], c[2], b)); err != nil {
				t.Fatalf("trial %d: %v", trial, err)
			}
			if !bytes.Equal(sent.AppendChunk(nil, c[0], c[1], c[2]), a) || !bytes.Equal(sent.AppendRuns(nil, c[0], c[1], c[2]), b) {
				t.Fatalf("trial %d: chunk %v is written differently the second time", trial, c)
			}
			for range 20 {
				if err := new(World).LoadChunk(0, 0, 0, b[:r.IntN(len(b))]); !errors.Is(err, ErrChunkData) {
					t.Fatalf("trial %d: a chunk cut short: %v", trial, err)
				}
			}
			for i := range chunkBlocks {
				x, y, z := c[0]*ChunkSize+i%ChunkSize, c[1]*ChunkSize+i/(ChunkSize*ChunkSize), c[2]*ChunkSize+i/ChunkSize%ChunkSize
				if w.At(x, y, z) == Air && w.Fittings(x, y, z) == nil {
					continue
				}
				d := w.AppendCell(nil, x, y, z)
				if err := cells.LoadCell(x, y, z, d); err != nil {
					t.Fatalf("trial %d: %v", trial, err)
				}
				if err := new(World).LoadCell(1, 1, 1, d[:r.IntN(len(d))]); !errors.Is(err, ErrChunkData) {
					t.Fatalf("trial %d: a block cut short: %v", trial, err)
				}
			}
		}
		if !sent.Same(w) || !w.Same(sent) || !saved.Same(w) || !cells.Same(w) || !w.Same(cells) {
			t.Fatalf("trial %d: read back as another world", trial)
		}
	}
}

// A chunk keeps the bytes it was last written as. Every kind of change
// makes it forget them: after each, it is written as a world that never
// wrote anything has it. A clone made before stays as it was.
func TestAChunkWrittenBeforeAnEditIsWrittenAgain(t *testing.T) {
	r := rand.New(rand.NewPCG(6, 459))
	w := randomFine(r)
	lamp := Fitting{ID: LitFitting, At: [3]uint8{1, 2, 3}}
	w.Set(30, 7, 3, Stone)
	w.Set(31, 20, 3, Air)
	w.Set(30, 20, 3, Air)
	whole := w.AppendCell(nil, 30, 7, 3)
	edits := []struct {
		name string
		do   func() bool
	}{
		{"a set", func() bool { return w.Set(30, 7, 3, Planks) }},
		{"a carve", func() bool { return w.Carve(30, 7, 3, func(x, _, _ int) bool { return x > 3 }) > 0 }},
		{"a carve of a chipped block", func() bool { return w.TakePiece(30, 7, 3, 0, 0, 0) }},
		{"a cube of the block's type", func() bool { return w.AddPiece(30, 7, 3, 0, 0, 0, Planks) }},
		{"a cube of another", func() bool { return w.AddPiece(30, 7, 3, 7, 7, 7, Brick) }},
		{"paint", func() bool { return w.PaintCube(30, 7, 3, 0, 0, 0, Slate) }},
		{"a carve of a mixed block", func() bool { return w.TakePiece(30, 7, 3, 1, 1, 1) }},
		{"a fitting", func() bool { return w.AddFitting(30, 7, 3, lamp) }},
		{"a fitting taken", func() bool { return w.TakeFitting(30, 7, 3, lamp) }},
		{"pieces", func() bool { return w.PutPieces(30, 7, 3, Stone, func(_, y, _ int) bool { return y < 2 }) }},
		{"top layers", func() bool { return w.SetTopLayers(30, 7, 3, 5, 1) }},
		{"no top layers", func() bool { return w.SetTopLayers(30, 7, 3, 0, 0) }},
		{"a copy", func() bool { return w.CopyCell([3]int{30, 7, 3}, fineWorld(), [3]int{5, 1, 1}, 1, 0) }},
		{"a block's bytes", func() bool { return w.LoadCell(30, 7, 3, whole) == nil }},
		{"a fitting in the air", func() bool { return w.AddFitting(30, 20, 3, lamp) }},
		{"all fittings of a block", func() bool { return w.ClearFittings(30, 20, 3) }},
		{"a chunk's bytes", func() bool { return w.LoadChunk(0, 0, 0, fineWorld().AppendChunk(nil, 0, 0, 0)) == nil }},
		{"a fill", func() bool { return w.FillChunk(0, 0, 0, Stone) }},
	}
	for _, e := range edits {
		before := w.AppendRuns(nil, 0, 0, 0)
		w.AppendChunk(nil, 0, 0, 0)
		was := w.Clone()
		if !e.do() {
			t.Fatalf("%s: refused", e.name)
		}
		got := w.AppendRuns(nil, 0, 0, 0)
		if bytes.Equal(got, before) {
			t.Errorf("%s: the chunk is written as it was before", e.name)
		}
		if fresh := rebuilt(w); !bytes.Equal(got, fresh.AppendRuns(nil, 0, 0, 0)) || !bytes.Equal(w.AppendChunk(nil, 0, 0, 0), fresh.AppendChunk(nil, 0, 0, 0)) {
			t.Errorf("%s: the chunk is not written as it is", e.name)
		}
		if !bytes.Equal(was.AppendRuns(nil, 0, 0, 0), before) || !bytes.Equal(rebuilt(was).AppendRuns(nil, 0, 0, 0), before) {
			t.Errorf("%s: a clone made before it changed", e.name)
		}
	}
}

// rebuilt is chunk (0, 0, 0) of a world, put block by block into a new one.
func rebuilt(w *World) *World {
	out := new(World)
	for i := range chunkBlocks {
		x, y, z := i%ChunkSize, i/(ChunkSize*ChunkSize), i/ChunkSize%ChunkSize
		if b := w.At(x, y, z); b.Opaque() {
			out.PutCubes(x, y, z, w.CubesAt(x, y, z))
		} else {
			out.Set(x, y, z, b)
		}
		for _, f := range w.Fittings(x, y, z) {
			out.AddFitting(x, y, z, f)
		}
	}
	return out
}

// What a caller does with the bytes it was given does not change the next.
func TestTheBytesGivenAreTheCallers(t *testing.T) {
	w := fineWorld()
	want := w.AppendRuns(nil, 0, 0, 0)
	for _, data := range [][]byte{w.AppendRuns(nil, 0, 0, 0), w.AppendChunk(nil, 0, 0, 0)} {
		clear(data)
	}
	if !bytes.Equal(w.AppendRuns(nil, 0, 0, 0), want) || new(World).LoadChunk(0, 0, 0, w.AppendChunk(nil, 0, 0, 0)) != nil {
		t.Error("a caller changed the bytes a chunk keeps")
	}
}

// Workers may write chunks and look at blocks at the same time while nothing
// changes the world. It has a meaning with -race.
func TestAWorldIsReadFromSeveralGoroutines(t *testing.T) {
	w := randomFine(rand.New(rand.NewPCG(8, 459)))
	got := make([][]byte, 8)
	var all sync.WaitGroup
	for i := range got {
		all.Go(func() {
			for _, c := range w.StoredChunks() {
				got[i] = w.AppendChunk(w.AppendRuns(got[i], c[0], c[1], c[2]), c[0], c[1], c[2])
			}
			w.PartAt(30, 7, 3)
		})
	}
	all.Wait()
	for _, g := range got {
		if !bytes.Equal(g, got[0]) {
			t.Fatal("two goroutines wrote different bytes")
		}
	}
}

// Someone who holds a block's Part keeps it as it was: an edit makes another.
func TestAnEditLeavesThePartSomeoneHolds(t *testing.T) {
	w := fineWorld()
	chipped, mixed := w.PartAt(1, 1, 1), w.PartAt(4, 1, 1)
	left, kind := chipped.Left(), mixed.Kind(w.At(4, 1, 1), 0, 0, 0)
	w.TakePiece(1, 1, 1, 0, 0, 0)
	w.AddPiece(1, 1, 1, 0, 7, 0, Stone)
	w.AddPiece(1, 1, 1, 1, 7, 0, Stone)
	w.PaintCube(4, 1, 1, 0, 0, 0, Slate)
	if chipped.Left() != left || !chipped.Has(0, 0, 0) || chipped.Has(0, 7, 0) || mixed.Kind(Stone, 0, 0, 0) != kind {
		t.Error("an edit changed a Part that was held")
	}
}

// A chunk or a block written in a longer way than it need be is refused:
// one world, one form.
func TestALongerWayToWriteTheSameIsRefused(t *testing.T) {
	run := func(b BlockID, n uint64) []byte { return binary.AppendUvarint([]byte{byte(b)}, n) }
	chunk := func(order byte, runs ...[]byte) []byte {
		return append(append([]byte{runsForm, order}, bytes.Join(runs, nil)...), 0, 0)
	}
	if err := new(World).LoadChunk(0, 0, 0, chunk(orderX, run(Stone, 1024), run(Air, chunkBlocks-1024))); err != nil {
		t.Fatalf("a layer of stone: %v", err)
	}
	for name, data := range map[string][]byte{
		"a run in two":            chunk(orderX, run(Stone, 24), run(Stone, 1000), run(Air, chunkBlocks-1024)),
		"all of one block in two": chunk(orderX, run(Stone, 24), run(Stone, chunkBlocks-24)),
		"another order":           chunk(orderZ, run(Stone, 1024), run(Air, chunkBlocks-1024)),
		"a long number":           chunk(orderX, []byte{byte(Stone) | 0x80, 0}, binary.AppendUvarint(nil, chunkBlocks)),
	} {
		if err := new(World).LoadChunk(0, 0, 0, data); !errors.Is(err, ErrChunkData) {
			t.Errorf("%s: %v", name, err)
		}
	}
	if err := new(World).LoadCell(0, 0, 0, []byte{cellForm, byte(Stone) | 0x80, 0, 0, 0}); !errors.Is(err, ErrChunkData) {
		t.Errorf("a block with a long number: %v", err)
	}
}

// FuzzLoadCell: bytes that are no block change nothing, and those that are
// one are the very bytes the block is written as.
func FuzzLoadCell(f *testing.F) {
	w := fineWorld()
	for x := range 6 {
		f.Add(w.AppendCell(nil, x, 1, 1))
	}
	f.Add(w.AppendCell(nil, 1, 9, 1))
	f.Add([]byte{cellForm, byte(Water), 0, 0})
	f.Fuzz(func(t *testing.T, data []byte) {
		w := fineWorld()
		for _, at := range [][3]int{{4, 1, 1}, {9, 1, 1}} {
			if err := w.LoadCell(at[0], at[1], at[2], data); err != nil {
				if !errors.Is(err, ErrChunkData) || !w.Same(fineWorld()) {
					t.Fatalf("refused bytes changed the world: %v", err)
				}
				return
			}
			if got := w.AppendCell(nil, at[0], at[1], at[2]); !bytes.Equal(got, data) {
				t.Fatalf("read %x and wrote %x", data, got)
			}
		}
		// What one block can be, a chunk can hold.
		if err := new(World).LoadChunk(0, 0, 0, w.AppendChunk(nil, 0, 0, 0)); err != nil {
			t.Fatal(err)
		}
	})
}

// A mixed block takes little more memory than its types need: 2 bits a cube
// for 4 types (docs/fine-building.md, "Measured").
func TestAMixedBlockIsSmallInMemory(t *testing.T) {
	r := rand.New(rand.NewPCG(9, 459))
	var before, after runtime.MemStats
	w := new(World)
	w.FillChunk(0, 0, 0, Stone)
	w.Set(0, 0, 0, Planks) // the chunk has its blocks before the count
	runtime.GC()
	runtime.GC() // what a sync.Pool holds goes with the second
	runtime.ReadMemStats(&before)
	const n = 8192
	for i := range n {
		w.PutCubes(i%32, i/1024, i/32%32, randomCubes(r, 4, false))
	}
	runtime.GC()
	runtime.GC() // what a sync.Pool holds goes with the second
	runtime.ReadMemStats(&after)
	if each := (int64(after.HeapAlloc) - int64(before.HeapAlloc)) / n; each < 100 || each > 240 {
		t.Errorf("a block of 4 types takes %d bytes of memory", each)
	}
	runtime.KeepAlive(w)
}
