package server

import (
	"cmp"
	"math"
	"slices"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// The starter weapon families (#321). A player holds the weapon of the
// family in their progress's Hand (progress.go), which they change with
// SetWeapon outside a fight. Besides blows that land where the body stands
// (fight.go), a weapon's skill may throw a shot, an arrow or a bolt that
// the server moves until it meets a solid block, an enemy or its range, or
// place a spot, a circle at the reticule that harms enemies or heals
// friends while it lasts.

// shotStep is the longest step a shot moves between checks, in blocks:
// less than any width, so it never steps over a thin enemy or block.
const shotStep = 0.25

// shotRise is how high above a player's feet a shot leaves: the middle of
// the body.
const shotRise = physics.Height / 2

// weapon gives the weapon a player holds.
func (p *player) weapon() *combat.Weapon { return combat.Of(p.char.Hand) }

// blocksOf gives the blocks of a world the server holds, by its number,
// or nil.
func (s *Server) blocksOf(in int) *world.World {
	switch {
	case in == proto.Land:
		return s.world
	case in == proto.Grounds:
		return s.grounds
	case workshopOwner(in) > 0:
		return s.workshops[workshopOwner(in)]
	case inDungeon(in):
		if r := s.dungeonOf(in); r != nil {
			return r.delve.w
		}
	case inScene(in):
		if c := s.sceneOf(in); c != nil {
			return c.w // a quest's set piece (#462)
		}
	}
	return nil
}

// setWeapon keeps a SetWeapon when the player may change weapons and has
// unlocked the type (#466), and
// tells them their progress either way.
func (s *Server) setWeapon(p *player, f progress.Type) {
	if s.mayPick(p) && s.tryOut(p, f) {
		return // lent, and told (#469)
	}
	if s.mayPick(p) && p.char.Has(f) && !p.lent && f != p.char.Hand {
		p.char.Hand = f
		s.dirty = true
		s.tell(p, proto.Wielded{Who: p.number, Family: f})
		s.partyNews = true // the party screen shows each weapon (#326)
		s.holdFamily(p)    // the best weapon of the family from the pack (#323)
		s.refit(p)
	}
	p.toldProgress(0, p.char.Hand)
}

// shot is an arrow or a bolt in flight.
type shot struct {
	hitOn    proto.ShotEnded // what it ends on (heard.go)
	id       int
	in       int
	by       *player
	skill    *combat.Skill
	family   progress.Type // the striker's weapon's, and the skill's place: for a burst's circle (#371 S4)
	n        int
	from     [3]float64
	dir      [3]float64
	pos      [3]float64
	gone     float64    // how far it has flown, in blocks
	at, last float64    // when it left, and the time it has been moved to
	hit      []*thing   // what a piercing shot, or one that hops, has hit, each once (#343, #480)
	on       *thing     // the creature it stopped in, for a hop or a mark (#480)
	home     *home      // set on its way back to its user (#480)
	said     proto.Shot // as the games were told of it, and how it last turned (parts_told.go)
	turn     *proto.ShotTurned
	mix      shotMix // what mixes did to it (#484, mixes.go)
	drawn    float64 // how far it was drawn, 0 to 1 (#462)
	step     string  // the quest step it was loosed on: it counts for no later one
	// A little shot of a ball that split (#482): whom it is meant for, nil
	// for nobody, and how far it flies.
	little bool
	only   *thing
	reach  float64
	guest  *player // whom a lid with a cup is for (#469: Room Service), or nil
}

// spot is a placed skill on the ground.
type spot struct {
	id          int
	in          int
	by          *player
	skill       *combat.Skill
	n           int           // the skill's place
	family      progress.Type // the striker's weapon's
	at          [3]float64
	yaw         float64 // the way a strip runs (#371)
	from        float64 // when it landed
	next, until float64 // its next tick, and when it ends
	// way is the way its blow faced, moved when it was last moved, and did
	// the creatures it has muddled (#480).
	way, moved float64
	did        map[*thing]bool
	touched    map[*thing]bool // and those its skill touched (#469)
	// told is where a spot that drifts was last said to be, and when; rests
	// says one that moved goes no further.
	told   [3]float64
	toldAt float64
	rests  bool
	mixed  castKey          // the cast it mixed with (#484, mixes.go)
	helped map[*player]bool // whom a spot that lasts helped up, once each (#468)
	// on is the keeper a glow goes with and heals alone (#482), and dark
	// says one that is over before its time.
	on   *player
	dark bool
}

// area gives the ground a spot covers: its circle, or its strip (#371).
func (g *spot) area() combat.Area {
	if st := g.skill.Spot.Strip; st != nil {
		return combat.Area{Form: combat.Strip, At: g.at, Length: st.Length, Width: st.Width, Facing: g.yaw}
	}
	if f := g.skill.Spot.Fan; f != nil {
		return combat.Area{Form: combat.Sector, At: g.at, Radius: f.Reach, Arc: f.Arc, Facing: g.yaw}
	}
	return combat.Area{Form: combat.Circle, At: g.at, Radius: g.skill.Spot.Radius}
}

// burn is harm a creature takes again after a burning hit.
type burn struct {
	t     *thing
	by    *player
	harm  int
	left  int
	every float64
	next  float64
	mix   string // the mix it is of (#484), or ""
}

// placeAt holds a placed skill's point to its range from the body, along
// the ground, and gives false for a point that is not a number.
func placeAt(from, point [3]float64, most float64) ([3]float64, bool) {
	for _, v := range point {
		if !finite(v) {
			return point, false
		}
	}
	dx, dz := point[0]-from[0], point[2]-from[2]
	if d := math.Hypot(dx, dz); d > most {
		point[0], point[2] = from[0]+dx/d*most, from[2]+dz/d*most
	}
	if math.Abs(point[1]-from[1]) > combat.Tall {
		point[1] = from[1] // a point far above or below is put at the feet
	}
	return point, true
}

// fire starts the shots of a blow whose moment has come: one, or Count
// in a fan Spread apart (#371: Triple Shot), the middle one the way the
// blow faces. Only a middle one leans with the assist.
func (s *Server) fire(p *player, b blow) {
	sh := b.skill.Shot
	n := max(1, sh.Count)
	for k := range n {
		off := (float64(k) - float64(n-1)/2) * sh.Spread
		assist := 0.0
		if off == 0 {
			assist = sh.Assist
		}
		s.fireOne(p, b, b.yaw+off, assist)
	}
}

// fireOne starts one shot of a blow: from the middle of the body, the way
// yaw faces, leant toward the enemy nearest that way within assist and
// the shot's range.
func (s *Server) fireOne(p *player, b blow, yaw, assist float64) {
	sh := b.skill.Shot
	from := [3]float64{p.pos[0], p.pos[1] + shotRise, p.pos[2]}
	sin, cos := math.Sincos(yaw)
	dir := [3]float64{cos, 0, sin}
	best := assist
	for _, t := range s.things {
		if !s.mayHurt(p, t, b.lands) {
			continue
		}
		to := [3]float64{t.pos[0] - from[0], t.pos[1] + shotRise - from[1], t.pos[2] - from[2]}
		d := math.Sqrt(to[0]*to[0] + to[1]*to[1] + to[2]*to[2])
		flat := math.Hypot(to[0], to[2])
		if flat < 1e-9 || d > sh.Range+t.girth {
			continue
		}
		angle := math.Acos(max(-1, min(1, (to[0]*cos+to[2]*sin)/flat)))
		if angle <= best {
			best = angle
			dir = [3]float64{to[0] / d, to[1] / d, to[2] / d}
		}
	}
	f := &shot{in: p.in, by: p, skill: b.skill, family: b.family, n: b.n, from: from, dir: dir, pos: from, at: b.lands, last: b.lands, drawn: b.drawn, step: b.step}
	if sh.Mend > 0 {
		dir = s.leanToFriend(f, yaw, assist) // it looks for friends, not enemies (#480)
		f.dir = dir
	}
	s.shots = append(s.shots, f)
	s.tellShot(f, sh.Range)
}

// place puts down the spot of a blow whose moment has come: at the point
// it was put, or (#371) at the user's feet as it lands, for a spot
// at_self and a strip, which runs the way the blow faces. A spot with a
// first harm takes it from the enemies inside at once.
func (s *Server) place(p *player, b blow) { s.placeAt(p, b, p.pos) }

// placeAt is place with the user's feet somewhere: a straw keeper does a
// skill for a player (#484).
func (s *Server) placeAt(p *player, b blow, feet [3]float64) {
	sp := b.skill.Spot
	g := &spot{in: p.in, by: p, skill: b.skill, n: b.n, family: b.family, at: b.point, way: b.yaw, from: b.lands, next: b.lands + sp.Every, until: b.lands + sp.Every*float64(sp.Ticks())}
	if sp.AtSelf || sp.Strip != nil || sp.Fan != nil {
		g.at = feet
	}
	told := proto.Spot{Who: p.number, Family: b.family, Skill: b.n, At: g.at, Radius: sp.Radius, From: b.lands, Until: g.until, Heal: sp.Friendly(), Twist: twistLook(b.skill)}
	if st := sp.Strip; st != nil {
		g.yaw = b.yaw
		told.Length, told.Width, told.Yaw = st.Length, st.Width, g.yaw
		if sp.End != nil && sp.End.Far {
			told.Length = s.fuseRuns(g) // Fuse (#482)
		}
	}
	if f := sp.Fan; f != nil {
		g.yaw = b.yaw // #469
		told.Form, told.Radius, told.Arc, told.Yaw = proto.Sector, f.Reach, f.Arc, g.yaw
	}
	if f := sp.Follow; f != nil {
		switch f.Who { // where one that drifts goes comes as SpotMoved (#480)
		case combat.FollowUser:
			told.Follow = p.number
		case combat.FollowWay:
			sin, cos := math.Sincos(g.way)
			told.Vel = [3]float64{cos * f.Speed, 0, sin * f.Speed}
		}
	}
	g.told, g.toldAt = g.at, b.lands
	s.spots = append(s.spots, g)
	s.ringsOn(g) // #469
	g.id = s.tellSpot(p.in, p, told)
	s.gather(g, b.lands) // Group Hug (#468)
	if sp.FirstHarm > 0 {
		s.spotHarm(g, sp.FirstHarm, b.lands) // Meteor's landing (#371)
		s.spotTouches(g, b.lands)            // #469
	}
	s.vines(g, b.lands) // Vine Hug (#468)
	s.layCups(g, b.lands)
	s.starsAfter(g) // Star Family (#482)
}

// around is a self skill's circle round the body (#371: Spin Slash, Fire
// Ring, Shield Bang), hit once at its clip's hit: the skill's harm to each
// enemy inside, then on those still standing its burn, its taunt and its
// push (S3).
func (s *Server) around(p *player, b blow) {
	area := combat.Area{Form: combat.Circle, At: p.pos, Radius: b.skill.Around}
	if m := b.skill.Move; m != nil && m.Blocks == 0 {
		area.At[1] = b.from[1] // it throws its user up: the circle stays on the ground (#480)
	}
	if h := b.skill.Haste; h != nil {
		for _, o := range s.players {
			if o.here && o.in == p.in && !o.down && s.inside(o.in, area, o.pos, physics.HalfWidth) {
				s.giveHaste(o, p, h, b.lands) // Hurrah (#480)
			}
		}
	}
	var beaten []*thing
	for _, t := range s.things {
		if !s.mayHurt(p, t, b.lands) || !s.inside(t.in, area, t.pos, t.girth) {
			continue
		}
		if s.hurt(p, t, b.skill.Harm, b.lands) {
			beaten = append(beaten, t)
			continue
		}
		s.ignite(p, t, b.skill.Burn, b.lands)
		if b.skill.Taunt > 0 {
			s.taunt(p, t, b.lands+b.skill.Taunt) // Shield Bang (#371 S3)
		}
		if b.skill.Knock > 0 {
			s.knock(p, t, b.skill.Knock) // Fire Ring's push (#371 S3)
		}
		s.moved(p, t, b.skill, b.lands)
	}
	for _, t := range beaten {
		s.defeat(t, b.lands)
	}
}

// ignite starts a burn on a creature a player's skill hit at a moment;
// the dummy does not burn. A nil burn is none.
func (s *Server) ignite(p *player, t *thing, b *combat.Burn, when float64) {
	if b != nil && t.kind != proto.Dummy {
		s.burns = append(s.burns, &burn{t: t, by: p, harm: b.Harm, left: b.Ticks, every: b.Every, next: when + b.Every})
	}
}

// mayHurt says whether a player's skill may hurt a thing at a moment: the
// dummy always, a creature of a sparring run or a dungeon run only when
// the player is in its run and the creature's spawn cue is over.
func (s *Server) mayHurt(p *player, t *thing, at float64) bool {
	if t.in != p.in || t.hidden {
		return false
	}
	if t.kind == proto.Dummy {
		return true
	}
	return t.run != nil && t.run.has(p) && t.active(at)
}

// hurt takes harm from a thing for a player's skill, tells everyone, and
// gives whether it is a creature that is now defeated. The dummy is whole
// again at once. Every harm a player does goes through here: a creature
// above the keeper's level takes less (#367 part 2), then the end boss's
// glow doubles it.
func (s *Server) hurt(p *player, t *thing, harm int, at float64) bool {
	return s.hurtBy(p, t, harm, at, proto.CauseBlow)
}

// hurtBy is hurt, with what the harm came of: a proto.CauseBlow and the
// others.
func (s *Server) hurtBy(p *player, t *thing, harm int, at float64, cause int) bool {
	foe := t.kind != proto.Dummy
	weak, raw := glowing(t, at), harm
	harm = s.against(p, t, harm)
	harm = min(weakened(t, harm, at), t.health) // the end boss's glow (#325)
	if foe && t.brain.shelled(at) {
		harm = 0 // the blow bounces off the shell
	}
	if t.run.covers() != nil {
		harm = 0 // it is won by covering them (quest_cover.go)
	}
	t.health -= harm
	if foe && harm > 0 {
		s.friendHit(p, t, at)            // #469
		s.ownHurts(p, t, raw, at, cause) // Little Boo, Static Socks
	}
	t.wake(at) // a hit ends a Lullaby's sleep (#480)
	if foe && harm > 0 {
		s.lanternWorks(p) // #485
	}
	// Weak tells the games the blow counted double, for its ×2! (#340).
	s.tellThing(t, proto.Hurt{ID: t.id, By: p.number, Harm: harm, Health: t.health, Weak: weak && harm > 0, Cause: cause})
	switch {
	case t.health > 0:
	case foe:
		return true
	default:
		t.health = t.most
		s.tellThing(t, t.said())
	}
	return false
}

// against gives the harm a keeper's skill does to a thing for their
// levels (#367 part 2): less to a creature whose level is above their
// keeper level, never less than the least share, and at least 1.
func (s *Server) against(p *player, t *thing, harm int) int {
	share := s.tuning().Against(p.char.Level, t.level)
	if harm <= 0 || share >= 1 {
		return harm
	}
	return max(1, int(math.Round(float64(harm)*share)))
}

// flyShots moves every shot on to now, in steps of at most shotStep
// blocks. A shot stops on a solid block, on the first thing it may hurt
// that it meets, and at its range.
func (s *Server) flyShots() {
	rest := s.shots[:0]
	for _, f := range s.shots {
		if !s.flyShot(f) {
			rest = append(rest, f)
		}
	}
	clear(s.shots[len(rest):])
	s.shots = rest
	s.takeFlights() // hops and ways home that started (#480)
}

// flyShot moves one shot on, and gives whether it stopped.
func (s *Server) flyShot(f *shot) bool {
	sh := f.skill.Shot
	if s.now <= f.last {
		return false
	}
	switch {
	case f.home != nil:
		return s.flyHome(f) // #480
	case sh.Mend > 0:
		return s.flyMend(f) // #480
	}
	most := f.farthest()
	goes := min(most, (s.now-f.at)*sh.Speed)
	for f.gone < goes {
		if s.mixShot(f) {
			return true // it went on as another (#484)
		}
		from := f.pos
		fromGone := f.gone
		f.gone = min(goes, f.gone+shotStep)
		to := f.pos
		for i := range to {
			to[i] = f.from[i] + f.dir[i]*f.gone
		}
		blockHit, blockAt, blocked := s.stopsShot(f.in, from, to)
		s.shotProps(f, from, to) // a dungeon's panes and lanterns (#324)
		s.questShot(f, from, to, sh.Width/2)
		var target *thing
		targetAt := 2.0
		for _, t := range s.things {
			at, ok := shotMeets(from, to, t, sh.Width)
			when := f.at + (fromGone+(f.gone-fromGone)*at)/sh.Speed
			if !ok || at >= targetAt || !s.mayHurt(f.by, t, when) || sh.Hops != nil && slices.Contains(f.hit, t) || f.passes(t) {
				continue
			}
			target, targetAt = t, at
		}
		switch {
		case blocked && blockAt <= targetAt:
			f.pos = blockHit
			f.ends(proto.HitBlock, 0, blockFrom(s.blocksOf(f.in), blockHit, f.dir))
			return s.burst(f, f.at+(fromGone+(f.gone-fromGone)*blockAt)/sh.Speed)
		case target != nil && sh.Pierce:
			// A wave goes on through: each enemy in this step it has not
			// hit yet, nearest first, up to a block in the way (#343).
			for _, m := range s.pierced(f, from, to, fromGone, blockAt, blocked) {
				s.shotHurts(f, m.t, fromGone+(f.gone-fromGone)*m.at)
			}
			if blocked {
				f.pos = blockHit
				f.ends(proto.HitBlock, 0, blockFrom(s.blocksOf(f.in), blockHit, f.dir))
				return s.endShot(f)
			}
			f.pos = to
		case target != nil:
			for i := range f.pos {
				f.pos[i] = from[i] + (to[i]-from[i])*targetAt
			}
			hitGone := fromGone + (f.gone-fromGone)*targetAt
			f.ends(proto.HitThing, target.id, world.Air)
			if sh.Burst != nil {
				f.on = target
				return s.burst(f, f.at+hitGone/sh.Speed) // Fireball bursts on it (#371 S4)
			}
			s.shotHurts(f, target, hitGone)
			f.on = target
			return s.endShot(f)
		default:
			f.pos = to
		}
	}
	f.last = s.now
	if most = f.farthest(); f.gone >= most { // a mix may have sent it on (#469)
		return s.burst(f, f.at+most/sh.Speed)
	}
	return false
}

// burst ends a shot where it is at a moment. A ball that bursts
// (#371 S4: Fireball) hits every enemy within its circle there with the
// skill's harm, then the shot's burn on those still standing, and every
// game is shown the circle in gold for a moment, as a circle that harms
// nothing by itself (a Spot with Patch). Any other shot just ends.
func (s *Server) burst(f *shot, when float64) bool {
	if f.skill.Shot.Burst != nil && !s.rollOn(f, when) { // Snowball Effect rolls on first (#482)
		s.blast(f, when, nil)
	}
	return s.endShot(f)
}

// blast is a ball bursting where it is at a moment, on every enemy in its
// circle but those it hit before. What it touched (f.on) is always hurt.
func (s *Server) blast(f *shot, when float64, but []*thing) {
	sh := f.skill.Shot
	ground := f.ground(s, combat.Tall)
	area := combat.Area{Form: combat.Circle, At: ground, Radius: sh.Burst.Radius}
	s.questShot(f, f.pos, f.pos, sh.Burst.Radius)
	var beaten []*thing
	for _, t := range s.things {
		if !s.mayHurt(f.by, t, when) || t != f.on && !s.inside(t.in, area, t.pos, t.girth) || slices.Contains(but, t) {
			continue
		}
		if s.hurtBy(f.by, t, f.skill.Harm, when, proto.CauseShot) {
			beaten = append(beaten, t)
		} else {
			s.ignite(f.by, t, sh.Burn, when)
			if f.skill.Knock > 0 {
				s.shove(t, f.pos, f.skill.Knock) // #469
			}
			s.touches(f.by, t, f.skill, when)
		}
	}
	for _, t := range beaten {
		s.defeat(t, when)
	}
	s.tellSpot(f.in, nil, proto.Spot{Who: f.by.number, Family: f.family, Skill: f.n, At: ground, Radius: sh.Burst.Radius,
		From: when, Until: when + burstShown, Patch: true, Twist: twistLook(f.skill)})
	s.split(f, when) // Three Little Fires (#482)
}

// burstShown is how long a burst's circle shows, in seconds: as long as
// an around hit's flash (#371).
const burstShown = 0.35

// shotHurts is a shot meeting a thing it may hurt, hitGone blocks along
// its flight: its harm, a defeat, or a burn.
// Every hit goes through Server.hurt, so the end boss's glow doubles it
// (#340).
func (s *Server) shotHurts(f *shot, t *thing, hitGone float64) {
	sh := f.skill.Shot
	when := f.at + hitGone/sh.Speed
	if f.mix.round[t] {
		return // the spark that ran round the ring was here before it (#469)
	} else if f.mix.round != nil {
		f.mix.round[t] = true
	}
	if s.hurtBy(f.by, t, f.skill.Harm, when, proto.CauseShot) {
		s.defeat(t, when)
		return
	}
	s.ignite(f.by, t, sh.Burn, when)
	if sh.Pin > 0 {
		s.pin(t, when+sh.Pin) // Snare Arrow (#371 S3)
	}
	if f.skill.Knock > 0 { // the way it flies (#469)
		s.shove(t, [3]float64{t.pos[0] - f.dir[0], t.pos[1], t.pos[2] - f.dir[2]}, f.skill.Knock)
	}
	s.touches(f.by, t, f.skill, when)
	s.mixHits(f, t, when) // #484
}

// met is a thing a shot step meets, at a share of the step.
type met struct {
	t  *thing
	at float64
}

// pierced gives the things a piercing shot's step from-to meets that it
// may hurt and has not hit yet, nearest first, short of a solid block in
// the way, and marks them hit.
func (s *Server) pierced(f *shot, from, to [3]float64, fromGone, blockAt float64, blocked bool) []met {
	sh := f.skill.Shot
	var out []met
	for _, t := range s.things {
		at, ok := shotMeets(from, to, t, sh.Width)
		if !ok || (blocked && at >= blockAt-1e-9) || slices.Contains(f.hit, t) {
			continue
		}
		when := f.at + (fromGone+(f.gone-fromGone)*at)/sh.Speed
		if !s.mayHurt(f.by, t, when) {
			continue
		}
		out = append(out, met{t, at})
	}
	slices.SortStableFunc(out, func(a, b met) int { return cmp.Compare(a.at, b.at) })
	for _, m := range out {
		f.hit = append(f.hit, m.t)
	}
	return out
}

// solidBetween gives the first place from-to meets a solid block. Shot
// steps are short, but a diagonal can cross a block close to a corner for
// less than one step, with neither endpoint inside it.
func solidBetween(blocks *world.World, from, to [3]float64) ([3]float64, float64, bool) {
	if blocks == nil {
		return to, 0, false
	}
	var lo, hi [3]int
	size := [3]int{world.WorldSizeX, world.WorldSizeY, world.WorldSizeZ}
	for i := range lo {
		least, most := min(from[i], to[i]), max(from[i], to[i])
		if most < 0 || least > float64(size[i]) {
			return to, 0, false
		}
		lo[i] = max(0, int(math.Floor(least)))
		hi[i] = min(size[i]-1, int(math.Floor(most)))
	}
	first := 2.0
	for x := lo[0]; x <= hi[0]; x++ {
		for y := lo[1]; y <= hi[1]; y++ {
			for z := lo[2]; z <= hi[2]; z++ {
				if !world.InWorld(x, y, z) || !blocks.At(x, y, z).Solid() {
					continue
				}
				if at, ok := segmentBlock(from, to, [3]int{x, y, z}); ok && at < first {
					first = at
				}
			}
		}
	}
	if first > 1 {
		return to, 0, false
	}
	hit := from
	for i := range hit {
		hit[i] += (to[i] - from[i]) * first
	}
	return hit, first, true
}

// shotMeets gives where on a shot step it first meets a thing, as a share
// from 0 to 1. A thing is its horizontal collision circle, extended up
// its body; checking the segment catches a grazing hit between endpoints.
func shotMeets(from, to [3]float64, t *thing, width float64) (float64, bool) {
	radius := t.girth + width/2
	dx, dz := to[0]-from[0], to[2]-from[2]
	x, z := from[0]-t.pos[0], from[2]-t.pos[2]
	enter, leave := 0.0, 1.0
	if a := dx*dx + dz*dz; a == 0 {
		if x*x+z*z > radius*radius {
			return 0, false
		}
	} else {
		b, c := 2*(x*dx+z*dz), x*x+z*z-radius*radius
		disc := b*b - 4*a*c
		if disc < 0 {
			return 0, false
		}
		root := math.Sqrt(disc)
		enter, leave = max(enter, (-b-root)/(2*a)), min(leave, (-b+root)/(2*a))
	}
	dy := to[1] - from[1]
	low, high := t.pos[1]-width/2, t.pos[1]+physics.Height+width/2
	if dy == 0 {
		if from[1] < low || from[1] > high {
			return 0, false
		}
	} else {
		a, b := (low-from[1])/dy, (high-from[1])/dy
		if a > b {
			a, b = b, a
		}
		enter, leave = max(enter, a), min(leave, b)
	}
	return enter, enter <= leave
}

// segmentBlock gives where on a segment it first meets a unit block, as
// a share from 0 to 1. It is the slab intersection of the segment and the
// block's axis-aligned box.
func segmentBlock(from, to [3]float64, cell [3]int) (float64, bool) {
	enter, leave := 0.0, 1.0
	for i := range from {
		low, high := float64(cell[i]), float64(cell[i]+1)
		d := to[i] - from[i]
		if d == 0 {
			if from[i] < low || from[i] > high {
				return 0, false
			}
			continue
		}
		a, b := (low-from[i])/d, (high-from[i])/d
		if a > b {
			a, b = b, a
		}
		enter, leave = max(enter, a), min(leave, b)
		if enter > leave {
			return 0, false
		}
	}
	return enter, true
}

// endShot is a shot stopping where it is: it hops on, turns home or sticks
// (#480), or it is over. It gives true.
func (s *Server) endShot(f *shot) bool {
	if s.afterShot(f) {
		return true
	}
	s.tellIn(f.in, nil, proto.ShotEnded{ID: f.id, Pos: f.pos, Hit: f.hitOn.Hit, Thing: f.hitOn.Thing, Block: f.hitOn.Block})
	return true
}

// tickSpots lets every spot act at each of its ticks that has come: harm
// for each enemy inside it, or healing for each friend inside it. A spot
// whose last tick has come is gone; a game knows when from its Until.
func (s *Server) tickSpots() {
	rest := s.spots[:0]
	for _, g := range s.spots {
		for g.next <= s.now+1e-9 && g.next <= g.until+1e-9 {
			s.moveSpot(g, g.next)
			s.spotTick(g, g.next)
			s.spotTouches(g, g.next) // #469
			s.spotStates(g, g.next)
			g.next += g.skill.Spot.Every
		}
		if g.next <= g.until+1e-9 {
			s.moveSpot(g, s.now)
			rest = append(rest, g)
			continue
		}
		if !g.dark {
			s.endSpot(g)
		}
	}
	clear(s.spots[len(rest):])
	s.spots = rest
	s.takeLit() // #482
}

// slowAt gives how fast a creature walks where it stands, the slowest of
// what holds it: a Snare Arrow's pin (0, or PinBoss for a rooted creature
// or a boss, #371 S3), a Drowsy Smoke's slow while it lasts (#371 S3), else
// 1.
func (s *Server) slowAt(t *thing) float64 {
	share := 1.0
	if s.now < t.pinUntil {
		if b := t.brain; b != nil && (b.rooted || b.boss != nil) {
			share = combat.PinBoss
		} else {
			return 0
		}
	}
	for _, g := range s.spots {
		sp := g.skill.Spot
		if g.in != t.in {
			continue
		}
		if sp.Slow > 0 && s.now >= g.from && s.now <= g.until && s.inside(t.in, g.area(), t.pos, t.girth) {
			share = min(share, sp.Slow)
		}
	}
	return min(share, s.stopped(t), s.drowsing(t), s.giantSlows(t)) // a Lullaby (#480), the Old Keeper's lantern (#485)
}

// knock pushes a creature a skill hit away from the player, on the sand
// and apart from the others: a skill's knock_blocks.
func (s *Server) knock(p *player, t *thing, blocks float64) {
	if t.brain == nil || t.brain.rooted {
		return // the dummy, a seedling and the end boss stand
	}
	dx, dz := t.pos[0]-p.pos[0], t.pos[2]-p.pos[2]
	d := math.Hypot(dx, dz)
	if d < 1e-9 {
		dx, dz, d = math.Cos(p.yaw), math.Sin(p.yaw), 1
	}
	to := [3]float64{t.pos[0] + dx/d*blocks, t.pos[1], t.pos[2] + dz/d*blocks}
	s.moveTo(t, s.room(t, to), t.yaw)
}

// spotTick is one tick of a spot at a moment.
func (s *Server) spotTick(g *spot, at float64) {
	sp := g.skill.Spot
	area := g.area()
	if sp.Friendly() {
		s.mendThings(g, at) // the thirsty flowers of a quest (#468)
		for _, o := range s.players {
			if !o.here || o.in != g.in || !s.inside(o.in, area, o.pos, physics.HalfWidth) || g.on != nil && o != g.on {
				continue
			}
			if o.down && sp.Revive && g.helps(o) {
				if o != g.by {
					s.lanternHelped(o) // #485
				}
				s.rekindle(o, at) // Rekindle (#371 S4), then its heal
			}
			if o.down {
				continue
			}
			if sp.Heal > 0 {
				s.mend(o, g.by, sp.Heal)
			}
			if sp.Ward != nil {
				s.giveWard(o, g.by, sp.Ward, at) // Ember Shield (#371 S3)
				s.mixWard(g, o, at)              // #484: before keepWard, which keeps until when it lasts
				s.keepWard(o, g, at)             // #482
			}
			if sp.Glow != nil && sp.Glow.Reach == 0 {
				s.light(g, o, at) // Good Morning (#482)
			}
		}
		return
	}
	if g.skill.Harm > 0 { // a Drowsy Smoke may only slow (#371 S3)
		s.spotHarm(g, g.skill.Harm, at)
	}
}

// spotHarm takes harm from every enemy in a spot at a moment.
func (s *Server) spotHarm(g *spot, harm int, at float64) {
	area := g.area()
	var beaten []*thing
	for _, t := range s.things {
		if s.mayHurt(g.by, t, at) && s.inside(t.in, area, t.pos, t.girth) && s.hurtBy(g.by, t, harm, at, proto.CauseSpot) {
			beaten = append(beaten, t)
		}
	}
	for _, t := range beaten {
		s.defeat(t, at)
	}
}

// mend heals a player, up to their most health, and tells everyone in
// their world. A player at their most is not told anything.
func (s *Server) mend(p, by *player, heal int) {
	most := p.vitals().Most
	heal = min(heal, most-p.health)
	if heal <= 0 {
		return
	}
	p.health += heal
	if by != p {
		s.lanternWorks(by) // #485
	}
	s.tellIn(p.in, nil, proto.Mended{Who: p.number, By: by.number, Heal: heal, Health: p.health})
}

// tickBurns lets every burn whose moment has come take its harm.
func (s *Server) tickBurns() {
	rest := s.burns[:0]
	for _, b := range s.burns {
		for b.left > 0 && b.next <= s.now+1e-9 {
			// A burn is still the player's skill. If its player has left
			// the run (or the creature is gone), it may not bypass the same
			// run and spawn-cue checks as the hit that started it.
			if !s.has(b.t) || !s.mayHurt(b.by, b.t, b.next) {
				b.left = 0
				break
			}
			if s.hurtBy(b.by, b.t, b.harm, b.next, proto.CauseBurn) {
				s.defeat(b.t, b.next)
				b.left = 0
				break
			}
			b.left--
			b.next += b.every
		}
		if b.left > 0 {
			rest = append(rest, b)
		}
	}
	clear(s.burns[len(rest):])
	s.burns = rest
}

// has says whether a thing is still in the worlds.
func (s *Server) has(t *thing) bool {
	for _, o := range s.things {
		if o == t {
			return true
		}
	}
	return false
}

// dropOwn takes away the shots, spots and burns of a player who left, and
// what the shared parts keep of them (#480).
func (s *Server) dropOwn(p *player) {
	s.dropParts(p)
	shots := s.shots[:0]
	for _, f := range s.shots {
		if f.by != p {
			shots = append(shots, f)
		} else {
			s.tellIn(f.in, nil, proto.ShotEnded{ID: f.id, Pos: f.pos})
		}
	}
	clear(s.shots[len(shots):])
	s.shots = shots
	spots := s.spots[:0]
	for _, g := range s.spots {
		if g.by != p {
			spots = append(spots, g)
		}
	}
	clear(s.spots[len(spots):])
	s.spots = spots
	burns := s.burns[:0]
	for _, b := range s.burns {
		if b.by != p {
			burns = append(burns, b)
		}
	}
	clear(s.burns[len(burns):])
	s.burns = burns
}
