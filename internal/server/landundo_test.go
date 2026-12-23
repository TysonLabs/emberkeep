package server

import (
	"bytes"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/build"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/workshop"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// An undo on the land that would put a block in a body is not done at all:
// the player is told, and the step waits for them to step out of the way.
func TestUndoOnTheLandWaitsForABody(t *testing.T) {
	t.Parallel()
	s := newServer(t, 1)
	ann := join(t, s, "Ann")
	at := own(s, ann.who)
	far := [3]int{at[0] + 2, at[1], at[2]}
	for _, c := range [][3]int{at, far} {
		s.Handle(ann.who, proto.Place{Cell: c, Size: 1, Block: world.Brick})
	}
	s.Handle(ann.who, proto.EditStep{})
	for _, c := range [][3]int{at, far} {
		s.Handle(ann.who, proto.Break{Cell: c, Size: 1})
	}
	p := s.at(ann.who)
	was := p.pos
	p.pos = [3]float64{float64(at[0]) + 0.5, float64(at[1]), float64(at[2]) + 0.5}
	ann.hear()
	if n := s.Handle(ann.who, proto.Undo{}); n != 0 || s.World().At(far[0], far[1], far[2]) != world.Air {
		t.Errorf("undo put back %d blocks while she stood in the way", n)
	}
	if !toldToStepAside(s.Events(ann.who)) {
		t.Error("she was not told to step aside")
	}
	p.pos = was
	if n := s.Handle(ann.who, proto.Undo{}); n != 2 {
		t.Errorf("out of the way, undo put back %d blocks, want 2", n)
	}
	// Redo of a place waits in the same way.
	s.Handle(ann.who, proto.Undo{})
	p.pos = [3]float64{float64(at[0]) + 0.5, float64(at[1]), float64(at[2]) + 0.5}
	s.Events(ann.who)
	if n := s.Handle(ann.who, proto.Redo{}); n != 0 || !toldToStepAside(s.Events(ann.who)) {
		t.Errorf("redo put %d blocks in her, or did not say why not", n)
	}
	p.pos = was
	if n := s.Handle(ann.who, proto.Redo{}); n != 2 {
		t.Errorf("out of the way, redo placed %d blocks, want 2", n)
	}
	ann.hear()
}

// The steps are capped, are the player's own, end with a new edit, and are
// forgotten when the player leaves.
func TestStepsOnTheLand(t *testing.T) {
	t.Parallel()
	s := newServer(t, 2)
	ann, bob := join(t, s, "Ann"), join(t, s, "Bob")
	at := own(s, ann.who)
	at[1] += 5
	const more = maxLandSteps + 3
	cell := func(i int) [3]int { return [3]int{at[0], at[1] + i, at[2]} }
	place := func(i int) {
		t.Helper()
		s.Handle(ann.who, proto.EditStep{})
		if s.Handle(ann.who, proto.Place{Cell: cell(i), Size: 1, Block: world.Brick}) != 1 {
			t.Fatalf("block %d was not placed", i)
		}
	}
	left := func() (n int) {
		for i := range more {
			if c := cell(i); s.World().At(c[0], c[1], c[2]) == world.Brick {
				n++
			}
		}
		return n
	}
	for i := range more {
		place(i)
	}
	if s.Handle(bob.who, proto.Undo{}) != 0 || left() != more {
		t.Fatal("Bob undid what Ann did")
	}
	for range more {
		s.Handle(ann.who, proto.Undo{})
	}
	if left() != more-maxLandSteps {
		t.Fatalf("%d blocks are left, want %d: %d steps are kept", left(), more-maxLandSteps, maxLandSteps)
	}
	s.Handle(ann.who, proto.Redo{})
	place(more - 1)
	if n := s.Handle(ann.who, proto.Redo{}); n != 0 {
		t.Error("a redo after a new edit did something")
	}
	was := left()
	s.Leave(ann.who)
	ann = join(t, s, "Ann")
	if s.Handle(ann.who, proto.Undo{}) != 0 || left() != was {
		t.Error("steps from before she left were kept")
	}
	ann.hear()
}

// The blocks of all steps are capped: the oldest go first, and a press that
// is too long alone goes on as another step.
func TestTheBlocksOfStepsAreCapped(t *testing.T) {
	t.Parallel()
	step := func(from, n int) (s build.Step) {
		for i := range n {
			s.Cells, s.Was, s.Now = append(s.Cells, [3]int{from + i, 0, 0}), append(s.Was, []byte{1}), append(s.Now, []byte{2})
		}
		return s
	}
	total := func(h *landHistory) (n int) {
		for _, s := range h.undo {
			n += len(s.Cells)
		}
		return n
	}
	var h landHistory
	h.add(step(0, maxLandBlocks/2))
	h.open = false
	h.add(step(0, maxLandBlocks/2))
	if len(h.undo) != 2 || total(&h) != maxLandBlocks {
		t.Fatalf("%d steps of %d blocks, want two that fill the limit", len(h.undo), total(&h))
	}
	h.add(step(maxLandBlocks/2, 1)) // joins the second
	if len(h.undo) != 1 || total(&h) != maxLandBlocks/2+1 {
		t.Fatalf("%d steps of %d blocks, want the first gone", len(h.undo), total(&h))
	}
	h.add(step(maxLandBlocks, maxLandBlocks/2))
	if len(h.undo) != 1 || total(&h) != maxLandBlocks/2 {
		t.Errorf("%d steps of %d blocks, want the long press cut", len(h.undo), total(&h))
	}
	// The same block again in one press is one block, as it was first.
	h = landHistory{}
	h.add(build.Step{Cells: [][3]int{{1, 1, 1}}, Was: [][]byte{{1}}, Now: [][]byte{{2}}})
	h.add(build.Step{Cells: [][3]int{{1, 1, 1}}, Was: [][]byte{{2}}, Now: [][]byte{{3}}})
	if s := h.undo[0]; len(h.undo) != 1 || len(s.Cells) != 1 || s.Was[0][0] != 1 || s.Now[0][0] != 3 {
		t.Errorf("one block changed twice is %+v", h.undo)
	}
}

// In the workshop small things and paint are steps to undo, are told as one
// block, and stay in a blueprint, a mirrored stamp of it, and its undo.
func TestFineEditsInTheWorkshopAndOnTheLand(t *testing.T) {
	t.Parallel()
	s := newServer(t, 2)
	ann, bob := join(t, s, "Ann"), join(t, s, "Bob")
	atHearth(s, ann.who)
	bob.hear()
	s.Handle(ann.who, proto.Travel{To: proto.Workshop})
	at := [3]int{workshop.Min + 10, workshop.Floor, workshop.Min + 10}
	w := s.workshop(ann.who)
	room := func() []byte { return w.AppendCell(nil, at[0], at[1], at[2]) }
	states := [][]byte{room()}
	lamp := world.Fitting{ID: world.LitFitting, At: [3]uint8{12, 12, 12}} // clear of the cubes
	for _, r := range []proto.Request{
		proto.PlacePiece{Cell: at, Size: 4, Block: world.Stone},
		proto.Paint{Cell: at, Size: 2, Block: world.Brick},
		proto.PlaceFitting{Cell: at, Fitting: lamp},
		proto.PlaceFitting{Cell: at, Fitting: fineBarrel},
		proto.TakeFitting{Cell: at, Fitting: lamp},
	} {
		s.Events(ann.who)
		s.Handle(ann.who, proto.EditStep{})
		if s.Handle(ann.who, r) != 1 {
			t.Fatalf("%+v was not done", r)
		}
		cells, chunks := 0, 0
		for _, e := range s.Events(ann.who) {
			switch e.(type) {
			case proto.Cell:
				cells++
			case proto.Chunk:
				chunks++
			}
		}
		if cells != 1 || chunks != 0 {
			t.Errorf("%T told %d blocks and %d chunks", r, cells, chunks)
		}
		states = append(states, room())
	}
	last := len(states) - 1
	for i := last - 1; i >= 0; i-- {
		if s.Handle(ann.who, proto.Undo{}); !bytes.Equal(room(), states[i]) {
			t.Fatalf("after %d undos the block is not as it was", last-i)
		}
	}
	for range last {
		s.Handle(ann.who, proto.Redo{})
	}
	if !bytes.Equal(room(), states[last]) {
		t.Fatal("all done again is not the block as it became")
	}

	s.Handle(ann.who, proto.SaveBlueprint{Slot: 0, Name: "Corner"})
	s.Handle(ann.who, proto.Travel{To: proto.Land})
	s.Events(ann.who)
	bob.hear()
	before := s.World().Clone()
	to := own(s, ann.who)
	to[1] += 2
	s.Handle(ann.who, proto.EditStep{})
	if s.Handle(ann.who, proto.Stamp{Slot: 0, At: to, Turn: 1, Mirror: true}) != 1 {
		t.Fatal("the copy was not placed")
	}
	want := new(world.World)
	want.CopyCell(to, w, at, 1, 0)
	if got := s.World().AppendCell(nil, to[0], to[1], to[2]); !bytes.Equal(got, want.AppendCell(nil, to[0], to[1], to[2])) {
		t.Error("the copy is not the block, mirrored and turned")
	}
	bob.hear()
	if bob.cells != 1 || bob.chunks != 0 {
		t.Errorf("Bob was told %d blocks and %d chunks for a copy of one block", bob.cells, bob.chunks)
	}
	s.Handle(ann.who, proto.Undo{})
	if !s.World().Same(before) {
		t.Error("undo did not take the copy back")
	}
	bob.hear()
}

// A chip and a brush of whole blocks are steps on the land too, and undo
// leaves a block that changed since.
func TestUndoOfAChipAndABrushOnTheLand(t *testing.T) {
	t.Parallel()
	s := newServer(t, 1)
	ann := join(t, s, "Ann")
	at := build.Group(own(s, ann.who), 2)
	at[1] += 6
	before := s.World().Clone()
	s.Handle(ann.who, proto.EditStep{})
	if s.Handle(ann.who, proto.Place{Cell: at, Size: 2, Block: world.Stone}) != 8 {
		t.Fatal("the blocks were not placed")
	}
	whole := s.World().Clone()
	s.Handle(ann.who, proto.EditStep{})
	from := [3]float64{float64(at[0]) + 1, float64(at[1]) + 5, float64(at[2]) + 1}
	if s.Handle(ann.who, proto.Chip{From: from, Dir: [3]float64{0, -1, 0}, Reach: 8, Radius: 0.5}) < 2 {
		t.Fatal("the chip took nothing")
	}
	s.Handle(ann.who, proto.Undo{})
	if !s.World().Same(whole) {
		t.Error("undo did not mend the chip")
	}
	s.Handle(ann.who, proto.Redo{})
	// The chipped blocks changed since they were placed: they stay.
	s.at(ann.who).landSteps.undo = s.at(ann.who).landSteps.undo[:1]
	if n := s.Handle(ann.who, proto.Undo{}); n != 4 {
		t.Errorf("undo took %d blocks, want the 4 under the chip", n)
	}
	if s.World().Same(before) {
		t.Error("undo took blocks that changed since")
	}
	ann.hear()
}
