package server

import (
	"testing"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/progress"
)

// Every skill of every weapon there is, plain and with each of its Twists,
// can be used, does something that the server tells a friend who stands by,
// and is over in the end (#469). What it does is for the weapon's own test.
func TestEverySkillOfEveryWeapon(t *testing.T) {
	t.Parallel()
	for _, f := range progress.AllBuilt() {
		w := combat.Of(f)
		use := func(name string, n int, twists ...uint8) {
			t.Run(f.ID()+"/"+name, func(t *testing.T) {
				t.Parallel()
				r := playWeapon(t, f, twists...)
				r.foe.pos = r.by(2, 0)
				r.use(n, r.by(2.5, 0))
				if told := r.Events(r.bob.number); len(told) == 0 {
					t.Error("nobody is told of it")
				}
				pass(r.Server, 0.5)
				if k := r.skills[n-1]; k.Again != nil {
					r.press(n)
				}
				pass(r.Server, 12)
				if len(r.ann.blows) > 0 || len(r.shots) > 0 {
					t.Errorf("12 seconds later %d blows and %d shots are left", len(r.ann.blows), len(r.shots))
				}
			})
		}
		for i, k := range w.Skills {
			use(k.ID, i+1)
		}
		for at := range progress.TwistMastery + 1 {
			for c, tw := range w.Choices(at) {
				if !tw.Built {
					continue
				}
				picks := make([]uint8, progress.TwistMastery+1)
				picks[at] = uint8(c + 1)
				use(tw.ID, tw.Skill, picks...)
			}
		}
	}
}
