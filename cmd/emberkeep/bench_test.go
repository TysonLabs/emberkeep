package main

import (
	"math"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/flycam"
	"github.com/TysonLabs/emberkeep/internal/world"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
)

func TestMeasure(t *testing.T) {
	if got := measure(nil); got != (frameStats{}) {
		t.Fatalf("no frames gave %+v", got)
	}
	// 100 frames of 1 to 100 ms, out of order, with three that do not count.
	var times []float32
	for i := 100; i >= 1; i-- {
		times = append(times, float32(i)/1000)
	}
	times = append(times, 0, -1, float32(math.Inf(1)), float32(math.NaN()))
	got := measure(times)
	near := func(a, b float64) bool { return math.Abs(a-b) < 1e-3 }
	if got.frames != 100 || !near(got.mean, 50.5) || !near(got.median, 50.5) || !near(got.p95, 96) || !near(got.slow, 100) || !near(got.worst, 100) {
		t.Fatalf("measure = %+v", got)
	}
	// With 200 frames the slow 1% mark is below the worst.
	times = times[:0]
	for i := 1; i <= 200; i++ {
		times = append(times, float32(i)/1000)
	}
	if got := measure(times); !near(got.p95, 191) || !near(got.slow, 199) || !near(got.worst, 200) {
		t.Fatalf("measure of 200 frames = %+v", got)
	}
	if fps(4) != 250 || fps(0) != 0 {
		t.Fatal("fps is wrong")
	}
	text := got.report("lit", 1.5, 12, 2100, 34, 5600, 78, 90)
	for _, want := range []string{"look lit", "loaded in 1.5 s: 78 chunks hold blocks, 34 have faces, 5600 faces", "frames 100", "p95      96.00 ms", "chunks drawn a frame 12 of 34", "faces drawn a frame 2100", "Go memory 90 MB"} {
		if !strings.Contains(text, want) {
			t.Errorf("the report lacks %q:\n%s", want, text)
		}
	}
}

func TestMeasureEvenMedianAveragesTheMiddleFrames(t *testing.T) {
	got := measure([]float32{0.001, 0.001, 0.1, 0.1})
	if math.Abs(got.median-50.5) > 1e-3 {
		t.Fatalf("median = %v ms, want 50.5 ms", got.median)
	}
}

func TestBenchPathStaysInTheWorldAboveTheGround(t *testing.T) {
	var first, cam flycam.Camera
	benchPath(&first, 0, 0, nil)
	for step := 0; step <= 400; step++ {
		at := float64(step) * 0.05
		benchPath(&cam, at, 0, nil)
		x, z := int(cam.X), int(cam.Z)
		if !world.InWorld(x, int(cam.Y), z) {
			t.Fatalf("at %v s the camera is outside the world: %v %v %v", at, cam.X, cam.Y, cam.Z)
		}
		for seed := uint32(1); seed <= 5; seed++ {
			if ground := worldgen.Height(seed, x, z); float64(cam.Y) < float64(ground)+8 {
				t.Fatalf("at %v s, seed %d: the camera is at %v and the ground at %d", at, seed, cam.Y, ground)
			}
		}
		if _, fy, _ := cam.Forward(); fy > -0.05 || fy < -0.7 {
			t.Fatalf("at %v s the camera looks up or straight down: %v", at, fy)
		}
	}
	// One lap takes 20 seconds, and the path is the same every time.
	if cam != first {
		t.Fatalf("after a lap the camera is at %+v, not back at %+v", cam, first)
	}
	benchPath(&cam, 5, 0, nil)
	if cam == first {
		t.Fatal("the camera does not move")
	}
}
