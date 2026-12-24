package server

import (
	"math"
	"slices"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// The Old Keeper's part in a fight (#485, docs/storyboards/old-keeper.md):
// he comes for a party whose lantern is full (lantern.go), does one thing,
// and goes home. Alone, one part of him comes and does its own move.
// Together he comes whole: his shield goes down before the party, his arrow
// lands on a gold circle that showed first, and his lantern mends behind
// the shield. He is nowhere in the world's blocks and nothing hits him.
//
// He belongs to the party and not to whoever held the key: a keeper who
// leaves takes nothing of him with them.

const (
	giantPart   = 0.6 // each of his four parts flies in, in seconds
	giantComing = 4 * giantPart
	giantMove   = 2.2 // his great move: from the shield down to the arrow's hit
	giantStays  = 3.4 // after it, before he says goodnight
	giantBye    = 4.0
	giantHello  = 3.5 // he stands and says hello, in a lesson's visit or at a feast

	giantHarm   = 200 // for each keeper who built him
	giantRing   = 8.0 // the great move's circle
	giantGlow   = 5.0 // how long the strongest enemy glows and takes twice the harm
	giantShield = 6.0 // how long his shield stands before the party

	partMove = 1.2 // an own move of one part, before it hits
	partBye  = 1.2

	shieldWide, shieldDeep, shieldTall = 8.0, 1.0, 8.0
	bangDeep, bangPush, bangStands     = 4.0, 3.0, 4.0
	twangLong, twangWide               = 24.0, 3.0
	thumpRing, thumpPush, thumpNext    = 6.0, 2.0, 0.6
	lightRing, lightSlow, lightEvery   = 6.0, 0.5, 0.5
	lightHeal                          = 15
	lightTime                          = 6.0

	// giantClear is how near his feet no keeper stands as he comes.
	giantClear = 4.0
	// giantLooks is how far off he finds the enemy his arrow is for.
	giantLooks = 40.0
	// giantTall is how much room he needs over him.
	giantTall = 26
)

// Why he is here.
const (
	giantFights = iota
	giantNods   // the fight is over: he nods to them
	giantVisits // a lesson's short scene
)

// giant is the Old Keeper while he is here.
type giant struct {
	in      int
	kind    int
	said    proto.OldKeeper // as the games were told: his phase, parts and place
	keepers []*player       // who was called
	in4     map[*player]bool
	stood   bool // he stood the fallen up
	hits    int  // how many of his move's hits are done
	at      [3]float64
	yaw     float64 // the way to the enemy
	light   light
	shield  [2]float64 // behind it nothing gets through, from and until
	glows   *thing
	glowEnd float64
	ends    float64 // when his phase Stays is over
}

// light is the ground his lantern shines on.
type light struct {
	area              combat.Area
	from, until, next float64
}

// giantIn says whether he is with anybody else where a lantern's keepers
// are: there is only one of him. Their lantern stays full until he is home.
func (s *Server) giantIn(but *lantern, there []*player) bool {
	for _, l := range s.lanterns {
		if l == but || l.giant == nil && l.call == nil {
			continue
		}
		for _, p := range l.keepers(s) {
			if len(there) > 0 && p.in == there[0].in {
				return true
			}
		}
		if l.giant != nil && len(there) > 0 && l.giant.in == there[0].in {
			return true
		}
	}
	return false
}

// giantComes brings him to a lantern's keepers, and empties the lantern.
// called are those who were there, and in those whose part is in him.
func (s *Server) giantComes(l *lantern, kind int, parts [progress.Families]int, called, in []*player) {
	l.full, l.call, l.flow, l.press = 0, nil, 0, map[*player]float64{}
	clear(l.added)
	there := l.keepers(s)
	if len(there) == 0 {
		return
	}
	g := &giant{in: there[0].in, kind: kind, keepers: called, in4: map[*player]bool{}}
	for _, p := range in {
		g.in4[p] = true
	}
	l.giant = g
	middle := middleOf(there)
	g.said = proto.OldKeeper{Phase: proto.OldKeeperComes, Parts: parts, Alone: len(called) == 1 && kind == giantFights}
	t, ahead := s.giantFoe(l, middle), there[0].yaw
	if l.scene != nil {
		ahead = l.scene.stage.Start.Yaw * math.Pi / 180 // where a set piece happens
	}
	aim := [3]float64{middle[0] + math.Cos(ahead)*10, middle[1], middle[2] + math.Sin(ahead)*10}
	if t != nil {
		aim = t.pos
	}
	g.at, g.yaw = middle, math.Atan2(aim[2]-middle[2], aim[0]-middle[0])
	g.said.Pos, g.said.Yaw, g.said.Low = s.giantPlace(g, there, aim)
	if l.scene != nil { // far enough away for all of his face
		g.said.Pos, g.said.Low = lessonPlace(l.scene), false
	}
	if kind != giantFights { // he faces them
		g.said.Yaw = math.Atan2(middle[2]-g.said.Pos[2], middle[0]-g.said.Pos[0])
	}
	comes := giantComing
	if g.said.Alone {
		g.said.Pos, comes = middle, giantPart
	}
	s.giantPhase(g, proto.OldKeeperComes, s.now, comes)
}

// arrival is the Old Keeper's short visit in a lesson (#467): he comes,
// whole, says hello, nods and goes home. It asks no lantern and no fight,
// and changes nothing in the world. It gives how long it takes, or 0 when he
// is with somebody else there or there is nobody to visit.
func (s *Server) arrival(p *player) float64 {
	l := s.lanternIn(p, s.runOf(p))
	if l == nil {
		return 0
	}
	l.free = l.free || s.runOf(p) == nil
	there := l.keepers(s)
	if l.call != nil || l.giant != nil || s.giantIn(l, there) {
		return 0
	}
	s.giantComes(l, giantVisits, [progress.Families]int{1, 1, 1, 1}, there, there)
	if l.giant == nil {
		return 0
	}
	return giantComing + giantHello + giantBye
}

// giantPhase starts a phase of his visit and tells everybody in his world.
func (s *Server) giantPhase(g *giant, phase int, from, secs float64) {
	g.said.Phase, g.said.From, g.said.Until = phase, from, from+secs
	s.tellIn(g.in, nil, g.said)
}

// joinGiant is a keeper who holds the key while he is here: their part
// flies in, and counts in his great move until it lands.
func (s *Server) joinGiant(l *lantern, p *player) {
	g := l.giant
	if g.kind != giantFights || g.said.Phase >= proto.OldKeeperLeaves || g.in4[p] || !slices.Contains(g.keepers, p) {
		return
	}
	g.in4[p] = true
	g.said.Parts[familyOf(p)]++
	l.tell(s, proto.KeyHeld{Who: p.number, On: true, At: s.now})
	s.tellIn(g.in, nil, g.said)
}

// tickGiant moves his visit on to now.
func (s *Server) tickGiant(l *lantern) {
	g := l.giant
	s.giantLight(l)
	s.giantGlows(g)
	for l.giant != nil {
		at := g.said.Until
		switch g.said.Phase {
		case proto.OldKeeperComes:
			if s.now < at {
				return
			}
			s.giantStands(l, at)
		case proto.OldKeeperStands:
			if s.now < at || s.listens(l) {
				return
			}
			if l.scene != nil {
				at = s.now // he waited for them
			}
			s.giantPhase(g, proto.OldKeeperLeaves, at, giantBye)
		case proto.OldKeeperMove:
			if s.now < at {
				return
			}
			s.giantHits(l, at)
		case proto.OldKeeperStays:
			if g.said.Alone && g.said.Parts[progress.Magic] > 0 && g.hits == 1 && s.now >= g.said.From+thumpNext {
				s.thump(l, g.said.From+thumpNext) // the heart's second beat
			}
			if s.now < at {
				return
			}
			bye := giantBye
			if g.said.Alone {
				bye = partBye
			}
			s.giantPhase(g, proto.OldKeeperLeaves, at, bye)
		default:
			if s.now < max(at, g.light.until, g.glowEnd) {
				if s.now >= at && g.said.Phase != proto.OldKeeperGone {
					s.giantPhase(g, proto.OldKeeperGone, at, 0)
				}
				return
			}
			if g.said.Phase != proto.OldKeeperGone {
				s.giantPhase(g, proto.OldKeeperGone, at, 0)
			}
			l.giant = nil
		}
	}
}

// giantKeeps gives a party their full lantern back when he came for a fight
// that was over and there may be another: his help is not used up.
func (s *Server) giantKeeps(l *lantern) {
	if !l.free && (l.r == nil || l.r.phase == proto.DungeonFight || l.r.phase == proto.DungeonOpen) {
		l.full = 1
	}
}

// giantStands is all of him there: he stands the fallen up, and starts his
// move if there is still somebody to do it for.
func (s *Server) giantStands(l *lantern, at float64) {
	g := l.giant
	g.stood = true
	there := l.keepers(s)
	for _, p := range there {
		p.wind = false // it is him, and not a second wind
		s.rekindle(p, at)
	}
	if g.kind == giantFights && (!l.fightOn(s) || len(there) == 0) {
		g.kind = giantNods // the last enemy went while he came
		g.said.Alone = false
		s.giantKeeps(l)
	}
	if g.kind != giantFights {
		s.giantPhase(g, proto.OldKeeperStands, at, giantHello)
		return
	}
	// Where everybody is now, not where they called him.
	g.at = middleOf(there)
	t := s.giantFoe(l, g.at)
	aim := [3]float64{g.at[0] + 10*math.Cos(g.yaw), g.at[1], g.at[2] + 10*math.Sin(g.yaw)}
	if t != nil {
		aim = t.pos
	}
	if flat(aim, g.at) > 0.1 {
		g.yaw = math.Atan2(aim[2]-g.at[2], aim[0]-g.at[0])
	}
	if g.said.Alone {
		s.partMoves(l, at)
		return
	}
	g.said.Aim, g.said.Radius = aim, giantRing
	s.giantPhase(g, proto.OldKeeperMove, at, giantMove)
	s.showGiant(g, combat.Area{Form: combat.Circle, At: aim, Radius: giantRing}, at, at+giantMove, false)
	// The shield goes down before the party, but never past the enemy.
	s.giantWall(g, min(5, max(2, flat(aim, g.at)-3)), at, giantShield)
	g.shield = [2]float64{at, at + giantShield}
	s.shines(g, at, giantShield)
}

// partMoves starts the own move of the part one keeper called.
func (s *Server) partMoves(l *lantern, at float64) {
	g := l.giant
	cos, sin := math.Cos(g.yaw), math.Sin(g.yaw)
	a := combat.Area{Form: combat.Circle, At: g.at, Radius: thumpRing}
	g.said.Pos, g.said.Yaw = g.at, g.yaw
	g.said.Aim, g.said.Radius = g.at, thumpRing
	switch {
	case g.said.Parts[progress.Melee] > 0:
		a = combat.Area{Form: combat.Strip, At: [3]float64{g.at[0] + cos, g.at[1], g.at[2] + sin}, Length: bangDeep, Width: shieldWide, Facing: g.yaw}
	case g.said.Parts[progress.Ranged] > 0:
		a = combat.Area{Form: combat.Strip, At: g.at, Length: twangLong, Width: twangWide, Facing: g.yaw}
	case g.said.Parts[progress.Support] > 0:
		s.shines(g, at, partMove+lightTime)
		g.light.next = at + partMove // it comes down first
	}
	if a.Form == combat.Strip {
		g.said.Aim = [3]float64{a.At[0] + cos*a.Length/2, a.At[1], a.At[2] + sin*a.Length/2}
		g.said.Radius = 0
	}
	if g.said.Parts[progress.Support] == 0 {
		s.showGiant(g, a, at, at+partMove, false)
	}
	s.giantPhase(g, proto.OldKeeperMove, at, partMove)
}

// giantHits is the hit of his move, great or one part's, at a moment.
func (s *Server) giantHits(l *lantern, at float64) {
	g := l.giant
	stays := giantStays
	g.hits++
	switch parts := g.said.Parts; {
	case !g.said.Alone:
		builders := 0
		for _, n := range parts {
			builders += n
		}
		a := combat.Area{Form: combat.Circle, At: g.said.Aim, Radius: giantRing}
		s.giantStrikes(l, a, giantHarm*builders, at, nil)
		if t := s.giantFoe(l, g.said.Aim); t != nil && s.inside(t.in, a, t.pos, t.girth) {
			g.glows, g.glowEnd = t, at+giantGlow
			s.giantGlows(g)
		}
	case parts[progress.Melee] > 0:
		cos, sin := math.Cos(g.yaw), math.Sin(g.yaw)
		a := combat.Area{Form: combat.Strip, At: [3]float64{g.at[0] + cos, g.at[1], g.at[2] + sin}, Length: bangDeep, Width: shieldWide, Facing: g.yaw}
		s.giantStrikes(l, a, giantHarm, at, func(t *thing) {
			s.shove(t, [3]float64{t.pos[0] - cos, t.pos[1], t.pos[2] - sin}, bangPush)
		})
		s.giantWall(g, 2, at, bangStands)
		stays = bangStands
	case parts[progress.Ranged] > 0:
		s.giantStrikes(l, combat.Area{Form: combat.Strip, At: g.at, Length: twangLong, Width: twangWide, Facing: g.yaw}, giantHarm, at, nil)
		stays = 1
	case parts[progress.Magic] > 0:
		g.hits = 0
		s.thump(l, at)
		s.showGiant(g, combat.Area{Form: combat.Circle, At: g.at, Radius: thumpRing}, at, at+thumpNext, false)
		stays = 1.4
	default:
		stays = lightTime
	}
	s.giantPhase(g, proto.OldKeeperStays, at, stays)
}

// thump is one beat of the burning heart.
func (s *Server) thump(l *lantern, at float64) {
	g := l.giant
	g.hits++
	s.giantStrikes(l, combat.Area{Form: combat.Circle, At: g.at, Radius: thumpRing}, giantHarm/2, at, func(t *thing) { s.shove(t, g.at, thumpPush) })
}

// giantStrikes harms the enemies on some ground. The blow is his: it
// counts as that of the party's highest level, so that he is as strong for
// a new keeper's friends as for an old one's, and it is one number.
func (s *Server) giantStrikes(l *lantern, a combat.Area, harm int, at float64, after func(*thing)) {
	var by *player
	for _, p := range l.keepers(s) {
		if s.runOf(p) != nil && (by == nil || p.char.Level > by.char.Level) {
			by = p
		}
	}
	if by != nil {
		s.strikeArea(by, a, harm, at, proto.CauseSpot, after)
	}
}

// giantFoe gives the enemy his move is for: the end boss, or else the one
// with the most health near a place.
func (s *Server) giantFoe(l *lantern, from [3]float64) *thing {
	var best *thing
	seen := map[*run]bool{}
	for _, p := range l.keepers(s) {
		r := s.runOf(p)
		if r == nil || seen[r] {
			continue
		}
		seen[r] = true
		for _, t := range r.foes {
			if !t.active(s.now) || flat(t.pos, from) > giantLooks {
				continue
			}
			if best == nil || t.most > best.most || t.most == best.most && flat(t.pos, from) < flat(best.pos, from) {
				best = t
			}
		}
	}
	return best
}

// giantGlows keeps the enemy his arrow landed on glowing until its time:
// the end boss's own weak moment, or the same for another creature. What a
// boss does by itself never makes it shorter.
func (s *Server) giantGlows(g *giant) {
	t := g.glows
	if t == nil || s.now >= g.glowEnd || !s.has(t) {
		return
	}
	if t.brain != nil && t.brain.boss != nil {
		if bf := t.brain.boss; bf.weak[1] < g.glowEnd {
			bf.weak = [2]float64{min(s.now, g.glowEnd), g.glowEnd}
			s.tellBoss(bf)
		}
		return
	}
	if t.parts.openUntil < g.glowEnd {
		t.parts.openFrom, t.parts.openUntil = g.glowEnd-giantGlow, g.glowEnd
		s.tellThing(t, proto.Status{Thing: t.id, What: proto.StatusOpen, Amount: openHarm, Until: g.glowEnd, At: g.glowEnd - giantGlow})
	}
}

// openHarm is how many times the harm a creature takes that he left
// glowing, as the end boss's weak moment does.
const openHarm = 2.0

// opened says whether a creature glows from his arrow at a moment.
func (t *thing) opened(at float64) bool {
	return at >= t.parts.openFrom && at <= t.parts.openUntil && t.parts.openUntil > 0
}

// showGiant shows some ground of his to everybody in his world: gold where
// he will hit, sky where his lantern mends. It is nobody's own, so nobody
// takes it away by leaving.
func (s *Server) showGiant(g *giant, a combat.Area, from, until float64, heal bool) {
	e := proto.Spot{Family: progress.SwordShield, Skill: giantSkill, At: a.At, Radius: a.Radius, From: from, Until: until, Patch: true, Form: a.Form, Heal: heal}
	if a.Form == combat.Strip {
		e.Length, e.Width, e.Yaw, e.Radius = a.Length, a.Width, a.Facing, 0
	}
	s.tellSpot(g.in, nil, e)
}

// giantSkill is the Skill of his Spots and of his shield's Laid, which no
// weapon has.
const giantSkill = 99

// giantWall sets his shield down: solid, and tall enough that no creature
// hits over it. The keepers' own shots go through. It never comes down on
// a keeper: it goes a little nearer or further, or there is only its light.
func (s *Server) giantWall(g *giant, ahead, at, secs float64) {
	cos, sin := math.Cos(g.yaw), math.Sin(g.yaw)
	var middle [3]float64
	var area combat.Area
	free := func(d float64) bool {
		middle = [3]float64{g.at[0] + d*cos, g.at[1], g.at[2] + d*sin}
		area = combat.Area{Form: combat.Strip, At: [3]float64{middle[0] - cos*shieldDeep/2, middle[1], middle[2] - sin*shieldDeep/2},
			Length: shieldDeep, Width: shieldWide, Facing: g.yaw}
		return !slices.ContainsFunc(s.players, func(p *player) bool {
			return p.here && p.in == g.in && s.inside(p.in, area, p.pos, physics.HalfWidth+0.5)
		})
	}
	if !slices.ContainsFunc([]float64{ahead, ahead + 1.5, ahead - 1.5, ahead + 3, ahead - 3, ahead + 4.5}, free) {
		return
	}
	s.lastID++
	o := &solid{in: g.in, area: area,
		height: shieldTall, shots: combat.StopFoes, from: at, until: at + secs,
		said: proto.Laid{ID: s.lastID, What: proto.LaidWall, Skill: giantSkill, Pos: middle, Yaw: g.yaw,
			Size: [3]float64{shieldWide, shieldTall, shieldDeep}, From: at, Until: at + secs}}
	s.parts.solids = append(s.parts.solids, o)
	s.tellIn(g.in, nil, o.said)
}

// shines has his lantern shine on the ground round the party.
func (s *Server) shines(g *giant, at, secs float64) {
	g.light = light{area: combat.Area{Form: combat.Circle, At: g.at, Radius: lightRing}, from: at, until: at + secs, next: at}
	s.showGiant(g, g.light.area, at, at+secs, true)
}

// giantLight mends everybody in his lantern's light, and stands up who is
// down in it. All friends are the same to it, of the party or not.
func (s *Server) giantLight(l *lantern) {
	g := l.giant
	for w := &g.light; w.next > 0 && w.next <= min(s.now, w.until-1e-9); w.next += lightEvery {
		for _, p := range s.players {
			if !p.here || p.in != g.in || !s.inside(p.in, w.area, p.pos, physics.HalfWidth) {
				continue
			}
			if p.down {
				s.rekindle(p, w.next)
			}
			if !p.down {
				s.mend(p, p, lightHeal)
			}
		}
	}
}

// giantSlows gives how fast a creature walks in his lantern's light when
// one keeper called it: they yawn.
func (s *Server) giantSlows(t *thing) float64 {
	for _, l := range s.lanterns {
		if g := l.giant; g != nil && g.said.Alone && g.in == t.in && s.now >= g.light.from && s.now < g.light.until && s.inside(t.in, g.light.area, t.pos, t.girth) {
			return lightSlow
		}
	}
	return 1
}

// behindGiant says whether a keeper stands in the light behind his shield
// at a moment: nothing gets through, whatever it is and wherever it comes
// from.
func (s *Server) behindGiant(p *player, at float64) bool {
	for _, l := range s.lanterns {
		if g := l.giant; g != nil && g.in == p.in && at >= g.shield[0] && at < g.shield[1] && s.inside(p.in, g.light.area, p.pos, physics.HalfWidth) {
			return true
		}
	}
	return false
}

// giantFeast has him come to a won dungeon's banner and nod, when the party
// had called him or their lantern was full: nothing is wasted.
func (s *Server) giantFeast(r *run) {
	for _, l := range s.lanterns {
		if l.r != r || l.giant != nil || l.call == nil && l.full < 1 {
			continue
		}
		there := l.keepers(s)
		s.giantComes(l, giantNods, [progress.Families]int{1, 1, 1, 1}, there, there)
	}
}

// tellGiant tells a player who has come into a world of him, if he is
// there, and has them told of their lantern again.
func (s *Server) tellGiant(p *player) {
	for _, l := range s.lanterns {
		delete(l.told, p) // their game forgot how full it is
		if l.giant != nil && l.giant.in == p.in && l.giant.said.Phase != proto.OldKeeperGone {
			p.out = append(p.out, l.giant.said)
		}
	}
}

func middleOf(ps []*player) [3]float64 {
	var m [3]float64
	low := math.Inf(1)
	for _, p := range ps {
		m[0] += p.pos[0] / float64(len(ps))
		m[2] += p.pos[2] / float64(len(ps))
		low = min(low, p.pos[1])
	}
	m[1] = low
	// Keepers far apart have no middle to stand in: he comes to the one
	// nearest to it.
	near := ps[0]
	for _, p := range ps {
		if flat(p.pos, m) < flat(near.pos, m) {
			near = p
		}
	}
	if flat(near.pos, m) > lightRing-1 {
		return near.pos
	}
	return m
}

// giantPlace gives where he stands, the way he faces, and whether only his
// arms and lantern have room. He stands beside the party and a little
// ahead, where they see him and he does not hide the enemy, on firm ground
// where no keeper is.
func (s *Server) giantPlace(g *giant, there []*player, aim [3]float64) (at [3]float64, yaw float64, low bool) {
	w := s.blocksOf(g.in)
	cos, sin := math.Cos(g.yaw), math.Sin(g.yaw)
	low = roofed(w, g.at)
	aside, ahead := 9.0, 8.0
	if low {
		aside, ahead = 5, 4
	}
	best, most := g.at, math.Inf(-1)
	for i, o := range [][2]float64{{ahead, aside}, {ahead, -aside}, {0, aside}, {0, -aside}, {-aside, 0}, {-aside, aside}, {-aside, -aside}, {ahead, aside + 4}, {ahead, -aside - 4}} {
		p := [3]float64{g.at[0] + cos*o[0] - sin*o[1], g.at[1], g.at[2] + sin*o[0] + cos*o[1]}
		score := -float64(i)
		if y, ok := groundAt(w, p); ok {
			p[1] = y
		} else {
			score -= 100
		}
		for _, k := range there {
			if flat(k.pos, p) < giantClear {
				score -= 1000 * (1 + giantClear - flat(k.pos, p))
			}
		}
		if !low && roofed(w, p) {
			score -= 50
		}
		if score > most {
			best, most = p, score
		}
	}
	return best, math.Atan2(aim[2]-best[2], aim[0]-best[0]), low
}

// groundAt gives the ground near a place's height, where there is any.
func groundAt(w *world.World, p [3]float64) (float64, bool) {
	if w == nil {
		return 0, false
	}
	x, y, z := int(math.Floor(p[0])), int(math.Floor(p[1]+1e-6)), int(math.Floor(p[2]))
	for d := 2; d >= -4; d-- {
		if world.InWorld(x, y+d-1, z) && world.InWorld(x, y+d, z) && w.At(x, y+d-1, z).Solid() && !w.At(x, y+d, z).Solid() {
			return float64(y + d), true
		}
	}
	return 0, false
}

// roofed says whether something is overhead within his height.
func roofed(w *world.World, p [3]float64) bool {
	if w == nil {
		return false
	}
	x, y, z := int(math.Floor(p[0])), int(math.Floor(p[1]+1e-6)), int(math.Floor(p[2]))
	for dx := -4; dx <= 4; dx += 2 {
		for dz := -4; dz <= 4; dz++ {
			for up := 6; up <= giantTall; up++ {
				if world.InWorld(x+dx, y+up, z+dz) && w.At(x+dx, y+up, z+dz).Solid() {
					return true
				}
			}
		}
	}
	return false
}
