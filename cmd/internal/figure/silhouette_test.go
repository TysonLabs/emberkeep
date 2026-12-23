package figure

import (
	"testing"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/progress"
)

// Each skill of the Ember Censer has a black shape of its own at its hit
// (#478): of the points either shape covers, a quarter or more are in only
// one of the two, from the side or from in front.
func TestTheCensersSkillsHaveShapesOfTheirOwn(t *testing.T) {
	const size = 120
	m := &Shapes()[0]
	censer := StarterItems(false)[2]
	w := combat.Of(progress.EmberCenser)
	acts := []*pose.Action{w.Basic.Act}
	for _, s := range w.Skills {
		acts = append(acts, s.Act)
	}
	shapes := make([][2][]uint8, len(acts))
	for i, a := range acts {
		for k, angle := range []float64{90, 35} {
			shapes[i][k] = SilhouetteAt(m, censer, nil, pose.Motions[a.Name], a.HitTime(), size, angle).Pix
		}
	}
	for i := range acts {
		for j := range i {
			best := 0.0
			for k := range 2 {
				one, any := 0, 0
				for n, p := range shapes[i][k] {
					q := shapes[j][k][n]
					if p == 0 || q == 0 {
						any++
					}
					if p != q {
						one++
					}
				}
				if any == 0 {
					t.Fatalf("%s and %s are empty", acts[i].Name, acts[j].Name)
				}
				best = max(best, float64(one)/float64(any))
			}
			if best < 0.25 {
				t.Errorf("%s and %s share a shape: %.0f%% differs", acts[i].Name, acts[j].Name, best*100)
			}
		}
	}
}

// A figure drawn with no chain in its pose, as in a menu, still has its
// lantern, hanging straight down from the fist.
func TestTheLanternHangsWithNoChainInThePose(t *testing.T) {
	m := &Shapes()[0]
	var a pose.Animator
	a.Settle(pose.Motions["stand"])
	f := &Figure{Model: m, Pose: a.Pose(), Main: StarterItems(false)[2], X: 7, Z: -3, Yaw: 1}
	placed := f.place()
	it := f.hanging(placed)
	last := it.hung[len(it.hung)-1].at
	top, low := last.Origin(), last.Apply([3]float64{0, -pose.ChainLantern, 0})
	foot := placed[MainHand.bone()].Then(it.at).Apply([3]float64{0, -pose.ChainHandle, 0})
	if d := top[1] - low[1]; d < pose.ChainLantern-1e-9 {
		t.Errorf("the lantern leans: %v to %v", top, low)
	}
	if d := foot[1] - top[1] - 3*pose.ChainLink; d > 1e-9 || d < -1e-9 {
		t.Errorf("the ring is %v off the chain's end", d)
	}
}
