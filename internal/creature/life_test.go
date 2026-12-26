package creature

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/rig"
)

// It moves while it stands, the same way for the same seed, and two of a
// kind do not move together.
func TestALifeMovesAndHasItsOwnMoments(t *testing.T) {
	t.Parallel()
	k := Named("acorn_slinger")
	run := func(seed uint64, speed float64) (out []rig.Stance, most float64) {
		a := Animator{Kind: k, Seed: seed}
		for range 600 {
			a.Advance(Input{Forward: speed}, 1.0/60)
			s, _ := a.Stance(nil)
			out = append(out, append(rig.Stance(nil), s...))
			most = math.Max(most, a.Raised())
		}
		return out, most
	}
	same := func(a, b []rig.Stance) bool {
		for i := range a {
			for j := range a[i] {
				if a[i][j] != b[i][j] {
					return false
				}
			}
		}
		return true
	}
	one, _ := run(1, 0)
	again, _ := run(1, 0)
	two, _ := run(2, 0)
	if same(one[:300], one[300:]) {
		t.Error("it stands like a statue")
	}
	if !same(one, again) {
		t.Error("the same seed moves in two ways")
	}
	if same(one, two) {
		t.Error("two of them move together")
	}
	_, walk := run(1, 1.5)
	_, fast := run(1, 5)
	if !(walk > 0 && fast > walk) {
		t.Errorf("it hops %v at a walk and %v at a run", walk, fast)
	}
}

// A clip played on the move leaves the legs stepping.
func TestAnAttackOnTheMoveKeepsTheLegsGoing(t *testing.T) {
	t.Parallel()
	k := Named("acorn_slinger")
	leg, err := k.bone("test", "leg_l")
	if err != nil {
		t.Fatal(err)
	}
	swing := func(speed float64) float64 {
		a := Animator{Kind: k}
		var from, to float64
		for i := range 180 {
			a.Advance(Input{Forward: speed}, 1.0/60)
			if i >= 60 {
				a.PlayClip(k.AttackClip, float64(i-60)/60)
			}
			a.Stance(nil)
			if i >= 80 && i < 130 {
				v := a.last[k.Life.joints[leg][rig.Pitch]]
				from, to = math.Min(from, v), math.Max(to, v)
			}
		}
		return to - from
	}
	if still, on := swing(0), swing(5); !(on > still+0.4) {
		t.Errorf("in an attack its leg swings %v standing and %v on the move", still, on)
	}
}
