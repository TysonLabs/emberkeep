package worldgen

import (
	"math"

	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	"github.com/TysonLabs/emberkeep/internal/mountain"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// carver builds the mountain's things. A place is (u, v): u to the east and v
// to the south of the hexagon's middle, with y the height in the world. It
// writes only on the mountain and only into air, and it keeps the ways and
// the encounters' ground clear.
type carver struct {
	l Land
	g hexgrid.Grid
	p *mountain.Plan
	w *world.World
}

// clear says whether a cell must stay air.
func (b *carver) clear(x, y, z int) bool {
	fx, fz := float64(x)+0.5, float64(z)+0.5
	if b.p.SiteDist(fx, fz) <= 0.5 {
		return true
	}
	if y >= b.p.At(fx, fz).Ground+walkRoom {
		return false
	}
	d, _, _ := b.p.WalkDist(fx, fz)
	return d < 0.5
}

func (b *carver) put(x, y, z int, id world.BlockID) {
	if b.p.In(float64(x)+0.5, float64(z)+0.5) && b.w.At(x, y, z) == world.Air && !b.clear(x, y, z) {
		b.w.Set(x, y, z, id)
	}
}

// ground is the height of the ground at (u, v).
func (b *carver) ground(u, v float64) int { return b.p.At(b.p.X+u, b.p.Z+v).Ground }

// fill puts a block in every cell of a box that pick gives one for, by the
// middle of the cell.
func (b *carver) fill(u0, u1 float64, y0, y1 int, v0, v1 float64, pick func(u float64, y int, v float64) world.BlockID) {
	for x := int(math.Floor(b.p.X + u0)); x <= int(math.Floor(b.p.X+u1)); x++ {
		for z := int(math.Floor(b.p.Z + v0)); z <= int(math.Floor(b.p.Z+v1)); z++ {
			u, v := float64(x)+0.5-b.p.X, float64(z)+0.5-b.p.Z
			if u < u0 || u > u1 || v < v0 || v > v1 {
				continue
			}
			for y := y0; y < y1; y++ {
				if id := pick(u, y, v); id != world.Air {
					b.put(x, y, z, id)
				}
			}
		}
	}
}

// vec is a place, or a way: u, y, v.
type vec [3]float64

// limb is a tapered beam from one place to another, r0 thick at its start.
func (b *carver) limb(from, to vec, r0, r1 float64, id world.BlockID) {
	r := max(r0, r1)
	var d vec
	long := 0.0
	for i := range d {
		d[i] = to[i] - from[i]
		long += d[i] * d[i]
	}
	b.fill(min(from[0], to[0])-r, max(from[0], to[0])+r, int(math.Floor(min(from[1], to[1])-r)), int(math.Ceil(max(from[1], to[1])+r))+1,
		min(from[2], to[2])-r, max(from[2], to[2])+r, func(u float64, y int, v float64) world.BlockID {
			at := vec{u - from[0], float64(y) + 0.5 - from[1], v - from[2]}
			t := min(max((at[0]*d[0]+at[1]*d[1]+at[2]*d[2])/max(long, 1e-9), 0), 1)
			off := math.Sqrt(math.Pow(at[0]-t*d[0], 2) + math.Pow(at[1]-t*d[1], 2) + math.Pow(at[2]-t*d[2], 2))
			if off <= r0+(r1-r0)*t {
				return id
			}
			return world.Air
		})
}

// head carves a dragon's head that looks south, with its jaws open. at is the
// middle of its skull and s its size: at 1 it is 13 blocks long.
func (b *carver) head(at vec, s float64) {
	p := func(side, up, on float64) vec { return vec{at[0] + side*s, at[1] + up*s, at[2] + on*s} }
	for _, k := range []float64{-1, 1} { // first what lies on the skull
		b.fill(p(k*2.3-0.8, 0, 0)[0], p(k*2.3+0.8, 0, 0)[0], int(p(0, 0.6, 0)[1]), int(p(0, 0.6, 0)[1])+int(math.Ceil(1.4*s)), p(0, 0, 1.5)[2], p(0, 0, 3.6)[2],
			func(float64, int, float64) world.BlockID { return world.DragonEye })
		b.limb(p(k*1.7, 2.0, -0.8), p(k*3.3, 5.0, -5), 1.05*s, 0.75*s, world.DragonHorn)
		b.limb(p(k*3.3, 5.0, -5), p(k*3.6, 8.2, -7), 0.75*s, 0.4*s, world.DragonHorn)
		b.limb(p(k*2.6, -0.8, -1), p(k*4.4, 0.4, -4), 0.7*s, 0.4*s, world.DragonHorn)
		for f := 3.6; f < 8.6; f += 1.6 {
			w := 1.9 - 0.12*(f-3.6)
			b.limb(p(k*w, -1.0, f), p(k*w, -2.0, f), 0.55, 0.45, world.DragonHorn)
		}
		b.limb(p(k*1.9, 2.4, 0.4), p(k*1.7, 1.9, 4), 0.95*s, 0.6*s, world.DragonScale) // the brow
		b.limb(p(k*0.8, 1.0, 8), p(k*0.8, 1.3, 8.4), 0.7*s, 0.7*s, world.DragonScale)  // a nostril
	}
	b.limb(p(0, -1.1, 0.8), p(0, -1.2, 3), 1.2*s, 0.8*s, world.EmberVent) // the glow in its throat
	b.limb(p(0, 0, 0), p(0, 0.3, 0.8), 2.9*s, 2.7*s, world.DragonScale)
	b.limb(p(0, 0.5, 2), p(0, 0.1, 8.2), 2.2*s, 1.5*s, world.DragonScale)
	b.limb(p(0, -2.4, 0), p(0, -3.6, 6.6), 1.7*s, 1.1*s, world.DragonScale)
}

// growMountain builds everything that stands on the mountain.
func (l Land) growMountain(w *world.World) {
	b := &carver{l: l, g: l.Grid(), p: l.Mountain(), w: w}
	b.bridge()
	b.keepFront()
	b.yard()
	b.stairs()
	b.summitGate()
	b.battlement()
	for _, q := range b.p.Props {
		switch q.Role {
		case mountain.Cone:
			b.cone(q)
		case mountain.Brazier:
			b.brazier(q)
		case mountain.Perch:
			b.gargoyle(q)
		}
	}
	b.backWings()
	b.tufts()
}

// bridge lays a stone dragon along each side of the deck: its body is the
// parapet, its tail ends at the keep's gate, and its neck rises where the
// bridge begins, with the head over the way in.
func (b *carver) bridge() {
	const step = 0.5
	for _, k := range []float64{-1, 1} {
		n := 0
		for v := mountain.BridgeNorth + 1; v <= mountain.BridgeSouth; v += step {
			t := (v - mountain.BridgeNorth) / (mountain.BridgeSouth - mountain.BridgeNorth)
			r := 1.2 + 0.75*math.Sqrt(t)
			u := k * (mountain.BridgeHalf(v) + r - 0.2)
			y := float64(b.p.DeckAt(v)) + 1.0
			b.limb(vec{u, y, v}, vec{u, y, v}, r, r, world.DragonScale)
			// The parapet is as high as a keeper cannot jump, everywhere.
			b.limb(vec{u, y, v}, vec{u, y + 1.6, v}, 0.9, 0.9, world.DragonScale)
			if n%6 == 0 { // the spines of its back
				b.limb(vec{u, y + r, v}, vec{u, y + r + 1.4 + 1.6*t, v - 0.8}, 0.75, 0.35, world.DragonHorn)
			}
			n++
		}
		base := float64(b.p.Landing)
		neck := []vec{{k * 6.3, base + 1, 57}, {k * 7.6, base + 3.5, 61}, {k * 9.2, base + 8, 62.5}, {k * 9.6, base + 12.5, 62}, {k * 9.2, base + 14.5, 64}}
		b.head(vec{k * 9, base + 14.6, 65.5}, 1.12)
		for i := range neck[1:] {
			r := 2.5 - 0.1*float64(i)
			b.limb(neck[i], neck[i+1], r, r-0.1, world.DragonScale)
			m := neck[i+1]
			b.limb(vec{m[0], m[1] + 1, m[2] - r}, vec{m[0], m[1] + 2.6, m[2] - r - 2.4}, 0.9, 0.4, world.DragonHorn)
		}
		// A fore leg on the ground, with claws, holds it up.
		b.limb(vec{k * 9, base + 5, 61}, vec{k * 11.6, base + 0.8, 64}, 1.9, 1.4, world.DragonScale)
		for c := -1.0; c <= 1; c++ {
			b.limb(vec{k*11.6 + 1.3*c, base + 0.5, 65}, vec{k*11.6 + 1.8*c, base + 0.3, 67.4}, 0.75, 0.5, world.DragonHorn)
		}
	}
}

// keepFront is the wall of the keep with its gate: a dragon's face, whose
// open jaws are the way in.
func (b *carver) keepFront() {
	y0 := b.p.Yard
	const half = mountain.CourtHalf + 5
	const gate, arch, top = 5.6, 9, 17
	mid := (mountain.FrontNorth + mountain.FrontSouth) / 2
	at := func(u, up, v float64) vec { return vec{u, float64(y0) + up, v} }
	for _, k := range []float64{-1, 1} {
		// The face, before the wall it grows from.
		b.fill(min(k*3.6, k*6.6), max(k*3.6, k*6.6), y0+14, y0+16, mountain.FrontSouth-1, mountain.FrontSouth+1.6, func(float64, int, float64) world.BlockID { return world.DragonEye })
		b.limb(at(k*2.8, 17.6, mountain.FrontSouth+0.4), at(k*8, 18.4, mountain.FrontSouth-0.6), 1.5, 1.2, world.DragonScale) // brow
		b.limb(at(k*6.5, 18, mid), at(k*11, 24, mid-1), 1.9, 1.4, world.DragonHorn)
		b.limb(at(k*11, 24, mid-1), at(k*12, 31, mid+1), 1.4, 0.5, world.DragonHorn)
		b.limb(at(k*1.9, 13.4, mountain.FrontSouth+4), at(k*1.9, 13.8, mountain.FrontSouth+4.4), 1.1, 1.1, world.DragonScale) // nostril
		b.limb(at(k*(gate+1), 0, mountain.FrontSouth+0.6), at(k*(gate+1.3), 10, mountain.FrontSouth+0.6), 1.5, 1.7, world.DragonScale)
		for i, u := range []float64{1.2, 2.9, 4.6} { // the upper teeth hang over the way
			b.limb(at(k*u, 10, mountain.FrontSouth+1.6), at(k*u, 8.3-0.3*float64(i), mountain.FrontSouth+1.6), 0.75, 0.4, world.DragonHorn)
		}
		// The towers.
		cu := k * 16.0
		b.fill(cu-6, cu+6, y0-3, y0+27, mid-6, mid+6, func(u float64, y int, v float64) world.BlockID {
			d, up := math.Hypot(u-cu, v-mid), y-y0
			switch {
			case up < 20 && d < 4.9, up >= 18 && up < 21 && d < 5.7:
				if up >= 9 && up < 13 && v > mid && math.Abs(u-cu) < 0.8 {
					return world.LitWindow
				}
				return b.l.mountainWall(int(u+64), y, int(v+64))
			case up >= 21 && up < 23 && d < 5.7 && d > 4.3 && int(math.Floor(4*math.Atan2(v-mid, u-cu)))%2 == 0:
				return world.MountainBrick
			}
			return world.Air
		})
		for a := range 4 {
			c, s := math.Cos(math.Pi*(0.25+0.5*float64(a))), math.Sin(math.Pi*(0.25+0.5*float64(a)))
			b.limb(at(cu+5*c, 20, mid+5*s), at(cu+3.6*c, 28, mid+3.6*s), 1.1, 0.4, world.DragonHorn)
		}
	}
	// The snout over the gate.
	b.limb(at(-3.2, 12.4, mountain.FrontSouth), at(-2.0, 12.2, mountain.FrontSouth+4.5), 2.2, 1.6, world.DragonScale)
	b.limb(at(3.2, 12.4, mountain.FrontSouth), at(2.0, 12.2, mountain.FrontSouth+4.5), 2.2, 1.6, world.DragonScale)
	b.limb(at(0, 13, mountain.FrontSouth), at(0, 12.4, mountain.FrontSouth+4.7), 2.0, 1.5, world.DragonScale)
	b.fill(-half, half, y0-3, y0+top+2, mountain.FrontNorth, mountain.FrontSouth, func(u float64, y int, v float64) world.BlockID {
		a, up := math.Abs(u), y-y0
		if a < gate && float64(up) < arch+1.5-a*a/20 {
			return world.Air
		}
		high := top - 4
		if a < 9.5 {
			high = top + 2
		}
		if up >= high && (a < 9.5 || up > high || int(math.Floor(u/2))%2 != 0) {
			return world.Air
		}
		if a < gate+2.4 && up < 19 {
			return world.DragonScale
		}
		return b.l.mountainWall(int(u+64), y, int(v+64))
	})
}

// yard walls the courtyard, with the side gates to the vents.
func (b *carver) yard() {
	const wall, high = 2.0, 9
	y0 := b.p.Yard
	inner := mountain.CourtHalf - wall
	b.fill(-mountain.CourtHalf, mountain.CourtHalf, y0, y0+high+3, mountain.CourtNorth, mountain.FrontNorth, func(u float64, y int, v float64) world.BlockID {
		a, up := math.Abs(u), y-y0
		if a < inner && v > mountain.CourtNorth+wall {
			// Buttresses along the walls.
			if n := math.Mod(v+100, 8); a > inner-1.4 && n < 2 && up < 7 {
				return world.MountainBrick
			}
			return world.Air
		}
		along := v
		if a < inner {
			along = u
		}
		if up >= high && (up > high || int(math.Floor(along/2))%2 != 0) {
			return world.Air
		}
		side := math.Abs(v - mountain.SideGate)
		switch {
		case a >= inner && side < 5 && up < 8 && side >= 3.2, a >= inner && side < 5 && (up == 7 || up == 8):
			return world.DragonScale
		case a < inner && a > 5.5 && a < 7.5:
			return world.DragonScale
		case up == high-1:
			return world.MountainBrick
		}
		return b.l.mountainWall(int(u+64), y, int(v+64))
	})
	for _, k := range []float64{-1, 1} { // two horns over each side gate
		for _, s := range []float64{-1, 1} {
			u := k * (mountain.CourtHalf - 1)
			b.limb(vec{u, float64(y0 + 8), mountain.SideGate + 4.2*s}, vec{u, float64(y0 + 13), mountain.SideGate + 2.2*s}, 1.0, 0.4, world.DragonHorn)
		}
	}
}

// stairs lines the way up from the courtyard with posts and rails.
func (b *carver) stairs() {
	for v := -36.0; v > -53; v-- {
		for _, k := range []float64{-1, 1} {
			u := k * 6.2
			y := b.ground(k*4, v)
			tall, id := 2, world.BlockID(world.MountainBrick)
			if post := int(-v) % 5; post == 0 {
				tall, id = 7, world.DragonScale
			}
			b.fill(u-0.5, u+0.5, y-2, y+tall, v, v+0.99, func(float64, int, float64) world.BlockID { return id })
			if tall == 7 {
				b.limb(vec{u, float64(y + 7), v + 0.5}, vec{u - k*1.2, float64(y + 10), v + 0.5}, 0.8, 0.4, world.DragonHorn)
			}
		}
	}
}

// summitGate is the tall pair of doors at the end of the way, shut, between
// carved wings. It is a landmark: nothing opens it.
func (b *carver) summitGate() {
	y0 := b.p.Summit
	const doors, high = 5.0, 17
	v := mountain.SummitGate
	at := func(u, up, w float64) vec { return vec{u, float64(y0) + up, v + w} }
	b.head(at(0, 24, 1.5), 1.25)
	b.fill(-doors-4, doors+4, y0, y0+24, v-4, v+1, func(u float64, y int, w float64) world.BlockID {
		a, up := math.Abs(u), y-y0
		arch := high - a*a/7
		switch {
		case a < doors && float64(up) < arch:
			if w > v-1.2 {
				return world.Air // the doors stand back in their frame
			}
			if a < 0.6 || up%6 == 4 && a < doors-1 && a > 2 {
				return world.EmberCrack
			}
			return world.SummitDoor
		case a < doors+1.6:
			return world.DragonScale
		case up < 21:
			return b.l.mountainWall(int(u+64), y, int(w+64))
		}
		return world.Air
	})
	for _, k := range []float64{-1, 1} {
		// A wing: the arm, then fingers with stone skin between them.
		root, wrist := at(k*8, 12, 0.6), at(k*13, 25, 0.6)
		tips := []vec{at(k*21, 31, 0.4), at(k*24, 22, 0.4), at(k*23, 13, 0.4), at(k*17, 6, 0.4)}
		b.limb(root, wrist, 1.5, 1.2, world.DragonScale)
		b.limb(wrist, vec{wrist[0] + k, wrist[1] + 4, wrist[2]}, 0.9, 0.4, world.DragonHorn)
		for i, tip := range tips {
			b.limb(wrist, tip, 1.0, 0.6, world.DragonHorn)
			if i > 0 {
				b.skin(wrist, tips[i-1], tip)
			}
		}
		b.skin(wrist, tips[len(tips)-1], root)
	}
}

// backWings joins the wings to the cliff they are carved in: rock fills what
// is under them, and lifts hollows behind the wings, rails and battlement
// until a keeper can jump out.
func (b *carver) backWings() {
	const wide, v0, v1, jump = 65, -10, 34, 2
	x0, z0 := int(b.p.X)-wide, int(b.p.Z+mountain.SummitGate)+v0
	var top [2*wide + 1][v1 - v0 + 1]int // the first free block over the rock and the wings
	raise := func(i, j, y int) {
		x, z := x0+i, z0+j
		c := b.p.At(float64(x)+0.5, float64(z)+0.5)
		for k := c.Ground; k < y; k++ {
			b.put(x, k, z, b.l.mountainRock(c, k))
		}
		top[i][j] = y
	}
	for i := range top {
		for j := range top[i] {
			ground := b.p.At(float64(x0+i)+0.5, float64(z0+j)+0.5).Ground
			if ground == 0 {
				continue
			}
			y := ground
			for k := ground; k < min(b.p.Summit+40, world.WorldSizeY); k++ {
				if b.w.At(x0+i, k, z0+j).Solid() {
					y = k + 1
				}
			}
			top[i][j] = y
			if ground > b.p.Summit && j+v0 <= 4 && i >= wide-27 && i <= wide+27 {
				raise(i, j, y)
			}
		}
	}
	// Trace exits from the ways, sites and edges, lowest first. Two
	// adjacent hollows cannot serve as each other's only exit.
	var done [len(top)][len(top[0])]bool
	var queue [world.WorldSizeY][][2]int
	for i := range top {
		for j, y := range top[i] {
			if y == 0 {
				continue
			}
			fx, fz := float64(x0+i)+0.5, float64(z0+j)+0.5
			walk, _, _ := b.p.WalkDist(fx, fz)
			if i == 0 || j == 0 || i == len(top)-1 || j == len(top[i])-1 || walk <= 0 || b.p.SiteDist(fx, fz) <= 0 {
				done[i][j] = true
				queue[y] = append(queue[y], [2]int{i, j})
			}
		}
	}
	for y := 1; y < len(queue); {
		if len(queue[y]) == 0 {
			y++
			continue
		}
		at := queue[y][0]
		queue[y] = queue[y][1:]
		next := y
		for _, d := range [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			i, j := at[0]+d[0], at[1]+d[1]
			if i < 0 || j < 0 || i >= len(top) || j >= len(top[i]) || done[i][j] || top[i][j] == 0 {
				continue
			}
			h := max(top[i][j], y-jump)
			done[i][j] = true
			if h > top[i][j] {
				raise(i, j, h)
			}
			queue[h] = append(queue[h], [2]int{i, j})
			next = min(next, h)
		}
		y = next
	}
}

// battlement walls the terrace of the gargoyles, but for the ways to it.
func (b *carver) battlement() {
	y0 := b.p.Summit
	for _, s := range b.p.Sites {
		if s.Role != mountain.Wall {
			continue
		}
		around(s.X, s.Z, s.Radius+2.4, func(x, z int, d float64) {
			fx, fz := float64(x)+0.5, float64(z)+0.5
			if walk, _, _ := b.p.WalkDist(fx, fz); d < s.Radius+0.8 || walk < 1 {
				return
			}
			high := 4
			if int(math.Floor(math.Atan2(fz-s.Z, fx-s.X)*s.Radius/2.2))%2 == 0 {
				high = 6
			}
			for y := b.p.At(fx, fz).Ground; y < y0+high; y++ {
				b.put(x, y, z, b.l.mountainWall(x, y, z))
			}
		})
	}
}

// skin is a wing's skin between two of its bones, hollowed at its hem.
func (b *carver) skin(from, a, c vec) {
	const n = 40
	for i := range n + 1 {
		s := float64(i) / n
		hem := 1 - 0.22*math.Sin(math.Pi*s)
		to := vec{}
		for j := range to {
			to[j] = from[j] + (a[j]+(c[j]-a[j])*s-from[j])*hem
		}
		b.limb(from, to, 0.6, 0.6, world.MountainBrick)
	}
}

// cone is a small vent: a cone of basalt with embers in its throat.
func (b *carver) cone(q mountain.Prop) {
	base := b.p.At(q.X, q.Z).Ground
	around(q.X, q.Z, q.Radius, func(x, z int, d float64) {
		tall := int(math.Ceil(q.High * math.Pow(1-d/(q.Radius+0.6), 0.8) * (0.85 + 0.3*hash(x, z, b.l.Seed+251))))
		throat := d < max(0.75, q.Radius*0.36)
		if throat {
			tall = int(math.Ceil(q.High * mountain.Throat))
		}
		for y := b.p.At(float64(x)+0.5, float64(z)+0.5).Ground; y < base+tall; y++ {
			id := world.BlockID(world.Basalt)
			switch {
			case throat && y == base+tall-1:
				id = world.EmberVent
			case hash(x+y*7, z, b.l.Seed+252) > 0.72:
				id = world.EmberCrack
			case hash(x+y*7, z, b.l.Seed+253) > 0.7:
				id = world.BasaltPale
			}
			b.put(x, y, z, id)
		}
	})
}

// brazier is a fire bowl on a post.
func (b *carver) brazier(q mountain.Prop) {
	u, v := q.X-b.p.X, q.Z-b.p.Z
	y := b.ground(u, v)
	x, z := int(math.Floor(q.X)), int(math.Floor(q.Z))
	for i := range int(q.High) {
		b.put(x, y+i, z, world.DragonScale)
	}
	b.put(x, y+int(q.High), z, world.FireBowl)
	for _, d := range [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
		b.put(x+d[0], y+int(q.High), z+d[1], world.DragonHorn)
	}
}

// gargoyle is a stone gargoyle that sits on a block and looks over the
// terrace.
func (b *carver) gargoyle(q mountain.Prop) {
	u, v := q.X-b.p.X, q.Z-b.p.Z
	y := b.ground(43, -45)
	b.fill(u-1.6, u+1.6, y-2, y+int(q.High), v-1.6, v+1.6, func(cu float64, cy int, cv float64) world.BlockID {
		return b.l.mountainWall(int(cu+64), cy, int(cv+64))
	})
	top := float64(y) + q.High
	dx, dz := float64(q.DX), float64(q.DZ)
	at := func(on, side, up float64) vec { return vec{u + on*dx - side*dz, top + up, v + on*dz + side*dx} }
	for _, k := range []float64{-1, 1} {
		b.limb(at(1.2, k*0.6, 4.6), at(1.4, k*0.6, 4.7), 0.45, 0.45, world.DragonEye)
		b.limb(at(-0.2, k*0.8, 5), at(-0.9, k*1.6, 7), 0.6, 0.4, world.DragonHorn)
		b.limb(at(-0.8, k*1.0, 2.5), at(-1.6, k*3.4, 5.6), 0.9, 0.6, world.BasaltPale) // wings half open
		b.limb(at(-1.6, k*3.4, 5.6), at(-1.4, k*3.6, 1.8), 0.7, 0.5, world.BasaltPale)
		b.limb(at(1.0, k*1.0, 0.3), at(1.6, k*1.0, 0.3), 0.7, 0.7, world.BasaltPale)
	}
	b.limb(at(-0.4, 0, 0.6), at(0.2, 0, 2.6), 1.6, 1.2, world.BasaltPale)
	b.limb(at(0.4, 0, 4.2), at(0.9, 0, 4.2), 1.2, 1.0, world.BasaltPale)
}

// tufts stands dry tufts on the ash.
func (b *carver) tufts() {
	x0, z0, x1, z1 := bounds(b.g, b.p.Hexes)
	for x := x0; x < x1; x++ {
		for z := z0; z < z1; z++ {
			fx, fz := float64(x)+0.5, float64(z)+0.5
			if !b.p.In(fx, fz) || b.p.At(fx, fz).Is != mountain.Ash {
				continue
			}
			y := b.p.At(fx, fz).Floor
			if b.w.At(x, y-1, z) == world.AshEarth && hash(x, z, b.l.Seed+254) < 0.05*valueNoise(fx/9, fz/9, b.l.Seed+255)*2 {
				b.put(x, y, z, world.AshTuft)
			}
		}
	}
}
