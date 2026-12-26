package server

import (
	"math"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/fluidity"
	"github.com/TysonLabs/emberkeep/internal/gear"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// Fighting on the server. A player says that a blow starts; the server
// tells the others, and when the blow's hit moment comes it works out
// what the blow lands on and takes the health.
//
// The server takes a player's word for when a blow may start, as it does
// for where the player is: the players on a server know each other. What
// a blow lands on is the server's to say, so that everyone sees one
// fight.

// maxBlows is the most blows of one player that can be on their way. A
// body does one at a time; this only bounds what a strange game can ask.
const maxBlows = 4

// MaxTick is the most time one Tick counts, in seconds. A server that
// stood still for longer does not make up the time.
const MaxTick = 1.0

// thing is something in the world that is not a player.
type thing struct {
	in           int // the world it is in
	id, kind     int
	pos          [3]float64
	yaw          float64
	health, most int
	girth        float64 // half its width, in blocks
	// since is when a creature's spawn cue started; 0 for the dummy.
	since float64
	// hidden is the dummy, out of the way during a sparring run: nobody
	// sees it or can hit it.
	hidden bool
	// of is whose body it is in a round of a duel, or nil (#635, duel.go). No
	// game is told of it.
	of *player
	// brain is what a creature of a sparring run has in mind; nil for the
	// dummy.
	brain *brain
	// run is the run a creature is of, a sparring run or a dungeon run;
	// nil for the dummy.
	run *run
	// power makes its hits' harm more, for a dungeon's level band (#324):
	// 0 is 1. loot is what it drops in a dungeon.
	power float64
	loot  gear.Source
	// level is its level (#367 part 2): a keeper whose keeper level is
	// below it does less harm to it. 0 is none, the dummy's.
	level int
	// slot is the place in its ward of a creature of the Keep (#443).
	slot *wardSlot
	// pinUntil is when a Snare Arrow's pin lets it walk again (#371 S3).
	pinUntil float64
	parts    thingParts // the shared skill parts' (#480, parts.go)
	shovedAt float64    // when the perk Big Shove may push it again (#604)
	pushedAt float64    // when a basic attack may push it again (#639)
	poise    poise      // #639, knockback.go
	owed     float64    // the part of its health that is only rounding (#609, partyscale.go)
	notches  int        // of a boss: how many have given their orbs in this fight (#670, orbs.go)
}

// hits gives the harm of one of a creature's hits.
func (t *thing) hits(harm int) int {
	if t.power <= 0 {
		return harm
	}
	return int(math.Round(float64(harm) * t.power))
}

func (t *thing) said() proto.Thing {
	return proto.Thing{ID: t.id, Kind: t.kind, Pos: t.pos, Yaw: t.yaw, Health: t.health, Most: t.most, Since: t.since, Level: t.level}
}

// blow is a blow on its way.
type blow struct {
	skill  *combat.Skill
	n      int           // the skill's place in the weapon (Strike.Skill)
	reach  float64       // how far a blow that lands where the body stands reaches
	family progress.Type // the striker's weapon's
	point  [3]float64    // a placed skill's point (#321)
	from   [3]float64    // where the body stood as it started: a dash's strip runs from it (#371 S4)
	yaw    float64
	rise   float64     // how far up a shot goes, in radians (#505)
	target *[3]float64 // the place under the reticle, for a shot: nil goes the way of yaw and rise
	lands  float64     // the server's time when the hit lands
	seed   uint32      // the striker's, for the pieces it throws up
	drawn  float64     // how far a drawn shot was drawn, 0 to 1 (#462)
	step   string      // the quest step on which the blow was accepted
	turn   int         // how many times it has turned already (#481: Spinning Top)
	first  float64     // when its first turn landed, once it has turned
	let    bool        // its button was let go before its first hit (#469: combat.Held)
	ends   bool        // it is the last of a combo (#639)
}

// far gives how far a blow reaches: a held fan grows (#469).
func (b blow) far() float64 {
	if f := b.skill.Fan; f != nil {
		return f.Reach
	}
	return b.reach
}

// The target to practise on.
const (
	dummyHealth = 100
)

// Spawn puts a thing on the land and tells everyone there. It gives the
// thing's ID, or 0 for a kind there is none of or a place that is none.
func (s *Server) Spawn(kind int, pos [3]float64, yaw float64) int {
	return s.spawn(proto.Land, kind, pos, yaw)
}

func (s *Server) spawn(in, kind int, pos [3]float64, yaw float64) int {
	if kind != proto.Dummy || !finite(pos[0], pos[1], pos[2], yaw) {
		return 0
	}
	s.lastID++
	t := &thing{in: in, id: s.lastID, kind: kind, pos: pos, yaw: yaw, health: dummyHealth, most: dummyHealth, girth: combat.DummyGirth}
	s.things = append(s.things, t)
	s.tellIn(in, nil, t.said())
	return t.id
}

// tell queues an event for every player who is here in the same world as
// a player, but for that player.
func (s *Server) tell(p *player, e proto.Event) { s.tellIn(p.in, p, e) }

// tellIn queues an event for every player who is here in a world, but for
// one.
func (s *Server) tellIn(in int, but *player, e proto.Event) {
	for _, o := range s.players {
		if o.here && o.in == in && o != but {
			o.out = append(o.out, e)
		}
	}
}

// meet tells a player who has come into a world of who and what is there,
// and tells those who are there of the player.
func (s *Server) meet(p *player) {
	for _, o := range s.players {
		if o.here && o.in == p.in && o != p {
			p.out = append(p.out, o.shown())
			if o.fighting {
				p.out = append(p.out, proto.Stanced{Who: o.number, Fighting: true})
			}
			s.tellOutfit(p, o)
			s.tellStates(p, o)
			o.out = append(o.out, p.shown())
			if p.fighting {
				o.out = append(o.out, proto.Stanced{Who: p.number, Fighting: true})
			}
			s.tellOutfit(o, p)
			s.tellStates(o, p)
			s.tellCharm(p, o)
			s.tellCharm(o, p)
		}
	}
	s.toldArenas(p) // #670
	for _, t := range s.things {
		// A ward's creatures are told to the keepers near it (#443), and a
		// quest's to those in its fight (#462).
		if t.in == p.in && !t.hidden && t.of == nil && (t.run == nil || t.run.kw == nil && t.run.quest == nil) {
			p.out = append(p.out, t.said())
			p.out = append(p.out, s.thingStates(t)...)
		}
	}
	s.tellStanding(p)
	s.tellGiant(p) // #485
}

// tellStates gives dst the timed combat states src has now. Their original
// events may have happened before dst entered this world.
func (s *Server) tellStates(dst, src *player) {
	if g := s.guardSaid(src); g.Until > s.now {
		dst.out = append(dst.out, g)
	}
	if src.ward > 0 && s.now < src.wardUntil {
		dst.out = append(dst.out, proto.Warded{Who: src.number, Left: src.ward, Until: src.wardUntil})
	}
	dst.out = append(dst.out, s.partStates(src)...) // #480
	s.tellEcho(dst, src)                            // #486
}

// stance takes a player's weapon out, or puts it away.
func (s *Server) stance(p *player, fighting bool) {
	if p.fighting == fighting || fighting && s.onTiptoe(p) {
		return
	}
	p.fighting = fighting
	if !fighting {
		s.dropBlows(p) // a blow that has not landed is given up (#246)
	}
	s.tell(p, proto.Stanced{Who: p.number, Fighting: fighting})
}

// strike starts a player's blow.
func (s *Server) strike(p *player, r proto.Strike) {
	if !p.char.Hand.Built() {
		return // bare hands strike nothing (#466)
	}
	if s.duelBars(p) {
		return // #635
	}
	// The combo step (#235, #243) picks the blow: slash up has the basic
	// attack's harm, reach and shape, and the finisher the finisher
	// block's (fluidity.json).
	f := fluidity.Tuned()
	w := s.held(p)
	skill := w.Blow(r.Skill, r.Combo, f)
	if !p.fighting || p.down || skill == nil || !finite(r.Yaw) || !finite(r.Points[0][:]...) || !finite(r.Points[1][:]...) || !p.mayAim(r.Target) || len(p.blows) >= maxBlows {
		return
	}
	if !s.onBar(p, r.Skill) {
		return // a skill not unlocked, or not on the bar (#371)
	}
	if r.Press > 0 {
		if skill = s.secondPress(p, r.Skill, skill); skill == nil {
			return
		}
	}
	skill = combat.Stronger(skill, s.gearStats(p).Damage) // #323
	skill = s.levelled(p, skill, w.Kind)                  // #367
	skill = s.ownStrikes(p, r, skill)                     // #469
	r.Draw = s.readyDraw(p, skill, r.Draw)                // #481: Eagle Hop
	skill = combat.Drawn(skill, float64(r.Draw))          // the Bow's draw (#341)
	skill = s.fromLookout(p, skill)                       // #469: from the top of a Lookout
	step := ""
	if v, ok := s.current(p); ok {
		step = v.key()
	}
	b := blow{skill: skill, n: r.Skill, reach: w.Reach(skill), family: w.Kind, from: p.pos, yaw: r.Yaw, lands: s.now + hitIn(r, w, skill, f), seed: r.Seed, drawn: skill.Draw.Share(float64(r.Draw)), step: step, ends: r.Combo > 0 && w.Blow(r.Skill, r.Combo+1, f) == nil}
	if most := skill.Placed(); most > 0 {
		// A placed skill lands where it was put, held to its range. A
		// spot at_self or a strip is put at the body as it lands (#371).
		point, ok := placeAt(p.pos, r.Point, most)
		if !ok {
			return
		}
		b.point = s.onGround(p, point) // #506
	}
	b = p.takesAim(b, r.Target) // #505
	b = p.goesTo(b)             // #469
	b = s.slides(p, b)          // The Long Slide
	if a := skill.Again; a != nil {
		p.parts.pressed = pressed{n: r.Skill, from: p.pos, until: b.lands + a.Within}
	}
	s.unblock(p) // #635
	p.blows = append(p.blows, b)
	s.delveStrike(p, w.Kind, w.Kind == progress.SwordShield && r.Skill == 1) // #325's challenges: the Shield Slam
	s.tell(p, proto.Blow{Who: p.number, Skill: r.Skill, Combo: r.Combo, At: r.At, Seed: r.Seed, Family: b.family, Point: b.point,
		Press: r.Press, Held: r.Held, Points: r.Points})
	if !s.dueling(p) {
		s.seesSkill(p, w.Kind, r.Skill) // #483
		s.diaryBlow(p, skill)
	}
}

// hitIn gives how long after its Strike a blow's hit lands, in seconds. A
// skill's hit is at its clip's moment. A step of the combo hits at its
// moment in the combo (#243), counted from where the combo's clock was as
// the step started (Strike.At), which is held inside the clip: from its
// start to the hit. A weapon with no combo (#321) hits at its clip's moment
// for its basic attack too. A drawn shot (#341) is told of as the draw is
// let go, so it hits that long before its clip's moment: its wind-up.
func hitIn(r proto.Strike, w *combat.Weapon, skill *combat.Skill, f *fluidity.Fluidity) float64 {
	if skill.Draw != nil {
		// A drawn shot (#341) is told of as the draw is let go: the
		// clip's wind-up was the draw, and the arrow leaves at its hit.
		return combat.LooseIn(skill)
	}
	if r.Skill != 0 || w.Back.Act == nil {
		return skill.Act.HitTime()
	}
	hit := f.StepHitMS(r.Combo)
	return (hit - math.Max(0, math.Min(hit, float64(r.At)))) / 1000
}

// roll is a player's dodge roll, or a dash back, that gives up what they
// were at (#202). It cancels every blow of the player whose hit has not
// landed. A blow that has landed is not undone. That a dodge roll started
// is told apart, by Motion (dodge.go).
func (s *Server) roll(p *player) {
	s.dropBlows(p)
	s.delveRoll(p) // Brave and bold (#325)
	s.echoStop(p)  // #486
}

// dropBlows gives up every blow of a player whose hit has not landed: a
// dodge roll (#202), putting the weapon away, or going down in Sparring
// (#246). The blow lands nothing and carves nothing, and the others in
// the player's world are told with BlowCancelled, so no game shows its
// hit. The player's own game ends the blow itself.
func (s *Server) dropBlows(p *player) {
	for _, b := range p.blows {
		s.tell(p, proto.BlowCancelled{Who: p.number, Seed: b.seed})
		if b.n == p.parts.pressed.n {
			p.parts.pressed = pressed{} // no second press after a first that never landed (#469)
		}
	}
	was := p.blows
	p.blows = nil
	for _, b := range was {
		if b.skill.Held != nil && b.turn > 0 {
			s.heldOver(p, b) // #469
		}
	}
	// The same moments lower a raised shield; a keeper who went down
	// loses their ward too (#371 S3).
	s.lower(p)
	if p.down {
		s.unward(p)
		s.fallen(p) // and what the shared parts gave them (#480)
	}
}

// Tick lets time pass on the server: dt seconds since the last Tick. The
// blows whose hit moment has come land.
func (s *Server) Tick(dt float64) {
	if !(dt > 0) {
		return
	}
	s.now += math.Min(dt, MaxTick)
	s.passDay(math.Min(dt, MaxTick))
	// Move timed phases on before resolving blows. A blow is judged at its
	// planned landing time, so one due after a spawn cue must land in the
	// fight even when this Tick is the first to notice both boundaries.
	s.sparTick()
	s.duelTick() // #635
	s.gaits()    // #670
	s.dungeonTick()
	s.wardTick()       // the Keep's wards (#443)
	s.pocketTick()     // the encounter pockets of the open land (#567)
	s.settled()        // who was put somewhere, and said nothing near it since (#633)
	s.noteSafeGround() // where a Hearth-Bubble may open (#609)
	s.lootTick()       // what lies on the ground too long (#604)
	s.keepDayTick()    // the Keep's day: new bounties, chests full again (#451)
	s.questTick()      // the quests (#462)
	s.heroicTick()     // #635
	s.waystoneTick()   // #633
	s.survivalTick()   // potions, orbs and rest (#670)
	for _, p := range s.players {
		if !p.here || len(p.blows) == 0 {
			continue
		}
		rest := p.blows[:0]
		for _, b := range p.blows {
			if b.lands > s.now {
				rest = append(rest, b)
				continue
			}
			if b.skill.Held != nil {
				s.hit(p, s.heldTurn(p, b))
				if next, ok := b.holdsAgain(); ok {
					rest = append(rest, next)
				} else {
					s.heldOver(p, b)
				}
				continue
			}
			for {
				s.hit(p, b)
				next, ok := b.turnsAgain()
				if !ok {
					break
				}
				if next.lands > s.now {
					rest = append(rest, next)
					break
				}
				b = next // a late Tick still lands every turn that came due
			}
		}
		p.blows = rest
	}
	// Shots, spots and burns (#321) act after the blows, in that order.
	s.flyShots()
	s.tickSpots()
	s.tickBurns()
	s.tickParts()    // the shared skill parts (#480)
	s.tickMixes()    // #484
	s.tickCharms()   // what keepsakes do (#466)
	s.tickEchoes()   // #486
	s.tickLanterns() // the party's lantern and the Old Keeper (#485)
	s.tickPerks()    // sparks and thorns on their way (#604)
	// The creatures move and attack after the blows of this tick, so a
	// creature a blow defeated does nothing more.
	s.think()
	s.tickWards() // Keep Warm (#482)
	s.tellParties()
	s.tellFriends()
	s.tellOutfits()
	s.tellStands() // #604
	s.tellBuilt()
	s.tellCarving(s.carving.Tick(s.now))
	s.waterTick(math.Min(dt, MaxTick))
	s.diaryTick() // #622
}

// hit works out what a blow lands on, from where the player stands now.
// A creature of a sparring run is hurt only by a player in the run, and
// not during its spawn cue. One whose health is gone is defeated, at the
// moment the blow lands.
func (s *Server) hit(p *player, b blow) {
	if b.bats() {
		p.swungAt = b.lands
	}
	defer s.mixBlow(p, b) // what it goes through (#484)
	s.tucks(p, b)         // #469: before it wakes them
	if _, up := combat.Own[combat.SlingLob](b.skill); !up {
		s.questStrike(p, b) // a quest's things that want a blow (#462); a pot is in the air
	}
	if b.skill.SetsOff {
		defer s.setOff(p, b.lands) // the marks it leaves too (#469)
	}
	if s.ownHit(p, b) || b.skill.Around > 0 && b.skill.Harm == 0 {
		return // a weapon's own part, or a circle that is only for one (#469)
	}
	if s.hitPart(p, b) {
		return // one of the shared parts (#480)
	}
	switch {
	case b.skill.Shot != nil:
		s.fire(p, b)
		s.loose(p, b) // the enemies' shots they caught (#480)
		return
	case b.skill.Spot != nil:
		s.place(p, b)
		return
	case b.skill.Skips != nil:
		s.skip(p, b) // #469
		return
	case b.skill.Around > 0:
		s.around(p, b)
		return
	case b.skill.Guard != nil:
		s.raise(p, b) // Raise Shield (#371 S3)
		return
	case b.skill.Move != nil:
		s.charge(p, b) // Shield Charge; Leap Back hits nothing (#371 S4)
		return
	}
	// The blade or the shield meets the ground whether or not it meets
	// anything else.
	s.carveBlow(p, b)
	s.strikeProps(p, b) // a dungeon's panes and lanterns (#324)
	var beaten []*thing
	harm, crit := s.critical(p, b.skill.Harm, b.lands)
	for _, t := range s.things {
		if !s.blowLands(p, b, b.yaw, t) {
			continue
		}
		if !s.mayHurt(p, t, b.lands) {
			s.bounces(p, t, b.lands) // #670
			continue
		}
		beat := s.hurtHard(p, t, harm, b.lands, proto.CauseBlow, crit)
		if crit == proto.CritCounter {
			s.countered(p, t, b.lands)
		}
		if beat {
			beaten = append(beaten, t)
			continue
		}
		if b.skill.Knock > 0 {
			s.knock(p, t, b.skill.Knock)
		}
		s.basicPush(t, b.family, b.n, p.pos, b.lands) // #639
		s.heavyPoise(t, b.family, b.n, b.ends, b.lands)
		s.moved(p, t, b.skill, b.lands)
	}
	for _, t := range beaten {
		s.defeat(t, b.lands)
	}
	s.afterBlow(p, b) // #481: Aftershock, Low Wall
}
