package main

import (
	"fmt"
	"math"
	"sort"

	"github.com/TysonLabs/emberkeep/internal/flycam"
	"github.com/TysonLabs/emberkeep/internal/world"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
)

// The measuring flight: -bench flies the camera round the middle of the world
// on a fixed path and reports how long frames took. It is for comparing one
// build with another on the same machine, so the path never changes.

// benchSeconds is how long -bench flies for, or 0 for a normal run.
var benchSeconds float64

// benchLow is how high over the ground under it the flight goes, in
// blocks, for a flight low over the land among the animals (-bench-low,
// #387). 0 is the usual flight, high over the hills.
var benchLow float64

// benchStill keeps the camera where it starts for the whole of -bench
// (-bench-still), to measure one view, such as the Keep from a far plot.
var benchStill bool

// benchWarmUp is how many frames at the start of the flight are not counted,
// while the graphics driver settles.
const benchWarmUp = 20

// benchPath puts the camera where the flight is after t seconds: a circle
// round the middle of the world, above the hills, once every 20 seconds,
// looking ahead along the circle and a little down and inwards. With low
// above 0 it goes that many blocks over ground, the height of the land at
// a column, and looks ahead along the circle a little down.
func benchPath(cam *flycam.Camera, t, low float64, ground func(x, z int) int) {
	const lap, radius = 20.0, 120.0
	cx, cz := float64(world.WorldSizeX)/2, float64(world.WorldSizeZ)/2
	a := 2 * math.Pi * t / lap
	x, z := cx+radius*math.Cos(a), cz+radius*math.Sin(a)
	ahead := a + 1.1 // radians further round the circle
	if low > 0 {
		height := float32(float64(ground(int(x), int(z))) + low)
		cam.X, cam.Y, cam.Z = float32(x), height, float32(z)
		near := a + 0.25
		cam.LookAt(float32(cx+radius*math.Cos(near)), height-float32(low)*0.6, float32(cz+radius*math.Sin(near)))
		return
	}
	const height = worldgen.WaterLevel + 70
	cam.X, cam.Y, cam.Z = float32(x), height, float32(z)
	cam.LookAt(float32(cx+radius*0.7*math.Cos(ahead)), height-28, float32(cz+radius*0.7*math.Sin(ahead)))
}

// frameStats sums up frame times, which are in seconds.
type frameStats struct {
	frames              int
	mean, median, worst float64 // milliseconds
	p95                 float64 // milliseconds: 95 frames in 100 were quicker
	slow                float64 // milliseconds: 99 frames in 100 were quicker
}

// measure sums up frame times. Times that are not positive finite numbers
// are left out.
func measure(seconds []float32) frameStats {
	ms := make([]float64, 0, len(seconds))
	total := 0.0
	for _, s := range seconds {
		v := float64(s) * 1000
		if v > 0 && !math.IsInf(v, 0) {
			ms = append(ms, v)
			total += v
		}
	}
	if len(ms) == 0 {
		return frameStats{}
	}
	sort.Float64s(ms)
	median := ms[len(ms)/2]
	if len(ms)%2 == 0 {
		median = (ms[len(ms)/2-1] + median) / 2
	}
	return frameStats{
		frames: len(ms),
		mean:   total / float64(len(ms)),
		median: median,
		p95:    ms[min(len(ms)-1, len(ms)*95/100)],
		slow:   ms[min(len(ms)-1, len(ms)*99/100)],
		worst:  ms[len(ms)-1],
	}
}

// fps turns a frame time in milliseconds into frames a second.
func fps(ms float64) float64 {
	if ms <= 0 {
		return 0
	}
	return 1000 / ms
}

// report is what -bench prints. load is the seconds from the start to the
// whole world drawn; shown is the mean number of chunks drawn a frame out of
// held, the chunks that have anything to draw, and drawn the mean number of
// faces drawn a frame (chunks and ground cover) out of faces, the chunks'
// faces on the graphics card.
func (f frameStats) report(look string, load, shown, drawn float64, held, faces, worldChunks int, goMB float64) string {
	return fmt.Sprintf(`look %s
loaded in %.1f s: %d chunks hold blocks, %d have faces, %d faces
frames %d
  mean    %6.2f ms  (%.0f a second)
  median  %6.2f ms  (%.0f a second)
  p95     %6.2f ms  (%.0f a second)
  slow 1%% %6.2f ms  (%.0f a second)
  worst   %6.2f ms
chunks drawn a frame %.0f of %d
faces drawn a frame %.0f
Go memory %.0f MB (the graphics card's copy of the meshes is not counted)
`, look, load, worldChunks, held, faces, f.frames, f.mean, fps(f.mean), f.median, fps(f.median), f.p95, fps(f.p95), f.slow, fps(f.slow), f.worst, shown, held, drawn, goMB)
}
