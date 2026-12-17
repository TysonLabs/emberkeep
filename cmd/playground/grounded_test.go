package main

import (
	"math"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/fluidity"
	"github.com/TysonLabs/emberkeep/internal/pose"
)

// The scripted previews of grounded movement (#235) export one whole
// playing with -frames-out, and play alone: not with -base or -then.
func TestTheGroundedPreviewsExportWhole(t *testing.T) {
	for name, want := range map[string]int{"start": 85, "stop": 85, "strafe start": 115, "combat run": 145, "land settle": 73, "roll exit": 98} {
		v := viewer{clip: newClip(pose.Motions[name], pose.Standard)}
		shots, err := v.frameShots(60)
		if err != nil {
			t.Fatal(err)
		}
		if len(shots) != want {
			t.Errorf("%s: %d frames at 60 a second, want %d", name, len(shots), want)
		}
		if _, err := composeMotion(layerOptions{motion: "slash", base: name}); err == nil {
			t.Errorf("-base %s is taken", name)
		}
		if _, err := composeMotion(layerOptions{motion: name, then: "walk"}); err == nil || !strings.Contains(err.Error(), "plays alone") {
			t.Errorf("-motion %s -then walk: %v", name, err)
		}
	}
}

// The window's time line shows the leans of the values in use, and a
// -data reload of movement/fluidity.json changes them.
func TestTheGroundedPreviewsFollowTheValues(t *testing.T) {
	pose.LeansFrom(fluidity.TunedLeans)
	t.Cleanup(func() { pose.LeansFrom(nil); fluidity.Use(nil) })
	lean := func() float64 {
		c := newClip(pose.Motions["start"], pose.Standard)
		most := 0.0
		for at := 0.0; at < 1; at += 0.01 {
			mo := c.at(at)
			f, _ := mo.anim.LeanNow()
			most = math.Max(most, f)
		}
		return most
	}
	if got := lean(); math.Abs(got-6) > 1e-9 {
		t.Errorf("the start leans %v°, want 6", got)
	}
	f := *fluidity.MustBuiltIn()
	f.Locomotion.LeanStartDeg = 3
	fluidity.Use(&f)
	if got := lean(); math.Abs(got-3) > 1e-9 {
		t.Errorf("with lean_start_deg 3 the start leans %v°", got)
	}
}
