package combat

import (
	"testing"

	"github.com/TysonLabs/emberkeep/internal/progress"
)

// The Sling's own parts refuse what a game must not have, and grow with the
// weapon's level where they harm.
func TestSlingParts(t *testing.T) {
	for name, p := range map[string]Part{
		"a pot that never lands":        SlingLob{Air: 9},
		"puppies that do nothing":       SlingPuppies{Harm: 0, Reach: 7},
		"puppies that go over the hill": SlingPuppies{Harm: 5, Reach: 40},
		"ants that carry for ever":      SlingAnts{Harm: 5, Blocks: 6, Wait: 0.6, Carry: 60},
		"ants that go nowhere":          SlingAnts{Harm: 5, Wait: 0.6, Carry: 1},
		"smoke that hides for good":     SlingCloud{Radius: 3, Seconds: 3, Hide: 100},
	} {
		if p.Check("here") == nil {
			t.Errorf("%s is taken", name)
		}
	}
	double := func(n int) int { return 2 * n }
	if got := (SlingPuppies{Harm: 5, Reach: 7}).Scaled(double, double).(SlingPuppies); got.Harm != 10 || got.Reach != 7 {
		t.Errorf("puppies at twice the harm: %+v", got)
	}
	if got := (SlingAnts{Harm: 7, Blocks: 6}).Scaled(double, double).(SlingAnts); got.Harm != 14 || got.Blocks != 6 {
		t.Errorf("ants at twice the harm: %+v", got)
	}
}

// Every skill of the Sling is one key: none is held, none needs a second press.
func TestSlingSkillsAreOneKey(t *testing.T) {
	w := Of(progress.Sling)
	levels := []int{1, 2, 4, 6, 8}
	for i, k := range w.Skills {
		if k.Held != nil || k.Again != nil || k.Cast {
			t.Errorf("%s needs more than one key", k.ID)
		}
		if k.Level != levels[i] {
			t.Errorf("%s opens at %d, want %d", k.ID, k.Level, levels[i])
		}
	}
}
