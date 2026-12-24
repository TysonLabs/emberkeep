package batchring

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSteppedCountsRoundTheRing(t *testing.T) {
	for _, c := range []struct {
		from, to int32
		want     int
	}{{0, 0, 0}, {0, 40, 40}, {Buffers - 10, 30, 40}, {5, 4, Buffers - 1}} {
		if got := stepped(c.from, c.to); got != c.want {
			t.Errorf("from %d to %d: %d flushes, want %d", c.from, c.to, got, c.want)
		}
	}
}

// Without the ring every flush of a frame writes the buffer the last one is
// still drawn from: four casters cost 4 ms a frame on every setting. The
// game must use it from the moment its window is open. (The cost itself
// needs a graphics card: -bench, docs/skills.md, "What effects cost".)
func TestTheGameDrawsWithTheRing(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("..", "..", "emberkeep", "main.go"))
	if err != nil {
		t.Fatal(err)
	}
	src := string(b)
	ready, use := strings.Index(src, "rl.IsWindowReady()"), strings.Index(src, "ring := batchring.Use()")
	shut, end := strings.Index(src, "defer rl.CloseWindow()"), strings.Index(src, "defer ring.Close()")
	if ready < 0 || use < ready {
		t.Error("cmd/emberkeep does not call batchring.Use once its window is ready")
	}
	if shut < 0 || end < shut {
		t.Error("the ring must be closed before the window: defer ring.Close() after defer rl.CloseWindow()")
	}
}

// A frame of the busiest fight measured took 81 flushes (four casters,
// High). The ring must hold a frame with room to spare.
func TestTheRingHoldsAFrame(t *testing.T) {
	if busiest := 81; Buffers < busiest*2 {
		t.Errorf("%d buffers for a frame of %d flushes", Buffers, busiest)
	}
}
