package footing

import (
	"math"

	"github.com/TysonLabs/emberkeep/internal/world"
)

// RiserMost is the highest step whose side a shape runs down, in blocks: a
// stair, a slope's step, the edge of a crater. Over a higher one it lies
// on the top and at the foot, and the side is left bare.
const RiserMost = 1.25

// Point is a place on the ground seen from above, x and z.
type Point = [2]float64

// rect is a level part of the ground.
type rect struct{ x0, z0, x1, z1, y float64 }

// riser is the side of a step: along x at z = at, or along z at x = at,
// from lo to hi. out is the way its low side is, -1 or 1.
type riser struct {
	alongX       bool
	at, from, to float64
	lo, hi       float64
	out          float64
}

// cell is a column of blocks in a patch.
type cell struct {
	h    float64 // its ground, or the height the walk went on at
	on   bool
	rect int32 // its one level part, or -1 for a parted column
	fine int32 // a parted column's place in Patch.fine, or -1
}

// tops is the heights of a parted column, NaN for one with no ground.
type tops [world.Parts * world.Parts]float64

// Patch is the ground of one shape, worked out once: level parts and the
// sides of the steps between them. Shapes drawn on it are cut to it.
type Patch struct {
	walk       Walk
	x0, z0     int // the first column
	nx, nz     int
	cells      []cell
	fine       []tops
	rects      []rect
	risers     []riser
	seen       []uint32 // the last cut that took each rect
	cut        uint32
	bufA, bufB []Point
	out        [][3]float64
}

// Lay works out the ground of a shape with its middle at a place, over
// all the columns from lo to hi, x and z in blocks.
func Lay(w *world.World, at [3]float64, lo, hi Point) *Patch { return LayOver(w, at, lo, hi, nil) }

// LayOver is Lay over ground that is drawn higher than it is: the blocks
// for which whole is true, if it is not nil, lie under the shape as if
// nothing were carved out of them. Which columns are ground stays as it is.
func LayOver(w *world.World, at [3]float64, lo, hi Point, whole func(block [3]int) bool) *Patch {
	p := &Patch{walk: From(w, at)}
	if !p.walk.on {
		return p
	}
	low := func(v float64, mid int) int { return max(mid-farthest, min(mid, int(math.Floor(v)))) }
	high := func(v float64, mid int) int { return min(mid+farthest, max(mid, int(math.Floor(v)))) }
	mid := p.walk.mid
	p.x0, p.z0 = low(lo[0], mid[0]), low(lo[1], mid[1])
	p.nx, p.nz = high(hi[0], mid[0])-p.x0+1, high(hi[1], mid[1])-p.z0+1
	p.cells = make([]cell, p.nx*p.nz)
	p.columns()
	if whole != nil {
		p.fill(whole)
	}
	p.join()
	p.steps()
	p.seen = make([]uint32, len(p.rects))
	return p
}

// cellAt gives a column of the patch, or nil outside it.
func (p *Patch) cellAt(x, z int) *cell {
	x, z = x-p.x0, z-p.z0
	if x < 0 || z < 0 || x >= p.nx || z >= p.nz {
		return nil
	}
	return &p.cells[z*p.nx+x]
}

// columns walks out from the middle, ring by ring, so the column a walk
// comes from is always known.
func (p *Patch) columns() {
	w, mid := p.walk.w, p.walk.mid
	visit := func(dx, dz int) {
		x, z := mid[0]+dx, mid[1]+dz
		c := p.cellAt(x, z)
		if c == nil {
			return
		}
		*c = cell{h: p.walk.h, rect: -1, fine: -1}
		from := p.walk.h
		if dx != 0 || dz != 0 {
			bx, bz := toward(dx, dz)
			from = p.cellAt(mid[0]+bx, mid[1]+bz).h
			c.h = from
		}
		h, y, ok := step(w, x, z, from)
		if !ok || p.walk.steep(h, dx, dz) {
			return
		}
		c.h, c.on = h, true
		if part := w.PartAt(x, y, z); part != nil && !level(part) {
			c.fine = int32(len(p.fine))
			p.fine = append(p.fine, columnTops(w, x, y, z, h))
		}
	}
	reach := max(mid[0]-p.x0, p.x0+p.nx-1-mid[0], mid[1]-p.z0, p.z0+p.nz-1-mid[1])
	visit(0, 0)
	for r := 1; r <= reach; r++ {
		for i := -r; i <= r; i++ {
			visit(i, -r)
			visit(i, r)
			if i != -r && i != r {
				visit(-r, i)
				visit(r, i)
			}
		}
	}
}

// fill takes the columns whose top block is whole as high as that block.
func (p *Patch) fill(whole func(block [3]int) bool) {
	for i := range p.cells {
		c := &p.cells[i]
		if top := math.Ceil(c.h); c.on && whole([3]int{p.x0 + i%p.nx, int(top) - 1, p.z0 + i/p.nx}) {
			c.h, c.fine = top, -1
		}
	}
}

// level says whether all of a parted block's columns are as high.
func level(p *world.Part) bool {
	t := p.Tops()
	for _, v := range t {
		if v != t[0] {
			return false
		}
	}
	return t[0] > 0
}

// columnTops gives the heights of the small columns of a parted block with
// its highest at h. One with no piece in this block goes on down.
func columnTops(w *world.World, x, y, z int, h float64) (out tops) {
	for i := range out {
		out[i] = math.NaN()
	}
	left := len(out)
	for ; left > 0 && y >= 0 && float64(y+1) >= h-Step; y-- {
		b := w.At(x, y, z)
		if !ground(b) {
			continue
		}
		part := w.PartAt(x, y, z)
		var t [world.Parts * world.Parts]uint8
		if part != nil {
			t = part.Tops()
		}
		for i := range out {
			if !math.IsNaN(out[i]) {
				continue
			}
			v := 0.0
			switch {
			case part != nil:
				v = float64(y) + float64(t[i])/world.Parts
			case b.Liquid():
				v = float64(y) + w.WaterHeight(x, y, z)
			default:
				v = float64(y + 1)
			}
			if part != nil && t[i] == 0 || v < h-Step {
				continue
			}
			out[i] = v
			left--
		}
	}
	return out
}

// join makes the level parts: whole columns as high as each other are one,
// row by row, and the small columns of a parted one among themselves.
func (p *Patch) join() {
	whole := func(x, z int, h float64) bool {
		c := &p.cells[z*p.nx+x]
		return c.on && c.fine < 0 && c.rect < 0 && c.h == h
	}
	for z := range p.nz {
		for x := range p.nx {
			c := &p.cells[z*p.nx+x]
			if !c.on || c.rect >= 0 {
				continue
			}
			if c.fine >= 0 {
				p.joinFine(x, z, &p.fine[c.fine])
				continue
			}
			x1, z1 := x+1, z+1
			for x1 < p.nx && whole(x1, z, c.h) {
				x1++
			}
		down:
			for ; z1 < p.nz; z1++ {
				for i := x; i < x1; i++ {
					if !whole(i, z1, c.h) {
						break down
					}
				}
			}
			h, n := c.h, int32(len(p.rects))
			for j := z; j < z1; j++ {
				for i := x; i < x1; i++ {
					p.cells[j*p.nx+i].rect = n
				}
			}
			p.rects = append(p.rects, rect{float64(p.x0 + x), float64(p.z0 + z), float64(p.x0 + x1), float64(p.z0 + z1), h})
		}
	}
}

func (p *Patch) joinFine(x, z int, t *tops) {
	const n = world.Parts
	var done [n * n]bool
	first := int32(len(p.rects))
	for sz := range n {
		for sx := range n {
			h := t[sz*n+sx]
			if done[sz*n+sx] || math.IsNaN(h) {
				continue
			}
			free := func(i, j int) bool { return !done[j*n+i] && t[j*n+i] == h }
			ex, ez := sx+1, sz+1
			for ex < n && free(ex, sz) {
				ex++
			}
		down:
			for ; ez < n; ez++ {
				for i := sx; i < ex; i++ {
					if !free(i, ez) {
						break down
					}
				}
			}
			for j := sz; j < ez; j++ {
				for i := sx; i < ex; i++ {
					done[j*n+i] = true
				}
			}
			bx, bz := float64(p.x0+x), float64(p.z0+z)
			p.rects = append(p.rects, rect{bx + float64(sx)/n, bz + float64(sz)/n, bx + float64(ex)/n, bz + float64(ez)/n, h})
		}
	}
	// The parts of one column are together: rect is the first of them.
	p.cells[z*p.nx+x].rect = first
}

// small gives the height of a small column, NaN for one off the ground.
func (p *Patch) small(x, z int) float64 {
	const n = world.Parts
	c := p.cellAt(p.x0+x/n, p.z0+z/n)
	if x < 0 || z < 0 || c == nil || !c.on {
		return math.NaN()
	}
	if c.fine < 0 {
		return c.h
	}
	return p.fine[c.fine][z%n*n+x%n]
}

// steps finds the sides of the steps between the columns.
func (p *Patch) steps() {
	const n = world.Parts
	add := func(alongX bool, at, from, to int, a, b float64) {
		d := b - a
		if !(math.Abs(d) <= RiserMost) || d == 0 { // NaN too
			return
		}
		r := riser{alongX: alongX, lo: min(a, b), hi: max(a, b), out: 1}
		o, along := p.z0, p.x0
		if !alongX {
			o, along = p.x0, p.z0
		}
		r.at, r.from, r.to = float64(o)+float64(at)/n, float64(along)+float64(from)/n, float64(along)+float64(to)/n
		if d > 0 {
			r.out = -1
		}
		if len(p.risers) > 0 { // one with the last, when it runs on from it
			if l := &p.risers[len(p.risers)-1]; l.alongX == r.alongX && l.at == r.at && l.to == r.from && l.lo == r.lo && l.hi == r.hi && l.out == r.out {
				l.to = r.to
				return
			}
		}
		p.risers = append(p.risers, r)
	}
	// between looks along the border of two columns side by side.
	between := func(alongX bool, line, i int, a, b *cell) {
		if !a.on || !b.on {
			return
		}
		if a.fine < 0 && b.fine < 0 {
			add(alongX, line*n, i*n, (i+1)*n, a.h, b.h)
			return
		}
		for s := range n {
			if alongX {
				add(true, line*n, i*n+s, i*n+s+1, p.small(i*n+s, line*n-1), p.small(i*n+s, line*n))
			} else {
				add(false, line*n, i*n+s, i*n+s+1, p.small(line*n-1, i*n+s), p.small(line*n, i*n+s))
			}
		}
	}
	for z := 1; z < p.nz; z++ {
		for x := range p.nx {
			between(true, z, x, &p.cells[(z-1)*p.nx+x], &p.cells[z*p.nx+x])
		}
	}
	for x := 1; x < p.nx; x++ {
		for z := range p.nz {
			between(false, x, z, &p.cells[z*p.nx+x-1], &p.cells[z*p.nx+x])
		}
	}
	for z := range p.nz { // inside the parted ones
		for x := range p.nx {
			if p.cells[z*p.nx+x].fine < 0 {
				continue
			}
			for line := 1; line < n; line++ {
				for s := range n {
					add(true, z*n+line, x*n+s, x*n+s+1, p.small(x*n+s, z*n+line-1), p.small(x*n+s, z*n+line))
				}
				for s := range n {
					add(false, x*n+line, z*n+s, z*n+s+1, p.small(x*n+line-1, z*n+s), p.small(x*n+line, z*n+s))
				}
			}
		}
	}
}

// Rise gives how much higher the ground at a place is than a height, for
// what stands on it. Off the ground it is 0.
func (p *Patch) Rise(x, z, from float64) float64 {
	if p == nil || !p.walk.on {
		return 0
	}
	const n = world.Parts
	h := p.small(int(math.Floor((x-float64(p.x0))*n)), int(math.Floor((z-float64(p.z0))*n)))
	if math.IsNaN(h) {
		return 0
	}
	return h - from
}

// Cut lays a convex shape, its corners in turn, on the ground: give gets
// convex pieces, each to be drawn as a fan, lift above the ground. The
// pieces on the side of a step stand up: they lean out at the foot by lift
// so that the step does not hide them. A piece is only good until give
// returns.
func (p *Patch) Cut(shape []Point, lift float64, give func(piece [][3]float64)) {
	if len(shape) < 3 {
		return
	}
	level := func(o []Point, y float64) {
		piece := p.out[:0]
		for _, q := range o {
			piece = append(piece, [3]float64{q[0], y, q[1]})
		}
		p.out = piece
		give(piece)
	}
	if !p.walk.on {
		level(shape, p.walk.at[1]+lift)
		return
	}
	lo, hi := shape[0], shape[0]
	for _, q := range shape[1:] {
		lo = Point{min(lo[0], q[0]), min(lo[1], q[1])}
		hi = Point{max(hi[0], q[0]), max(hi[1], q[1])}
	}
	x0, z0 := max(int(math.Floor(lo[0])), p.x0), max(int(math.Floor(lo[1])), p.z0)
	x1, z1 := min(int(math.Floor(hi[0])), p.x0+p.nx-1), min(int(math.Floor(hi[1])), p.z0+p.nz-1)
	if x0 > x1 || z0 > z1 {
		return
	}
	// A small one is mostly on one level part.
	if c := p.cellAt(x0, z0); c.on && c.fine < 0 {
		if r := &p.rects[c.rect]; lo[0] >= r.x0 && hi[0] <= r.x1 && lo[1] >= r.z0 && hi[1] <= r.z1 {
			level(shape, r.y+lift)
			return
		}
	}
	p.cut++
	for z := z0; z <= z1; z++ {
		for x := x0; x <= x1; x++ {
			c := &p.cells[(z-p.z0)*p.nx+x-p.x0]
			if !c.on {
				continue
			}
			for i := int(c.rect); i < len(p.rects); i++ {
				r := &p.rects[i]
				if c.fine >= 0 && (r.x0 >= float64(x+1) || r.x1 <= float64(x) || r.z0 >= float64(z+1) || r.z1 <= float64(z)) {
					break // the next column's
				}
				if p.seen[i] != p.cut {
					p.seen[i] = p.cut
					if o := p.clip(shape, lo, hi, r); len(o) >= 3 {
						level(o, r.y+lift)
					}
				}
				if c.fine < 0 {
					break
				}
			}
		}
	}
	most := alongMost(shape)
	for i := range p.risers {
		r := &p.risers[i]
		a, b := 0, 1 // the way it runs, and across it
		if !r.alongX {
			a, b = 1, 0
		}
		if r.at <= lo[b] || r.at >= hi[b] || r.to <= lo[a] || r.from >= hi[a] {
			continue
		}
		from, to, ok := across(shape, a, b, r.at)
		from, to = max(from, r.from), min(to, r.to)
		if !ok || from >= to || to-from > most {
			continue
		}
		at := func(along, off, y float64) [3]float64 {
			if r.alongX {
				return [3]float64{along, y, r.at + off}
			}
			return [3]float64{r.at + off, y, along}
		}
		foot := r.out * lift
		p.out = append(p.out[:0], at(from, foot, r.lo+lift), at(to, foot, r.lo+lift), at(to, 0, r.hi+lift), at(from, 0, r.hi+lift))
		give(p.out)
	}
}

// alongMost gives how much of a step's side a shape may paint. A line, as
// an outline is, goes down a step that it crosses. One that runs along the
// step would paint its whole side, so it stays off it: the shape's fill is
// there.
func alongMost(shape []Point) float64 {
	const line = 0.15 // the widest that is a line, in blocks
	area, round := 0.0, 0.0
	for i, a := range shape {
		b := shape[(i+1)%len(shape)]
		area += a[0]*b[1] - b[0]*a[1]
		round += math.Hypot(b[0]-a[0], b[1]-a[1])
	}
	if wide := math.Abs(area) / round; wide < line {
		return 4 * wide
	}
	return math.Inf(1)
}

// across gives where a convex shape crosses the line where its b is at:
// from and to along a.
func across(shape []Point, a, b int, at float64) (from, to float64, ok bool) {
	from, to = math.Inf(1), math.Inf(-1)
	for i, p := range shape {
		q := shape[(i+1)%len(shape)]
		if (p[b] < at) == (q[b] < at) {
			continue
		}
		v := p[a] + (q[a]-p[a])*(at-p[b])/(q[b]-p[b])
		from, to = min(from, v), max(to, v)
	}
	return from, to, from < to
}

// clip cuts a convex shape to a level part. The result is good until the
// next clip.
func (p *Patch) clip(shape []Point, lo, hi Point, r *rect) []Point {
	in := shape
	cut := func(axis int, at, side float64) {
		out := p.bufA[:0]
		for i := range in {
			a, b := in[i], in[(i+1)%len(in)]
			ka, kb := (a[axis]-at)*side, (b[axis]-at)*side
			if ka >= 0 {
				out = append(out, a)
			}
			if ka > 0 && kb < 0 || ka < 0 && kb > 0 {
				t := ka / (ka - kb)
				c := Point{a[0] + (b[0]-a[0])*t, a[1] + (b[1]-a[1])*t}
				c[axis] = at // to the very line, so that the next part meets it
				out = append(out, c)
			}
		}
		p.bufA, p.bufB = p.bufB, out
		in = out
	}
	if lo[0] < r.x0 {
		cut(0, r.x0, 1)
	}
	if hi[0] > r.x1 {
		cut(0, r.x1, -1)
	}
	if lo[1] < r.z0 {
		cut(1, r.z0, 1)
	}
	if hi[1] > r.z1 {
		cut(1, r.z1, -1)
	}
	return in
}

// On says whether the patch has ground. With none a shape on it is flat at
// its own height.
func (p *Patch) On() bool { return p.walk.on }

// Plain says whether the whole patch is ground at one height, so a flat
// shape at that height lies on it as it is.
func (p *Patch) Plain(h float64) bool {
	if !p.walk.on {
		return true
	}
	if len(p.rects) != 1 || p.rects[0].y != h {
		return false
	}
	r := &p.rects[0]
	return r.x0 == float64(p.x0) && r.z0 == float64(p.z0) && r.x1 == float64(p.x0+p.nx) && r.z1 == float64(p.z0+p.nz)
}

// Column gives the ground of a column of blocks: its highest part, or
// false for one that is not part of the ground.
func (p *Patch) Column(x, z int) (float64, bool) {
	if c := p.cellAt(x, z); p.walk.on && c != nil && c.on {
		return c.h, true
	}
	return 0, false
}
