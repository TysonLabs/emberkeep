package main

import "testing"

// A left press attacks at once only while the right button is already
// held. A plain left click, or the right button pressed after the left,
// does not.
func TestHeldRightAttack(t *testing.T) {
	for _, c := range []struct {
		name                                   string
		left, right, leftPressed, rightPressed bool
		want                                   bool
	}{
		{"right held, left pressed now", true, true, true, false, true},
		{"both pressed now", true, true, true, true, false},
		{"right held, left still down from before", true, true, false, false, false},
		{"left alone", true, false, true, false, false},
		{"right alone", false, true, false, true, false},
		{"left first, then right", true, true, false, true, false},
		{"nothing", false, false, false, false, false},
	} {
		if got := heldRightAttack(c.left, c.right, c.leftPressed, c.rightPressed); got != c.want {
			t.Errorf("%s: %v, want %v", c.name, got, c.want)
		}
	}
}
