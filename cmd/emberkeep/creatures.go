package main

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/figure"
	"github.com/TysonLabs/emberkeep/cmd/internal/impact"
	"github.com/TysonLabs/emberkeep/cmd/internal/telegraph"
	"github.com/TysonLabs/emberkeep/internal/creature"
	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/rig"
)

// wallClock is this game's clock, in seconds.
var wallClock = func() float64 { return rl.GetTime() }

// The creatures of a sparring run, as this game shows them (protocol 4).
// The server says where each one is and when its attacks start, land and
// end; the game draws its body, its attack's ground telegraph, the stars
// while it is open, its spawn cue and its fade when it is defeated. See
// "Sparring (protocol 4)" in docs/architecture.md and "Creature cues" in
// docs/ui.md.

// creatureModels are the creatures' models, on the graphics card. A game
// with none, such as a test, draws no creature bodies.
var creatureModels []figure.Model

// How a creature's cues show, from the design (sparring_mode_v1.md,
// section 2): it appears small and grows. A defeated one shrinks away
// (#204, marks.json defeat).
const (
	spawnCue    = 0.6 // seconds the spawn cue lasts
	spawnFrom   = 0.6 // the size it starts at, against its own
	spawnRingTo = 0.15
	// defeatSeed stands for the defeat among a creature's attacks in the
	// seed of its puffs.
	defeatSeed = -1
)

// creatureFolders are the folders of the creatures of each kind of thing.
var creatureFolders = map[int]string{
	proto.Sproutling: "sproutling", proto.Cinderhound: "cinderhound", proto.Brambleback: "brambleback",
	// The Spring dungeons' (#325).
	proto.MireNewt: "mire_newt", proto.BloomSpitter: "bloom_spitter", proto.DrownedGardener: "drowned_gardener",
	proto.Bloomwarden: "bloomwarden", proto.OldRootmother: "old_rootmother",
	proto.NatureElemental: "nature_elemental", proto.Seedling: "seedling",
	// The Bubbling Bog's (#567).
	proto.BarfBlob: "barf_blob", proto.BogGoblinMage: "bog_goblin_mage",
	proto.SwampBear: "swamp_bear", proto.BarfHound: "barf_hound",

	// The Mossy Meadowlands' (#570).
	proto.MeadowSproutling: "sproutling", proto.AcornSlinger: "acorn_slinger",
	proto.MeadowBrambleback: "brambleback", proto.MossyRuinGolem: "mossy_ruin_golem",
	proto.MeadowSnake: "meadow_snake", proto.GlasswingMoth: "glasswing_moth", proto.VineLash: "vine_lash",

	// The Goblin Crags' (#575).
	proto.GoblinScavenger: "goblin_scavenger", proto.GoblinSapper: "goblin_sapper", proto.GoblinShaman: "goblin_shaman",
	proto.CragTroll: "crag_troll", proto.CrystalTrollBoss: "crystal_troll_boss",

	// The Whispering Amberwood's (#576).
	proto.LanternMyconid: "lantern_myconid", proto.HollowScarecrow: "hollow_scarecrow", proto.ShrineWisp: "shrine_wisp",
	proto.AmberTreant: "amber_treant", proto.ElderOwlbear: "elder_owlbear",

	// The mountain's (#578).
	proto.SkeletonWarrior: "skeleton_warrior", proto.SkeletonMage: "skeleton_mage", proto.KeepPhantom: "keep_phantom",
	proto.AshenDreadKnight: "ashen_dread_knight", proto.CinderHatchling: "cinder_hatchling",
	proto.ObsidianGargoyle: "obsidian_gargoyle",
}

// kindOf gives the creature of a kind of thing, or nil for one that is not
// a creature.
func kindOf(kind int) *creature.Kind {
	if f, ok := creatureFolders[kind]; ok {
		return creature.Named(f)
	}
	return nil
}

// isCreature says whether a kind of thing is a creature of a run.
func isCreature(kind int) bool {
	_, ok := creatureFolders[kind]
	return ok
}

// serverClock is how far this game's clock is ahead of the server's. The
// server stamps each event with when it was due. Whatever the delay on
// the way, an event is never heard before it was due, so the smallest gap
// between this game's time and a stamp is the nearest to the true offset.
// It is forgotten when the player enters another world.
type serverClock struct {
	offset float64 // this game's time less the server's
	known  bool
}

// hear takes a stamp, in server seconds, of an event heard at local, on
// this game's clock.
func (c *serverClock) hear(local, stamp float64) {
	if !finite(local, stamp) {
		return
	}
	if d := local - stamp; !c.known || d < c.offset {
		c.offset, c.known = d, true
	}
}

// local gives a time in server seconds on this game's clock.
func (c *serverClock) local(t float64) float64 { return t + c.offset }

// server gives a time on this game's clock in server seconds.
func (c *serverClock) server(local float64) float64 { return local - c.offset }

// stampOf gives the time an event is stamped with, in server seconds, and
// whether it has one. A stamp is when the thing was due, which it never
// is after it is heard. Times still to come, such as SparState.Until and
// Opened.Until, are not stamps.
func stampOf(e proto.Event) (float64, bool) {
	switch e := e.(type) {
	case proto.Thing:
		return e.Since, e.Since > 0 // 0 is a thing with no spawn cue
	case proto.SparState:
		return e.From, e.Run > 0 // no run, no time
	case proto.Vanished:
		return e.At, true
	case proto.WindUp:
		return e.Start, true
	case proto.Landed:
		return e.At, true
	case proto.Shot:
		return e.At, true
	case proto.Spot:
		return e.From, true
	case proto.Opened:
		return e.At, true
	case proto.Closed:
		return e.At, true
	case proto.Cancelled:
		return e.At, true
	case proto.PlayerHurt:
		return e.At, true
	case proto.Downed:
		return e.At, true
	case proto.Dodged:
		return e.At, true
	case proto.Status:
		return e.At, true
	case proto.SpotMoved:
		return e.Time, true
	case proto.ShotTurned:
		return e.At, true
	case proto.LobStopped:
		return e.At, true
	case proto.Laid:
		return e.From, true
	case proto.Lantern:
		return e.At, true
	case proto.KeyHeld:
		return e.At, true
	case proto.LootDropped: // the first of a fountain pops up at once
		at := math.Inf(1)
		for _, d := range e.Drops {
			at = min(at, d.At)
		}
		return at, len(e.Drops) > 0
	}
	return 0, false
}

// now is the time on this game's clock, in seconds.
func (g *game) now() float64 {
	if g.wall != nil {
		return g.wall()
	}
	return wallClock()
}

// beast is a creature of a sparring run, as this game shows it: what of a
// seen thing is a creature's own.
type beast struct {
	kind   *creature.Kind // nil for one with no model yet
	shown  [3]float64     // where its feet are drawn: it follows the thing's pos
	turned float64        // the way it is drawn facing
	since  float64        // when its spawn cue started, in server seconds; 0 for none
	anim   creature.Animator
	stance rig.Stance // room for its pose, used again each frame

	wind *attacking // the attack under way, or nil
	home batted     // his acorn on its way back to him
	mood mood       // what it is up to besides (moods.go)
	// grudge says it got away before, and is back.
	grudge bool

	// open says it is open after an attack, from openAt to closeAt, in
	// server seconds: the stars show.
	open            bool
	boss            bossShows // what a boss shows in its fight (combos.go)
	openAt, closeAt float64

	// fading says it was defeated: it shrinks away from fadeAt, on this
	// server's clock, and is then gone. top is the last drawn height of
	// its body above its feet, for its health bar.
	fading bool
	fadeAt float64
	top    float64

	blows // what it shows of the blows it takes (reactions.go)
}

// attacking is a creature's attack, from its WindUp.
type attacking struct {
	attack *creature.Attack
	start  float64    // when the wind-up started, in server seconds
	from   [3]float64 // where its feet were then
	facing float64
	toArea float64        // how far the middle of the ground was from its feet: how far a leap goes; for a strip that stops short, how far its target was
	ground [3]float64     // the middle of its circle, for the clip's events on the ground
	vary   *creature.Clip // the clip it plays in place of its attack's, or nil
	landed bool           // Stone Slam has reached its server position
	ended  bool           // cancelled: the creature was defeated in its wind-up
	// fired and burst say that the shot of a trick is off, and that it burst
	// (slinger_tricks.go).
	fired, burst bool
	// shift is how much later than its attack's own times this one hits:
	// a lob's flight, or the boss's own wind-up (#325).
	shift float64
	// rest is how long a boss stands spent after the blow, before it rises
	// (combos.go).
	rest float64
	// shown is the latest server time checked for bone marks, in seconds
	// or negative infinity before the first frame (clipevents.go).
	shown float64
}

// end is when the attack's recovery ends, from its start.
func (w *attacking) end() float64 { return w.attack.RecoverEnd + w.shift + w.rest }

// clipAt gives where in its kind's attack clip a creature is, since
// seconds into its attack. Its own attack and its special play as made; a lob throws on
// time, and its seed flies after. Another attack with no clip of its own
// (#325: the Old Rootmother's slam, the Nature Elemental's patterns), or
// a wind-up of the boss's own length, is its kind's clip stretched: the
// wind-up to the clip's hit, the rest to its end.
func clipAt(k *creature.Kind, w *attacking, since float64) float64 {
	ka, _ := k.Played(w.attack)
	a := w.attack
	since = w.risen(since)
	shift := w.shift
	if w.waits() {
		since, shift = a.Clock(since, shift), 0
	}
	if a == ka && (shift == 0 || a.Lob > 0) {
		return since
	}
	from, hit := playedPart(a, ka)
	wu, end := a.WindUp+shift, a.RecoverEnd+shift
	if since < wu {
		return from + since*(hit-from)/wu
	}
	return hit + (since-wu)*(ka.RecoverEnd-hit)/math.Max(end-wu, 1e-6)
}

// warning is the ground telegraph of one attack, in server seconds.
type warning struct {
	id int // the creature
	t  telegraph.Telegraph
	// A lob's seed flies from from at throw to the telegraph's middle at
	// its hit (#325); lob is 0 for an attack that throws nothing.
	lob float64
	// quiet shows no ground (creature.Attack.Unmarked), and nut is an acorn
	// in the air, not a seed.
	quiet, nut bool
	from       [3]float64
	throw      float64
}

// creatureEvent takes what the server says of a creature's moves and
// attacks.
func (g *game) creatureEvent(e proto.Event) {
	switch e := e.(type) {
	case proto.ThingMoved:
		if t := g.things[e.ID]; t != nil && finite(e.Pos[0], e.Pos[1], e.Pos[2], e.Yaw) {
			t.pos, t.yaw = e.Pos, e.Yaw
		}
	case proto.Vanished:
		g.vanish(e)
	case proto.WindUp:
		g.windUp(e)
	case proto.Landed:
		// The hit: the body and the telegraph already follow the times of
		// the WindUp. Where it lands flashes orange, whoever it hurts
		// (issue #205).
		if b := g.beastOf(e.ID); b != nil {
			g.glow(impact.Creature, b.shown)
			g.attackLands(e, b)
		}
	case proto.Opened:
		if b := g.beastOf(e.ID); b != nil && finite(e.At, e.Until) {
			b.open, b.openAt, b.closeAt = true, e.At, e.Until
			b.rests(e)
		}
	case proto.Closed:
		if b := g.beastOf(e.ID); b != nil && b.open && finite(e.At) {
			b.closeAt = e.At
			if b.wind != nil {
				b.wind.rest = 0
			}
		}
	case proto.Cancelled:
		g.cancel(e)
	}
}

// attackLands throws up what a creature's attack throws where it lands:
// the Sproutling's landing in the middle of its circle, the Cinderhound's
// skid where its travel along its strip ends, sprayed back. Where it lands comes
// from the attack's WindUp and the seed from its Landed, so every game
// throws the same pieces. A creature's own effects are not held back in
// its telegraph.
func (g *game) attackLands(e proto.Landed, b *beast) {
	if b.wind == nil || b.wind.ended || !finite(e.At) {
		return
	}
	if b.wind.attack == creature.StoneSlam {
		b.wind.landed = true
	}
	var tg *telegraph.Telegraph
	for i := len(g.warnings) - 1; i >= 0; i-- {
		if g.warnings[i].id == e.ID {
			tg = &g.warnings[i].t
			break
		}
	}
	if tg == nil {
		return
	}
	a := b.wind.attack
	if a.ID == proto.AcornLob && len(g.parts.puffs) < maxPuffs {
		g.parts.puffs = append(g.parts.puffs, puff{pos: [3]float64{float64(tg.At[0]), float64(tg.At[1]) + 0.3, float64(tg.At[2])}, at: e.At})
	}
	if a.ID == proto.EmberLunge {
		g.thrown.AgeScorch(e.ID, g.sclock.server(g.now())-b.wind.start-a.Travel)
	}
	h := impact.Hit{Seed: attackSeed(g.at.realm, e.ID, a.ID, e.At), Facing: float64(tg.Facing)}
	at := [3]float64{float64(tg.At[0]), float64(tg.At[1]), float64(tg.At[2])}
	switch a.ID {
	case proto.SeedlingHop:
		h.Move = impact.MoveSproutlingLand
	case proto.EmberLunge:
		h.Move = impact.MoveCinderhoundSkid
		// It skids where its travel ends, along the strip.
		c, s := math.Cos(h.Facing), math.Sin(h.Facing)
		l := 0.0
		if len(a.Path) > 0 {
			l = a.Path[len(a.Path)-1].Forward
		}
		at = [3]float64{at[0] + c*l, at[1], at[2] + s*l}
	default:
		return // the Brambleback's roll waits for wave 4
	}
	h.At, h.From = at, at
	h.Ground = g.groundNear(at[1])
	g.thrown.Emit(h)
	if a.ID == proto.EmberLunge {
		// Embers rise from its paws through the skid (#204).
		id := e.ID
		g.thrown.EmbersFrom(id, h.Seed, e.At-g.sclock.server(g.now()), func() ([3]float64, bool) {
			b := g.beastOf(id)
			if b == nil || b.fading {
				return [3]float64{}, false
			}
			return b.shown, true
		})
	}
}

// beastOf gives the creature with a thing's number, or nil.
func (g *game) beastOf(id int) *beast {
	if t := g.things[id]; t != nil {
		return t.beast
	}
	return nil
}

// vanish takes a thing out of the world: at once, or for a defeated
// creature after its fade.
func (g *game) vanish(e proto.Vanished) {
	t := g.things[e.ID]
	if t == nil || !finite(e.At) {
		return
	}
	if t.beast != nil && t.beast.reel.left > 0 {
		g.thrown.StopBursts(e.ID)
		t.beast.reel = reeling{}
	}
	delete(g.parts.things, e.ID)
	if !e.Fade || t.beast == nil {
		delete(g.things, e.ID)
		g.dropWarnings(e.ID)
		return
	}
	// Keep this in server time. The clock offset is an estimate that can
	// improve after the event; converting here would leave the fade tied
	// to the older estimate while every other cue moves to the new one.
	t.beast.fading, t.beast.fadeAt = true, e.At
	if h := &t.beast.home; h.big && e.At < h.lands()-0.02 {
		*h = batted{} // he was beaten before his acorn came back to him
	}
	g.falls(t.beast, impact.HitSeed(int64(g.at.realm), -int64(e.ID), defeatSeed, int64(math.Round(e.At*1000))))
	// Vanished is terminal. In particular, an open creature defeated by a
	// player's blow must stop advertising that it can still be hit.
	t.beast.open = false
}

// dropWarnings takes away the telegraphs of a creature that is gone at
// once: their hits will never come.
func (g *game) dropWarnings(id int) {
	keep := g.warnings[:0]
	for _, w := range g.warnings {
		if w.id != id {
			keep = append(keep, w)
		}
	}
	g.warnings = keep
}

// maxWarnings is the most telegraphs a game keeps: a run has a few
// creatures, each with one attack at a time.
const maxWarnings = 64

// windUp starts a creature's attack: its body goes into it, and its ground
// shows.
func (g *game) windUp(e proto.WindUp) {
	t := g.things[e.ID]
	a := creature.AttackNumbered(e.Attack)
	if t == nil || t.beast == nil || a == nil || e.Form != a.Form ||
		!finite(e.At[0], e.At[1], e.At[2], e.Facing, e.Radius, e.Length, e.Width, e.Start, e.WindUp, e.Arc, e.Inner, e.Lob) || !(e.WindUp > 0) {
		return
	}
	shape := telegraph.Shape{
		At:     [3]float32{float32(e.At[0]), float32(e.At[1]), float32(e.At[2])},
		Facing: float32(e.Facing),
	}
	b := t.beast
	// Another shape of an attack already under way (#325): its ground
	// only.
	more := b.wind != nil && !b.wind.ended && b.wind.start == e.Start && b.wind.attack == a
	w := &attacking{attack: a, start: e.Start, from: t.pos, facing: e.Facing, shift: e.WindUp - a.WindUp, shown: math.Inf(-1)}
	switch e.Form {
	case proto.Circle:
		if !(e.Radius > 0) {
			return
		}
		shape.Form, shape.Radius = telegraph.Circle, float32(e.Radius)
		w.toArea, w.ground = math.Hypot(e.At[0]-t.pos[0], e.At[2]-t.pos[2]), e.At
	case proto.Strip:
		if !(e.Length > 0 && e.Width > 0) {
			return
		}
		shape.Form, shape.Length, shape.Width = telegraph.Rect, float32(e.Length), float32(e.Width)
		if math.Hypot(e.At[0]-t.pos[0], e.At[2]-t.pos[2]) < 2 {
			w.from = e.At // a strip starts at the creature's feet; a thorn wall does not
		}
		if e.Radius > 0 && !math.IsInf(e.Radius, 0) {
			w.toArea = e.Radius // it stops short of a target so far away
		}
	case proto.Sector:
		if !(e.Radius > 0 && e.Arc > 0 && e.Arc <= math.Pi) {
			return
		}
		shape.Form, shape.Radius, shape.Arc = telegraph.Sector, float32(e.Radius), float32(e.Arc)
	case proto.Ring:
		if !(e.Radius > e.Inner && e.Inner > 0) {
			return
		}
		shape.Form, shape.Radius, shape.Inner = telegraph.Ring, float32(e.Radius), float32(e.Inner)
	default:
		return
	}
	if more {
		g.warn(warning{id: e.ID, t: telegraph.Telegraph{Shape: shape, Start: e.Start, WindUp: e.WindUp},
			lob: e.Lob, from: b.shown, throw: e.Start + a.WindUp})
		return
	}
	b.wind, b.open, b.mood = w, false, mood{}
	b.flinchAt = 0 // even if the next frame is already in recovery
	if b.kind != nil {
		w.vary = b.kind.Vary(a, uint64(attackSeed(g.at.realm, e.ID, a.ID, e.Start)))
	}
	if a.ID == proto.EmberLunge {
		// The scorch burns along the strip behind it as it travels (#204).
		now := g.sclock.server(g.now())
		g.thrown.Scorch(e.ID, attackSeed(g.at.realm, e.ID, a.ID, e.Start), w.from, e.Facing,
			a.Forward(a.WindUp, w.toArea), e.Start+a.Travel-now, a.WindUp-a.Travel)
	}
	g.warn(warning{id: e.ID, t: telegraph.Telegraph{Shape: shape, Start: e.Start, WindUp: e.WindUp},
		lob: e.Lob, from: b.shown, throw: e.Start + a.WindUp, quiet: a.Unmarked, nut: a.ID == proto.AcornLob})
}

// warn keeps a telegraph, while there is room.
func (g *game) warn(w warning) {
	if len(g.warnings) < maxWarnings {
		g.warnings = append(g.warnings, w)
	}
}

// cancel stops a creature's attack in its wind-up: it was defeated. Its
// ground fades with no flash.
func (g *game) cancel(e proto.Cancelled) {
	if !finite(e.At) {
		return
	}
	stopped := false
	if b := g.beastOf(e.ID); b != nil && b.wind != nil {
		b.wind.ended = true
		if b.wind.attack.ID == proto.EmberLunge {
			travelAt := b.wind.start + b.wind.attack.Travel
			g.thrown.StopScorchAt(e.ID, e.At-travelAt, g.sclock.server(g.now())-travelAt)
			stopped = true
		}
	}
	if !stopped {
		g.thrown.StopScorch(e.ID)
	}
	// The latest telegraph of the creature is the one in its wind-up, with
	// the other shapes of the same attack.
	start := math.NaN()
	for i := len(g.warnings) - 1; i >= 0; i-- {
		w := &g.warnings[i]
		if w.id != e.ID {
			continue
		}
		if math.IsNaN(start) {
			start = w.t.Start
		}
		if w.t.Start != start {
			break
		}
		w.t.Cancelled, w.t.CancelAt = true, e.At
	}
}

// telegraphs gives the ground telegraphs to draw at local, on this game's
// clock, and forgets those that have gone.
func (g *game) telegraphs(local float64) []telegraph.Telegraph {
	now := g.sclock.server(local)
	keep := g.warnings[:0]
	var out []telegraph.Telegraph
	for _, w := range g.warnings {
		if w.t.Done(now) {
			continue
		}
		keep = append(keep, w)
		if w.quiet {
			continue
		}
		t := w.t
		t.Start = g.sclock.local(t.Start) // WindUp.Start plus the clock's offset
		t.CancelAt = g.sclock.local(t.CancelAt)
		out = append(out, t)
	}
	g.warnings = keep
	return out
}

// cue is what shows over and under one creature this frame.
type cue struct {
	over  [3]float64 // where its stars circle
	stars float64    // how much they show, 0 to 1
	turn  float64    // how far round they have gone, in turns
	feet  [3]float64
	ring  float64 // how much the spawn ring shows, 0 to 1
}

// herd moves the creatures on by dt seconds, at local on this game's
// clock, and gives their bodies to draw and their cues. A defeated
// creature that has faded out is forgotten.
func (g *game) herd(local, dt float64) ([]*figure.Figure, []cue) {
	if !(dt >= 0) {
		dt = 0
	}
	now := g.sclock.server(local)
	g.crossFolk = g.crossFolk[:0]
	g.trickThings = g.trickThings[:0]
	g.weak = g.weak[:0]
	var bodies []*figure.Figure
	var cues []cue
	var marks []boneBurst
	for id, t := range g.things {
		b := t.beast
		if b == nil {
			continue
		}
		if g.settings.ReducedMotion { // the setting may change during a reaction
			b.flinchAt, b.death = 0, nil
		}
		shrink := 1.0
		if b.fading {
			s, gone := g.shrinks(b, now)
			if gone {
				delete(g.things, id)
				continue
			}
			shrink = s
		}
		if w := b.wind; w != nil && w.landed {
			// A wall raised during Stone Slam can stop the leap short.
			// Keep the circle fixed and play the recovery at the server's feet.
			w.from, w.toArea = t.pos, 0
		}
		frameMarks := b.marksNow(id, now, dt)
		b.move(t, now, dt)
		left := g.reelsFor(id, now)
		b.staggered = left > 0
		if !b.staggered && b.reel.left > 0 {
			g.thrown.StopBursts(id)
			b.reel = reeling{}
		}
		b.reel.moves(left, dt)
		if g.settings.ReducedMotion {
			b.reel.slump = 0
		}
		b.react(local, now)
		size := spawnSize(now - b.since)
		if b.since <= 0 {
			size = 1
		}
		size *= shrink
		c := cue{feet: b.shown, ring: spawnRing(now - b.since)}
		if b.since <= 0 {
			c.ring = 0
		}
		if b.kind != nil {
			sin, cos := math.Sincos(b.turned)
			c.over = [3]float64{b.shown[0] + cos*b.kind.Over[0]*size, b.shown[1] + b.kind.Over[1]*size, b.shown[2] + sin*b.kind.Over[0]*size}
		}
		if b.open {
			c.stars = creature.StarsShow(now-b.openAt, now-b.closeAt)
			if !g.settings.ReducedMotion {
				c.turn = math.Max(0, now-b.openAt) / creature.StarsTurn
			}
		}
		if c.stars > 0 || c.ring > 0 {
			cues = append(cues, c)
		}
		if g.drawFoeCast(id, t, size, local) {
			continue // one of a quest's cast (#468)
		}
		if b.kind != nil {
			marks = append(marks, frameMarks...)
			s, lift := b.anim.Stance(b.stance)
			b.stance = s
			squash := b.anim.Squash()
			// Figure sizes both the root height and the body above it about
			// the ground. Keep the health bar above that same drawn body.
			b.top = (b.kind.Tall - b.kind.Stand + lift) * size * squash
			if m := modelOf(b.kind); m != nil {
				body := &figure.Figure{
					Model: m,
					X:     float32(b.shown[0]), Y: float32(b.shown[1]), Z: float32(b.shown[2]),
					Yaw:    float32(b.turned),
					Stance: s, Lift: lift, Hidden: b.anim.Hidden(),
					Scale: float32(size), Squash: float32(squash),
					Sun:   1,
					Flash: float32(max(b.flash(local), g.shimmer(id, now))),
					Look:  b.look(t.health, t.most),
				}
				bodies = append(bodies, body)
				g.showBreak(id, b, body, now)
				g.showBoss(id, b, body, now)
				if t.kind == proto.AcornSlinger {
					g.trickNow(b, body, now, dt)
				}
			}
		}
	}
	g.trickStep(dt)
	g.startMarks(marks)
	return bodies, cues
}

// move moves a creature's body on by dt seconds, now in server seconds:
// along its attack while one goes, and otherwise smoothly to where the
// server last said it is, as another player is.
func (b *beast) move(t *seen, now, dt float64) {
	clip, into := b.mood.clip(b.kind, now)
	if w := b.wind; w != nil && clip == nil {
		since := now - w.start
		switch {
		case w.ended || since >= w.end():
			b.wind = nil
		case since >= 0:
			// The attack's own path, from where the creature stood, so it
			// lands where the server says it hits.
			f := w.attack.Forward(w.attack.Clock(since, w.shift), w.toArea)
			sin, cos := math.Sincos(w.facing)
			// Its height is the server's: the way may go up a step (#578).
			y := b.shown[1] + (t.pos[1]-b.shown[1])*math.Min(1, follow*dt)
			b.shown = [3]float64{w.from[0] + cos*f, y, w.from[2] + sin*f}
			b.turned = pose.Turn(b.turned, w.facing, attackTurn, dt)
			b.anim.Advance(creature.Input{}, dt)
			if b.kind != nil {
				b.anim.PlayAttackAt(w.attack, clipAt(b.kind, w, since), w.toArea)
				if w.vary != nil {
					at := since
					if w.attack.Lob == 0 {
						at = clipAt(b.kind, w, since) // a Heroic boss's (#635)
					}
					b.anim.PlayClip(w.vary, at)
				}
			}
			return
		}
	}
	b.anim.AttackAt(-1, 0)
	if clip == nil && b.wind == nil {
		clip, into = b.roarClip(now)
	}
	share := math.Min(1, follow*dt)
	var step [3]float64
	for i := range step {
		step[i] = (t.pos[i] - b.shown[i]) * share
		b.shown[i] += step[i]
	}
	was := b.turned
	b.turned = pose.Turn(b.turned, t.yaw, turnRate, dt)
	if dt > 0 {
		sin, cos := math.Sincos(b.turned)
		in := creature.Input{Forward: (step[0]*cos + step[2]*sin) / dt}
		if b.kind != nil && b.kind.Life != nil {
			in.Turn = math.Remainder(b.turned-was, 2*math.Pi) / dt // what trails swings out in a turn
		}
		b.anim.Advance(in, dt)
	}
	if clip != nil {
		b.wind = nil
		// Advance also advances a playing clip. Set its server time last.
		b.anim.PlayClip(clip, into)
	}
}

// attackTurn is how fast a creature turns to face its attack, per second:
// quickly, as the ground shows the way.
const attackTurn = 30.0

// spawnSize gives a creature's size in its spawn cue, against its own, at
// since seconds into the cue: small at first, growing to full size.
func spawnSize(since float64) float64 {
	if !(since < spawnCue) {
		return 1
	}
	return spawnFrom + (1-spawnFrom)*easeOut(math.Max(0, since)/spawnCue)
}

// spawnRing gives how much the spawn cue's ring shows, since seconds into
// the cue: fully, fading over the last moment of the cue, then not.
func spawnRing(since float64) float64 {
	if !(since >= 0 && since < spawnCue) {
		return 0
	}
	return math.Min(1, (spawnCue-since)/spawnRingTo)
}

// drawHalos draws the soft glow round the glowing voxels of the creatures
// drawn this frame, after everything solid, so that walls hide it (#557).
func (s *scene) drawHalos(lens rl.Camera3D) {
	s.halos = s.halos[:0]
	for _, b := range s.beasts {
		s.halos = b.Halos(s.halos)
	}
	s.halos = append(s.halos, s.weak...)
	impact.DrawHalos(lens, &s.frames, s.halos)
}

// modelOf gives the model of a creature, or nil when it has none on the
// graphics card.
func modelOf(k *creature.Kind) *figure.Model {
	if k == nil {
		return nil
	}
	for i := range creatureModels {
		if creatureModels[i].Kind == k {
			return &creatureModels[i]
		}
	}
	return nil
}

// drawnAt is where a thing's feet are drawn: a creature's follow the
// server's word over a moment, or along its attack.
func (t *seen) drawnAt() [3]float64 {
	if t.beast != nil {
		return t.beast.shown
	}
	return t.pos
}

// top is how high over its feet a thing's health shows: over a creature's
// head, or over the dummy.
func (t *seen) top(dummy float32) float32 {
	if b := t.beast; b != nil && b.kind != nil {
		if b.top > 0 {
			return float32(b.top)
		}
		return float32(b.kind.Tall)
	}
	return dummy
}
