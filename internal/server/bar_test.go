package server

import (
	"bytes"
	"errors"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/build"
	keepplan "github.com/TysonLabs/emberkeep/internal/keep"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/workshop"
	"github.com/TysonLabs/emberkeep/internal/world"
)

func barsIn(events []proto.Event) (out []proto.Bar) {
	for _, e := range events {
		if b, ok := e.(proto.Bar); ok {
			out = append(out, b)
		}
	}
	return out
}

// saveBrick saves a one-brick blueprint in the player's slot, and goes back
// to their land.
func saveBrick(s *Server, who, slot int) {
	atHearth(s, who)
	s.Handle(who, proto.Travel{To: proto.Workshop})
	s.Handle(who, proto.Place{Cell: [3]int{workshop.Min + 3, workshop.Floor, workshop.Min + 3}, Size: 1, Block: world.Brick})
	s.Handle(who, proto.SaveBlueprint{Slot: slot, Name: "Brick"})
	s.Handle(who, proto.Travel{To: proto.Land})
	s.Events(who)
}

// joinEvents joins a player and returns what they are told first.
func joinEvents(t *testing.T, s *Server, name string) []proto.Event {
	t.Helper()
	who, err := s.Join(hello(name))
	if err != nil {
		t.Fatal(err)
	}
	return s.Events(who)
}

func TestANewPlayerIsToldTheDefaultBar(t *testing.T) {
	t.Parallel()
	s := newServer(t, 1)
	got := barsIn(joinEvents(t, s, "Ann"))
	if len(got) != 1 || got[0].Seq != 0 || got[0].Slots != proto.DefaultBar() {
		t.Fatalf("Ann was told %+v, want the default bar once", got)
	}
	for i, b := range got[0].Slots {
		if b != (proto.BarSlot{Kind: proto.BarBlock, Index: i}) {
			t.Errorf("slot %d holds %+v", i+1, b)
		}
	}
}

func TestABarThatIsNotOneChangesNothing(t *testing.T) {
	t.Parallel()
	s := newServer(t, 1)
	ann := join(t, s, "Ann")
	ann.hear()
	s.Snapshot()
	for i, bad := range []proto.BarSlot{
		{Kind: proto.BarKind(4)},
		{Kind: proto.BarKind(-1)},
		{Kind: proto.BarEmpty, Index: 3},
		{Kind: proto.BarBlock, Index: len(build.Palette)},
		{Kind: proto.BarBlock, Index: -1},
		{Kind: proto.BarMyBlock, Index: world.CustomSlots},
		{Kind: proto.BarBlueprint, Index: -1},
		{Kind: proto.BarBlueprint, Index: keepplan.FreeSlot + len(keepplan.FreePieces())},
	} {
		bar := proto.DefaultBar()
		bar[0], bar[5] = proto.BarSlot{}, bad
		s.Handle(ann.who, proto.SetBar{Seq: i + 1, Slots: bar})
		got := barsIn(s.Events(ann.who))
		if len(got) != 1 || got[0].Seq != i+1 || got[0].Slots != proto.DefaultBar() {
			t.Errorf("a bar with %+v: told %+v, want the bar as it was, with its Seq", bad, got)
		}
	}
	if s.Changed() || s.at(ann.who).bar != proto.DefaultBar() {
		t.Error("a bar that is not one was kept")
	}
}

func TestABarIsKeptAndEmptySlotsStayEmpty(t *testing.T) {
	t.Parallel()
	s := newServer(t, 1)
	ann := join(t, s, "Ann")
	ann.hear()
	saveBrick(s, ann.who, 4)
	s.Handle(ann.who, proto.PaintBlock{Slot: 7, Block: lava()})
	s.Events(ann.who)
	s.Snapshot()

	// Blocks, an own block and a blueprint side by side: kept, and not
	// told back.
	mixed := [proto.BarSlots]proto.BarSlot{
		{Kind: proto.BarBlueprint, Index: 4},
		{Kind: proto.BarMyBlock, Index: 7},
		{Kind: proto.BarBlock, Index: 3},
		{},
		{Kind: proto.BarBlock, Index: 3},
	}
	s.Handle(ann.who, proto.SetBar{Seq: 1, Slots: mixed})
	if got := barsIn(s.Events(ann.who)); len(got) != 0 {
		t.Errorf("a bar kept as asked was told back: %+v", got)
	}
	if s.at(ann.who).bar != mixed || !s.Changed() {
		t.Fatal("the bar was not kept, or is not saved")
	}

	// The same bar again changes nothing to save.
	s.Snapshot()
	s.Handle(ann.who, proto.SetBar{Seq: 2, Slots: mixed})
	if s.Changed() {
		t.Error("the same bar again is saved again")
	}

	// A slot naming an empty blueprint or own block slot is kept empty,
	// and the game is told, with its Seq.
	asked := mixed
	asked[3], asked[6] = proto.BarSlot{Kind: proto.BarBlueprint, Index: 5}, proto.BarSlot{Kind: proto.BarMyBlock, Index: 0}
	s.Handle(ann.who, proto.SetBar{Seq: 3, Slots: asked})
	got := barsIn(s.Events(ann.who))
	if len(got) != 1 || got[0].Seq != 3 || got[0].Slots != mixed {
		t.Errorf("told %+v, want the bar with slots 4 and 7 empty, Seq 3", got)
	}
	if s.at(ann.who).bar != mixed {
		t.Error("a slot naming an empty slot was kept")
	}
}

func TestDeletingOrForgettingEmptiesItsSlotOnTheBar(t *testing.T) {
	t.Parallel()
	s := newServer(t, 1)
	ann := join(t, s, "Ann")
	ann.hear()
	saveBrick(s, ann.who, 4)
	s.Handle(ann.who, proto.PaintBlock{Slot: 7, Block: lava()})
	s.Events(ann.who)
	bar := proto.DefaultBar()
	bar[1] = proto.BarSlot{Kind: proto.BarBlueprint, Index: 4}
	bar[2] = proto.BarSlot{Kind: proto.BarMyBlock, Index: 7}
	bar[6] = proto.BarSlot{Kind: proto.BarBlueprint, Index: 4}
	s.Handle(ann.who, proto.SetBar{Seq: 5, Slots: bar})
	s.Events(ann.who)

	s.Handle(ann.who, proto.DeleteBlueprint{Slot: 4})
	want := bar
	want[1], want[6] = proto.BarSlot{}, proto.BarSlot{}
	got := barsIn(s.Events(ann.who))
	if len(got) != 1 || got[0].Seq != 5 || got[0].Slots != want {
		t.Errorf("after the delete, told %+v, want both blueprint slots empty, Seq 5", got)
	}
	s.Handle(ann.who, proto.ForgetBlock{Slot: 7})
	want[2] = proto.BarSlot{}
	if got := barsIn(s.Events(ann.who)); len(got) != 1 || got[0].Slots != want {
		t.Errorf("after the forget, told %+v", got)
	}

	// A blueprint saved in the slot again does not come back on the bar.
	saveBrick(s, ann.who, 4)
	if s.at(ann.who).bar != want {
		t.Error("a new blueprint in an emptied slot came back on the bar")
	}

	// A delete or forget of what is not on the bar tells no bar.
	s.Handle(ann.who, proto.DeleteBlueprint{Slot: 4})
	if got := barsIn(s.Events(ann.who)); len(got) != 0 {
		t.Errorf("a delete of what is not on the bar told %+v", got)
	}
}

func TestTheBarIsSavedAndToldOnJoining(t *testing.T) {
	t.Parallel()
	s := newServer(t, 1)
	ann := join(t, s, "Ann")
	ann.hear()
	saveBrick(s, ann.who, 9)
	s.Handle(ann.who, proto.PaintBlock{Slot: 0, Block: lava()})
	last := keepplan.FreeSlot + len(keepplan.FreePieces()) - 1
	bar := [proto.BarSlots]proto.BarSlot{{Kind: proto.BarMyBlock}, {}, {Kind: proto.BarBlueprint, Index: 9}, {Kind: proto.BarBlock, Index: 7},
		{Kind: proto.BarBlock, Index: len(build.Palette) - 1}, {Kind: proto.BarBlueprint, Index: last}} // #637
	s.Handle(ann.who, proto.SetBar{Seq: 1, Slots: bar})
	var saved bytes.Buffer
	if _, err := s.Snapshot().WriteTo(&saved); err != nil {
		t.Fatal(err)
	}
	loaded, err := Load(bytes.NewReader(saved.Bytes()), 0)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.players[0].bar != bar {
		t.Fatalf("the bar loaded as %+v", loaded.players[0].bar)
	}
	got := barsIn(joinEvents(t, loaded, "Ann"))
	if len(got) != 1 || got[0].Seq != 0 || got[0].Slots != bar {
		t.Errorf("on joining again Ann was told %+v", got)
	}
}

// A bar of a form 24 world, which 2.9.0 wrote, is the same after the upgrade.
func TestTheBarOfAFormTwentyFourWorldIsKept(t *testing.T) {
	t.Parallel()
	s := newServer(t, 1)
	ann := join(t, s, "Ann")
	saveBrick(s, ann.who, 9)
	bar := [proto.BarSlots]proto.BarSlot{{Kind: proto.BarBlock, Index: 10}, {}, {Kind: proto.BarBlueprint, Index: 9}, {Kind: proto.BarFitting, Index: 1}, {Kind: proto.BarBlock}}
	s.Handle(ann.who, proto.SetBar{Seq: 1, Slots: bar})
	n := s.Snapshot()
	n.form = 24
	var saved bytes.Buffer
	if _, err := n.WriteTo(&saved); err != nil {
		t.Fatal(err)
	}
	loaded, err := Load(&saved, 0)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.players[0].bar != bar {
		t.Errorf("the bar loaded as %+v", loaded.players[0].bar)
	}
}

func TestASavedBarThatIsNotOneIsRefused(t *testing.T) {
	t.Parallel()
	s := newServer(t, 1)
	ann := join(t, s, "Ann")
	ann.hear()
	s.at(ann.who).bar[3] = proto.BarSlot{Kind: proto.BarBlock, Index: len(build.Palette)}
	var saved bytes.Buffer
	if _, err := s.Snapshot().WriteTo(&saved); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(bytes.NewReader(saved.Bytes()), 0); err == nil {
		t.Error("a save with a bar slot that is not one loaded")
	}
}

func TestASavedBarReferenceOutOfRangeIsRefused(t *testing.T) {
	t.Parallel()
	s := newServer(t, 1)
	ann := join(t, s, "Ann")
	ann.hear()
	s.at(ann.who).bar[3] = proto.BarSlot{Kind: proto.BarMyBlock, Index: world.CustomSlots}
	var saved bytes.Buffer
	if _, err := s.Snapshot().WriteTo(&saved); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(bytes.NewReader(saved.Bytes()), 0); !errors.Is(err, ErrSave) {
		t.Errorf("loading a save with an out-of-range bar reference: %v", err)
	}
}
