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
// ("ease": "curve" in the clip file) shows its two handles too. Drag a
// handle to change the curve (#202): the action plays with it at once,
// Ctrl Z takes the drag back, and Ctrl S saves the key's "curve" to the
// -data folder. A handle stops at the file's limits: x from 0 to 1, y from
// -1 to 2. Changing the handles in the file still works.

const (
	graphSide  = 140 // the graph's square, in points
	graphSteps = 48  // straight pieces the curve is drawn with
	handleGrab = 9   // how near a press must be to a handle to take it, in points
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
	box := graphBox(rl.GetScreenWidth(), rl.GetScreenHeight())
	rl.DrawRectangleRec(rl.NewRectangle(box.X-6, box.Y-26, box.Width+12, box.Height+50), graphBack)
	// Overshoot room: the curve may go from -1 to 2, but most stay in 0 to 1.
	at := func(x, y float64) rl.Vector2 { return graphAt(box, x, y) }
	rl.DrawRectangleLinesEx(box, 1, barBack)
	pts := graphPoints(seg.key)
	for i := 1; i < len(pts); i++ {
		rl.DrawLineEx(at(pts[i-1][0], pts[i-1][1]), at(pts[i][0], pts[i][1]), 2, graphLine)
	}
	if seg.key.Ease == pose.Curve {
		h := seg.key.Handles
		for i, hd := range [2][4]float64{{0, 0, h[0], h[1]}, {1, 1, h[2], h[3]}} {
			rl.DrawLineEx(at(hd[0], hd[1]), at(hd[2], hd[3]), 1, graphHandle)
			r := float32(4)
			if v.curveDrag == i+1 {
				r = 6 // the handle being dragged
			}
			rl.DrawCircleV(at(hd[2], hd[3]), r, graphHandle)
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

// graphBox gives where the easing graph's square is in a window of a size:
// above the time bar, at its left.
func graphBox(w, h int) rl.Rectangle {
	bar := barRect(w, h)
	return rl.NewRectangle(bar.X, bar.Y-graphSide-60, graphSide, graphSide)
}

// graphAt gives where a point of the graph, x and y from 0 to 1, is in the
// window.
func graphAt(box rl.Rectangle, x, y float64) rl.Vector2 {
	return rl.NewVector2(box.X+float32(x)*box.Width, box.Y+box.Height-float32(y)*box.Height)
}

// graphPoint gives the point of the graph at a place in the window, kept
// within a handle's limits: x from 0 to 1, y from -1 to 2.
func graphPoint(box rl.Rectangle, at rl.Vector2) (x, y float64) {
	x = float64((at.X - box.X) / box.Width)
	y = float64((box.Y + box.Height - at.Y) / box.Height)
	return max(0, min(1, x)), max(-1, min(2, y))
}

// handleNear gives which handle of a curve a press at a place takes: 1 the
// first, 2 the second, 0 neither. The nearer wins.
func handleNear(box rl.Rectangle, h [4]float64, at rl.Vector2) int {
	best, which := float32(handleGrab*handleGrab), 0
	for i := range 2 {
		p := graphAt(box, h[2*i], h[2*i+1])
		dx, dy := p.X-at.X, p.Y-at.Y
		if d := dx*dx + dy*dy; d <= best {
			best, which = d, i+1
		}
	}
	return which
}

// dragHandle moves a handle of a curve to a point, kept within the limits.
func dragHandle(h [4]float64, which int, x, y float64) [4]float64 {
	if which == 1 || which == 2 {
		h[2*(which-1)] = max(0, min(1, x))
		h[2*(which-1)+1] = max(-1, min(2, y))
	}
	return h
}

// curveMouse lets the handles of the easing graph be dragged while a clip
// is posed: a press on a handle takes it, and the drag moves it, the
// clip changing as it goes. One drag is one change to undo. It reports
// whether the mouse is on a handle, so the drag does not turn the camera.
func (v *viewer) curveMouse() bool {
	if !rl.IsMouseButtonDown(rl.MouseButtonLeft) {
		if v.curveDrag != 0 && v.curveBefore == nil {
			v.ed.say("curve handles moved: ctrl S saves, ctrl Z undoes", false)
		}
		v.curveDrag, v.curveBefore = 0, nil
		return false
	}
	a, t, ok := v.editing()
	if !ok {
		v.curveDrag = 0
		return false
	}
	tr := v.track(a)
	seg, ok := segmentAt(tr.Keys(), t)
	box := graphBox(rl.GetScreenWidth(), rl.GetScreenHeight())
	at := rl.GetMousePosition()
	if rl.IsMouseButtonPressed(rl.MouseButtonLeft) && !v.scrubbing && !v.panelHeld {
		v.curveDrag = 0
		if ok && seg.key.Ease == pose.Curve {
			if which := handleNear(box, seg.key.Handles, at); which != 0 {
				v.curveDrag, v.curveKey = which, seg.index
				before := snapshot{act: a, clip: a.State(), posed: v.posed.pose, posedOff: v.posed.off, posedFP: v.posed.fp}
				v.curveBefore = &before // kept for undo once the drag changes something
			}
		}
	}
	if v.curveDrag == 0 {
		return false
	}
	if !ok || seg.index != v.curveKey || seg.key.Ease != pose.Curve {
		return true // the moment moved off the key: hold the drag, change nothing
	}
	x, y := graphPoint(box, at)
	v.setHandles(a, tr, seg.index, dragHandle(seg.key.Handles, v.curveDrag, x, y))
	return true
}

// setHandles sets a key's curve handles, as a drag leaves them, and plays
// the clip with them.
func (v *viewer) setHandles(a *pose.Action, tr pose.Track, key int, h [4]float64) {
	if tr.Keys()[key].Handles == h {
		return
	}
	if err := tr.SetHandles(key, h); err != nil {
		v.ed.say(err.Error(), true)
		return
	}
	if v.curveBefore != nil {
		v.ed.undo = append(v.ed.undo, *v.curveBefore)
		v.ed.redo = nil
		v.curveBefore = nil
	}
	v.markDirty(a)
	held, off := v.posed.pose, v.posed.off
	v.relayout()
	if v.posed.on {
		v.posed.pose, v.posed.off = held, off // a pose set by hand stays
	}
}
