package server

import (
	"math"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// What the Great Axe's own parts do (#469, docs/storyboards/great-axe.md;
// their numbers are combat's weapon_great_axe.go).

var (
	_ = doesOwn("axe_ground", ownHooks{Hit: (*Server).axeGround})
	_ = doesOwn("axe_bites", ownHooks{Hit: (*Server).axeBites})
	_ = doesOwn("axe_hook", ownHooks{Hit: (*Server).axeHook, Touch: (*Server).axeOver, Tick: (*Server).axeFly})
	_ = doesOwn("axe_flies", ownHooks{Hit: (*Server).axeThrow, LetGo: (*Server).axeLetGo})
)

// axeStrip gives the ground of a skill with a size that faces a way.
func axeStrip(b blow, at [3]float64, yaw float64) combat.Area {
	return combat.Area{Form: combat.Strip, At: at, Length: b.skill.Size.Length, Width: b.skill.Size.Width, Facing: yaw}
}

// axeShown is how long a wave down a strip is shown, in seconds: a long one
// takes longer to run out.
func axeShown(a combat.Area) float64 { return max(burstShown, 0.07*a.Length) }

// axeLater does something of a keeper's axe at a moment, if they are still
// up and in the same world then.
func (s *Server) axeLater(p *player, at float64, do func()) {
	in := p.in
	s.parts.dues = append(s.parts.dues, due{by: p, at: at, do: func() {
		if p.here && p.in == in && !p.down {
			do()
		}
	}})
}

// axeGround shows the ground jump, and takes the blow to those who stand
// only in the outer prongs: the blow itself takes the middle one's.
func (s *Server) axeGround(p *player, b blow) bool {
	g, _ := combat.Own[combat.AxeGround](b.skill)
	look := twistLook(b.skill)
	if b.skill.Size == nil {
		area := combat.Area{Form: combat.Circle, At: p.pos, Radius: b.skill.Around}
		s.showArea(p.in, p, b.family, b.n, look, area, b.lands, b.lands+burstShown)
		return false
	}
	lands := func(yaw float64, t *thing) bool {
		return combat.Lands(b.skill.Shape(), b.far(), p.pos, yaw, t.pos, t.girth)
	}
	ways := g.Ways(b.yaw)
	for _, yaw := range ways {
		area := axeStrip(b, p.pos, yaw)
		s.showArea(p.in, p, b.family, b.n, look, area, b.lands, b.lands+axeShown(area))
	}
	var beaten []*thing
	for _, t := range s.things {
		if len(ways) == 1 || lands(ways[0], t) || !lands(ways[1], t) && !lands(ways[2], t) || !s.mayHurt(p, t, b.lands) {
			continue
		}
		if s.hurt(p, t, b.skill.Harm, b.lands) {
			beaten = append(beaten, t)
			continue
		}
		s.moved(p, t, b.skill, b.lands)
	}
	for _, t := range beaten {
		s.defeat(t, b.lands)
	}
	if g.Back > 0 {
		s.axeWaveHome(p, b, g)
	}
	return false
}

// axeWaveHome lets the wave of a chop come back: it is shown from its far
// end to where the keeper stood.
func (s *Server) axeWaveHome(p *player, b blow, g combat.AxeGround) {
	area, at := axeStrip(b, p.pos, b.yaw), b.lands+g.Back
	sin, cos := math.Sincos(b.yaw)
	home := area
	home.At[0] += cos * area.Length
	home.At[2] += sin * area.Length
	home.Facing += math.Pi
	s.axeLater(p, at, func() {
		s.showArea(p.in, p, b.family, b.n, twistLook(b.skill), home, at, at+axeShown(home))
		s.strikeArea(p, area, g.BackHarm, at, proto.CauseSpot, func(t *thing) { s.pull(p, t, g.BackTo) })
	})
}

// axeBites gives the keeper a bite for each enemy the scoop hits, before it
// takes its harm, so that one it beats counts too. The practice dummy is
// straw, and nobody eats straw.
func (s *Server) axeBites(p *player, b blow) bool {
	k, _ := combat.Own[combat.AxeBites](b.skill)
	f := b.skill.Fan
	if f == nil {
		return false
	}
	e := areaSpot(p, b.family, b.n, twistLook(b.skill), combat.Area{Form: combat.Sector, At: p.pos, Radius: f.Reach, Arc: f.Arc, Facing: b.yaw}, b.lands, b.lands+burstShown)
	if b.turn > 0 {
		e.Inner = 1 // the scoop that swings back: the games play it so
	}
	s.tellSpot(p.in, p, e)
	bites := 0
	for _, t := range s.things {
		if t.kind != proto.Dummy && s.mayHurt(p, t, b.lands) && combat.Lands(b.skill.Shape(), b.far(), p.pos, b.yaw, t.pos, t.girth) {
			bites++
		}
	}
	if bites == 0 {
		return false
	}
	mine := k.Heal * bites
	if k.Share > 0 {
		o := s.nearestFriend(p)
		if o == p || flat(o.pos, p.pos) > k.Near {
			mine += k.Shared() * bites
		} else {
			s.mend(o, p, k.Shared()*bites)
		}
	}
	s.mend(p, p, mine)
	if k.Again > 0 && bites >= k.Again {
		again := b
		again.skill, again.turn, again.lands = k.Back(b.skill), 1, b.lands+k.AgainIn
		s.axeLater(p, again.lands, func() {
			again.yaw = p.yaw // it goes the way they face now
			s.hit(p, again)
		})
	}
	return false
}

// axeHook shows the rope, and with a reel takes the keeper along it to what
// will not come. Their own game moves them: the way is told as the Inner
// of the strip, which has none of its own.
func (s *Server) axeHook(p *player, b blow) bool {
	h, _ := combat.Own[combat.AxeHook](b.skill)
	area := axeStrip(b, p.pos, b.yaw)
	e := areaSpot(p, b.family, b.n, twistLook(b.skill), area, b.lands, b.lands+axeShown(area))
	if h.Reel {
		e.Inner = s.axeReel(p, b)
	}
	s.tellSpot(p.in, p, e)
	return false
}

// axeReel gives how far the keeper goes: to the nearest steady enemy in the
// strip, or to a wall, whichever is nearer.
func (s *Server) axeReel(p *player, b blow) float64 {
	near := math.Inf(1)
	for _, t := range s.things {
		if t.steady() && s.mayHurt(p, t, b.lands) && combat.Lands(b.skill.Shape(), b.far(), p.pos, b.yaw, t.pos, t.girth) {
			near = min(near, flat(t.pos, p.pos)-t.girth)
		}
	}
	sin, cos := math.Sincos(b.yaw)
	from := chest(p.pos)
	to := [3]float64{from[0] + cos*b.skill.Size.Length, from[1], from[2] + sin*b.skill.Size.Length}
	if at, _, blocked := solidBetween(s.blocksOf(p.in), from, to); blocked {
		near = min(near, flat(at, from))
	}
	if math.IsInf(near, 1) {
		return 0
	}
	return combat.AxeReel(near)
}

// axeFlung is an enemy on its way over a keeper.
type axeFlung struct {
	t           *thing
	from, to    [3]float64
	start, ends float64
}

// axeKept is what the hauls keep: who is in the air, and when each keeper's
// last haul was, so that a haul of three lands with one bump.
type axeKept struct {
	flying []*axeFlung
	hauled map[*player]float64
}

// axeHigh is how high a hauled enemy goes over its keeper, in blocks: a
// keeper is 1.8 tall. It is a second in the air.
const axeHigh = 3.0

// axeOver sends an enemy the hook reached over the keeper's shoulder. A
// steady one, and one with a wall in its way, stays where it is.
func (s *Server) axeOver(p *player, t *thing, k *combat.Skill, at float64) {
	h, _ := combat.Own[combat.AxeHook](k)
	if h.Behind == 0 || t.steady() {
		return
	}
	dx, dz, d := p.pos[0]-t.pos[0], p.pos[2]-t.pos[2], flat(t.pos, p.pos)
	if d < 1e-9 {
		dx, dz, d = math.Cos(p.yaw+math.Pi), math.Sin(p.yaw+math.Pi), 1
	}
	to := [3]float64{p.pos[0] + dx/d*h.Behind, p.pos[1], p.pos[2] + dz/d*h.Behind}
	for _, leg := range [2][3]float64{t.pos, to} {
		if _, _, blocked := solidBetween(s.blocksOf(t.in), chest(leg), chest(p.pos)); blocked {
			return
		}
	}
	kept := keeps[axeKept](s)
	if kept.hauled == nil {
		kept.hauled = map[*player]float64{}
	}
	s.toss(t, axeHigh, at)
	lands := t.parts.airUntil
	kept.flying = append(kept.flying, &axeFlung{t: t, from: t.pos, to: to, start: at, ends: lands})
	if last, ok := kept.hauled[p]; ok && last == at {
		return // it lands with the first of them
	}
	kept.hauled[p] = at
	family, n, look := p.char.Hand, s.placeOf(p, k), twistLook(k)
	s.axeLater(p, lands, func() {
		s.axeFly()
		area := combat.Area{Form: combat.Circle, At: to, Radius: h.Land}
		s.showArea(p.in, p, family, n, look, area, lands, lands+burstShown)
		s.strikeArea(p, area, h.LandHarm, lands, proto.CauseSpot, nil)
	})
}

// axeFly moves the hauled ones on their way, each tick and once more just
// before they bump down.
func (s *Server) axeFly() {
	kept := keeps[axeKept](s)
	kept.flying = keepIf(kept.flying, func(f *axeFlung) bool {
		if !s.has(f.t) {
			return false
		}
		u := min(1, (s.now-f.start)/(f.ends-f.start))
		at := f.from
		for i := range at {
			at[i] += (f.to[i] - f.from[i]) * u
		}
		if u < 1 {
			s.moveTo(f.t, at, f.t.yaw)
			return true
		}
		s.shift(f.t, at) // it stands where there is room
		return false
	})
	for p := range kept.hauled {
		if !p.here {
			delete(kept.hauled, p)
		}
	}
}

// axeOut is how long after its last turn a spun axe is let go of, in
// seconds: half a turn on, when the keeper faces ahead (the clip
// great-axe-let-go).
const axeOut = 0.25

// axeLetGo readies the axe to fly out as the spin ends. It is a blow of its
// own from then on, so a roll or a fall before it leaves the hand keeps it
// there. So does one in the middle of the spin: dropBlows has emptied the
// keeper's blows when it calls this.
func (s *Server) axeLetGo(p *player, b blow) {
	k, _ := combat.Own[combat.AxeFlies](b.skill)
	if p.down || p.blows == nil {
		return
	}
	if b.lands <= s.now {
		b.lands += b.skill.Held.Every // the clip goes on to the end of its round
	}
	b.lands += axeOut
	b.skill = k.Thrown(b.skill)
	s.axeLater(p, s.now, func() { p.blows = append(p.blows, b) }) // not while Tick goes through them
}

// axeThrow is the moment it leaves the hands, the way the keeper faces now.
func (s *Server) axeThrow(p *player, b blow) bool {
	if b.skill.Shot == nil {
		return false // a turn of the spin
	}
	b = p.aimsNow(b, p.yaw)
	s.fire(p, b)
	return true
}
