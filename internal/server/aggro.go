package server

import (
	"math"
	"math/rand/v2"
	"slices"

	"github.com/TysonLabs/emberkeep/internal/aggro"
	"github.com/TysonLabs/emberkeep/internal/encounter"
	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// Packs notice keepers, come for them, and give them up (#670). A pack is
// the creatures of one site of the open land, or of one dungeon room. Each
// creature looks round for itself. The first to notice a keeper it can see, or
// to be hit, calls the others of its pack that are near it, and they call
// nobody. They turn to the keeper for a moment, and then go for them. One that
// is too far from its home, or has not seen a keeper for a while, runs home:
// nothing harms or moves it on the way, and it is whole again there.
//
// Bosses have none of this (wits is nil): a site's arena or court, a
// dungeon's mini-bosses and its end boss. Nor have sparring, the quests'
// creatures and the old Keep's wards.

const (
	lookEach  = 0.25 // seconds between two looks round of a creature
	closeBy   = 3.0  // a keeper this near is seen, whatever is between
	leashSlip = 1.0  // a creature may stand this far past its leash, so that it gets there
	homeStuck = 2.0  // seconds held up on the way home before it is put there
	homeSlack = 3.0  // seconds more than twice the way home takes, at most
	resetTold = 0.25 // seconds between two tellings of a health that fills

	gaitWindow = 0.5 // seconds over which a keeper's speed is measured; two in a row count
)

// How a creature that gave up goes back.
const (
	staysHere = iota
	runsHome
	healsHome
)

// wits is what a creature of a pack knows of the keepers.
type wits struct {
	tune   *aggro.Tuning
	notice float64    // how near it notices a keeper
	own    bool       // it waits by itself for a keeper: no call reaches it (#578)
	home   [3]float64 // where it goes back to
	next   float64    // when it looks round next

	up     bool    // it goes for the keepers
	sure   bool    // it was hit: it comes even if the keeper leaves at once
	by     *player // who it noticed, or who hit it
	lost   *player // target hidden since the last look
	caller *thing  // who of the pack noticed them
	saw    float64 // when a keeper it goes for was last seen, and where
	sawAt  [3]float64

	back     int     // staysHere, runsHome or healsHome
	deadline float64 // when it is put home, however far it got
	held     float64 // how long it has not come nearer
	heals    float64 // when it began to heal, from had
	had      int
	told     float64
}

// evading says whether a creature is on its way home, or getting whole there:
// nothing harms, moves or holds it.
func (t *thing) evading() bool { return t.brain != nil && t.brain.wits.away() }

func (w *wits) away() bool { return w != nil && w.back != staysHere }

// roams says whether a creature's home is wherever it noticed somebody.
func (t *thing) roams() bool { d := t.den(); return d != nil && d.pocket.Role == encounter.Roam }

// lastOne says whether it is the last of its pack, who runs for it by
// himself (slinger.go).
func (t *thing) lastOne() bool { return t.brain.mood != nil && t.brain.mood.last }

// packs says whether a site's creatures are a pack, and not a boss's.
func (pk *pocket) packs() bool {
	return pk.zone.tune.Aggro != nil && pk.Role != encounter.Arena && pk.Role != encounter.Court
}

// leash is how far past a site's edge its creatures get.
func (pk *pocket) leash() float64 {
	if pk.arena != nil && pk.arena.sealed {
		return 0 // its edge is where they stop (#670)
	}
	if pk.packs() {
		return pk.zone.tune.Aggro.Leash
	}
	return pk.zone.tune.Leash
}

// things gives a site's creatures that are out.
func (pk *pocket) things() (out []*thing) {
	for _, sl := range pk.slots {
		if sl.thing != nil {
			out = append(out, sl.thing)
		}
	}
	return out
}

// packOf gives a creature's pack, itself too.
func (t *thing) packOf() []*thing {
	if d := t.den(); d != nil {
		return d.pocket.things()
	}
	return t.run.foes
}

// gait is how fast a keeper goes across the ground.
type gait struct {
	in     int
	from   [3]float64
	at     float64
	speeds [2]float64 // over the last two windows
}

// gaits measures every keeper's speed. A late report makes one window slow
// and the next one fast, and a waystone one very fast: neither is two fast
// ones in a row.
func (s *Server) gaits() {
	for _, p := range s.players {
		g := &p.gait
		switch dt := s.now - g.at; {
		case g.at == 0 || g.in != p.in:
			*g = gait{in: p.in, from: p.pos, at: s.now}
		case dt >= gaitWindow:
			g.speeds = [2]float64{flat(p.pos, g.from) / dt, g.speeds[0]}
			g.from, g.at = p.pos, s.now
		}
	}
}

func (g *gait) fast(speed float64) bool { return min(g.speeds[0], g.speeds[1]) >= speed }

// clearWay says whether no solid block is between two places. It walks the
// cells the line crosses, one by one, so no corner is missed and a long line
// costs no more than its length.
func clearWay(blocks *world.World, from, to [3]float64) bool {
	if blocks == nil {
		return true
	}
	var cell, step [3]int
	var next, each [3]float64 // the share of the line at the next side of a cell, and from side to side
	n := 0
	for i := range from {
		cell[i] = int(math.Floor(from[i]))
		end := int(math.Floor(to[i]))
		d := to[i] - from[i]
		next[i], each[i] = math.Inf(1), math.Inf(1)
		switch {
		case d > 0:
			step[i], each[i] = 1, 1/d
			next[i] = (float64(cell[i]+1) - from[i]) / d
		case d < 0:
			step[i], each[i] = -1, -1/d
			next[i] = (float64(cell[i]) - from[i]) / d
		}
		n += max(end-cell[i], cell[i]-end)
	}
	for ; ; n-- {
		if world.InWorld(cell[0], cell[1], cell[2]) && blocks.At(cell[0], cell[1], cell[2]).Solid() {
			return false
		}
		if n <= 0 {
			return true
		}
		i := 0
		if next[1] < next[i] {
			i = 1
		}
		if next[2] < next[i] {
			i = 2
		}
		cell[i] += step[i]
		next[i] += each[i]
	}
}

// spies says whether a creature has a view of a keeper: of their head or
// their chest, and of both from another height.
func (s *Server) spies(t *thing, p *player, ledge float64) bool {
	blocks := s.blocksOf(t.in)
	eye := func(pos [3]float64) [3]float64 { return [3]float64{pos[0], pos[1] + physics.EyeHeight, pos[2]} }
	low := clearWay(blocks, chest(t.pos), chest(p.pos))
	if high := math.Abs(t.pos[1]-p.pos[1]) > ledge; low != high {
		return low // seen on its own ground, or not seen from another
	}
	return clearWay(blocks, eye(t.pos), eye(p.pos))
}

// knows says whether a keeper is one a creature has to do with now.
func (s *Server) knows(t *thing, p *player) bool {
	return s.sees(t.run, p) && sameFloor(t, p) && t.minds(p)
}

func (w *wits) reach(p *player) float64 {
	reach := w.notice
	if !w.own && p.gait.fast(w.tune.FastSpeed) {
		reach = min(reach, w.tune.FastNotice)
	}
	return reach
}

// notices says whether a creature that looks round notices a keeper.
func (s *Server) notices(t *thing, p *player) bool {
	w := t.brain.wits
	return flat(t.pos, p.pos) <= w.reach(p) && s.knows(t, p) && s.spies(t, p, w.tune.Ledge)
}

// packTick has a pack look round, lose sight and turn back.
func (s *Server) packTick(pack []*thing) {
	for _, t := range pack {
		if t.brain == nil || t.brain.wits == nil || t.brain.wits.away() || t.lastOne() || !t.active(s.now) {
			continue
		}
		b, w := t.brain, t.brain.wits
		if w.up && s.now < b.alert && !w.sure {
			from := t
			if s.has(w.caller) {
				from = w.caller
			}
			if !s.knows(t, w.by) || flat(from.pos, w.by.pos) > from.brain.wits.reach(w.by) {
				s.calmsDown(t) // they left before it came
				continue
			}
		}
		if w.up && !t.rooted() && flat(t.pos, w.home) > w.tune.Leash {
			s.packHome(t, pack)
			continue
		}
		if s.now < w.next {
			continue
		}
		w.next = s.now + lookEach
		if !w.up {
			if t.asleep(s.now) {
				continue
			}
			for _, p := range t.run.players {
				if s.notices(t, p) {
					s.rouse(t, p, false)
					break
				}
			}
			continue
		}
		if p := b.target; p != nil && s.knows(t, p) && (flat(t.pos, p.pos) <= closeBy || s.spies(t, p, w.tune.Ledge)) {
			for _, o := range pack { // those after the same keeper tell each other
				if o.brain != nil && o.brain.wits != nil && (o == t || o.brain.target == p) {
					o.brain.wits.saw, o.brain.wits.sawAt, o.brain.wits.lost = s.now, p.pos, nil
				}
			}
		} else if w.saw < s.now {
			w.lost = p
		}
		if s.now >= w.saw+w.tune.Sight {
			s.packHome(t, pack)
		}
	}
}

// rouse has a creature that noticed a keeper, or was hit by one, and those of
// its pack near it go for them, after a moment in which they turn to them.
// One of them barks for all.
func (s *Server) rouse(t *thing, p *player, hit bool) {
	w := t.brain.wits
	if w == nil || w.away() || t.lastOne() {
		return
	}
	if w.up {
		if hit {
			w.sure, w.saw, w.sawAt, w.lost = true, s.now, p.pos, nil
		}
		return
	}
	pack := t.packOf()
	bark, squeals := true, false
	var called []*thing
	for _, o := range pack {
		if o.brain == nil || o.brain.wits == nil {
			continue
		}
		k := o.brain.wits
		if k.up {
			bark = false // the pack is up already
			continue
		}
		if o == t || !k.own && !k.away() && !o.lastOne() && o.health > 0 && flat(o.pos, t.pos) <= w.tune.Call {
			called = append(called, o)
			squeals = squeals || !hit && manners[o.kind].antics != nil
		}
	}
	if d := t.den(); d != nil && !hit { // a hit's fight begins with the next Tick, once its harm is done
		s.packFight(d.pocket)
	}
	for _, o := range called {
		b, k := o.brain, o.brain.wits
		k.up, k.sure, k.by, k.caller, k.saw, k.sawAt = true, hit, p, t, s.now, p.pos
		if o.roams() {
			k.home = o.pos
		}
		b.target, b.looked = p, s.now
		s.alerts(o, bark && !squeals && o == t)
	}
	if d := t.den(); d != nil {
		d.pocket.roused, d.pocket.lastIn = true, s.now
		if squeals {
			s.spotted(called)
		}
	}
}

// alerts starts the moment in which a creature turns to a keeper before it
// goes for them. The Acorn Slinger has a way of his own (spotted).
func (s *Server) alerts(t *thing, bark bool) {
	d := t.den()
	b := t.brain
	if b == nil {
		return
	}
	long := 0.0
	switch {
	case b.wits != nil:
		long = b.wits.tune.Alert
	case d != nil && d.pocket.zone.tune.Aggro != nil:
		long = d.pocket.zone.tune.Aggro.Alert
	}
	b.alert = s.now + long
	if long == 0 || manners[t.kind].antics != nil {
		return
	}
	amount := 0.0
	if bark {
		amount = 1
	}
	s.thingStatus(t, proto.StatusAlert, 0, amount, b.alert)
}

// stares turns a creature to its target for as long as its alert lasts, and
// says whether it does.
func (s *Server) stares(t *thing) bool {
	b := t.brain
	if s.now >= b.alert {
		return false
	}
	p := b.target
	if p == nil && b.wits != nil {
		p = b.wits.by
	}
	if p != nil && flat(p.pos, t.pos) > 0 {
		s.placeMoved(t, t.pos, math.Atan2(p.pos[2]-t.pos[2], p.pos[0]-t.pos[0]))
	}
	return true
}

// calmsDown has a creature forget the keepers where it stands.
func (s *Server) calmsDown(t *thing) {
	b, w := t.brain, t.brain.wits
	if s.now < b.alert && manners[t.kind].antics == nil {
		s.thingStatus(t, proto.StatusAlert, 0, 0, s.now)
	}
	b.alert, b.target, b.taunt, b.tauntUntil, b.attacked = 0, nil, nil, 0, false
	w.up, w.sure, w.by, w.caller, w.lost = false, false, nil, nil, nil
	s.calmed(t)
	if d := t.den(); d != nil {
		d.pocket.hush = 0
	}
}

// packHome has a creature give up, and with it those of its pack that go for
// the same keeper or for nobody: one keeper who runs does not end another's
// fight.
func (s *Server) packHome(t *thing, pack []*thing) {
	p := t.brain.target
	for _, o := range pack {
		if b := o.brain; b != nil && b.wits != nil && b.wits.up && !o.lastOne() && (o == t || b.target == nil || b.target == p) {
			s.evade(o)
		}
	}
}

// evade starts a creature's way home: it lets go of its attack, and of all
// that slows, holds or staggers it.
func (s *Server) evade(t *thing) {
	w := t.brain.wits
	s.calmsDown(t)
	s.clearStates(t)
	w.back, w.held = runsHome, 0
	w.deadline = s.now + homeSlack
	if speed := t.walks() * w.tune.HomeSpeed; speed > 0 {
		w.deadline += 2 * flat(t.pos, w.home) / speed
	}
	s.thingStatus(t, proto.StatusEvading, 0, 0, w.deadline+w.tune.Heal)
}

// clearStates ends what a creature is in the middle of, its attack and all
// that keepers have done to it but the harm, and tells the games.
func (s *Server) clearStates(t *thing) {
	b, k := t.brain, &t.parts
	if b.winding() {
		s.giveUp(t, s.now, s.now)
	} else if b.attack != nil && !b.closed {
		s.tellThing(t, proto.Closed{ID: t.id, At: s.now})
	}
	b.attack, b.in, b.more = nil, nil, nil
	s.steadied(t) // #639
	for _, told := range []struct {
		what  int
		until float64
	}{{proto.StatusDrowsy, s.drowsyUntil(t)}, {proto.StatusAsleep, k.sleepUntil}, {proto.StatusWander, k.wanderUntil},
		{proto.StatusHeld, k.stopUntil}, {proto.StatusOpen, k.openUntil}} {
		if s.now < told.until {
			s.thingStatus(t, told.what, 0, 0, s.now)
		}
	}
	if s.now < t.pinUntil {
		t.pinUntil = 0
		s.tellThing(t, proto.Pinned{Thing: t.id, Until: s.now})
	}
	t.parts = thingParts{}
}

// goesHome moves a creature that gave up on to now, and says whether there is
// one: home past everybody, and whole there. One with no way home is put
// there after a while, so none stays out of reach for ever.
func (s *Server) goesHome(t *thing) bool {
	w := t.brain.wits
	if !w.away() {
		return false
	}
	if dt := s.now - t.brain.at; w.back == runsHome && dt > 0 {
		far := flat(t.pos, w.home)
		step := min(far, t.walks()*s.nightPace(t)*w.tune.HomeSpeed*dt)
		if far > strollNear && !t.rooted() {
			to := [3]float64{t.pos[0] + (w.home[0]-t.pos[0])/far*step, t.pos[1], t.pos[2] + (w.home[2]-t.pos[2])/far*step}
			s.moveTo(t, to, math.Atan2(w.home[2]-t.pos[2], w.home[0]-t.pos[0]))
			if far-flat(t.pos, w.home) < step/4 {
				w.held += dt
			} else {
				w.held = 0
			}
		}
		there := t.rooted() || flat(t.pos, w.home) <= strollNear
		if !there && (w.held >= homeStuck || s.now >= w.deadline) {
			s.putHome(t)
			there = true
		}
		if there {
			w.back, w.heals, w.had, w.told = healsHome, s.now, t.health, s.now
			s.thingStatus(t, proto.StatusEvading, 0, 0, s.now+w.tune.Heal)
		}
	}
	if w.back == healsHome {
		done := s.now >= w.heals+w.tune.Heal
		if done || s.now >= w.told+resetTold {
			health := t.most
			if !done {
				health = min(t.most, max(t.health, w.had+int(float64(t.most-w.had)*(s.now-w.heals)/w.tune.Heal)))
			}
			w.told = s.now
			if health != t.health {
				t.health, t.owed = health, 0
				s.tellThing(t, t.said())
			}
		}
		if done {
			w.back, w.next = staysHere, 0
			t.notches = 0 // whole again: they give their orbs again (#670)
			if d := t.den(); d != nil {
				d.goal, d.held, d.rest = w.home, 0, s.now+strollStuck
			}
			s.thingStatus(t, proto.StatusEvading, 0, 0, s.now)
		}
	}
	return true
}

// putHome puts a creature at its home, or if somebody has built there,
// somewhere else on its site.
func (s *Server) putHome(t *thing) {
	w := t.brain.wits
	if d := t.den(); d != nil {
		x, y, z := int(math.Floor(w.home[0])), int(math.Round(w.home[1])), int(math.Floor(w.home[2]))
		if !s.standable(x, y, z) {
			at, ok := s.pocketPlace(d.pocket, rand.New(rand.NewPCG(d.pocket.hash, uint64(t.id))), t.girth)
			if !ok {
				return // it is whole again where it stands
			}
			w.home = at
		}
	}
	s.placeMoved(t, w.home, t.yaw)
}

// hunts walks a creature that sees no keeper to where it saw the last one.
func (s *Server) hunts(t *thing) {
	w := t.brain.wits
	d, dt := flat(t.pos, w.sawAt), s.now-t.brain.at
	if d <= closeIn || !(dt > 0) {
		return
	}
	step := s.pace(t) * dt
	s.stride(t, (w.sawAt[0]-t.pos[0])/d, (w.sawAt[2]-t.pos[2])/d, min(step, d-closeIn), step)
}

// packFight begins the fight of a pack as the first of it is roused.
func (s *Server) packFight(pk *pocket) {
	if pk.fought {
		return
	}
	pk.fought, pk.touched = true, true
	if !slices.ContainsFunc(pk.slots, func(sl *wardSlot) bool { return sl.den.beaten }) {
		pk.dawn = false // a whole pack's fight starts after that sunrise
	}
	s.fightBegins(pk)
	s.pocketWhole(pk, pk.zone.tune.Party(max(s.pocketThere(pk), s.scene.Party)), false)
}

// pocketThere gives how many keepers count for a site's strength: one who is
// safe at home makes it no harder for the others.
func (s *Server) pocketThere(pk *pocket) (n int) {
	for _, p := range s.packs.ward.run.players {
		if pk.joined(p.pos) && (pk.home == nil || !pk.home(p.pos)) {
			n++
		}
	}
	return n
}
