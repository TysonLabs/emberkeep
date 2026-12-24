package impact

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The swing's trail (#204, spec section 9.1): a ribbon that follows the
// blade's tip from trail.from_ms to trail.to_ms of the swing. Each piece
// of it lasts segment_ms, fading to nothing. Its inner edge, along the
// blade towards the hand, is cream; its outer edge, at the tip, is gold.
// Low draws every other piece; Off none (marks.json, quality).

// trailPoint is where the blade was when a piece of the trail was laid.
type trailPoint struct {
	inner, outer [3]float64
	age          float64
}

// Trail is the trail of one body's blade. The zero value is no trail.
type Trail struct {
	points []trailPoint
	laid   int // points offered while laying, kept or not
	// Friend says the blade is another keeper's: its trail is fainter
	// (beats.json, friend).
	Friend bool
}

// TrailLays reports whether a swing lays its trail since seconds after
// it started.
func TrailLays(since float64) bool {
	t := tunedMarks.Trail
	return since >= t.FromMS/1000 && since <= t.ToMS/1000
}

// Follow moves the trail on by dt seconds, and when laying adds where
// the blade is now: low is its low end, tip its tip, in the world.
func (t *Trail) Follow(dt float64, laying bool, low, tip [3]float64) {
	life := tunedMarks.Trail.SegmentMS / 1000
	keep := t.points[:0]
	for _, p := range t.points {
		if p.age += math.Max(0, dt); p.age < life {
			keep = append(keep, p)
		}
	}
	t.points = keep
	if !laying {
		t.laid = 0
		return
	}
	share := marksCaps().TrailShare
	n := t.laid
	t.laid++
	if share <= 0 {
		return
	}
	// Keep every k-th point: half the pieces at a share of 0.5.
	if every := int(math.Round(1 / share)); every > 1 && n%every != 0 {
		return
	}
	tr := tunedMarks.Trail
	d := [3]float64{low[0] - tip[0], low[1] - tip[1], low[2] - tip[2]}
	l := math.Sqrt(d[0]*d[0] + d[1]*d[1] + d[2]*d[2])
	if l < 1e-9 {
		return
	}
	w := math.Min(tr.TipWidthBlocks, tr.BladeShare*l) / l
	inner := [3]float64{tip[0] + d[0]*w, tip[1] + d[1]*w, tip[2] + d[2]*w}
	t.points = append(t.points, trailPoint{inner: inner, outer: tip})
}

// Pieces gives how many points the trail has now.
func (t Trail) Pieces() int { return len(t.points) }

// Clone gives a copy of the trail that shares nothing with it.
func (t *Trail) Clone() Trail {
	return Trail{points: append([]trailPoint(nil), t.points...), laid: t.laid, Friend: t.Friend}
}

// Clear takes the trail away.
func (t *Trail) Clear() { t.points, t.laid = t.points[:0], 0 }

// Draw draws the trail, seen from both sides. It writes no depth, as the
// other things a player's hit makes (spec section 4).
func (t *Trail) Draw() {
	if len(t.points) < 2 {
		return
	}
	tr := tunedMarks.Trail
	life := tr.SegmentMS / 1000
	if t.Friend {
		tr.InnerOpacity *= tunedBeats.Friend.AlphaShare
		tr.OuterOpacity *= tunedBeats.Friend.AlphaShare
	}
	in, _ := HexColour(tr.InnerColour)
	out, _ := HexColour(tr.OuterColour)
	rl.DrawRenderBatchActive()
	rl.DisableDepthMask()
	rl.DisableBackfaceCulling()
	beginSeeThrough()
	defer rl.EndBlendMode()
	rl.SetTexture(rl.GetTextureIdDefault()) // plain colour, whatever was drawn before
	rl.Begin(rl.Quads)
	for i := 0; i+1 < len(t.points); i++ {
		a, b := &t.points[i], &t.points[i+1]
		fa, fb := 1-a.age/life, 1-b.age/life
		vertex := func(p [3]float64, c rl.Color, opacity, fade float64) {
			rl.Color4ub(c.R, c.G, c.B, uint8(math.Round(255*math.Max(0, opacity*fade))))
			rl.Vertex3f(float32(p[0]), float32(p[1]), float32(p[2]))
		}
		vertex(a.inner, in, tr.InnerOpacity, fa)
		vertex(a.outer, out, tr.OuterOpacity, fa)
		vertex(b.outer, out, tr.OuterOpacity, fb)
		vertex(b.inner, in, tr.InnerOpacity, fb)
	}
	rl.End()
	rl.SetTexture(0)
	rl.DrawRenderBatchActive()
	rl.EnableBackfaceCulling()
	rl.EnableDepthMask()
}
