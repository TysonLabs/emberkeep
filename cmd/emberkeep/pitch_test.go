package main

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/world"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
)

// -pitch tilts the start view up by its degrees, so a picture from a plot
// can take in the top of the Keep; without it the view is along the road,
// a little down.
func TestPitchTiltsTheStartView(t *testing.T) {
	defer func(was float64) { startPitch = was }(startPitch)
	startPitch = 0
	level := newGame(worldgen.New(1, 1), new(world.World), ownX+0.5, ownZ+0.5)
	if level.cam.Pitch >= 0 {
		t.Errorf("the start view looks %g up, want a little down", level.cam.Pitch)
	}
	startPitch = 30
	up := newGame(worldgen.New(1, 1), new(world.World), ownX+0.5, ownZ+0.5)
	if got := float64(up.cam.Pitch) * 180 / math.Pi; math.Abs(got-30) > 1e-3 || up.cam.Yaw != level.cam.Yaw {
		t.Errorf("with -pitch 30 the view looks %g degrees up, turned %g; want 30, turned %g", got, up.cam.Yaw, level.cam.Yaw)
	}
}
