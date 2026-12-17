package main

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/fluidity"
	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/pose"
)

// leanRun has a game stand, run forward, stop, and roll, at a frame rate,
// with the grounded leans on or off. It gives where the body and the eye
// were each frame, the first-person pose and offsets, and the most
// forward and back lean the body showed.
func leanRun(t *testing.T, on bool, fps float64) (places [][3]float64, fp []pose.Pose, most, least float64) {
	t.Helper()
	if on {
		pose.LeansFrom(fluidity.TunedLeans)
	} else {
		pose.LeansFrom(nil)
	}
	t.Cleanup(func() { pose.LeansFrom(nil) })
	g := fighter()
	g.mode = fighting
	dt := 1 / fps
	for i, clock := 0, 0.0; clock < 3; i, clock = i+1, clock+dt {
		in := physics.Input{}
		switch {
		case clock > 0.3 && clock < 1.3:
			in.Forward = 1
		case clock > 2 && clock < 2.05:
			in.Roll = true
		}
		g.move(in, dt)
		g.animate(dt)
		places = append(places, g.player.Pos, g.eye)
		p, _ := g.anim.FirstPerson()
		fp = append(fp, p)
		f, _ := g.anim.LeanNow()
		most, least = math.Max(most, f), math.Min(least, f)
	}
	return places, fp, most, least
}

// The game gives the body its own change of speed, and the body leans
// all the way into a start (6°) and a stop (4°) at any frame rate. Where
// the body and the eye are, and the first-person view, are the same as
// with the leans off: pose only, and none of it in first person.
func TestTheGameLeansTheBodyAndNothingElse(t *testing.T) {
	for _, fps := range []float64{60, 144, 30} {
		offPlaces, offFP, _, _ := leanRun(t, false, fps)
		places, fp, most, least := leanRun(t, true, fps)
		if math.Abs(most-6) > 1e-6 || math.Abs(least+4) > 1e-6 {
			t.Errorf("%v frames a second: the body leans from %v to %v, want -4 to 6", fps, least, most)
		}
		for i := range places {
			if places[i] != offPlaces[i] {
				t.Fatalf("%v frames a second: frame %d the body or the eye is at %v, %v with the leans off", fps, i/2, places[i], offPlaces[i])
			}
		}
		for i := range fp {
			if fp[i] != offFP[i] {
				t.Fatalf("%v frames a second: frame %d the first-person pose differs with the leans on", fps, i)
			}
		}
	}
}
