package server

import (
	"bytes"
	"slices"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/codex"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// What a game met is kept once, and through a restart. A game cannot say it
// found a mix, or an entry there is not.
func TestTheCodexIsKept(t *testing.T) {
	t.Parallel()
	s := newServer(t, 2)
	ann := join(t, s, "Ann")
	p := s.players[ann.who-1]
	for range 2 {
		for _, id := range []string{"training_dummy", "golden_arrow", "sprout_hop", "no_such_page", "", "family_melee"} {
			s.Handle(ann.who, proto.CodexMet{Entry: id})
		}
	}
	want := []string{"family_melee", "training_dummy"}
	if !slices.Equal(p.known.Found, want) {
		t.Fatalf("found %v, want %v", p.known.Found, want)
	}
	if got := events[proto.CodexNote](s, ann.who); len(got) != 2 || got[0].What != proto.CodexFound || got[0].First {
		t.Errorf("told %+v", got)
	}
}

// A mix is found by both who made it, named first in the world once, and
// kept with its firsts through a save.
func TestAMixIsFoundByBoth(t *testing.T) {
	t.Parallel()
	s := newServer(t, 3)
	ann, bob, cy := join(t, s, "Ann"), join(t, s, "Bob"), join(t, s, "Cy")
	p, q, r := s.players[ann.who-1], s.players[bob.who-1], s.players[cy.who-1]
	for _, c := range []*client{ann, bob, cy} {
		s.Events(c.who)
	}
	if !s.foundMix(p, q, "golden_arrow") || s.foundMix(p, q, "golden_arrow") {
		t.Fatal("the first time is not new, or the second is")
	}
	for _, c := range []*client{ann, bob} {
		var notes []proto.CodexNote
		var firsts []proto.Firsts
		for _, e := range s.Events(c.who) {
			switch e := e.(type) {
			case proto.CodexNote:
				notes = append(notes, e)
			case proto.Firsts:
				firsts = append(firsts, e)
			}
		}
		if len(notes) != 1 || notes[0].Entry != "golden_arrow" || !notes[0].First || len(firsts) != 1 || firsts[0].Firsts[0].Who != "Ann, with Bob" {
			t.Errorf("player %d: %+v, %+v", c.who, notes, firsts)
		}
	}
	if len(events[proto.CodexNote](s, cy.who)) != 0 || r.known.Has("golden_arrow") {
		t.Error("one who stood by found it")
	}
	// Later, somebody else: new to them, and not a first.
	if !s.foundMix(r, nil, "golden_arrow") || s.firsts[0].Who != "Ann, with Bob" {
		t.Errorf("Cy's: %+v", s.firsts)
	}
	// A mix with a weapon that is not built, an Echo, or nothing.
	for _, id := range []string{"tucked_in", "sprout_hop", "training_dummy", "nothing"} {
		if s.foundMix(p, nil, id) {
			t.Errorf("%s is a mix found", id)
		}
	}

	var b bytes.Buffer
	if _, err := s.Snapshot().WriteTo(&b); err != nil {
		t.Fatal(err)
	}
	again, err := Load(&b, 0)
	if err != nil {
		t.Fatal(err)
	}
	if got := again.players[ann.who-1].known; !got.Equal(p.known) || !slices.Equal(again.firsts, s.firsts) {
		t.Errorf("after a save: %+v, %+v", got, again.firsts)
	}
}

// The best try at an Echo is kept until it is learned.
func TestAnEchosTries(t *testing.T) {
	t.Parallel()
	s := newServer(t, 1)
	ann := join(t, s, "Ann")
	p := s.players[ann.who-1]
	for _, n := range []int{0, 2, 1} {
		s.triedEcho(p, "sprout_hop", n)
	}
	s.triedEcho(p, "golden_arrow", 2)
	if got := events[proto.CodexNote](s, ann.who); len(got) != 1 || got[0].What != proto.CodexTry || got[0].Leaves != 2 {
		t.Errorf("told %+v", got)
	}
	if !s.learnedEcho(p, "sprout_hop") || s.learnedEcho(p, "sprout_hop") || s.learnedEcho(p, "golden_arrow") || len(p.known.Tries) != 0 {
		t.Errorf("learned: %+v", p.known)
	}
	if len(s.firsts) != 1 || s.firsts[0] != (codex.First{ID: "sprout_hop", Who: "Ann"}) {
		t.Errorf("firsts %+v", s.firsts)
	}
}

// A skill of a mix is seen by who does it and by those near, once.
func TestASkillIsSeen(t *testing.T) {
	t.Parallel()
	s, ann, bob, _ := armed(t, progress.FireStaff, 6, 0)
	a, b := s.players[ann.who-1], s.players[bob.who-1]
	s.Events(ann.who)
	s.Events(bob.who)
	b.pos = a.pos
	b.pos[0] += 10
	aim := a.pos
	aim[0] += 6
	const id = "fire_staff_burning_ground"
	s.Handle(ann.who, proto.Strike{Skill: 1, Point: aim})
	for i, p := range []*player{a, b} {
		if !slices.Equal(p.known.Half, []string{id}) {
			t.Fatalf("player %d saw %v", i, p.known.Half)
		}
	}
	if got := events[proto.CodexNote](s, bob.who); len(got) != 1 || got[0].What != proto.CodexHalf || got[0].Entry != id {
		t.Errorf("Bob was told %+v", got)
	}
	s.seesSkill(a, progress.FireStaff, 1)
	b.pos[0] += seesFrom + 1
	s.seesSkill(a, progress.FireStaff, 4)
	if got := events[proto.CodexNote](s, bob.who); len(got) != 0 {
		t.Errorf("far away Bob was told %+v", got)
	}
}
