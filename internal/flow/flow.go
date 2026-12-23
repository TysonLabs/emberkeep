// Package flow moves water (#388). The server owns the flow: it keeps one
// Water for its land, which watches the land's blocks and steps the water
// next to every block that changed. Still water costs nothing: only the
// cells waiting in the queue are looked at, and a step looks at no more
// than MaxCells of them, so a flood cannot stall the server. Nor can a
// large build put down or taken back at once: a step looks for water round
// no more than MaxBlocks changed blocks, and the rest wait too.
//
// The rules, for a cell of air or flowing water (sources and other blocks
// never change):
//   - Water with water above it falls: it is Falling, a block deep.
//   - Otherwise it is fed from the side: by each next cell of water that
//     rests on a block (a source also on another source) and that runs
//     this way, one eighth shallower than it is. Water runs only
//     towards the nearest place it can fall from, within Reach blocks; on
//     flat ground it runs every way. A source and falling water count as
//     8 deep, so the water beside them is 7 deep, and the last is 1.
//   - A cell resting on a block or on a source, next to at least
//     SourceNeighbours sources, becomes a source: water finds its level.
//     So does falling water that lands in a hole that holds it (one no
//     wider than PoolReach each way, with no way down out of it): a hole
//     fills up, a level at a time, to its brim.
//   - Water with nothing feeding it dries up, a little each step, from the
//     end that lost its feed.
//
// Water only ever fills air. It never breaks a block, and a block built
// into water replaces it. It does not need any keeper's leave to flow:
// it runs over plot borders, and the owner can build over it.
package flow

import (
	"math"
	"math/bits"
	"slices"

	"github.com/TysonLabs/emberkeep/internal/world"
)

const (
	// StepSeconds is how often the water moves: four steps a second, so a
	// hole fills in a few seconds and keepers can watch it.
	StepSeconds = 0.25
	// MaxCells is the most cells one step looks at. The rest wait for the
	// next step, so a large flood is slower, never a stall.
	MaxCells = 4096
	// MaxBlocks is the most changed blocks one step looks for water round,
	// and MaxAround about the most cells it looks at for that, each once
	// however many changed blocks it is near (the last block may go over
	// by its own). The rest wait for the next step.
	MaxBlocks = 4096
	MaxAround = 16384
	// Reach is how far, in blocks, water looks for a place to fall from
	// before it runs every way.
	Reach = 4
	// SourceNeighbours is how many sources next to it make a cell of
	// water a source.
	SourceNeighbours = 1
	// PoolReach is how far, in blocks, a hole that falling water fills may
	// reach from where the water lands: a hole up to 17 blocks across
	// fills, a level at a time; wider ground is open and the water runs
	// over it.
	PoolReach = 8
)

type cell = [3]int

// sides are the four ways water runs on the level.
var sides = [4]cell{{1, 0, 0}, {-1, 0, 0}, {0, 0, 1}, {0, 0, -1}}

// Water moves the water of one world. Make it with New once the world is
// made or loaded: it watches the world from then on. It has no locking:
// use it, and the world, from one goroutine.
type Water struct {
	w        *world.World
	land     func(x, z int) bool // nil for everywhere
	queue    []cell              // cells to look at, oldest first; queue[head:] waits
	head     int
	queued   map[cell]bool
	touched  []change       // changed blocks still to look round, oldest first
	seen     map[int]uint64 // cells one spread has looked at: see span
	applying bool           // the water's own changes, which Step notes itself
	clock    float64
	steps    int            // steps made
	looked   int            // cells the last step looked at
	around   int            // cells the last step looked at round changed blocks
	ways     map[cell]uint8 // ways each cell of water runs, this step
}

// change is a block that changed. The cells round it are looked at: only
// those next to it, or when wide all that spread says.
type change struct {
	at   cell
	wide bool
}

// New starts moving the water of w. Nothing moves until a block next to
// water changes, or Wake names a cell. land says which columns hold land:
// water never runs into one that does not, as if it were rock, so a pond
// at the land's edge does not pour out into the empty world past it. nil
// is land everywhere.
func New(w *world.World, land func(x, z int) bool) *Water {
	f := &Water{w: w, land: land, queued: map[cell]bool{}, seen: map[int]uint64{}}
	w.Watch(f.touch)
	return f
}

// Stop stops watching the world. The water stays as it is.
func (f *Water) Stop() { f.w.Watch(nil) }

// touch is the world's word that a block changed.
func (f *Water) touch(x, y, z int) {
	if !f.applying {
		f.touched = append(f.touched, change{cell{x, y, z}, true})
	}
}

// Wake has the cell looked at in the next step. A server that loads a
// world wakes the cells Waiting gave when it was saved.
func (f *Water) Wake(c cell) {
	if !world.InWorld(c[0], c[1], c[2]) || f.queued[c] {
		return
	}
	f.queued[c] = true
	f.queue = append(f.queue, c)
}

// Waiting gives the cells the water still has to look at, in order: those
// a saved world keeps, so water half way through filling a hole goes on
// when the server starts again. It looks round every changed block that
// still waits, however many: a save keeps cells, not blocks.
func (f *Water) Waiting() []cell {
	f.spread(math.MaxInt, math.MaxInt)
	return append([]cell(nil), f.queue[f.head:]...)
}

// Looked is how many cells the last step looked at: the work it did.
func (f *Water) Looked() int { return f.looked }

// Pending is how many cells wait to be looked at, and changed blocks to
// look round.
func (f *Water) Pending() int { return len(f.queue) - f.head + len(f.touched) }

// Tick lets dt seconds pass, and makes a step when one is due: at most one
// a Tick, so a late Tick never makes a burst of them. It gives the cells
// the step changed, which a server sends to the players.
func (f *Water) Tick(dt float64) []cell {
	if !(dt > 0) {
		return nil
	}
	f.clock += dt
	if f.clock < StepSeconds {
		return nil
	}
	if f.clock -= StepSeconds; f.clock >= StepSeconds {
		f.clock = 0 // after a long pause, one step, not a burst
	}
	return f.Step()
}

// Step moves the water once: it looks at up to MaxCells waiting cells,
// works out what each should be from the world as it is, then changes
// them all, and wakes the cells round each change. It gives the cells
// it changed.
func (f *Water) Step() []cell {
	blocks, around := f.spread(MaxBlocks, MaxAround)
	n := min(len(f.queue)-f.head, MaxCells)
	batch := f.queue[f.head : f.head+n]
	f.head += n
	f.steps++
	f.looked = n
	clear(f.ways)
	type turn struct {
		at cell
		to world.BlockID
	}
	var changes []turn
	for _, c := range batch {
		delete(f.queued, c)
		if to := f.target(c); to != f.at(c) {
			changes = append(changes, turn{c, to})
		}
	}
	if f.head == len(f.queue) {
		f.queue, f.head = f.queue[:0], 0
	} else if f.head > len(f.queue)/2 {
		f.queue, f.head = append(f.queue[:0], f.queue[f.head:]...), 0
	}
	f.applying = true
	out := make([]cell, 0, len(changes))
	for _, ch := range changes {
		was := f.at(ch.at)
		f.w.Set(ch.at[0], ch.at[1], ch.at[2], ch.to)
		out = append(out, ch.at)
		// Sources change where water may run, and which holes hold it.
		f.touched = append(f.touched, change{ch.at, was == world.Water || ch.to == world.Water})
	}
	f.applying = false
	_, more := f.spread(MaxBlocks-blocks, MaxAround-around)
	f.around = around + more
	return out
}

// spread wakes the cells round the changed blocks that wait, oldest first:
// each such cell once, however many of the blocks it is near. It stops
// after maxBlocks of them, or once it has looked at maxAround cells, keeps
// the rest for later, and gives how many of each it did. A block looked
// round late loses nothing: what counts is the world as it is then, and
// whatever changes after that is a change of its own.
//
// The cells are the block and those next to it. When wide, they are also
// every cell on its level and the level above it as far as Reach or
// PoolReach and one more: a changed block or source can change where water
// runs, as far as Reach away, and whether a hole holds water, as far as
// PoolReach.
func (f *Water) spread(maxBlocks, maxAround int) (blocks, around int) {
	if len(f.touched) == 0 {
		return 0, 0
	}
	clear(f.seen)
	const r = max(Reach, PoolReach) + 1
	for blocks < len(f.touched) && blocks < maxBlocks && around < maxAround {
		ch := f.touched[blocks]
		x, y, z := ch.at[0], ch.at[1], ch.at[2]
		blocks++
		around += f.span(x, x, y-1, z)
		if ch.wide {
			for dz := -r; dz <= r; dz++ {
				n := r - abs(dz)
				around += f.span(x-n, x+n, y, z+dz) + f.span(x-n, x+n, y+1, z+dz)
			}
			continue
		}
		around += f.span(x-1, x+1, y, z) + f.span(x, x, y, z-1) + f.span(x, x, y, z+1) + f.span(x, x, y+1, z)
	}
	f.touched = append(f.touched[:0], f.touched[blocks:]...)
	return blocks, around
}

// span wakes the cells from x0 to x1 of a row, but for those this spread
// has looked at, and gives how many it looked at. seen keeps a bit for each
// cell, 64 of a row together, so a row that is done costs one look-up.
func (f *Water) span(x0, x1, y, z int) (looked int) {
	x0, x1 = max(x0, 0), min(x1, world.WorldSizeX-1)
	if x0 > x1 || !world.InWorld(x0, y, z) {
		return 0
	}
	for x := x0; x <= x1; {
		word := x / 64
		end := min(x1, word*64+63)
		row := ^uint64(0) >> (63 - (end - x)) << (x % 64)
		key := (y*world.WorldSizeZ+z)*(world.WorldSizeX/64+1) + word
		was := f.seen[key]
		if row &^= was; row != 0 {
			f.seen[key] = was | row
			looked += bits.OnesCount64(row)
			for ; row != 0; row &= row - 1 {
				f.wake(cell{word*64 + bits.TrailingZeros64(row), y, z})
			}
		}
		x = end + 1
	}
	return looked
}

// wake queues a cell that can change: air or flowing water, with water
// next to it or in it.
func (f *Water) wake(c cell) {
	b := f.w.At(c[0], c[1], c[2])
	if b != world.Air && !b.Flowing() || f.queued[c] {
		return
	}
	wet := b.Liquid() || f.w.At(c[0], c[1]+1, c[2]).Liquid()
	for _, s := range sides {
		wet = wet || f.w.At(c[0]+s[0], c[1], c[2]+s[2]).Liquid()
	}
	// The land is asked last: most cells are dry, and it is slow to ask.
	if wet && open(f.at(c)) {
		f.Wake(c)
	}
}

// at is the block at a cell. Outside the world, and in the air of a
// column with no land, it is stone: water never runs out of them.
func (f *Water) at(c cell) world.BlockID {
	if !world.InWorld(c[0], c[1], c[2]) {
		return world.Stone
	}
	b := f.w.At(c[0], c[1], c[2])
	if b == world.Air && f.land != nil && !f.land(c[0], c[2]) {
		return world.Stone
	}
	return b
}

// holds reports whether water cannot go into a block: anything but air
// and water.
func holds(b world.BlockID) bool { return b != world.Air && !b.Liquid() }

// open reports whether water can go into a cell: air, or flowing water.
func open(b world.BlockID) bool { return b == world.Air || b.Flowing() }

// target is what a cell should be, from the cells round it now.
func (f *Water) target(c cell) world.BlockID {
	b := f.at(c)
	if b != world.Air && !b.Flowing() {
		return b // sources and blocks stay
	}
	below := f.at(cell{c[0], c[1] - 1, c[2]})
	depth, sources, fed := 0, 0, f.at(cell{c[0], c[1] + 1, c[2]}).Liquid()
	if fed {
		depth = world.FullDepth
	}
	for i, s := range sides {
		n := cell{c[0] + s[0], c[1], c[2] + s[2]}
		nb := f.at(n)
		if !nb.Liquid() {
			continue
		}
		if nb == world.Water {
			sources++
		}
		// The way from n back to c is the side opposite s.
		if f.runs(n)&(1<<(i^1)) != 0 {
			depth = max(depth, nb.Depth()-1)
		}
	}
	if holds(below) || below == world.Water {
		if sources >= SourceNeighbours || fed && f.pooled(c) {
			return world.Water
		}
	}
	return world.FlowOf(depth)
}

// pooled reports whether water falling into the cell c, which rests on a
// block or a source, is in a hole that holds it: every cell it could run
// to on its level rests on a block or a source, and all are within
// PoolReach of c. Such a hole fills up, a level at a time, to its brim;
// water falling onto open ground runs off instead.
func (f *Water) pooled(c cell) bool {
	var buf [2 * (PoolReach + 1) * (PoolReach + 2)]cell
	region := append(buf[:0], c)
	for i := 0; i < len(region); i++ {
		at := region[i]
		for _, d := range sides {
			n := cell{at[0] + d[0], at[1], at[2] + d[2]}
			if !open(f.at(n)) || slices.Contains(region, n) {
				continue
			}
			if abs(n[0]-c[0])+abs(n[2]-c[2]) > PoolReach {
				return false // it runs further than a hole
			}
			if below := f.at(cell{n[0], n[1] - 1, n[2]}); !holds(below) && below != world.Water {
				return false // it runs down from there
			}
			region = append(region, n)
		}
	}
	return true
}

// runs gives the ways the water at n runs on the level, as a bit for each
// of sides: none when it can fall, or rests on falling or flowing water;
// else the ways towards the nearest place it can fall from, within Reach,
// or every way when there is none. It is worked out once a step.
func (f *Water) runs(n cell) uint8 {
	if ways, ok := f.ways[n]; ok {
		return ways
	}
	if f.ways == nil {
		f.ways = map[cell]uint8{}
	}
	// A source runs over a block or another source; flowing water only
	// over a block, so water falling into a pool does not spill round it.
	ways, below := uint8(0), f.at(cell{n[0], n[1] - 1, n[2]})
	if holds(below) || below == world.Water && f.at(n) == world.Water {
		ways = f.downhill(n)
	}
	f.ways[n] = ways
	return ways
}

// downhill gives the ways from n, as bits of sides, that reach a place
// water can fall from in the fewest steps (at most Reach), or every way
// when none does. Water runs through air and flowing water.
func (f *Water) downhill(n cell) uint8 {
	best, ways := Reach+1, uint8(0)
	for i, s := range sides {
		start := cell{n[0] + s[0], n[1], n[2] + s[2]}
		if d := f.fallFrom(start, n); d < best {
			best, ways = d, 1<<i
		} else if d == best && d <= Reach {
			ways |= 1 << i
		}
	}
	if best > Reach {
		return 0b1111
	}
	return ways
}

// fallFrom is how many steps on the level from the cell from it takes to
// reach a place water can fall from, starting at start (one step): Reach+1
// when it is further or there is none. It never goes back through from.
func (f *Water) fallFrom(start, from cell) int {
	if !open(f.at(start)) {
		return Reach + 1
	}
	// The cells within Reach of from are at most a diamond of them: few
	// enough to keep in an array and look through.
	type step struct {
		at cell
		n  int
	}
	var buf [2 * (Reach + 1) * (Reach + 2)]step
	next := append(buf[:0], step{start, 1})
	seen := func(c cell) bool {
		if c == from {
			return true
		}
		for _, s := range next {
			if s.at == c {
				return true
			}
		}
		return false
	}
	for i := 0; i < len(next); i++ {
		s := next[i]
		if open(f.at(cell{s.at[0], s.at[1] - 1, s.at[2]})) {
			return s.n
		}
		if s.n == Reach {
			continue
		}
		for _, d := range sides {
			c := cell{s.at[0] + d[0], s.at[1], s.at[2] + d[2]}
			if !seen(c) && open(f.at(c)) {
				next = append(next, step{c, s.n + 1})
			}
		}
	}
	return Reach + 1
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}
