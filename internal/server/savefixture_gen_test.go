//go:build fixturegen

package server

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	"github.com/TysonLabs/emberkeep/internal/myblock"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/world"
)

var (
	fixtureOut    = flag.String("fixture-out", "testdata/saves", "the folder the saved world is written to")
	fixtureCommit = flag.String("fixture-commit", "", "the commit this build is, for the manifest")
)

// TestWriteSaveFixture saves a small world in the form this build writes,
// with what players keep in it, and a manifest of what it holds, for
// TestEverySavedFormLoads (docs/architecture.md, "Saved worlds carry
// forward"). Run it once for each new save form:
//
//	go test -tags fixturegen -run TestWriteSaveFixture ./internal/server/ -args -fixture-commit $(git rev-parse --short HEAD)
//
// Older forms' worlds were written by the same test at the commit that
// brought in their form, and are never written again.
func TestWriteSaveFixture(t *testing.T) {
	t.Parallel()
	for more, layout := range map[string]hexgrid.Layout{"": hexgrid.Old, "-home": hexgrid.Home} {
		t.Run("form"+more, func(t *testing.T) { writeSaveFixture(t, more, layout) })
	}
}

func writeSaveFixture(t *testing.T, more string, layout hexgrid.Layout) {
	t.Parallel()
	s := oldServer(t, 2)
	if layout == hexgrid.Home {
		s = homeServer(t, 2)
		s.land.KeepStage = 2
	}
	ann, bob := join(t, s, "Ann"), join(t, s, "Bob")
	m := fixtureManifest{Commit: *fixtureCommit, Seed: s.land.Seed, Hexes: s.land.Players, Zones: s.land.Zones(), Layout: s.land.Layout, KeepStage: s.land.KeepStage}

	// Ann: a blueprint and a workshop build, an own block, placed on her
	// land with bricks under it.
	saveBrick(s, ann.who, 2)
	moss := myblock.Blank(myblock.Small)
	moss.Name = "Moss"
	for i := range moss.Pixels {
		moss.Pixels[i] = byte(i % 3)
	}
	s.Handle(ann.who, proto.PaintBlock{Slot: 4, Block: moss})
	mine, _ := world.Custom(ann.who-1, 4)
	at := own(s, ann.who)
	for _, c := range [][4]int{
		{at[0], at[1], at[2], int(world.Brick)},
		{at[0], at[1] + 1, at[2], int(world.Brick)},
		{at[0] + 1, at[1], at[2], int(mine)},
	} {
		s.Handle(ann.who, proto.Place{Cell: [3]int{c[0], c[1], c[2]}, Size: 1, Block: world.BlockID(c[3])})
		m.Cells = append(m.Cells, c)
	}
	// Bob: a brick on his land.
	s.Handle(bob.who, proto.Travel{To: proto.Land})
	his := own(s, bob.who)
	s.Handle(bob.who, proto.Place{Cell: his, Size: 1, Block: world.Brick})
	m.Cells = append(m.Cells, [4]int{his[0], his[1], his[2], int(world.Brick)})
	for _, c := range m.Cells {
		if got := s.world.At(c[0], c[1], c[2]); got != world.BlockID(c[3]) {
			t.Fatalf("the block at %v is %v, not placed", c, got)
		}
	}

	// What keepers carry: levels, gear and deeds.
	p := s.at(ann.who)
	p.char.Level, p.char.XP = 5, 37
	p.kit.Essence, p.kit.Fragments, p.kit.Embers = 12, 3, 1
	p.deeds.Cleared, p.deeds.Hearth = []string{"glasshouse"}, 1
	q := s.at(bob.who)
	q.char.Level, q.char.XP = 2, 9
	q.kit.Essence = 4
	fixtureExtras(t, s, &m)

	n := s.Snapshot()
	m.Form = saveForm
	// Only the chunk columns with the players' blocks, and the heart's
	// middle, are kept, so the file stays small.
	keep := map[[2]int]bool{}
	for _, c := range m.Cells {
		keep[[2]int{c[0] / world.ChunkSize, c[2] / world.ChunkSize}] = true
	}
	hx, hz := s.land.Grid().Centre(hexgrid.Hex{})
	keep[[2]int{int(hx) / world.ChunkSize, int(hz) / world.ChunkSize}] = true
	var at2 [][3]int
	var chunks [][]byte
	for i, c := range n.at {
		if keep[[2]int{c[0], c[2]}] {
			at2, chunks = append(at2, c), append(chunks, n.chunks[i])
		}
	}
	n.at, n.chunks, n.waiting = at2, chunks, nil

	for _, p := range s.players {
		fp := fixturePlayer{Name: p.name, Level: p.char.Level, XP: p.char.XP, Blueprints: map[int]string{}, Blocks: map[int]string{},
			Room: s.workshops[p.number] != nil, Pieces: len(p.kit.Pieces), Essence: p.kit.Essence, Fragments: p.kit.Fragments,
			Embers: p.kit.Embers, Cleared: p.deeds.Cleared, Hearth: p.deeds.Hearth}
		for slot, data := range p.blueprints {
			if data != nil {
				fp.Blueprints[slot] = p.names[slot]
			}
		}
		for slot, b := range p.blocks {
			if b != nil {
				fp.Blocks[slot] = b.Name
			}
		}
		for _, sl := range p.bar {
			fp.Bar = append(fp.Bar, [2]int{int(sl.Kind), sl.Index})
		}
		fixturePlayerExtras(p, &fp)
		m.Players = append(m.Players, fp)
	}

	var buf bytes.Buffer
	if _, err := n.WriteTo(&buf); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(bytes.NewReader(buf.Bytes()), 0); err != nil {
		t.Fatalf("the saved world does not load in the build that saved it: %v", err)
	}
	name := filepath.Join(*fixtureOut, fmt.Sprintf("form-%02d%s", m.Form, more))
	if err := os.WriteFile(name+".emberkeep", buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	js, _ := json.MarshalIndent(m, "", "  ")
	if err := os.WriteFile(name+".json", append(js, '\n'), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Logf("wrote %s.emberkeep: %d bytes, %d chunks", name, buf.Len(), len(n.at))
}
