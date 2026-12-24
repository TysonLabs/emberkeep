package main

import (
	"container/heap"
	"math"

	"github.com/TysonLabs/emberkeep/internal/world"
)

// The way to a quest's gold mark (#464): a walk over the real blocks, up
// stairs and through doors, so that the marks never lead a keeper into a
// wall. It is worked out a little a frame. A way that cannot be found
// whole leads as near as it could get.

// pathMost is the most places one search looks at, and pathPerFrame how
// many of them a frame.
const (
	pathMost     = 600000
	pathPerFrame = 3000
	pathDrop     = 6 // the most blocks a step of the way goes down
	pathNear     = 2 // how near the goal is there, in blocks across
	// A way back to one known is looked for up to pathAhead places on, in
	// pathShort places.
	pathAhead = 10
	pathShort = 6000
)

// pathSpot is a place to stand: the block at the feet.
type pathSpot [3]int

// questPath is a search for a way, and the way once it is found.
type questPath struct {
	from, to pathSpot
	open     pathQueue
	cost     map[pathSpot]float64
	back     map[pathSpot]pathSpot
	best     pathSpot // the nearest to the goal so far
	bestFar  float64
	looked   int
	most     int // the most places it looks at
	done     bool
	whole    bool // it gets there
	way      []pathSpot
	// rest is the way on from the goal, when the search is only for a way
	// back to one known.
	rest []pathSpot
	// next is where it goes on to when to is only a place on the way, and
	// head is the way so far once it is past one (quest_way.go).
	next, head []pathSpot

	// For the trail (quest_trail.go): the place the way was looked for to,
	// the number of its first place, and how many blocks of it are ways back.
	goal   [3]float64
	base   int
	mended int
}

type pathEntry struct {
	at        pathSpot
	cost, sum float64
}
type pathQueue []pathEntry

func (q pathQueue) Len() int           { return len(q) }
func (q pathQueue) Less(i, j int) bool { return q[i].sum < q[j].sum }
func (q pathQueue) Swap(i, j int)      { q[i], q[j] = q[j], q[i] }
func (q *pathQueue) Push(x any)        { *q = append(*q, x.(pathEntry)) }
func (q *pathQueue) Pop() any {
	old := *q
	e := old[len(old)-1]
	*q = old[:len(old)-1]
	return e
}

// pathOpen says whether a body fits in the three blocks from the feet up,
// and stands on something: a solid block, or the top of water, which is
// swum.
func pathOpen(w *world.World, p pathSpot) (free, stands bool) {
	for y := range 3 {
		if !world.InWorld(p[0], p[1]+y, p[2]) || w.At(p[0], p[1]+y, p[2]).Solid() {
			return false, false
		}
	}
	under := w.At(p[0], p[1]-1, p[2])
	return true, under.Solid() || under.Liquid() || w.At(p[0], p[1], p[2]).Liquid()
}

// pathFloor gives the place to stand at or under a point, or the one just
// over it: a thing on a table is reached from the floor.
func pathFloor(w *world.World, at [3]float64) pathSpot {
	p := pathSpot{int(math.Floor(at[0])), int(math.Floor(at[1] + 0.01)), int(math.Floor(at[2]))}
	for up := range 4 {
		q := pathSpot{p[0], p[1] + up, p[2]}
		if free, stands := pathOpen(w, q); free && stands {
			return q
		}
	}
	for down := 1; down < 24; down++ {
		q := pathSpot{p[0], p[1] - down, p[2]}
		if free, stands := pathOpen(w, q); free && stands {
			return q
		}
	}
	return p
}

// startPath begins a search from one place to another.
func startPath(w *world.World, from, to [3]float64) *questPath {
	return newPath(pathFloor(w, from), pathFloor(w, to))
}

func newPath(from, to pathSpot) *questPath {
	q := &questPath{from: from, to: to, cost: map[pathSpot]float64{}, back: map[pathSpot]pathSpot{}, most: pathMost}
	q.best, q.bestFar = q.from, q.far(q.from)
	q.cost[q.from] = 0
	heap.Push(&q.open, pathEntry{q.from, 0, q.bestFar})
	return q
}

// far is how far a place is from the goal. It leans a little to the goal,
// so that a search over open land does not look everywhere.
func (q *questPath) far(p pathSpot) float64 {
	dx, dy, dz := float64(p[0]-q.to[0]), float64(p[1]-q.to[1]), float64(p[2]-q.to[2])
	return 1.3 * (math.Abs(dx) + math.Abs(dz) + 0.8*math.Abs(dy))
}

// search looks at up to n more places.
func (q *questPath) search(w *world.World, n int) {
	if q.done {
		return
	}
	for ; n > 0 && len(q.open) > 0 && q.looked < q.most; n-- {
		e := heap.Pop(&q.open).(pathEntry)
		if e.cost > q.cost[e.at] {
			continue // a dearer way to a place already reached
		}
		q.looked++
		if d := q.far(e.at); d < q.bestFar {
			q.best, q.bestFar = e.at, d
		}
		if max(abs(e.at[0]-q.to[0]), abs(e.at[2]-q.to[2])) <= pathNear && abs(e.at[1]-q.to[1]) <= 2 {
			q.finish(e.at, true)
			if !q.done {
				continue // on from a place on the way (quest_way.go)
			}
			return
		}
		for _, s := range [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			next, dear, ok := pathStep(w, e.at, s)
			if !ok {
				continue
			}
			c := e.cost + dear
			if old, had := q.cost[next]; had && old <= c {
				continue
			}
			q.cost[next], q.back[next] = c, e.at
			heap.Push(&q.open, pathEntry{next, c, c + q.far(next)})
		}
	}
	if len(q.open) == 0 || q.looked >= q.most {
		q.finish(q.best, false)
	}
}

// pathStep gives the place a step one way leads to: level, up one block as
// on stairs, up two with a jump, or down a little.
func pathStep(w *world.World, at pathSpot, s [2]int) (to pathSpot, dear float64, ok bool) {
	to = pathSpot{at[0] + s[0], at[1], at[2] + s[1]}
	free, stands := pathOpen(w, to)
	if free {
		for down := 0; ; down++ {
			if stands {
				// Water and a drop cost more than a stair.
				dear = 1 + 0.5*float64(down)
				if w.At(to[0], to[1], to[2]).Liquid() || w.At(to[0], to[1]-1, to[2]).Liquid() {
					dear += 2
				}
				return to, dear, true
			}
			if down == pathDrop {
				return to, 0, false
			}
			to[1]--
			if free, stands = pathOpen(w, to); !free {
				return to, 0, false
			}
		}
	}
	for up := 1; up <= 2; up++ {
		// The head needs room to rise first.
		if !world.InWorld(at[0], at[1]+2+up, at[2]) || w.At(at[0], at[1]+2+up, at[2]).Solid() {
			return to, 0, false
		}
		to[1] = at[1] + up
		if free, stands := pathOpen(w, to); free && stands {
			return to, 1 + 1.2*float64(up*up), true
		}
	}
	return to, 0, false
}

// finish lays the way out, from the start to its end.
func (q *questPath) finish(end pathSpot, whole bool) {
	q.done, q.whole = true, whole
	for p := end; ; p = q.back[p] {
		q.way = append(q.way, p)
		if p == q.from {
			break
		}
	}
	for i, j := 0, len(q.way)-1; i < j; i, j = i+1, j-1 {
		q.way[i], q.way[j] = q.way[j], q.way[i]
	}
	if len(q.head) > 0 {
		q.way = append(q.head[:len(q.head):len(q.head)], q.way[1:]...)
	}
	if whole && len(q.next) > 0 {
		q.onFrom()
		return
	}
	if whole && len(q.rest) > 0 {
		q.mended += len(q.way)
		// The places of the old way keep their numbers.
		if q.base -= len(q.way); q.way[len(q.way)-1] == q.rest[0] {
			q.base++
			q.way = q.way[:len(q.way)-1]
		}
		q.way = append(q.way, q.rest...)
	}
	q.open, q.cost, q.back, q.rest = nil, nil, nil, nil
}

// rejoin begins a search for the way back to a known way for a keeper who
// has left it, near its place at: much shorter than all of it again.
func (q *questPath) rejoin(w *world.World, from [3]float64, at int) *questPath {
	i := min(len(q.way)-1, at+pathAhead)
	r := startPath(w, from, q.way[i].middle())
	r.most = pathShort
	r.rest = q.way[i:]
	r.goal, r.base, r.mended = q.goal, q.base+i, q.mended
	return r
}

// near gives the place of the way nearest to a point, and how far it is.
func (q *questPath) near(at [3]float64) (i int, far float64) {
	far = math.Inf(1)
	for j, p := range q.way {
		c := p.middle()
		if d := math.Hypot(math.Hypot(c[0]-at[0], c[2]-at[2]), c[1]-at[1]); d < far {
			i, far = j, d
		}
	}
	return i, far
}

// middle is the middle of a place, at the feet.
func (p pathSpot) middle() [3]float64 {
	return [3]float64{float64(p[0]) + 0.5, float64(p[1]), float64(p[2]) + 0.5}
}

// clearSight says whether nothing solid stands between two points.
func clearSight(w *world.World, a, b [3]float64) bool {
	dx, dy, dz := b[0]-a[0], b[1]-a[1], b[2]-a[2]
	n := int(math.Sqrt(dx*dx+dy*dy+dz*dz) * 3)
	for i := 1; i < n; i++ {
		s := float64(i) / float64(n)
		x, y, z := int(math.Floor(a[0]+dx*s)), int(math.Floor(a[1]+dy*s)), int(math.Floor(a[2]+dz*s))
		if world.InWorld(x, y, z) && w.At(x, y, z).Solid() {
			return false
		}
	}
	return true
}
