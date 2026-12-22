package keep

import "github.com/TysonLabs/emberkeep/internal/world"

// The shapes are worked out in whole numbers only, on a grid of half
// blocks ("doubled"): the middle of column x is at 2x+1, and a point of the
// plan at x is at 2x. So the same plan gives the same blocks on every
// machine, and a plan symmetric round the Keep's middle gives symmetric
// blocks.

// Thicknesses of the slabs the generator lays, in blocks.
const (
	floorThick = 2 // a tower's floor, a hall's ceiling
	roofThick  = 2 // a flat roof
)

// deep and sky stand for "down to the rock under the land" and "up to the
// top of the world": Stamp cuts spans to the world.
const (
	deep = -1 << 20
	sky  = 1 << 20
)

// emit takes one span of a column: the blocks from y0 up to y1 (not
// included) at the column x, z, all b. Positions are relative to the
// Keep's middle at the Crag's top. A later span over the same blocks wins.
type emit func(x, z, y0, y1 int, b world.BlockID)

// spans lays the plan out as spans, in the order they are stamped: the
// Crag, the walls, the halls, then the towers, each part's openings after
// its stone. Towers come last, so a tower that stands in a wall or a hall
// is open inside.
func (p *Plan) spans(out emit) { p.spansOn(nil, out) }

// spansOn is spans with the land round the Keep known: a ramp's end that
// meets the land takes its height from land (nil: the plan's own y).
//
// The order: the Chasm, the Crag, the ledges cut in the Crag, the
// terraces, the walls, the halls, the towers, then the ramps (so a bridge
// between towers cuts its door through their walls), the statues, and
// the Hearthyard (so an arch is cut into the terrace behind it); the
// caverns last, carved through the Crag and the rock under the land.
func (p *Plan) spansOn(land landFunc, out emit) {
	p.overRock(land, out)
	p.cavernSpans(out)
}

// overRock is spansOn without the caverns: everything over the rock under
// the land.
func (p *Plan) overRock(land landFunc, out emit) {
	// The Chasm first: the Crag's spurs and scree stand out into it.
	if p.Chasm != nil {
		p.chasm(out)
	}
	p.crag(out)
	for _, l := range p.Ledges {
		l.spans(out)
	}
	for _, t := range p.Terraces {
		t.spans(out)
	}
	for _, w := range p.Walls {
		w.spans(lift(out, w.Base))
	}
	for _, h := range p.Halls {
		h.spans(lift(out, h.Base))
		h.furnish(lift(out, h.Base))
	}
	for _, t := range p.Towers {
		t.spans(lift(out, t.Base))
		t.stairSpans(lift(out, t.Base))
		t.doorSpans(lift(out, t.Base))
	}
	for _, m := range p.Ramps {
		m.spans(out, land)
	}
	for _, s := range p.Statues {
		s.spans(out)
	}
	p.yardSpans(out)
	for _, c := range p.Corridors {
		c.spans(lift(out, c.Base))
	}
	p.pieceSpans(out)
	// The secrets last: a room is cut into whatever stands round it.
	p.secretSpans(out)
}

// lift gives the spans of a part standing at base: every height dy higher.
func lift(out emit, dy int) emit {
	if dy == 0 {
		return out
	}
	return func(x, z, y0, y1 int, b world.BlockID) { out(x, z, y0+dy, y1+dy, b) }
}

// within reports whether the doubled point dx, dz is within the doubled
// radius r of the middle.
func within(dx, dz, r int) bool { return dx*dx+dz*dz <= r*r }

// segment is a stretch of a line between two points, in doubled
// coordinates.
type segment struct{ ax, az, bx, bz int }

func seg(a, b [2]int) segment { return segment{2 * a[0], 2 * a[1], 2 * b[0], 2 * b[1]} }

// near gives the squared distance from the doubled point px, pz to the
// segment, and where along it the nearest point is: t from 0 at a to l2 at
// b, where l2 is the segment's squared length (t over the length is the
// doubled distance from a).
func (s segment) near(px, pz int) (d2, t, l2 int64) {
	vx, vz := int64(s.bx-s.ax), int64(s.bz-s.az)
	wx, wz := int64(px-s.ax), int64(pz-s.az)
	l2 = vx*vx + vz*vz
	t = wx*vx + wz*vz
	switch {
	case t <= 0:
		return wx*wx + wz*wz, 0, l2
	case t >= l2:
		ex, ez := int64(px-s.bx), int64(pz-s.bz)
		return ex*ex + ez*ez, l2, l2
	}
	cross := wx*vz - wz*vx
	// The squared distance is cross²/l2; rounded up, so a point exactly on
	// the edge of a band stays on the same side whichever way the segment
	// runs.
	return (cross*cross + l2 - 1) / l2, t, l2
}

// along is how far along the segment the doubled point is, as near's t
// before it is held to the segment: below 0 before a.
func (s segment) along(px, pz int) int64 {
	return int64(px-s.ax)*int64(s.bx-s.ax) + int64(pz-s.az)*int64(s.bz-s.az)
}

// beyond reports whether the doubled point is past the segment's end b.
func (s segment) beyond(px, pz int) bool {
	vx, vz := int64(s.bx-s.ax), int64(s.bz-s.az)
	return s.along(px, pz) > vx*vx+vz*vz
}

// fromMiddle is how far from the segment's middle the place t of near is,
// in doubled units, rounded down. It is the same whichever way the segment
// runs, and for a mirrored point on a mirrored segment.
func fromMiddle(t, l2 int64) int {
	d := 2*t - l2
	if d < 0 {
		d = -d
	}
	return int(d / (2 * max(isqrt(l2), 1)))
}

// segDist2 is the squared doubled distance from a doubled point to the
// segment a to b.
func segDist2(a, b [2]int, px, pz int) int64 {
	d2, _, _ := seg(a, b).near(px, pz)
	return d2
}

// isqrt is the whole square root of v, rounded down.
func isqrt(v int64) int64 {
	if v <= 0 {
		return 0
	}
	r := int64(1)
	for r*r <= v {
		r *= 2
	}
	lo, hi := r/2, r
	for lo+1 < hi {
		m := (lo + hi) / 2
		if m*m <= v {
			lo = m
		} else {
			hi = m
		}
	}
	return lo
}

// spans lays a wall: stone from the Crag to the wall-walk, merlons on its
// two parapets, then the gates cut through.
func (w Wall) spans(out emit) {
	var segs []segment
	x0, z0, x1, z1 := w.Points[0][0], w.Points[0][1], w.Points[0][0], w.Points[0][1]
	for i, a := range w.Points {
		if !w.Open || i+1 < len(w.Points) {
			segs = append(segs, seg(a, w.Points[(i+1)%len(w.Points)]))
		}
		x0, z0, x1, z1 = min(x0, a[0]), min(z0, a[1]), max(x1, a[0]), max(z1, a[1])
	}
	type gate struct {
		seg           int
		t             int64 // where along the segment, as near gives it
		width, height int
	}
	var gates []gate
	for _, g := range w.Gates {
		for i, s := range segs {
			d2, t, _ := s.near(2*g.At[0], 2*g.At[1])
			// A gate at a corner belongs to both stretches meeting there.
			// Whichever one a nearby column chooses must cut the gate.
			if d2 <= 1 {
				gates = append(gates, gate{i, t, g.Width, g.Height})
			}
		}
	}
	// nearGate reports whether a point at t along stretch i is within a
	// gate's width, and 8 blocks more, of its middle: no buttress there.
	nearGate := func(i int, t, l2 int64) bool {
		for _, g := range gates {
			if d, m := t-g.t, int64(g.width+16); g.seg == i && d*d < m*m*l2 {
				return true
			}
		}
		return false
	}
	half := int64(w.Thickness) // the doubled half-thickness
	walk := int64(w.Walk)
	pad := w.Thickness
	if w.Buttress > 0 {
		pad += buttressDeep
	}
	outer := half + 2*buttressDeep
	for x := x0 - pad; x <= x1+pad; x++ {
		for z := z0 - pad; z <= z1+pad; z++ {
			px, pz := 2*x+1, 2*z+1
			bestD, at, l2, bestSeg := int64(-1), int64(0), int64(0), -1
			for i, s := range segs {
				d2, t, sl2 := s.near(px, pz)
				// At a corner, prefer the stretch whose middle is nearer.
				// This breaks equal-distance ties the same way after a
				// mirror, unlike choosing whichever stretch was listed first.
				if bestD < 0 || d2 < bestD || d2 == bestD && fromMiddle(t, sl2) < fromMiddle(at, l2) {
					bestD, at, l2, bestSeg = d2, t, sl2, i
				}
			}
			beforeStart := bestSeg == 0 && segs[0].along(px, pz) < 0
			pastEnd := bestSeg == len(segs)-1 && segs[len(segs)-1].beyond(px, pz)
			if w.Open && (beforeStart || pastEnd) {
				// An open wall's ends are square: nothing past them.
				continue
			}
			along := fromMiddle(at, l2) / 2 // blocks from the stretch's middle
			if bestD > half*half {
				if w.Buttress > 0 && bestD <= outer*outer && segs[bestSeg].outside(px, pz) && along%w.Buttress < buttressWide && !nearGate(bestSeg, at, l2) {
					// A buttress: as high as the wall less a little at the
					// wall, down to a third of it at its foot.
					out2 := isqrt(bestD) - half
					hi := w.Height - 6
					lo := w.Height / 3
					face(out, x, z, 0, hi-int(int64(hi-lo)*out2/int64(2*buttressDeep)), ivyAt(x, z))
				}
				continue
			}
			onFace := bestD > (half-2)*(half-2)
			inFace := !onFace && bestD > (half-4)*(half-4)
			if onFace {
				face(out, x, z, 0, w.Height, ivyAt(x, z))
			} else {
				out(x, z, 0, w.Height, world.KeepStone)
			}
			// Arrow slits along a wall with a walk, a lit window in each,
			// set one block back from the face.
			if w.Walk > 0 && w.Thickness >= 6 && along%12 == 6 && w.Height > 20 {
				switch {
				case onFace:
					out(x, z, w.Height-16, w.Height-11, world.Air)
				case inFace:
					out(x, z, w.Height-16, w.Height-11, world.LitWindow)
				}
			}
			// Merlons are counted from the middle of each stretch of wall,
			// so a wall looks the same whichever way its points run.
			if w.Crenel > 0 && bestD > walk*walk && (fromMiddle(at, l2)/2/w.Crenel)%2 == 0 {
				out(x, z, w.Height, w.Height+w.Crenel, world.KeepStone)
			}
			for _, g := range gates {
				d2, t, gl2 := segs[g.seg].near(px, pz)
				// Within the gate's half-width of its middle: the doubled
				// distance along is (t - g.t) over the length.
				if d := t - g.t; d2 == bestD && d*d < int64(g.width)*int64(g.width)*gl2 {
					out(x, z, 0, g.height, world.Air)
					// The portcullis, raised: its iron teeth show at the
					// top of the gate on both faces.
					if onFace && g.height > 8 {
						out(x, z, g.height-3, g.height, world.Iron)
					}
				}
			}
		}
	}
}

// outside reports whether the doubled point px, pz is on the other side of
// the stretch from the Keep's middle.
func (s segment) outside(px, pz int) bool {
	ex, ez := int64(s.bx-s.ax), int64(s.bz-s.az)
	side := ex*int64(pz-s.az) - ez*int64(px-s.ax)
	middle := ex*int64(-s.az) - ez*int64(-s.ax)
	return side > 0 && middle < 0 || side < 0 && middle > 0
}

// spans lays a hall: its walls, the room inside under a ceiling, the
// pitched roof, then the doors and windows cut through the walls.
func (h Hall) spans(out emit) {
	wide, deep := h.Max[0]-h.Min[0], h.Max[1]-h.Min[1]
	alongX := wide >= deep // the ridge runs along x
	for x := h.Min[0]; x < h.Max[0]; x++ {
		for z := h.Min[1]; z < h.Max[1]; z++ {
			wall := x < h.Min[0]+h.Wall || x >= h.Max[0]-h.Wall || z < h.Min[1]+h.Wall || z >= h.Max[1]-h.Wall
			onFace := x == h.Min[0] || x == h.Max[0]-1 || z == h.Min[1] || z == h.Max[1]-1
			switch {
			case onFace:
				face(out, x, z, 0, h.Height, ivyAt(x, z))
			case wall:
				out(x, z, 0, h.Height, world.KeepStone)
			default:
				out(x, z, 0, h.Inside, world.Air)
				out(x, z, h.Inside, h.Inside+floorThick, world.Flagstone)
				out(x, z, h.Inside+floorThick, h.Height, world.Air)
			}
			// The roof falls from the ridge to the walls' top at the long
			// sides, in whole blocks.
			across, mid, span := 2*z+1, h.Min[1]+h.Max[1], deep
			if !alongX {
				across, mid, span = 2*x+1, h.Min[0]+h.Max[0], wide
			}
			if rise := (h.Ridge - h.Height) * (span - abs(across-mid)) / span; rise > 0 {
				out(x, z, h.Height, h.Height+rise, world.RoofTile)
			}
		}
	}
	for _, side := range []string{"north", "south", "west", "east"} {
		h.openings(side, out)
	}
}

// openings cuts a side's door and windows. Windows are spaced from the
// middle of the side, and none is cut where it would meet the door or a
// corner.
func (h Hall) openings(side string, out emit) {
	// The side runs from lo to hi along one axis; its wall is the band of
	// h.Wall columns at the edge on the other axis.
	var lo, hi, edge, step int
	alongX := side == "north" || side == "south"
	switch side {
	case "north":
		lo, hi, edge, step = h.Min[0], h.Max[0], h.Min[1], 1
	case "south":
		lo, hi, edge, step = h.Min[0], h.Max[0], h.Max[1]-1, -1
	case "west":
		lo, hi, edge, step = h.Min[1], h.Max[1], h.Min[0], 1
	case "east":
		lo, hi, edge, step = h.Min[1], h.Max[1], h.Max[0]-1, -1
	}
	// cut opens the wall; a window (glass) is lit, set a block back from
	// the face, so the hall glows at night.
	cut := func(mid2, width, y0, y1 int, glass bool) {
		for a := lo; a < hi; a++ {
			if abs(2*a+1-mid2) >= width {
				continue
			}
			for k := 0; k < h.Wall; k++ {
				x, z := a, edge+k*step
				if !alongX {
					x, z = edge+k*step, a
				}
				b := world.Air
				if glass && k == 1 {
					b = h.Glass()
				}
				out(x, z, y0, y1, b)
			}
		}
	}
	mid := lo + hi // doubled
	door := 0      // the door's doubled half-width, 0 for none
	for _, d := range h.Doors {
		if d.Side == side {
			door = d.Width
			cut(mid, d.Width, 0, d.Height, false)
		}
	}
	// Windows, from the middle of the side out, each kept two walls'
	// thickness from the corners and from the door.
	ww := h.Windows
	for off := 0; mid+off+ww.Width <= 2*(hi-2*h.Wall); off += 2 * ww.Spacing {
		for _, c := range []int{mid + off, mid - off} {
			if door > 0 && abs(c-mid) < door+ww.Width+2*h.Wall {
				continue
			}
			cut(c, ww.Width, ww.Sill, ww.Sill+ww.Height, true)
			if off == 0 {
				break
			}
		}
	}
}

// solidRim is how wide the battlements are on a solid tower.
const solidRim = 3

// spans lays a tower: its foot, solid, its ring of stone, open inside,
// its floors, and its roof. A tower whose wall is as thick as its radius
// is solid stone. A cone overhangs the wall by its eaves and has an iron
// spike on its tip; window slits, lit, look out eight ways; then come its
// turrets, its banners and, on a brazier, the Heartfire's crown.
func (t Tower) spans(out emit) {
	r, in := 2*t.Radius, 2*(t.Radius-t.Wall)
	top := t.Height
	if t.Roof != RoofCone {
		top -= roofThick
	}
	roof := world.Slate
	if t.Tiles {
		roof = world.RoofTile
	}
	eaves := 0
	if t.Roof == RoofCone {
		eaves = 2
	}
	big := t.Radius + eaves
	slits := t.Radius >= 8
	for x := t.At[0] - big; x < t.At[0]+big; x++ {
		for z := t.At[1] - big; z < t.At[1]+big; z++ {
			dx, dz := 2*(x-t.At[0])+1, 2*(z-t.At[1])+1
			if t.Roof == RoofCone {
				d := int(isqrt(int64(dx*dx + dz*dz)))
				if rise := t.RoofHeight * (2*big - d) / (2 * big); rise > 0 {
					out(x, z, t.Height, t.Height+rise, roof)
					if abs(dx) == 1 && abs(dz) == 1 {
						out(x, z, t.Height+rise, t.Height+rise+finial, world.Iron)
					}
				}
			}
			if !within(dx, dz, r) {
				continue
			}
			ring := !within(dx, dz, in)
			onFace := !within(dx, dz, r-2)
			inFace := !onFace && ring && !within(dx, dz, r-4)
			// The battlements stand on the ring; on a solid tower, on its
			// outer solidRim blocks.
			rim := ring
			if t.Wall == t.Radius {
				rim = !within(dx, dz, 2*max(t.Radius-solidRim, 0))
			}
			if t.Foot < 0 {
				out(x, z, t.Foot, 0, world.KeepStone)
			}
			switch {
			case onFace:
				face(out, x, z, 0, t.Height, ivyAt(x, z))
			case ring:
				out(x, z, 0, t.Height, world.KeepStone)
			default:
				out(x, z, 0, top, world.Air)
				for _, f := range t.Floors {
					out(x, z, f, f+floorThick, world.Flagstone)
				}
			}
			if !ring && t.Roof != RoofCone {
				out(x, z, top, t.Height, world.Flagstone)
			}
			if slits && slitWay(dx, dz) {
				switch {
				case onFace:
					slitRows(out, x, z, t.Height, world.Air)
				case inFace:
					slitRows(out, x, z, t.Height, world.LitWindow)
				}
			}
			if t.Roof != RoofCone && rim && t.Crenel > 0 && (mirrored(x-t.At[0], t.Crenel)+mirrored(z-t.At[1], t.Crenel))%2 == 0 {
				out(x, z, t.Height, t.Height+t.Crenel, world.KeepStone)
			}
		}
	}
	if t.Turrets == 4 {
		t.turrets(out, roof)
	}
	if t.Banners > 0 {
		t.banners(out)
	}
	if t.Roof == RoofBrazier {
		t.crown(out)
	}
}

// turrets lays four small round turrets on a tower's top, at the corners
// between the four ways: each juts out past the tower's face on corbels,
// rises over its top, has a lit slit looking out and its own cone.
func (t Tower) turrets(out emit, roof world.BlockID) {
	tr := max(3, t.Radius/4)
	off := (t.Radius - tr/2) * 7 / 10 // blocks from the tower's middle, each way
	foot := t.Height - 2*tr
	rise := t.Height + 2*tr
	for _, s := range [][2]int{{-1, -1}, {1, -1}, {-1, 1}, {1, 1}} {
		cx, cz := 2*(t.At[0]+s[0]*off), 2*(t.At[1]+s[1]*off) // doubled: a corner of columns
		for x := cx/2 - tr - 1; x < cx/2+tr+1; x++ {
			for z := cz/2 - tr - 1; z < cz/2+tr+1; z++ {
				dx, dz := 2*x+1-cx, 2*z+1-cz
				d := int(isqrt(int64(dx*dx + dz*dz)))
				// A steep cone with eaves a block past the turret's wall,
				// and an iron spike on its tip.
				if c := 5*tr + 4; d < 2*(tr+1) {
					if h := c * (2*(tr+1) - d) / (2 * (tr + 1)); h > 0 {
						out(x, z, rise, rise+h, roof)
						if abs(dx) == 1 && abs(dz) == 1 {
							out(x, z, rise+h, rise+h+finial, world.Iron)
						}
					}
				}
				if !within(dx, dz, 2*tr) {
					continue
				}
				// Corbels: the turret narrows to a point under it.
				face(out, x, z, foot+d/2, rise, 0)
				if !within(dx, dz, 2*tr-2) && dx*s[0] > 0 && dz*s[1] > 0 && abs(abs(dx)-abs(dz)) <= 2 {
					out(x, z, rise-6, rise-2, world.LitWindow)
				}
			}
		}
	}
}

// banners hangs the tower's banners: cloth 4 blocks wide from an iron rod
// under the top, cut in two tails at the bottom.
func (t Tower) banners(out emit) {
	ways := [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}
	if t.Banners == 1 {
		switch {
		case abs(t.At[0]) > abs(t.At[1]):
			ways = [][2]int{{sign(t.At[0]), 0}}
		case t.At[1] < 0:
			ways = [][2]int{{0, -1}}
		default:
			ways = [][2]int{{0, 1}}
		}
	}
	long := min(max(t.Height/4, 10), 24)
	hang := t.Height - 8
	for _, w := range ways {
		for a := -3; a < 3; a++ {
			// The column just outside the tower's face, a along it.
			x, z := t.At[0]+a, t.At[1]+a
			switch {
			case w[0] > 0:
				x = t.At[0] + t.Radius
			case w[0] < 0:
				x = t.At[0] - t.Radius - 1
			case w[1] > 0:
				z = t.At[1] + t.Radius
			default:
				z = t.At[1] - t.Radius - 1
			}
			if w[0] != 0 {
				z = t.At[1] + a
			} else {
				x = t.At[0] + a
			}
			out(x, z, hang, hang+1, world.Iron)
			switch a {
			case -2, 1:
				out(x, z, hang-long, hang, world.Banner)
			case -1, 0:
				out(x, z, hang-long+3, hang, world.Banner)
			}
		}
	}
}

// crown lays the Heartfire's crown on a brazier roof: a bowl of embers
// ringed in iron, with iron tines rising round it.
func (t Tower) crown(out emit) {
	cr := max(t.Radius/3, 2)
	for x := t.At[0] - cr - 1; x < t.At[0]+cr+1; x++ {
		for z := t.At[1] - cr - 1; z < t.At[1]+cr+1; z++ {
			dx, dz := 2*(x-t.At[0])+1, 2*(z-t.At[1])+1
			switch {
			case within(dx, dz, 2*cr):
				out(x, z, t.Height, t.Height+2, world.Embers)
			case within(dx, dz, 2*cr+2):
				h := 3
				if slitWay(dx, dz) {
					h = max(t.Crenel, 3)
				}
				out(x, z, t.Height, t.Height+h, world.Iron)
			}
		}
	}
}

func sign(v int) int {
	switch {
	case v < 0:
		return -1
	case v > 0:
		return 1
	}
	return 0
}

// mirrored numbers the stretch of c columns that column u (from a middle)
// is in, counting out from the middle on each side, so column u and its
// mirror -1-u are in stretches of the same number.
func mirrored(u, c int) int {
	if u < 0 {
		u = -1 - u
	}
	return u / c
}
