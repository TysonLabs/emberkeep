package main

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/pose"
)

// The playground body takes each blow's forward step (#235), as the game
// does, and the body's path under -onion paths shows it. The combo steps
// each of its blows (#243): 0.5, 0.4 and 0.6 blocks; the combo broken
// after hit 2 the first two; the slash then the combo, 0.5 and 1.5.
func TestThePlaygroundBodyStepsWithTheBlow(t *testing.T) {
	name, err := composeMotion(layerOptions{motion: "slash", then: "combo"})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { delete(pose.Motions, name); delete(composedOptions, name) })
	for _, c := range []struct {
		motion string
		dist   float64
	}{
		{"slash", 0.5}, {"slam", 0.8}, {"combo", 1.5}, {"combo-broken", 0.9}, {name, 2.0}, {"ready", 0},
	} {
		clip := newClip(pose.Motions[c.motion], pose.Standard)
		end := clip.length()
		if end == 0 {
			end = 2
		}
		got := clip.at(end - 0.05).body
		if d := math.Hypot(got[0], got[1]); math.Abs(d-c.dist) > 1e-6 {
			t.Errorf("%s: the body stepped %v, want %v", c.motion, d, c.dist)
		}
		var p paths
		p.traceBody(0, end-0.05, clip)
		if (len(p.body) > 0) != (c.dist > 0) {
			t.Errorf("%s: a body path of %d points", c.motion, len(p.body))
		}
	}
}
