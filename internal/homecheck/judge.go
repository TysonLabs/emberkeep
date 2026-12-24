package homecheck

import (
	"cmp"
	"math"
	"slices"
)

// judge puts what a round saw together.
func (k *Look) judge() {
	for _, i := range k.round {
		k.tiles[i].rooms = nil
	}
	k.parts()
	for _, r := range k.rooms {
		k.tiles[r.tile].rooms = append(k.tiles[r.tile].rooms, r.room)
	}
	k.seen, k.joins, k.rooms = nil, nil, nil
	for _, i := range k.round {
		k.flowersOf(i)
	}
	var f Found
	k.home1(&f)
	most := 0
	for i := range k.tiles {
		t := &k.tiles[i]
		f.Flowers += t.count
		if t.window != nil && t.count > most {
			f.Window, most = t.window, t.count
		}
		if s := t.seat; s != nil && k.betterSeat(s, f.Seat) {
			f.Seat = s
		}
	}
	if f.Window == nil {
		f.Window = k.windowNear(f.Room)
	}
	k.found = f
}

func away(a, b Cell) float64 { return math.Hypot(float64(a[0]-b[0]), float64(a[2]-b[2])) }

// beside says how far a cell is from a room, 0 for in it.
func (r *Room) beside(c Cell) int {
	from := func(p span3) (far int) {
		for a := range c {
			far = max(far, p.lo[a]-c[a], c[a]-p.hi[a])
		}
		return far
	}
	least := from(span3{r.Lo, r.Hi})
	for _, p := range r.more {
		least = min(least, from(p))
	}
	return least
}

// home1 finds the room that has the most of a home, and its light and bed.
// With no room yet any light and any bed of the land will do.
func (k *Look) home1(f *Found) {
	near := func(list func(*tile) []Cell, r *Room) (best *Cell) {
		far := math.Inf(1)
		for i := range k.tiles {
			if r != nil && k.farOff(i, r) {
				continue
			}
			for _, c := range list(&k.tiles[i]) {
				d, from := 0.0, k.at
				if r != nil {
					from = r.In
					if out := r.beside(c); out > besideRoom {
						continue
					} else {
						d = 100 * float64(max(0, out-2)) // one that is in it comes first
					}
				}
				if d += away(c, from) + math.Abs(float64(c[1]-from[1])); d < far {
					c := c
					best, far = &c, d
				}
			}
		}
		return best
	}
	lights := func(t *tile) []Cell { return t.lights }
	beds := func(t *tile) []Cell { return t.beds }
	score := func(r *Room, light, bed *Cell) float64 {
		n := 0.0
		if light != nil {
			n += 1000
		}
		if bed != nil {
			n += 1000
		}
		if was := k.found.Room; was != nil && was.beside(r.In) == 0 {
			n += 300 // the one it was, while it is as good
		}
		return n - min(200, away(r.In, k.at)) + min(50, float64(r.Floor))
	}
	best := math.Inf(-1)
	for i := range k.tiles {
		for j := range k.tiles[i].rooms {
			r := &k.tiles[i].rooms[j]
			light, bed := near(lights, r), near(beds, r)
			if bed == nil {
				bed = r.bed
			}
			if light == nil {
				light = r.light
			}
			if n := score(r, light, bed); n > best {
				r := *r
				best, f.Room, f.Light, f.Bed = n, &r, light, bed
			}
		}
	}
	if f.Room == nil {
		f.Light, f.Bed = near(lights, nil), near(beds, nil)
	}
}

// farOff says whether nothing of a tile is beside a room.
func (k *Look) farOff(i int, r *Room) bool {
	x, z := k.corner(i)
	off := func(p span3) bool {
		return x > p.hi[0]+besideRoom || z > p.hi[2]+besideRoom || x+tileSide <= p.lo[0]-besideRoom || z+tileSide <= p.lo[2]-besideRoom
	}
	return off(span3{r.Lo, r.Hi}) && !slices.ContainsFunc(r.more, func(p span3) bool { return !off(p) })
}

// flowersOf counts the flowers of a tile that are by a window, on either side
// of it, and keeps the window that has the most.
func (k *Look) flowersOf(i int) {
	t := &k.tiles[i]
	t.count, t.window = 0, nil
	if len(t.flowers) == 0 {
		return
	}
	var windows []*Spot
	for _, dx := range [3]int{0, -1, 1} {
		for _, dz := range [3]int{0, -1, 1} {
			if a, b := i%k.side+dx, i/k.side+dz; a >= 0 && b >= 0 && a < k.side && b < k.side {
				o := &k.tiles[b*k.side+a]
				for w := range o.windows {
					windows = append(windows, &o.windows[w])
				}
			}
		}
	}
	by := make([]int, len(windows))
	for _, f := range t.flowers {
		found := false
		for n, w := range windows {
			near := true
			for a := range w.At {
				near = near && f.lo[a]-w.At[a] <= flowersNear && w.At[a]-f.hi[a] <= flowersNear
			}
			if near {
				by[n] += f.n
				found = true
			}
		}
		if found {
			t.count += f.n
		}
	}
	if t.count > 0 {
		w := *windows[slices.Index(by, slices.Max(by))]
		t.window = &w
	}
}

// windowNear gives a window with nothing by it yet: of the room, or the
// nearest to the keeper.
func (k *Look) windowNear(r *Room) (best *Spot) {
	far := math.Inf(1)
	for i := range k.tiles {
		if r != nil && k.farOff(i, r) {
			continue
		}
		for _, w := range k.tiles[i].windows {
			from := k.at
			if r != nil {
				if from = r.In; r.beside(w.At) > 3 {
					continue
				}
			}
			if d := away(w.At, from); d < far {
				w := w
				best, far = &w, d
			}
		}
	}
	return best
}

// --- A seat for a giant ---

// topOf gives how high the highest wall of a column is; ok is false for one
// that nobody has looked at yet.
func (k *Look) topOf(x, z int) (int, bool) {
	i := k.tileAt(x, z)
	if i < 0 || !k.tiles[i].mine {
		return k.land.ground(x, z), true
	}
	h := k.tiles[i].top[(z-k.z0)%tileSide*tileSide+(x-k.x0)%tileSide]
	if h < 0 {
		if !k.land.mine(x, z) {
			return k.land.ground(x, z), true
		}
		return 0, false
	}
	return int(h), true
}

// seats looks for a flat top of 8 by 8 with its corner in a tile.
func (k *Look) seats(i int) func(*int) bool {
	x0, z0 := k.corner(i)
	n := 0
	var best *Seat
	return func(budget *int) bool {
		for ; n < tileSide*tileSide; n++ {
			if *budget <= 0 {
				return false
			}
			*budget -= 4
			if s, ok := k.seatAt(x0+n%tileSide, z0+n/tileSide, budget); ok && k.betterSeat(&s, best) {
				best = &s
			}
		}
		k.tiles[i].seat = best
		return true
	}
}

// betterSeat says whether one seat is better than another: one with a back,
// then the one that was found before, then the nearest.
func (k *Look) betterSeat(a, b *Seat) bool {
	if b == nil {
		return true
	}
	worth := func(s *Seat) float64 {
		n := -min(200, away(s.At, k.at))
		if s.Back {
			n += 1000
		}
		if was := k.found.Seat; was != nil && s.At == was.At {
			n += 300
		}
		return n
	}
	return worth(a) > worth(b)
}

// seatAt looks at one square of 8 by 8. The flat of it is the seat, and what
// somebody built up on it at its back and its sides, a back or arms, is of the
// chair too: it never makes a seat none.
func (k *Look) seatAt(x, z int, budget *int) (s Seat, ok bool) {
	var hs [5]int
	for i, d := range [...][2]int{{4, 4}, {1, 1}, {6, 1}, {1, 6}, {6, 6}} {
		if hs[i], ok = k.topOf(x+d[0], z+d[1]); !ok || !k.land.mine(x+d[0], z+d[1]) {
			return s, false
		}
	}
	slices.Sort(hs[:])
	h := hs[2]
	if hs[1] < h-1 || hs[3] > h+1 {
		// A back or arms on some of it: the seat is the lower part.
		if h = hs[1]; h-hs[0] > 1 {
			h = hs[2]
		}
	}
	if s, ok = k.seatOn(x, z, h, budget); ok || hs[0]-k.land.ground(x+4, z+4) < seatLow {
		return s, ok
	}
	// Large arms and a large back: what is free of them is in the middle of one
	// side.
	low := hs[0]
	for _, d := range [...][2]int{{4, 1}, {4, 6}, {1, 4}, {6, 4}} {
		if t, ok := k.topOf(x+d[0], z+d[1]); ok {
			low = min(low, t)
		}
	}
	if low >= hs[0]-1 {
		return s, false
	}
	return k.seatOn(x, z, low, budget)
}

// seatOn looks at a square whose seat is at one height.
func (k *Look) seatOn(x, z, h int, budget *int) (s Seat, ok bool) {
	*budget -= 4
	if !k.drops(x, z, h) {
		return s, false
	}
	*budget -= 100
	var flat [seatSide][seatSide]bool // by x and z
	even, up, own := 0, 0, 0
	for i := range seatSide * seatSide {
		c := [2]int{x + i%seatSide, z + i/seatSide}
		top, ok := k.topOf(c[0], c[1])
		if !ok || top < h-1 || !k.land.mine(c[0], c[1]) {
			continue
		}
		worked := k.worked(c[0], top, c[1])
		switch {
		case top <= h+1:
			flat[i%seatSide][i/seatSide] = true
			even++
		case worked:
			up++
		default:
			continue
		}
		if worked {
			own++
		}
	}
	if even+up < seatFlat {
		return s, false
	}
	// The way it looks is the side that is open, best the one across from its
	// back.
	best, built := -1, false
	for d := range 4 {
		room := free(&flat, d)
		if even < seatFlat && room < seatLeft {
			continue // something stands on that side of it
		}
		deep, ok := k.before(x, z, h, d)
		if !ok {
			continue
		}
		back, made := k.back(x, z, h, (d+2)%4)
		worth := 1
		if back {
			worth = 3
		} else {
			for _, side := range [2]int{(d + 1) % 4, (d + 3) % 4} {
				if is, own := k.back(x, z, h, side); is {
					worth, made = 2, made || own
				}
			}
		}
		if worth > best {
			best, built = worth, made
			// Who sits on it sits in the middle of what is free.
			on := 0
			if room >= seatLeft {
				on = (seatSide - room + 1) / 2
			}
			mid := [2]int{x + seatSide/2 + outs[d][0]*on, z + seatSide/2 + outs[d][1]*on}
			s = Seat{Spot: Spot{At: Cell{mid[0], h + 1, mid[1]}, Out: outs[d]}, High: deep, Back: worth > 1, from: Cell{x, 0, z}}
			s.Foot = Cell{x + seatSide/2 + outs[d][0]*(seatSide/2+2), h + 1 - deep, z + seatSide/2 + outs[d][1]*(seatSide/2+2)}
		}
	}
	// A step in a hill is no chair: they made the seat of it, or its back.
	return s, best > 0 && (own >= seatFlat/2 || s.Back && built)
}

// free gives how deep the flat of a square is from one side of it, where it is
// wide enough to sit on.
func free(flat *[seatSide][seatSide]bool, d int) int {
	for far := range seatSide {
		run, most := 0, 0
		for i := range seatSide {
			c := edgeAt(0, 0, d, -far, i)
			if run++; !flat[c[0]][c[1]] {
				run = 0
			}
			most = max(most, run)
		}
		if most < seatLeft {
			return far
		}
	}
	return seatSide
}

// worked says whether the top of a column is as somebody made it: built there,
// or cut out of the hill.
func (k *Look) worked(x, y, z int) bool {
	return k.made(x, y, z) || y < k.land.ground(x, z)-1 && !k.land.fixed(x, z)
}

var outs = [4][2]int{{1, 0}, {0, 1}, {-1, 0}, {0, -1}}

// drops says whether the land is low enough beside the middle of any side.
func (k *Look) drops(x, z, h int) bool {
	for _, o := range outs {
		if t, ok := k.topOf(x+4+o[0]*7, z+4+o[1]*7); ok && h-t >= seatLow && h-t <= seatHigh {
			return true
		}
	}
	return false
}

// edge gives the tops of the 8 columns beside a side of the square, so many
// blocks from it.
func (k *Look) edge(x, z, d, far int) (out []int) {
	for i := range seatSide {
		c := edgeAt(x, z, d, far, i)
		t, ok := k.topOf(c[0], c[1])
		if !ok {
			return nil
		}
		out = append(out, t)
	}
	return out
}

func edgeAt(x, z, d, far, i int) [2]int {
	c := [2]int{x + i, z + i}
	for a, o := range outs[d] {
		lo := [2]int{x, z}[a]
		if o > 0 {
			c[a] = lo + seatSide - 1 + far
		} else if o < 0 {
			c[a] = lo - far
		}
	}
	return c
}

func middle(v []int) int {
	v = slices.Clone(v)
	slices.SortFunc(v, cmp.Compare[int])
	return v[len(v)/2]
}

// before gives how far down the ground before a side is, where legs hang.
func (k *Look) before(x, z, h, d int) (int, bool) {
	var all []int
	for far := 1; far <= 4; far++ {
		t := k.edge(x, z, d, far)
		if len(t) < seatSide {
			return 0, false
		}
		if far > 1 {
			all = append(all, t...)
		} else if middle(t) > h-seatLow+1 {
			return 0, false // the seat goes on there: its edge is farther out
		}
	}
	deep := h - middle(all)
	return deep, deep >= seatLow && deep <= seatHigh
}

// back says whether something stands up along a side, on the seat or beside it,
// or behind more of the same seat.
func (k *Look) back(x, z, h, d int) (is, made bool) {
	for far := seatLeft + 1 - seatSide; far <= backFar; far++ {
		n, flat, own := 0, 0, 0
		for i, t := range k.edge(x, z, d, far) {
			if far < 1 && t < h+backHigh && n < seatSide/2 {
				n, own = 0, 0 // on the seat it is one piece: two arms are no back
			}
			if t >= h+backHigh {
				n++
				if c := edgeAt(x, z, d, far, i); k.worked(c[0], t, c[1]) {
					own++
				}
			} else if abs(t-h) <= 2 {
				flat++
			}
		}
		if n >= seatSide/2 {
			return true, own >= seatSide/2
		}
		if flat < seatSide/2 {
			return false, false
		}
	}
	return false, false
}
