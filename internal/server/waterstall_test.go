package server

import (
	"testing"
	"time"

	"github.com/TysonLabs/emberkeep/internal/build"
	"github.com/TysonLabs/emberkeep/internal/flow"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/workshop"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// maxWaterTick is the longest a tick may take after one press that changed
// a whole workshop's room of blocks. All players wait for a tick.
const maxWaterTick = 50 * time.Millisecond

// It runs alone (parallel_test.go), as it takes the time of a tick.
// A stamp of a full workshop's room on the land, and Ctrl+Z of it, do not
// stop the server while the water looks round them: each step looks round
// some of the blocks, and the rest wait.
func TestABigStampAndItsUndoDoNotStallTheTick(t *testing.T) {
	s := newServer(t, 1)
	ann := join(t, s, "Ann")
	at := own(s, ann.who)
	room := new(world.World)
	const n = world.ChunkSize
	at0 := [3]int{workshop.Chunk[0] * n, workshop.Chunk[1] * n, workshop.Chunk[2] * n}
	for y := range n {
		for z := range n {
			for x := range n {
				room.Set(at0[0]+x, at0[1]+y, at0[2]+z, world.Brick)
			}
		}
	}
	shape, err := build.ReadBlueprint(build.TakeBlueprint(room, workshop.Chunk))
	if err != nil {
		t.Fatal(err)
	}
	s.at(ann.who).shapes[0] = shape
	// The worst tick while the water looks round everything that changed.
	// A busy computer makes a tick late, so the best of three counts.
	worst := func() (most time.Duration) {
		for range 200 {
			from := time.Now()
			s.Tick(flow.StepSeconds)
			most = max(most, time.Since(from))
			s.Events(ann.who)
			if s.water.Pending() == 0 {
				return most
			}
		}
		t.Fatalf("%d cells still wait after 200 steps", s.water.Pending())
		return most
	}
	worst()
	stamp, undo := time.Hour, time.Hour
	for range 3 {
		s.Handle(ann.who, proto.EditStep{})
		landed := s.Handle(ann.who, proto.Stamp{Slot: 0, At: [3]int{at[0], at[1] + 4, at[2]}})
		if landed < 10000 {
			t.Fatalf("only %d blocks landed: the test shows nothing", landed)
		}
		stamp = min(stamp, worst())
		if got := s.Handle(ann.who, proto.Undo{}); got != landed {
			t.Fatalf("undo put back %d blocks of %d", got, landed)
		}
		undo = min(undo, worst())
	}
	t.Logf("the worst tick after the stamp %v, after its undo %v", stamp, undo)
	if stamp > maxWaterTick || undo > maxWaterTick {
		t.Errorf("a tick took %v after the stamp and %v after its undo, want at most %v", stamp, undo, maxWaterTick)
	}
}
