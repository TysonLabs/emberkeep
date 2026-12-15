package world

import (
	"encoding/binary"
	"errors"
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
	if data := w.AppendChunk([]byte{9, 9}, 0, 0, 0); data[0] != 9 || data[2] != chunkForm {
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
	good := mixed().AppendChunk(nil, 0, 0, 0)
	air := new(World).AppendChunk(nil, 0, 0, 0)
	run := func(b BlockID, n uint64) []byte { return binary.AppendUvarint([]byte{byte(b)}, n) }
	whole := func(parts ...byte) []byte {
		out := append([]byte{chunkForm}, run(Stone, chunkBlocks)...)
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
		"a run of nothing":             append([]byte{chunkForm}, append(run(Stone, 0), air[1:]...)...),
		"a run past the end":           append([]byte{chunkForm}, append(run(Stone, chunkBlocks+1), 0)...),
		"a huge run":                   append([]byte{chunkForm}, append(run(Stone, 1<<62), 0)...),
		"a run with no end":            {chunkForm, byte(Stone), 0x80},
		"a block there is not":         append([]byte{chunkForm}, append(run(blockCount, chunkBlocks), 0)...),
		"no count of lost pieces":      whole(),
		"a count with no pieces":       whole(1),
		"a huge count":                 append(whole(), binary.AppendUvarint(nil, 1<<60)...),
		"a block with every piece":     whole(append([]byte{1}, lost(5, 0xFF)...)...),
		"a block with no piece":        whole(append([]byte{1}, lost(5, 0)...)...),
		"lost pieces out of order":     whole(append(append([]byte{2}, lost(5, 0x0F)...), half...)...),
		"lost pieces past the end":     whole(append([]byte{1}, lost(chunkBlocks, 0x0F)...)...),
		"air that has lost pieces":     append(append([]byte{chunkForm}, run(Air, chunkBlocks)...), append([]byte{1}, half...)...),
		"water that has lost pieces":   append(append([]byte{chunkForm}, run(Water, chunkBlocks)...), append([]byte{1}, half...)...),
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
