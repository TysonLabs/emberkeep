package main

import (
	"math"

	"github.com/TysonLabs/emberkeep/cmd/internal/figure"
	"github.com/TysonLabs/emberkeep/internal/creature"
)

// A creature's preview is framed by what the creature fills, not by the
// size in its file: a lunge travels, a hop rises, and a boss's necks and
// tail reach past its body. The camera stands still for the whole of a
// movement, so the space is worked out over every frame of it first.

// boneBox is the space a bone's part fills, from the bone's joint, in
// blocks: +X forwards, +Y up and +Z to the right.
type boneBox struct {
	bone   string
	lo, hi [3]float64
}

// boxesOf gives the box of each part a creature shows, as the figure
// package lays the part's voxels on its bone.
func boxesOf(k *creature.Kind) []boneBox {
	var out []boneBox
	for i, b := range k.Bones {
		f := k.Parts[b.Part]
		if b.Part == "" || b.Hidden || f == nil {
			continue
		}
		box := boneBox{bone: k.Rig.Bones[i].Name}
		for a := range 3 {
			box.lo[a], box.hi[a] = math.Inf(1), math.Inf(-1)
		}
		for _, m := range f.Models {
			for _, v := range m.Voxels {
				// The editor's front is at -Y and its right at -X; a
				// voxel fills one step on from its corner.
				lo := [3]float64{
					b.Joint[1] - float64(v.Y) - 1,
					float64(v.Z) - b.Joint[2],
					b.Joint[0] - float64(v.X) - 1,
				}
				if b.Mirror {
					lo[2] = -lo[2] - 1
				}
				for a := range 3 {
					box.lo[a] = math.Min(box.lo[a], lo[a]/float64(k.VoxelsPerBlock))
					box.hi[a] = math.Max(box.hi[a], (lo[a]+1)/float64(k.VoxelsPerBlock))
				}
			}
		}
		if box.lo[0] <= box.hi[0] {
			out = append(out, box)
		}
	}
	return out
}

// filled adds the corners of every part of a figure, where it stands, to
// a list of points.
func filled(who *figure.Figure, boxes []boneBox, points [][3]float64) [][3]float64 {
	for _, b := range boxes {
		at, ok := who.Bone(b.bone)
		if !ok {
			continue
		}
		for i := range 8 {
			p := b.lo
			for a := range 3 {
				if i>>a&1 == 1 {
					p[a] = b.hi[a]
				}
			}
			points = append(points, at.Apply(p))
		}
	}
	return points
}

// sight is a camera that stands still: what it looks at, the way to it,
// and how far off it is.
type sight struct {
	at, way [3]float64
	dist    float64
}

// eye is where the camera stands and what it looks at.
func (s sight) eye() (from, at [3]float32) {
	for a := range 3 {
		at[a] = float32(s.at[a])
		from[a] = float32(s.at[a] + s.way[a]*s.dist)
	}
	return from, at
}

// fitRoom is the space left round a creature in its picture.
const fitRoom = 1.08

// fit gives the camera at an angle round the creature and a rise, as
// focus.eyeFor takes them, that just holds every point in a picture aspect
// times as wide as it is high.
func fit(points [][3]float64, angle, rise, aspect float64) sight {
	a, up := angle*math.Pi/180, math.Atan(rise)
	way := [3]float64{math.Cos(up) * math.Cos(a), math.Sin(up), math.Cos(up) * math.Sin(a)}
	// The picture's own axes: to its right, and up.
	right := [3]float64{math.Sin(a), 0, -math.Cos(a)}
	above := [3]float64{-math.Sin(up) * math.Cos(a), math.Cos(up), -math.Sin(up) * math.Sin(a)}
	axes := [3][3]float64{right, above, way}
	lo, hi := [3]float64{}, [3]float64{}
	for i, p := range points {
		for j, x := range axes {
			d := p[0]*x[0] + p[1]*x[1] + p[2]*x[2]
			if i == 0 || d < lo[j] {
				lo[j] = d
			}
			if i == 0 || d > hi[j] {
				hi[j] = d
			}
		}
	}
	s := sight{way: way}
	var mid [3]float64
	for j, x := range axes {
		mid[j] = (lo[j] + hi[j]) / 2
		for a := range 3 {
			s.at[a] += x[a] * mid[j]
		}
	}
	tall := math.Tan(fieldOfView / 2 * math.Pi / 180)
	share := [2]float64{tall * aspect, tall}
	for _, p := range points {
		near := p[0]*way[0] + p[1]*way[1] + p[2]*way[2] - mid[2]
		for j := range 2 {
			off := math.Abs(p[0]*axes[j][0] + p[1]*axes[j][1] + p[2]*axes[j][2] - mid[j])
			s.dist = math.Max(s.dist, near+off*fitRoom/share[j])
		}
	}
	return s
}

// fitViews gives the camera of each cell of a sheet of one creature: each
// in the middle of what it sees, and all as far off, so that the creature
// is as large in every view. A camera of -cam gives the rise, and its
// distance when it has one.
func fitViews(model *figure.Model, cells []cell, cam *camera, aspect float64) []sight {
	boxes := boxesOf(model.Kind)
	rise := homeCamera.rise
	if cam != nil {
		rise = cam.rise
	}
	out := make([]sight, len(cells))
	far := 0.0
	for i, c := range cells {
		b := c.beast
		who := &figure.Figure{Model: model, Stance: b.stance, Lift: b.lift, X: float32(b.shift), Squash: float32(b.squash)}
		out[i] = fit(filled(who, boxes, nil), c.angle, rise, aspect)
		far = math.Max(far, out[i].dist)
	}
	if cam != nil && cam.dist > 0 {
		far = cam.dist
	}
	for i := range out {
		out[i].dist = far
	}
	return out
}
