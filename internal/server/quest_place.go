package server

import (
	"math"

	keepplan "github.com/TysonLabs/emberkeep/internal/keep"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
)

// Where the places of a quest are. A place is somewhere in the world, in the
// training grounds or in a scene, and some are each keeper's own: their
// hearth, their land, and whoever walks with them.

// questSpot is a place found: a world, a point in it and how near counts.
type questSpot struct {
	in    int
	at    [3]float64
	reach float64
	yaw   float64 // the way a place in a build looks
}

// questTall is how far up or down still counts as near, in blocks: a mark on
// a table, or on a step.
const questTall = 6.0

// isNear says whether a place is within reach across the ground, and not on
// another floor.
func isNear(a, b [3]float64, reach float64) bool {
	return flat(a, b) <= reach && math.Abs(a[1]-b[1]) <= max(questTall, reach/2)
}

// hearthOf gives the middle of a keeper's own hearth, on the ground beside
// it: the ring itself is stone.
func (s *Server) hearthOf(p *player) [3]float64 {
	if at, ok := s.hearths[p.number]; ok {
		return at // asked many times a tick, and the land is made once
	}
	x, z := s.land.Grid().Centre(s.land.Layout.Place(p.number))
	at := [3]float64{math.Floor(x) + 0.5, 0, math.Floor(z) + 0.5}
	at[1] = float64(s.land.Ground(int(math.Floor(at[0])), int(math.Floor(at[2]))) + 1)
	if s.hearths == nil {
		s.hearths = map[int][3]float64{}
	}
	s.hearths[p.number] = at
	return at
}

// questPlace finds a place for a keeper. scene is the set piece of the step
// it is of, "" for none. ok is false for a place that is nowhere now: in a
// scene they are not in, or in a dungeon.
func (s *Server) questPlace(p *player, q *quest.Quest, scene string, pl quest.Place) (questSpot, bool) {
	out := questSpot{in: proto.Land, reach: pl.Reach()}
	switch {
	case pl.Near != "":
		c, ok := s.castAt(p, pl.Near)
		out.in, out.at = c.in, c.pos
		return out, ok
	case pl.In == quest.InKeep && pl.ID != "":
		r, ok := s.land.KeepSecrets().Room(pl.ID)
		out.at = [3]float64{float64(r.X0+r.X1) / 2, float64(r.Y0), float64(r.Z0+r.Z1) / 2}
		return out, ok
	case pl.In == quest.InKeep && pl.At != nil && !s.land.HasKeep():
		return out, false
	case pl.In == quest.InKeep && pl.At != nil:
		x, y, z := s.land.KeepOrigin()
		out.at = [3]float64{float64(x) + pl.At[0], float64(y) + pl.At[1], float64(z) + pl.At[2]}
		if math.Hypot(pl.At[0], pl.At[2]) > float64(keepplan.MustShipped().Crag.Radius) {
			// The Causeway and the roads go down to the land, which is not
			// at one height everywhere: what is there stands on the floor.
			out.at = s.onFloor(out.in, out.at, 12)
		}
		return out, true
	case pl.In == quest.InHearth:
		out.at = s.hearthOf(p)
		if pl.At != nil {
			// The land is not flat, and it is the keeper's to build on: a
			// thing stands on what is there.
			for i, v := range pl.At {
				out.at[i] += v
			}
			out.at = s.onFloor(out.in, out.at, 12)
		}
		return out, true
	case pl.In == quest.InOwnLand:
		out.at, out.reach = s.hearthOf(p), max(out.reach, 24)
		return out, true
	case pl.In == quest.InBuild:
		var ok bool
		out.at, out.yaw, ok = s.homePlace(p, q, pl)
		return out, ok
	case pl.In == quest.InGrounds && pl.At != nil:
		out.in, out.at = proto.Grounds, *pl.At
		return out, true
	case pl.In == quest.InScene && pl.At != nil:
		c := p.q.scene
		if c == nil || q == nil || c.quest != q.ID || c.id != scene {
			return out, false
		}
		out.in, out.at = c.in, c.stage.At(*pl.At)
		return out, true
	}
	return out, false
}

// isAt says whether a keeper is at a place of the step they look at.
func (s *Server) isAt(p *player, v questView, pl quest.Place) bool {
	x, y, z := int(math.Floor(p.pos[0])), int(math.Floor(p.pos[1])), int(math.Floor(p.pos[2]))
	switch {
	case pl.In == quest.InOwnLand:
		return p.in == proto.Land && s.land.Owner(s.land.HexAt(x, z)) == p.number
	case pl.In == quest.InDungeon:
		r := s.dungeonOf(p.in)
		return r != nil && r.delve != nil && r.delve.d.ID == pl.ID
	case pl.In == quest.InKeep && pl.ID != "":
		r, ok := s.land.KeepSecrets().Room(pl.ID)
		return ok && p.in == proto.Land && x >= r.X0 && x < r.X1 && y >= r.Y0-1 && y < r.Y1 && z >= r.Z0 && z < r.Z1
	}
	at, ok := s.questPlace(p, v.q, v.q.SceneOf(v.i), pl)
	return ok && p.in == at.in && isNear(p.pos, at.at, at.reach)
}

// standsIn says whether feet may be at a cell of a world: solid under it, and
// room for a body.
func (s *Server) standsIn(in, x, y, z int) bool {
	w := s.blocksOf(in)
	return w != nil && w.At(x, y-1, z).Solid() && !w.At(x, y, z).Solid() && !w.At(x, y+1, z).Solid()
}

// onFloor puts a place on the floor nearest to it, up or down by at most so
// many blocks; where there is none it stays as it is.
func (s *Server) onFloor(in int, at [3]float64, most int) [3]float64 {
	x, y, z := int(math.Floor(at[0])), int(math.Round(at[1])), int(math.Floor(at[2]))
	for d := range most + 1 {
		for _, up := range [2]int{d, -d} {
			if s.standsIn(in, x, y+up, z) {
				at[1] = float64(y + up)
				return at
			}
		}
	}
	return at
}

// castPlace is where one of the cast is for a keeper.
type castPlace struct {
	in  int
	pos [3]float64
	yaw float64
	// size is how many times as large as they are they stand there, 0 for once,
	// and clip what they do there, "" for what tellCast says.
	size float64
	clip string
}

// castAt finds one of the cast for a keeper: where their step has them, in
// the scene they are in, or at their own place in cast.json. One who has none
// waits by the keeper's hearth while a step of the world wants them, so that
// nobody is ever looked for in vain. Whoever a step in a set piece is about is
// in there and nowhere else, and only its way in is marked. ok is false for one
// who is nowhere.
func (s *Server) castAt(p *player, who string) (castPlace, bool) {
	return s.castFrom(p, who, 0)
}

func (s *Server) castFrom(p *player, who string, deep int) (castPlace, bool) {
	m, ok := s.questBook().Cast.Member(who)
	if !ok || deep > 4 {
		return castPlace{}, false
	}
	// A place near someone else is where they are.
	find := func(q *quest.Quest, scene string, pl quest.Place) (castPlace, bool) {
		if pl.Near != "" {
			if pl.Near == who {
				return castPlace{}, false
			}
			c, ok := s.castFrom(p, pl.Near, deep+1)
			c.pos[0] += 2
			return c, ok
		}
		at, ok := s.questPlace(p, q, scene, pl)
		return castPlace{in: at.in, pos: at.at}, ok
	}
	v, on := s.current(p)
	if on {
		scene := v.q.SceneOf(v.i)
		switch {
		case v.s.Protect != nil && v.s.Protect.Who == who:
			if c, ok := find(v.q, scene, v.s.Protect.At); ok {
				return c, true
			}
		case p.q.walk != nil && p.q.walk.key == v.key() && p.q.walk.who == who:
			return s.walkerAt(p, v, who), true
		}
		if f := v.s.Follow; f != nil && f.Who == who && p.q.walk == nil && f.Path[0].In == quest.InBuild {
			return castPlace{}, false // what they are shown is still being found
		}
		if c, ok, is := s.personAt(p, v, who, find); is {
			return c, ok
		}
	}
	if c := p.q.scene; c != nil {
		for _, m := range c.stage.Cast {
			if m.Who == who && c.stage.Seats && s.seat(who) > 0 {
				if !s.supper(p, who) {
					return castPlace{}, false // an empty chair (quest_seats.go)
				}
				return castPlace{in: c.in, pos: m.At, yaw: m.Yaw * math.Pi / 180}, true
			}
			if m.Who == who {
				if s.now < c.started+m.After {
					return castPlace{}, false // still on the way
				}
				return castPlace{in: c.in, pos: m.At, yaw: m.Yaw * math.Pi / 180}, true
			}
		}
		if who == oldKeeper {
			if at, ok := s.giantTalks(c); ok {
				return at, true
			}
		} else if on && stepWho(v.s) == who && v.q.SceneOf(v.i) == c.id {
			at := c.stage.Start.At
			sin, cos := math.Sincos(c.stage.Start.Yaw * math.Pi / 180)
			at[0], at[2] = at[0]+cos*4, at[2]+sin*4
			if !c.stage.Holds(at) {
				at = c.stage.Start.At
			}
			return castPlace{in: c.in, pos: s.onFloor(c.in, at, 6)}, true
		}
	}
	if c := &p.q.call; c.who == who && c.on && !s.wanted(p, who) {
		return c.at, true
	}
	if m.Place != nil {
		if c, ok := find(nil, "", *m.Place); ok {
			c.yaw = m.Yaw * math.Pi / 180
			return c, true
		}
	}
	if s.wanted(p, who) {
		at := s.hearthOf(p)
		at[0] += 4
		return castPlace{in: proto.Land, pos: s.onFloor(proto.Land, at, 12)}, true
	}
	return castPlace{}, false
}

// isWhere says whether a keeper is where a step takes place: in its set piece,
// or anywhere for a step that has none.
func (p *player) isWhere(v questView) bool {
	id, c := v.q.SceneOf(v.i), p.q.scene
	if c != nil && c.supper {
		return false
	}
	return id == "" || c != nil && c.id == id && c.quest == v.q.ID
}

// wanted says whether a step of a keeper's is about one of the cast, or has a
// place by them, where the keeper is.
func (s *Server) wanted(p *player, who string) bool {
	for _, v := range s.views(p) {
		if !p.isWhere(v) {
			continue
		}
		if stepWho(v.s) == who || v.q.StepNear(v.i, who) {
			return true
		}
	}
	return false
}

// wayIn gives where a keeper goes into a step's scene: its marker, if that is
// in the world, else the last place of the steps before it, else their own
// hearth.
func (s *Server) wayIn(p *player, v questView) questSpot {
	if m := v.s.Marker; m != nil && m.In != quest.InScene {
		if at, ok := s.questPlace(p, v.q, "", *m); ok {
			return at
		}
	}
	for i := v.i - 1; i >= 0; i-- {
		var last quest.Place
		found := false
		v.q.StepPlaces(i, func(pl quest.Place) {
			if pl.In != quest.InScene && pl.In != quest.InDungeon {
				last, found = pl, true
			}
		})
		if w := stepWho(&v.q.Steps[i]); w != "" && !found {
			last, found = quest.Place{Near: w}, true
		}
		if m := v.q.Steps[i].Marker; m != nil && m.In != quest.InScene && m.In != quest.InDungeon {
			last, found = *m, true
		}
		if v.q.SceneOf(i) != "" {
			found = false // that place is inside a scene as well
			if m := v.q.Steps[i].Marker; m != nil && m.In != quest.InScene {
				last, found = *m, true
			}
		}
		if found {
			if at, ok := s.questPlace(p, v.q, "", last); ok && at.in < sceneBase {
				return at
			}
		}
	}
	return questSpot{in: proto.Land, at: s.hearthOf(p), reach: 6}
}
