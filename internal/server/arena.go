package server

import (
	"math"
	"slices"

	"github.com/TysonLabs/emberkeep/internal/arenas"
	"github.com/TysonLabs/emberkeep/internal/dungeon"
	"github.com/TysonLabs/emberkeep/internal/encounter"
	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The arenas of bosses (#670): data/world/arenas.json, docs/architecture.md
// "Sealed arenas". A boss's site on the land has one for good, and the room of
// a dungeon's mini-boss or end boss while its foes are out.
//
// The fight begins when the boss notices, or is hit by, a keeper who stands
// inside. Everyone who stands there is in it then, and whoever walks in later.
// While it goes on a sealed arena's edge lets nobody in it out, and neither
// side harms the other across it. Whoever is put somewhere else (a warp, the
// way home, a bubble at the gate) or leaves the game has left it: the tick sees
// that by where they are, so none of those ways has to tell the arena.
//
// bossReset is the one way back to a whole boss: with everybody in the fight
// down or gone.

// arena is one boss's arena.
type arena struct {
	pocket *pocket // its site on the land, or nil
	run    *run    // its dungeon run, or nil
	edge   physics.Edge
	sealed bool   // whether the edge closes: not that of a court, which others walk through
	boss   *thing // the boss of the fight under way, or of the last

	on     bool
	phase  int     // proto.PhaseWhole, or PhaseHalf from its roar on (roars); bossReset takes it back
	from   float64 // when the fight began
	last   float64 // when a blow last did harm, either way
	left   float64 // when somebody who is up was last in it
	calm   float64 // no fight begins before this
	heard  float64 // when it may next be alerted from outside
	inside []*player
	came   []*player // everyone who was in this fight
}

// siteArena gives the arena of a boss's site, or nil for any other site.
func siteArena(pk *pocket) *arena {
	if pk.Role != encounter.Arena && pk.Role != encounter.Court {
		return nil
	}
	return &arena{pocket: pk, sealed: pk.Role == encounter.Arena, edge: physics.Edge{At: [2]float64{pk.X, pk.Z}, Radius: pk.Radius}}
}

// roomArena gives the arena of a dungeon's room, or nil for one with no boss.
func roomArena(r *run, place dungeon.Place) *arena {
	if !slices.ContainsFunc(place.Room.Foes, func(f dungeon.Foe) bool { return dungeon.MiniBoss(f.Kind) || f.Kind == dungeon.NatureElemental }) {
		return nil
	}
	lo, hi := place.Lo, place.Hi
	return &arena{run: r, sealed: true, edge: physics.Edge{
		At: [2]float64{(lo[0] + hi[0]) / 2, (lo[1] + hi[1]) / 2}, Half: [2]float64{(hi[0] - lo[0]) / 2, (hi[1] - lo[1]) / 2}}}
}

// world gives the world an arena is in.
func (a *arena) world() int {
	if a.run != nil {
		return a.run.in
	}
	return proto.Land
}

// arena gives the arena a creature fights in, or nil.
func (t *thing) arena() *arena {
	if d := t.den(); d != nil {
		return d.pocket.arena
	}
	if t.run != nil && t.run.delve != nil {
		return t.run.delve.arena
	}
	return nil
}

// stands says whether a keeper who is up stands where the fight takes them in.
func (a *arena) stands(p *player) bool {
	switch {
	case p.down || p.in != a.world():
		return false
	case !a.sealed:
		return a.pocket.fights(p.pos)
	case a.pocket != nil && math.Abs(p.pos[1]-a.pocket.y) > pocketTall:
		return false
	}
	in := arenas.Built().Enter
	if a.run != nil {
		in = 0 // its edge is the walls, and a keeper may stand against one
	}
	return a.edge.Holds(p.pos[0], p.pos[2], in)
}

// has says whether a keeper is in the fight, or with none under way, stands
// where one would take them in.
func (a *arena) has(p *player) bool {
	if a.on {
		return p.arena == a
	}
	return a.stands(p)
}

// shut says whether an arena's edge is closed.
func (a *arena) shut() bool { return a != nil && a.sealed && a.on }

// resting says whether a boss was just made whole, and no fight begins yet.
func (a *arena) resting(at float64) bool { return a != nil && !a.on && at < a.calm }

// walled says whether a closed edge, or that of a sealed arena with no fight
// yet, is between a keeper and a creature: neither harms the other.
func walled(p *player, t *thing) bool {
	if t.of != nil || t.kind == proto.Dummy {
		return false
	}
	a := t.arena()
	return a != nil && a.sealed && !a.has(p) || p.arena.shut() && p.arena != a
}

// bounces shows a keeper that their blow, which met a creature at a moment,
// does nothing across an arena's edge, or to a boss just made whole. The boss looks up, and no more.
func (s *Server) bounces(p *player, t *thing, at float64) {
	if p.down || t.in != p.in || t.hidden || t.run == nil || !t.run.has(p) || !t.active(at) || !walled(p, t) && !t.arena().resting(at) || s.now < p.bounced {
		return
	}
	p.bounced = s.now + bounceRest
	s.tellThing(t, proto.Hurt{ID: t.id, By: p.number, Health: t.health, Cause: proto.CauseBlow})
	if a := t.arena(); a != nil && !a.on && s.now >= max(a.heard, a.calm) {
		a.heard = s.now + heardRest
		s.alerts(t, true)
	}
}

const (
	bounceRest = 0.3 // seconds between two blows that a keeper is shown to bounce off
	heardRest  = 4.0 // and between two times that a boss looks up at one
	edgeLost   = 0.5 // a keeper this far outside a closed edge, in blocks, was put there
)

// enclosed gives where a keeper is whose game says they moved to a place: a
// closed edge holds the one it had inside.
func (p *player) enclosed(to [3]float64) [3]float64 {
	if a := p.arena; a.shut() && p.in == a.world() && a.edge.Holds(p.pos[0], p.pos[2], 0) {
		return a.edge.Keep(to)
	}
	return to
}

// arenaTick moves a boss's arena on to now: who came and who is gone, and
// whether the fight begins or is over with nobody left to fight.
func (s *Server) arenaTick(a *arena, r *run) {
	tune := arenas.Built()
	if !a.on {
		if s.now < a.calm {
			return
		}
		for _, p := range r.players {
			if a.stands(p) && (a.pocket == nil || s.noticed(a.pocket, p)) {
				s.arenaBegins(a, r)
				return
			}
		}
		return
	}
	n := len(a.inside)
	for _, p := range slices.Clone(a.inside) {
		stays := p.here && p.in == a.world() && r.has(p)
		if a.sealed {
			stays = stays && a.edge.Holds(p.pos[0], p.pos[2], -edgeLost)
		} else {
			stays = stays && a.pocket.fights(p.pos)
		}
		if !stays {
			a.leaves(p)
		}
	}
	changed := len(a.inside) != n
	changed = s.arenaJoins(a, r) || changed
	if changed {
		s.tellArena(a, 0)
	}
	up := slices.ContainsFunc(a.inside, func(p *player) bool { return !p.down || p.upAt > 0 || s.now < p.bubbleHeld })
	if up {
		a.left = s.now
	}
	switch {
	case s.now >= a.last+tune.Idle:
	case up || a.run != nil && s.spared(r): // or the Old Keeper stands them up (#485)
		return
	case !a.sealed && len(a.inside) == 0 && s.now < a.left+a.pocket.zone.tune.GiveUp:
		return // they stepped out of a court, and may step back
	}
	s.bossReset(a)
}

// arenaJoins takes in the keepers who stand in an arena, and says whether
// there were any.
func (s *Server) arenaJoins(a *arena, r *run) (any bool) {
	for _, p := range r.players {
		if p.arena == a || !a.stands(p) {
			continue
		}
		p.arena, any = a, true
		a.inside = append(a.inside, p)
		if !slices.Contains(a.came, p) {
			a.came = append(a.came, p)
		}
	}
	return any
}

func (a *arena) leaves(p *player) {
	a.inside = slices.DeleteFunc(a.inside, func(o *player) bool { return o == p })
	if p.arena == a {
		p.arena = nil
	}
}

// arenaBegins starts the fight with everyone who stands in an arena. A boss of
// the land keeps what the blow that began it took.
func (s *Server) arenaBegins(a *arena, r *run) {
	a.on, a.from, a.last, a.left, a.came = true, s.now, s.now, s.now, nil
	s.arenaJoins(a, r)
	if pk := a.pocket; pk != nil {
		if of := pk.things(); len(of) > 0 {
			a.boss = of[0]
		}
		pk.fought, pk.touched, pk.roused, pk.lastIn = true, true, true, s.now
		pk.dawn = false // the fight starts after that sunrise
		s.fightBegins(pk)
		s.pocketWhole(pk, pk.zone.tune.Party(max(len(a.inside), s.scene.Party)), false)
		for i, t := range pk.things() {
			s.alerts(t, i == 0)
		}
		s.spotted(pk.things())
	}
	s.tellArena(a, 0)
}

// arenaOpens ends the fight in an arena and opens its edge, whatever became of
// the boss.
func (s *Server) arenaOpens(a *arena) {
	if a == nil || !a.on {
		return
	}
	s.tellArena(a, s.now)
	a.on = false
	for _, p := range slices.Clone(a.inside) {
		a.leaves(p)
	}
}

// bossReset makes a boss whole and opens its arena: the one way a fight ends
// with the boss not beaten. Nothing of the fight is left: its phase, what its
// attack and its body were in the middle of, what burns on it, its Heroic mode
// and clock, and what it called up. Whatever a boss gets more is cleared here
// too. On the land the keepers who are down in it get up at its fog gate.
func (s *Server) bossReset(a *arena) {
	tune := arenas.Built()
	if a.pocket != nil {
		at := s.now // they get up together, that long after the last fall
		for _, p := range a.inside {
			if p.down {
				at = max(at, p.downAt+tune.Retry)
			}
		}
		for _, p := range a.inside {
			if p.down {
				p.gate, p.gateAt = a, at
				p.helped, p.revive = false, 0
			}
		}
	}
	s.parts.marks = keepIf(s.parts.marks, func(m *mark) bool {
		if m.on != nil && m.on.arena() == a {
			s.unmark(m)
			return false
		}
		return true
	})
	for _, p := range a.inside {
		s.endCounter(p) // of a parry (#635)
	}
	a.phase = proto.PhaseWhole
	s.arenaOpens(a)
	a.calm = s.now + tune.Calm
	if r := a.run; r != nil {
		// Somebody of the party is still up outside, or it is only idle: with
		// everybody down the party fell (fell), and may try again.
		dv := r.delve
		s.clearSeedlings(r)
		s.clearFoes(r)
		dv.boss = nil
		s.spawnRoom(r, dv.room, s.now)
		dv.arena.calm = a.calm
		r.calm = max(r.calm, a.calm) // nobody can hurt them before that, so they hurt nobody
		return
	}
	pk := a.pocket
	pk.fought, pk.roused = false, false
	s.fightEnds(pk)
	for _, sl := range pk.slots {
		t := sl.thing
		if t == nil {
			continue
		}
		s.burns = slices.DeleteFunc(s.burns, func(b *burn) bool { return b.t == t })
		if s.now < t.brain.alert {
			s.thingStatus(t, proto.StatusAlert, 0, 0, s.now)
		}
		t.brain.alert, t.brain.ready, t.brain.specialAt, t.brain.tricked = 0, 0, 0, nil
		s.clearStates(t)
		s.placeMoved(t, sl.at, sl.den.yaw)
		sl.den.goal, sl.den.rest, sl.den.held = sl.at, 0, 0
	}
	s.pocketWhole(pk, 1, true)
	if a.boss != nil {
		s.tellBar(a)
	}
}

// phaseIs moves the fight of an arena's boss on to a phase, or back, and tells
// everyone with its bar. Any other creature has none.
func (s *Server) phaseIs(t *thing, phase int) {
	if a := t.arena(); a != nil && a.boss == t && a.phase != phase {
		a.phase = phase
		s.tellBar(a)
	}
}

// tellBar tells everyone with an arena's bar how its boss is now.
func (s *Server) tellBar(a *arena) {
	for _, p := range s.players {
		if p.here && p.bossBar == a {
			p.out = append(p.out, a.said())
		}
	}
}

// said gives how the boss of the land in an arena is, for its bar.
func (a *arena) said() proto.Boss {
	return proto.Boss{ID: a.boss.id, Kind: a.boss.kind, Phase: a.phase, Health: a.boss.health}
}

// tellArena tells everyone in its world how a sealed arena is. until is when
// it opens, 0 while it is shut.
func (s *Server) tellArena(a *arena, until float64) {
	if a.shut() && a.boss != nil {
		s.tellIn(a.world(), nil, a.seal(until))
	}
}

func (a *arena) seal(until float64) proto.Arena {
	e := proto.Arena{Boss: a.boss.id, At: [3]float64{a.edge.At[0], a.boss.pos[1], a.edge.At[1]}, Radius: a.edge.Radius, Half: a.edge.Half, From: a.from, Until: until}
	if a.pocket != nil {
		e.At[1] = a.pocket.y
	}
	for _, p := range a.inside {
		e.Inside = append(e.Inside, p.number)
	}
	slices.Sort(e.Inside)
	return e
}

// toldArenas tells a keeper who comes into a world which arenas are shut.
func (s *Server) toldArenas(p *player) {
	told := func(a *arena) {
		if a.shut() && a.world() == p.in && a.boss != nil {
			p.out = append(p.out, a.seal(0))
		}
	}
	if s.packs != nil {
		for _, pk := range s.packs.pockets {
			told(pk.arena)
		}
	}
	for _, r := range s.dungeons {
		told(r.delve.arena)
	}
}

// bossBars tells each keeper in the fight with a boss of the land of its bar,
// and that it is gone, with no health, as they are in it no more. One who is
// down there sees it until they are up.
func (s *Server) bossBars() {
	for _, p := range s.players {
		if !p.here {
			p.bossBar = nil
			continue
		}
		a := p.arena
		if a == nil && p.down {
			a = p.gate
		}
		if a != nil && (a.pocket == nil || a.boss == nil || !s.has(a.boss)) {
			a = nil
		}
		if a == p.bossBar {
			continue
		}
		if was := p.bossBar; was != nil {
			gone := was.said()
			gone.Health = 0
			p.out = append(p.out, gone)
		}
		if p.bossBar = a; a != nil {
			p.out = append(p.out, a.said())
		}
	}
}

// fogGate gives where a keeper who fell in the fight of an arena of the land
// gets up, and which way they face: on safe ground right outside its edge, on
// the side they came in from.
func (s *Server) fogGate(p *player) (at [3]float64, yaw float64, ok bool) {
	a := p.arena
	if a == nil {
		a = p.gate
	}
	if a == nil || a.pocket == nil {
		return at, 0, false
	}
	tune, pk := arenas.Built(), a.pocket
	faces := func(at [3]float64) ([3]float64, float64, bool) {
		return at, math.Atan2(pk.Z-at[2], pk.X-at[0]), true
	}
	from := p.pos
	if p.safeSpot != nil {
		from = *p.safeSpot // the last safe ground is where they came in
		if pk.away(from) <= pk.leash()+tune.GateNear && s.safeGround(from) {
			return faces(from)
		}
	}
	out := pk.Radius + pk.leash() + tune.GateOut
	way := math.Atan2(from[2]-pk.Z, from[0]-pk.X)
	const turns = 24
	for i := range turns {
		// To the one side and the other by turns, ever further round.
		turn := float64((i+1)/2) * float64(1-2*(i%2)) * 2 * math.Pi / turns
		if at, ok := s.pocketGround(pk, pk.X+out*math.Cos(way+turn), pk.Z+out*math.Sin(way+turn)); ok && s.safeGround(at) {
			return faces(at)
		}
	}
	return at, 0, false
}
