package server

import (
	"math"
	"slices"

	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	"github.com/TysonLabs/emberkeep/internal/homecheck"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
)

// What a keeper built anywhere on their land for a quest (#472), and the
// places in it. internal/homecheck does the looking, so much each time the
// quests are looked at and no more: one Look for a land, whoever asks. It
// reads the world and never changes it.

const (
	landWork = 20000 // how many blocks a land's Look may ask for each time
	homeWork = 9000  // and one that only looks again at what was built
	homeSoon = 40000 // and the first time, when somebody waits for it: under 1 ms
	landKept = 20.0  // a Look nobody asked for this long is forgotten, in seconds
	homeEach = 2.0   // how often what was built is looked at again
	homeFar  = 160.0 // from farther off nobody sees what is there
)

// landLook is the search of one keeper's land.
type landLook struct {
	look  *homecheck.Look
	asked float64
	most  map[string]int // the most this search ever found for each check
}

// questHome is what a keeper built for the quest they are on, once it is
// built: where its door, its bed and its window are.
type questHome struct {
	quest string
	at    [3]int
	owner int
	look  *homecheck.Look
	found homecheck.Found
	ok    bool    // it was looked at
	next  float64 // when it is looked at again
	gone  string  // the step whose Say about its being gone was said
	bare  map[[3]float64][3]float64
}

// landOf gives a keeper's land as homecheck looks at it.
func (s *Server) landOf(n int) homecheck.Land {
	if l, ok := s.questGround[n]; ok {
		return l
	}
	x, z := s.land.Grid().Centre(hexgrid.Place(n))
	l := homecheck.Land{
		W:      s.world,
		Mine:   func(x, z int) bool { return s.land.Owner(s.land.HexAt(x, z)) == n },
		Ground: s.land.Ground,
		Fixed:  func(x, z int) bool { return !s.land.MayEdit(n, x, s.land.Ground(x, z)-1, z) },
		Home:   [2]float64{x, z},
		Across: int(math.Ceil(s.land.Grid().Side)) + 1,
	}.Kept()
	if s.questGround == nil {
		s.questGround = map[int]homecheck.Land{}
	}
	s.questGround[n] = l
	return l
}

func cellOf(at [3]float64) [3]int {
	return [3]int{int(math.Floor(at[0])), int(math.Floor(at[1] + 0.01)), int(math.Floor(at[2]))}
}

// buildsOn gives on whose land a keeper builds for a step: their own, or that
// of a friend of the party who is on the step too, while they stand on it.
func (s *Server) buildsOn(p *player, v questView) int {
	if p.in != proto.Land {
		return 0
	}
	c := cellOf(p.pos)
	n := s.land.Owner(s.land.HexAt(c[0], c[2]))
	if n == p.number {
		return n
	}
	if o := s.at(n); o != nil && s.shares(p, o, v) {
		return n
	}
	return 0
}

// lookOver goes on with the search of a land.
func (s *Server) lookOver(n int, from [3]float64) *landLook {
	l := s.questLands[n]
	if l == nil {
		l = &landLook{look: homecheck.New(s.landOf(n)), most: map[string]int{}}
		if s.questLands == nil {
			s.questLands = map[int]*landLook{}
		}
		s.questLands[n] = l
	}
	if l.asked < s.now { // once each time, however many friends ask
		l.asked = s.now
		l.look.Work(cellOf(from), landWork)
	}
	return l
}

// forgetLands lets go of the searches nobody asks for any more.
func (s *Server) forgetLands() {
	for n, l := range s.questLands {
		if s.now > l.asked+landKept {
			delete(s.questLands, n)
		}
	}
}

// watchBuild looks for what a build step asks for that may be anywhere on the
// land.
func (s *Server) watchBuild(p *player, v questView) {
	n := s.buildsOn(p, v)
	if n == 0 {
		return
	}
	land := s.lookOver(n, p.pos)
	look := land.look
	if look.Rounds() == 0 || s.now < p.q.checked+1 {
		return
	}
	p.q.checked = s.now
	f, b := look.Found(), v.s.Build
	d := quest.Did{What: quest.DidBuild, Passed: []string{}}
	unsure := false
	for _, c := range b.Checks {
		here := s.passes(p, c, &f)
		land.most[c.What] = max(land.most[c.What], countOf(c, &f))
		// The game was opened again: what they had may still be found.
		had := v.e.Count
		if !b.Counts {
			had = 0
			if slices.Contains(v.e.Marks, c.What) {
				had = c.Count
			}
		}
		unsure = unsure || (c.Whole() || c.What == "light") && !look.All() && land.most[c.What] < min(had, c.Count)
		if here {
			d.Passed = append(d.Passed, c.What)
		}
	}
	d.N = len(d.Passed)
	if b.Counts {
		d.N = min(countOf(b.Checks[0], &f), b.Checks[0].Count)
	}
	switch {
	case b.Main("room") && f.Room != nil:
		d.At = f.Room.In
	case b.Main("window") && f.Window != nil:
		d.At = f.Window.At
	case b.Main("seat") && f.Seat != nil:
		d.At = f.Seat.At
	}
	if unsure {
		return
	}
	if s.apply(p, p, v, d) == quest.StepDone {
		// It is known already: nobody waits for a second look.
		p.q.home = questHome{quest: v.q.ID, at: d.At, owner: n, found: f, ok: true, next: s.now + homeEach}
	}
}

// countOf gives how much there is of what a check asks for.
func countOf(c quest.BuildCheck, f *homecheck.Found) int {
	switch c.What {
	case quest.CheckWayIn:
		if f.Room != nil {
			return f.Room.Floor
		}
	case quest.CheckFlowers:
		return f.Flowers
	case quest.CheckBed:
		if f.Bed != nil {
			return c.Count
		}
	case "light":
		if f.Light != nil {
			return c.Count
		}
	case quest.CheckSeat:
		if f.Seat != nil {
			return c.Count
		}
	case quest.CheckBack:
		if f.Seat != nil && f.Seat.Back {
			return c.Count
		}
	}
	return 0
}

func (s *Server) passes(p *player, c quest.BuildCheck, f *homecheck.Found) bool {
	if c.Whole() || c.What == "light" {
		return countOf(c, f) >= c.Count
	}
	return s.builtOf(p, &quest.Build{Checks: []quest.BuildCheck{c}}) == 1
}

// inBuild says whether a step has anything in what was built before it.
func inBuild(v questView) bool {
	is := false
	see := func(pl quest.Place) { is = is || pl.In == quest.InBuild }
	v.q.StepPlaces(v.i, see)
	if v.s.Marker != nil {
		see(*v.s.Marker)
	}
	for _, o := range v.s.People {
		if o.At != nil {
			see(*o.At)
		}
	}
	return is
}

// watchHome looks at what a keeper built for their quest again from time to
// time, for a wall may have moved. It says whether anything is known of it: a
// step in it waits for that, after a restart for a second or two.
func (s *Server) watchHome(p *player, v questView) bool {
	if !inBuild(v) {
		return true
	}
	at := v.e.At
	if at == ([3]int{}) {
		// They never built one: a step that was skipped to.
		c := s.hearthOf(p)
		c[0] += 10
		at = cellOf(s.onFloor(proto.Land, c, 12))
	}
	return s.keepHome(p, &p.q.home, v.q.ID, at, homeEach)
}

// keepHome looks at what was built at a place for a quest every so many
// seconds, a little each time, and says whether anything is known of it.
func (s *Server) keepHome(p *player, h *questHome, id string, at [3]int, every float64) bool {
	if h.quest != id || h.at != at {
		*h = questHome{quest: id, at: at, owner: s.land.Owner(s.land.HexAt(at[0], at[2]))}
	}
	if h.ok && (p.in != proto.Land || flat(p.pos, cellMid(at)) > homeFar) {
		return true
	}
	if h.look == nil && s.now >= h.next {
		h.look = homecheck.Beside(s.landOf(h.owner), at)
	}
	if h.look != nil {
		work := homeWork
		if !h.ok {
			work = homeSoon
		}
		h.look.Work(at, work)
		if h.look.Rounds() > 0 {
			h.found, h.ok, h.look, h.next = h.look.Found(), true, nil, s.now+every
		}
	}
	return h.ok
}

func cellMid(c [3]int) [3]float64 {
	return [3]float64{float64(c[0]) + 0.5, float64(c[1]), float64(c[2]) + 0.5}
}

// homePart finds a part of what was built. there says that it is there: a part
// the build is all about has a place all the same, where it was.
func (s *Server) homePart(h *questHome, q *quest.Quest, id string) (at homecheck.Spot, there, ok bool) {
	if q == nil || h.quest != q.ID {
		return at, false, false
	}
	at.Out = [2]int{0, 1}
	f := &h.found
	cell := func(c *[3]int) {
		if c != nil {
			at.At, there = *c, true
			if f.Room != nil {
				at.Out = f.Room.Door.Out
			}
		}
	}
	switch {
	case id == "door" && f.Room != nil:
		at, there = f.Room.Door, true
	case id == "room" && f.Room != nil:
		cell(&f.Room.In)
	case id == "light":
		cell(f.Light)
	case id == "bed":
		cell(f.Bed)
	case id == "window" && f.Window != nil:
		at, there = *f.Window, true
	case id == "seat" && f.Seat != nil:
		at, there = f.Seat.Spot, true
	}
	if there {
		return at, true, true
	}
	if b := q.BuildBefore(len(q.Steps)); b != nil && b.Main(id) {
		at.At = cellOf(s.onFloor(proto.Land, cellMid(h.at), 24))
		return at, false, true
	}
	return at, false, false
}

// homePlace gives a place in what was built. Its at is counted from the part:
// z is straight out of the door, the window or the seat, and x to the side.
func (s *Server) homePlace(p *player, q *quest.Quest, pl quest.Place) (at [3]float64, yaw float64, ok bool) {
	part, _, ok := s.homePart(&p.q.home, q, pl.ID)
	if !ok {
		return at, 0, false
	}
	at = cellMid(part.At)
	yaw = homeYaw(part)
	if pl.At != nil {
		ox, oz := float64(part.Out[0]), float64(part.Out[1])
		at[0] += pl.At[0]*oz + pl.At[2]*ox
		at[1] += pl.At[1]
		at[2] += -pl.At[0]*ox + pl.At[2]*oz
		if pl.At[0] != 0 || pl.At[2] != 0 {
			at = s.onFloor(proto.Land, at, 12)
		}
	}
	return at, yaw, true
}

// homeYaw is how far the way out of a part is turned from south, which is z.
func homeYaw(part homecheck.Spot) float64 {
	return math.Atan2(float64(part.Out[1]), float64(part.Out[0])) - math.Pi/2
}

const (
	bareFrom, bareTo = 18.0, 46.0 // how far from what was built a giant lies, in blocks
	bareWide         = 6          // and how much room they need each way
)

// bareGround finds a place for a giant beside what was built, near where a file
// puts them, where nobody built anything: no house is ever under a giant.
func (s *Server) bareGround(p *player, from, want [3]float64) [3]float64 {
	h := &p.q.home
	if at, ok := h.bare[want]; ok {
		return at
	}
	yaw := math.Atan2(want[2]-from[2], want[0]-from[0])
	near := max(bareFrom, flat(from, want))
	out, best := want, math.Inf(1)
	for far := near; far <= bareTo; far += 4 {
		for _, turn := range [...]float64{0, 0.35, -0.35, 0.7, -0.7, 1.1, -1.1} {
			sin, cos := math.Sincos(yaw + turn)
			at := [3]float64{math.Floor(from[0]+cos*far) + 0.5, 0, math.Floor(from[2]+sin*far) + 0.5}
			built := 0
			low, high := math.MaxInt, 0
			for dx := -bareWide; dx <= bareWide; dx += 3 {
				for dz := -bareWide; dz <= bareWide; dz += 3 {
					x, z := int(at[0])+dx, int(at[2])+dz
					g := s.land.Ground(x, z)
					low, high = min(low, g), max(high, g)
					for y := g + 1; y <= g+10; y++ {
						if s.world.At(x, y, z).Solid() {
							built++
						}
					}
				}
			}
			at[1] = float64(s.land.Ground(int(at[0]), int(at[2])) + 1)
			if cost := float64(built)*3 + (far-near)/4 + math.Abs(turn)*2 + float64(high-low); cost < best {
				out, best = at, cost
			}
		}
	}
	if h.bare == nil {
		h.bare = map[[3]float64][3]float64{}
	}
	h.bare[want] = out
	return out
}

// sayGone says once that what was built is not there any more, as the keeper
// comes to where it was.
func (s *Server) sayGone(p *player, v questView) {
	b := v.q.BuildBefore(v.i)
	if v.s.Gone() == "" || b == nil || p.q.home.gone == v.key() {
		return
	}
	for _, id := range [...]string{"door", "window", "seat"} {
		if b.Main(id) {
			if at, there, ok := s.homePart(&p.q.home, v.q, id); ok && !there && flat(p.pos, cellMid(at.At)) <= filmNear {
				p.q.home.gone = v.key()
				s.sayMid(p, v, v.s.Gone())
			}
		}
	}
}
