package server

import (
	"cmp"
	"math"
	"slices"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/creature"
	"github.com/TysonLabs/emberkeep/internal/footing"
	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// What the creatures of a sparring run do: pick a player, move, and attack.
// It is the same for the same moves of the players: nothing is random.
//
// A creature picks the nearest player who is up, and keeps that target
// until another is at least switchGap nearer, looking again at most every
// recheck seconds, or at once when its target is down or out of the run.
// It moves its own way until its target is in range and its cooldown is
// over, then attacks: the ground is fixed when the wind-up starts, at where
// the target stood then. The hit is judged with that ground, the creature
// is open, recovers, and waits its cooldown.

// How creatures choose and move. Distances are in blocks across the ground,
// speeds in blocks a second.
const (
	switchGap = 2.0 // another player must be this much nearer to take a creature's eye
	crowd     = 3.0 // in a dungeon, each other creature after a keeper makes them seem this much farther (#326)
	recheck   = 1.0 // seconds between looks for a nearer player
	apart     = 1.2 // creatures keep their middles this far apart, a big one farther (manner.big)
	houndNear = 5.0 // a Cinderhound circles its target no nearer than this
	houndFar  = 7.0 // and no farther than this
	closeIn   = 2.5 // a creature that walks to its target stops this near it
	burstNear = 0.1 // one whose burst comes next walks this far inside its range (#570)

	// How a hit-and-run creature looks for its way off (slither, #570), in
	// blocks: a step, how far ahead it looks, and the least it must gain.
	slitherStep = 0.25
	slitherLook = 1.5
	slitherGain = 0.1
)

// manner is how a kind of creature moves and attacks.
type manner struct {
	attack *creature.Attack
	speed  float64
	circle bool // circles its target while its attack waits, as a Cinderhound does
	// stand is the nearest it walks to its target, in blocks: a lobber
	// throws from afar (#325), and a long body keeps its head out of its
	// target (#567), and a short reach comes nearer than closeIn (#576).
	// 0 walks in to closeIn.
	stand float64
	// big is a creature wider than the others make room for: it and any
	// other creature keep both their girths apart (#567).
	big bool
	// far is a second attack for a target out of reach of the first: the
	// Old Rootmother's Root Slam (#325).
	far *creature.Attack
	// special is a second attack with a clip of its own (#567), started in
	// place of attack by the rule in pickSpecial. Its Range is its own, in
	// a dungeon too. Its Cooldown is only its own: from the end of its
	// recovery until the creature may start another. The wait before the
	// creature's next attack is the same after it as after attack.
	special *creature.Attack
	// tricks are more attacks, each with a clip of its own (creature.Kind.Tricks).
	tricks []foeTrick
	// flee is how far from its target it slithers while its attack waits, in
	// blocks (#570): the Meadow Snake's hit and run. 0 stays near.
	flee float64
	// rooted stands where it grew: it turns, and nothing moves it (#570).
	rooted bool
	// antics are the ways of a creature with a mind of its own (slinger.go),
	// or nil.
	antics *antics
}

var manners = map[int]manner{
	proto.Sproutling:  {attack: creature.SeedlingHop, speed: 4},
	proto.Cinderhound: {attack: creature.EmberLunge, speed: 5, circle: true},
	proto.Brambleback: {attack: creature.BrambleRoll, speed: 3},
	// The Mossy Meadowlands' (#570).
	proto.MeadowSproutling: {attack: creature.HopLunge, special: creature.PollenPop, speed: 3.5},
	proto.AcornSlinger: {attack: creature.AcornLob, special: creature.AcornScatter, speed: 6.5, stand: 8, antics: slinger,
		tricks: []foeTrick{{creature.AcornBazooka, 9}, {creature.AcornBomb, 5}}},
	proto.MeadowBrambleback: {attack: creature.HornCharge, special: creature.ThornShake, speed: 3},
	proto.MossyRuinGolem:    {attack: creature.StoneSweep, special: creature.RuinStomp, speed: 2, stand: 3, big: true},
	proto.MeadowSnake:       {attack: creature.CoilStrike, speed: 5, flee: 6},
	proto.GlasswingMoth:     {attack: creature.PrismSwoop, special: creature.DazzlingDust, speed: 3, stand: 3.5},
	proto.VineLash:          {attack: creature.VineWhip, special: creature.SpinLash, rooted: true},
	// The Spring dungeons' (#325). A dungeon's file gives their speed,
	// reach, harm and wait; these are the moves.
	proto.MireNewt:        {attack: creature.MudLob, speed: 3, stand: 6},
	proto.BloomSpitter:    {attack: creature.ThornLob, speed: 2, stand: 7},
	proto.DrownedGardener: {attack: creature.Splash, speed: 2, stand: 6},
	proto.Bloomwarden:     {attack: creature.ThornRing, speed: 2.5},
	proto.OldRootmother:   {attack: creature.RootSweep, speed: 2, far: creature.RootSlam},
	// The Bubbling Bog's (#567).
	proto.BarfBlob:      {attack: creature.BounceSplat, special: creature.BlobSpit, speed: 4},
	proto.BogGoblinMage: {attack: creature.StaffBolt, special: creature.BogHex, speed: 2.5, stand: 4.5},
	proto.SwampBear:     {attack: creature.ClawSwipe, special: creature.BogSlam, speed: 3, stand: 2.85, big: true},
	proto.BarfHound:     {attack: creature.TripleBite, special: creature.SlimeLob, speed: 3.5, stand: 4.1, big: true},
	// The Goblin Crags' (#575). The trolls stand so near that the club and
	// the maul, which reach 2.0 and 2.7 blocks at the hit, meet their target.
	proto.GoblinScavenger:  {attack: creature.ScrapSlash, special: creature.SpinLeap, speed: 4},
	proto.GoblinSapper:     {attack: creature.BombLob, special: creature.BigBomb, speed: 2.5, stand: 4.5},
	proto.GoblinShaman:     {attack: creature.CrystalBolt, special: creature.CrystalHex, speed: 2.5, stand: 4.5},
	proto.CragTroll:        {attack: creature.ClubChop, special: creature.CragSlam, speed: 2.5, stand: 2.7, big: true},
	proto.CrystalTrollBoss: {attack: creature.MaulChop, special: creature.CrystalSlam, speed: 2.5, stand: 3.3, big: true},
	// The Whispering Amberwood's (#576). All but the wisp fight hand to
	// hand, and stand so near that their attack reaches their target. The
	// wisp stands where its special does.
	proto.LanternMyconid:  {attack: creature.CapBash, special: creature.SporeFlash, speed: 3.5, stand: 1.9},
	proto.HollowScarecrow: {attack: creature.ScytheSweep, special: creature.HarvestWhirl, speed: 4, stand: 2.05},
	proto.ShrineWisp:      {attack: creature.EmberSpark, special: creature.LureFlash, speed: 3, stand: 3.1},
	proto.AmberTreant:     {attack: creature.BranchHaymaker, special: creature.RootQuake, speed: 2, stand: 2.6, big: true},
	proto.ElderOwlbear:    {attack: creature.ClawCombo, special: creature.WingGust, speed: 3, stand: 2.55, big: true},
	// The mountain's (#578).
	proto.SkeletonWarrior:  {attack: creature.SwordChop, special: creature.ShieldBash, speed: 3.2},
	proto.SkeletonMage:     {attack: creature.EmberBolt, special: creature.LavaRing, speed: 2.5, stand: 4.5},
	proto.KeepPhantom:      {attack: creature.PhantomReach, special: creature.ChillPulse, speed: 3},
	proto.AshenDreadKnight: {attack: creature.DreadCleave, special: creature.DreadSlam, speed: 2.5, stand: 2.85, big: true},
	proto.CinderHatchling:  {attack: creature.CinderBite, special: creature.SparkBreath, speed: 4.2, stand: 2.85},
	proto.ObsidianGargoyle: {attack: creature.ObsidianRake, special: creature.StoneSlam, speed: 3, stand: 2.85, big: true},
}

// splashGap is how far apart the middles of the Drowned Gardener's three
// splashes are, across the way it throws: room for a keeper between each
// (#325, rule 6).
const splashGap = 5.4

// brain is what a creature of a run has in mind.
type brain struct {
	at     float64 // when it last moved on
	target *player
	wits   *wits   // how it notices keepers and gives them up, or nil (aggro.go, #670)
	alert  float64 // it only turns to who it noticed until then
	// taunt is the keeper whose Shield Bang made it come after them, until
	// tauntUntil (#371 S3): it keeps them as its target till then.
	taunt      *player
	tauntUntil float64
	looked     float64 // when it last looked for a nearer player
	ready      float64 // when its next wind-up may start
	// When its next special may start, and whether it has made another
	// attack since its last one (pickSpecial).
	specialAt float64
	attacked  bool
	tricked   map[*creature.Attack]float64 // when each of its tricks may start again
	barks     float64                      // how long one of a quest's stands and barks first (quest.Foe.Barks)
	barkTo    float64                      // until when, as it is
	turn      float64                      // the way it circles: 1 or -1

	// The attack under way, if one is.
	attack *creature.Attack
	start  float64     // when its wind-up started
	from   [3]float64  // where the creature stood then
	way    [2]float64  // the way it travels, across the ground: a unit
	toArea float64     // from its middle to the middle of the ground, for a leap, or to its target, for an attack that stops short
	area   combat.Area // the ground, fixed at the start
	in     []*player   // who was in the ground at the start
	landed bool
	closed bool
	carves int // how many of the attack's carves are done (see carveTimes)
	// more are the other shapes of an attack of several at once (#325):
	// a keeper in any of them is hit.
	more []combat.Area
	// shift is how much later than its attack's own times this one hits,
	// opens and recovers: a lob's flight, or the boss's own wind-up
	// (#325). harm is its hit's harm before the creature's power; 0 is
	// the attack's.
	shift float64
	harm  int

	// A dungeon enemy's numbers (#325), from the dungeon's file: 0 is its
	// manner's speed, its attack's range and its attack's cooldown.
	speed, reach, wait float64
	// land is the world its attack's shapes lie in (#506).
	land *world.World
	// rooted never moves: the end boss, which a blow cannot push either.
	rooted bool
	// mood is what one with antics is up to; nil until it is up to something.
	mood   *mood
	course course // a boss's moves (combos.go)
	// boss is the end boss's fight; nil for any other creature.
	boss *bossFight
}

// hitAt, openAt and readyAt are when the attack under way hits, when it
// stops being open, and when its recovery ends, in server seconds.
func (b *brain) hitAt() float64 { return b.start + b.attack.WindUp + b.shift }
func (b *brain) openAt(t *thing) float64 {
	if rest := t.rest(); rest > 0 {
		return b.hitAt() + rest
	}
	end := b.start + b.attack.OpenEnd + b.shift
	if from := b.course.openedFrom; from >= end {
		// A combo that ended late: as long as that blow opens it, and never
		// past its recovery. The Slime-Lob is over before a next blow is due.
		return min(b.start+b.attack.RecoverEnd+b.shift, from+b.attack.OpenEnd-b.attack.WindUp)
	}
	return end
}
func (b *brain) recoverAt(t *thing) float64 {
	if t.rest() > 0 {
		return b.openAt(t)
	}
	return b.start + b.attack.RecoverEnd + b.shift
}

// cooldown is how long a creature waits after an attack's recovery, before
// its next attack of any kind.
func (t *thing) cooldown(a *creature.Attack) float64 {
	if t.brain.wait > 0 {
		return t.brain.wait
	}
	if m := manners[t.kind]; a == m.special || m.trick(a) {
		a = m.attack
	}
	return a.Cooldown
}

// inside says whether a body is in any of the shapes of the attack under
// way.
func (b *brain) inside(pos [3]float64, girth float64) bool {
	if footing.Inside(b.land, b.area, pos, girth) {
		return true
	}
	for _, a := range b.more {
		if footing.Inside(b.land, a, pos, girth) {
			return true
		}
	}
	return false
}

// winding says whether a creature's attack is under way and has not hit.
func (b *brain) winding() bool { return b != nil && b.attack != nil && !b.landed }

// shelled says whether a blow that lands at a moment bounces off the
// creature's shell: from the start of a shelled attack's wind-up to its hit.
func (b *brain) shelled(at float64) bool {
	return b != nil && b.attack != nil && b.attack.Shell && at >= b.start && at <= b.hitAt()
}

// up says whether a player is in the run and not down.
func (r *run) up(p *player) bool { return r.has(p) && !p.down }

func flat(a, b [3]float64) float64 { return math.Hypot(a[0]-b[0], a[2]-b[2]) }

// look picks a creature's target. It keeps the one it has unless another
// player who is up is at least switchGap nearer, and it looks at most every
// recheck seconds, but at once when it has no target who is up.
func (s *Server) look(t *thing) {
	b, r := t.brain, t.run
	canSee := func(p *player) bool { return s.sees(r, p) && sameFloor(t, p) && t.minds(p) }
	w := b.wits
	if p := s.taunted(t); p != nil && canSee(p) {
		if w != nil && !w.up {
			s.rouse(t, p, true)
		}
		b.target = p // Shield Bang (#371 S3)
		return
	}
	if w == nil && t.waiting(r, canSee) {
		return
	}
	if w != nil && !w.up {
		b.target = nil
		return
	}
	if b.target != nil && canSee(b.target) && s.now < b.looked+recheck {
		return
	}
	// How far a keeper seems: in a dungeon run, farther for each other
	// creature already after them, so a party's foes spread over it
	// (#326). Sparring's creatures go for the nearest.
	far := func(p *player) float64 {
		d := flat(p.pos, t.pos)
		if r.delve != nil || r.kw != nil || r.quest != nil {
			for _, o := range r.foes {
				if o != t && o.brain != nil && o.brain.target == p {
					d += crowd
				}
			}
		}
		return d
	}
	var best *player
	for _, p := range r.players {
		if !canSee(p) {
			continue
		}
		if w != nil && p != b.target && !s.spies(t, p, w.tune.Ledge) {
			continue // another keeper takes its eye only if it sees them
		}
		if best == nil || far(p) < far(best) {
			best = p
		}
	}
	b.looked = s.now
	switch {
	case best == nil:
		b.target = nil
	case b.target == nil || !canSee(b.target):
		b.target = best
	case best != b.target && far(best) <= far(b.target)-switchGap:
		b.target = best
	}
}

// think moves the creatures of every run on to now: the sparring run's
// in a fight, and each dungeon run's (#324).
func (s *Server) think() {
	if r := s.spar; r != nil && r.phase == proto.SparFight {
		s.thinkRun(r)
	}
	for _, r := range s.dungeons {
		if r.phase == proto.DungeonFight {
			s.thinkRun(r)
		}
	}
	for _, kw := range s.wardsOnLand() {
		if kw.run != nil {
			s.thinkRun(kw.run) // the Keep's awake wards (#443), and the bog (#567)
		}
	}
	for _, r := range s.questFights {
		s.thinkRun(r) // the quests' creatures (#462)
	}
}

// thinkRun moves the creatures of one run on to now.
func (s *Server) thinkRun(r *run) {
	for _, t := range r.foes {
		// A hit may make a dungeon party fall and remove every foe while
		// this loop is walking its old slice. Nothing vanished may then
		// take another turn.
		if r.delve != nil && r.phase != proto.DungeonFight {
			return
		}
		if t.brain == nil || !t.active(s.now) {
			continue
		}
		b := t.brain
		if b.at < t.since+sparCue {
			b.at = t.since + sparCue
		}
		if s.goesHome(t) { // #670
			b.at = s.now
			continue
		}
		if s.muddled(t) { // in the air, asleep or wandering (#480)
			b.at = s.now
			continue
		}
		if s.waits(r) { // for the talk to be over (#501)
			s.waitOn(t)
			b.at = s.now
			continue
		}
		if b.attack != nil {
			s.follow(t)
		}
		switch {
		case b.boss != nil:
			s.bossThink(t)
		case b.attack == nil:
			s.roam(t)
		}
		b.at = s.now
	}
}

// follow moves an attack under way on to now: the travel, the hit, the end
// of the open time and the end of the recovery, each at its planned time.
func (s *Server) follow(t *thing) {
	b := t.brain
	a := b.attack
	if !t.rooted() {
		f := a.Forward(a.Clock(s.now-b.start, b.shift), b.toArea)
		to := [3]float64{b.from[0] + b.way[0]*f, b.from[1], b.from[2] + b.way[1]*f}
		if a.Leap && a == manners[t.kind].special {
			// A tick can cross a whole stair. Walk the same steps as canLeap.
			at, _ := s.leapTo(t, to)
			s.placeMoved(t, at, t.yaw)
		} else {
			s.moveTo(t, to, t.yaw)
		}
	}
	if a.Throw > 0 && s.sentBack(t) {
		return
	}
	if !b.landed && s.now >= b.hitAt() {
		s.landAttack(t, b.hitAt())
	}
	if b.landed && t.in == proto.Grounds {
		// A furrow that grows carves in steps; each is done at its time.
		times := s.carveTimes(a)
		for b.carves < len(times) && s.now >= b.start+times[b.carves] {
			b.carves++
			s.carveAttack(t, b.carves, len(times), b.start+times[b.carves-1])
		}
	}
	if s.chains(t) || !b.last() {
		return // a combo goes on (#635)
	}
	if b.landed && !b.closed && s.now >= b.openAt(t) {
		b.closed = true
		s.tellThing(t, proto.Closed{ID: t.id, At: b.openAt(t)})
	}
	if s.now >= b.recoverAt(t) {
		b.ready = b.recoverAt(t)
		if b.course.move == nil {
			b.ready += t.cooldown(a)
		}
		b.attack, b.in, b.more, b.course.move = nil, nil, nil, nil
	}
}

// landAttack is the hit of an attack. A player is hit if they are in the ground
// at their last two Moved reports: out of it at either counts as out, which
// is fair to a game whose last report is late. A player who was in it when
// the wind-up started and is out of it now, or in the untouchable middle of
// a dodge roll (#635), dodged it cleanly.
func (s *Server) landAttack(t *thing, at float64) {
	b := t.brain
	b.landed = true
	s.tellThing(t, proto.Landed{ID: t.id, At: at})
	if b.attack.Speed > 0 {
		s.fires(t, at)
		s.tellThing(t, proto.Opened{ID: t.id, At: at, Until: b.openAt(t)})
		return
	}
	hit, turned, rolled := false, false, false
	bat := s.batted(t, at)
	if bat != nil {
		s.batBack(t, bat, at)
	}
	for _, p := range t.run.players {
		if !t.run.up(p) || walled(p, t) || !sameFloor(t, p) || bat != nil && flat(p.pos, t.pos) >= flat(bat.pos, t.pos) {
			continue
		}
		in := b.inside(p.pos, physics.HalfWidth) && b.inside(p.prev, physics.HalfWidth)
		rolled = rolled || in && p.untouchable(at)
		if in && !p.untouchable(at) {
			// A keeper can step home during the wind-up and still be in the attack.
			if d := t.den(); d != nil && d.pocket.home != nil && d.pocket.home(p.pos) {
				continue
			}
			harm := b.attack.Harm
			if b.harm > 0 {
				harm = b.harm
			}
			if !s.covered(t, p) { // behind a Little Wall (#480)
				if p.parries(t, at) {
					turned = true
					s.parried(p, t, at)
					continue
				}
				was := p.health
				if s.harm(p, t, t.hits(harm), at) {
					hit = true
				}
				if p.health < was {
					s.giveSlow(p, b.attack, at)
				}
			}
			continue
		}
		for _, q := range b.in {
			if q == p {
				p.dodges++
				s.diaryDodge(p, t)             // #622
				s.lanternAdds(p, lanternDodge) // #485
				s.tellThing(t, proto.Dodged{Who: p.number, ID: t.id, Count: p.dodges, At: at})
				s.echoDodged(p, t, at) // #486
				s.questDodged(p, t)
			}
		}
	}
	if m := manners[t.kind].antics; m != nil && hit {
		b.moodOf(m).gloats = true
	}
	s.diaryAttack(t, hit) // Count once, after hits and dodges can open the fight.
	// The hit above may have downed the last keeper. Falling removes the
	// foes immediately, so this vanished attack must not open afterward.
	if t.run.delve != nil && t.run.phase != proto.DungeonFight {
		return
	}
	if b.last() {
		s.tellThing(t, proto.Opened{ID: t.id, At: at, Until: b.openAt(t)})
	}
	// Good timing, once for each blow however many keepers had it (#635).
	switch {
	case turned:
		s.turned(t, at)
	case rolled:
		s.wear(t, s.knocks().Poise.Roll, at)
	}
}

// roam moves a creature with no attack under way, and starts one when its
// target is in range and its cooldown is over. After every player was down
// at once it waits where it is.
func (s *Server) roam(t *thing) {
	b := t.brain
	if s.now < t.run.calm {
		return
	}
	s.look(t)
	if s.stares(t) {
		return
	}
	p := b.target
	m := manners[t.kind]
	if m.antics != nil && s.antic(t, m.antics, p) {
		return
	}
	if b.wits != nil && b.wits.up && (p == nil || p == b.wits.lost) {
		s.hunts(t)
		return
	}
	if p == nil && t.den() != nil {
		s.stroll(t) // a pocket's creature goes home (#567)
		return
	}
	if p == nil || !sameFloor(t, p) || t.den() != nil && s.now < t.den().pocket.hush {
		return
	}
	if s.onlyBarks(t, p) { // quest_turns.go
		return
	}
	d := flat(p.pos, t.pos)
	if boss := movesOf[t.kind]; boss != nil {
		if s.roars(t) || s.now >= b.ready && s.begins(t, boss.Moves(b.course.half), p, d) {
			return
		}
	} else if s.now >= b.ready {
		for _, a := range []*creature.Attack{b.pickSpecial(m, d, s.now), b.pickTrick(m, d, s.now), b.pick(m, d)} {
			if a != nil && !((a.Lob > 0 || a.Throw > 0) && s.hushed(t)) && !(a == m.special && a.Leap && !s.canLeap(t, p.pos)) {
				s.windUp(t, a, p)
				return
			}
		}
	}
	dt := s.now - b.at
	if !(dt > 0) {
		return
	}
	// The way to go: towards the target, or for a circler waiting on its
	// attack, round it at houndNear to houndFar.
	var wx, wz float64
	if d > 0 {
		wx, wz = (p.pos[0]-t.pos[0])/d, (p.pos[2]-t.pos[2])/d
	}
	speed := s.pace(t)
	step := speed * dt
	switch {
	case m.flee > 0 && s.now < b.ready:
		wx, wz, step = s.slither(t, p, wx, wz, min(step, m.flee-d))
	case m.circle && s.now < b.ready && d < houndNear:
		wx, wz = -wx, -wz
		step = min(step, houndNear-d)
	case m.circle && s.now < b.ready && d <= houndFar:
		wx, wz = -wz*b.turn, wx*b.turn
	case m.circle && s.now < b.ready:
		step = min(step, d-houndFar)
	default:
		if m.antics != nil {
			if x, z, far, ok := s.hides(t, m.antics, p); ok {
				wx, wz, step = x, z, min(step, far)
				break
			}
		}
		stop := cmp.Or(m.stand, closeIn)
		if a := m.special; a != nil && m.antics == nil && a.Around && b.attacked && b.ready >= b.specialAt {
			stop = min(stop, a.Range-burstNear) // its burst comes next, and is round it (#570)
		}
		step = min(step, max(0, d-stop))
	}
	step = max(step, 0) // a creature that stays still still makes room
	s.stride(t, wx, wz, step, speed*dt)
}

// slither gives the way a hit-and-run creature goes while its attack waits,
// and how far of a step (#570): the way that takes it farthest from its
// target, of those its ground lets it go. At a wall or the end of its leash
// that is along it. In a corner, or as far away as it goes, it stays and
// faces its target (fx, fz), until it may strike again.
func (s *Server) slither(t *thing, p *player, fx, fz, step float64) (wx, wz, most float64) {
	if !(step > 0) {
		return fx, fz, 0
	}
	d, best := flat(p.pos, t.pos), slitherGain
	side := float64(1 - 2*int(t.id%2)) // of two ways as good, each creature takes its own
	to := func(wx, wz, far float64) [3]float64 {
		return s.barred(t, s.keep(t, [3]float64{t.pos[0] + wx*far, t.pos[1], t.pos[2] + wz*far}))
	}
	for i := range 12 {
		// Straight away first, then 30 degrees to each side, and so on.
		sin, cos := math.Sincos(side * float64((i+1)/2*(1-i%2*2)) * math.Pi / 6)
		x, z := -fx*cos+fz*sin, -fz*cos-fx*sin
		if flat(to(x, z, slitherStep), t.pos) < slitherStep/2 {
			continue // something is in the way at once
		}
		if gain := flat(to(x, z, slitherLook), p.pos) - d; gain > best+1e-6 {
			wx, wz, best = x, z, gain
		}
	}
	if wx == 0 && wz == 0 {
		return fx, fz, 0
	}
	return wx, wz, step
}

// stride walks a creature a step the way of (wx, wz), making room for the
// bodies near it, and turns it that way. most is how far it can go now.
func (s *Server) stride(t *thing, wx, wz, step, most float64) {
	to := s.room(t, [3]float64{t.pos[0] + wx*step, t.pos[1], t.pos[2] + wz*step})
	// Making room never takes a creature faster than it moves: what it
	// cannot do in this tick it does in the next.
	if d := flat(to, t.pos); d > most {
		k := most / d
		to = [3]float64{t.pos[0] + (to[0]-t.pos[0])*k, t.pos[1], t.pos[2] + (to[2]-t.pos[2])*k}
	}
	s.moveTo(t, to, math.Atan2(wz, wx))
}

// pace gives how fast a creature walks now, in blocks a second.
func (s *Server) pace(t *thing) float64 {
	return t.walks() * s.slowAt(t) * s.nightPace(t) // what holds it
}

// walks gives how fast a creature walks with nothing to slow it.
func (t *thing) walks() float64 {
	if t.brain.speed > 0 {
		return t.brain.speed
	}
	return manners[t.kind].speed
}

// room gives where a creature that wants to go to a place may stand: apart
// from the other creatures, out of the players, and on the sand. If the sand's
// edge stops a circler, it turns the other way round.
func (s *Server) room(t *thing, to [3]float64) [3]float64 {
	push := func(c [3]float64, gap float64) {
		d := flat(to, c)
		if d >= gap {
			return
		}
		if d < 1e-9 {
			// Right on it: step aside along +X, the same way each time.
			to[0] = c[0] + gap
			return
		}
		to[0] = c[0] + (to[0]-c[0])/d*gap
		to[2] = c[2] + (to[2]-c[2])/d*gap
	}
	// On the sand first, so that making room is not undone by it: room
	// made along the edge stays room.
	if kept := s.keep(t, to); kept != to {
		to = kept
		t.brain.turn = -t.brain.turn
	}
	near := t.run.foes
	if t.den() != nil {
		near = s.things // on the open land every body counts (#567)
	}
	for _, o := range near {
		switch {
		case o == t || o.in != t.in || o.hidden:
		case t.den() == nil:
			push(o.pos, roomBetween(t, o))
		case math.Abs(o.pos[1]-t.pos[1]) < 3:
			push(o.pos, max(roomBetween(t, o), t.girth+o.girth))
		}
	}
	for _, p := range s.players {
		// Players who enter the grounds during a run only watch it, but they
		// still have bodies for creatures to make room around.
		if p.here && p.in == t.in {
			push(p.pos, t.girth+physics.HalfWidth)
		}
	}
	return s.keep(t, to)
}

// roomBetween is how far apart two creatures keep their middles.
func roomBetween(t, o *thing) float64 {
	if manners[t.kind].big || manners[o.kind].big {
		return max(apart, t.girth+o.girth)
	}
	return apart
}

// keep puts a creature's place where its run keeps it: on the sand, or
// inside its dungeon room's walls.
func (s *Server) keep(t *thing, to [3]float64) [3]float64 {
	if r := t.run; r != nil && r.delve != nil {
		return r.delve.lay.Rooms[r.delve.room].Keep(to, t.girth+roomGap)
	}
	if r := t.run; r != nil && r.kw != nil {
		at := s.wardKeep(t, to) // a ward of the Keep (#443)
		// A pocket allows a two-block drop but only a one-block climb.
		// Keep a fleeing snake on ground it can climb back from.
		if t.den() != nil && manners[t.kind].flee > 0 && s.now < t.brain.ready && at[1] < t.pos[1]-1 {
			return t.pos
		}
		return at
	}
	if r := t.run; r != nil && r.quest != nil {
		return s.questKeep(t, to) // #462
	}
	return keep(to)
}

// keep puts a place on the sand, within sparKeep of the middle.
func keep(to [3]float64) [3]float64 {
	if d := math.Hypot(to[0]-proto.SparX, to[2]-proto.SparZ); d > sparKeep {
		to[0] = proto.SparX + (to[0]-proto.SparX)/d*sparKeep
		to[2] = proto.SparZ + (to[2]-proto.SparZ)/d*sparKeep
	}
	return to
}

// moveTo puts a creature somewhere, on the sand, and tells the grounds if
// that is a change.
func (s *Server) moveTo(t *thing, to [3]float64, yaw float64) {
	to = s.barred(t, s.keep(t, to)) // a raised wall stops it (#480)
	s.placeMoved(t, to, yaw)
}

// placeMoved reports only the final position, even after several steps.
func (s *Server) placeMoved(t *thing, to [3]float64, yaw float64) {
	if to == t.pos && yaw == t.yaw {
		return
	}
	t.pos, t.yaw = to, yaw
	s.tellThing(t, proto.ThingMoved{ID: t.id, Pos: t.pos, Yaw: t.yaw})
}

// canLeap says whether a creature gets all the way to a place across the
// ground, with no wall, plot or edge in between (#578). A special that is a
// leap waits for that: a game draws the whole leap, through what would stop
// it here.
func (s *Server) canLeap(t *thing, to [3]float64) bool {
	_, ok := s.leapTo(t, to)
	return ok
}

func (s *Server) leapTo(t *thing, to [3]float64) ([3]float64, bool) {
	o := *t // it goes there in thought only
	n := int(math.Ceil(flat(t.pos, to) / solidStep))
	for i := 1; i <= n; i++ {
		f := float64(i) / float64(n)
		at := [3]float64{t.pos[0] + (to[0]-t.pos[0])*f, o.pos[1], t.pos[2] + (to[2]-t.pos[2])*f}
		if o.pos = s.barred(&o, s.keep(&o, at)); flat(o.pos, at) > 1e-9 {
			return o.pos, false
		}
	}
	return o.pos, true
}

// pick gives the attack a creature starts on a target this far away, or
// nil when it is out of reach: its own, or for a target past that its far
// one (the Old Rootmother's Root Slam). A dungeon enemy's reach is its
// file's, for its far attack; its near one keeps its own range.
func (b *brain) pick(m manner, d float64) *creature.Attack {
	near, far := m.attack.Range, 0.0
	if m.far != nil {
		far = m.far.Range
		if b.reach > 0 {
			far = b.reach
		}
	} else if b.reach > 0 {
		near = b.reach
	}
	switch {
	case d <= near:
		return m.attack
	case m.far != nil && d <= far:
		return m.far
	}
	return nil
}

// pickSpecial gives the creature's special if it starts it on a target this
// far away, or nil. It does whenever its next attack may start, the special's
// own cooldown is over, the target is within the special's range, and it has
// made another attack since its last special: so it never opens a fight with
// a special and never makes two in a row. Nothing here is random. Design
// confirmed the rule (#567).
func (b *brain) pickSpecial(m manner, d, now float64) *creature.Attack {
	if m.special == nil || !b.attacked || now < b.specialAt || d > m.special.Range {
		return nil
	}
	return m.special
}

// foeTrick is an attack a creature makes now and then, on a target at least
// so far off.
type foeTrick struct {
	attack *creature.Attack
	least  float64
}

// trickGap is how long after one trick's recovery another may start.
const trickGap = 5.0

func (m manner) trick(a *creature.Attack) bool {
	return slices.ContainsFunc(m.tricks, func(t foeTrick) bool { return t.attack == a })
}

// pickTrick gives the trick a creature starts on a target this far away, or
// nil: the first of them that may start. As a special, it never opens a
// fight, and its ordinary attack comes between two.
func (b *brain) pickTrick(m manner, d, now float64) *creature.Attack {
	if !b.attacked {
		return nil
	}
	for _, t := range m.tricks {
		if d >= t.least && d <= t.attack.Range && now >= b.tricked[t.attack] {
			return t.attack
		}
	}
	return nil
}

// tricks notes that it starts a trick.
func (b *brain) tricks(m manner, a *creature.Attack, now float64) {
	if b.tricked == nil {
		b.tricked = make(map[*creature.Attack]float64)
	}
	b.attacked = false
	for _, t := range m.tricks {
		b.tricked[t.attack] = max(b.tricked[t.attack], now+a.RecoverEnd+trickGap)
	}
	b.tricked[a] = now + a.RecoverEnd + a.Cooldown
}

// windUp starts an attack on a target: the ground is where the target
// stands now, and it never moves. A lob hits when its seed lands, its
// flight after the throw; the Drowned Gardener's splash is three circles
// in a row across the way it throws.
func (s *Server) windUp(t *thing, a *creature.Attack, p *player) {
	area, facing := a.Area(t.pos, p.pos)
	areas := []combat.Area{area}
	if a == creature.Splash {
		areas = splashes(area, facing, 0, -1, 1)
	}
	if m := manners[t.kind].antics; m != nil {
		k := t.brain.moodOf(m)
		if !manners[t.kind].trick(a) { // those are not out of his satchel
			k.acorns--
		}
		k.stands = false
	}
	shift := 0.0
	if a.Lob > 0 {
		shift = a.Flight(flat(area.At, t.pos))
	}
	shift += t.heroicShift(a) // #635
	// Noted as it starts, so a special that is broken off is used up too.
	if b := t.brain; a == manners[t.kind].special {
		b.attacked, b.specialAt = false, s.now+a.RecoverEnd+shift+a.Cooldown
	} else if m := manners[t.kind]; m.trick(a) {
		b.tricks(m, a, s.now)
	} else {
		b.attacked = true
	}
	s.startAttack(t, a, facing, areas, shift, 0)
}

// startAttack starts an attack's wind-up with its ground fixed now: one
// shape or several, hitting shift seconds later than the attack's own
// times, with harm (0 for the attack's). Each shape is told as a WindUp
// with the same Start.
func (s *Server) startAttack(t *thing, a *creature.Attack, facing float64, areas []combat.Area, shift float64, harm int) {
	b := t.brain
	s.settle(t, areas) // #506
	b.land = s.blocksOf(t.in)
	b.attack, b.start, b.from, b.area, b.more = a, s.now, t.pos, areas[0], areas[1:]
	b.shift, b.harm = shift, harm
	b.course.openedFrom = 0
	b.landed, b.closed, b.carves, b.in = false, false, 0, nil
	b.way = [2]float64{math.Cos(facing), math.Sin(facing)}
	b.toArea = flat(areas[0].At, t.pos)
	if a.Short > 0 {
		b.toArea = areas[0].Radius // its target's distance: see Attack.Area
	}
	for _, o := range t.run.players {
		if t.run.up(o) && b.inside(o.pos, physics.HalfWidth) {
			b.in = append(b.in, o)
		}
	}
	t.yaw = facing
	s.telegraphed(t, areas[0], b.hitAt())
	for _, area := range areas {
		s.tellThing(t, t.windUpEvent(area))
	}
}

func (t *thing) windUpEvent(area combat.Area) proto.WindUp {
	b := t.brain
	a := b.attack
	return proto.WindUp{
		ID: t.id, Attack: a.ID, Form: area.Form, At: area.At, Facing: area.Facing,
		Radius: area.Radius, Length: area.Length, Width: area.Width,
		Start: b.start, WindUp: a.WindUp + b.shift, Arc: area.Arc, Inner: area.Inner, Lob: a.Lob,
	}
}

// emberCount gives the embers for a run's clean dodges: 1 for finishing,
// 2 and 3 at more dodges. A run with the bonus wave asks for more.
func emberCount(dodges, waves int) int {
	two, three := 4, 8
	if waves > 3 {
		two, three = 5, 10
	}
	switch {
	case dodges >= three:
		return 3
	case dodges >= two:
		return 2
	}
	return 1
}
