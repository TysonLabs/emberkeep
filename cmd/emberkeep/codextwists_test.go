package main

import (
	"testing"

	"github.com/TysonLabs/emberkeep/internal/progress"
)

// Holding the Fire Staff or the Ember Censer finds its page, and the page
// says what every one of its Twists does.
func TestTheCodexSaysWhatTheTwistsDo(t *testing.T) {
	for _, f := range []progress.Type{progress.FireStaff, progress.EmberCenser} {
		g := &game{}
		g.meetWeapon(f)
		if !g.found[f.ID()] {
			t.Fatalf("holding %s does not find its page", f.ID())
		}
		rows, n := codexTwists(codexBook.Entry(f.ID())), 0
		for _, r := range rows {
			for _, c := range r.choices {
				if n++; r.skill == "" || c.Name == "" || c.Line == "" {
					t.Errorf("%s says nothing", c.ID)
				}
			}
		}
		if len(rows) != 5 || n != 9 {
			t.Errorf("%s has %d rows and %d Twists, want 5 and 9", f.ID(), len(rows), n)
		}
	}
	if rows := codexTwists(codexBook.Entry("place_training_grounds")); rows != nil {
		t.Errorf("a place has Twists: %v", rows)
	}
}
