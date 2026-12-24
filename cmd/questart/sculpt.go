package main

import "math"

type vec [3]int

// sculpt is a prop being made: its filled voxels, at any place, x east,
// y up and z south (its front). Its size is worked out at the end, so a
// prop is drawn round whatever middle suits it.
type sculpt struct {
	vox map[vec]col
	// painting has the shapes colour only what is filled already.
	painting bool
}

func newSculpt() *sculpt { return &sculpt{vox: map[vec]col{}} }

func (s *sculpt) set(x, y, z int, c col) {
	p := vec{x, y, z}
	if s.painting && s.vox[p] == none {
		return
	}
	if c == none {
		delete(s.vox, p)
		return
	}
	s.vox[p] = c
}

// paint runs draw with every shape in it only colouring what is there.
func (s *sculpt) paint(draw func()) {
	was := s.painting
	s.painting = true
	draw()
	s.painting = was
}

// box fills from the first corner to the second, which is not in it.
func (s *sculpt) box(x0, y0, z0, x1, y1, z1 int, c col) {
	for y := y0; y < y1; y++ {
		for z := z0; z < z1; z++ {
			for x := x0; x < x1; x++ {
				s.set(x, y, z, c)
			}
		}
	}
}

// slab is a box with its upright edges cut by one voxel, or more.
func (s *sculpt) slab(x0, y0, z0, x1, y1, z1, cut int, c col) {
	for z := z0; z < z1; z++ {
		for x := x0; x < x1; x++ {
			if min(x-x0, x1-1-x)+min(z-z0, z1-1-z) < cut {
				continue
			}
			s.box(x, y0, z, x+1, y1, z+1, c)
		}
	}
}

// fill fills the voxels whose middle is inside, within the box given.
func (s *sculpt) fill(x0, y0, z0, x1, y1, z1 float64, c col, inside func(x, y, z float64) bool) {
	for y := int(math.Floor(y0)); y < int(math.Ceil(y1)); y++ {
		for z := int(math.Floor(z0)); z < int(math.Ceil(z1)); z++ {
			for x := int(math.Floor(x0)); x < int(math.Ceil(x1)); x++ {
				if inside(float64(x)+0.5, float64(y)+0.5, float64(z)+0.5) {
					s.set(x, y, z, c)
				}
			}
		}
	}
}

func (s *sculpt) ball(cx, cy, cz, rx, ry, rz float64, c col) {
	s.fill(cx-rx, cy-ry, cz-rz, cx+rx, cy+ry, cz+rz, c, func(x, y, z float64) bool {
		dx, dy, dz := (x-cx)/rx, (y-cy)/ry, (z-cz)/rz
		return dx*dx+dy*dy+dz*dz <= 1
	})
}

// pebble is a ball with flatter sides.
func (s *sculpt) pebble(cx, cy, cz, rx, ry, rz float64, c col) {
	s.fill(cx-rx, cy-ry, cz-rz, cx+rx, cy+ry, cz+rz, c, func(x, y, z float64) bool {
		dx, dy, dz := (x-cx)/rx, (y-cy)/ry, (z-cz)/rz
		return dx*dx*dx*dx+dy*dy*dy*dy+dz*dz*dz*dz <= 1
	})
}

// post is an upright round shape from y0 to y1, r0 wide at its foot and r1
// at its head.
func (s *sculpt) post(cx, cz, y0, y1, r0, r1 float64, c col) {
	r := math.Max(r0, r1)
	s.fill(cx-r, y0, cz-r, cx+r, y1, cz+r, c, func(x, y, z float64) bool {
		return y >= y0 && y <= y1 && math.Hypot(x-cx, z-cz) <= r0+(r1-r0)*(y-y0)/(y1-y0)
	})
}

// wheel is a round shape along z, from z0 to z1.
func (s *sculpt) wheel(cx, cy, z0, z1, r float64, c col) {
	s.fill(cx-r, cy-r, z0, cx+r, cy+r, z1, c, func(x, y, z float64) bool {
		return z >= z0 && z <= z1 && math.Hypot(x-cx, y-cy) <= r
	})
}

// rod is a stick r round from one point to another.
func (s *sculpt) rod(x0, y0, z0, x1, y1, z1, r float64, c col) {
	dx, dy, dz := x1-x0, y1-y0, z1-z0
	l := dx*dx + dy*dy + dz*dz
	s.fill(math.Min(x0, x1)-r, math.Min(y0, y1)-r, math.Min(z0, z1)-r,
		math.Max(x0, x1)+r, math.Max(y0, y1)+r, math.Max(z0, z1)+r, c, func(x, y, z float64) bool {
			t := 0.0
			if l > 0 {
				t = math.Max(0, math.Min(1, ((x-x0)*dx+(y-y0)*dy+(z-z0)*dz)/l))
			}
			ex, ey, ez := x0+t*dx-x, y0+t*dy-y, z0+t*dz-z
			return ex*ex+ey*ey+ez*ez <= r*r
		})
}

// ring is a hoop round the middle, in the plane that faces south, r round
// and t thick, from z0 to z1.
func (s *sculpt) ring(cx, cy, z0, z1, r, t float64, c col) {
	s.fill(cx-r, cy-r, z0, cx+r, cy+r, z1, c, func(x, y, _ float64) bool {
		d := math.Hypot(x-cx, y-cy)
		return d <= r && d > r-t
	})
}

// front puts a picture on the plane z, its lower left corner at (x, y),
// each dot k voxels wide.
func (s *sculpt) front(x, y, z, k int, pic []string) {
	for r, row := range pic {
		for i := 0; i < len(row); i++ {
			if c := letters[row[i]]; c != none {
				x0, y0 := x+i*k, y+(len(pic)-1-r)*k
				s.box(x0, y0, z, x0+k, y0+k, z+1, c)
			}
		}
	}
}

// east puts a picture on the plane x, seen from the east, its lower left
// corner (as seen) at (z, y).
func (s *sculpt) east(x, y, z, k int, pic []string) {
	for r, row := range pic {
		for i := 0; i < len(row); i++ {
			if c := letters[row[i]]; c != none {
				z1, y0 := z-i*k, y+(len(pic)-1-r)*k
				s.box(x, y0, z1-k, x+1, y0+k, z1, c)
			}
		}
	}
}

// lie puts a picture flat at height y, its north-west corner at (x, z).
func (s *sculpt) lie(x, y, z, k int, pic []string) {
	for r, row := range pic {
		for i := 0; i < len(row); i++ {
			if c := letters[row[i]]; c != none {
				s.box(x+i*k, y, z+r*k, x+(i+1)*k, y+1, z+(r+1)*k, c)
			}
		}
	}
}

// put adds another sculpt, moved.
func (s *sculpt) put(o *sculpt, x, y, z int) {
	for p, c := range o.vox {
		s.set(p[0]+x, p[1]+y, p[2]+z, c)
	}
}

// moved gives the sculpt with every voxel moved by at.
func (s *sculpt) moved(at func(p vec) vec) *sculpt {
	o := newSculpt()
	for p, c := range s.vox {
		o.vox[at(p)] = c
	}
	return o
}

// quarter turns the sculpt a quarter about the upright: its front looks west.
func (s *sculpt) quarter() *sculpt {
	return s.moved(func(p vec) vec { return vec{-p[2], p[1], p[0]} })
}

// tipped lays the sculpt on its back: its front looks up.
func (s *sculpt) tipped() *sculpt {
	return s.moved(func(p vec) vec { return vec{p[0], p[2], -p[1]} })
}

// bounds gives the box round the filled voxels, hi not in it.
func (s *sculpt) bounds() (lo, hi vec) {
	first := true
	for p := range s.vox {
		for a := range p {
			if first || p[a] < lo[a] {
				lo[a] = p[a]
			}
			if first || p[a]+1 > hi[a] {
				hi[a] = p[a] + 1
			}
		}
		first = false
	}
	return lo, hi
}
