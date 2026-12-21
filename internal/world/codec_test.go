package world

import (
	"bytes"
	"compress/flate"
	"encoding/binary"
	"errors"
	"math/rand/v2"
	"testing"
)

// mixed is a world with blocks in three chunks, some of which have lost
// pieces.
func mixed() *World {
	w := new(World)
	for x := 0; x < 40; x++ {
		for z := 0; z < 20; z++ {
			w.Set(x, 3, z, Stone)
			w.Set(x, 4, z, BlockID(1+(x+z)%3))
		}
	}
	w.Set(5, 40, 5, Water)
	w.Carve(3, 3, 3, func(sx, sy, sz int) bool { return sy > 3 })
	w.Carve(31, 3, 0, func(sx, sy, sz int) bool { return sx == 0 && sz == 7 })
	w.Carve(33, 3, 10, func(sx, sy, sz int) bool { return sx+sy+sz < 4 })
	return w
}

func TestAChunkSurvivesBeingWrittenAndRead(t *testing.T) {
	w := mixed()
	stored := w.StoredChunks()
	if len(stored) != w.Chunks() || len(stored) != 3 {
		t.Fatalf("%d chunks listed, %d stored", len(stored), w.Chunks())
	}
	for i := 1; i < len(stored); i++ {
		a, b := stored[i-1], stored[i]
		if !(a[1] < b[1] || (a[1] == b[1] && (a[2] < b[2] || (a[2] == b[2] && a[0] < b[0])))) {
			t.Errorf("the chunks are out of order: %v before %v", a, b)
		}
	}
	got := new(World)
	total := 0
	for _, c := range stored {
		data := w.AppendChunk(nil, c[0], c[1], c[2])
		total += len(data)
		if err := got.LoadChunk(c[0], c[1], c[2], data); err != nil {
			t.Fatalf("chunk %v: %v", c, err)
		}
		// Written again, it is the same bytes.
		if again := got.AppendChunk(nil, c[0], c[1], c[2]); string(again) != string(data) {
			t.Errorf("chunk %v is written differently the second time", c)
		}
	}
	if !got.Same(w) || !w.Same(got) {
		t.Fatal("the world read back is not the world written")
	}
	if p := got.PartAt(3, 3, 3); p == nil || p.Left() != w.PartAt(3, 3, 3).Left() || p.Has(0, 7, 0) || !p.Has(0, 0, 0) {
		t.Error("a block read back has the wrong pieces")
	}
	if total > 3*2000 {
		t.Errorf("three simple chunks took %d bytes", total)
	}
	// It is added to the end of what was there.
	if data := w.AppendChunk([]byte{9, 9}, 0, 0, 0); data[0] != 9 || data[2] != runsForm && data[2] != packedForm {
		t.Error("the chunk was not added to the end")
	}
}

func TestLoadingReplacesTheChunk(t *testing.T) {
	w := mixed()
	empty := new(World).AppendChunk(nil, 0, 0, 0)
	if len(empty) > 8 {
		t.Errorf("a chunk of air takes %d bytes", len(empty))
	}
	// Outside the world it is written as air too.
	if string(w.AppendChunk(nil, -1, 0, 0)) != string(empty) || string(w.AppendChunk(nil, 0, WorldChunksY, 0)) != string(empty) {
		t.Error("a chunk outside the world is not written as air")
	}
	if err := w.LoadChunk(0, 0, 0, empty); err != nil {
		t.Fatal(err)
	}
	if w.Chunk(0, 0, 0) != nil || w.PartAt(3, 3, 3) != nil || w.PartAt(31, 3, 0) != nil || w.At(3, 3, 3) != Air {
		t.Error("the old chunk, or its lost pieces, are still there")
	}
	// The chunk beside it is untouched.
	if w.PartAt(33, 3, 10) == nil || w.At(33, 3, 10) != Stone || w.Chunks() != 2 {
		t.Error("loading one chunk changed another")
	}
	// Loading a parted chunk over a parted chunk keeps the count right:
	// the block can then be made whole and parted again.
	from := mixed()
	data := from.AppendChunk(nil, 0, 0, 0)
	for range 2 {
		if err := w.LoadChunk(0, 0, 0, data); err != nil {
			t.Fatal(err)
		}
	}
	if !w.Same(from) {
		t.Fatal("loaded twice, the world is not the one written")
	}
	w.Set(3, 3, 3, Stone)
	w.Set(31, 3, 0, Stone)
	if w.PartAt(3, 3, 3) != nil || w.parted[0] != 0 || len(w.parts) != 1 {
		t.Errorf("after mending, %d blocks of the chunk are parted and %d of the world", w.parted[0], len(w.parts))
	}
}

func TestBytesThatAreNotAChunkAreRefused(t *testing.T) {
	good := mixed().AppendRuns(nil, 0, 0, 0)
	air := new(World).AppendRuns(nil, 0, 0, 0)
	run := func(b BlockID, n uint64) []byte { return binary.AppendUvarint([]byte{byte(b)}, n) }
	whole := func(parts ...byte) []byte {
		out := append([]byte{runsForm, orderX}, run(Stone, chunkBlocks)...)
		return append(out, parts...)
	}
	lost := func(at int, fill byte) []byte {
		out := []byte{byte(at), byte(at >> 8)}
		for range partBytes {
			out = append(out, fill)
		}
		return out
	}
	half := lost(5, 0x0F)
	cases := map[string][]byte{
		"nothing":                      nil,
		"another form":                 append([]byte{chunkForm + 1}, good[1:]...),
		"cut short in the blocks":      good[:10],
		"cut short in the lost pieces": good[:len(good)-1],
		"more after the end":           append(append([]byte{}, good...), 0),
		"no order":                     {runsForm},
		"an order there is not":        append([]byte{runsForm, orders}, good[2:]...),
		"a run of nothing":             append([]byte{runsForm, orderX}, append(run(Stone, 0), air[2:]...)...),
		"a run past the end":           append([]byte{runsForm, orderX}, append(run(Stone, chunkBlocks+1), 0)...),
		"a huge run":                   append([]byte{runsForm, orderX}, append(run(Stone, 1<<62), 0)...),
		"a run with no end":            {runsForm, orderY, byte(Stone), 0x80},
		"a block there is not":         append([]byte{runsForm, orderZ}, append(run(blockCount, chunkBlocks), 0)...),
		"no count of lost pieces":      whole(),
		"a count with no pieces":       whole(1),
		"a huge count":                 append(whole(), binary.AppendUvarint(nil, 1<<60)...),
		"a block with every piece":     whole(append([]byte{1}, lost(5, 0xFF)...)...),
		"a block with no piece":        whole(append([]byte{1}, lost(5, 0)...)...),
		"lost pieces out of order":     whole(append(append([]byte{2}, lost(5, 0x0F)...), half...)...),
		"lost pieces past the end":     whole(append([]byte{1}, lost(chunkBlocks, 0x0F)...)...),
		"air that has lost pieces":     append(append([]byte{runsForm, orderX}, run(Air, chunkBlocks)...), append([]byte{1}, half...)...),
		"water that has lost pieces":   append(append([]byte{runsForm, orderX}, run(Water, chunkBlocks)...), append([]byte{1}, half...)...),
	}
	for name, data := range cases {
		w := mixed()
		err := w.LoadChunk(0, 0, 0, data)
		if !errors.Is(err, ErrChunkData) {
			t.Errorf("%s: %v", name, err)
		}
		if !w.Same(mixed()) {
			t.Errorf("%s: the world was changed", name)
		}
	}
	w := mixed()
	for _, c := range [][3]int{{-1, 0, 0}, {WorldChunksX, 0, 0}, {0, WorldChunksY, 0}, {0, 0, -1}} {
		if err := w.LoadChunk(c[0], c[1], c[2], good); !errors.Is(err, ErrChunkData) {
			t.Errorf("chunk %v outside the world: %v", c, err)
		}
	}
	// The good cases the bad ones were made from do load.
	if err := w.LoadChunk(1, 1, 1, whole(append([]byte{1}, half...)...)); err != nil || w.PartAt(32+5, 32, 32).Left() != 256 {
		t.Errorf("a whole chunk of stone with one parted block: %v", err)
	}
}

func FuzzLoadChunk(f *testing.F) {
	f.Add(mixed().AppendChunk(nil, 0, 0, 0))
	f.Add(mixed().AppendChunk(nil, 1, 0, 0))
	f.Add(new(World).AppendChunk(nil, 0, 0, 0))
	f.Fuzz(func(t *testing.T, data []byte) {
		w := new(World)
		if err := w.LoadChunk(2, 1, 3, data); err != nil {
			if w.Chunks() != 0 || len(w.parts) != 0 {
				t.Fatal("refused bytes changed the world")
			}
			return
		}
		// What loads is written back as the same world.
		again := new(World)
		if err := again.LoadChunk(2, 1, 3, w.AppendChunk(nil, 2, 1, 3)); err != nil || !again.Same(w) {
			t.Fatalf("a chunk that loaded does not survive being written: %v", err)
		}
	})
}

// A chunk is written in the order that takes the fewest runs: a wall along
// Z or a tower goes up each column (orderY), a stair climbing along X goes
// along Z (orderZ), and flat layers along X (orderX). Each reads
// back as the same blocks, and a wall takes a few runs, not two a row.
func TestAChunkIsWrittenInItsShortestOrder(t *testing.T) {
	for _, c := range []struct {
		name  string
		block func(x, y, z int) bool
		order byte
	}{
		{"layers", func(x, y, z int) bool { return y < 10 || y == 20 && z%2 == 0 }, orderX},
		{"a wall along Z", func(x, y, z int) bool { return x >= 10 && x < 14 }, orderY},
		{"a stair along X", func(x, y, z int) bool { return y < x }, orderZ},
		{"a round tower", func(x, y, z int) bool { return (x-16)*(x-16)+(z-16)*(z-16) < 100 && y < 25 }, orderY},
	} {
		w := new(World)
		for y := range ChunkSize {
			for z := range ChunkSize {
				for x := range ChunkSize {
					if c.block(x, y, z) {
						w.Set(32+x, 64+y, 96+z, Stone)
					}
				}
			}
		}
		w.Set(32+31, 64+31, 96+31, Water) // one odd block, at the far corner
		w.Carve(32+12, 64+5, 96+3, func(sx, sy, sz int) bool { return sy > 3 })
		data := w.AppendRuns(nil, 1, 2, 3)
		if data[0] != runsForm || data[1] != c.order {
			t.Errorf("%s: written in order %d, want %d", c.name, data[1], c.order)
		}
		if len(data) > 1400 {
			t.Errorf("%s: %d bytes", c.name, len(data))
		}
		got := new(World)
		if err := got.LoadChunk(1, 2, 3, data); err != nil || !got.Same(w) || !w.Same(got) {
			t.Errorf("%s: read back as another chunk: %v", c.name, err)
		}
	}
}

// Chunks written in forms 1 and 2, before the order, still read: their
// runs are in the stored order.
func TestOlderChunkFormsRead(t *testing.T) {
	run := func(b BlockID, n uint64) []byte { return binary.AppendUvarint([]byte{byte(b)}, n) }
	half := uint64(chunkBlocks / 2)
	for _, form := range []byte{1, 2} {
		// Stone in the lower half of the chunk, air above.
		data := append(append([]byte{form}, run(Stone, half)...), run(Air, half)...)
		data = append(data, 0)
		w := new(World)
		if err := w.LoadChunk(0, 0, 0, data); err != nil {
			t.Fatalf("form %d: %v", form, err)
		}
		if w.At(31, 15, 31) != Stone || w.At(0, 16, 0) != Air {
			t.Errorf("form %d read as other blocks", form)
		}
	}
}

// The order chosen takes the fewest runs: the fast count of changes,
// eight bytes at a time, agrees with counting the runs one block at a time.
func TestTheChosenOrderTakesTheFewestRuns(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	for trial := range 60 {
		w := new(World)
		// Boxes of a few blocks, some long along one axis, so each order
		// wins sometimes.
		for range 1 + trial%12 {
			x0, y0, z0 := r.IntN(32), r.IntN(32), r.IntN(32)
			sx, sy, sz := 1+r.IntN(32), 1+r.IntN(32), 1+r.IntN(32)
			b := BlockID(1 + r.IntN(3))
			for x := x0; x < min(32, x0+sx); x++ {
				for y := y0; y < min(32, y0+sy); y++ {
					for z := z0; z < min(32, z0+sz); z++ {
						w.Set(x, y, z, b)
					}
				}
			}
		}
		c := w.Chunk(0, 0, 0)
		if c == nil || c.blocks == nil {
			continue
		}
		var runs [orders]int
		for o := range orders {
			runs[o] = 1
			for k := 1; k < chunkBlocks; k++ {
				if c.get(int(scans[o][k])) != c.get(int(scans[o][k-1])) {
					runs[o]++
				}
			}
		}
		got := fewestRuns(c)
		if runs[got] != min(runs[0], runs[1], runs[2]) {
			t.Fatalf("trial %d: chose order %d with %d runs, of %v", trial, got, runs[got], runs)
		}
		data := w.AppendChunk(nil, 0, 0, 0)
		back := new(World)
		if err := back.LoadChunk(0, 0, 0, data); err != nil || !back.Same(w) {
			t.Fatalf("trial %d: read back as another chunk: %v", trial, err)
		}
	}
}

// A chunk with much in it is sent packed (form 4, #429): shorter than its
// form 3 bytes, and read back as the same blocks. A chunk that is all one
// block stays in form 3, which is shorter.
func TestABusyChunkIsSentPacked(t *testing.T) {
	w := new(World)
	for x := range ChunkSize {
		for z := range ChunkSize {
			for y := range ChunkSize {
				// A wall with windows, courses of two stones and a floor.
				if x < 4 || z < 4 || y < 2 {
					b := Stone
					if (x+y)%3 == 0 {
						b = Brick
					}
					if y%6 == 3 && (x+z)%8 == 0 {
						b = Air
					}
					w.Set(32+x, 64+y, 96+z, b)
				}
			}
		}
	}
	w.Carve(32+1, 64+5, 96+1, func(sx, sy, sz int) bool { return sy > 3 })
	runs := w.AppendRuns(nil, 1, 2, 3)
	packed := w.AppendChunk(nil, 1, 2, 3)
	if packed[0] != packedForm || len(packed) >= len(runs)/2 {
		t.Fatalf("form %d, %d bytes packed of %d", packed[0], len(packed), len(runs))
	}
	got := new(World)
	if err := got.LoadChunk(1, 2, 3, packed); err != nil {
		t.Fatal(err)
	}
	if !got.Same(w) || !w.Same(got) || got.PartAt(33, 69, 97) == nil {
		t.Fatal("the packed chunk read back is not the chunk written")
	}
	one := new(World)
	one.FillChunk(0, 0, 0, Stone)
	if data := one.AppendChunk(nil, 0, 0, 0); data[0] != runsForm {
		t.Errorf("a chunk all of stone is written in form %d", data[0])
	}
}

// The packed length costs only its actual uvarint bytes. A sparse edited
// chunk whose packed form is a little shorter is still sent packed.
func TestAChunkIsPackedWheneverPackingIsShorter(t *testing.T) {
	w := new(World)
	blocks := [...]struct {
		x, y, z int
		b       BlockID
	}{
		{2, 30, 20, Dirt}, {6, 1, 9, Grass}, {14, 25, 6, Stone},
		{19, 12, 10, Dirt}, {27, 11, 6, Grass}, {26, 31, 25, Log},
		{18, 9, 11, Stone}, {31, 31, 3, Brick}, {27, 31, 18, Brick},
		{3, 15, 30, Dirt}, {13, 16, 23, Leaves}, {21, 24, 25, Dirt},
		{0, 14, 9, Grass}, {6, 30, 8, Sand}, {27, 7, 27, Grass},
		{7, 18, 15, Log}, {28, 6, 8, Leaves}, {27, 11, 10, Planks},
		{24, 10, 16, Sand},
	}
	for _, p := range blocks {
		w.Set(p.x, p.y, p.z, p.b)
	}
	runs := w.AppendRuns(nil, 0, 0, 0)
	var compressed bytes.Buffer
	z, _ := flate.NewWriter(&compressed, flate.BestSpeed)
	_, _ = z.Write(runs[1:])
	_ = z.Close()
	packedLen := 1 + len(binary.AppendUvarint(nil, uint64(len(runs)-1))) + compressed.Len()
	if packedLen >= len(runs) {
		t.Fatalf("test chunk does not pack shorter: %d >= %d", packedLen, len(runs))
	}
	if got := w.AppendChunk(nil, 0, 0, 0); got[0] != packedForm || len(got) != packedLen {
		t.Errorf("got form %d taking %d bytes, want form 4 taking %d", got[0], len(got), packedLen)
	}
}

// Packed bytes are checked as they are unpacked: a length that is too big
// is refused before anything is unpacked, and a stream that gives more or
// fewer bytes than it says, or bytes after it, is refused.
func TestPackedBytesThatAreNotAChunkAreRefused(t *testing.T) {
	w := mixed()
	good := w.AppendChunk(nil, 0, 0, 0)
	if good[0] != packedForm {
		t.Fatalf("the mixed chunk is written in form %d", good[0])
	}
	n, k := binary.Uvarint(good[1:])
	stream := good[1+k:]
	pack := func(b []byte) []byte {
		var out bytes.Buffer
		z, _ := flate.NewWriter(&out, flate.BestSpeed)
		z.Write(b)
		z.Close()
		return out.Bytes()
	}
	with := func(length uint64, s []byte) []byte {
		return append(binary.AppendUvarint([]byte{packedForm}, length), s...)
	}
	runs := w.AppendRuns(nil, 0, 0, 0)[1:]
	cases := map[string][]byte{
		"no length":          {packedForm},
		"a length of 0":      with(0, stream),
		"a huge length":      with(1<<40, stream),
		"a length too long":  with(n+1, stream),
		"a length too short": with(n-1, stream),
		"bytes after":        append(with(n, stream), 0),
		"no stream":          with(n, nil),
		"a broken stream":    with(n, append([]byte{0xFF, 0xFF}, stream...)),
		"runs that are bad":  with(uint64(len(runs)), pack(append([]byte{orders}, runs[1:]...))),
	}
	for name, data := range cases {
		before := new(World)
		if err := before.LoadChunk(0, 0, 0, data); !errors.Is(err, ErrChunkData) {
			t.Errorf("%s: %v", name, err)
		}
	}
}
