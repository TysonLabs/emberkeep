package server

import (
	"math"
	"slices"

	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
)

// People of a step (quest.Person): who is elsewhere, nowhere or behind the
// keeper while it lasts, a thing that goes round from one to the next, and
// what a hint makes them do. As all of the engine's moment it is each
// keeper's own, and is made again from the journal.

const (
	roundReach = questTalkReach // how near one of the round must be to be given it
	followStep = 0.75           // a crumb of the keeper's way each so many blocks
	followFast = 12.0           // blocks a second: a keeper runs 9, so they catch up
	followLost = 40.0           // farther than this they are beside the keeper again
	followBig  = 7.0            // how far behind a seated giant walks
	followTiny = 2.5            // and anyone small
	waveEvery  = 10.0           // after the Show hint, the one to talk to waves this often
	waveFor    = 3.0
	foundNear  = 3.5 // one who finds a keeper is this near them
)

// questPeople is where those of a step who walk are.
type questPeople struct {
	in      int
	behind  map[string]*questTail
	finder  *questWalk
	helpAt  float64 // when the answer was shown
	helpFor string  // of which step
}

// questTail is one who walks behind a keeper, over the ground the keeper
// walked.
type questTail struct {
	pos [3]float64
	yaw float64
	way [][3]float64 // the keeper's crumbs still ahead of them
}

// tailKey names one of the cast, or a thing of a prop.
func tailKey(who, prop string, spot int) string {
	if who != "" {
		return who
	}
	return (quest.Prop{ID: prop}).Mark(spot) + "/"
}

// sayMid says a talk in the middle of a step. No talk is "". Where a big one
// would be in the way it is a small bubble that waits for nobody.
func (s *Server) sayMid(p *player, v questView, id string) {
	t, ok := v.q.Talk(id)
	if !ok {
		return
	}
	if v.s.Aside() && len(t.Choices) == 0 {
		p.out = append(p.out, proto.TalkOpened{Quest: v.q.ID, Talk: id, Who: speaker(v.q, id), Small: true})
		return
	}
	s.say(p, v.q, id, "")
}

// wrongOne tells a keeper that a thing was the wrong one: try again, with
// what the step says to it.
func (s *Server) wrongOne(p *player, v questView, d quest.Did) {
	n := v.q.Part(v.e, v.i).Count
	s.sayMid(p, v, v.s.For(p.journal).SaysAt(d, n, n, quest.Again))
	p.out = append(p.out, proto.QuestNote{Note: proto.NoteQuestAgain, Quest: v.q.ID, Step: v.s.ID, Count: n, Of: v.s.Of(), At: s.now, Prop: d.Prop, Spot: d.Spot})
}

// tellAnswer tells the friends who are on a quest too what a keeper answered.
func (s *Server) tellAnswer(p *player, quest, talk, choice string) {
	for _, o := range partyOf(p) {
		if o == p || !o.here {
			continue
		}
		if _, on := s.view(o, quest); on {
			o.out = append(o.out, proto.TalkAnswered{Who: p.number, Quest: quest, Talk: talk, Choice: choice})
		}
	}
}

// personAt gives where the step has one of the cast. is says that the step
// says so: then ok false is nowhere.
func (s *Server) personAt(p *player, v questView, who string, find func(*quest.Quest, string, quest.Place) (castPlace, bool)) (at castPlace, ok, is bool) {
	if f := v.s.Follow; f != nil && slices.Contains(f.Also, who) {
		if w := p.q.walk; w != nil && w.key == v.key() {
			return alongside(w, slices.Index(f.Also, who)), true, true
		}
	}
	i := slices.IndexFunc(v.s.People, func(o quest.Person) bool { return o.Who == who })
	if i < 0 {
		return at, false, false
	}
	switch o := v.s.People[i]; {
	case o.Gone:
		return at, false, true
	case o.Follows:
		if t := p.q.people.behind[tailKey(who, "", 0)]; t != nil {
			return castPlace{in: p.q.people.in, pos: t.pos, yaw: t.yaw}, true, true
		}
	case o.At != nil:
		if w := p.q.people.finder; w != nil && w.key == v.key() && w.who == who {
			return castPlace{in: w.in, pos: w.pos, yaw: w.yaw}, true, true
		}
		if c, ok := find(v.q, v.q.SceneOf(v.i), *o.At); ok {
			if c.yaw, c.size = o.Yaw*math.Pi/180, o.Size; o.At.In == quest.InBuild {
				c, ok = s.inHome(p, v, o, c) // quest_film.go
				return c, ok, true
			}
			return c, true, true
		}
		if o.At.In == quest.InBuild {
			return at, false, true // it is still being found
		}
	}
	return at, false, false
}

// walkerAt gives where the one who walks with a keeper is, as large as the step
// has them.
func (s *Server) walkerAt(p *player, v questView, who string) castPlace {
	w := p.q.walk
	c := castPlace{in: w.in, pos: w.pos, yaw: w.yaw}
	for _, o := range v.s.People {
		if o.Who == who {
			c.size = o.Size
		}
	}
	if t := &p.q.tour; t.key == w.key && t.stay > s.now {
		c.clip = t.clip // quest_film.go
	}
	return c
}

// alongside gives the place of the n-th who walk along with a walker: on their
// left, then on their right.
func alongside(w *questWalk, n int) castPlace {
	side := 1.8 * float64(n/2+1)
	if n%2 == 1 {
		side = -side
	}
	sin, cos := math.Sincos(w.yaw)
	return castPlace{in: w.in, pos: [3]float64{w.pos[0] - sin*side, w.pos[1], w.pos[2] + cos*side}, yaw: w.yaw}
}

// peopleProps gives the things of a prop that a step moves. is is false for a
// prop the step says nothing of, or does something else with.
func (s *Server) peopleProps(p *player, v questView, pr *quest.Prop) (out []proto.QuestProp, is bool) {
	i := slices.IndexFunc(v.s.People, func(o quest.Person) bool { return o.Prop == pr.ID })
	if i < 0 {
		return nil, false
	}
	if use, _ := uses(v.s, pr.ID); use != propIdle {
		return nil, false
	}
	o := v.s.People[i]
	for n := 1; n <= len(pr.Spots) && !o.Gone; n++ {
		e := proto.QuestProp{Quest: v.q.ID, Prop: pr.ID, Spot: n, Look: grownLook(v, pr.ID)}
		if o.At != nil {
			if at, ok := s.brought(p, v.q, v.q.SceneOf(v.i), *o.At, n); ok && at.in == p.in {
				e.Pos = at.at
				out = append(out, e)
			}
		} else if t := p.q.people.behind[tailKey("", pr.ID, n)]; t != nil && p.q.people.in == p.in {
			e.Pos, e.Yaw = t.pos, t.yaw
			out = append(out, e)
		} else if was, ok := p.q.props[questThing{v.q.ID, pr.ID, n}]; ok && t == nil {
			e.Pos, e.Yaw = was.Pos, was.Yaw // it sets off after the keeper with the next tick
			out = append(out, e)
		}
	}
	return out, true
}

// walkPeople moves those who walk behind a keeper, and one who comes to find
// them.
func (s *Server) walkPeople(p *player, v questView, dt float64) {
	g := &p.q.people
	if g.in != p.in {
		g.in, g.behind, g.finder = p.in, nil, nil
	}
	if p.q.helped && g.helpFor != v.key() {
		g.helpFor, g.helpAt = v.key(), s.now
	}
	now := map[string]*questTail{}
	n := 0
	put := func(key string, behind float64, was func() ([3]float64, bool)) {
		t := g.behind[key]
		gap := behind + 2*float64(n)
		n++
		if t == nil || flat(t.pos, p.pos) > followLost || math.Abs(t.pos[1]-p.pos[1]) > followLost {
			t = &questTail{pos: s.behindOf(p, gap)}
			if at, ok := was(); ok && g.behind[key] == nil && flat(at, p.pos) <= questShare && math.Abs(at[1]-p.pos[1]) <= questTall {
				t.pos = at // from where they stood
			}
		}
		t.follow(s.onFloor(p.in, p.pos, 3), gap, followFast*dt)
		now[key] = t
	}
	for _, o := range v.s.People {
		if !o.Follows {
			continue
		}
		if o.Who != "" {
			gap := followTiny
			if m, _ := s.questBook().Cast.Member(o.Who); m.Seat > 0 {
				gap = followBig
			}
			put(tailKey(o.Who, "", 0), gap, func() ([3]float64, bool) {
				c := p.q.cast[o.Who]
				return c.Pos, c.Shown
			})
			continue
		}
		pr, _ := v.q.Prop(o.Prop)
		for k := range pr.Spots {
			put(tailKey("", o.Prop, k+1), followTiny, func() ([3]float64, bool) {
				e, ok := p.q.props[questThing{v.q.ID, o.Prop, k + 1}]
				return e.Pos, ok
			})
		}
	}
	g.behind = now
	s.findKeeper(p, v, dt)
}

// behindOf gives a place a keeper has behind them, with nothing in the way.
func (s *Server) behindOf(p *player, far float64) [3]float64 {
	at := s.onFloor(p.in, p.pos, 8)
	for ; far >= 1; far -= 1 {
		if to, ok := s.stepTo(p.in, at, p.yaw+math.Pi, far); ok {
			return to
		}
	}
	return at
}

// follow walks after a keeper who is at now, as far as gap behind them.
func (t *questTail) follow(at [3]float64, gap, far float64) {
	last := t.pos
	if n := len(t.way); n > 0 {
		last = t.way[n-1]
	}
	if flat(last, at) >= followStep || math.Abs(last[1]-at[1]) > 1 {
		t.way = append(t.way, at)
	}
	long, from := 0.0, t.pos
	for _, w := range t.way {
		long, from = long+flat(from, w), w
	}
	w := questWalk{pos: t.pos, yaw: t.yaw}
	for left := min(far, long-gap); left > 0 && len(t.way) > 0; {
		d := dist3(w.pos, t.way[0])
		if !w.goTo(t.way[0], left) {
			break
		}
		left -= max(d, 1e-6)
		t.way = t.way[1:]
	}
	t.pos, t.yaw = w.pos, w.yaw
}

// findKeeper has one who finds (quest.Person.Finds) come to a keeper who was
// shown the answer and is still not where they could hide.
func (s *Server) findKeeper(p *player, v questView, dt float64) {
	i := slices.IndexFunc(v.s.People, func(o quest.Person) bool { return o.Finds })
	if i < 0 || v.s.Go == nil || !p.q.helped || p.down {
		p.q.people.finder = nil
		return
	}
	who := v.s.People[i].Who
	w := p.q.people.finder
	if w == nil || w.key != v.key() {
		c, ok := s.castAt(p, who)
		if !ok || c.in != p.in || flat(c.pos, p.pos) > questShare {
			// Too far for a walk: they come round the corner.
			c = castPlace{in: p.in, pos: s.behindOf(p, 12), yaw: p.yaw}
		}
		w = &questWalk{key: v.key(), who: who, in: c.in, pos: c.pos, yaw: c.yaw}
		p.q.people.finder = w
	}
	if flat(w.pos, p.pos) > foundNear || math.Abs(w.pos[1]-p.pos[1]) > questTall {
		w.goTo(p.pos, min(walkSpeed*dt, max(0.1, dist3(w.pos, p.pos)-foundNear/2)))
		return
	}
	s.credit(p, v, quest.Did{What: quest.DidReach})
}

// bringTo gives what a step does with a prop, and where a keeper takes it
// now: the next of a round, before its last place.
func (s *Server) bringTo(v questView, prop string) (stepUse, quest.Place) {
	use, to := uses(v.s, prop)
	if v.s.Carry != nil && use == propBrought {
		if who := s.nextStop(v); who != "" {
			return use, quest.Place{Near: who, Within: roundReach}
		}
	}
	return use, to
}

// nextStop gives who gets what goes round next, "" once all have had it.
func (s *Server) nextStop(v questView) string {
	return v.s.NextStop(v.e, s.questBook().There(v.q, v.i, v.of.journal))
}

// giveRound gives what goes round to the next who gets it, if they are near.
// It stays in hand. on says that the round is not over: it goes to no last
// place yet.
func (s *Server) giveRound(p *player, v questView, to quest.Place) (on, given bool) {
	who := ""
	if v.s.Carry != nil {
		who = s.nextStop(v)
	}
	if who == "" {
		return false, false
	}
	if len(p.q.talks) > 0 {
		return true, false // they are still talking to the last one
	}
	if p.q.helped && p.q.key == v.key() {
		to.Within = 2 * roundReach // the answer was shown: near is near enough
	}
	if at, ok := s.questPlace(p, v.q, v.q.SceneOf(v.i), to); ok && (at.in != p.in || !isNear(p.pos, at.at, at.reach)) {
		return true, false
	}
	// One who is nowhere holds nobody up.
	return true, s.credit(p, v, quest.Did{What: quest.DidGive, Who: who}) != quest.Nothing
}

// clipOf gives the movement of one of the cast that a hint asks for: the one
// to talk to waves, once the answer was shown.
func (s *Server) clipOf(p *player, who string) string {
	v, ok := s.current(p)
	if !ok || !p.q.helped || p.q.key != v.key() || p.q.people.helpFor != v.key() || len(p.q.talks) > 0 {
		return ""
	}
	_, with := stepTalk(v.s)
	if with == "" && v.s.Carry != nil {
		with = s.nextStop(v)
	}
	if with != who || math.Mod(s.now-p.q.people.helpAt, waveEvery) >= waveFor {
		return ""
	}
	return "wave"
}
