package server

import (
	"testing"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/progress"
)

// Neither Twist of a pair of the Herb Satchel is the right one (#475), by the
// fights of TestTwistPairsAreBalanced: within twistBand. Its keeper stands
// behind two friends. For Quick Sip, which mends its own keeper, they stand
// by the creatures, half of the time with friends and half alone: Two Straws
// is the better with a friend, and Hiccups alone.
func TestHerbSatchelTwistsAreBalanced(t *testing.T) {
	t.Parallel()
	const seeds = 6
	w := combat.Of(progress.HerbSatchel)
	for at := range progress.Perks {
		t.Run(w.Twists[at][0].ID, func(t *testing.T) {
			t.Parallel()
			ring := newTwistRing(t)
			ring.ks[0].char.Unlock(progress.HerbSatchel)
			place := w.Twists[at][0].Skill
			pair := func() (a, b float64) {
				bare := make([][]float64, len(twistFights))
				for i, how := range twistFights {
					for seed := range seeds {
						_, health := ring.score(progress.HerbSatchel, progress.Twists{}, 0, how, seed)
						bare[i] = append(bare[i], health)
					}
				}
				_, a = ring.worth(progress.HerbSatchel, picked(at, 1), place, bare)
				_, b = ring.worth(progress.HerbSatchel, picked(at, 2), place, bare)
				return a, b
			}
			sip := w.Pick(place).Sip != nil
			if sip {
				ring.close = 2
			}
			a, b := pair()
			if sip {
				ring.alone = true
				c, d := pair()
				if a < b || c > d {
					t.Errorf("with friends %s is worth %.0f and %s %.0f, and alone %.0f and %.0f: the first is for friends", w.Twists[at][0].ID, a, w.Twists[at][1].ID, b, c, d)
				}
				a, b = (a+c)/2, (b+d)/2
			}
			t.Logf("%s %.0f, %s %.0f", w.Twists[at][0].ID, a, w.Twists[at][1].ID, b)
			if a <= 0 || b <= 0 || max(a, b) > min(a, b)*(1+twistBand) {
				t.Errorf("%s is worth %.0f and %s %.0f: more than %.0f%% apart", w.Twists[at][0].ID, a, w.Twists[at][1].ID, b, 100*twistBand)
			}
		})
	}
}
