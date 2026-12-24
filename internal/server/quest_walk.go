package server

import (
	"math"

	"github.com/TysonLabs/emberkeep/internal/quest"
)

// Walking with someone, and catching them. The one who walks is each
// keeper's own: they wait for that keeper, and no other keeper is in the way.

const (
	walkSpeed = 6.0  // a keeper walks 9 blocks a second
	walkWait  = 10.0 // they stop when the keeper is farther off than this
	walkThere = 12.0 // a place of the path counts with the keeper this near
	runSpeed  = 10.0
	runNear   = 8.0 // the one who is chased runs when a keeper is this near
	runMost   = 3   // how many runs they have breath for between two catches
	catchNear = 2.5 // touching them is catching them
)

// questWalk is where the one who walks with a keeper, or runs from them, is.
type questWalk struct {
	key  string
	who  string // one of the cast, "" for a prop
	in   int
	pos  [3]float64
	yaw  float64
	next int // the place of the path they go to
	runs int
	on   bool // running now
}

// goTo moves a walker toward a place by at most far, and says whether they
// are there.
func (w *questWalk) goTo(at [3]float64, far float64) bool {
	d := [3]float64{at[0] - w.pos[0], at[1] - w.pos[1], at[2] - w.pos[2]}
	l := math.Sqrt(d[0]*d[0] + d[1]*d[1] + d[2]*d[2])
	if math.Hypot(d[0], d[2]) > 1e-6 {
		w.yaw = math.Atan2(d[2], d[0])
	}
	if l <= far {
		w.pos = at
		return true
	}
	for i := range d {
		w.pos[i] += d[i] / l * far
	}
	return false
}

// walkWith walks the one of a follow step along their path with a keeper.
func (s *Server) walkWith(p *player, v questView, dt float64) {
	path, scene := v.s.Follow.Path, v.q.SceneOf(v.i)
	w := p.q.walk
	if w == nil || w.next < v.e.Count {
		// They start at the last place that counted: after a restart, or
		// when a friend was faster, nobody walks the way again.
		start := path[max(0, v.e.Count-1)]
		if v.e.Count == 0 {
			if c, ok := s.castAt(p, v.s.Follow.Who); ok && c.in == p.in && flat(c.pos, p.pos) <= questShare {
				w = &questWalk{in: c.in, pos: c.pos, yaw: c.yaw}
			}
		}
		if w == nil || v.e.Count > 0 {
			at, ok := s.questPlace(p, v.q, scene, start)
			if !ok {
				s.credit(p, v, quest.Did{What: quest.DidWalk, N: v.e.Count + 1}) // a place that is nowhere holds nobody up
				return
			}
			w = &questWalk{in: at.in, pos: at.at}
		}
		w.key, w.who, w.next = v.key(), v.s.Follow.Who, v.e.Count
		p.q.walk = w
	}
	if w.next >= len(path) {
		return
	}
	at, ok := s.questPlace(p, v.q, scene, path[w.next])
	if ok && at.in != w.in {
		// The path goes on in another world: they are there already.
		w.in, w.pos = at.in, at.at
	}
	if ok && p.q.helped && p.in == w.in && flat(p.pos, w.pos) > walkWait {
		p.q.tour.found = false
		w.goTo(p.pos, walkSpeed*dt) // the answer was shown: they come and fetch the keeper
		return
	}
	there, wait := walkThere, walkWait
	if ok && path[w.next].In == quest.InBuild {
		there, wait = tourWith, tourWith // it is their house: from anywhere in the room
	}
	if ok && (p.in != w.in || flat(p.pos, w.pos) > wait) {
		return // they wait
	}
	if ok && path[w.next].In == quest.InBuild {
		if !s.tour(p, v, w, path[w.next], w.next == len(path)-1, dt) {
			return
		}
	} else if ok && !w.goTo(at.at, walkSpeed*dt) {
		return
	}
	if !ok {
		w.next++
		s.credit(p, v, quest.Did{What: quest.DidWalk, N: w.next, Quiet: true}) // not there: nobody speaks of it
		return
	}
	if flat(p.pos, w.pos) <= there {
		w.next++
		s.credit(p, v, quest.Did{What: quest.DidWalk, N: w.next})
	}
}

// runAway moves the one of a chase step: they run to the next place of their
// path as the keeper comes near, and touching them is catching them. They
// have breath for a few runs only, and none once the answer was shown: so
// everyone catches them in the end.
func (s *Server) runAway(p *player, v questView, dt float64) {
	c, scene := v.s.Chase, v.q.SceneOf(v.i)
	w := p.q.walk
	if w == nil {
		at, ok := s.questPlace(p, v.q, scene, c.Path[v.e.Count%len(c.Path)])
		if !ok {
			return // in a scene they are not in yet
		}
		w = &questWalk{key: v.key(), who: c.Who, in: at.in, pos: at.at, next: v.e.Count + 1}
		p.q.walk = w
	}
	if p.in != w.in {
		return
	}
	if isNear(p.pos, w.pos, catchNear) && (!w.on || w.runs >= runMost || p.q.helped) {
		s.caught(p, v)
		return
	}
	if !w.on && w.runs < runMost && !p.q.helped && isNear(p.pos, w.pos, runNear) {
		w.on = true
		w.runs++
	}
	if !w.on {
		return
	}
	at, ok := s.questPlace(p, v.q, scene, c.Path[w.next%len(c.Path)])
	if !ok || w.goTo(at.at, runSpeed*dt) {
		w.on = false
		w.next++
	}
}

// caught catches the one a keeper chases, if they are near enough. Then they
// are off again, with their breath back.
func (s *Server) caught(p *player, v questView) bool {
	w := p.q.walk
	if v.s.Chase == nil || w == nil || w.key != v.key() || w.in != p.in || !isNear(p.pos, w.pos, questArm) {
		return false
	}
	if s.credit(p, v, quest.Did{What: quest.DidCatch}) == quest.Nothing {
		return false
	}
	w.runs, w.on = 1, true
	return true
}
