package homecheck

import (
	"math"
	"slices"

	"github.com/TysonLabs/emberkeep/internal/world"
)

var (
	sides = [...]Cell{{1, 0, 0}, {-1, 0, 0}, {0, 0, 1}, {0, 0, -1}}
	six   = [...]Cell{{1, 0, 0}, {-1, 0, 0}, {0, 0, 1}, {0, 0, -1}, {0, 1, 0}, {0, -1, 0}}
	rays  = func() (out [rayAll][2]float64) {
		for i := range out {
			out[i][1], out[i][0] = math.Sincos((float64(i) + 0.5) * 2 * math.Pi / rayAll)
		}
		return out
	}()
)

func plus(a, b Cell) Cell { return Cell{a[0] + b[0], a[1] + b[1], a[2] + b[2]} }

// roomsOf looks for rooms from what is in a tile: beside its doors, its beds
// and its lights, and under the roofs.
func (k *Look) roomsOf(i int) func(*int) bool {
	var jobs []func(*int) bool
	begun := false
	return func(budget *int) bool {
		if !begun {
			begun = true
			t := &k.tiles[i]
			for _, list := range [][]Cell{t.doors, t.beds, t.lights} {
				for _, c := range list[:min(len(list), tileSeeds)] {
					jobs = append(jobs, k.flood(i, c), k.flood(i, plus(c, Cell{0, 1, 0})))
					for _, d := range sides {
						jobs = append(jobs, k.flood(i, plus(c, d)))
					}
				}
			}
			for _, c := range t.seeds {
				jobs = append(jobs, k.flood(i, c))
			}
		}
		for len(jobs) > 0 {
			if !jobs[0](budget) {
				return false
			}
			jobs = jobs[1:]
		}
		return true
	}
}

// exit is a place where a room ends and the sky begins.
type exit struct{ in, out Cell }

// flood goes over all the air under one roof from a cell of it, and keeps what
// it was if it was a room.
func (k *Look) flood(tile int, from Cell) func(*int) bool {
	var next []Cell
	var exits []exit
	var floor []Cell
	var light *Cell
	been, head, begun, capped := 0, 0, false, false
	self := int32(0)
	roofed := roofs{}
	shines := func(c Cell) {
		if light == nil && k.shines(c, k.land.W.At(c[0], c[1], c[2])) {
			light = &c
		}
	}
	return func(budget *int) bool {
		if !begun {
			begun = true
			*budget -= 4
			if _, was := k.seen[from]; was || k.wall(from[0], from[1], from[2]) || !k.land.mine(from[0], from[2]) || !k.roof(from, roofed, budget) {
				return true
			}
			self = int32(len(k.joins))
			k.joins = append(k.joins, self)
			k.seen[from] = self
			next = append(next, from)
		}
		for head < len(next) {
			if *budget <= 0 {
				return false
			}
			if been >= roomMost {
				capped = true
				break
			}
			c := next[head]
			head++
			been++
			*budget -= 8
			shines(c)
			if k.stands(c) {
				floor = append(floor, c)
			}
			for _, d := range six {
				n := plus(c, d)
				if by, was := k.seen[n]; was {
					k.join(self, by)
					continue
				}
				if n[1] < 1 || !k.land.mine(n[0], n[2]) {
					continue
				}
				if k.wall(n[0], n[1], n[2]) {
					shines(n)
					continue
				}
				if !k.roof(n, roofed, budget) {
					if len(exits) < 400 {
						exits = append(exits, exit{c, n})
					}
					continue
				}
				k.seen[n] = self
				next = append(next, n)
			}
		}
		*budget -= 60 * min(len(floor), 60)
		if r, ok := k.asRoom(floor, exits, light, capped); ok {
			k.rooms = append(k.rooms, roomAt{tile, self, r})
		}
		return true
	}
}

// joined gives the first of the floods that came to one room.
func (k *Look) joined(i int32) int32 {
	for k.joins[i] != i {
		k.joins[i] = k.joins[k.joins[i]]
		i = k.joins[i]
	}
	return i
}

// join says that two floods are in one room: the one stopped, for the room is
// very large, and the other came to where it had been.
func (k *Look) join(a, b int32) {
	if a != b {
		k.joins[k.joined(a)] = k.joined(b)
	}
}

// parts tells each room of a round the other parts of it.
func (k *Look) parts() {
	of := map[int32][]int{}
	for i := range k.rooms {
		j := k.joined(k.rooms[i].flood)
		of[j] = append(of[j], i)
	}
	for _, list := range of {
		for _, i := range list {
			for _, j := range list {
				if o := &k.rooms[j].room; i != j {
					k.rooms[i].room.more = append(k.rooms[i].room.more, span3{o.Lo, o.Hi})
				}
			}
		}
	}
}

// roofs are the open pieces of the columns that a flood asked for, each with
// what is over it.
type roofs map[[2]int][]under

// under is an open piece of a column: from lo up to its roof at hi.
type under struct {
	lo, hi int
	is     bool // it has a roof
	far    int8 // whether a place far under it has walls round it: 0 not asked, 1 no, 2 yes
}

// roof says whether a cell has a roof: something over it. One that is very
// high is one only where there are walls round the place, as in a tower.
func (k *Look) roof(c Cell, known roofs, budget *int) bool {
	col := [2]int{c[0], c[2]}
	at := slices.IndexFunc(known[col], func(u under) bool { return u.lo <= c[1] && c[1] < u.hi })
	if at < 0 {
		known[col], at = k.over(c, known[col], budget)
	}
	u := &known[col][at]
	*budget--
	if !u.is || u.hi-c[1] <= roomRoof {
		return u.is
	}
	if u.far == 0 {
		is, cost := k.inside(c)
		*budget -= cost
		if u.far = 1; is {
			u.far = 2
		}
	}
	return u.far == 2
}

// over looks what is over a cell, and gives the pieces of its column with the
// one it is in.
func (k *Look) over(c Cell, all []under, budget *int) ([]under, int) {
	top := k.land.W.Ceiling(c[0], c[2])
	for y := c[1] + 1; ; y++ {
		*budget--
		if at := slices.IndexFunc(all, func(u under) bool { return u.lo == y }); at >= 0 {
			all[at].lo = c[1]
			return all, at
		}
		is := y <= top && k.wall(c[0], y, c[2])
		if is && k.land.W.At(c[0], y, c[2]) == world.Leaves {
			*budget -= 150
			is = !k.ofTree(Cell{c[0], y, c[2]}) // the shade of a tree is no roof
		}
		if is || y > top {
			return append(all, under{lo: c[1], hi: max(y, c[1]+1), is: is}), len(all)
		}
	}
}

// ofTree says whether leaves are a tree's: its trunk is near.
func (k *Look) ofTree(c Cell) bool {
	const wide = 5
	for y := c[1]; y >= c[1]-3; y-- {
		for x := c[0] - wide; x <= c[0]+wide; x++ {
			for z := c[2] - wide; z <= c[2]+wide; z++ {
				if k.land.W.At(x, y, z) == world.Log && !k.made(x, y, z) && !k.post(x, y, z) {
					return true
				}
			}
		}
	}
	return false
}

// post says whether an upright log is one of a wall that somebody built, as at
// the corner of a hut: a tree stands by itself.
func (k *Look) post(x, y, z int) bool {
	const down = 6
	for n := 0; n < down && k.land.W.At(x, y-n, z) == world.Log; n++ {
		for _, d := range sides {
			if a, b := x+d[0], z+d[2]; k.wall(a, y-n, b) && k.made(a, y-n, b) {
				return true
			}
		}
	}
	return false
}

// stands says whether a keeper can stand in a cell.
func (k *Look) stands(c Cell) bool {
	if !k.wall(c[0], c[1]-1, c[2]) {
		return false
	}
	for up := range roomBody {
		if k.wall(c[0], c[1]+up, c[2]) {
			return false
		}
	}
	return true
}

// inside says whether there are walls most of the way round a cell: a wall
// with a window in it is one. cost is how many blocks it asked for, about.
func (k *Look) inside(c Cell) (is bool, cost int) {
	hits := 0
	for i, r := range rays {
		for far := 0.8; far < rayFar; far += 0.8 {
			x, z := int(math.Floor(float64(c[0])+0.5+r[0]*far)), int(math.Floor(float64(c[2])+0.5+r[1]*far))
			cost += 3
			if k.wall(x, c[1], z) || k.wall(x, c[1]+1, z) || k.wall(x, c[1]+2, z) {
				hits++
				break
			}
		}
		if hits+rayAll-1-i < rayEnough {
			return false, cost
		}
	}
	return hits >= rayEnough, cost
}

func (k *Look) asRoom(floor []Cell, exits []exit, light *Cell, capped bool) (r Room, ok bool) {
	if len(floor) == 0 || len(exits) == 0 && !capped {
		return r, false
	}
	// Of a large one some places are enough.
	every := max(1, len(floor)/60)
	n := 0
	var in []Cell
	for i := 0; i < len(floor); i += every {
		if is, _ := k.inside(floor[i]); is {
			c := floor[i]
			if n == 0 {
				r.Lo, r.Hi = c, c
			}
			in = append(in, c)
			n += every
			for a := range c {
				r.Lo[a], r.Hi[a] = min(r.Lo[a], c[a]), max(r.Hi[a], c[a])
			}
		}
	}
	if n < 4 || light == nil && !k.home4(floor) && !k.furnished(&r) && !(k.at[1]+2 < k.land.ground(k.at[0], k.at[2]) && slices.Contains(floor, k.at)) {
		return r, false
	}
	r.Floor = min(n, len(floor))
	// Its middle, on the floor that the keeper or the way in is nearest to.
	mid := Cell{(r.Lo[0] + r.Hi[0]) / 2, in[0][1], (r.Lo[2] + r.Hi[2]) / 2}
	r.In = slices.MinFunc(in, func(a, b Cell) int {
		return abs(a[0]-mid[0]) + abs(a[2]-mid[2]) + 3*abs(a[1]-mid[1]) - abs(b[0]-mid[0]) - abs(b[2]-mid[2]) - 3*abs(b[1]-mid[1])
	})
	r.bed, r.light = k.blockBed(floor), light
	r.Door = Spot{At: r.In, Out: [2]int{0, 1}}
	// The first way out is the nearest to the middle of the room. One that a
	// keeper can walk through is better.
	level := func(c Cell) (Cell, bool) {
		for _, up := range [...]int{0, 1, -1} {
			if n := plus(c, Cell{0, up, 0}); k.stands(n) {
				return n, true
			}
		}
		return c, false
	}
	if d, ok := k.wayOut(r.In, floor, exits, level); ok {
		r.Door, r.Fits = d, true
		return r, true
	}
	best := -1
	for i, e := range exits {
		if e.in[1] != e.out[1] {
			continue
		}
		in, fits := level(e.in)
		if !fits {
			if best < 0 {
				best = i
			}
			continue
		}
		if out, ok := level(plus(e.out, Cell{0, in[1] - e.in[1], 0})); ok {
			r.Fits = true
			r.Door = Spot{At: out, Out: [2]int{e.out[0] - e.in[0], e.out[2] - e.in[2]}}
			return r, true
		}
		if best < 0 {
			best = i
		}
	}
	if best >= 0 {
		// Somebody waits on the ground under it.
		e := exits[best]
		at := e.out
		for at[1] > 1 && !k.wall(at[0], at[1]-1, at[2]) {
			at[1]--
		}
		r.Door = Spot{At: at, Out: [2]int{e.out[0] - e.in[0], e.out[2] - e.in[2]}}
	}
	return r, true
}

// wayOut walks from the middle of a room to where the sky begins, and gives the
// first place after the narrowest part of that way: before the door, and not
// at the edge of a roof that goes out over it. level gives where a keeper
// stands at a cell or a step from it.
func (k *Look) wayOut(from Cell, floor []Cell, exits []exit, level func(Cell) (Cell, bool)) (Spot, bool) {
	on := make(map[Cell]bool, len(floor))
	for _, c := range floor {
		on[c] = true
	}
	ends := map[Cell]Spot{}
	for _, e := range exits {
		if e.in[1] != e.out[1] {
			continue
		}
		in, ok := level(e.in)
		if _, was := ends[in]; !ok || was {
			continue
		}
		if out, ok := level(plus(e.out, Cell{0, in[1] - e.in[1], 0})); ok {
			ends[in] = Spot{At: out, Out: [2]int{e.out[0] - e.in[0], e.out[2] - e.in[2]}}
		}
	}
	came := map[Cell]Cell{from: from}
	next := []Cell{from}
	var way []Spot // each cell but the first, and how it was come to
	for i := 0; i < len(next) && way == nil; i++ {
		c := next[i]
		if end, ok := ends[c]; ok {
			way = []Spot{end}
			for ; c != from; c = came[c] {
				b := came[c]
				way = append(way, Spot{At: c, Out: [2]int{c[0] - b[0], c[2] - b[2]}})
			}
			slices.Reverse(way)
			break
		}
		for _, d := range sides {
			for _, up := range [...]int{0, 1, -1} {
				n := plus(c, plus(d, Cell{0, up, 0}))
				if _, was := came[n]; on[n] && !was {
					came[n] = c
					next = append(next, n)
				}
			}
		}
	}
	if way == nil {
		return Spot{}, false
	}
	// How far apart the walls are to its sides.
	const widest = 6
	wide := func(s Spot) (n int) {
		for _, side := range [2]int{1, -1} {
			for i := 1; i <= widest; i++ {
				x, z := s.At[0]+side*i*s.Out[1], s.At[2]+side*i*s.Out[0]
				if k.wall(x, s.At[1], z) || k.wall(x, s.At[1]+1, z) {
					break
				}
				n++
			}
		}
		return n
	}
	least, at := 2*widest+1, len(way)-1
	for i, s := range way[:len(way)-1] {
		// Out of it and on the same way, which is what a door is.
		if n := wide(s); n <= least && way[i+1].Out == s.Out {
			least, at = n, i+1
		}
	}
	if least >= widest {
		return way[len(way)-1], true // it is open all along
	}
	return way[at], true
}

// furnished says whether there is a door, a bed or a light in a room: a cave
// with a lamp in it is somebody's.
func (k *Look) furnished(r *Room) bool {
	for i := range k.tiles {
		if k.farOff(i, r) {
			continue
		}
		for _, list := range [][]Cell{k.tiles[i].doors, k.tiles[i].beds, k.tiles[i].lights} {
			for _, c := range list {
				if r.beside(c) == 0 {
					return true
				}
			}
		}
	}
	return false
}

// home4 says whether somebody built round a floor: the land's own caves and
// the shade of its trees are no rooms, unless the keeper stands there, under the ground.
func (k *Look) home4(floor []Cell) bool {
	n := 0
	for i := 0; i < len(floor); i += max(1, len(floor)/200) {
		c := floor[i]
		for up := 1; up <= high; up++ {
			if k.wall(c[0], c[1]+up, c[2]) {
				if k.made(c[0], c[1]+up, c[2]) {
					n++
				}
				break
			}
		}
		for _, d := range sides {
			if w := plus(c, d); k.wall(w[0], w[1], w[2]) && k.made(w[0], w[1], w[2]) {
				n++
			}
		}
		if n >= madeEnough {
			return true
		}
	}
	return false
}

// blockBed finds a bed made of blocks in a room: a flat place of 2 by 4 at the
// height of a knee, and no larger than a very large bed.
func (k *Look) blockBed(floor []Cell) *Cell {
	const least, most = 8, 30
	on := make(map[Cell]bool, len(floor))
	for _, c := range floor {
		on[c] = true
	}
	done := map[Cell]bool{}
	for _, c := range floor {
		if done[c] {
			continue
		}
		// All of the floor that is as high as this and joined to it.
		flat := []Cell{c}
		done[c] = true
		low := 0 // of its sides that are a step down
		for i := 0; i < len(flat); i++ {
			for _, d := range sides {
				n := plus(flat[i], d)
				switch {
				case on[n]:
					if !done[n] {
						done[n] = true
						flat = append(flat, n)
					}
				case on[plus(n, Cell{0, -1, 0})], on[plus(n, Cell{0, -2, 0})]:
					low++
				}
			}
		}
		if len(flat) < least || len(flat) > most || low < 4 {
			continue
		}
		lo, hi := flat[0], flat[0]
		own := false
		for _, f := range flat {
			for a := range f {
				lo[a], hi[a] = min(lo[a], f[a]), max(hi[a], f[a])
			}
			own = own || k.made(f[0], f[1]-1, f[2])
		}
		whole := (hi[0]-lo[0]+1)*(hi[2]-lo[2]+1) == len(flat)
		if !own && (!whole || len(flat) > 15) {
			continue // a step in the rock
		}
		for _, f := range flat {
			for _, s := range [2][2]int{{2, 4}, {4, 2}} {
				fits := true
				for i := 0; i < s[0] && fits; i++ {
					for j := 0; j < s[1] && fits; j++ {
						n := plus(f, Cell{i, 0, j})
						fits = on[n]
					}
				}
				if fits {
					at := plus(f, Cell{s[0] / 2, 0, s[1] / 2})
					return &at
				}
			}
		}
	}
	return nil
}

// Way gives how somebody walks from one cell towards another, cell by cell
// over the floor, at most so far away. When there is no way it ends as near
// as they can get, and there is false.
func (l Land) Way(from, to Cell, body int) (way []Cell, there bool) {
	const reach, most = 40, 5000
	k := &Look{land: l}
	stands := func(c Cell) bool {
		if !k.wall(c[0], c[1]-1, c[2]) {
			return false
		}
		for up := range body {
			if k.wall(c[0], c[1]+up, c[2]) {
				return false
			}
		}
		return true
	}
	apart := func(c Cell) int {
		return abs(c[0]-to[0]) + abs(c[2]-to[2]) + 2*max(0, abs(c[1]-to[1])-2)
	}
	came := map[Cell]Cell{from: from}
	next := []Cell{from}
	best := from
	for i := 0; i < len(next) && i < most; i++ {
		c := next[i]
		if apart(c) < apart(best) {
			best = c
		}
		if apart(best) <= 1 {
			break
		}
		for _, d := range sides {
			for _, up := range [...]int{0, 1, -1, -2, -3} {
				n := plus(c, plus(d, Cell{0, up, 0}))
				if !stands(n) || up > 0 && k.wall(c[0], c[1]+body, c[2]) || up < 0 && k.wall(n[0], n[1]+body, n[2]) {
					continue
				}
				if _, ok := came[n]; !ok && abs(n[0]-from[0]) <= reach && abs(n[2]-from[2]) <= reach && world.InWorld(n[0], n[1], n[2]) {
					came[n] = c
					next = append(next, n)
				}
				break
			}
		}
	}
	for c := best; c != from; c = came[c] {
		way = append(way, c)
	}
	slices.Reverse(way)
	return way, apart(best) <= 3
}

func abs(v int) int { return max(v, -v) }
