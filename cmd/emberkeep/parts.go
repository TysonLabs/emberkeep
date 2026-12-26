package main

import (
	"math"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The shared skill parts (#480, docs/skills.md) as the server tells of them
// (proto's fight.go): the states of keepers and creatures, the raised solid
// things, spots that go somewhere, shots that turn and stick, and thrown
// shots stopped in the air. This file keeps them and lets the player's body
// act on them; partsdraw.go draws them.

// partsSeen is what this game knows of the shared parts in the world it is
// in.
type partsSeen struct {
	keepers map[int]*statesSeen // by player
	things  map[int]*statesSeen // by creature
	laid    map[int]*laidSeen
	drifts  map[int]*drift // the spots that were told a place, by ID
	puffs   []puff
	straws  map[int]proto.Laid // the straw keepers of the training grounds (mixes.go, #484)
	// shared is the last mix this keeper had the other half of, and when.
	shared   string
	sharedAt float64
	embers   map[int]proto.Laid // Pocket Embers on the ground (twistlook_ember.go)
}

// statesSeen is one body's states: each until a server time, and how much.
type statesSeen struct {
	until, amount [proto.Statuses]float64
}

// laidSeen is a raised thing.
type laidSeen struct {
	proto.Laid
	heard float64 // the server time this game first knew of it: it rises from then
	up    float64 // how high the body's ticks have let it rise, in blocks
	pass  bool    // keepers walk through it (#468)
	moves bool    // it walks (#469, weaponplay.go)
}

// drift is a spot's last told place, and where it was drawn as that came.
type drift struct {
	from, to [3]float64
	yaw, at  float64
}

// puff is where a thrown shot was stopped, from a server time.
type puff struct {
	pos   [3]float64
	at    float64
	back  bool // it was turned back, not dropped
	star  bool // a Ricochet turned here (#481)
	faint bool // of a mix of two friends (#479)
}

const (
	raiseTime = 0.25 // seconds a raised thing takes to rise
	driftTime = 0.12 // seconds a spot takes to its next told place: a little more than the server's 0.1
	puffTime  = 0.4  // seconds the puff of a stopped shot shows
	lobSame   = 0.5  // how near two grounds are the same one, in blocks
	starSize  = 0.5  // the radius of a star's circle: the server's starShown
	catchNear = 0.5  // how near its user a shot that flies home is home, as on the server
	maxLaid   = 64
	maxPuffs  = 32
)

// statesOf gives the states of a keeper or a creature, made if it has none
// yet.
func statesOf(of *map[int]*statesSeen, id int) *statesSeen {
	if *of == nil {
		*of = map[int]*statesSeen{}
	}
	s := (*of)[id]
	if s == nil {
		s = &statesSeen{}
		(*of)[id] = s
	}
	return s
}

// partsHear takes an event of the shared parts, and says whether it was
// one.
func (g *game) partsHear(e proto.Event) bool {
	switch e := e.(type) {
	case proto.Status:
		g.learnStatus(e)
	case proto.Laid:
		g.learnLaid(e)
	case proto.Holding:
		if o := g.others[e.Who]; o != nil && !e.On && o.held1.n == e.Skill {
			o.held1.let(&o.anim) // #469
		}
	case proto.LaidGone:
		delete(g.parts.laid, e.ID)
		delete(g.parts.embers, e.ID)
	case proto.SpotMoved:
		g.learnSpotMoved(e)
	case proto.SpotEnded:
		if finite(e.At) {
			for i := range g.spots {
				if g.spots[i].ID == e.ID {
					g.spots[i].Until = min(g.spots[i].Until, e.At)
				}
			}
		}
	case proto.ShotTurned:
		g.learnShotTurned(e)
	case proto.LobStopped:
		g.learnLobStopped(e)
	default:
		return false
	}
	return true
}

func (g *game) learnStatus(e proto.Status) {
	if e.What < 0 || e.What >= proto.Statuses || !finite(e.Until, e.Amount) || (e.Who > 0) == (e.Thing > 0) {
		return
	}
	var s *statesSeen
	if e.Who > 0 {
		s = statesOf(&g.parts.keepers, e.Who)
	} else {
		if g.things[e.Thing] == nil {
			return
		}
		s = statesOf(&g.parts.things, e.Thing)
		if b := g.things[e.Thing].beast; b != nil {
			b.mood.hear(e)
			b.grudge = b.grudge || e.What == proto.StatusGrudge
			if e.What == proto.StatusRoar {
				b.roars(e)
			}
			if e.What == proto.StatusStaggered {
				b.reel.hears(e, s.until[e.What])
			}
		}
	}
	s.until[e.What], s.amount[e.What] = e.Until, e.Amount
}

// keeperIs gives a state of a keeper at a server time: how much, how long
// it still lasts, and whether it holds.
func (g *game) keeperIs(who, what int, now float64) (amount, left float64, on bool) {
	s := g.parts.keepers[who]
	if s == nil || now >= s.until[what] {
		return 0, 0, false
	}
	return s.amount[what], s.until[what] - now, true
}

// reels says whether a creature's poise is broken at a server time (#635).
func (g *game) reels(id int, now float64) bool { return g.reelsFor(id, now) > 0 }

// reelsFor gives how long a creature's stagger still lasts at a server
// time, in seconds: 0 for one that is not staggered.
func (g *game) reelsFor(id int, now float64) float64 {
	if s := g.parts.things[id]; s != nil {
		return math.Max(0, s.until[proto.StatusStaggered]-now)
	}
	return 0
}

// keeps gives how many caught shots a keeper keeps.
func (g *game) keeps(who int) int {
	if s := g.parts.keepers[who]; s != nil {
		return int(max(0, min(5, s.amount[proto.StatusKeeps]))) // most, in data/weapons, is at most 5
	}
	return 0
}

// haste gives how many times their speed the player's own body walks now
// (physics.Input.Haste): what the server has, until the same moment.
func (g *game) haste() float64 {
	if share, _, on := g.keeperIs(me, proto.StatusHaste, g.sclock.server(g.now())); on {
		return share
	}
	return 1
}

// walkShare gives the share of their speed the player's own body keeps now
// (physics.Input.AttackShare), or 0 for all of it: the least of those for an
// attack that plays (#339), a raised shield (#371 S3) and a creature's chill,
// which is what the server has, until the same moment (#578).
func (g *game) walkShare() float64 {
	least := g.attackShare()
	slow, _, on := g.keeperIs(me, proto.StatusSlow, g.sclock.server(g.now()))
	if !on {
		slow = 0
	}
	for _, share := range []float64{g.guardShare(), slow} {
		if share > 0 && (least == 0 || share < least) {
			least = share
		}
	}
	return least
}

func (g *game) learnLaid(e proto.Laid) {
	if g.learnEmber(e) {
		return
	}
	known := e.What == proto.LaidWall || e.What == proto.LaidPillar || e.What == proto.LaidTrap || e.What == proto.LaidPickup // a parcel (#481), and what a friend picks up (#468, #469)
	if !known || !finite3(e.Pos) || !finite3(e.Size) || !finite(e.Yaw, e.From, e.Until) || !(e.Until > e.From) ||
		!(min(e.Size[0], e.Size[1], e.Size[2]) > 0) || max(e.Size[0], e.Size[1], e.Size[2]) > 64 || len(g.parts.laid) >= maxLaid && g.parts.laid[e.ID] == nil {
		return
	}
	if l := g.parts.laid[e.ID]; l != nil {
		l.again(e)
		return
	}
	if g.parts.laid == nil {
		g.parts.laid = map[int]*laidSeen{}
	}
	g.parts.laid[e.ID] = &laidSeen{Laid: e, heard: max(e.From, g.sclock.server(g.now())), pass: friendsPass(e)}
}

// solids gives the raised things that stand as the body meets them in a
// tick of its movement, and lets them rise by that tick. They rise with
// the body's own ticks from when this game heard of them, so one that
// comes up under the body carries it however late the word came.
func (g *game) solids() []physics.Solid {
	if len(g.parts.laid) == 0 {
		return nil
	}
	now := g.sclock.server(g.now())
	var out []physics.Solid
	for _, l := range g.parts.laid {
		if now < l.From || now >= l.Until || l.What == proto.LaidTrap || l.What == proto.LaidPickup || l.moves {
			continue
		}
		if l.pass {
			continue // the hedge of After You (#468)
		}
		l.up = min(l.Size[1], l.up+l.Size[1]*physics.Tick/raiseTime)
		o := physics.Solid{At: l.Pos, Top: l.Pos[1] + l.up, Yaw: l.Yaw}
		if l.What == proto.LaidPillar {
			o.Radius = l.Size[0] / 2
		} else {
			o.Wide, o.Deep = l.Size[0], l.Size[2]
		}
		out = append(out, o)
	}
	return out
}

func (g *game) learnSpotMoved(e proto.SpotMoved) {
	if !finite3(e.Pos) || !finite(e.Yaw, e.Time) {
		return
	}
	for i := range g.spots {
		s := &g.spots[i]
		if s.ID != e.ID {
			continue
		}
		was, _ := g.spotNow(*s, e.Time)
		s.Vel, s.Follow, s.Chase = [3]float64{}, 0, 0
		if g.parts.drifts == nil {
			g.parts.drifts = map[int]*drift{}
		}
		g.parts.drifts[e.ID] = &drift{from: was, to: e.Pos, yaw: e.Yaw, at: e.Time}
	}
}

// spotNow gives where a spot is at a server time, and the way it faces: at
// the last place told, with the keeper it follows, or on along its way.
func (g *game) spotNow(s proto.Spot, now float64) ([3]float64, float64) {
	if d := g.parts.drifts[s.ID]; d != nil {
		k := max(0, min(1, (now-d.at)/driftTime))
		at := d.to
		for i := range at {
			at[i] = d.from[i] + (d.to[i]-d.from[i])*k
		}
		return at, d.yaw
	}
	if s.Follow > 0 {
		if at, yaw, ok := g.standsAt(s.Follow); ok {
			if s.Arc == 0 && s.Mix == "" {
				yaw = s.Yaw // only a fan turns with its keeper, and a parade (#469)
			}
			return at, yaw
		}
	}
	if t := g.things[s.Chase]; s.Chase > 0 && t != nil {
		if t.beast != nil {
			return t.beast.shown, s.Yaw
		}
		return t.pos, s.Yaw
	}
	at := s.At
	for i := range at {
		at[i] += s.Vel[i] * max(0, now-s.From)
	}
	return at, s.Yaw
}

// standsAt gives where a keeper is drawn, and the way they face.
func (g *game) standsAt(who int) ([3]float64, float64, bool) {
	if who == me {
		return g.player.Pos, g.turned, true
	}
	if o := g.others[who]; o != nil {
		return o.shown, o.turned, true
	}
	return [3]float64{}, 0, false
}

// partForm puts on the look of a server's spot what the shared parts add:
// where it is now, and its form.
func (g *game) partForm(s proto.Spot, look spotLook, now float64) spotLook {
	look.at, look.yaw = g.spotNow(s, now)
	look.thick, look.inner = s.Thick, s.Inner
	if t := g.things[s.Chase]; s.Mix != "" && s.Chase > 0 && t != nil && t.beast != nil {
		look.tall = t.beast.top
	}
	if s.Length > 0 {
		return look
	}
	look.form, look.points = s.Form, s.Points
	switch s.Form {
	case proto.Sector:
		look.arc = s.Arc / 2
		look.parry = s.Patch && s.Follow > 0
	case proto.Circle:
		look.parry = s.Patch && s.Follow > 0 && s.Mix == ""
	}
	return look
}

// spotSound says whether a spot's form has the numbers it needs.
func spotSound(e proto.Spot) bool {
	if !finite(e.Inner, e.Arc, e.Thick) || !finite3(e.Vel) || !finite3(e.Points[0]) || !finite3(e.Points[1]) || e.Thick < 0 {
		return false
	}
	switch e.Form {
	case proto.Sector:
		return e.Radius > 0 && e.Radius < 64 && e.Arc > 0 && e.Arc <= 2*math.Pi
	case proto.Ring:
		return e.Inner >= 0 && e.Radius > e.Inner && e.Radius < 64
	case proto.Triangle:
		return dist(e.At, e.Points[0]) < 64 && dist(e.At, e.Points[1]) < 64
	}
	return e.Radius > 0 && e.Radius < 64
}

// learnShotTurned lets a shot go on another way, or stick, or end in the
// hand of whoever threw it.
func (g *game) learnShotTurned(e proto.ShotTurned) {
	f := g.flights[e.ID]
	if f == nil || !finite3(e.Pos) || !finite3(e.Dir) || !finite(e.Speed, e.Range, e.At) {
		return
	}
	f.stuck, f.home, f.ended = false, false, false // it flies on
	switch e.How {
	case proto.ShotSticks:
		// It stays the way it flew in, this far from the middle of the
		// creature it is in.
		f.stuck, f.in, f.end, f.endAt = true, e.Thing, e.Pos, e.At
		return
	case proto.ShotCaught:
		delete(g.flights, e.ID)
		return
	}
	if !(e.Speed > 0) || !(e.Range > 0) {
		delete(g.flights, e.ID)
		return
	}
	f.shot.From, f.shot.Dir, f.shot.Speed, f.shot.Range, f.shot.At = e.Pos, e.Dir, e.Speed, e.Range, e.At
	if e.How == proto.ShotBounces && len(g.parts.puffs) < maxPuffs {
		g.parts.puffs = append(g.parts.puffs, puff{pos: e.Pos, at: e.At, star: true})
	}
	if e.How == proto.ShotReturns {
		f.home, f.end, f.endAt = true, e.Pos, e.At
	}
}

// turnedShot gives where a shot that sticks or flies home is at a server
// time, and the way it points. ok is false for any other shot.
func (g *game) turnedShot(f *flight, now float64) (at, dir [3]float64, ok bool) {
	switch {
	case f.stuck:
		if t := g.things[f.in]; f.in > 0 && t != nil {
			f.end = t.pos
			if t.beast != nil {
				f.end = t.beast.shown
			}
			f.end[1] += physics.Height / 2 // where the server's marks are
		}
		return f.end, f.shot.Dir, true
	case f.home:
		to, _, there := g.standsAt(f.shot.Who)
		to[1] += physics.Height / 2
		if d := dist(f.end, to); there && now > f.endAt && d > 1e-9 {
			step := min(d, (now-f.endAt)*f.shot.Speed)
			for i := range f.shot.Dir {
				f.shot.Dir[i] = (to[i] - f.end[i]) / d
				f.end[i] += f.shot.Dir[i] * step
			}
			f.endAt = now
		}
		return f.end, f.shot.Dir, true
	}
	return at, dir, false
}

// homeHid says whether a shot that flies home is in its keeper's hand
// already, and waits only for the server's word.
func (g *game) homeHid(f *flight) bool {
	to, _, ok := g.standsAt(f.shot.Who)
	to[1] += physics.Height / 2
	return f.home && (!ok || dist(f.end, to) <= catchNear)
}

// learnLobStopped takes one thrown shot of a creature's attack out of the
// air: its seed, and the ground it was thrown at. The others of the same
// attack still come.
func (g *game) learnLobStopped(e proto.LobStopped) {
	if !finite3(e.Pos) || !finite3(e.Ground) || !finite(e.At) {
		return
	}
	for i := range g.warnings {
		w := &g.warnings[i]
		at := [3]float64{float64(w.t.At[0]), float64(w.t.At[1]), float64(w.t.At[2])}
		if w.id == e.Thing && w.lob > 0 && !w.t.Cancelled && e.At <= w.t.HitAt() && dist(at, e.Ground) < lobSame {
			w.t.Cancelled, w.t.CancelAt = true, e.At
			break
		}
	}
	if len(g.parts.puffs) < maxPuffs {
		g.parts.puffs = append(g.parts.puffs, puff{pos: e.Pos, at: e.At, back: e.Back})
	}
	if t := g.things[e.Thing]; e.Back && t != nil && t.beast != nil && t.kind == proto.AcornSlinger {
		t.beast.home = batted{from: e.Pos, at: e.At}
		if w := t.beast.wind; w != nil && (w.attack.ID == proto.AcornBomb || w.attack.ID == proto.AcornBazooka) {
			t.beast.home.big, t.beast.home.to = true, t.pos
		}
	}
}

// aimedParts gives the ground of the aimed skill that is one of the shared
// parts, as the server will put it: a raised thing's, a star with the
// shape it makes, or the way of a wave.
func (g *game) aimedParts(s *combat.Skill, n int) (out []spotLook) {
	add := func(a combat.Area) {
		l := spotLook{at: a.At, radius: a.Radius, length: a.Length, width: a.Width, yaw: a.Facing, form: a.Form, arc: a.Arc / 2, inner: a.Inner, aimed: true,
			points: [2][3]float64{{a.B[0], a.At[1], a.B[1]}, {a.C[0], a.At[1], a.C[1]}}}
		out = append(out, l)
	}
	g.aimedShapes(s, add) // #469
	switch {
	case s.Raise != nil:
		at, yaw := g.player.Pos, g.aimYaw()
		if s.Raise.Range > 0 {
			at = g.spotAt(s.Raise.Range)
		} else {
			sin, cos := math.Sincos(yaw)
			at[0] += cos * s.Raise.Ahead
			at[2] += sin * s.Raise.Ahead
		}
		add(s.Raise.Ground(at, yaw))
	case s.Stars != nil:
		var down [][3]float64
		now := g.sclock.server(g.now())
		for _, o := range g.spots {
			if o.Who == me && o.Skill == n && o.Family == g.inHand() && o.Form == proto.Circle && o.Radius == starSize && now < o.Until {
				down = append(down, o.At)
			}
		}
		if len(down) >= combat.StarCount {
			down = nil // a shape that is closed already, and about to strike
		}
		at := s.Stars.Place(down, g.spotAt(s.Stars.Range))
		add(combat.Area{Form: combat.Circle, At: at, Radius: starSize})
		if len(down) == combat.StarCount-1 {
			add(combat.Area{Form: combat.Triangle, At: down[0], B: [2]float64{down[1][0], down[1][2]}, C: [2]float64{at[0], at[2]}})
		}
	case s.Wave != nil && !s.Wave.Ring():
		add(combat.Area{Form: combat.Strip, At: g.player.Pos, Length: s.Wave.Length, Width: s.Wave.Width, Facing: g.aimYaw()})
	}
	return out
}

// partsOver forgets what of the shared parts is over at a server time, or
// belongs to who or what is gone.
func (g *game) partsOver(now float64) {
	p := &g.parts
	for id, l := range p.laid {
		if now >= l.Until {
			delete(p.laid, id)
		}
	}
	for id := range p.things {
		if g.things[id] == nil {
			delete(p.things, id)
		}
	}
	for id := range p.drifts {
		here := false
		for i := range g.spots {
			here = here || g.spots[i].ID == id
		}
		if !here {
			delete(p.drifts, id)
		}
	}
	keep := p.puffs[:0]
	for _, u := range p.puffs {
		if now < u.at+puffTime {
			keep = append(keep, u)
		}
	}
	p.puffs = keep
}
