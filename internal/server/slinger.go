package server

import (
	"cmp"
	"math"
	"slices"

	"github.com/TysonLabs/emberkeep/internal/creature"
	"github.com/TysonLabs/emberkeep/internal/footing"
	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The Acorn Slinger's ways: a greedy little show-off who cannot help
// himself. He carries three acorns and must dig for more, gloats when he
// hits, bolts from whoever comes near but tires of it, can have his acorn
// batted back at him, hides behind the others of his pack, and runs for it
// when he is the last of them. Each is told as a Status, which a game plays
// as a clip of his; the clips last as long as these times.
type antics struct {
	acorns int // how many he carries: each attack takes one
	bolts  int // how many times he bolts before he is puffed out
	// near is how near a keeper comes before he bolts, and brave the same
	// with a friend about.
	near, brave float64
	// boltPace, digPace and fleePace are how fast he runs from a keeper, to
	// somewhere to dig, and for good. A keeper walks at 9 and sprints at 14.
	boltPace, digPace, fleePace float64
	cover                       float64 // how far behind a friend he stands
	back                        float64 // how near a keeper he hides at most
	bonk                        int     // the harm of his own acorn
}

var slinger = &antics{acorns: 3, bolts: 2, near: 3.5, brave: 2.2, boltPace: 12, digPace: 10, fleePace: 10.5, cover: 1.7, back: 6, bonk: 4}

// How long each of his moods lasts, in seconds.
const (
	gloatFor = 2.4
	emptyFor = 0.9
	digRun   = 0.9
	digFor   = 2.4
	boltFor  = 0.55
	puffFor  = 2.4
	dazeFor  = 2.6
	fleeFor  = 7.0
	spotFor  = 1.5
	boastFor = 2.6
	// squealAt is how long into both he squeals: his pack waits for it.
	squealAt = 0.7
	// A keeper bats an acorn back with a blow that lands so long before it
	// arrives or so long after, or with a shield that is up.
	batBefore, batAfter = 0.12, 0.18
	batArc              = 2 * math.Pi / 3 // of the way they face
	packReach           = 12.0            // how far off one of his run is still a friend
)

// Why he runs.
const (
	runBolts = iota
	runDigs
	runFlees
)

// mood is what a creature with antics is up to.
type mood struct {
	acorns, bolts int
	what          int // the Status he is in, or 0
	from, until   float64
	why           int  // of StatusPanics
	gloats        bool // he hit someone, and will gloat when he is done
	stands        bool // rested, and will not bolt until he has struck or the keeper is gone
	pack          bool // he has had company
	last          bool // he is the last of it, and runs for it
}

func (b *brain) moodOf(m *antics) *mood {
	if b.mood == nil {
		b.mood = &mood{acorns: m.acorns, bolts: m.bolts}
	}
	return b.mood
}

// feels puts a creature in a mood for so long from a moment, and tells it.
// An attack that has hit ends there.
func (s *Server) feels(t *thing, what int, at, long float64) {
	b := t.brain
	k := b.mood
	k.what, k.from, k.until = what, at, at+long
	if b.attack != nil {
		b.ready = max(b.ready, b.recoverAt(t))
		b.attack, b.in, b.more = nil, nil, nil
	}
	s.thingStatus(t, what, 0, 0, k.until)
	if k.open() {
		s.tellThing(t, proto.Opened{ID: t.id, At: at, Until: k.until})
	}
}

func (k *mood) open() bool {
	return k.what == proto.StatusDigs || k.what == proto.StatusPuffed || k.what == proto.StatusDazed
}

// friends gives how many others of his pack are about, and the nearest that
// is not a slinger too, to hide behind.
func (s *Server) friends(t *thing) (n int, front *thing) {
	for _, o := range t.run.foes {
		if o == t || o.brain == nil || o.den() != nil && t.den() != nil && o.den().pocket != t.den().pocket || flat(o.pos, t.pos) > packReach && t.den() == nil {
			continue
		}
		n++
		if manners[o.kind].antics == nil && flat(o.pos, t.pos) <= packReach && (front == nil || flat(o.pos, t.pos) < flat(front.pos, t.pos)) {
			front = o
		}
	}
	return n, front
}

// antic is the turn of a creature with antics that has no attack under way,
// in place of roam's. It says whether it took it. p is its target, or nil.
func (s *Server) antic(t *thing, m *antics, p *player) bool {
	b := t.brain
	k := b.moodOf(m)
	dt := s.now - b.at
	if k.what != 0 {
		if s.now < k.until {
			if k.what == proto.StatusPanics && dt > 0 {
				s.bolts(t, m, k, dt)
			}
			return true
		}
		was := k.what
		k.what = 0
		switch was {
		case proto.StatusEmpty:
			k.why = runDigs
			s.feels(t, proto.StatusPanics, s.now, digRun)
			return true
		case proto.StatusPanics:
			switch k.why {
			case runDigs:
				s.feels(t, proto.StatusDigs, s.now, digFor)
				return true
			}
			b.ready = min(b.ready, s.now) // he turns and shoots
		case proto.StatusDigs:
			k.acorns = m.acorns
			b.ready = s.now
		case proto.StatusPuffed, proto.StatusDazed:
			k.bolts, k.stands = m.bolts, true
			b.ready = min(b.ready, s.now)
		}
	}
	if p == nil || !sameFloor(t, p) {
		return false
	}
	n, _ := s.friends(t)
	switch d := flat(p.pos, t.pos); {
	case n > 0:
		k.pack = true
	case k.pack && t.den() != nil && !k.last:
		k.last, k.why = true, runFlees
		s.feels(t, proto.StatusPanics, s.now, fleeFor)
		return true
	case d > m.near:
		k.stands = false
	}
	near := m.near
	if n > 0 {
		near = m.brave
	}
	switch {
	case k.gloats:
		k.gloats = false
		s.feels(t, proto.StatusGloats, s.now, gloatFor)
	case k.acorns <= 0:
		s.feels(t, proto.StatusEmpty, s.now, emptyFor)
	case k.stands || flat(p.pos, t.pos) > near:
		return false
	case k.bolts > 0:
		k.bolts--
		k.why = runBolts
		s.feels(t, proto.StatusPanics, s.now, boltFor)
	default:
		s.feels(t, proto.StatusPuffed, s.now, puffFor)
	}
	return true
}

// bolts takes him away from the nearest keeper, along whatever stops him.
func (s *Server) bolts(t *thing, m *antics, k *mood, dt float64) {
	var p *player
	for _, o := range t.run.players {
		if t.run.up(o) && sameFloor(t, o) && (p == nil || flat(o.pos, t.pos) < flat(p.pos, t.pos)) {
			p = o
		}
	}
	if p == nil {
		return
	}
	pace := [...]float64{runBolts: m.boltPace, runDigs: m.digPace, runFlees: m.fleePace}[k.why]
	step := pace * s.slowAt(t) * dt
	d := max(flat(p.pos, t.pos), 1e-9)
	fx, fz := (p.pos[0]-t.pos[0])/d, (p.pos[2]-t.pos[2])/d
	wx, wz, most := s.slither(t, p, fx, fz, step)
	s.stride(t, wx, wz, most, step)
}

// hides gives the way a creature with antics goes to stand behind one of
// its pack, as its target sees it, and how far; ok is false with nobody to
// hide behind from where it can still shoot.
func (s *Server) hides(t *thing, m *antics, p *player) (wx, wz, far float64, ok bool) {
	_, o := s.friends(t)
	if o == nil {
		return 0, 0, 0, false
	}
	d := flat(o.pos, p.pos)
	stand := max(d+m.cover, m.back)
	if d < 1 || stand > manners[t.kind].attack.Range-0.2 {
		return 0, 0, 0, false
	}
	to := [3]float64{p.pos[0] + (o.pos[0]-p.pos[0])/d*stand, t.pos[1], p.pos[2] + (o.pos[2]-p.pos[2])/d*stand}
	far = flat(to, t.pos)
	if far < 0.4 && flat(p.pos, t.pos) >= m.back-0.01 { // near enough: he does not fidget
		return (p.pos[0] - t.pos[0]) / max(flat(p.pos, t.pos), 1e-9), (p.pos[2] - t.pos[2]) / max(flat(p.pos, t.pos), 1e-9), 0, true
	}
	return (to[0] - t.pos[0]) / far, (to[2] - t.pos[2]) / far, far, true
}

// batted gives the keeper who bats the attack that lands at a moment back
// at whoever shot it, or nil: the nearest it would hit who faces it with a
// shield up, or with a blow that lands as it comes.
func (s *Server) batted(t *thing, at float64) *player {
	m, b := manners[t.kind], t.brain
	if m.antics == nil || b.attack != m.attack {
		return nil
	}
	var best *player
	for _, p := range t.run.players {
		if !t.run.up(p) || !sameFloor(t, p) || offWay(p, t.pos) > batArc/2 ||
			!b.inside(p.pos, physics.HalfWidth) || !b.inside(p.prev, physics.HalfWidth) ||
			best != nil && flat(best.pos, t.pos) <= flat(p.pos, t.pos) {
			continue
		}
		if d := t.den(); d != nil && d.pocket.home != nil && d.pocket.home(p.pos) {
			continue
		}
		if p.guard != nil && at >= p.guardFrom && at < p.guardUntil || p.swings(at) {
			best = p
		}
	}
	return best
}

// swings says whether a blow of a player's lands about a moment.
func (p *player) swings(at float64) bool {
	inWindow := func(lands float64) bool {
		return lands >= at-batBefore-1e-9 && lands <= at+batAfter+1e-9
	}
	if p.swungAt > 0 && inWindow(p.swungAt) {
		return true
	}
	for _, b := range p.blows {
		if b.bats() && inWindow(b.lands) {
			return true
		}
	}
	return false
}

// bats says whether a blow swings something: a shot and a skill put on the
// ground do not.
func (b blow) bats() bool { return b.skill.Shot == nil && b.skill.Spot == nil && b.skill.Harm > 0 }

// batBack sends his acorn home: it bonks him on the head, and he sits down
// seeing stars. It lands with the shots and not as the creatures think, so
// it may beat him.
func (s *Server) batBack(t *thing, p *player, at float64) {
	from, to := chest(p.pos), chest(t.pos)
	s.tellThing(t, proto.LobStopped{Thing: t.id, By: p.number, Back: true, Pos: from, At: at, Ground: t.brain.area.At})
	_, far := toward(from, to)
	hits := at + far/creature.BatSpeed
	k := t.brain.moodOf(manners[t.kind].antics)
	s.parts.dues = append(s.parts.dues, due{by: p, at: hits, do: func() {
		if t.run == nil || !slices.Contains(t.run.foes, t) || !s.mayHurt(p, t, hits) {
			return
		}
		if s.hurtBy(p, t, manners[t.kind].antics.bonk, hits, proto.CauseBlow) {
			s.defeat(t, hits)
			return
		}
		if k.last {
			return // he is off, and nothing stops him but a keeper
		}
		k.gloats = false
		s.feels(t, proto.StatusDazed, hits, dazeFor)
	}})
}

const (
	bombReach   = 2.8  // how near the giant acorn a keeper's blow sends it back
	fumbleAfter = 0.45 // how long into a trick he has something to drop
	backfire    = 12   // the harm of his own bomb or bazooka to him and his pack
)

// sentBack says whether a keeper sends the giant acorn back as it lies with
// its fuse burning: with a blow that swings something, facing it.
func (s *Server) sentBack(t *thing) bool {
	b := t.brain
	if b.landed || s.now < b.start+b.attack.Lands || s.now >= b.hitAt() {
		return false
	}
	at := b.area.At
	for _, p := range t.run.players {
		if t.run.up(p) && sameFloor(t, p) && p.swings(s.now) && flat(p.pos, at) <= bombReach && offWay(p, at) <= batArc/2 {
			s.backfires(t, p, at, s.now)
			return true
		}
	}
	return false
}

// fumbles has him drop what he is getting ready when a keeper's blow hurts
// him: it goes off at his own feet.
func (s *Server) fumbles(p *player, t *thing, at float64) {
	b := t.brain
	if b == nil || t.health <= 0 || !b.winding() || !manners[t.kind].trick(b.attack) {
		return
	}
	lets := b.start + b.attack.WindUp
	if b.attack.Throw > 0 {
		lets = b.start + b.attack.Throw
	}
	if at >= b.start+fumbleAfter && at < lets {
		s.backfires(t, p, t.pos, at)
	}
}

// backfires ends his trick on himself: what he threw or dropped comes to him
// from a place, wherever he runs, bursts, and hurts him and those of his pack
// about him.
func (s *Server) backfires(t *thing, p *player, from [3]float64, at float64) {
	b := t.brain
	hits := at + creature.BombHome(flat(from, t.pos))
	s.tellThing(t, proto.LobStopped{Thing: t.id, By: p.number, Back: true, Pos: chest(from), At: at, Ground: b.area.At})
	s.giveUp(t, at, hits)
	k := b.moodOf(manners[t.kind].antics)
	if !k.last {
		k.gloats, k.why = false, runBolts
		s.feels(t, proto.StatusPanics, at, hits-at+0.1)
	}
	s.parts.dues = append(s.parts.dues, due{by: p, at: hits, do: func() {
		if t.run == nil || !slices.Contains(t.run.foes, t) {
			return
		}
		for _, o := range slices.Clone(t.run.foes) {
			if o != t && flat(o.pos, t.pos) <= creature.BombBlast && s.mayHurt(p, o, hits) && s.hurtBy(p, o, backfire, hits, proto.CauseBlow) {
				s.defeat(o, hits)
			}
		}
		if !s.mayHurt(p, t, hits) {
			return
		}
		if s.hurtBy(p, t, backfire, hits, proto.CauseBlow) {
			s.defeat(t, hits)
			return
		}
		if !k.last {
			s.feels(t, proto.StatusDazed, hits, dazeFor)
		}
	}})
}

// fires is the hit of an attack that shoots along its strip: what it shoots
// reaches each keeper in its own time, and bursts on the first it hits.
func (s *Server) fires(t *thing, at float64) {
	b := t.brain
	a, area, land, in := b.attack, b.area, b.land, slices.Clone(b.in)
	harm := a.Harm
	if b.harm > 0 {
		harm = b.harm
	}
	ps := slices.Clone(t.run.players)
	slices.SortFunc(ps, func(p, q *player) int { return cmp.Compare(flat(p.pos, t.pos), flat(q.pos, t.pos)) })
	spent := false
	for i, p := range ps {
		lands := at + flat(p.pos, t.pos)/a.Speed
		s.parts.dues = append(s.parts.dues, due{by: p, at: lands, do: func() {
			if t.run == nil || !slices.Contains(t.run.foes, t) {
				return
			}
			hit, flew := false, !spent
			home := t.den() != nil && t.den().pocket.home != nil && t.den().pocket.home(p.pos)
			switch {
			case spent || home || !t.run.up(p) || !sameFloor(t, p):
			case footing.Inside(land, area, p.pos, physics.HalfWidth) && footing.Inside(land, area, p.prev, physics.HalfWidth):
				spent = true
				hit = !s.covered(t, p) && s.harm(p, t, t.hits(harm), lands)
			case slices.Contains(in, p):
				p.dodges++
				s.diaryDodge(p, t)
				s.lanternAdds(p, lanternDodge)
				s.tellThing(t, proto.Dodged{Who: p.number, ID: t.id, Count: p.dodges, At: lands})
				s.echoDodged(p, t, lands)
				s.questDodged(p, t)
			}
			if hit && t.brain.mood != nil {
				t.brain.mood.gloats = true
			}
			if flew && (spent || i == len(ps)-1) { // once: as it bursts, or passes the last
				s.diaryAttack(t, hit)
			}
		}})
	}
}

// spotted has those with antics of a pack that has just seen a keeper stop and
// stare, and then squeal; the others of the site only come then. One who
// got away before has something to say first.
func (s *Server) spotted(pack []*thing) {
	for _, t := range pack {
		if manners[t.kind].antics == nil || t.brain.attack != nil {
			continue
		}
		if k := t.brain.moodOf(manners[t.kind].antics); k.what != 0 || k.last {
			continue
		}
		what, long := proto.StatusSpots, spotFor
		if t.grudge() {
			what, long = proto.StatusBoasts, boastFor
		}
		s.feels(t, what, s.now, long)
		t.den().pocket.hush = s.now + squealAt
	}
}

// grudge says whether a creature is one that got away from its site before,
// and has come back.
func (t *thing) grudge() bool {
	d := t.den()
	return d != nil && d.grudge
}

// bears gives the site's grudge to one of those that could have got away.
func (pk *pocket) bears() {
	if !pk.grudge || slices.ContainsFunc(pk.slots, func(sl *wardSlot) bool { return sl.den.grudge && !sl.den.beaten }) {
		return
	}
	for _, sl := range pk.slots {
		if manners[sl.kind].antics != nil && !sl.den.beaten {
			sl.den.grudge = true
			return
		}
	}
}

// slipAway takes away those who got away from the keepers: no XP and no
// drop, and the site is as cleared as if they were beaten.
func (s *Server) slipAway(r *run) {
	for i := 0; i < len(r.foes); i++ {
		t := r.foes[i]
		if t.brain == nil || t.brain.mood == nil || !t.brain.mood.last || s.now < t.brain.mood.until {
			continue
		}
		s.diarySlipped(t)
		s.removeThing(t)
		s.tellThing(t, proto.Vanished{ID: t.id, At: s.now, Fade: true})
		s.pocketGone(r, t, false)
		i--
	}
}

// calmed gives a creature its first mood back, as it is made whole.
func (s *Server) calmed(t *thing) {
	b := t.brain
	if b.mood == nil {
		return
	}
	if b.mood.what != 0 {
		s.thingStatus(t, b.mood.what, 0, 0, s.now)
		if b.mood.open() && s.now < b.mood.until {
			s.tellThing(t, proto.Closed{ID: t.id, At: s.now})
		}
	}
	// His companions may fall while he runs home. He is still the last
	// of that pack when he returns, even though the mood itself ends.
	hadCompany := b.wits != nil && b.mood.pack
	b.mood = nil
	if hadCompany {
		b.moodOf(manners[t.kind].antics).pack = true
	}
}
