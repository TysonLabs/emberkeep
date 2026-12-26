package main

import (
	"slices"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/proto"
)

// A creature that has just noticed somebody has the mark over its head until
// it comes, and one that runs home is drawn whiter, and has no other mark.
func TestAlertAndEvadingShow(t *testing.T) {
	r := ringWith(t, proto.GoblinScavenger)
	at := r.clock
	r.hear([]proto.Event{proto.Status{Thing: 5, What: proto.StatusAlert, Amount: 1, Until: at + 0.6, At: at}})
	if m := r.volleyAt(at + 0.3).parts.minds; len(m) != 1 || !m[0].alert || m[0].evades {
		t.Fatalf("its marks: %+v", m)
	}
	if m := r.volleyAt(at + 0.7).parts.minds; len(m) != 0 {
		t.Errorf("after the beat: %+v", m)
	}
	if f := r.at(at + 0.7); f.Flash != 0 {
		t.Errorf("it shimmers (%v) with nothing on", f.Flash)
	}
	r.hear([]proto.Event{proto.Status{Thing: 5, What: proto.StatusEvading, Until: at + 9, At: at + 0.7}})
	if m := r.volleyAt(at + 0.8).parts.minds; len(m) != 1 || !m[0].evades || m[0].alert {
		t.Errorf("on its way home: %+v", m)
	}
	if f := r.at(at + 0.8); !(f.Flash > 0.1 && f.Flash < 0.6) {
		t.Errorf("on its way home it is %v white", f.Flash)
	}
	r.hear([]proto.Event{proto.Status{Thing: 5, What: proto.StatusEvading, Until: at + 1, At: at + 1}})
	if f := r.at(at + 1.1); f.Flash != 0 || len(r.volleyAt(at+1.1).parts.minds) != 0 {
		t.Errorf("at home it still shimmers (%v)", f.Flash)
	}
}

// One of a pack barks, in its own voice, and the others, and one that is told
// late of an alert, make no sound.
func TestOneOfAPackBarks(t *testing.T) {
	r := ringWith(t, proto.Sproutling)
	r.sees(proto.Thing{ID: 6, Kind: proto.Sproutling, Pos: [3]float64{97, 11, 90}, Health: 9, Most: 9})
	h, frame := listening(t, r.game)
	idle := "creatures." + voiceOf(proto.Sproutling) + "_idle"
	hear := func(id int, amount float64) bool {
		now := r.sclock.server(r.now())
		r.hear([]proto.Event{proto.Status{Thing: id, What: proto.StatusAlert, Amount: amount, Until: now + 0.6, At: now}})
		return slices.Contains(h.take(), idle)
	}
	frame(1.0 / 60)
	h.take()
	if hear(5, 0) {
		t.Error("one that does not bark is heard")
	}
	if !hear(6, 1) {
		t.Error("the bark is not heard")
	}
}
