package combat

import (
	"testing"

	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/progress"
)

// Every attack clip of the four weapons slows the walk (#339): the basic
// attack, the combo's clips, and each signature skill. A roll's takeover,
// no clip, a stance and the build swing do not.
func TestEveryWeaponsAttacksSlowTheWalk(t *testing.T) {
	f := shipped()
	want := f.Attack.MoveShare
	if !(want >= 0.4 && want <= 0.5) {
		t.Fatalf("the shipped attack.move_share is %v, want 0.4 to 0.5", want)
	}
	for fam := progress.Family(0); fam < progress.Families; fam++ {
		w := Of(fam)
		acts := map[string]*pose.Action{"basic attack": w.Basic.Act}
		for i := range w.Skills {
			acts[w.Skills[i].Name] = w.Skills[i].Act
		}
		for name, act := range acts {
			if got := MoveShare(act, false, f); got != want {
				t.Errorf("%s, %s (%s): share %v, want %v", w.Name, name, act.Name, got, want)
			}
		}
	}
	for _, act := range []*pose.Action{pose.Combo, pose.ComboBroken, pose.Slam, pose.Cast, FinisherShape(f)} {
		if got := MoveShare(act, false, f); got != want {
			t.Errorf("%s: share %v, want %v", act.Name, got, want)
		}
	}
	for _, c := range []struct {
		name   string
		act    *pose.Action
		tucked bool
	}{
		{"no clip: an aimed skill not fired, or the attack ended", nil, false},
		{"a dodge roll took the attack over", pose.Slash, true},
		{"a stance", pose.Ready, false},
		{"a clip that does not hit (the build swing)", &pose.Action{Name: "build-swing", NoHit: true}, false},
	} {
		if got := MoveShare(c.act, c.tucked, f); got != 0 {
			t.Errorf("%s: share %v, want 0 (full speed)", c.name, got)
		}
	}
	if got := MoveShare(pose.Slash, false, nil); got != 0 {
		t.Errorf("with no fluidity file: share %v, want 0", got)
	}
}
