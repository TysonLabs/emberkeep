package server

import (
	"testing"

	"github.com/TysonLabs/emberkeep/internal/proto"
)

// Two friends who pull a lever at the same time both want its door open: it
// opens, and the second pull does not close it. Later either may close it.
func TestTwoFriendsPullALeverTogether(t *testing.T) {
	t.Parallel()
	s := newServer(t, 2)
	ann, bob := join(t, s, "Ann"), join(t, s, "Bob")
	r := keepRoom(t, s, "cold_furnace")
	l := leverOf(t, s, r.ID)
	standAt(t, s, ann.who, l.At)
	standAt(t, s, bob.who, l.At)
	s.Handle(ann.who, proto.UseSecret{ID: l.ID})
	s.Handle(bob.who, proto.UseSecret{ID: l.ID})
	if !doorIs(t, s, r) {
		t.Fatal("the friend's pull closed the door")
	}
	pass(s, pullTogether+0.1)
	s.Handle(bob.who, proto.UseSecret{ID: l.ID})
	if doorIs(t, s, r) {
		t.Fatal("the lever does not close its door later")
	}
}
