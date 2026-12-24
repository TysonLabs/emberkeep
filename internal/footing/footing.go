// Package footing says which ground a shape on the ground lies on (#506).
// A skill's circle, an enemy's warning and the like are flat shapes with
// a middle. The ground under them has slopes, steps, edges and walls. The
// server asks here whom a shape reaches and the game asks here where to
// draw it, so what is drawn is what is hit. See "Shapes lie on the
// ground" in docs/ui.md.
//
// The ground is followed from the shape's middle outwards, a column of
// blocks at a time, in a straight line: up a step or down one that is no
// higher than Step. A column behind a higher step is not part of the
// ground, and the walk goes on over it at the height it had. So a shape
// goes up a stair and down a hill, but not up a wall, onto a roof or down
// a cliff, and a wall is no cover for what stands behind it.
package footing

import (
	"math"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/world"
)

const (
	// Step is the highest step up or down that a shape follows, in blocks:
	// as high as a blow lands above or below who strikes it.
	Step = combat.Tall
	// Steepest is how much the ground may rise or fall over all, for each
	// block away from the middle, beyond one Step: a stair's slope.
	Steepest = 1.0
	// farthest is the most columns a walk goes from the middle.
	farthest = 96
	// closeBy is how far from a middle that has no ground, in a wall or
	// just over an edge, the shape's ground may start, in blocks.
	closeBy = 4
	// lowest is how far below who puts a skill down it may fall to the
	// ground, over a cliff's edge, in blocks.
	lowest = 24
	// loose is how far a height may be under the ground it stands on, for
	// numbers that are not whole.
	loose = 0.01
)

// Walk is the ground of one shape, asked a place at a time.
type Walk struct {
	w   *world.World
	at  [3]float64
	mid [2]int
	h   float64 // the ground at the middle, or the shape's own height
	on  bool    // there is ground at the middle or close by
	in  bool    // there is ground at the middle
}

// From gives the ground of a shape with its middle at a place. A strip or
// a fan has it at its near end.
func From(w *world.World, at [3]float64) Walk {
	k := Walk{w: w, at: at, mid: [2]int{int(math.Floor(at[0])), int(math.Floor(at[2]))}}
	if w == nil {
		return k
	}
	if k.h, _, k.in = step(w, k.mid[0], k.mid[1], at[1]); k.in {
		k.on = true
		return k
	}
	// Its middle is in a wall or over an edge: the walk starts at its own
	// height, if that meets ground close by.
	k.h = at[1]
	for dx := -closeBy; dx <= closeBy && !k.on; dx++ {
		for dz := -closeBy; dz <= closeBy && !k.on; dz++ {
			_, _, k.on = step(w, k.mid[0]+dx, k.mid[1]+dz, k.h)
		}
	}
	return k
}

// On says whether there is ground at the shape's middle or close by. With
// none, as for a shape high in the air, a shape is flat at its own height.
func (k *Walk) On() bool { return k.on }

// ground says whether a body can stand on the block, or swim in it.
func ground(b world.BlockID) bool { return b.Solid() || b.Liquid() }

// top gives how high the highest part of a ground block reaches.
func top(w *world.World, x, y, z int) float64 {
	if w.At(x, y, z).Liquid() {
		return float64(y) + w.WaterHeight(x, y, z)
	}
	if p := w.PartAt(x, y, z); p != nil {
		most := uint8(0)
		for _, t := range p.Tops() {
			most = max(most, t)
		}
		return float64(y) + float64(most)/world.Parts
	}
	return float64(y + 1)
}

// step gives the ground of a column next to ground at a height, and its
// block: up out of what stands in the way, else down to what lies under.
// False is more than a Step away.
func step(w *world.World, x, z int, from float64) (h float64, y int, ok bool) {
	if !(from > -Step && from < world.WorldSizeY+Step) {
		return 0, 0, false
	}
	y = int(math.Floor(from + loose))
	if ground(w.At(x, y, z)) {
		for ground(w.At(x, y+1, z)) {
			y++
			if float64(y) > from+Step {
				return 0, 0, false
			}
		}
	} else {
		for y--; !ground(w.At(x, y, z)); y-- {
			if y < 0 || float64(y) < from-Step {
				return 0, 0, false
			}
		}
	}
	h = top(w, x, y, z)
	return h, y, math.Abs(h-from) <= Step+loose
}

// toward gives the column one nearer the middle, on the straight line to
// it.
func toward(dx, dz int) (int, int) {
	n := max(abs(dx), abs(dz))
	in := func(d int) int { return int(math.Round(float64(d) * float64(n-1) / float64(n))) }
	return in(dx), in(dz)
}

// steep says whether a height is one the ground may have so many columns
// from the middle.
func (k *Walk) steep(h float64, dx, dz int) bool {
	return math.Abs(h-k.h) > Step+Steepest*math.Hypot(float64(dx), float64(dz))+loose
}

// Column gives the ground of a column of blocks, or false for one that is
// not part of the shape's ground.
func (k *Walk) Column(x, z int) (float64, bool) {
	dx, dz := x-k.mid[0], z-k.mid[1]
	if !k.on || max(abs(dx), abs(dz)) > farthest {
		return 0, false
	}
	if dx == 0 && dz == 0 {
		return k.h, k.in
	}
	var way [farthest][2]int
	n := 0
	for dx != 0 || dz != 0 {
		way[n] = [2]int{dx, dz}
		n++
		dx, dz = toward(dx, dz)
	}
	h, ok := k.h, true
	for i := n - 1; i >= 0; i-- {
		var to float64
		if to, _, ok = step(k.w, k.mid[0]+way[i][0], k.mid[1]+way[i][1], h); ok {
			if ok = !k.steep(to, way[i][0], way[i][1]); ok {
				h = to
			}
		}
	}
	return h, ok
}

// Level gives a body's place as it would be if the shape's ground were
// flat at its middle's height: as high over it as the body is over the
// ground under it. A body wider than a column's edge stands on whatever
// of the ground its sides are over. False is a body over no ground of the
// shape.
func (k *Walk) Level(pos [3]float64, girth float64) ([3]float64, bool) {
	if !k.on {
		return pos, true // flat at its own height
	}
	best, found := math.Inf(1), false
	was := [2]int{math.MinInt, 0}
	for i, s := range [5][2]float64{{}, {-1, 0}, {1, 0}, {0, -1}, {0, 1}} {
		c := [2]int{int(math.Floor(pos[0] + s[0]*girth)), int(math.Floor(pos[2] + s[1]*girth))}
		if c == was {
			continue
		}
		if i == 0 {
			was = c
		}
		if h, ok := k.Column(c[0], c[1]); ok && math.Abs(pos[1]-h) < math.Abs(best) {
			best, found = pos[1]-h, true
		}
		if math.Abs(best) <= Step {
			break
		}
	}
	pos[1] = k.at[1] + best
	return pos, found
}

// Inside says whether an area reaches a body: Area.Inside, with the
// heights judged over the ground the area lies on. With no world it is
// Area.Inside.
func Inside(w *world.World, a combat.Area, pos [3]float64, girth float64) bool {
	if w == nil {
		return a.Inside(pos, girth)
	}
	if !a.Inside([3]float64{pos[0], a.At[1], pos[2]}, girth) {
		return false // the shape seen from above, which is quick
	}
	k := From(w, a.At)
	over, ok := k.Level(pos, girth)
	return ok && a.Inside(over, girth)
}

// Over gives where a body is for a blow struck from a place (combat.Lands):
// as Level, with a body over no ground of the blow far out of its reach.
func Over(w *world.World, from, to [3]float64, girth float64) [3]float64 {
	if w == nil {
		return to
	}
	k := From(w, from)
	over, ok := k.Level(to, girth)
	if !ok {
		to[1] = from[1] + 2*Step
		return to
	}
	return over
}

// Put gives where a skill put down at x and z lies, for one who stands at
// from: on the ground a shape round them would find there, or over a
// cliff's edge on the ground below it. False is in a wall, or over nothing
// near enough.
func Put(w *world.World, from [3]float64, x, z float64) ([3]float64, bool) {
	at := [3]float64{x, from[1], z}
	if w == nil {
		return at, false
	}
	k := From(w, from)
	bx, bz := int(math.Floor(x)), int(math.Floor(z))
	h, ok := k.Column(bx, bz)
	if !k.on {
		h = from[1] // in the air, far over the ground: it falls from there
	}
	if !ok {
		y := int(math.Floor(min(h, world.WorldSizeY) + loose))
		if ground(w.At(bx, y, bz)) {
			return at, false
		}
		for y--; !ground(w.At(bx, y, bz)); y-- {
			if y < 0 || float64(y) < from[1]-lowest {
				return at, false
			}
		}
		h = top(w, bx, y, bz)
	}
	at[1] = h
	return at, true
}

func abs(n int) int { return max(n, -n) }
