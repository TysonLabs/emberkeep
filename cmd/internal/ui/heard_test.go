package ui

import "testing"

func TestHeardCountsReturningToTheSamePart(t *testing.T) {
	var k Kit
	r := Rect{X: 20, Y: 30, W: 120, H: MinTarget}
	k.hark(r, true, true, false)
	k.End()
	if got := k.Heard().Moved; got != 1 {
		t.Fatalf("first arrival counted %d moves, want 1", got)
	}

	// One whole frame over the blank margin, then back onto the same part.
	k.End()
	k.hark(r, true, true, false)
	k.End()
	if got := k.Heard().Moved; got != 2 {
		t.Fatalf("returning to the part counted %d moves, want 2", got)
	}
}
