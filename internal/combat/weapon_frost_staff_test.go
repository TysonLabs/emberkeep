package combat

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/progress"
)

// The staff's own parts refuse numbers that would break a fight.
func TestFrostStaffPartsAreChecked(t *testing.T) {
	for name, p := range map[string]Part{
		"no marks":            OverdueStamp{Burst: 4},
		"a burst too wide":    OverdueStamp{Marks: 1, Burst: 9},
		"a jump too high":     SkiRamp{Up: 9, Blocks: 6, Seconds: 0.6},
		"a jump with no time": SkiRamp{Up: 2, Blocks: 6},
		"hidden for ever":     Snowman{Hide: 60},
		"a cold with no end":  CatchingCold{Times: 99, Stop: 2},
		"a shelf underfoot":   IceShelf{Width: 4, Height: 2, Seconds: 3},
		"a hush for ever":     IndoorVoices{Seconds: 60},
		"no toss":             GlobeShake{},
		"carries nobody":      GlobeRolls{},
		"not a number":        Snowman{Hide: math.NaN()},
	} {
		if p.(interface{ Check(string) error }).Check("x") == nil {
			t.Errorf("%s: %+v is let through", name, p)
		}
	}
}

// A dash on ice is as many times longer as its mix says, never longer than a
// body may move at once, and the skill it is made of stays as it was.
func TestADashSlides(t *testing.T) {
	k := Of(progress.SwordShield).Pick(3)
	for i := range Of(progress.SwordShield).Skills {
		if s := &Of(progress.SwordShield).Skills[i]; s.ID == "shield_charge" {
			k = s
		}
	}
	was := *k.Move
	if got := (&Mix{Longer: 2}).Slid(k).Move; got.Blocks != min(2*was.Blocks, mostMove) || got.Seconds > slideMost || got.Seconds <= was.Seconds {
		t.Errorf("it slides %+v, from %+v", *got, was)
	}
	if got := (&Mix{Longer: 9}).Slid(k).Move; got.Blocks != mostMove || got.Seconds != slideMost {
		t.Errorf("it slides %+v, want no more than %d blocks", *got, mostMove)
	}
	if *k.Move != was {
		t.Error("the skill itself changed")
	}
}
