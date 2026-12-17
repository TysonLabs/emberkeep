package main

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/pose"
)

// The easing graph shows the stretch of keys the moment is in, with the
// key's curve.
func TestTheEasingGraph(t *testing.T) {
	keys := []pose.Key{{At: 0, Ease: pose.Linear}, {At: 0.4, Ease: pose.Curve, Handles: [4]float64{0.1, 0.9, 0.2, 1}}, {At: 1}}
	seg, ok := segmentAt(keys, 0.7)
	if !ok || seg.index != 1 || math.Abs(seg.into-0.5) > 1e-12 {
		t.Fatalf("at 0.7 s: %+v %v", seg, ok)
	}
	if _, ok := segmentAt(keys, 1); ok {
		t.Error("the end is in a stretch")
	}
	pts := graphPoints(seg.key)
	if len(pts) != graphSteps+1 || pts[0] != [2]float64{0, 0} || pts[graphSteps] != [2]float64{1, 1} {
		t.Errorf("the curve runs from %v to %v", pts[0], pts[len(pts)-1])
	}
	if mid := pts[graphSteps/2]; math.Abs(mid[1]-pose.CurveAt(seg.key.Handles, 0.5)) > 1e-12 || mid[1] < 0.8 {
		t.Errorf("half way the curve is at %v", mid)
	}
	if lin := graphPoints(keys[0])[graphSteps/4]; math.Abs(lin[1]-0.25) > 1e-12 {
		t.Errorf("a linear key's graph is at %v a quarter of the way", lin)
	}
}
