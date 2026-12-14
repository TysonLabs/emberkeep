package main

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/pose"
)

// span returns the lowest and highest filled rows of a part, in voxels
// above its joint.
func span(g *grid) (lo, hi float64) {
	lo, hi = math.Inf(1), math.Inf(-1)
	for y := 0; y < g.ny; y++ {
		for x := 0; x < g.nx; x++ {
			for z := 0; z < g.nz; z++ {
				if g.filled(x, y, z) {
					lo = math.Min(lo, float64(y)-float64(g.py))
					hi = math.Max(hi, float64(y+1)-float64(g.py))
				}
			}
		}
	}
	return lo, hi
}

// The animation moves the joints of pose.Standard. Every gear set must be
// sculpted to those lengths, or feet sink into the ground and limbs come
// apart at the joints.
func TestEveryGearSetIsSculptedToTheStandardBody(t *testing.T) {
	b := pose.Standard
	v := func(blocks float64) float64 { return blocks / vox }
	for i := range gearSets {
		s := &gearSets[i]
		if lo, _ := span(s.shinGrid()); lo != -v(b.Shin+b.Foot) {
			t.Errorf("%s: the boot's sole is %v voxels below the knee, want %v", s.name, -lo, v(b.Shin+b.Foot))
		}
		if lo, hi := span(s.thighGrid()); lo > -v(b.Thigh) || hi < 0 {
			t.Errorf("%s: the thigh runs from %v to %v, and must reach from the hip to the knee %v below", s.name, lo, hi, v(b.Thigh))
		}
		if lo, hi := span(s.upperArmGrid()); lo > -v(b.UpperArm) || hi < 0 {
			t.Errorf("%s: the upper arm runs from %v to %v, and must reach the elbow %v below", s.name, lo, hi, v(b.UpperArm))
		}
		if lo, _ := span(s.forearmGrid()); lo != -v(b.Forearm) {
			t.Errorf("%s: the hand ends %v voxels below the elbow, want %v", s.name, -lo, v(b.Forearm))
		}
		if lo, hi := span(s.torsoGrid()); lo != 0 || hi < v(b.Torso+b.Neck) {
			t.Errorf("%s: the torso and neck run from %v to %v, want 0 to at least %v", s.name, lo, hi, v(b.Torso+b.Neck))
		}
		// The skull is the head of the body; a hat, a crest or horns may
		// stand above it.
		if lo, hi := span(s.head()); lo != 0 || hi < v(b.Head) {
			t.Errorf("%s: the head runs from %v to %v, want 0 to at least %v", s.name, lo, hi, v(b.Head))
		}
	}
	if h := b.Height() / vox; math.Abs(h-47) > 1e-9 {
		t.Errorf("the body is %v voxels tall, want 47", h)
	}
}
