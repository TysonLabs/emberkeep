package server

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// An arrow counts for the step it was loosed on and no later one, and a
// keeper whose first one was drawn all the way is not told that it only
// wobbled.
func TestAnArrowCountsForItsOwnStep(t *testing.T) {
	t.Parallel()
	for _, drawn := range []float64{0, 1} {
		s, r := atStep(t, "hats_off", "tap")
		for i := 0; i < 600 && hatOf(r, "straw").Prop == ""; i++ {
			if r.in != proto.Scene && len(r.marker.Marks) > 0 {
				r.walk(r.marker.Marks[0]) // to the lessons' ground
			}
			s.Tick(0.1)
			r.hear()
		}
		at := hatOf(r, "straw").Pos
		p := r.p()
		bow := combat.Of(progress.Bow)
		from := [3]float64{at[0] - 3, at[1], at[2]}
		f := &shot{in: p.in, by: p, skill: &bow.Basic, family: progress.Bow, from: from, dir: [3]float64{1, 0, 0}, pos: from, drawn: drawn, step: p.q.key}
		r.talk = nil
		s.questShot(f, from, [3]float64{at[0] + 1, at[1], at[2]}, 0.5)
		pass(s, 0.2)
		r.hear()
		if r.stepIn("hats_off") != "full_draw" {
			t.Fatalf("drawn %v: on %q after a hit", drawn, r.stepIn("hats_off"))
		}
		if told := r.talk != nil && r.talk.Talk == "wobble"; told != (drawn == 0) {
			t.Errorf("drawn %v: told that it wobbled: %v", drawn, told)
		}
		next := hatOf(r, "straw_again").Pos
		if math.Hypot(next[0]-at[0], next[2]-at[2]) > 3 {
			t.Fatalf("the next hat is at %v", next)
		}
		f.drawn = 1
		s.questShot(f, from, [3]float64{at[0] + 3, at[1], at[2]}, 3)
		pass(s, 0.2)
		if r.hear(); r.stepIn("hats_off") != "full_draw" {
			t.Errorf("drawn %v: the same arrow finished the next step too", drawn)
		}
		f.step = p.q.key
		s.questShot(f, from, [3]float64{at[0] + 3, at[1], at[2]}, 3)
		pass(s, 0.2)
		if r.hear(); r.stepIn("hats_off") == "full_draw" {
			t.Errorf("drawn %v: a new arrow does not count", drawn)
		}
	}
}

func hatOf(r *robot, prop string) proto.QuestProp {
	for k, p := range r.props {
		if k.prop == prop {
			return p
		}
	}
	return proto.QuestProp{}
}
