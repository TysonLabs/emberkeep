package server

import (
	"math"

	"github.com/TysonLabs/emberkeep/internal/castmodel"
	"github.com/TysonLabs/emberkeep/internal/homecheck"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
)

// Scenes that play in the world (quest.Scene.At, #472): the keeper stays where
// they are and may walk about. It begins as they come near, and somebody who
// walks off sees it from the start again. What those of the step do in it
// follows from the file: one with a size below 1 comes from afar as large as
// they are and gets smaller on the way, and one whose place is a seat stands
// before it and sits down.

const (
	filmNear = 26.0 // how near a scene begins, in blocks across the ground
	filmHigh = 40.0 // and how far up or down: a tree house, or a chair for a giant
	filmLost = 64.0 // farther off than this it is over, and begins again

	comesFrom = 40.0      // how far off one who gets smaller on the way comes from
	comesFor  = 2.0 / 3.0 // which part of a scene that takes

	// A giant before a chair: at which parts of the scene they start to bend,
	// and are down.
	sitsAt, satAt = 0.40, 0.80
	// kneeHigh is how high a seat is that a giant's feet reach the ground
	// from, in blocks at their own size.
	kneeHigh = 4.6
)

// questFilm is the scene in the world a keeper sees.
type questFilm struct {
	key         string
	from, until float64
}

// film moves the scene of a keeper's step on.
func (s *Server) film(p *player, v questView) {
	f := &p.q.film
	at, ok := s.questPlace(p, v.q, "", *v.s.Scene.At)
	if !ok {
		s.credit(p, v, quest.Did{What: quest.DidScene}) // it is nowhere: that holds nobody up
		return
	}
	near := func(far float64) bool {
		return p.in == at.in && flat(p.pos, at.at) <= far && math.Abs(p.pos[1]-at.at[1]) <= filmHigh
	}
	switch {
	case f.key != v.key():
		if !near(max(filmNear, at.reach)) || len(p.q.talks) > 0 && s.now < p.q.talkAt+questWait || p.down {
			return
		}
		*f = questFilm{key: v.key(), from: s.now}
		for _, o := range partyOf(p) { // friends see one scene, and not two
			if o != p && o.q.film.key == f.key && s.shares(p, o, v) {
				f.from = o.q.film.from
			}
		}
		f.until = f.from + v.s.Scene.Seconds
		p.out = append(p.out, proto.SceneState{Quest: v.q.ID, Scene: v.s.Scene.ID, From: f.from, Until: f.until})
	case !near(filmLost):
		*f = questFilm{}
		p.out = append(p.out, proto.SceneState{Quest: v.q.ID, Scene: v.s.Scene.ID, Phase: 2})
	case s.now >= f.from+v.s.Scene.Seconds:
		s.credit(p, v, quest.Did{What: quest.DidScene})
	}
}

// filmed gives how much of the scene of a step a keeper has seen, 0 to 1, and
// whether it plays. seen is true for a step after it.
func (s *Server) filmed(p *player, v questView) (part float64, on bool) {
	if v.s.Scene == nil || v.s.Scene.At == nil {
		return 1, true
	}
	if p.q.film.key != v.key() {
		return 0, false
	}
	return min(1, (s.now-p.q.film.from)/max(v.s.Scene.Seconds, 0.1)), true
}

// inHome puts one of the cast at a place in what a keeper built.
func (s *Server) inHome(p *player, v questView, o quest.Person, c castPlace) (castPlace, bool) {
	part, _, ok := s.homePart(&p.q.home, v.q, o.At.ID)
	if !ok || !p.q.home.ok {
		return c, false
	}
	c.yaw = o.Yaw*math.Pi/180 + homeYaw(part)
	k, on := s.filmed(p, v)
	m, _ := s.questBook().Cast.Member(o.Who)
	switch {
	case o.At.ID == "seat" && o.At.At == nil:
		return s.onSeat(&p.q.home, o.Size, part, k), true
	case o.Size > 0 && o.Size < 1:
		if !on {
			return c, false // still behind the hill
		}
		return s.comesSmall(c, part, o.Size, k), true
	case m.Seat > 0 && o.Size == 0 && o.At.At != nil:
		// Too large to stand by a house: they lie behind the nearest hill.
		from := cellMid(part.At)
		c.pos = s.bareGround(p, from, c.pos)
		c.yaw = math.Atan2(from[2]-c.pos[2], from[0]-c.pos[0])
		c.clip = castmodel.Lie
		if v.s.Scene != nil && on {
			c.clip = "sniff"
		}
	}
	return c, true
}

// comesSmall is one who comes over the hill at their own size, and is as small
// as a file says as they are at the door.
func (s *Server) comesSmall(to castPlace, part homecheck.Spot, size, part1 float64) castPlace {
	to.size = size
	k := min(1, part1/comesFor)
	if k >= 1 {
		if part1 < 1 {
			to.clip = "wave"
		}
		return to
	}
	c := to
	c.yaw = math.Atan2(-float64(part.Out[1]), -float64(part.Out[0]))
	far := (1 - k) * comesFrom
	c.pos[0] += float64(part.Out[0]) * far
	c.pos[2] += float64(part.Out[1]) * far
	x, z := int(math.Floor(c.pos[0])), int(math.Floor(c.pos[2]))
	if far > 4 {
		c.pos[1] = float64(s.land.Ground(x, z) + 1)
	}
	c.size = size + (1-size)*(1-k)
	c.clip = "skip"
	return c
}

// onSeat is a giant with the seat a keeper built: in the scene they stand
// before it for a while, and sit down on it slowly.
func (s *Server) onSeat(h *questHome, size float64, part homecheck.Spot, k float64) castPlace {
	if size == 0 {
		size = 1
	}
	out := [2]float64{float64(part.Out[0]), float64(part.Out[1])}
	top := cellMid(part.At)
	// Ground before it, where the boots are.
	foot := top
	foot[0] += out[0] * 7
	foot[2] += out[1] * 7
	f, sat := h.found.Seat, k >= sitsAt
	if f != nil {
		foot[1] = float64(f.Foot[1])
	} else {
		foot, sat = s.onFloor(proto.Land, foot, 12), false // it was taken away
	}
	c := castPlace{in: proto.Land, pos: foot, yaw: math.Atan2(out[1], out[0]), size: size, clip: castmodel.Stand}
	if !sat {
		// First they look the other way: at the seat.
		if k < sitsAt/2 && f != nil {
			c.yaw += math.Pi
		}
		return c
	}
	if high := top[1] - foot[1]; high < kneeHigh*size {
		c.size = high / kneeHigh // no boot is ever under the ground
	}
	back := min(1, (k-sitsAt)/(satAt-sitsAt))
	back = back * back * (3 - 2*back)
	down := top
	down[1] -= kneeHigh * c.size
	for i := range foot {
		c.pos[i] = foot[i] + (down[i]-foot[i])*back
	}
	c.clip = castmodel.Ease
	return c
}

// --- The tour ---

const (
	tourStay = 2.6  // how long a visitor tries each thing of a house, in seconds
	tourBody = 3    // how much room they need to stand, in blocks
	tourNear = 8.0  // near enough to a thing to try it
	tourWith = 20.0 // how far off a keeper may be for them to look round
)

// questTour is the way of one who is shown a house.
type questTour struct {
	key   string
	stop  int
	found bool // the way to the stop is known
	way   [][3]int
	tried bool    // they came to the last stop, and try it
	stay  float64 // until when they try the thing they came to
	clip  string
}

// tour walks a visitor through what a keeper built, by its floors and its way
// in, to a stop of the path. One who does not fit goes as near as they can and
// is happy there. It says whether the stop is done: its words come as they get
// there, and then they try it.
func (s *Server) tour(p *player, v questView, w *questWalk, pl quest.Place, last bool, dt float64) bool {
	t := &p.q.tour
	if t.key == v.key() && s.now < t.stay {
		return false
	}
	at, _, _ := s.homePlace(p, v.q, pl)
	if t.key != v.key() || t.stop != w.next || !t.found {
		way, _ := s.landOf(p.q.home.owner).Way(cellOf(s.onFloor(proto.Land, w.pos, 4)), cellOf(at), tourBody)
		if t.key != v.key() && w.yaw == 0 { // as they stood at the door
			w.yaw = homeYaw(p.q.home.doorOr(at)) - math.Pi/2
		}
		*t = questTour{key: v.key(), stop: w.next, found: true, way: way}
	}
	for far := walkSpeed * dt; len(t.way) > 0; {
		to := cellMid(t.way[0])
		d := dist3(w.pos, to)
		if !w.goTo(to, far) {
			return false
		}
		far -= d
		t.way = t.way[1:]
	}
	if t.tried {
		return true
	}
	if math.Hypot(at[0]-w.pos[0], at[2]-w.pos[2]) > 0.1 {
		w.yaw = math.Atan2(at[2]-w.pos[2], at[0]-w.pos[0])
	}
	t.clip = tourClips[pl.ID]
	if dist3(w.pos, at) > tourNear {
		t.clip = "wave" // from outside, through the nearest hole
	} else if pl.ID == "bed" {
		w.pos = s.onBed(at) // and its feet stick out
	}
	t.stay, t.tried = s.now+tourStay, true
	return !last
}

// tourClips is how a visitor tries each part of a house.
var tourClips = map[string]string{"door": "wave", "light": "reach", "bed": castmodel.Sit, "window": "think", "room": "reach"}

// doorOr gives the door of what was built, or a place that looks south.
func (h *questHome) doorOr(at [3]float64) homecheck.Spot {
	if h.found.Room != nil {
		return h.found.Room.Door
	}
	return homecheck.Spot{At: cellOf(at), Out: [2]int{0, 1}}
}
