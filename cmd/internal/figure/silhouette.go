package figure

import (
	"image"
	"image/color"
	"math"

	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/rig"
)

// Silhouettes (#478): a character and what it holds as one black shape,
// worked out without the graphics card or a window. A skill must be clear
// from its black shape alone (docs/storyboards/BRIEF.md, rule 2).

// silhouetteTop and silhouetteWide are the blocks a silhouette shows: from
// a little under the ground up, and to each side of the body's middle.
const (
	silhouetteLow  = -0.3
	silhouetteTop  = 4.7
	silhouetteWide = 2.5
)

// Silhouette draws a figure in black on a square of size points a side.
// angle is where the eye stands, in degrees round the figure: 0 in front,
// 90 on its right. The view is square on, with no perspective.
func Silhouette(f *Figure, size int, angle float64) *image.Gray {
	out := image.NewGray(image.Rect(0, 0, size, size))
	for i := range out.Pix {
		out.Pix[i] = 255
	}
	sin, cos := math.Sincos(angle*math.Pi/180 + float64(f.Yaw))
	k := float64(size) / (silhouetteTop - silhouetteLow)
	draw := func(g *grid, at rig.Mat) {
		if g == nil {
			return
		}
		pos, _, _ := g.faces()
		for i := 0; i+9 <= len(pos); i += 9 {
			var t [3][2]float64
			for c := range t {
				p := at.Apply([3]float64{float64(pos[i+3*c]), float64(pos[i+3*c+1]), float64(pos[i+3*c+2])})
				// The eye looks along (-cos, 0, -sin): its right is (sin, 0, -cos).
				x, z := p[0]-float64(f.X), p[2]-float64(f.Z)
				t[c] = [2]float64{(x*sin - z*cos + silhouetteWide) * k, float64(size) - (p[1]-float64(f.Y)-silhouetteLow)*k}
			}
			fillTriangle(out, t)
		}
	}
	placed := f.place()
	for bone, g := range f.Model.sculpt.parts() {
		draw(g, placed[bone])
	}
	for _, l := range f.Model.sculpt.over {
		draw(l.g, placed[l.bone])
	}
	for slot, it := range [slotCount]*Item{MainHand: f.hanging(placed), OffHand: f.off(placed)} {
		if it == nil {
			continue
		}
		at := placed[Slot(slot).bone()].Then(it.at)
		if it.loose != nil {
			at = *it.loose
		}
		draw(it.shape, at)
		for _, p := range it.placedPieces(at) {
			draw(p.g, p.at)
		}
		if it.bow != nil {
			var buf [bowPieces]bowPiece
			for _, p := range it.bow.pieces(&buf) {
				draw(it.bow.grids[p.shape], at.Then(p.at))
			}
		}
	}
	return out
}

// fillTriangle blackens the points whose middle is in a triangle.
func fillTriangle(m *image.Gray, t [3][2]float64) {
	lo, hi := t[0], t[0]
	for _, p := range t[1:] {
		for a := range 2 {
			lo[a], hi[a] = math.Min(lo[a], p[a]), math.Max(hi[a], p[a])
		}
	}
	area := (t[1][0]-t[0][0])*(t[2][1]-t[0][1]) - (t[1][1]-t[0][1])*(t[2][0]-t[0][0])
	if math.Abs(area) < 1e-9 {
		return
	}
	b := m.Bounds()
	for y := max(0, int(lo[1])); y <= min(b.Max.Y-1, int(hi[1])); y++ {
		for x := max(0, int(lo[0])); x <= min(b.Max.X-1, int(hi[0])); x++ {
			px, py, in := float64(x)+0.5, float64(y)+0.5, true
			for i := range 3 {
				a, c := t[i], t[(i+1)%3]
				if ((c[0]-a[0])*(py-a[1])-(c[1]-a[1])*(px-a[0]))*math.Copysign(1, area) < 0 {
					in = false
					break
				}
			}
			if in {
				m.SetGray(x, y, color.Gray{})
			}
		}
	}
}

// SilhouetteAt is the silhouette of a character playing a movement's
// action, some seconds after it starts.
func SilhouetteAt(m *Model, main, off *Item, motion pose.Motion, at float64, size int, angle float64) *image.Gray {
	a := pose.Animator{Body: m.Body}
	a.Settle(motion)
	for range 60 { // the lantern hangs still first
		a.Advance(motion.Then, pose.StrikeFrame)
	}
	if motion.Act != nil {
		a.Start(motion.Act)
	}
	for t := 0.0; t < at-1e-9; {
		dt := math.Min(pose.StrikeFrame, at-t)
		a.Advance(motion.Then, dt)
		t += dt
	}
	return Silhouette(&Figure{Model: m, Pose: a.Pose(), Main: main, Off: off}, size, angle)
}
