package dress

import (
	"github.com/TysonLabs/emberkeep/internal/detail"
	"github.com/TysonLabs/emberkeep/internal/keep"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// The shapes of the Keep's outside, worked out from the plan as
// internal/keep lays them (shape.go, look.go, ground.go). They are copies,
// because that package does not export them: a change there must be made
// here, and TestTheKeepsOutsideKnowsItsBlocks finds the one that is not.

// Sizes of internal/keep's look, in blocks.
const (
	keepExtButtressWide = 4
	keepExtButtressDeep = 6
	keepExtSlitEvery    = 14
	keepExtSlitTall     = 5
	keepExtSlitFrom     = 10
	keepExtFinialHigh   = 3
	keepExtCapDeep      = 3 // a pedestal's cap
	keepExtDeck         = 2
	keepExtEaves        = 2
	keepExtPlinth       = 4
)

// keepExtSketch is the layout while it is made: the entries of every
// column within reach of the Keep's middle, the last laid first.
type keepExtSketch struct {
	head    []int32
	entries []keepExtEntry
	next    []int32
	things  []keepExtHeld
}

type keepExtHeld struct {
	block [3]int
	keepExtThing
}

const keepExtReach = 320

func (s *keepExtSketch) lay(x, z int, e keepExtEntry) {
	if e.y1 <= e.y0 || x < -keepExtReach || x >= keepExtReach || z < -keepExtReach || z >= keepExtReach {
		return
	}
	i := (z+keepExtReach)*2*keepExtReach + x + keepExtReach
	s.entries = append(s.entries, e)
	s.next = append(s.next, s.head[i])
	s.head[i] = int32(len(s.entries))
}

// keepExtMake gives the places of the Keep's outside: two for each
// column of the world's chunks it stands in (keepExtNear).
func keepExtMake(site detail.Site) []detail.Place {
	if site.Plan == nil {
		return nil
	}
	k := &keepExt{plan: site.Plan, ox: site.X, oy: site.Y, oz: site.Z, towers: site.Plan.Towers, statues: site.Plan.Statues}
	s := &keepExtSketch{head: make([]int32, 4*keepExtReach*keepExtReach)}
	k.layout(s)
	k.maskHalls(s, site)
	return k.tiles(s)
}

// layout lays every part, in the order of keep.Plan.spans.
func (k *keepExt) layout(s *keepExtSketch) {
	for i, w := range k.plan.Walls {
		k.walls = append(k.walls, keepExtWallOf(w))
		k.walls[i].lay(s, int16(i))
	}
	for _, h := range k.plan.Halls {
		if h.Name == "great hall" {
			k.hall = h
			k.layHall(s)
		}
	}
	for i := range k.towers {
		k.layTower(s, int16(i))
	}
	for i := range k.plan.Ramps {
		k.layRamp(s, &k.plan.Ramps[i])
	}
	for i := range k.statues {
		k.layStatue(s, int16(i))
	}
	k.layPanels(s)
	k.layThings(s)
}

// maskHalls leaves the ward's stone halls their own blocks: a back corner
// of the library and of the chapel stands in the middle ward's wall.
func (k *keepExt) maskHalls(s *keepExtSketch, site detail.Site) {
	for _, p := range fourhallsOf(site) {
		h := p.(*fourhalls)
		for x := h.lo[0]; x < h.lo[0]+h.size[0]; x++ {
			for z := h.lo[2]; z < h.lo[2]+h.size[2]; z++ {
				for y := h.lo[1]; y < h.lo[1]+h.size[1]; y++ {
					px, py, pz := x+h.g.ox-k.ox, y+h.g.oy-k.oy, z+h.g.oz-k.oz
					if h.at(x, y, z).role != fourhallsNone && s.has(px, pz, py, py+1) {
						s.lay(px, pz, keepExtEntry{y0: int16(py), y1: int16(py + 1)})
					}
				}
			}
		}
	}
}

// tiles cuts the layout into places.
func (k *keepExt) tiles(s *keepExtSketch) []detail.Place {
	held := map[[2]int][]keepExtHeld{}
	tileOf := func(x, z int) [2]int { return [2]int{fdiv(k.ox+x, keepExtSide), fdiv(k.oz+z, keepExtSide)} }
	for _, h := range s.things {
		c := tileOf(h.block[0], h.block[2])
		held[c] = append(held[c], h)
	}
	var out []detail.Place
	a, b := tileOf(-keepExtReach, -keepExtReach), tileOf(keepExtReach-1, keepExtReach-1)
	for cz := a[1]; cz <= b[1]; cz++ {
		for cx := a[0]; cx <= b[0]; cx++ {
			t := &keepExtTile{k: k, tx: cx*keepExtSide - k.ox, tz: cz*keepExtSide - k.oz}
			y0, y1 := 1<<20, -1<<20
			for i := 0; i < keepExtSide*keepExtSide; i++ {
				t.first[i] = int32(len(t.entries))
				x, z := t.tx+i%keepExtSide, t.tz+i/keepExtSide
				if x < -keepExtReach || x >= keepExtReach || z < -keepExtReach || z >= keepExtReach {
					continue
				}
				for n := s.head[(z+keepExtReach)*2*keepExtReach+x+keepExtReach]; n > 0; n = s.next[n-1] {
					e := s.entries[n-1]
					t.entries = append(t.entries, e)
					if e.kind != keepExtMask {
						y0, y1 = min(y0, int(e.y0)), max(y1, int(e.y1))
					}
				}
			}
			t.first[keepExtSide*keepExtSide] = int32(len(t.entries))
			for _, h := range held[[2]int{cx, cz}] {
				if t.things == nil {
					t.things = map[[3]int16][]keepExtThing{}
				}
				p := [3]int16{int16(h.block[0]), int16(h.block[1]), int16(h.block[2])}
				t.things[p] = append(t.things[p], h.keepExtThing)
				i := (h.block[2]-t.tz)*keepExtSide + h.block[0] - t.tx
				t.hung[i>>6] |= 1 << (i & 63)
				y0, y1 = min(y0, h.block[1]), max(y1, h.block[1]+1)
			}
			if y1 <= y0 {
				continue
			}
			t.lo = [3]int{cx * keepExtSide, k.oy + y0, cz * keepExtSide}
			t.hi = [3]int{t.lo[0] + keepExtSide, k.oy + y1, t.lo[2] + keepExtSide}
			out = append(out, t, keepExtNear{t})
		}
	}
	return out
}

func keepExtWithin(dx, dz, r int) bool { return dx*dx+dz*dz <= r*r }

// keepExtSqrt is the whole square root of v, rounded down.
func keepExtSqrt(v int64) int64 {
	if v <= 0 {
		return 0
	}
	r := v
	for n := (r + 1) / 2; n < r; n = (r + v/r) / 2 {
		r = n
	}
	return r
}

// keepExtSeg is a stretch of a wall, in half blocks.
type keepExtSeg struct{ ax, az, bx, bz int }

func (s keepExtSeg) near(px, pz int) (d2, t, l2 int64) {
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
	return (cross*cross + l2 - 1) / l2, t, l2
}

func (s keepExtSeg) along(px, pz int) int64 {
	return int64(px-s.ax)*int64(s.bx-s.ax) + int64(pz-s.az)*int64(s.bz-s.az)
}

func (s keepExtSeg) outside(px, pz int) bool {
	ex, ez := int64(s.bx-s.ax), int64(s.bz-s.az)
	side := ex*int64(pz-s.az) - ez*int64(px-s.ax)
	middle := ex*int64(-s.az) - ez*int64(-s.ax)
	return side > 0 && middle < 0 || side < 0 && middle > 0
}

func keepExtFromMiddle(t, l2 int64) int {
	d := 2*t - l2
	if d < 0 {
		d = -d
	}
	return int(d / (2 * max(keepExtSqrt(l2), 1)))
}

// keepExtWall is a wall of the plan with its stretches and its gates.
type keepExtWall struct {
	keep.Wall
	segs  []keepExtSeg
	gates []keepExtWallGate
}

type keepExtWallGate struct {
	seg           int
	t             int64
	width, height int
	at            [2]int
}

func keepExtWallOf(w keep.Wall) keepExtWall {
	out := keepExtWall{Wall: w}
	for i, a := range w.Points {
		if b := w.Points[(i+1)%len(w.Points)]; !w.Open || i+1 < len(w.Points) {
			out.segs = append(out.segs, keepExtSeg{2 * a[0], 2 * a[1], 2 * b[0], 2 * b[1]})
		}
	}
	for _, g := range w.Gates {
		for i, s := range out.segs {
			if d2, t, _ := s.near(2*g.At[0], 2*g.At[1]); d2 <= 1 {
				out.gates = append(out.gates, keepExtWallGate{i, t, g.Width, g.Height, g.At})
			}
		}
	}
	return out
}

// slits reports whether the wall has arrow slits.
func (w *keepExtWall) slits() bool { return w.Walk > 0 && w.Thickness >= 6 && w.Height > 20 }

// lay lays the wall's columns (keep.Wall.spans).
func (w *keepExtWall) lay(s *keepExtSketch, index int16) {
	x0, z0, x1, z1 := w.Points[0][0], w.Points[0][1], w.Points[0][0], w.Points[0][1]
	for _, a := range w.Points {
		x0, z0, x1, z1 = min(x0, a[0]), min(z0, a[1]), max(x1, a[0]), max(z1, a[1])
	}
	pad := w.Thickness
	if w.Buttress > 0 {
		pad += keepExtButtressDeep
	}
	half, walk := int64(w.Thickness), int64(w.Walk)
	outer := half + 2*keepExtButtressDeep
	wide, deep := x1-x0+2*pad+1, z1-z0+2*pad+1
	cols := make([]keepExtEntry, wide*deep)
	at := func(x, z int) *keepExtEntry {
		if x < x0-pad || x > x1+pad || z < z0-pad || z > z1+pad {
			return nil
		}
		return &cols[(z-z0+pad)*wide+x-x0+pad]
	}
	for z := z0 - pad; z <= z1+pad; z++ {
		for x := x0 - pad; x <= x1+pad; x++ {
			px, pz := 2*x+1, 2*z+1
			bestD, bt, l2, best := int64(-1), int64(0), int64(0), -1
			for i, g := range w.segs {
				// A stretch whose box is far from the column cannot be
				// the nearest that matters.
				if px < min(g.ax, g.bx)-2*pad || px > max(g.ax, g.bx)+2*pad || pz < min(g.az, g.bz)-2*pad || pz > max(g.az, g.bz)+2*pad {
					continue
				}
				d2, t, sl2 := g.near(px, pz)
				if bestD < 0 || d2 < bestD || d2 == bestD && keepExtFromMiddle(t, sl2) < keepExtFromMiddle(bt, l2) {
					bestD, bt, l2, best = d2, t, sl2, i
				}
			}
			if best < 0 || bestD > outer*outer {
				continue
			}
			if w.Open {
				last := w.segs[len(w.segs)-1]
				if best == 0 && w.segs[0].along(px, pz) < 0 || best == len(w.segs)-1 && last.beyond(px, pz) {
					continue
				}
			}
			along := keepExtFromMiddle(bt, l2) / 2
			e := at(x, z)
			if bestD > half*half {
				if w.Buttress == 0 || !w.segs[best].outside(px, pz) || along%w.Buttress >= keepExtButtressWide || w.nearGate(best, bt, l2) {
					continue
				}
				out2 := keepExtSqrt(bestD) - half
				hi, lo := w.Height-6, w.Height/3
				*e = keepExtEntry{y0: 0, y1: int16(hi - int(int64(hi-lo)*out2/int64(2*keepExtButtressDeep))), kind: keepExtButtress, i: index, a: int16(along % w.Buttress), b: int16(out2)}
				continue
			}
			*e = keepExtEntry{y0: 0, y1: int16(w.Height), kind: keepExtWallKind, i: index, a: int16(along)}
			if bestD > (half-2)*(half-2) {
				e.flags |= keepExtFace
			}
			if w.segs[best].outside(px, pz) {
				e.flags |= keepExtOuter
			}
			if w.slits() && along%12 == 6 && bestD > (half-4)*(half-4) {
				e.flags |= keepExtSlit
			}
			if w.Crenel > 0 && bestD > walk*walk && (along/w.Crenel)%2 == 0 {
				e.flags |= keepExtMerlon
				e.y1 += int16(w.Crenel)
			}
			if w.Walk > 0 && bestD <= max(walk-2, 2)*max(walk-2, 2) {
				e.flags |= keepExtWalk
			}
			for _, g := range w.gates {
				d2, t, gl2 := w.segs[g.seg].near(px, pz)
				if d := t - g.t; d2 == bestD && d*d < int64(g.width)*int64(g.width)*gl2 {
					e.flags |= keepExtGate
					e.b = int16(g.height)
				}
			}
		}
	}
	for z := z0 - pad; z <= z1+pad; z++ {
		for x := x0 - pad; x <= x1+pad; x++ {
			e := at(x, z)
			if e.y1 == 0 {
				continue
			}
			for i, side := range walls {
				n := detail.Sides[side].Normal
				if o := at(x+n[0], z+n[2]); o != nil {
					if o.flags&keepExtSlit != 0 && e.flags&keepExtSlit == 0 {
						e.hole |= 1 << i
					}
					if o.flags&keepExtGate != 0 && e.flags&keepExtGate == 0 {
						e.gate |= 1 << i
						e.b = o.b
					}
				}
			}
			f := *e
			f.y0 += int16(w.Base)
			f.y1 += int16(w.Base)
			s.lay(x, z, f)
		}
	}
}

// beyond reports whether a point is past the stretch's end.
func (s keepExtSeg) beyond(px, pz int) bool {
	vx, vz := int64(s.bx-s.ax), int64(s.bz-s.az)
	return s.along(px, pz) > vx*vx+vz*vz
}

func (w *keepExtWall) nearGate(i int, t, l2 int64) bool {
	for _, g := range w.gates {
		if d, m := t-g.t, int64(g.width+16); g.seg == i && d*d < m*m*l2 {
			return true
		}
	}
	return false
}

// keepExtSlitWay is slitWay of internal/keep.
func keepExtSlitWay(dx, dz int) bool {
	ax, az := iabs(dx), iabs(dz)
	return ax <= 1 || az <= 1 || iabs(ax-az) <= 2
}

// keepExtMirrored is mirrored of internal/keep.
func keepExtMirrored(u, c int) int { return keepExtMx(u) / c }

// layTower lays a tower's columns (keep.Tower.spans), as they stand over
// the plan's zero.
func (k *keepExt) layTower(s *keepExtSketch, index int16) {
	t := &k.towers[index]
	r, in := 2*t.Radius, 2*(t.Radius-t.Wall)
	big := t.Radius
	if t.Roof == keep.RoofCone {
		big += keepExtEaves
	}
	base := int16(t.Base)
	slits := t.Radius >= 8
	slit := func(dx, dz int) bool {
		return slits && keepExtWithin(dx, dz, r) && !keepExtWithin(dx, dz, r-4) && keepExtSlitWay(dx, dz)
	}
	door := func(dx, dz int) int {
		if keepExtWithin(dx, dz, in) || !keepExtWithin(dx, dz, r) {
			return 0
		}
		for _, d := range t.Doors {
			fx, fz := keepExtFacing(d.Way)
			if dx*fx+dz*fz > 0 && iabs(dx*fz+dz*fx) < d.Width && d.Y == 0 {
				return d.Height
			}
		}
		return 0
	}
	for x := t.At[0] - big; x < t.At[0]+big; x++ {
		for z := t.At[1] - big; z < t.At[1]+big; z++ {
			dx, dz := 2*(x-t.At[0])+1, 2*(z-t.At[1])+1
			if t.Roof == keep.RoofCone {
				d := int(keepExtSqrt(int64(dx*dx + dz*dz)))
				if rise := t.RoofHeight * (2*big - d) / (2 * big); rise > 0 {
					e := keepExtEntry{y0: base + int16(t.Height), y1: base + int16(t.Height+rise), kind: keepExtCone, i: index, a: int16(t.Height + rise), b: int16(t.RoofHeight)}
					if iabs(dx) == 1 && iabs(dz) == 1 {
						e.flags |= keepExtFinial
						e.y1 += keepExtFinialHigh
					}
					s.lay(x, z, e)
				}
			}
			if !keepExtWithin(dx, dz, r) {
				continue
			}
			foot := base + int16(min(t.Foot, 0))
			e := keepExtEntry{y0: foot, y1: base + int16(t.Height), i: index, a: int16(dx), b: int16(dz)}
			if !keepExtWithin(dx, dz, r-2) {
				e.kind = keepExtTower
				if slit(dx, dz) {
					e.flags |= keepExtSlit
				}
				h := door(dx, dz)
				if h > 0 {
					e.flags |= keepExtDoor
				}
				for i, side := range walls {
					n := detail.Sides[side].Normal
					nx, nz := dx+2*n[0], dz+2*n[2]
					if slit(nx, nz) && !slit(dx, dz) {
						e.hole |= 1 << i
					}
					if h == 0 && door(nx, nz) > 0 {
						e.gate |= 1 << i
					}
				}
			}
			s.lay(x, z, e)
			if t.Roof != keep.RoofCone && t.Crenel > 0 && !keepExtWithin(dx, dz, in) && (keepExtMirrored(x-t.At[0], t.Crenel)+keepExtMirrored(z-t.At[1], t.Crenel))%2 == 0 {
				s.lay(x, z, keepExtEntry{y0: base + int16(t.Height), y1: base + int16(t.Height+t.Crenel), kind: keepExtMerlons, i: index, a: int16(dx), b: int16(dz)})
			}
		}
	}
	if t.Turrets == 4 {
		k.layTurrets(s, index)
	}
	if t.Roof == keep.RoofBrazier {
		cr := max(t.Radius/3, 2)
		for x := t.At[0] - cr - 1; x < t.At[0]+cr+1; x++ {
			for z := t.At[1] - cr - 1; z < t.At[1]+cr+1; z++ {
				dx, dz := 2*(x-t.At[0])+1, 2*(z-t.At[1])+1
				if keepExtWithin(dx, dz, 2*cr) || !keepExtWithin(dx, dz, 2*cr+2) {
					continue
				}
				h := 3
				if keepExtSlitWay(dx, dz) {
					h = max(t.Crenel, 3)
				}
				s.lay(x, z, keepExtEntry{y0: base + int16(t.Height), y1: base + int16(t.Height+h), kind: keepExtCrown, i: index, a: int16(dx), b: int16(dz)})
			}
		}
	}
}

func keepExtFacing(way string) (x, z int) {
	switch way {
	case "north":
		return 0, -1
	case "south":
		return 0, 1
	case "west":
		return -1, 0
	}
	return 1, 0
}

// keepExtTurretSize gives a tower's turrets: their radius, how far their
// middles are from the tower's each way, and where they begin and end.
func keepExtTurretSize(t *keep.Tower) (tr, off, foot, rise int) {
	tr = max(3, t.Radius/4)
	return tr, (t.Radius - tr/2) * 7 / 10, t.Height - 2*tr, t.Height + 2*tr
}

// layTurrets is keep.Tower.turrets.
func (k *keepExt) layTurrets(s *keepExtSketch, index int16) {
	t := &k.towers[index]
	base := int16(t.Base)
	tr, off, foot, rise := keepExtTurretSize(t)
	cone := 5*tr + 4
	for _, w := range [4][2]int{{-1, -1}, {1, -1}, {-1, 1}, {1, 1}} {
		cx, cz := t.At[0]+w[0]*off, t.At[1]+w[1]*off
		for x := cx - tr - 1; x < cx+tr+1; x++ {
			for z := cz - tr - 1; z < cz+tr+1; z++ {
				dx, dz := 2*(x-cx)+1, 2*(z-cz)+1
				d := int(keepExtSqrt(int64(dx*dx + dz*dz)))
				if d < 2*(tr+1) {
					if h := cone * (2*(tr+1) - d) / (2 * (tr + 1)); h > 0 {
						e := keepExtEntry{y0: base + int16(rise), y1: base + int16(rise+h), kind: keepExtCone, i: index, a: int16(rise + h), b: int16(cone)}
						if iabs(dx) == 1 && iabs(dz) == 1 {
							e.flags |= keepExtFinial
							e.y1 += keepExtFinialHigh
						}
						s.lay(x, z, e)
					}
				}
				if keepExtWithin(dx, dz, 2*tr) {
					s.lay(x, z, keepExtEntry{y0: base + int16(foot+d/2), y1: base + int16(rise), kind: keepExtTurret, i: index, a: int16(dx), b: int16(dz)})
				}
			}
		}
	}
}

// layHall lays the Great Hall's walls and roof (keep.Hall.spans).
func (k *keepExt) layHall(s *keepExtSketch) {
	h := &k.hall
	x0, z0, x1, z1 := h.Min[0], h.Min[1], h.Max[0], h.Max[1]
	base := int16(h.Base)
	for x := x0; x < x1; x++ {
		for z := z0; z < z1; z++ {
			e := keepExtEntry{y0: base, y1: base + int16(h.Height)}
			if x == x0 || x == x1-1 || z == z0 || z == z1-1 {
				e.kind = keepExtHallFace
				d, door := k.hallWindow(x, z)
				e.a = int16(d)
				if door {
					e.flags |= keepExtDoor
				}
			}
			s.lay(x, z, e)
			across, mid, span := 2*z+1, z0+z1, z1-z0
			if rise := (h.Ridge - h.Height) * (span - iabs(across-mid)) / span; rise > 0 {
				s.lay(x, z, keepExtEntry{y0: base + int16(h.Height), y1: base + int16(h.Height+rise), kind: keepExtHallRoof, a: int16(rise)})
			}
		}
	}
}

// hallWindow gives, for a column of the Hall's face, how far it is from
// the middle of the nearest window of its side, in half blocks (999 for
// none near), and whether the doorway is there (keep.Hall.openings).
func (k *keepExt) hallWindow(x, z int) (from int, door bool) {
	h := &k.hall
	from = 999
	try := func(side string, a, lo, hi int) {
		mid, dw := lo+hi, 0
		for _, d := range h.Doors {
			if d.Side == side {
				dw = d.Width
				door = door || iabs(2*a+1-mid) < d.Width+2
			}
		}
		ww := h.Windows
		for off := 0; mid+off+ww.Width <= 2*(hi-2*h.Wall); off += 2 * ww.Spacing {
			for _, c := range [2]int{mid + off, mid - off} {
				if dw > 0 && iabs(c-mid) < dw+ww.Width+2*h.Wall {
					continue
				}
				from = min(from, iabs(2*a+1-c))
			}
		}
	}
	if z == h.Min[1] {
		try("north", x, h.Min[0], h.Max[0])
	}
	if z == h.Max[1]-1 {
		try("south", x, h.Min[0], h.Max[0])
	}
	if x == h.Min[0] {
		try("west", z, h.Min[1], h.Max[1])
	}
	if x == h.Max[0]-1 {
		try("east", z, h.Min[1], h.Max[1])
	}
	return from, door
}

// layRamp lays the edges of a bridge's arch and of a stair's parapets
// (keep.Ramp.spans), and marks the way over them as not ours. The Causeway
// starts at the land's height, which the plan does not know: its arches
// are found from the blocks (role).
func (k *keepExt) layRamp(s *keepExtSketch, m *keep.Ramp) {
	ax, az, bx, bz := 2*m.From[0], 2*m.From[2], 2*m.To[0], 2*m.To[2]
	vx, vz := int64(bx-ax), int64(bz-az)
	l2 := vx*vx + vz*vz
	half := int64(m.Width)
	in := half - 2
	y0, y1 := m.From[1], m.To[1]
	for x := min(m.From[0], m.To[0]) - m.Width; x < max(m.From[0], m.To[0])+m.Width; x++ {
		for z := min(m.From[2], m.To[2]) - m.Width; z < max(m.From[2], m.To[2])+m.Width; z++ {
			wx, wz := int64(2*x+1-ax), int64(2*z+1-az)
			t := wx*vx + wz*vz
			if t < 0 || t > l2 {
				continue
			}
			c := wx*vz - wz*vx
			d2 := (c*c + l2 - 1) / l2
			if d2 > half*half {
				continue
			}
			edge := d2 > in*in
			f := y0 + int(keepExtFloor(int64(y1-y0)*t, l2))
			switch {
			case m.Land != "":
				if edge {
					s.lay(x, z, keepExtEntry{y0: int16(m.Down), y1: int16(max(y0, y1)), kind: keepExtRing, a: 1})
				}
			case m.Under == keep.UnderArch:
				u := 2*t - l2
				low := f - keepExtDeck - int(int64(m.Depth-keepExtDeck)*u*u/(l2*l2))
				s.lay(x, z, keepExtEntry{y0: int16(low), y1: int16(f + m.Clear)})
				if edge {
					s.lay(x, z, keepExtEntry{y0: int16(low), y1: int16(low + 1), kind: keepExtRing})
				}
			case m.Under == keep.UnderFill && edge:
				s.lay(x, z, keepExtEntry{y0: int16(f), y1: int16(f + m.Parapet), kind: keepExtParapet})
			case m.Covered:
				s.lay(x, z, keepExtEntry{y0: int16(f - keepExtDeck), y1: int16(f + m.Clear + keepExtDeck)})
			}
		}
	}
}

func keepExtFloor(a, b int64) int64 {
	q := a / b
	if a%b != 0 && (a < 0) != (b < 0) {
		q--
	}
	return q
}

// layStatue lays a statue's columns: the figure, and the pedestal of a
// guardian (the first giant's stands in the yard, and is the yard's). The
// box of a guardian's figure reaches over the lower gatehouse: a column
// that has something of the Keep at that height already keeps it.
func (k *keepExt) layStatue(s *keepExtSketch, index int16) {
	t := &k.statues[index]
	r := max(t.Height*300/1000+2, t.Width/2+1)
	for x := t.At[0] - r; x < t.At[0]+r; x++ {
		for z := t.At[1] - r; z < t.At[1]+r; z++ {
			px, pz := 2*(x-t.At[0])+1, 2*(z-t.At[1])+1
			if s.has(x, z, t.Base, t.Base+t.Height) {
				continue
			}
			e := keepExtEntry{y0: int16(t.Base), y1: int16(t.Base + t.Height), kind: keepExtFigure, i: index, a: int16(px), b: int16(pz)}
			s.lay(x, z, e)
			if t.Pose == keep.PoseFlame || iabs(px) >= t.Width || iabs(pz) >= t.Width {
				continue
			}
			e.kind = keepExtPedestal
			e.y0, e.y1 = int16(t.Pedestal), int16(t.Base)
			s.lay(x, z, e)
		}
	}
}

// has reports whether anything is laid in a column from y0 up to y1.
func (s *keepExtSketch) has(x, z, y0, y1 int) bool {
	for n := s.head[(z+keepExtReach)*2*keepExtReach+x+keepExtReach]; n > 0; n = s.next[n-1] {
		if e := &s.entries[n-1]; int(e.y0) < y1 && int(e.y1) > y0 {
			return true
		}
	}
	return false
}

// hold hangs a piece on a block. at is the voxel of the plan its anchor
// goes to.
func (s *keepExtSketch) hold(block [3]int, b world.BlockID, piece string, at [3]int, turn int, mirror bool) {
	s.things = append(s.things, keepExtHeld{block, keepExtThing{piece: piece, at: [3]int32{int32(at[0]), int32(at[1]), int32(at[2])}, turn: uint8(turn & 3), mirror: mirror, block: b}})
}
