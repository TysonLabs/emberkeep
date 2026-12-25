package figure

import (
	"math"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/creature"
)

// lowestIn gives how high over the ground the lowest corner of a creature's
// parts comes in a clip, or in its stand with c nil. Only parts whose bones'
// names start with only count.
func lowestIn(t *testing.T, k *creature.Kind, c *creature.Clip, only string) (low, when float64) {
	t.Helper()
	parts, err := creatureParts(k)
	if err != nil {
		t.Fatal(err)
	}
	corners := map[int][][3]float64{}
	for bone, g := range parts {
		if !strings.HasPrefix(k.Rig.Bones[bone].Name, only) {
			continue
		}
		seen := map[[3]float64]bool{}
		pos, _, _ := g.faces()
		for i := 0; i < len(pos); i += 3 {
			at := [3]float64{float64(pos[i]), float64(pos[i+1]), float64(pos[i+2])}
			if !seen[at] {
				seen[at] = true
				corners[bone] = append(corners[bone], at)
			}
		}
	}
	if len(corners) == 0 {
		t.Fatalf("%s has no part %q", k.Name, only)
	}
	m := newCreature(k, parts, false)
	low = math.Inf(1)
	end := 0.0
	if c != nil {
		end = c.Length()
	}
	for at := 0.0; at <= end; at += 0.02 {
		a := creature.Animator{Kind: k}
		if c != nil {
			a.Show(creature.Motions["stand"], c, at)
		} else {
			a.Settle(creature.Motions["stand"])
		}
		f := Figure{Model: &m, Scale: 1, Squash: float32(a.Squash())}
		f.Stance, f.Lift = a.Stance(nil)
		bones := f.place()
		for bone, points := range corners {
			for _, p := range points {
				if y := bones[bone].Apply(p)[1]; y < low {
					low, when = y, at
				}
			}
		}
	}
	return low, when
}

// The Glasswing Moth is on the wing: its wings never touch the ground,
// standing, in its attack or in its special (#570).
func TestTheMothsWingsClearTheGround(t *testing.T) {
	k := creature.Named("glasswing_moth")
	for name, c := range map[string]*creature.Clip{"stand": nil, "attack": k.AttackClip, "special": k.SpecialClip} {
		if low, when := lowestIn(t, k, c, "wing"); low < 0.05 {
			t.Errorf("%s: a wing is %.2f blocks over the ground at %.2f s", name, low, when)
		} else {
			t.Logf("%s: %.2f blocks at the least", name, low)
		}
	}
}
