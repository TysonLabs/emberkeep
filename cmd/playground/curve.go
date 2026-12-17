package main

import (
	"fmt"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/internal/pose"
)

// The easing graph (#202): while a clip is posed, a small graph at the
// bottom left shows how the joints move from the key before the moment
// shown to the next: the share of the way (up) against the share of the
// time (along), with a dot at the moment shown. A key with a curve
// ("ease": "curve" in the clip file) shows its two handles too. The file
// is the place to change the handles; with -data a save shows at once.

const (
	graphSide  = 140 // the graph's square, in points
	graphSteps = 48  // straight pieces the curve is drawn with
)

var (
	graphBack   = rl.NewColor(236, 236, 232, 230)
	graphLine   = rl.NewColor(52, 138, 160, 255)
	graphHandle = rl.NewColor(217, 164, 65, 255)
)

// segment is the stretch of a track the moment shown is in: the key it
// starts at, and how far through it the moment is, from 0 to 1.
type segment struct {
	key   pose.Key
	index int
	into  float64
}

// segmentAt gives the stretch of keys a time is in, or false when it is
// in none (before the first key, or after the last).
func segmentAt(keys []pose.Key, t float64) (segment, bool) {
	for i := 0; i+1 < len(keys); i++ {
		if t >= keys[i].At && t < keys[i+1].At {
			return segment{key: keys[i], index: i, into: (t - keys[i].At) / (keys[i+1].At - keys[i].At)}, true
		}
	}
	return segment{}, false
}

// graphPoints gives the curve of a key's easing as points, x and y from 0
// to 1, graphSteps+1 of them.
func graphPoints(k pose.Key) [][2]float64 {
	out := make([][2]float64, graphSteps+1)
	for i := range out {
		x := float64(i) / graphSteps
		y := k.Ease.Share(x)
		if k.Ease == pose.Curve {
			y = pose.CurveAt(k.Handles, x)
		}
		out[i] = [2]float64{x, y}
	}
	return out
}

// drawCurve draws the easing graph, while a person's clip is posed.
func (v *viewer) drawCurve() {
	a, t, ok := v.editing()
	if !ok {
		return
	}
	seg, ok := segmentAt(v.track(a).Keys(), t)
	if !ok {
		return
	}
	bar := barRect(rl.GetScreenWidth(), rl.GetScreenHeight())
	box := rl.NewRectangle(bar.X, bar.Y-graphSide-60, graphSide, graphSide)
	rl.DrawRectangleRec(rl.NewRectangle(box.X-6, box.Y-26, box.Width+12, box.Height+50), graphBack)
	// Overshoot room: the curve may go from -1 to 2, but most stay in 0 to 1.
	at := func(x, y float64) rl.Vector2 {
		return rl.NewVector2(box.X+float32(x)*box.Width, box.Y+box.Height-float32(y)*box.Height)
	}
	rl.DrawRectangleLinesEx(box, 1, barBack)
	pts := graphPoints(seg.key)
	for i := 1; i < len(pts); i++ {
		rl.DrawLineEx(at(pts[i-1][0], pts[i-1][1]), at(pts[i][0], pts[i][1]), 2, graphLine)
	}
	if seg.key.Ease == pose.Curve {
		h := seg.key.Handles
		for _, hd := range [2][4]float64{{0, 0, h[0], h[1]}, {1, 1, h[2], h[3]}} {
			rl.DrawLineEx(at(hd[0], hd[1]), at(hd[2], hd[3]), 1, graphHandle)
			rl.DrawCircleV(at(hd[2], hd[3]), 4, graphHandle)
		}
	}
	y := seg.key.Ease.Share(seg.into)
	if seg.key.Ease == pose.Curve {
		y = pose.CurveAt(seg.key.Handles, seg.into)
	}
	rl.DrawCircleV(at(seg.into, y), 5, hitInk)
	label := fmt.Sprintf("key %d: %s", seg.index+1, seg.key.Ease)
	if seg.key.Ease == pose.Curve {
		h := seg.key.Handles
		label = fmt.Sprintf("key %d: curve %.2g %.2g %.2g %.2g", seg.index+1, h[0], h[1], h[2], h[3])
	}
	rl.DrawText(label, int32(box.X), int32(box.Y)-20, 16, ink)
	rl.DrawText("time", int32(box.X), int32(box.Y+box.Height)+4, 14, ink)
}
