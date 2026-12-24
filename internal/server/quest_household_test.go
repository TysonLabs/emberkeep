package server

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/quest"
)

// householdOn puts a keeper on a step of one of the game's own quests.
func householdOn(t *testing.T, id, step string) (*Server, *robot) {
	t.Helper()
	s := questServer(t, 1)
	s.quests, s.questStages = quest.Written(), nil
	r := newRobot(t, s, "Ann")
	s.Leave(r.who)
	if _, err := s.SkipToStep(r.who, s.quests, id, s.quests.Quest(id).Step(step)+1); err != nil {
		t.Fatal(err)
	}
	r.enter(s)
	for range 60 {
		s.Tick(0.1)
		r.hear()
	}
	return s, r
}

// The bell's ropes are marked one after another, the next one only and from
// the start: before the answer was shown the mark was on the nearest rope,
// which is a wrong one, and a child who cannot read followed it (quest 11).
func TestTheNextRopeIsMarked(t *testing.T) {
	t.Parallel()
	s, r := householdOn(t, "forgotten_song", "song")
	o := s.quests.Quest("forgotten_song").Steps[s.quests.Quest("forgotten_song").Step("song")].Order
	want, ok := r.props[questThing{"forgotten_song", o.Prop, o.Spots[0]}]
	if !ok {
		t.Fatal("there is no first rope")
	}
	if m := r.marker.Marks; len(m) != 1 || math.Hypot(m[0][0]-want.Pos[0], m[0][2]-want.Pos[2]) > 1 {
		t.Errorf("the marks are %v, and the rope is at %v", m, want.Pos)
	}
}

// The giants of the wards look at who comes to them, and not at the wall.
func TestTheHouseholdFacesWhoComes(t *testing.T) {
	t.Parallel()
	_, r := householdOn(t, "forgotten_song", "who_for")
	for who, deg := range map[string]float64{"librarian": 180, "captain": 180, "giant_child": 150, "bell_ringer": 160} {
		c, ok := r.p().q.cast[who]
		if !ok || math.Abs(math.Remainder(c.Yaw-deg*math.Pi/180, 2*math.Pi)) > 0.01 {
			t.Errorf("the %s is there: %v, and faces %.0f degrees, not %.0f", who, ok, c.Yaw*180/math.Pi, deg)
		}
	}
}
