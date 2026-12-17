package figure

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/rig"
)

// The shin is cut at the ankle and its foot at the toe's line (#202). The
// pieces draw the faces the whole shin draws, in the same shades, and add
// faces only on the cut lines, which close each piece.
func TestCutLegPartsDrawTheSameFaces(t *testing.T) {
	_, sculpts := testModels(t)
	type face struct {
		pos [18]float32
		col [24]uint8
	}
	for _, c := range sculpts {
		parts := c.parts()
		whole := c.shin
		v := whole.voxel()
		faces := func(g *grid) map[face]int {
			pos, _, col := g.faces()
			out := map[face]int{}
			dx, dy := (g.px-whole.px)*v, (g.py-whole.py)*v // the piece's joint from the whole's
			for i := 0; i+18 <= len(pos); i += 18 {
				var f face
				copy(f.pos[:], pos[i:i+18])
				for k := 0; k < 18; k += 3 {
					f.pos[k] += dx
					f.pos[k+1] += dy
				}
				copy(f.col[:], col[i/18*24:i/18*24+24])
				out[f]++
			}
			return out
		}
		all := faces(whole)
		pieces := map[face]int{}
		for _, b := range []int{pose.BoneShinR, pose.BoneFootR, pose.BoneToeR} {
			for f, n := range faces(parts[b]) {
				pieces[f] += n
			}
		}
		ankle := float32(parts[pose.BoneFootR].rowHi-int(whole.py)) * v
		toe := float32(parts[pose.BoneToeR].colLo) * v
		for f, n := range pieces {
			if all[f] == n {
				continue
			}
			onY, onX := true, true
			for k := 0; k < 18; k += 3 {
				onY = onY && math.Abs(float64(f.pos[k+1]-ankle)) < 1e-6
				onX = onX && math.Abs(float64(f.pos[k]-(toe-whole.px*v))) < 1e-6
			}
			if !(onY || onX) || all[f] != 0 {
				t.Fatalf("a face of the pieces is not one of the whole's: %v", f.pos)
			}
		}
		for f, n := range all {
			if pieces[f] != n {
				t.Fatalf("a face of the whole shin is not drawn: %v", f.pos)
			}
		}
	}
}

// The foot block on every character: the rows under the ankle, Foot high,
// and the toe's line at the front third of it, within a sixteenth.
func TestTheFootSplitOnEveryCharacter(t *testing.T) {
	names, sculpts := testModels(t)
	for i, c := range sculpts {
		parts := c.parts()
		foot, toe := parts[pose.BoneFootR], parts[pose.BoneToeR]
		v := float64(c.shin.voxel())
		heel, tip := math.MaxInt, -1
		lo, hi := foot.rows()
		for y := lo; y < hi; y++ {
			for z := range c.shin.nz {
				for x := range c.shin.nx {
					if c.shin.filled(x, y, z) {
						heel, tip = min(heel, x), max(tip, x+1)
					}
				}
			}
		}
		if tip < 0 || toe.colLo >= toe.colHi {
			t.Fatalf("%s: no foot block", names[i])
		}
		third := float64(heel) + float64(tip-heel)*2/3
		line := float64(toe.colLo)
		height := float64(hi-lo) * v
		t.Logf("%s: the foot is %v blocks long and %v high; the toe's line is %v voxels from the heel, the front third begins at %.2f", names[i],
			float64(tip-heel)*v, height, line-float64(heel), third-float64(heel))
		if math.Abs(height-voxBody.Foot) > 1e-9 || math.Abs(line-third)*v > 1.0/16 {
			t.Errorf("%s: the foot is %v high; its toe's line is %v voxels from the front third", names[i], height, line-third)
		}
	}
}

// The new joints turn their bones: the neck takes the head, the ankle the
// foot and the toe, and the toe only the toe.
func TestTheNeckAnkleAndToeTurnTheirParts(t *testing.T) {
	r := voxBody.Rig()
	place := func(p pose.Pose) []rig.Mat { return r.Place(p.Stance(nil), rig.Shift(0, p.Hips, 0), nil) }
	still := pose.Pose{Body: voxBody, Hips: voxBody.HipHeight()}
	at := place(still)
	moved := func(p pose.Pose, bone int) bool {
		got := place(p)
		q := [3]float64{0.1, -0.05, 0.02}
		return dist(got[bone].Apply(q), at[bone].Apply(q)) > 1e-6
	}
	neck := still
	neck.NeckTwist, neck.NeckNod = 0.5, 0.3
	ankle := still
	ankle.Ankle[pose.Right] = 0.4
	toe := still
	toe.Toe[pose.Right] = 0.6
	for _, c := range []struct {
		name  string
		p     pose.Pose
		bone  int
		moves bool
	}{
		{"neck: head", neck, pose.BoneHead, true}, {"neck: chest", neck, pose.BoneChest, false},
		{"ankle: foot", ankle, pose.BoneFootR, true}, {"ankle: toe", ankle, pose.BoneToeR, true}, {"ankle: shin", ankle, pose.BoneShinR, false},
		{"toe: toe", toe, pose.BoneToeR, true}, {"toe: foot", toe, pose.BoneFootR, false}, {"toe: left toe", toe, pose.BoneToeL, false},
	} {
		if got := moved(c.p, c.bone); got != c.moves {
			t.Errorf("%s: moved %v, want %v", c.name, got, c.moves)
		}
	}
	// The toe turns about the ball of the foot, at the sole: that point stays.
	ball := [3]float64{}
	if d := dist(place(toe)[pose.BoneToeR].Apply(ball), at[pose.BoneToeR].Apply(ball)); d > 1e-12 {
		t.Errorf("the toe's joint moved %v blocks", d)
	}
}
