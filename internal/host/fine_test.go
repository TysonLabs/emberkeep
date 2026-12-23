package host_test

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/TysonLabs/emberkeep/internal/host"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/server"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// Two players build in fine detail over a real connection
// (docs/fine-building.md): a block of two types, paint, small things and
// undo reach the other game a block at a time; a request on another's land
// does nothing; and who comes later, and the saved world, have it all.
func TestTwoPlayersBuildInFineDetail(t *testing.T) {
	s := newServer(t, 2)
	hers := own(s, 1)
	hers[1]++
	path := filepath.Join(t.TempDir(), "world.emberkeep")
	h := start(t, s, host.Options{SavePath: path, SaveEvery: time.Hour})
	annID, bobID := newID(t), newID(t)
	ann, err := h.join(annID, "Ann", "")
	if err != nil {
		t.Fatal(err)
	}
	bob, err := h.join(bobID, "Bob", "")
	if err != nil {
		t.Fatal(err)
	}
	x, y, z := hers[0], hers[1], hers[2]
	lamp := world.Fitting{ID: world.LitFitting, At: [3]uint8{12, 12, 12}, Turn: 2, Mirror: true}
	chunks := bob.chunks

	ann.link.Send(proto.EditStep{})
	ann.link.Send(proto.PlacePiece{Cell: hers, Size: 4, Block: world.Stone})
	ann.link.Send(proto.PlacePiece{Cell: hers, Sub: [3]int{4, 0, 0}, Size: 4, Block: world.Planks})
	ann.link.Send(proto.Paint{Cell: hers, Size: 1, Block: world.Brick})
	ann.link.Send(proto.EditStep{})
	ann.link.Send(proto.PlaceFitting{Cell: hers, Fitting: lamp})
	done := func(p *player) func() bool {
		return func() bool {
			return p.world.CubeAt(x, y, z, 0, 0, 0) == world.Brick && p.world.CubeAt(x, y, z, 1, 0, 0) == world.Stone &&
				p.world.CubeAt(x, y, z, 4, 0, 0) == world.Planks && len(p.world.Fittings(x, y, z)) == 1 && p.world.Fittings(x, y, z)[0] == lamp
		}
	}
	bob.until("what Ann built", done(bob))
	ann.until("what she built", done(ann))
	if bob.cells != 4 || bob.chunks != chunks {
		t.Errorf("Bob was told %d blocks and %d chunks for 4 edits of one block", bob.cells, bob.chunks-chunks)
	}

	// Bob may change none of it, and each refusal puts his own copy right.
	before := bob.cells
	bob.link.Send(proto.TakeFitting{Cell: hers, Fitting: lamp})
	bob.link.Send(proto.Paint{Cell: hers, Size: world.Parts, Block: world.Sand})
	bob.link.Send(proto.PlaceFitting{Cell: hers, Fitting: world.Fitting{ID: 7}})
	bob.link.Send(proto.Undo{}) // his own steps: none
	bob.until("three refusals", func() bool { return bob.cells == before+3 })
	if !done(bob)() {
		t.Error("Bob changed what Ann built")
	}

	// She takes the lamp back with undo, and puts it there again.
	ann.link.Send(proto.Undo{})
	bob.until("the lamp to go", func() bool { return len(bob.world.Fittings(x, y, z)) == 0 })
	ann.link.Send(proto.Redo{})
	bob.until("the lamp to come back", done(bob))

	// Bob comes back later and gets it all with the world.
	bob.link.Close()
	ann.until("Bob to go", func() bool { _, there := ann.others[2]; return !there })
	again, err := h.join(bobID, "Bob", "")
	if err != nil {
		t.Fatal(err)
	}
	if !done(again)() {
		t.Error("the world Bob joined does not have what Ann built")
	}
	if err := h.stop(); err != nil {
		t.Fatal(err)
	}
	loaded, err := server.LoadFile(path, 0)
	if err != nil {
		t.Fatal(err)
	}
	if !loaded.World().Same(s.World()) || !again.world.Same(s.World()) {
		t.Error("the saved world, or Bob's copy, is not the server's")
	}
}
