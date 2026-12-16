package telegraph

import (
	"math"
)

// Form is the kind of shape a telegraph has.
type Form int

const (
	Circle Form = iota // a circle round a point
	Rect               // a rectangle from the creature's middle, along its attack
)

// Shape is where on the ground an attack lands. Sizes are in blocks. It is
// fixed once shown: a rectangle locks its aim at the start of the wind-up.
type Shape struct {
	Form Form
	// At is the circle's middle, or the near end of the rectangle: the
	// middle of the creature's body. At[1] is the height of the ground.
	// The shape is drawn flat at that height.
	At     [3]float32
	Radius float32 // of a circle
	Length float32 // of a rectangle, from At along Facing
	Width  float32 // of a rectangle, its whole width
	// Facing is the way a rectangle points, in radians, on the ground:
	// 0 is +X, and a quarter turn is +Z.
	Facing float32
}

// The edge and the marks on it, in blocks, from the design (issue #163).
// Each band is measured from the true edge of the shape: below zero is
// inside it.
const (
	EmberIn     = 0.03 // the ember line, inside the edge
	EmberOut    = 0.05 // and outside it
	PaleWidth   = 0.05 // the pale line, outside the ember line
	PaleFlash   = 0.10 // the pale line in the flash
	DarkWidth   = 0.06 // the dark line, outermost
	SpikeLength = 0.30 // an inward spike, from the edge to its tip
	SpikeBase   = 0.26 // its base, along the edge
	SpikeEvery  = 0.75 // one spike every this far round the edge
	LeadWidth   = 0.07 // the pale leading edge of a circle's fill
	segment     = 0.10 // the longest straight piece of a circle's edge
)

// pt is a point on the ground: x and z.
type pt [2]float64

// outline gives the border of the shape, its corners in turn,
// anticlockwise seen with +X to the right and +Z up. A circle is a
// polygon with pieces short enough to look smooth.
func (s *Shape) outline() []pt {
	c := pt{float64(s.At[0]), float64(s.At[2])}
	switch s.Form {
	case Circle:
		r := float64(s.Radius)
		n := max(24, int(math.Ceil(2*math.Pi*r/segment)))
		out := make([]pt, n)
		for i := range out {
			a := 2 * math.Pi * float64(i) / float64(n)
			out[i] = pt{c[0] + r*math.Cos(a), c[1] + r*math.Sin(a)}
		}
		return out
	default:
		return s.rect(0, float64(s.Length))
	}
}

// rect gives the part of a rectangle from from to to along its length, at
// its full width, as an outline.
func (s *Shape) rect(from, to float64) []pt {
	w := float64(s.Width) / 2
	return []pt{s.local(from, -w), s.local(to, -w), s.local(to, w), s.local(from, w)}
}

// local turns a place along a rectangle (u along it, v across it) into a
// point on the ground.
func (s *Shape) local(u, v float64) pt {
	cs, sn := math.Cos(float64(s.Facing)), math.Sin(float64(s.Facing))
	return pt{float64(s.At[0]) + u*cs - v*sn, float64(s.At[2]) + u*sn + v*cs}
}

// fill gives the part of the shape the growing fill covers at a share
// from 0 to 1: a circle from its middle outward, a rectangle from the
// creature's end to the far end, at full width.
func (s *Shape) fill(share float64) []pt {
	share = clamp(share, 0, 1)
	if s.Form == Rect {
		return s.rect(0, share*float64(s.Length))
	}
	c := pt{float64(s.At[0]), float64(s.At[2])}
	o := s.outline()
	for i, p := range o {
		o[i] = pt{c[0] + (p[0]-c[0])*share, c[1] + (p[1]-c[1])*share}
	}
	return o
}

// lead gives the pale leading edge of a circle's fill at a share: a ring
// LeadWidth wide on the front of the fill, kept inside the shape. A
// rectangle has none, and neither has a full fill.
func (s *Shape) lead(share float64) (inner, outer []pt, ok bool) {
	if s.Form != Circle || !(share > 0 && share < 1) {
		return nil, nil, false
	}
	r := float64(s.Radius)
	lo := math.Max(0, share*r-LeadWidth/2)
	hi := math.Min(r, share*r+LeadWidth/2)
	if hi <= lo || r <= 0 {
		return nil, nil, false
	}
	return s.fill(lo / r), s.fill(hi / r), true
}

// spike is one inward spike: its base on the edge, and the way into the
// shape, of length one.
type spike struct {
	base, in pt
}

// spikes gives the inward spikes: evenly round a circle, and on both long
// sides and the far end of a rectangle, never on the creature's end.
func (s *Shape) spikes() []spike {
	var out []spike
	switch s.Form {
	case Circle:
		r := float64(s.Radius)
		n := max(8, int(math.Round(2*math.Pi*r/SpikeEvery)))
		for i := 0; i < n; i++ {
			a := 2 * math.Pi * (float64(i) + 0.5) / float64(n)
			d := pt{math.Cos(a), math.Sin(a)}
			out = append(out, spike{base: pt{float64(s.At[0]) + r*d[0], float64(s.At[2]) + r*d[1]}, in: pt{-d[0], -d[1]}})
		}
	default:
		l, w := float64(s.Length), float64(s.Width)/2
		cs, sn := math.Cos(float64(s.Facing)), math.Sin(float64(s.Facing))
		dir := func(u, v float64) pt { return pt{u*cs - v*sn, u*sn + v*cs} }
		n := max(2, int(math.Round(l/SpikeEvery)))
		for i := 0; i < n; i++ {
			u := l * (float64(i) + 0.5) / float64(n)
			out = append(out, spike{base: s.local(u, w), in: dir(0, -1)}, spike{base: s.local(u, -w), in: dir(0, 1)})
		}
		m := max(1, int(math.Round(2*w/SpikeEvery)))
		for i := 0; i < m; i++ {
			v := -w + 2*w*(float64(i)+0.5)/float64(m)
			out = append(out, spike{base: s.local(l, v), in: dir(-1, 0)})
		}
	}
	return out
}

// corners gives a spike as a triangle: the two ends of its base and its
// tip.
func (k spike) corners() [3]pt {
	h := SpikeBase / 2
	along := pt{-k.in[1], k.in[0]}
	return [3]pt{
		{k.base[0] - along[0]*h, k.base[1] - along[1]*h},
		{k.base[0] + along[0]*h, k.base[1] + along[1]*h},
		{k.base[0] + k.in[0]*SpikeLength, k.base[1] + k.in[1]*SpikeLength},
	}
}

// offset moves an outline out by d (in by a d below zero), keeping its
// corners square: each side moves d along its outward normal. The outline
// must be convex and anticlockwise.
func offset(o []pt, d float64) []pt {
	n := len(o)
	out := make([]pt, n)
	normal := func(a, b pt) pt {
		dx, dz := b[0]-a[0], b[1]-a[1]
		l := math.Hypot(dx, dz)
		if l == 0 {
			return pt{}
		}
		return pt{dz / l, -dx / l}
	}
	for i := range o {
		n1 := normal(o[(i+n-1)%n], o[i])
		n2 := normal(o[i], o[(i+1)%n])
		m := pt{n1[0] + n2[0], n1[1] + n2[1]}
		l := math.Hypot(m[0], m[1])
		if l < 1e-9 {
			out[i] = o[i]
			continue
		}
		m = pt{m[0] / l, m[1] / l}
		k := d / (m[0]*n1[0] + m[1]*n1[1])
		out[i] = pt{o[i][0] + m[0]*k, o[i][1] + m[1]*k}
	}
	return out
}
