package physics

import (
	"math"

	"github.com/TysonLabs/emberkeep/internal/world"
)

// Solid is a short-lived solid thing that is not blocks of the world (#480:
// a raised wall or pillar), as it is this tick. A body goes along its side
// and not through it, stands on its top, steps up onto one no taller than
// a step, and is carried up by one that rises under it. The body meets it
// as a circle of HalfWidth, as the server's creatures do, so it slides
// round a pillar and along a wall that stands at any angle.
type Solid struct {
	At   [3]float64 // the middle of its ground
	Top  float64    // the height of its top now, in the world
	Yaw  float64    // the way a wall's depth runs
	Deep float64    // a wall's depth along Yaw, and its width across it
	Wide float64
	// Radius makes it a pillar, with no Deep and Wide.
	Radius float64
}

const (
	// carryStep is the most a top may be above the feet of a body in the
	// air to carry it: more than one rises in a tick, and far less than a
	// step, so that nobody is pulled up onto a wall they jump at.
	carryStep = 0.5
	// touchGap is how deep a body may be in a solid without touching it.
	touchGap = 1e-6
)

// meets gives how deep a body at a place on the ground is in a solid, over
// touchGap when it is, and the way out along x and z.
func (o *Solid) meets(x, z float64) (deep, outX, outZ float64) {
	dx, dz := x-o.At[0], z-o.At[2]
	if o.Radius > 0 {
		d := math.Hypot(dx, dz)
		if d < 1e-9 {
			return o.Radius + HalfWidth, 1, 0
		}
		return o.Radius + HalfWidth - d, dx / d, dz / d
	}
	sin, cos := math.Sincos(o.Yaw)
	along, across := dx*cos+dz*sin, -dx*sin+dz*cos
	overA, overB := math.Abs(along)-o.Deep/2, math.Abs(across)-o.Wide/2
	var a, b float64 // the way out, along and across
	if overA > 0 || overB > 0 {
		a, b = math.Max(0, overA), math.Max(0, overB)
		d := math.Hypot(a, b)
		deep, a, b = HalfWidth-d, a/d, b/d
	} else if overA >= overB { // its middle is inside: out by the nearer side
		deep, a = HalfWidth-overA, 1
	} else {
		deep, b = HalfWidth-overB, 1
	}
	a, b = math.Copysign(a, along), math.Copysign(b, across)
	return deep, a*cos - b*sin, a*sin + b*cos
}

// under says whether a solid is under or beside a body at a place, as high
// as its own ground or higher and not above its head.
func (o *Solid) under(pos [3]float64) bool {
	deep, _, _ := o.meets(pos[0], pos[2])
	return deep > touchGap && pos[1] >= o.At[1]-stepHeight && pos[1] < o.Top+Height
}

// holds says whether a body at a place stands on one of the solids.
func holds(solids []Solid, pos [3]float64) bool {
	for i := range solids {
		if o := &solids[i]; o.under(pos) && math.Abs(pos[1]-o.Top) <= 2*skin {
			return true
		}
	}
	return false
}

// stands says whether something solid is right below a body's feet: blocks
// or a solid.
func (p *Player) stands(w *world.World, solids []Solid) bool {
	return supported(w, p.Pos) || holds(solids, p.Pos)
}

// fall moves the body up or down by d, onto the first block or solid in
// the way, and reports whether it was stopped.
func (p *Player) fall(w *world.World, solids []Solid, d float64) bool {
	from := p.Pos[1]
	hit := p.slide(w, 1, d)
	if d >= 0 {
		return hit
	}
	for i := range solids {
		if o := &solids[i]; o.Top <= from+2*skin && o.Top > p.Pos[1] && o.under([3]float64{p.Pos[0], from, p.Pos[2]}) {
			p.Pos[1], hit = o.Top, true
		}
	}
	return hit
}

// mount puts the feet on top of a solid they are in, no more than most
// above them, when there is headroom, and says whether it did.
func (p *Player) mount(w *world.World, o *Solid, most float64) bool {
	up := o.Top - p.Pos[1]
	if up <= 2*skin || up > most {
		return false
	}
	start := p.Pos
	if p.slide(w, 1, up) {
		p.Pos = start
		return false
	}
	p.Pos[1] = o.Top
	return true
}

// carry lets the solids that rise under the body lift it.
func (p *Player) carry(w *world.World, solids []Solid) {
	for i := range solids {
		if o := &solids[i]; o.under(p.Pos) && p.mount(w, o, carryStep) {
			p.Vel[1] = math.Max(0, p.Vel[1])
		}
	}
}

// meet keeps the body out of the sides of the solids: it steps onto a low
// one from the ground, and is put beside any other, unless blocks are in
// the way there: then it stays in it, and walks out. It never holds a body
// fast.
func (p *Player) meet(w *world.World, solids []Solid) {
	for range 2 { // twice, for a corner between two
		for i := range solids {
			o := &solids[i]
			if !o.under(p.Pos) || p.Pos[1] >= o.Top-2*skin {
				continue
			}
			if p.OnGround && p.rolling == 0 {
				if was := p.Pos[1]; p.mount(w, o, stepHeight) {
					p.lift += p.Pos[1] - was // the eye glides up, as on a step
					continue
				}
			}
			deep, x, z := o.meets(p.Pos[0], p.Pos[2])
			p.slide(w, 0, x*deep)
			p.slide(w, 2, z*deep)
			if in := p.Vel[0]*x + p.Vel[2]*z; in < 0 {
				p.Vel[0] -= in * x
				p.Vel[2] -= in * z
			}
		}
	}
}
