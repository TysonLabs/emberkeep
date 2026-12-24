package server

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The end of the Gardener's quest shows what it is about: the keeper starts
// in sight of her seat, a gold mark is on it, and she comes to it while they
// look.
func TestTheGardenerComesToTheTable(t *testing.T) {
	t.Parallel()
	s, r := atStep(t, "polite_weeds", "seat")
	for i := 0; i < 100 && r.in != proto.Scene; i++ {
		if len(r.marker.Marks) > 0 {
			r.walk(r.marker.Marks[0])
		}
		s.Tick(0.1)
		r.hear()
	}
	if r.in != proto.Scene {
		t.Fatal("no way into the hall")
	}
	pass(s, 0.5)
	r.hear()
	p := r.p()
	if len(r.marker.Marks) != 1 {
		t.Fatalf("the marks are %+v", r.marker)
	}
	seat := r.marker.Marks[0]
	dx, dz := seat[0]-p.pos[0], seat[2]-p.pos[2]
	if d := math.Hypot(dx, dz); d > 44 || (dx*math.Cos(p.yaw)+dz*math.Sin(p.yaw))/d < 0.85 {
		t.Errorf("her seat is %.0f blocks off, at %v, and the keeper at %v looks %.1f", d, seat, p.pos, p.yaw)
	}
	if r.cast["gardener"].Shown || !r.cast["old_keeper"].Shown {
		t.Errorf("as they come in the cast is %+v", r.cast)
	}
	pass(s, 3)
	r.hear()
	if c := r.cast["gardener"]; !c.Shown || !c.Awake || c.Pos != seat {
		t.Errorf("she does not come: %+v", c)
	}
	r.till("polite_weeds", "")
	if !r.journal.Done("polite_weeds") {
		t.Error("it does not end")
	}
}

// A set piece belongs to the party: somebody who comes in after the
// Gardener arrived sees her there too, rather than starting her delay over.
func TestALateKeeperSeesTheGardenerAtTheTable(t *testing.T) {
	t.Parallel()
	s, ann := atStep(t, "polite_weeds", "seat")
	bob := newRobot(t, s, "Bob")
	s.Leave(bob.who)
	b := s.questBook()
	if _, err := s.SkipToStep(bob.who, b, "polite_weeds", b.Quest("polite_weeds").Step("seat")+1); err != nil {
		t.Fatal(err)
	}
	bob.enter(s)
	if len(ann.marker.Marks) == 0 {
		t.Fatal("the first keeper has no way into the hall")
	}
	away := ann.marker.Marks[0]
	away[0], away[2] = away[0]+100, away[2]+100
	bob.p().pos, bob.p().prev = away, away
	pass(s, 0.2)
	bob.hear()
	ann.ask(proto.PartyAct{Act: proto.PartyInvite, Who: bob.who})
	bob.ask(proto.PartyAct{Act: proto.PartyJoin, Who: ann.who})
	if len(bob.marker.Marks) == 0 {
		t.Fatal("the late keeper has no way into the hall")
	}

	enter := func(r *robot) {
		r.t.Helper()
		for i := 0; i < 100 && r.in != proto.Scene; i++ {
			if len(r.marker.Marks) > 0 {
				r.walk(r.marker.Marks[0])
			}
			s.Tick(0.1)
			r.hear()
		}
		if r.in != proto.Scene {
			r.t.Fatal("no way into the hall")
		}
	}
	enter(ann)
	pass(s, 3)
	ann.hear()
	if !ann.cast["gardener"].Shown {
		t.Fatal("the Gardener did not arrive for the first keeper")
	}
	enter(bob)
	if c := bob.cast["gardener"]; !c.Shown || !c.Awake || c.Clip != "stand" {
		t.Errorf("the late keeper sees the Gardener as %+v", c)
	}
	pass(s, 3)
	bob.hear()
	if c := bob.cast["gardener"]; c.Clip != "sit" {
		t.Errorf("the Gardener does not sit for the late keeper: %+v", c)
	}
}
