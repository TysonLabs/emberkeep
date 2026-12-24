package combat

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/progress"
)

// The rod's own parts refuse numbers that would break a fight.
func TestStormRodPartsAreChecked(t *testing.T) {
	for name, p := range map[string]Part{
		"a hop over a lake":     LeapWater{Reach: 40},
		"slower, not faster":    LeapHome{Share: 0.5, Seconds: 3},
		"a star that never pop": LeapStar{Harm: 12, Radius: 3},
		"a star with no harm":   LeapStar{Radius: 3, Delay: 2},
		"a hand from afar":      TakeHand{Reach: 30, Seconds: 3},
		"no stars":              StaticSocks{Every: 2, Seconds: 2, Radius: 3, Keep: 6},
		"stars for ever":        StaticSocks{Stars: 5, Every: 2, Seconds: 2, Radius: 3, Keep: 600},
		"floats for ever":       HairRaising{Seconds: 60},
		"a spark from afar":     PassSpark{Reach: 30},
		"strikes at once":       VaneStrikes{},
		"a gale":                VaneWind{Blocks: 50},
		"eats every shot":       VaneCatch{Most: 99, Share: 1, Wider: 1},
		"no such clip":          StarPoke{Clip: "storm-rod-sneeze"},
		"not a number":          HairRaising{Seconds: math.NaN()},
	} {
		if p.Check("x") == nil {
			t.Errorf("%s: %+v is let through", name, p)
		}
	}
}

// Only the first two of three stars are a quick poke, and only the third
// starts the wait.
func TestStormRodPokesTwoStarsUp(t *testing.T) {
	w := Of(progress.StormRod)
	var f Fighter
	f.Hold(w)
	const join = 5
	for i := range StarCount {
		s, n := f.UseSkill(join, true)
		if s == nil || n != join {
			t.Fatalf("press %d does nothing", i+1)
		}
		want := w.Basic.Act
		if i == StarCount-1 {
			want = w.Pick(join).Act
		}
		if s.Act != want {
			t.Errorf("press %d plays %s, want %s", i+1, s.Act.Name, want.Name)
		}
		if left, _ := f.Waiting(join); (left > 0) != (i == StarCount-1) {
			t.Errorf("after press %d it waits %v s", i+1, left)
		}
	}
	if s := w.Pick(1); s.Poked() != s {
		t.Error("a skill with no stars is changed")
	}
}

// A friend goes to where the hand's owner is, never farther than a move may
// go.
func TestHandMove(t *testing.T) {
	m, yaw := HandMove([3]float64{1, 5, 1}, [3]float64{1, 5, 8})
	if math.Abs(m.Blocks-7) > 1e-9 || math.Abs(yaw-math.Pi/2) > 1e-9 || !(m.Seconds > 0) {
		t.Errorf("%+v at %v, want 7 blocks along +Z", m, yaw)
	}
	if m, _ := HandMove([3]float64{}, [3]float64{900, 0, 0}); m.Blocks > mostMove {
		t.Errorf("a hand pulls %v blocks", m.Blocks)
	}
}
