package server

import (
	"bytes"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/flow"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// pondBeside makes a pond of still water on Ann's land: a hole in the
// ground at her build place, of still water, with the ground beside it to
// the east still there. It gives the cell east of the pond, in the ground.
func pondBeside(t *testing.T, s *Server) [3]int {
	t.Helper()
	c := own(s, 1)
	pond := [3]int{c[0], c[1] - 1, c[2]}
	if !s.world.At(pond[0], pond[1]-1, pond[2]).Opaque() || !s.world.At(pond[0]+1, pond[1], pond[2]).Opaque() {
		t.Fatal("the place for the pond has no ground round it")
	}
	s.world.Set(pond[0], pond[1], pond[2], world.Water)
	for range 8 {
		s.Tick(flow.StepSeconds)
	}
	if s.world.At(pond[0], pond[1]+1, pond[2]) != world.Air {
		t.Fatal("the pond spilt")
	}
	return [3]int{pond[0] + 1, pond[1], pond[2]}
}

// A keeper digs beside a pond on the land: the hole fills from the pond, a
// step at a time, and every keeper on the land is sent each changed chunk
// once a step.
func TestAHoleDugBesideAPondFills(t *testing.T) {
	t.Parallel()
	s := newServer(t, 2)
	hole := pondBeside(t, s)
	ann, bob := join(t, s, "Ann"), join(t, s, "Bob")
	ann.hear()
	bob.hear()
	if s.Handle(1, proto.Break{Cell: hole, Size: 1}) != 1 {
		t.Fatal("Ann could not dig beside her pond")
	}
	ann.hear()
	bob.hear()
	if s.world.At(hole[0], hole[1], hole[2]) != world.Air {
		t.Fatal("the hole filled before the water stepped")
	}
	steps := 0
	for ; steps < 20 && s.world.At(hole[0], hole[1], hole[2]) != world.Water; steps++ {
		s.Tick(flow.StepSeconds)
		ann.hear() // the copies stay the server's
		bob.hear()
		if bob.chunks > len(proto.Chunk{}.At)*3 {
			t.Fatalf("one step sent Bob %d chunks", bob.chunks)
		}
	}
	if b := bob.world.At(hole[0], hole[1], hole[2]); b != world.Water {
		t.Fatalf("after %d steps Bob sees the hole as %v, want still water", steps, b)
	}
	if steps > 8 {
		t.Errorf("the hole took %d steps to fill", steps)
	}
	if !s.Changed() {
		t.Error("the water moved, but the server says nothing changed")
	}
}

// A saved world keeps flowing water's depth and the water still moving: it
// goes on when the server starts again.
func TestWaterGoesOnAfterASave(t *testing.T) {
	t.Parallel()
	s := newServer(t, 2)
	hole := pondBeside(t, s)
	join(t, s, "Ann")
	// A trench 2 deep, 4 long, from the pond east.
	for dx := 0; dx < 4; dx++ {
		for dy := 0; dy < 2; dy++ {
			if s.Handle(1, proto.Break{Cell: [3]int{hole[0] + dx, hole[1] - dy, hole[2]}, Size: 1}) != 1 {
				t.Fatalf("Ann could not dig the trench at %d", dx)
			}
		}
	}
	s.Tick(flow.StepSeconds) // the first step: the water starts in
	if s.water.Pending() == 0 {
		t.Fatal("nothing waits after the first step")
	}
	var file bytes.Buffer
	if _, err := s.Snapshot().WriteTo(&file); err != nil {
		t.Fatal(err)
	}
	loaded, err := Load(&file, 2)
	if err != nil {
		t.Fatal(err)
	}
	if !loaded.world.Same(s.world) {
		t.Fatal("the loaded world is not the saved one")
	}
	// The water runs on as it would have without the save: in at the top
	// of the trench beside the pond, down, along its bottom, and the
	// trench fills level with the pond.
	for range 40 {
		s.Tick(flow.StepSeconds)
		loaded.Tick(flow.StepSeconds)
	}
	if !loaded.world.Same(s.world) {
		t.Error("the water ran otherwise after the save")
	}
	end := [3]int{hole[0] + 3, hole[1] - 1, hole[2]}
	if b := loaded.world.At(end[0], end[1], end[2]); b != world.Water {
		t.Errorf("the far end of the trench is %v %d deep after the load, want still water", b, b.Depth())
	}
	if loaded.water.Pending() != 0 {
		t.Errorf("%d cells still wait", loaded.water.Pending())
	}
}
