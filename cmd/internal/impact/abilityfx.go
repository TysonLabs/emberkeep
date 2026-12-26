package impact

import (
	"hash/fnv"
	"math"
	"slices"
	"sort"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The ability effects as they run (#353): each arrow, bolt, wave or
// circle the game shows is a run of its ability's emitters from
// abilities.json. The game tells where each is every frame (Track), when
// a projectile hits (Strike) and, by no longer telling of it, that it is
// over (Sweep). A run's motes are scattered from its ability and its
// number alone, so every game that is told of the same thing shows it
// the same way. This file needs no window: what it makes is drawn in
// abilityfx_draw.go.

// AbilityKey names one run: its ability and the server's number of the
// shot or the circle (or any number the game gives a thing of its own).
type AbilityKey struct {
	Ability string
	ID      int
}

// Anchor is where a run is now.
type Anchor struct {
	// At is the projectile's head, or the middle of the circle on the
	// ground.
	At [3]float64
	// Dir is the way the projectile flies, or the way the circle's cone
	// faces. It need not be of length 1.
	Dir [3]float64
	// Radius is the circle's radius, in blocks: the ability's own.
	Radius float64
	// Width is how wide the projectile is, in blocks: a Hearth-Mend's
	// crescent spreads across it (#355).
	Width float64
	// Tip and Hand are the weapon's tip and the hand, when Sockets says
	// the game knows them.
	Tip, Hand [3]float64
	Sockets   bool
	// Age and Life are how long the thing has been, and how long it lasts
	// in all, in seconds, when the game knows: a circle on the ground. A
	// decal's curves run over its Life; with no Life they rest at their
	// middle.
	Age, Life float64
	// Level is the level of the weapon that made it, for its growth
	// (beats.json); 0 when it is not known. Friend says another keeper
	// made it: it shows fainter.
	Level  int
	Friend bool
	// Timed says the run is a blow with a clock (#479): told of from the
	// blow's start, Since seconds after it, hitting HitAt seconds after
	// it. Its emitters then follow its beats: each once-emitter fires as
	// its beat starts and each loop lasts its beat. A blow that ends
	// before its hit lands nothing. An untimed run (a shot, a circle on
	// the ground) follows its own moments: when it starts, hits and ends.
	Timed        bool
	Since, HitAt float64
}

// beat gives the beat a timed run is in, as its place in BeatNames.
func (a Anchor) beat() int { return slices.Index(BeatNames, BeatAt(a.Since, a.HitAt)) }

// abilityRun is one run of an ability.
type abilityRun struct {
	key      AbilityKey
	now, was Anchor // where it is, and where it was at the last pass
	moved    bool   // was is known: the run has passed once
	r        rng
	owed     []float64 // each loop's motes owed, a part of one
	hit      bool      // a projectile that hit: its loops stop
	tracked  bool      // told of since the last Sweep
	beat     int       // a timed run's beat, as its place in BeatNames
	burst    bool      // a creature's effect at a bone (bonefx.go): in the air, and an enemy's
	clear    float64   // how far a burst is drawn towards the eye, in blocks
}

// ribbonKey names one ribbon: its run and its emitter.
type ribbonKey struct {
	run AbilityKey
	em  int
}

// ribbon is the band one emitter of a run lays behind a projectile or a
// socket: its points, the oldest first. It outlives its run until its
// last point fades.
type ribbon struct {
	em     *abilityEmitter
	points []ribbonPoint
	grown  float64 // its size's share, by the weapon's level
	friend bool
}

// ribbonPoint is a place a ribbon passed, how long ago, and how long it
// lasts.
type ribbonPoint struct {
	pos       [3]float64
	age, life float64
}

// mote is one thing an ability's emitter made.
type mote struct {
	em        *abilityEmitter // shared; never changed
	pos, vel  [3]float64
	age, life float64
	phase     float64 // where its flicker and sway start
	turn      float64 // a glyph's or a sparkle's turn, in radians
	spin      float64 // radians a second
	key       AbilityKey
	seed      uint32  // scatters what fires after it ends
	size      float64 // its size's share, by the weapon's level
	alpha     float64 // its opacity's share: a friend's, or a calm flash
	halo      float64 // its halo's share; 0 for none
	level     int
	friend    bool
	burst     bool // its run was a burst: nothing of it lies on the ground
	clear     float64
}

// abilitySeed gives the seed of a run: the same for the same ability and
// number in every game.
func abilitySeed(k AbilityKey) uint32 {
	h := fnv.New32a()
	h.Write([]byte(k.Ability))
	return HitSeed(int64(h.Sum32()), int64(k.ID))
}

// Track tells where a run is now. A run not known yet starts: its
// cast_start emitters fire at once.
func (e *Effects) Track(k AbilityKey, a Anchor) {
	if e.runs == nil {
		e.runs = map[AbilityKey]*abilityRun{}
	}
	run := e.runs[k]
	if run == nil {
		run = &abilityRun{key: k, now: a, was: a, r: rng{s: abilitySeed(k)}}
		e.runs[k] = run
		if a.Timed {
			run.beat = -1
			if a.beat() >= slices.Index(BeatNames, BeatHit) {
				run.beat = slices.Index(BeatNames, BeatRelease) // told of late: its wind-up is over
			}
		} else {
			e.fireOnce(run, whenCastStart, a.At)
		}
	}
	run.now, run.tracked = a, true
	if a.Timed {
		for to := a.beat(); run.beat < to; {
			run.beat++
			e.fireBeat(run, BeatNames[run.beat])
		}
	}
}

// fireBeat starts a beat of a timed run: its once-emitters fire, and at
// the hit the ground and the weapon's shape answer.
func (e *Effects) fireBeat(run *abilityRun, beat string) {
	for _, em := range abilityUses[run.key.Ability] {
		if em.beat == beat && (em.when == whenCastStart || em.when == whenCastEnd) {
			e.fire(run, em, run.now.At)
		}
	}
	if beat == BeatHit {
		e.lands(run, run.now.At)
	}
}

// lands shows what every hit shows where it lands, whatever its ability:
// the cubes of the ground, and the weapon's own shape of light.
func (e *Effects) lands(run *abilityRun, at [3]float64) {
	a := tunedAbilities.Abilities[run.key.Ability]
	seed := abilitySeed(run.key)
	e.groundCubes(a.Ground, run.now, at, seed)
	e.weaponShapes(a.Weapon, seed, run.now, at)
}

// weaponShapes shows a weapon's own shape of light at a hit: more of it as
// the weapon grows (beats.json, weapons). A friend's shows none: it is
// the star of the hit.
func (e *Effects) weaponShapes(weapon string, seed uint32, a Anchor, at [3]float64) {
	if len(weaponUses[weapon]) == 0 || (a.Friend && !tunedBeats.Friend.Flash) {
		return
	}
	a.At = at
	run := &abilityRun{key: AbilityKey{Ability: weapon}, now: a, was: a, r: rng{s: seed ^ 0x51ed270b}}
	for _, em := range weaponUses[weapon] {
		if a.Radius <= shapesRound || em.kind == kindPool {
			e.fire(run, em, at)
			continue
		}
		// Round a wide circle's edge, evenly: they show how far it
		// reaches, and never cover the body in its middle.
		one, turn := *em, run.r.next()*2*math.Pi
		one.count = 1
		for k := range em.count {
			s, c := math.Sincos(turn + 2*math.Pi*float64(k)/float64(em.count))
			e.fire(run, &one, [3]float64{at[0] + c*a.Radius, at[1], at[2] + s*a.Radius})
		}
	}
}

// shapesRound is the radius over which a circle has its weapon's shapes at
// its edge, in blocks.
const shapesRound = 1.5

// Strike tells that a run's projectile hit at a place: its hit emitters
// fire there once, and its loops stop. A run not known, or that already
// hit, does nothing.
func (e *Effects) Strike(k AbilityKey, at [3]float64) {
	run := e.runs[k]
	if run == nil || run.hit {
		return
	}
	run.hit = true
	e.fireOnce(run, whenHit, at)
}

// Sweep ends every run not told of (Track) since the last Sweep: its
// cast_end emitters fire where it was last. Call it once a frame, after
// telling of every run that goes on. Motes already made live out their
// lives.
func (e *Effects) Sweep() {
	for _, k := range e.runKeys() {
		run := e.runs[k]
		if !run.tracked {
			switch {
			case !run.now.Timed:
				e.fireOnce(run, whenCastEnd, run.now.At)
			case BeatNames[run.beat] == BeatHit:
				e.fireBeat(run, BeatLeave)
			}
			delete(e.runs, k)
			continue
		}
		run.tracked = false
	}
}

// AbilityMotes gives how many motes and ribbon points the ability
// effects have, and the cap of the effects quality in use (with Reduced
// motion or not): the effect counts overlay shows them.
func (e *Effects) AbilityMotes() (n, most int) {
	return len(e.motes) + e.ribbonPoints, AbilityCapsOf(quality, reducedMotion).Motes
}

// Runs gives how many runs there are.
func (e *Effects) Runs() int { return len(e.runs) }

// runKeys gives the runs' keys in a fixed order, so the caps keep the
// same motes whatever order a map gives.
func (e *Effects) runKeys() []AbilityKey {
	keys := make([]AbilityKey, 0, len(e.runs))
	for k := range e.runs {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		if keys[i].Ability != keys[j].Ability {
			return keys[i].Ability < keys[j].Ability
		}
		return keys[i].ID < keys[j].ID
	})
	return keys
}

// fireOnce makes the motes of a run's emitters of one moment, at a
// place.
func (e *Effects) fireOnce(run *abilityRun, when string, at [3]float64) {
	for _, em := range abilityUses[run.key.Ability] {
		if em.when == when {
			e.fire(run, em, at)
		}
	}
	if when == abilityHits[run.key.Ability] {
		e.lands(run, at)
	}
}

// fire makes the motes of one once-emitter of a run, at a place: none
// below the level it shows from, nor a flash past the cap or a friend's.
func (e *Effects) fire(run *abilityRun, em *abilityEmitter, at [3]float64) {
	a := run.now
	if a.Level < em.fromLevel {
		return
	}
	caps := AbilityCapsOf(quality, reducedMotion)
	n := int(math.Round(float64(em.count) * caps.RateShare * countShare(a)))
	if em.flash {
		// One picture, at every quality and level, or none.
		if (a.Friend && !tunedBeats.Friend.Flash) || caps.RateShare <= 0 || !e.MayFlash(run.burst || abilitySides[run.key.Ability] == EnemySide) {
			return
		}
		n = em.count
	} else if em.fromLevel > 0 && caps.RateShare > 0 && !a.Friend {
		n = em.count // its level is its growth: its own number, no more
	} else if em.count == 1 && caps.RateShare > 0 && !a.Friend {
		n = 1 // the one ring or star of a hit is never lost, and never two
	}
	for range n {
		e.addMote(caps, e.makeMote(run, em, at, at, 1))
	}
}

// countShare gives the share of an emitter's rate and count a run keeps:
// more as the weapon grows, fewer for a friend's.
func countShare(a Anchor) float64 {
	share := GrowthAt(a.Level).CountShare
	if a.Friend {
		share *= tunedBeats.Friend.CountShare
	}
	return share
}

// passAbilities moves every run and mote on by dt seconds: the loops
// make the motes they owe, and the motes over go.
func (e *Effects) passAbilities(dt float64) {
	caps := AbilityCapsOf(quality, reducedMotion)
	// The motes move first, so those made now start where they are made.
	keep := e.motes[:0]
	type ending struct {
		mote  mote
		early float64 // how long ago in this pass it ended
	}
	var ended []ending
	for _, m := range e.motes {
		m.age += dt
		if m.age >= m.life {
			if len(m.em.followers) > 0 {
				early := m.age - m.life
				m.move(dt - early) // to where it ends
				ended = append(ended, ending{mote: m, early: early})
			}
			continue
		}
		m.move(dt)
		keep = append(keep, m)
	}
	clear(e.motes[len(keep):])
	e.motes = keep
	for _, end := range ended {
		e.fireAfter(caps, end.mote, end.early)
	}
	e.passRibbons(dt)
	e.trimAbilities(caps.Motes)
	e.countFriends()
	for _, k := range e.runKeys() {
		run := e.runs[k]
		ems := abilityUses[k.Ability]
		if len(run.owed) != len(ems) {
			run.owed = make([]float64, len(ems)) // a new file's emitters
		}
		for i, em := range ems {
			if em.when != whenLoop || (run.hit && em.attach == "projectile") || run.now.Level < em.fromLevel {
				continue
			}
			if run.now.Timed && BeatNames[run.beat] != em.beat {
				continue
			}
			rate := em.rate * caps.RateShare
			if em.kind != kindRibbon {
				rate *= countShare(run.now) // a ribbon's points are how smooth it is, not how much
			}
			due := rate * dt
			if due <= 0 {
				continue
			}
			owed := run.owed[i]
			total := owed + due
			n := int(total)
			run.owed[i] = total - float64(n)
			if em.kind == kindRibbon {
				e.layRibbon(caps, run, i, em, n, owed, due, dt)
				continue
			}
			for j := range n {
				// Spread along the way it came since the last pass, so a
				// fast bolt leaves an even trail, not clumps.
				along := (1 - owed + float64(j)) / due
				if !run.moved {
					along = 1
				}
				head := lerp3(run.was.At, run.now.At, along)
				m := e.makeMote(run, em, head, head, along)
				// Made part way through the pass: it has lived the rest.
				early := (1 - along) * dt
				m.age = math.Min(early, m.life*0.99)
				m.move(m.age)
				e.addMote(caps, m)
			}
		}
		run.was, run.moved = run.now, true
	}
}

// fireAfter makes the motes of the emitters that fire after a mote ends,
// where it ended, scattered by its own seed, so the same mote gives the
// same in every game.
func (e *Effects) fireAfter(caps AbilityCaps, m mote, early float64) {
	at := Anchor{At: m.pos, Dir: m.vel, Level: m.level, Friend: m.friend}
	run := &abilityRun{key: m.key, now: at, was: at, r: rng{s: m.seed}, burst: m.burst, clear: m.clear}
	for _, f := range m.em.followers {
		if m.burst && onGround(f.kind) {
			continue
		}
		n := int(math.Round(float64(f.count) * caps.RateShare * countShare(at)))
		for range n {
			follower := e.makeMote(run, f, m.pos, m.pos, 1)
			// Its parent ended part way through this pass, so it has already
			// lived and moved for the rest, just like a loop mote made part way
			// through a pass.
			follower.age = math.Min(early, follower.life*0.99)
			follower.move(follower.age)
			e.addMote(caps, follower)
		}
	}
}

// addMote keeps a mote if the cap has room.
func (e *Effects) addMote(caps AbilityCaps, m mote) {
	if !e.room(caps, m.friend) {
		return
	}
	if m.friend {
		e.friendMotes++
	}
	e.motes = append(e.motes, m)
}

// room says whether one more mote or ribbon point may start: under the
// cap, and a friend's under friends' share of it.
func (e *Effects) room(caps AbilityCaps, friend bool) bool {
	if friend && e.friendMotes >= int(float64(caps.Motes)*tunedBeats.Friend.MotesShare) {
		return false
	}
	return len(e.motes)+e.ribbonPoints < caps.Motes
}

// countFriends counts the motes and ribbon points that are friends'.
func (e *Effects) countFriends() {
	e.friendMotes = 0
	for i := range e.motes {
		if e.motes[i].friend {
			e.friendMotes++
		}
	}
	for _, rb := range e.ribbons {
		if rb.friend {
			e.friendMotes += len(rb.points)
		}
	}
}

// passRibbons ages every ribbon's points and lets go of those over, and
// of the ribbons left with none whose run is over.
func (e *Effects) passRibbons(dt float64) {
	e.ribbonPoints = 0
	for k, rb := range e.ribbons {
		keep := rb.points[:0]
		for _, p := range rb.points {
			if p.age += dt; p.age < p.life {
				keep = append(keep, p)
			}
		}
		rb.points = keep
		if len(keep) == 0 && e.runs[k.run] == nil {
			delete(e.ribbons, k)
			continue
		}
		e.ribbonPoints += len(keep)
	}
}

// trimAbilities applies a lowered quality's cap to motes and ribbon
// points already showing. The oldest go first, in a fixed order when
// their ages are equal, so every keeper keeps the same effect.
func (e *Effects) trimAbilities(most int) {
	over := len(e.motes) + e.ribbonPoints - most
	if over <= 0 {
		return
	}
	type shown struct {
		age      float64
		mote     int
		ribbon   ribbonKey
		point    int
		isRibbon bool
	}
	all := make([]shown, 0, len(e.motes)+e.ribbonPoints)
	for i, m := range e.motes {
		all = append(all, shown{age: m.age, mote: i})
	}
	for _, k := range e.ribbonKeys() {
		for i, p := range e.ribbons[k].points {
			all = append(all, shown{age: p.age, ribbon: k, point: i, isRibbon: true})
		}
	}
	sort.SliceStable(all, func(i, j int) bool { return all[i].age > all[j].age })
	dropMote := make([]bool, len(e.motes))
	dropRibbon := map[ribbonKey][]bool{}
	for _, p := range all[:over] {
		if !p.isRibbon {
			dropMote[p.mote] = true
			continue
		}
		if dropRibbon[p.ribbon] == nil {
			dropRibbon[p.ribbon] = make([]bool, len(e.ribbons[p.ribbon].points))
		}
		dropRibbon[p.ribbon][p.point] = true
	}
	kept := e.motes[:0]
	for i, m := range e.motes {
		if !dropMote[i] {
			kept = append(kept, m)
		}
	}
	clear(e.motes[len(kept):])
	e.motes = kept
	for k, drop := range dropRibbon {
		rb := e.ribbons[k]
		points := rb.points[:0]
		for i, p := range rb.points {
			if !drop[i] {
				points = append(points, p)
			}
		}
		clear(rb.points[len(points):])
		rb.points = points
	}
	e.ribbonPoints = most - len(e.motes)
}

// layRibbon lays n points of a run's ribbon along the way its head or
// socket came since the last pass, the newest last, under the cap.
func (e *Effects) layRibbon(caps AbilityCaps, run *abilityRun, i int, em *abilityEmitter, n int, owed, due, dt float64) {
	if e.ribbons == nil {
		e.ribbons = map[ribbonKey]*ribbon{}
	}
	k := ribbonKey{run.key, i}
	rb := e.ribbons[k]
	if rb == nil || rb.em != em {
		rb = &ribbon{em: em} // a new file's emitter starts its ribbon again
		e.ribbons[k] = rb
	}
	rb.grown, rb.friend = GrowthAt(run.now.Level).SizeShare, run.now.Friend
	for j := range n {
		if !e.room(caps, rb.friend) {
			return
		}
		along := (1 - owed + float64(j)) / due // where the carry crosses a whole point
		if !run.moved {
			along = 1
		}
		from, to := run.was.At, run.now.At
		if em.attach == "socket" {
			from, to = run.was.Tip, run.now.Tip
			if em.socket == "hand" {
				from, to = run.was.Hand, run.now.Hand
			}
			if !run.now.Sockets {
				return
			}
			if !run.was.Sockets {
				from = to
			}
		}
		life := run.r.between(em.life[0], em.life[1])
		rb.points = append(rb.points, ribbonPoint{pos: lerp3(from, to, along), age: (1 - along) * dt, life: life})
		e.ribbonPoints++
		if rb.friend {
			e.friendMotes++
		}
	}
}

// Ribbon is what a test or a tool sees of a ribbon now: its points from
// its tail to its head, each with its width, colour and opacity.
type Ribbon struct {
	Points []RibbonPoint
	Glow   float64 // its halo's width, as a share of its own; 0 for none
	Halo   float64 // its halo's opacity, as a share of its own
}

// RibbonPoint is one point of a ribbon.
type RibbonPoint struct {
	Pos    [3]float64
	Width  float64
	Colour [4]uint8
}

// Ribbons gives how every ribbon looks now, in a fixed order.
func (e *Effects) Ribbons() []Ribbon {
	keys := e.ribbonKeys()
	out := make([]Ribbon, 0, len(keys))
	for _, k := range keys {
		rb := e.ribbons[k]
		r := Ribbon{Glow: rb.em.glowSize, Halo: rb.em.glowShare}
		grown, share := rb.grown, 1.0
		if rb.friend {
			share = tunedBeats.Friend.AlphaShare
			if !tunedBeats.Friend.Glow {
				r.Glow, r.Halo = 0, 0
			}
		}
		for _, p := range rb.points {
			u := p.age / p.life // 0 at its head, 1 at its tail
			c := rb.em.colour.at(u)
			a := math.Max(0, math.Min(1, rb.em.alpha.at(u)*share))
			r.Points = append(r.Points, RibbonPoint{Pos: p.pos, Width: rb.em.size.at(u) * grown, Colour: [4]uint8{c.R, c.G, c.B, uint8(math.Round(255 * a))}})
		}
		out = append(out, r)
	}
	return out
}

// ribbonKeys gives the ribbons' keys in a fixed order.
func (e *Effects) ribbonKeys() []ribbonKey {
	keys := make([]ribbonKey, 0, len(e.ribbons))
	for k := range e.ribbons {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		a, b := keys[i], keys[j]
		if a.run != b.run {
			if a.run.Ability != b.run.Ability {
				return a.run.Ability < b.run.Ability
			}
			return a.run.ID < b.run.ID
		}
		return a.em < b.em
	})
	return keys
}

// makeMote makes one mote of an emitter of a run. head is the place a
// projectile's or a hit's mote starts from; mid is the middle "out" aims
// away from. along is how far through the pass it is made, for a socket
// between where it was and where it is.
func (e *Effects) makeMote(run *abilityRun, em *abilityEmitter, head, mid [3]float64, along float64) mote {
	r := &run.r
	a := run.now
	dir := unit(a.Dir, [3]float64{1, 0, 0})
	// Every number is drawn, used or not, in the same order, so what an
	// emitter makes does not depend on the others' kinds.
	ang, far, back := r.between(0, 2*math.Pi), r.next(), r.next()
	jx, jy, jz, jl := r.between(-1, 1), r.between(-1, 1), r.between(-1, 1), r.next()
	aimA, aimB := r.next(), r.next()
	speed := r.between(em.speed[0], em.speed[1])
	life := r.between(em.life[0], em.life[1])
	phase := r.between(0, 2*math.Pi)
	spin := r.between(-1, 1) * em.spin
	across, lift := r.between(em.across[0], em.across[1]), r.between(em.lift[0], em.lift[1])
	seed := uint32(r.next() * (1<<32 - 1))

	start := head
	switch em.attach {
	case "projectile":
		d := em.back[0] + (em.back[1]-em.back[0])*back
		// Across its width, bowed back at its edges: a crescent.
		d += em.bow * across * across
		side := unit(cross(dir, [3]float64{0, 1, 0}), [3]float64{0, 0, 1})
		w := across * a.Width / 2
		start = [3]float64{head[0] - dir[0]*d + side[0]*w, head[1] - dir[1]*d, head[2] - dir[2]*d + side[2]*w}
	case "socket":
		if !a.Sockets {
			start = a.At
		} else {
			start = a.Tip
			if em.socket == "hand" {
				start = a.Hand
			}
			if run.moved && run.was.Sockets {
				was := run.was.Tip
				if em.socket == "hand" {
					was = run.was.Hand
				}
				start = lerp3(was, start, along)
			}
		}
		mid = start
	case "area":
		lo, hi := em.areaShare[0]*a.Radius, em.areaShare[1]*a.Radius
		d := math.Sqrt(lo*lo + (hi*hi-lo*lo)*far) // even over the area
		t := ang
		if em.area == "cone" {
			t = math.Atan2(dir[2], dir[0]) + (ang/math.Pi-1)*em.cone/2
		}
		mid = a.At
		start = [3]float64{a.At[0] + d*math.Cos(t), a.At[1], a.At[2] + d*math.Sin(t)}
		if !run.burst {
			start[1] += e.ground(a.At, a.Radius+1).Rise(start[0], start[2], a.At[1]) // #506
		}
	}
	start[1] += lift
	if em.jitter > 0 {
		j := unit([3]float64{jx, jy, jz}, [3]float64{0, 1, 0})
		s := em.jitter * math.Cbrt(jl)
		if onGround(em.kind) {
			j[1] = 0
		}
		start = [3]float64{start[0] + j[0]*s, start[1] + j[1]*s, start[2] + j[2]*s}
	}

	var aim [3]float64
	switch em.aim {
	case "up":
		aim = [3]float64{0, 1, 0}
	case "down":
		aim = [3]float64{0, -1, 0}
	case "facing":
		aim = dir
	case "back":
		aim = [3]float64{-dir[0], -dir[1], -dir[2]}
	case "out":
		aim = unit([3]float64{start[0] - mid[0], 0, start[2] - mid[2]}, [3]float64{math.Cos(ang), 0, math.Sin(ang)})
	case "around":
		aim = [3]float64{0, 1, 0}
	}
	spread := em.spread
	if em.aim == "around" {
		spread = math.Pi
	}
	aim = inCone(aim, spread, aimA, aimB)
	grow := GrowthAt(a.Level)
	if onGround(em.kind) {
		grow.SizeShare = 1 // what lies on the ground says how far it reaches
	}
	alpha, halo := 1.0, grow.HaloShare
	if a.Friend {
		alpha = tunedBeats.Friend.AlphaShare
		if !tunedBeats.Friend.Glow {
			halo = 0
		}
	}
	if em.flash {
		alpha *= FlashShare()
	}
	if reducedMotion {
		speed *= tunedBeats.Calm.SpeedShare
	}
	m := mote{
		em:    em,
		pos:   start,
		vel:   [3]float64{aim[0] * speed, aim[1] * speed, aim[2] * speed},
		life:  life,
		phase: phase,
		turn:  phase,
		spin:  spin,
		key:   run.key,
		seed:  seed,
		size:  grow.SizeShare, alpha: alpha, halo: halo, level: a.Level, friend: a.Friend, burst: run.burst, clear: run.clear,
	}
	return m
}

// move moves a mote on by dt seconds: its drag slows it and its rise
// pushes it up.
func (m *mote) move(dt float64) {
	if dt <= 0 {
		return
	}
	k := math.Exp(-m.em.drag * dt)
	m.vel = [3]float64{m.vel[0] * k, m.vel[1]*k + m.em.rise*dt, m.vel[2] * k}
	for i := range m.pos {
		m.pos[i] += m.vel[i] * dt
	}
	m.turn += m.spin * dt
}

// MoteLook is what a test or a tool sees of a mote now: its kind, where
// it is, its size, its colour and opacity (with the flicker) and the
// share of its life gone.
type MoteLook struct {
	Kind    string
	Pos     [3]float64
	Vel     [3]float64
	Size    float64
	Colour  rl.Color
	Share   float64
	Turn    float64 // a glyph's or a sparkle's turn, in radians
	Sway    float64 // a flame's tip, to the side, in blocks
	Stretch float64
	Sprite  string // the picture it is drawn with; "" for a soft streak
	Frame   int    // the sprite's frame now
	// Glow is its halo's size, as a share of its own, and Halo its
	// opacity, as a share of its own: 0 when it has none or the effects
	// quality draws none.
	Glow, Halo float64
}

// look gives how a mote looks now, under the caps of the quality in use.
func (m *mote) look(caps AbilityCaps) MoteLook {
	u := math.Max(0, math.Min(1, m.age/m.life))
	c := m.em.colour.at(u)
	alpha := m.em.alpha.at(u) * m.alpha
	size := m.em.size.at(u) * m.size
	if m.em.kind == kindRingWave && reducedMotion && tunedBeats.Calm.Still {
		size = slices.Max(m.em.size) * m.size // it does not run out: it shows whole, and fades
	}
	if f := m.em.flicker * caps.FlickerShare; f > 0 {
		alpha *= 1 - f*(0.5+0.5*math.Sin(m.age*23+m.phase))
	}
	c.A = uint8(math.Round(255 * math.Max(0, math.Min(1, alpha))))
	sway := m.em.sway * caps.SwayShare * math.Sin(m.age*9+m.phase)
	turn := m.phase + (m.turn-m.phase)*caps.SwayShare
	l := MoteLook{Kind: m.em.kind, Pos: m.pos, Vel: m.vel, Size: size, Colour: c, Share: u, Turn: turn, Sway: sway, Stretch: m.em.stretch, Sprite: m.em.sprite}
	if m.em.frames > 1 {
		// Each its own frame to start, so a flipbook's motes do not move
		// in step.
		first := int(m.phase / (2 * math.Pi) * float64(m.em.frames))
		l.Frame = (first + int(m.age*m.em.framesS*caps.SwayShare)) % m.em.frames
	}
	if caps.Glow && m.halo > 0 {
		l.Glow, l.Halo = m.em.glowSize, math.Min(1, m.em.glowShare*m.halo)
	}
	return l
}

// DecalLook is what a test or a tool sees of a decal now: its middle,
// its radius, its colour and opacity, its turn and its picture.
type DecalLook struct {
	At     [3]float64
	Radius float64
	Colour rl.Color
	Turn   float64
	Sprite string
}

// Decals gives how every decal under an area looks now, in a fixed
// order. The effects quality may draw none.
func (e *Effects) Decals() []DecalLook {
	caps := AbilityCapsOf(quality, reducedMotion)
	if !caps.Decals {
		return nil
	}
	var out []DecalLook
	for _, k := range e.runKeys() {
		run := e.runs[k]
		a := run.now
		u := 0.5
		if a.Life > 0 {
			u = math.Max(0, math.Min(1, a.Age/a.Life))
		}
		for _, em := range abilityUses[k.Ability] {
			if em.kind != kindDecal || a.Level < em.fromLevel {
				continue
			}
			if a.Timed && run.beat < slices.Index(BeatNames, em.beat) {
				continue // its beat is still to come
			}
			c := em.colour.at(u)
			alpha := em.alpha.at(u)
			if em.pulse > 0 {
				// It breathes: down by pulse_share and back up, calmer with
				// Reduced motion.
				alpha *= 1 - em.pulseShare*caps.FlickerShare*(0.5-0.5*math.Cos(2*math.Pi*a.Age/em.pulse))
			}
			if f := em.flicker * caps.FlickerShare; f > 0 {
				alpha *= 1 - f*(0.5+0.5*math.Sin(a.Age*23))
			}
			if a.Friend {
				alpha *= tunedBeats.Friend.AlphaShare
			}
			c.A = uint8(math.Round(255 * math.Max(0, math.Min(1, alpha))))
			out = append(out, DecalLook{At: a.At, Radius: em.size.at(u) * a.Radius, Colour: c,
				Turn: em.spin * a.Age * caps.SwayShare, Sprite: em.sprite})
		}
	}
	return out
}

// Motes gives how every mote looks now, the oldest first.
func (e *Effects) Motes() []MoteLook {
	caps := AbilityCapsOf(quality, reducedMotion)
	out := make([]MoteLook, len(e.motes))
	for i := range e.motes {
		out[i] = e.motes[i].look(caps)
	}
	return out
}

// lerp3 gives the point a share u of the way from a to b.
func lerp3(a, b [3]float64, u float64) [3]float64 {
	return [3]float64{a[0] + (b[0]-a[0])*u, a[1] + (b[1]-a[1])*u, a[2] + (b[2]-a[2])*u}
}

// unit gives v of length 1, or or if v has none.
func unit(v, or [3]float64) [3]float64 {
	l := math.Sqrt(v[0]*v[0] + v[1]*v[1] + v[2]*v[2])
	if l < 1e-9 {
		return or
	}
	return [3]float64{v[0] / l, v[1] / l, v[2] / l}
}

// inCone gives a way within spread radians of a way d, picked by two
// numbers from 0 to 1, even over the cap of the sphere it covers.
func inCone(d [3]float64, spread, a, b float64) [3]float64 {
	if spread <= 0 {
		return d
	}
	cosMin := math.Cos(math.Min(spread, math.Pi))
	ct := 1 - a*(1-cosMin)
	st := math.Sqrt(math.Max(0, 1-ct*ct))
	phi := 2 * math.Pi * b
	// Two ways across d.
	ref := [3]float64{0, 1, 0}
	if math.Abs(d[1]) > 0.9 {
		ref = [3]float64{1, 0, 0}
	}
	u := unit(cross(d, ref), [3]float64{1, 0, 0})
	v := cross(d, u)
	cp, sp := math.Cos(phi), math.Sin(phi)
	return [3]float64{
		d[0]*ct + (u[0]*cp+v[0]*sp)*st,
		d[1]*ct + (u[1]*cp+v[1]*sp)*st,
		d[2]*ct + (u[2]*cp+v[2]*sp)*st,
	}
}
