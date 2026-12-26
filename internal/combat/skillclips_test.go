package combat

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/progress"
)

// Each skill of the Bow and of the Sword & Shield has a clip of its own
// (#478), and the clips' timing, which the server's hits come from, is
// what it was when three of the Bow's shots shared one.
func TestEachSkillHasItsOwnClipAtTheSameTiming(t *testing.T) {
	type timing struct {
		clip                           string
		windup, strike, recover, hitAt float64 // ms
	}
	want := map[progress.Type][]timing{
		progress.Bow: {
			{"bow-shot", 700, 80, 380, 730}, {"volley", 380, 120, 420, 420}, {"bow-leap", 60, 290, 250, 200},
			{"bow-triple", 700, 80, 380, 730}, {"bow-pierce", 700, 80, 380, 730}, {"bow-snare", 700, 80, 380, 730},
			{"bow-volley", 200, 60, 340, 220},
		},
		progress.SwordShield: {
			{"slash", 220, 140, 300, 332}, {"slam", 260, 120, 420, 362}, {"block", 120, 500, 200, 120},
			{"shield-bang", 180, 120, 300, 240}, {"spin", 160, 240, 320, 300}, {"shield-charge", 150, 250, 300, 360},
		},
	}
	for f, rows := range want {
		w := Of(f)
		skills := append([]Skill{w.Basic}, w.Skills...)
		if len(skills) != len(rows) {
			t.Fatalf("%s: %d skills, want %d", f.ID(), len(skills), len(rows))
		}
		for i, r := range rows {
			a := skills[i].Act
			if a.Name != r.clip {
				t.Errorf("%s: %q plays %s, want %s", f.ID(), skills[i].Name, a.Name, r.clip)
				continue
			}
			for _, v := range []struct {
				what      string
				got, want float64
			}{{"wind-up", a.WindUp, r.windup}, {"strike", a.Strike, r.strike}, {"recovery", a.Recover, r.recover}, {"hit", a.HitTime(), r.hitAt}} {
				if math.Abs(v.got*1000-v.want) > 0.01 {
					t.Errorf("%s: %s is %v ms, want %v", r.clip, v.what, v.got*1000, v.want)
				}
			}
			if a != pose.Slash && a != pose.BowShot && !a.Full {
				t.Errorf("%s does not move the whole body", r.clip)
			}
		}
	}
}
