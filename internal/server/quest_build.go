package server

import (
	"math"
	"slices"

	"github.com/TysonLabs/emberkeep/internal/fitting"
	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// What a build step asks for: a room that is closed, a door, a light, a seat,
// or some blocks and things near each other. It is forgiving on purpose: it
// asks what is there, and never how it looks. The keeper stands in what they
// built, or beside it, on their own land.

const (
	buildReach = 16   // how far from the keeper things count, in blocks
	buildHigh  = 10   // and how far up or down
	roomMost   = 1500 // a closed place with more cells than this is no room
	roomLooks  = 40   // how many places a room is looked for from
	hearthGlow = 4    // a light this near the hearth is the hearth's own
)

// doorsGroup and seatWord are how the fittings' file says what is a door and
// what one can sit on.
const (
	doorsGroup = "Doors"
	seatWord   = "seat"
)

// builtOf counts how many of a build step's checks pass for a keeper now.
func (s *Server) builtOf(p *player, b *quest.Build) int {
	if p.in != proto.Land {
		return 0
	}
	mid := [3]int{int(math.Floor(p.pos[0])), int(math.Floor(p.pos[1])), int(math.Floor(p.pos[2]))}
	if s.land.Owner(s.land.HexAt(mid[0], mid[2])) != p.number {
		return 0
	}
	l := s.lookRound(p, mid)
	n := 0
	for _, c := range b.Checks {
		have := 0
		switch c.What {
		case "room":
			have = l.room
		case "door":
			have = l.doors
		case "light":
			have = l.lights
		case "seat":
			have = l.seats
		case "blocks":
			for _, id := range c.Of {
				have += l.blocks[id]
			}
		case "fittings":
			for _, id := range c.Of {
				have += l.fittings[id]
			}
		}
		if have >= c.Count {
			n++
		}
	}
	return n
}

// surroundings is what there is round a keeper on their own land.
type surroundings struct {
	room, doors, lights, seats int
	blocks, fittings           map[string]int
}

func (s *Server) lookRound(p *player, mid [3]int) surroundings {
	out := surroundings{blocks: map[string]int{}, fittings: map[string]int{}}
	cat, err := fitting.Shipped()
	if err != nil {
		return out // its test reads it
	}
	w := s.world
	lo, hi := mid, mid
	for i, r := range [3]int{buildReach, buildHigh, buildReach} {
		lo[i], hi[i] = mid[i]-r, mid[i]+r
	}
	lo[1] = max(lo[1], 0)
	mine := func(x, z int) bool { return s.land.Owner(s.land.HexAt(x, z)) == p.number }
	hx, hz := s.land.Grid().Centre(hexgrid.Place(p.number))
	home := func(x, z int) bool { return math.Hypot(float64(x)+0.5-hx, float64(z)+0.5-hz) < hearthGlow }
	names := map[string]string{} // a block's own name and as the files write it
	for x := lo[0]; x <= hi[0]; x++ {
		for z := lo[2]; z <= hi[2]; z++ {
			if !mine(x, z) {
				continue
			}
			for y := lo[1]; y <= hi[1]; y++ {
				b := w.At(x, y, z)
				if b == 0 {
					continue
				}
				if b.Glows() && !home(x, z) {
					out.lights++
				}
				n := b.String()
				id, ok := names[n]
				if !ok {
					id = slug(n)
					names[n] = id
				}
				out.blocks[id]++
			}
		}
	}
	shut := map[[3]int]bool{} // the cells a door stands in
	var doors [][3]int        // one of them for each door
	w.EachFitting(lo, [3]int{hi[0] + 1, hi[1] + 1, hi[2] + 1}, func(x, y, z int, f world.Fitting) {
		sp := cat.Spec(f.ID)
		if sp == nil || !mine(x, z) {
			return
		}
		out.fittings[sp.Piece]++
		if sp.Group == doorsGroup {
			out.doors++
			a, b := sp.Box([3]int{x, y, z}, f)
			doors = append(doors, [3]int{(a[0] + b[0]) / 2 / world.Voxels, (a[1] + b[1]) / 2 / world.Voxels, (a[2] + b[2]) / 2 / world.Voxels})
			for i := a[0] / world.Voxels; i <= (b[0]-1)/world.Voxels; i++ {
				for j := a[1] / world.Voxels; j <= (b[1]-1)/world.Voxels; j++ {
					for k := a[2] / world.Voxels; k <= (b[2]-1)/world.Voxels; k++ {
						shut[[3]int{i, j, k}] = true
					}
				}
			}
		}
		if f.ID.Light() > 0 {
			out.lights++
		}
		if slices.Contains(sp.Words, seatWord) {
			out.seats++
		}
	})
	// The room round the keeper, the one they were last found in, and those
	// behind the doors near them: they may stand beside it and look at it.
	from := [][3]int{mid, {mid[0], mid[1] + 1, mid[2]}}
	if r := p.q.room; r != ([3]int{}) && r[0] >= lo[0] && r[0] <= hi[0] && r[2] >= lo[2] && r[2] <= hi[2] {
		from = append(from, r)
	}
	for _, d := range doors {
		for _, side := range [...][3]int{{1, 0, 0}, {-1, 0, 0}, {0, 0, 1}, {0, 0, -1}} {
			from = append(from, [3]int{d[0] + side[0], d[1], d[2] + side[2]})
		}
	}
	seen := map[[3]int]bool{}
	for _, at := range from[:min(len(from), roomLooks)] {
		if n := s.roomAt(at, shut, seen, mine); n > out.room {
			out.room, p.q.room = n, at
		}
	}
	return out
}

// roomAt gives how many blocks of floor the closed room round a cell has, or
// 0 for a place that is open to outside. seen are the cells looked at before.
func (s *Server) roomAt(from [3]int, shut, seen map[[3]int]bool, mine func(x, z int) bool) int {
	w := s.world
	open := func(c [3]int) bool { return !w.At(c[0], c[1], c[2]).Solid() && !shut[c] }
	if seen[from] || !open(from) {
		return 0
	}
	seen[from] = true
	been := 0
	next := [][3]int{from}
	floor := 0
	for len(next) > 0 {
		c := next[len(next)-1]
		next = next[:len(next)-1]
		if been++; been > roomMost || !mine(c[0], c[2]) {
			return 0
		}
		if w.At(c[0], c[1]-1, c[2]).Solid() {
			floor++
		}
		for _, d := range [...][3]int{{1, 0, 0}, {-1, 0, 0}, {0, 1, 0}, {0, -1, 0}, {0, 0, 1}, {0, 0, -1}} {
			n := [3]int{c[0] + d[0], c[1] + d[1], c[2] + d[2]}
			if !seen[n] && open(n) {
				seen[n] = true
				next = append(next, n)
			}
		}
	}
	return floor
}
