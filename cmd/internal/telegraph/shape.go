package telegraph

import (
	"math"

	"github.com/TysonLabs/emberkeep/internal/footing"
)

// Form is the kind of shape a telegraph has.
type Form int

const (
	Circle Form = iota // a circle round a point
	Rect               // a rectangle from the creature's middle, along its attack
	// The Spring dungeons' (#325).
	Sector // a fan from a point along Facing, Arc wide; at most a half turn
	Ring   // a ring round a point, from Inner out to Radius, safe in its middle
)

// Shape is where on the ground an attack lands. Sizes are in blocks. It is
// fixed once shown: a rectangle locks its aim at the start of the wind-up.
type Shape struct {
	Form Form
	// At is the circle's middle, or the near end of the rectangle: the
	// middle of the creature's body. At[1] is the height of the ground.
	// The shape lies on the ground round it (Telegraph.On), or flat at
	// that height.
	At     [3]float32
	Radius float32 // of a circle, a fan, or a ring's outside
	Length float32 // of a rectangle, from At along Facing
	Width  float32 // of a rectangle, its whole width
	// Facing is the way a rectangle or a fan points, in radians, on the
	// ground: 0 is +X, and a quarter turn is +Z.
	Facing float32
	Arc    float32 // a fan's whole width, in radians
	Inner  float32 // a ring's safe middle's radius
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
	// Stripes across the wash, the enemy's mark (skill-shot rule 5): a
	// band StripeWidth wide every StripeEvery, slanting across the
	// ground, the same for every shape so that overlaps line up.
	StripeEvery = 0.60
	StripeWidth = 0.20
	// ringPiece is the most a ring's piece turns: a ring is drawn as
	// pieces, each a convex quad.
	ringPiece = 0.12
)

// pt is a point on the ground: x and z.
type pt = footing.Point

// outline gives the border of the shape, its corners in turn,
// anticlockwise seen with +X to the right and +Z up. A circle is a
// polygon with pieces short enough to look smooth.
// A ring's outline is its outside circle.
func (s *Shape) outline() []pt {
	switch s.Form {
	case Circle, Ring:
		return s.circle(float64(s.Radius))
	case Sector:
		return s.fan(float64(s.Radius))
	default:
		return s.rect(0, float64(s.Length))
	}
}

// circle gives a circle round the shape's middle as an outline.
func (s *Shape) circle(r float64) []pt {
	c := pt{float64(s.At[0]), float64(s.At[2])}
	n := max(24, int(math.Ceil(2*math.Pi*r/segment)))
	out := make([]pt, n)
	for i := range out {
		a := 2 * math.Pi * float64(i) / float64(n)
		out[i] = pt{c[0] + r*math.Cos(a), c[1] + r*math.Sin(a)}
	}
	return out
}

// fan gives a fan of radius r from the shape's point as an outline: the
// point, then its arc anticlockwise.
func (s *Shape) fan(r float64) []pt {
	c := pt{float64(s.At[0]), float64(s.At[2])}
	arc := float64(s.Arc)
	n := max(4, int(math.Ceil(arc*float64(s.Radius)/segment)))
	out := []pt{c}
	for i := 0; i <= n; i++ {
		a := float64(s.Facing) - arc/2 + arc*float64(i)/float64(n)
		out = append(out, pt{c[0] + r*math.Cos(a), c[1] + r*math.Sin(a)})
	}
	return out
}

// annulus gives the ground between two circles round the shape's middle
// as convex pieces.
func (s *Shape) annulus(lo, hi float64) [][]pt {
	c := pt{float64(s.At[0]), float64(s.At[2])}
	lo = math.Max(lo, 0)
	n := max(24, int(math.Ceil(2*math.Pi/ringPiece)))
	var out [][]pt
	for i := 0; i < n; i++ {
		a0, a1 := 2*math.Pi*float64(i)/float64(n), 2*math.Pi*float64(i+1)/float64(n)
		at := func(r, a float64) pt { return pt{c[0] + r*math.Cos(a), c[1] + r*math.Sin(a)} }
		out = append(out, []pt{at(lo, a0), at(hi, a0), at(hi, a1), at(lo, a1)})
	}
	return out
}

// pieces gives the shape grown out by grow blocks as convex pieces, to be
// drawn as fans: the shape itself, or a ring's pieces, grown both ways.
func (s *Shape) pieces(grow float64) [][]pt {
	if s.Form == Ring {
		return s.annulus(float64(s.Inner)-grow, float64(s.Radius)+grow)
	}
	o := s.outline()
	if grow != 0 {
		o = offset(o, grow)
	}
	return [][]pt{o}
}

// loop is one edge of a shape, as an anticlockwise outline: out is 1 for
// an outside edge and -1 for the edge of a hole (a ring's middle), the
// way to move it to be outside the shape.
type loop struct {
	o   []pt
	out float64
}

// loops gives the shape's edges.
func (s *Shape) loops() []loop {
	if s.Form == Ring {
		return []loop{{s.circle(float64(s.Radius)), 1}, {s.circle(float64(s.Inner)), -1}}
	}
	return []loop{{s.outline(), 1}}
}

// moved gives an edge moved out of the shape by d blocks, into it by a d
// below zero.
func (l loop) moved(d float64) []pt { return offset(l.o, l.out*d) }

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
// from 0 to 1, as convex pieces: a circle from its middle outward, a fan
// from its point outward, a ring from its inside edge outward, and a
// rectangle from the creature's end to the far end, at full width.
func (s *Shape) fill(share float64) [][]pt {
	share = clamp(share, 0, 1)
	switch s.Form {
	case Rect:
		return [][]pt{s.rect(0, share*float64(s.Length))}
	case Ring:
		in := float64(s.Inner)
		return s.annulus(in, in+share*(float64(s.Radius)-in))
	}
	return [][]pt{s.scaled(share)}
}

// scaled gives a circle's or a fan's outline shrunk to a share of it
// about its middle.
func (s *Shape) scaled(share float64) []pt {
	c := pt{float64(s.At[0]), float64(s.At[2])}
	o := s.outline()
	for i, p := range o {
		o[i] = pt{c[0] + (p[0]-c[0])*share, c[1] + (p[1]-c[1])*share}
	}
	return o
}

// lead gives the pale leading edge of a circle's, a fan's or a ring's
// fill at a share: a band LeadWidth wide on the front of the fill, kept
// inside the shape. A rectangle has none, and neither has a full fill.
// A circle's and a fan's are two outlines to band; a ring's are pieces.
func (s *Shape) lead(share float64) (inner, outer []pt, pieces [][]pt, ok bool) {
	if s.Form == Rect || !(share > 0 && share < 1) {
		return nil, nil, nil, false
	}
	r := float64(s.Radius)
	in := 0.0
	if s.Form == Ring {
		in = float64(s.Inner)
	}
	front := in + share*(r-in)
	lo := math.Max(in, front-LeadWidth/2)
	hi := math.Min(r, front+LeadWidth/2)
	if hi <= lo || r <= 0 {
		return nil, nil, nil, false
	}
	if s.Form == Ring {
		return nil, nil, s.annulus(lo, hi), true
	}
	return s.scaled(lo / r), s.scaled(hi / r), nil, true
}

// striped says whether a point on the ground is on one of the wash's
// stripes.
func striped(p pt) bool {
	u := (p[0] + p[1]) / math.Sqrt2
	return u-StripeEvery*math.Floor(u/StripeEvery) < StripeWidth
}

// stripes gives the wash's stripes inside a convex outline, as convex
// pieces: each stripe cut to the outline.
func stripes(o []pt) [][]pt {
	if len(o) < 3 {
		return nil
	}
	lo, hi := math.Inf(1), math.Inf(-1)
	for _, p := range o {
		u := (p[0] + p[1]) / math.Sqrt2
		lo, hi = math.Min(lo, u), math.Max(hi, u)
	}
	var out [][]pt
	for k := math.Floor(lo / StripeEvery); k*StripeEvery <= hi; k++ {
		a := k * StripeEvery
		piece := cut(o, func(p pt) float64 { return (p[0]+p[1])/math.Sqrt2 - a })
		piece = cut(piece, func(p pt) float64 { return a + StripeWidth - (p[0]+p[1])/math.Sqrt2 })
		if len(piece) >= 3 {
			out = append(out, piece)
		}
	}
	return out
}

// cut keeps the part of a convex outline where keep is at least 0: a
// straight cut, as keep is a straight line's side.
func cut(o []pt, keep func(pt) float64) []pt {
	var out []pt
	for i := range o {
		a, b := o[i], o[(i+1)%len(o)]
		ka, kb := keep(a), keep(b)
		if ka >= 0 {
			out = append(out, a)
		}
		if (ka >= 0) != (kb >= 0) {
			t := ka / (ka - kb)
			out = append(out, pt{a[0] + (b[0]-a[0])*t, a[1] + (b[1]-a[1])*t})
		}
	}
	return out
}

// spike is one inward spike: its base on the edge, and the way into the
// shape, of length one.
type spike struct {
	base, in pt
}

// spikes gives the inward spikes: evenly round a circle; along a fan's
// arc and both its sides; round both edges of a ring, into it; and on
// both long sides and the far end of a rectangle, never on the
// creature's end.
func (s *Shape) spikes() []spike {
	var out []spike
	round := func(r, from, arc, in float64, least int) {
		n := max(least, int(math.Round(arc*r/SpikeEvery)))
		for i := 0; i < n; i++ {
			a := from + arc*(float64(i)+0.5)/float64(n)
			d := pt{math.Cos(a), math.Sin(a)}
			out = append(out, spike{base: pt{float64(s.At[0]) + r*d[0], float64(s.At[2]) + r*d[1]}, in: pt{-d[0] * in, -d[1] * in}})
		}
	}
	switch s.Form {
	case Circle:
		round(float64(s.Radius), 0, 2*math.Pi, 1, 8)
	case Ring:
		round(float64(s.Radius), 0, 2*math.Pi, 1, 8)
		round(float64(s.Inner), 0, 2*math.Pi, -1, 6)
	case Sector:
		r, arc, f := float64(s.Radius), float64(s.Arc), float64(s.Facing)
		round(r, f-arc/2, arc, 1, 2)
		c := pt{float64(s.At[0]), float64(s.At[2])}
		n := max(2, int(math.Round(r/SpikeEvery)))
		for _, side := range []float64{-1, 1} {
			a := f + side*arc/2
			d := pt{math.Cos(a), math.Sin(a)}
			in := pt{d[1] * side, -d[0] * side} // a quarter turn back into the fan
			for i := 0; i < n; i++ {
				u := r * (float64(i) + 0.5) / float64(n)
				out = append(out, spike{base: pt{c[0] + d[0]*u, c[1] + d[1]*u}, in: in})
			}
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

// Bounds gives the corners of the ground the shape and its edge need, x
// and z.
func (s *Shape) Bounds() (lo, hi [2]float64) {
	const more = EmberOut + PaleFlash + DarkWidth
	at := pt{float64(s.At[0]), float64(s.At[2])}
	if s.Form != Rect {
		r := float64(s.Radius) + 2*more
		return pt{at[0] - r, at[1] - r}, pt{at[0] + r, at[1] + r}
	}
	lo, hi = at, at
	for _, p := range s.rect(0, float64(s.Length)) {
		lo = pt{math.Min(lo[0], p[0]-2*more), math.Min(lo[1], p[1]-2*more)}
		hi = pt{math.Max(hi[0], p[0]+2*more), math.Max(hi[1], p[1]+2*more)}
	}
	return lo, hi
}
