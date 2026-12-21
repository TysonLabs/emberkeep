package server

import (
	"bytes"
	"errors"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/world"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
)

func TestReadLand(t *testing.T) {
	s, err := New(Config{Seed: 4242, Capacity: 3})
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	if _, err := s.Snapshot().WriteTo(&buf); err != nil {
		t.Fatal(err)
	}
	saved := buf.Bytes()
	land, err := ReadLand(bytes.NewReader(saved))
	if err != nil || land.Seed != 4242 || land.Players != 3 {
		t.Fatalf("read %+v, %v", land, err)
	}
	for _, bad := range [][]byte{nil, []byte("EMBERKEEP-WORLD\n"), saved[:len(saveMagic)+5], append([]byte("NOT-A-WORLD-FILE\n"), saved[len(saveMagic):]...)} {
		if _, err := ReadLand(bytes.NewReader(bad)); !errors.Is(err, ErrSave) {
			t.Errorf("%q read as a world: %v", bad, err)
		}
	}
}

// A world saved before the world grew taller (#368) was 128 blocks tall,
// with the land on its floor. It is lifted as it is read: the same land
// and what players built, the players standing where they stood, and the
// rock under it, as a new world would have.
func TestASaveFromBeforeTheWorldGrewTallIsLifted(t *testing.T) {
	s := newServer(t, 1)
	ann := join(t, s, "Ann")
	ann.hear()
	p := s.at(ann.who)
	x, z := int(p.pos[0])+4, int(p.pos[2])+4
	y := s.land.Ground(x, z)
	s.world.Set(x, y+2, z, world.Brick)
	s.world.Carve(x, y-1, z, func(sx, sy, sz int) bool { return sy > 3 })
	var old bytes.Buffer
	if _, err := s.Snapshot().writeForm(&old, tallForm-1); err != nil {
		t.Fatal(err)
	}
	loaded, err := Load(bytes.NewReader(old.Bytes()), 0)
	if err != nil {
		t.Fatal(err)
	}
	if !loaded.world.Same(s.world) {
		t.Error("the lifted world is not the world that was saved")
	}
	if got := loaded.players[0].pos; got != p.pos {
		t.Errorf("Ann stands at %v, want %v", got, p.pos)
	}
	if !loaded.Changed() {
		t.Error("a lifted world is not saved again in the new form")
	}
	// The old form had nothing under Lift, and nothing above 128 blocks.
	if _, err := Load(bytes.NewReader(old.Bytes()), 0); err != nil {
		t.Fatal(err)
	}

	// A world from before that grows gets the land a new world has, with
	// no step where the old land meets the new.
	var bare bytes.Buffer
	if _, err := newServer(t, 1).Snapshot().writeForm(&bare, tallForm-1); err != nil {
		t.Fatal(err)
	}
	grown, err := Load(bytes.NewReader(bare.Bytes()), 2)
	if err != nil {
		t.Fatal(err)
	}
	if !grown.world.Same(newServer(t, 2).world) {
		t.Error("a lifted world that grew is not the world for two")
	}
}

// A world of the old form with a chunk above its old top cannot be lifted
// into the world: it is refused, not cut.
func TestAnOldSaveWithAChunkTooHighIsRefused(t *testing.T) {
	s := newServer(t, 1)
	// Chunk layer 4 of the old world, past its top: 128 blocks tall.
	s.world.Set(100, (worldgen.RockChunks+oldChunksY)*world.ChunkSize, 100, world.Brick)
	var old bytes.Buffer
	if _, err := s.Snapshot().writeForm(&old, tallForm-1); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(bytes.NewReader(old.Bytes()), 0); !errors.Is(err, ErrSave) {
		t.Errorf("an old save with a chunk too high loaded: %v", err)
	}
}
