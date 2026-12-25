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

// Marked tells of the button drawn last, and of no other.
func TestMarkedIsOfTheLastButton(t *testing.T) {
	k := Kit{mx: 25, my: 35, keys: true, focus: focus{at: 1}}
	a, b := Rect{X: 20, Y: 30, W: 120, H: MinTarget}, Rect{X: 220, Y: 30, W: 120, H: MinTarget}
	k.part(a, true)
	if over, ring := k.Marked(); !over || ring {
		t.Errorf("under the pointer: over %v, ring %v", over, ring)
	}
	k.part(b, true)
	if over, ring := k.Marked(); over || !ring {
		t.Errorf("with the ring: over %v, ring %v", over, ring)
	}
	k.part(a, false)
	if over, ring := k.Marked(); over || ring {
		t.Errorf("one that cannot be used: over %v, ring %v", over, ring)
	}
}
