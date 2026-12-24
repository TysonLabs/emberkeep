package server

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/quest"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// A build step asks what is there: a closed room, a door, a light, blocks. A
// hole in the wall, or somebody else's land, does not do.
func TestWhatAQuestWantsBuilt(t *testing.T) {
	t.Parallel()
	s := questServer(t, 2)
	ann := newRobot(t, s, "Ann")
	newRobot(t, s, "Bob")
	p := ann.p()
	checks := []quest.BuildCheck{{What: "room", Count: 9}, {What: "door", Count: 1}, {What: "light", Count: 1}, {What: "blocks", Count: 20, Of: []string{"planks", "brick"}},
		{What: "fittings", Count: 1, Of: []string{"door_leaf"}}, {What: "seat", Count: 1}}
	passes := func() (out []bool) {
		for _, c := range checks {
			out = append(out, s.builtOf(p, &quest.Build{Checks: []quest.BuildCheck{c}}) == 1)
		}
		return out
	}
	at := hutPlace(s, ann.who)
	in := [3]float64{float64(at[0]) + 2.5, float64(at[1]) + 1, float64(at[2]) + 2.5}
	ann.walk(in)
	want := func(when string, want ...bool) {
		t.Helper()
		for i, ok := range passes() {
			if ok != want[i] {
				t.Errorf("%s: %s is %v", when, checks[i].What, ok)
			}
		}
	}
	want("on the bare land", false, false, false, false, false, false)
	hutAt(s.world, at)
	ann.walk([3]float64{in[0], in[1], in[2] - 6})
	want("beside a hut they were never in", true, true, true, true, true, false)
	ann.walk(in)
	want("in the hut", true, true, true, true, true, false)
	ann.walk([3]float64{in[0], in[1], in[2] - 6})
	want("beside the hut", true, true, true, true, true, false)
	ann.walk(in)
	s.world.Set(at[0], at[1]+2, at[2]+2, world.Air)
	want("with a hole in the wall", false, true, true, true, true, false)
	x, z := s.home(2)
	ann.walk([3]float64{x, float64(s.land.Ground(int(math.Floor(x)), int(math.Floor(z)))) + 1, z})
	want("on Bob's land", false, false, false, false, false, false)
}
