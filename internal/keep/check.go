package keep

import "fmt"

// The checks of the parts version 2 added (part K2): the Chasm, ledges,
// terraces, ramps, statues and the hearth, and that every part stands on
// the stone under it.

type (
	badFunc      func(at, what string, args ...any)
	sizeFunc     func(at, name string, v, least int)
	positionFunc func(at string, p [2]int)
	heightFunc   func(at, name string, v int)
	namedFunc    func(at, name string)
)

func (p *Plan) checkV2(bad badFunc, size sizeFunc, position positionFunc, height heightFunc, named namedFunc) {
	deepest := -(LowestGround + p.Crag.Height) // the bottom of the world under the Crag's top
	if c := p.Chasm; c != nil {
		if c.Outer <= p.Crag.Radius || c.Outer > limit {
			bad("chasm", "outer %d is not past the Crag's radius %d, up to %d", c.Outer, p.Crag.Radius, limit)
		}
		if c.Floor >= 0 || c.Floor < deepest {
			bad("chasm", "floor %d is not under the Crag's top and over the bottom of the world (%d)", c.Floor, deepest)
		}
		if c.Mist < c.Floor || c.Mist > 0 {
			bad("chasm", "mist %d is not from the floor %d up to the Crag's top", c.Mist, c.Floor)
		}
	}
	for i, l := range p.Ledges {
		at := fmt.Sprintf("ledges[%d]", i)
		named(at, l.Name)
		size(at, "inner", l.Inner, 1)
		size(at, "outer", l.Outer, 1)
		if l.Outer > p.Crag.Radius || l.Inner >= l.Outer {
			bad(at, "inner %d and outer %d are not a band inside the Crag's radius %d", l.Inner, l.Outer, p.Crag.Radius)
		}
		position(at+".from", l.From)
		position(at+".to", l.To)
		if cross(l.From, l.To) == 0 {
			bad(at, "from %v and to %v are not two ways out from the middle less than half a turn apart", l.From, l.To)
		}
		for j, y := range l.Y {
			if y > 0 || y < deepest {
				bad(at, "y[%d] %d is not from %d up to the Crag's top", j, y, deepest)
			}
		}
		size(at, "parapet", l.Parapet, 0)
		if l.Parapet > 0 && l.Outer-l.Inner <= parapetWide {
			bad(at, "a band %d wide has no room for its parapet", l.Outer-l.Inner)
		}
	}
	for i, t := range p.Terraces {
		at := fmt.Sprintf("terraces[%d]", i)
		named(at, t.Name)
		if len(t.Points) < 3 {
			bad(at, "an outline needs 3 points or more, not %d", len(t.Points))
		}
		for j, pt := range t.Points {
			position(fmt.Sprintf("%s.points[%d]", at, j), pt)
			if pt == t.Points[(j+1)%len(t.Points)] {
				bad(at, "points[%d] and the next are the same point", j)
			}
		}
		size(at, "top", t.Top, 1)
		size(at, "edge", t.Edge, 0)
		size(at, "parapet", t.Parapet, 0)
		size(at, "crenel", t.Crenel, 0)
		if (t.Edge == 0) != (t.Parapet == 0) {
			bad(at, "edge %d and parapet %d: a parapet needs both, none neither", t.Edge, t.Parapet)
		}
	}
	for i, m := range p.Ramps {
		at := fmt.Sprintf("ramps[%d]", i)
		named(at, m.Name)
		inRange := true
		for _, e := range []struct {
			name string
			v    [3]int
		}{{"from", m.From}, {"to", m.To}} {
			position(at+"."+e.name, [2]int{e.v[0], e.v[2]})
			height(at, e.name+" y", e.v[1])
			if e.v[0] < -limit || e.v[0] > limit || e.v[1] < -limit || e.v[1] > limit || e.v[2] < -limit || e.v[2] > limit {
				inRange = false
			}
		}
		if m.To[0] == m.From[0] && m.To[2] == m.From[2] {
			bad(at, "from and to are the same column")
		}
		// Do no arithmetic on an end until its coordinates have been capped:
		// subtracting or squaring arbitrary JSON integers can overflow, and a
		// resulting value near MaxInt makes isqrt's doubling loop overflow.
		if inRange {
			dx, dy, dz := m.To[0]-m.From[0], m.To[1]-m.From[1], m.To[2]-m.From[2]
			if dy*dy > dx*dx+dz*dz {
				bad(at, "it climbs %d blocks in %d: steeper than a block up for each block along", abs(dy), isqrt(int64(dx*dx+dz*dz)))
			}
		}
		size(at, "width", m.Width, 3)
		size(at, "parapet", m.Parapet, 0)
		size(at, "clear", m.Clear, 0)
		if m.Covered && (m.Clear < 3 || m.Width < 4) {
			bad(at, "a covered ramp needs clear 3 or more and width 4 or more")
		}
		low := min(m.From[1], m.To[1])
		switch m.Under {
		case UnderNone:
		case UnderFill, UnderArches:
			height(at, "down", m.Down)
			under := low // the lowest floor: the stone of a stair goes down from it
			if m.Under == UnderArches {
				under -= deck
			}
			if m.Down >= under {
				bad(at, "down %d is not under its deck, at %d", m.Down, under)
			}
			if m.Under == UnderArches {
				size(at, "span", m.Span, 2)
				size(at, "pier", m.Pier, 1)
			}
		case UnderArch:
			size(at, "depth", m.Depth, deck+1)
		default:
			bad(at, "under %q is not fill, arches, arch or none", m.Under)
		}
		if m.Land != "" && m.Land != LandFrom && m.Land != LandTo {
			bad(at, "land %q is not from or to", m.Land)
		}
	}
	for i, s := range p.Statues {
		at := fmt.Sprintf("statues[%d]", i)
		named(at, s.Name)
		position(at+".at", s.At)
		height(at, "base", s.Base)
		size(at, "height", s.Height, statueLeast)
		size(at, "width", s.Width, 2)
		if !facings[s.Facing] {
			bad(at, "facing %q is not north, south, east or west", s.Facing)
		}
		if s.Pedestal > s.Base || s.Pedestal < deepest {
			bad(at, "pedestal %d is not from %d up to its base %d", s.Pedestal, deepest, s.Base)
		}
	}
	if p.Hearth != nil {
		position("hearth", *p.Hearth)
	}
}

// checkFooting checks that each wall, tower, hall and statue stands on the
// stone under it: its base is the height of the Crag, the terrace, the
// ledge or the Chasm's floor under its middle (a wall's: under the middle
// of each stretch). A hearth must have stone under it.
func (p *Plan) checkFooting(bad badFunc) {
	on := func(at, what string, base, x2, z2 int) {
		y, ok := p.support(x2, z2)
		switch {
		case !ok:
			bad(at, "%s is over no stone of the Keep", what)
		case y != base:
			bad(at, "it stands at %d, but the stone under %s is at %d", base, what, y)
		}
	}
	for i, w := range p.Walls {
		at := fmt.Sprintf("walls[%d] (%s)", i, w.Name)
		for j, a := range w.Points {
			if w.Open && j+1 == len(w.Points) {
				break
			}
			b := w.Points[(j+1)%len(w.Points)]
			on(at, fmt.Sprintf("the middle of the stretch from points[%d]", j), w.Base, a[0]+b[0], a[1]+b[1])
		}
	}
	for i, t := range p.Towers {
		on(fmt.Sprintf("towers[%d] (%s)", i, t.Name), "its middle", t.Base, 2*t.At[0], 2*t.At[1])
	}
	for i, h := range p.Halls {
		on(fmt.Sprintf("halls[%d] (%s)", i, h.Name), "its middle", h.Base, h.Min[0]+h.Max[0], h.Min[1]+h.Max[1])
	}
	for i, s := range p.Statues {
		on(fmt.Sprintf("statues[%d] (%s)", i, s.Name), "its pedestal", s.Pedestal, 2*s.At[0], 2*s.At[1])
	}
	if p.Hearth != nil {
		if _, ok := p.support(2*p.Hearth[0], 2*p.Hearth[1]); !ok {
			bad("hearth", "it is over no stone of the Keep")
		}
	}
}

// support is the height of the stone of the Keep's ground under the
// doubled point x2, z2: the highest terrace that holds it, else the lowest
// floor cut by any ledge that holds it, else the Crag's top, else the
// Chasm's floor. ok is false past all of them. Terraces are stamped after
// ledges and restore stone over them; overlapping ledges only cut more
// stone, so the lowest cut remains their floor.
func (p *Plan) support(x2, z2 int) (y int, ok bool) {
	found := false
	for _, t := range p.Terraces {
		if inPolygon(t.Points, x2, z2) && (!found || t.Top > y) {
			y, found = t.Top, true
		}
	}
	if found {
		return y, true
	}
	for _, l := range p.Ledges {
		if f, in := l.floorAt(x2, z2); in && (!found || f < y) {
			y, found = f, true
		}
	}
	switch {
	case found:
		return y, true
	case within(x2, z2, 2*p.Crag.Radius):
		return 0, true
	case p.Chasm != nil && within(x2, z2, 2*p.Chasm.Outer):
		return p.Chasm.Floor, true
	}
	return 0, false
}
