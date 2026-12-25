package questbot_test

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/quest"
	"github.com/TysonLabs/emberkeep/internal/questbot"
)

// The trail of gold ends at a mark, so in every step what the step wants is
// within the prompt's reach of one, unless it is in apartFrom.

// The prompt's reach, as in cmd/emberkeep/quest_state.go.
const (
	talkReach  = 7.0
	pipReach   = 3.5
	thingReach = 2.5
	highReach  = 4.0
)

// apartFrom are the steps of a Home world whose mark is not at the thing, and
// why that is right.
var apartFrom = map[string]string{
	"hide_and_seek toy_box":      "a search: the mark is on the toy box, and the parts lie round it",
	"house_went_boo pictures":    "a riddle in a set piece: the mark is on the clue, and the doors are round it",
	"house_went_boo wrong_stair": "the mark is at the foot of the stair to climb",
	"careful_scratches roofs":    "the marker is the way in to the set piece, where the place itself is marked",
}

// marked faults each thing the robot went to that no mark of its step led to.
func marked(t *testing.T, q *quest.Quest, reached []questbot.Reach) {
	q = q.InHome()
	got := map[string]bool{}
	for _, r := range reached {
		got[r.Step] = true
		s := q.Steps[q.Step(r.Step)]
		if s.Marker != nil && (s.Talk != nil || s.Choose != nil) {
			continue // the talk is offered at the mark itself
		}
		reach := thingReach
		pr, thing := q.Prop(r.What)
		switch {
		case r.What == "pip":
			reach = pipReach
		case r.What != "" && !thing:
			reach = talkReach
		case thing && r.Spot > 0 && !r.Put:
			reach = max(reach, pr.Spots[r.Spot-1].Place.Within)
		}
		best, high := math.Inf(1), 0.0
		for _, m := range r.Marks {
			if d := math.Hypot(m[0]-r.At[0], m[2]-r.At[2]); d < best {
				best, high = d, math.Abs(m[1]-r.At[1])
			}
		}
		if _, right := apartFrom[q.ID+" "+r.Step]; !right && (best > reach || high > highReach) {
			t.Errorf("the step %s: its trail ends %.1f blocks from %q %d (put %v), and %.1f up or down; the prompt's reach is %.1f", r.Step, best, r.What, r.Spot, r.Put, high, reach)
		}
	}
	for _, s := range q.Steps {
		// With no marker of its own the server marks the thing itself, and
		// before a scene the marker is the way in to it.
		if _, right := apartFrom[q.ID+" "+s.ID]; !right && !got[s.ID] && s.Marker != nil && s.Scene == nil {
			t.Errorf("the step %s (%s) has a marker, and the robot did not look at it", s.ID, s.Kind)
		}
	}
}
