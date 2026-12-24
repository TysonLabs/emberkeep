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
	for _, r := range k.rooms {
		k.tiles[r.tile].rooms = append(k.tiles[r.tile].rooms, r.room)
	}
	k.seen, k.rooms = nil, nil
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
	far := 0
	for a := range c {
		far = max(far, r.Lo[a]-c[a], c[a]-r.Hi[a])
	}
	return far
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
	return x > r.Hi[0]+besideRoom || z > r.Hi[2]+besideRoom || x+tileSide <= r.Lo[0]-besideRoom || z+tileSide <= r.Lo[2]-besideRoom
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

func (k *Look) seatAt(x, z int, budget *int) (s Seat, ok bool) {
	var hs [5]int
	for i, d := range [...][2]int{{4, 4}, {1, 1}, {6, 1}, {1, 6}, {6, 6}} {
		if hs[i], ok = k.topOf(x+d[0], z+d[1]); !ok || !k.land.mine(x+d[0], z+d[1]) {
			return s, false
		}
	}
	slices.Sort(hs[:])
	h := hs[2]
	if hs[1] < h-1 || hs[3] > h+1 || h-k.land.ground(x+4, z+4) < 1 && h-hs[0] < 1 && !k.drops(x, z, h) {
		return s, false
	}
	*budget -= 40
	if !k.drops(x, z, h) {
		return s, false
	}
	*budget -= 100
	flat, own := 0, 0
	for i := range seatSide * seatSide {
		c := [2]int{x + i%seatSide, z + i/seatSide}
		top, ok := k.topOf(c[0], c[1])
		if ok && abs(top-h) <= 1 && k.land.mine(c[0], c[1]) {
			flat++
			if k.worked(c[0], top, c[1]) {
				own++
			}
		}
	}
	if flat < seatFlat {
		return s, false
	}
	// The way it looks is the side that is open, best the one across from its
	// back.
	best, built := -1, false
	for d := range 4 {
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
			s = Seat{Spot: Spot{At: Cell{x + seatSide/2, h + 1, z + seatSide/2}, Out: outs[d]}, High: deep, Back: worth > 1}
			s.Foot = Cell{x + seatSide/2 + outs[d][0]*(seatSide/2+2), h + 1 - deep, z + seatSide/2 + outs[d][1]*(seatSide/2+2)}
		}
	}
	// A step in a hill is no chair: they made the seat of it, or its back.
	return s, best > 0 && (own >= seatFlat/2 || s.Back && built)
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

// back says whether something stands up along a side, or behind more of the
// same seat.
func (k *Look) back(x, z, h, d int) (is, made bool) {
	for far := 1; far <= backFar; far++ {
		n, flat, own := 0, 0, 0
		for i, t := range k.edge(x, z, d, far) {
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
