package carve

import (
	"math"
	"slices"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/wire"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// Ground is the carving of one combat place, on the server: which blocks
// are carved and since when, the caps, the regrow timers, the enemy
// telegraphs that hold regrow back, and the network budget. Times are in
// server seconds. It is not safe for use from more than one goroutine.
type Ground struct {
	rules   *Rules
	place   Place
	id      int // the world: proto.Grounds, or a dungeon later
	w       *world.World
	spots   Spots
	protect func(x, y, z int) bool

	carved   map[[3]int]*scar
	perChunk map[[3]int]int
	order    uint64 // counts carves, so that the oldest is known

	pending    [][3]int // grown back in the world, not yet told
	lastHealed float64  // when the last Healed was sent
	healedYet  bool

	covers []cover
	sent   []sending // what was sent in the last second, for the budget
}

// scar is a carved block.
type scar struct {
	last  float64 // when it was last carved
	order uint64  // the order of that carve
}

// cover is an enemy telegraph on the ground: carved blocks under it do not
// grow back until it is gone.
type cover struct {
	id    int
	area  combat.Area
	until float64
}

type sending struct {
	at     float64
	bytes  int
	carved bool
}

// Spots are the places on the ground, across X and Z, that the place's
// ArrivalRadius and TargetRadius keep uncarved: where players arrive, and
// the target to practise on.
type Spots struct {
	Arrival, Target [2]float64
}

// NewGround starts the carving of a place. id is the world it is, for the
// events. protect says which other blocks may never be carved; it may be
// nil.
func NewGround(r *Rules, place Place, id int, w *world.World, spots Spots, protect func(x, y, z int) bool) *Ground {
	return &Ground{rules: r, place: place, id: id, w: w, spots: spots, protect: protect,
		carved: map[[3]int]*scar{}, perChunk: map[[3]int]int{}}
}

// Rules gives the rules the ground carves by.
func (g *Ground) Rules() *Rules { return g.rules }

// Carved gives how many blocks are carved now.
func (g *Ground) Carved() int { return len(g.carved) }

func chunkOf(b [3]int) [3]int {
	return [3]int{b[0] / world.ChunkSize, b[1] / world.ChunkSize, b[2] / world.ChunkSize}
}

// budget forgets what was sent more than a second before now, and gives
// how many Carved events and bytes were sent in the second up to now.
func (g *Ground) budget(now float64) (carved, bytes int) {
	keep := g.sent[:0]
	for _, s := range g.sent {
		if s.at > now-1 {
			keep = append(keep, s)
			bytes += s.bytes
			if s.carved {
				carved++
			}
		}
	}
	g.sent = keep
	return carved, bytes
}

func size(e proto.Event) int {
	b, _ := wire.Append(nil, e)
	return len(b)
}

// Carve does a hit at a moment, with the seed its pieces fly by. It gives
// the Carved event to send to every player in the world, or none when
// nothing changed or the network budget has no room for it. A carve that
// is not sent is not made. Past a cap, the blocks carved longest ago grow
// back early: they are told in the next Healed.
func (g *Ground) Carve(now float64, h Hit, seed uint32) []proto.Event {
	cells := g.rules.plan(g.w, h, g.Protected)
	if len(cells) == 0 {
		return nil
	}
	carved, bytes := g.budget(now)
	if carved+1 > g.rules.Budget.CarvedPerS || bytes+size(proto.Carved{World: g.id, Seed: seed, Cells: cells}) > g.rules.Budget.BytesPerS {
		return nil
	}
	g.order++
	in := map[[3]int]bool{}
	for _, c := range cells {
		in[c.Block] = true
	}
	kept := cells[:0]
	for _, c := range cells {
		b := c.Block
		if s := g.carved[b]; s != nil {
			s.last, s.order = now, g.order
		} else if !g.room(b, in) {
			continue // a cap that this one hit alone fills: never with the data's caps
		} else {
			g.carved[b] = &scar{last: now, order: g.order}
			g.perChunk[chunkOf(b)]++
		}
		g.w.SetTopLayers(b[0], b[1], b[2], c.Top, c.Second)
		// A block that grew back and was not yet told is told as it is now:
		// the cell gives the whole of its top.
		g.unpend(b)
		kept = append(kept, c)
	}
	if len(kept) == 0 {
		return nil
	}
	ev := proto.Carved{World: g.id, Seed: seed, Cells: kept}
	g.sent = append(g.sent, sending{at: now, bytes: size(ev), carved: true})
	return []proto.Event{ev}
}

// room makes room for one more carved block under the caps, by making the
// oldest carved blocks grow back early, but none of skip. It says whether
// there is room.
func (g *Ground) room(b [3]int, skip map[[3]int]bool) bool {
	c := chunkOf(b)
	for len(g.carved) >= g.place.MostBlocks {
		if !g.healOldest(skip, nil) {
			return false
		}
	}
	for g.perChunk[c] >= g.rules.MostPerChunk {
		if !g.healOldest(skip, &c) {
			return false
		}
	}
	return true
}

func (g *Ground) unpend(b [3]int) {
	keep := g.pending[:0]
	for _, p := range g.pending {
		if p != b {
			keep = append(keep, p)
		}
	}
	g.pending = keep
}

// healOldest makes whole the block carved longest ago, but none of skip,
// and in a chunk if one is given, and puts it with those to tell. It says
// whether there was one.
func (g *Ground) healOldest(skip map[[3]int]bool, in *[3]int) bool {
	var pick [3]int
	var best *scar
	for b, s := range g.carved {
		if skip[b] || (in != nil && chunkOf(b) != *in) {
			continue
		}
		if best == nil || s.order < best.order || s.order == best.order && less(b, pick) {
			pick, best = b, s
		}
	}
	if best == nil {
		return false
	}
	g.mend(pick)
	g.pending = append(g.pending, pick)
	return true
}

func less(a, b [3]int) bool {
	for i := range a {
		if a[i] != b[i] {
			return a[i] < b[i]
		}
	}
	return false
}

// mend makes a carved block whole and forgets it.
func (g *Ground) mend(b [3]int) {
	if _, ok := g.carved[b]; !ok {
		return
	}
	delete(g.carved, b)
	c := chunkOf(b)
	if g.perChunk[c]--; g.perChunk[c] <= 0 {
		delete(g.perChunk, c)
	}
	g.w.SetTopLayers(b[0], b[1], b[2], 0, 0)
}

// flush gives a Healed of the first n blocks waiting to be told, and
// forgets those blocks.
func (g *Ground) flush(now float64, n int) proto.Event {
	ev := proto.Healed{World: g.id, Blocks: g.pending[:n]}
	if n == len(g.pending) {
		g.pending = nil
	} else {
		g.pending = g.pending[n:]
	}
	g.lastHealed, g.healedYet = now, true
	g.budget(now)
	g.sent = append(g.sent, sending{at: now, bytes: size(ev)})
	return ev
}

// healRoom gives how many pending blocks fit in a Healed under the byte
// budget at now. A large batch is split across later batch intervals.
func (g *Ground) healRoom(now float64) int {
	_, used := g.budget(now)
	room := g.rules.Budget.BytesPerS - used
	lo, hi := 0, len(g.pending)
	for lo < hi {
		mid := lo + (hi-lo+1)/2
		if size(proto.Healed{World: g.id, Blocks: g.pending[:mid]}) <= room {
			lo = mid
		} else {
			hi = mid - 1
		}
	}
	return lo
}

// Protected says whether a block may never be carved: the caller's own
// protection, and the ground round where players arrive and round the
// target.
func (g *Ground) Protected(x, y, z int) bool {
	near := func(at [2]float64, r float64) bool {
		// The nearest point of the block to the spot.
		nx := max(float64(x), min(at[0], float64(x+1)))
		nz := max(float64(z), min(at[1], float64(z+1)))
		return r > 0 && math.Hypot(nx-at[0], nz-at[1]) < r
	}
	return near(g.spots.Arrival, g.place.ArrivalRadius) || near(g.spots.Target, g.place.TargetRadius) ||
		g.protect != nil && g.protect(x, y, z)
}

// Telegraph says that an enemy telegraph covers ground until a moment:
// carved blocks under it do not grow back until then. id is the creature;
// a second call for the same creature replaces the first.
func (g *Ground) Telegraph(id int, area combat.Area, until float64) {
	for i := range g.covers {
		if g.covers[i].id == id {
			g.covers[i] = cover{id, area, until}
			return
		}
	}
	g.covers = append(g.covers, cover{id, area, until})
}

// covered says whether a block is under an enemy telegraph at a moment.
func (g *Ground) covered(b [3]int, now float64) bool {
	mid := [3]float64{float64(b[0]) + 0.5, float64(b[1] + 1), float64(b[2]) + 0.5}
	for _, c := range g.covers {
		// Any part of the block: half its diagonal round its middle.
		if c.until > now && c.area.Inside(mid, math.Sqrt2/2) {
			return true
		}
	}
	return false
}

// Tick lets time pass: blocks whose wait is over grow back, unless a
// telegraph covers them, and those that grew back are told, at most every
// HealedBatchMs. It gives the events to send.
func (g *Ground) Tick(now float64) []proto.Event {
	keep := g.covers[:0]
	for _, c := range g.covers {
		if c.until > now {
			keep = append(keep, c)
		}
	}
	g.covers = keep
	if g.place.Regrows {
		wait := g.rules.Regrow.AfterMs / 1000
		var due [][3]int
		for b, s := range g.carved {
			if now >= s.last+wait && !g.covered(b, now) {
				due = append(due, b)
			}
		}
		sortBlocks(due)
		for _, b := range due {
			g.mend(b)
			g.pending = append(g.pending, b)
		}
	}
	if len(g.pending) > 0 && (!g.healedYet || now >= g.lastHealed+g.rules.HealedBatchMs/1000) {
		if n := g.healRoom(now); n > 0 {
			return []proto.Event{g.flush(now, n)}
		}
	}
	return nil
}

// HealAll makes every carved block whole at once, as when a run ends or
// the place empties, and gives the Healed to send, or nil if nothing was
// carved.
func (g *Ground) HealAll(now float64) []proto.Event {
	var all [][3]int
	for b := range g.carved {
		all = append(all, b)
	}
	sortBlocks(all)
	for _, b := range all {
		g.mend(b)
	}
	g.pending = append(g.pending, all...)
	g.covers = nil
	if len(g.pending) == 0 {
		return nil
	}
	// A run-ending heal-all is expressly outside the ordinary byte budget.
	return []proto.Event{g.flush(now, len(g.pending))}
}

func sortBlocks(bs [][3]int) {
	slices.SortFunc(bs, func(a, b [3]int) int {
		switch {
		case less(a, b):
			return -1
		case less(b, a):
			return 1
		}
		return 0
	})
}
