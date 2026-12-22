package server

import (
	"fmt"
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/fluidity"
	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The attack clips' contact frames match the server's hit moment (#356).
// The clips are the shipped data (data/animation), read when the program
// starts; the hit moments are the server's own (hitIn). Each attack clip
// has a key on the moment the server lands the hit (the contact), a key
// before it (the anticipation) and a key between it and the end (the
// follow-through), in third person and, when it has one, in its
// first-person block.

// keyAt reports whether a key is at t seconds, to the millisecond.
func keyAt(keys []pose.Key, t float64) bool {
	for _, k := range keys {
		if math.Abs(k.At-t) < 0.0005 {
			return true
		}
	}
	return false
}

// shaped checks that keys have a key before the contact (after the
// start), one on it, and one between it and the end.
func shaped(t *testing.T, what string, keys []pose.Key, contact, end float64) {
	t.Helper()
	var before, after bool
	for _, k := range keys {
		before = before || (k.At > 0.0005 && k.At < contact-0.0005)
		after = after || (k.At > contact+0.0005 && k.At < end-0.0005)
	}
	switch {
	case !keyAt(keys, contact):
		t.Errorf("%s: no key at the server's hit, %.0f ms", what, contact*1000)
	case !before:
		t.Errorf("%s: no anticipation key before the hit at %.0f ms", what, contact*1000)
	case !after:
		t.Errorf("%s: no follow-through key between the hit at %.0f ms and the end", what, contact*1000)
	}
}

func TestAttackClipContactIsTheServerHit(t *testing.T) {
	t.Parallel()
	f := fluidity.Tuned()
	families := []progress.Family{progress.SwordShield, progress.Bow, progress.FireStaff, progress.EmberCenser}
	for _, fam := range families {
		w := combat.Of(fam)
		if w == nil {
			t.Fatalf("no weapon for family %v", fam)
		}
		skills := append([]combat.Skill{w.Basic}, w.Skills...)
		for i := range skills {
			s := &skills[i]
			if s.Act == nil || s.Act.Reach == 0 {
				// A clip that reaches nothing itself is not an attack
				// clip: Raise Shield's block stance, and Spin Slash's and
				// Shield Bang's own clips, whose hit is the skill's circle
				// round the body (#371 S5).
				continue
			}
			what := fmt.Sprintf("%s skill %d (%s)", fam.ID(), i, s.Act.Name)
			// The server lands the hit this long after the Strike. A drawn
			// shot is told of as the draw is let go: at the clip's
			// wind-up end.
			r := proto.Strike{Skill: i}
			hit := hitIn(r, w, s, f)
			if s.Draw != nil {
				hit += s.Act.WindUp
			}
			if w.Back.Act != nil && i == 0 {
				// The combo's slash down: the server's moment is the
				// combo's first hit.
				if want := f.StepHitMS(combat.StepSlash) / 1000; math.Abs(hit-want) > 0.0005 {
					t.Errorf("%s: the server hits at %.0f ms, the combo at %.0f ms", what, hit*1000, want*1000)
				}
			}
			if math.Abs(hit-s.Act.HitTime()) > 0.0005 {
				t.Errorf("%s: the server hits at %.0f ms, the clip's hit_ms is %.0f ms", what, hit*1000, s.Act.HitTime()*1000)
			}
			shaped(t, what, s.Act.Keys, hit, s.Act.Length())
			if len(s.Act.FP) == 0 {
				t.Errorf("%s: no first-person block", what)
			} else {
				shaped(t, what+" first person", s.Act.FP, hit, s.Act.Length())
			}
		}
	}
	// The later steps of the Sword & Shield's combo land at their moments
	// in combo.json, counted from where the combo's clock is as the step
	// starts.
	w := combat.Of(progress.SwordShield)
	for _, step := range []int{combat.StepSlashBack, combat.StepFinisher} {
		start := f.StepStartMS(step)
		r := proto.Strike{Combo: step, At: int(start)}
		hit := start/1000 + hitIn(r, w, &w.Basic, f)
		what := fmt.Sprintf("combo step %d", step)
		shaped(t, what, pose.Combo.Keys, hit, pose.Combo.Length())
		shaped(t, what+" first person", pose.Combo.FP, hit, pose.Combo.Length())
	}
}
