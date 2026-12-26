package main

import (
	"math"

	"github.com/TysonLabs/emberkeep/internal/audio"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The sounds of a fight that are in the world and not in a keeper's hands:
// shots, circles, shields and wards, the creatures, the bosses, and whether
// there is a fight at all, for the music.

// showKey is one effect of a skill as it is drawn: its name among the
// sounds, and the number of the shot, the circle or the keeper it is on.
type showKey struct {
	name string
	id   int
	shot bool
}

// showSound is what the director remembers of an effect.
type showSound struct {
	pos     [3]float64
	loop    string // the key and the event of its loop; "" for none
	event   string
	ends    string // the event of its end, for a Twist's; an effect of a skill finds its own
	seen    bool
	stopped bool
	later   bool   // a later weapon's (audio_later.go)
	row     string // what it began with, which may be one of a row
}

// startsAs says what an effect's first moment is called. Most begin with
// their hit: the circle is lit, the ring opens. "" is for one whose first
// moment is the skill's own start, or a hit that is not certain.
func startsAs(name string) string {
	switch name {
	case emberWard, weakGlow:
		return "_start"
	case shieldRaise, "shield_charge", "leap_back", meteorFall:
		return ""
	}
	return "_hit"
}

// showSounds hears the effects of the skills: each begins, goes on and ends
// as it is seen to.
func (d *director) showSounds(g *game, v volley) {
	for _, s := range v.shots {
		if s.mix == "" && d.laterShot(g, s) {
			continue
		}
		name := shotAbility(s.family, s.skill)
		if lookOf(s.family, s.skill).pin != "" {
			name = "snare"
		}
		if name == "" {
			continue
		}
		k := showKey{name, s.id, true}
		sh := d.show(k, s.at, "_travel", s.stopped < 0)
		if s.stopped >= 0 && !sh.stopped {
			sh.stopped = true
			if s.stopped < audio.Late {
				if name == "snare" {
					d.cue("skills.arrow_hit", s.at) // the vines are heard if they hold
				} else if d.out.Has(ofSkill(name, "_end")) {
					d.cue(ofSkill(name, "_end"), s.at)
				} else {
					d.may(ofSkill(name, "_hit"), s.at)
				}
			}
		}
	}
	for _, s := range v.spots {
		if d.laterSpot(g, s) {
			d.twistSpot(s, "")
			continue
		}
		name := spotAbility(s)
		if d.twistSpot(s, name) {
			continue
		}
		if s.age < 0 { // told of from its blow's start: it has not hit yet
			continue
		}
		if name == snareVines {
			name = "snare"
		}
		at, going := s.at, "_loop"
		if name == meteorFall {
			going = "_travel"
			u := 1.0
			if s.life > 0 {
				u = s.age / s.life
			}
			at = fallAnchor(s.at, u).At
		} else if s.length > 0 {
			sin, cos := math.Sincos(s.yaw)
			at = [3]float64{at[0] + cos*s.length/2, at[1], at[2] + sin*s.length/2}
		}
		k := showKey{name, s.id, false}
		if _, known := d.shows[k]; !known && s.age < audio.Late && !(d.first && s.age == 0) {
			if m := startsAs(name); m != "" {
				d.may(ofSkill(name, m), at)
			}
			if name == "snare" {
				d.cue("hits.pin", up(at, 0.5))
			}
		}
		d.show(k, at, going, true)
	}
	for _, t := range v.more {
		if t.key.Ability != weakGlow {
			continue
		}
		k := showKey{weakGlow, t.key.ID, false}
		if _, known := d.shows[k]; !known && !d.first {
			d.cue("skills.weak_glow_start", t.at.At)
		}
		d.show(k, t.at.At, "_loop", true)
	}
	for k, sh := range d.shows {
		if sh.seen {
			sh.seen = false
			continue
		}
		if sh.later {
			d.laterGone(g, sh)
		} else if sh.ends != "" {
			d.cue(sh.ends, sh.pos)
		} else if !k.shot {
			d.may(ofSkill(k.name, "_end"), sh.pos)
		}
		delete(d.shows, k)
	}
}

// show keeps an effect and its loop going for this frame.
func (d *director) show(k showKey, pos [3]float64, loop string, on bool) *showSound {
	return d.showAs(k, ofSkill(k.name, loop), pos, on)
}

// may plays an event if there is one: a name put together from an effect's.
func (d *director) may(event string, pos [3]float64) {
	if d.out.Has(event) {
		d.cue(event, pos)
	}
}

// beastSound is what the director remembers of a creature.
type beastSound struct {
	pos    [3]float64
	went   float64 // how far since its last step
	idle   float64 // seconds to its next idle word
	wind   *attacking
	struck bool // the attack was heard
	landed bool // and where its seed fell
	openAt float64
	faded  bool
	mood   float64 // until when the mood it was last heard in lasts
	fused  bool    // the fuse of its giant acorn was heard
	home   float64 // when the acorn that a keeper sent back set out

	// What its clips start (audio_clips.go): its attack's, of the attack
	// clipOf, its flinch's, of the one that began at flinchAt, and its
	// fall's. at is the middle of its body.
	attack, flinch, fall *clipSound
	clipOf               *attacking
	flinchAt             float64
	at                   [3]float64
}

// borrowedVoices are the creatures that have no sounds of their own yet and
// are heard as another: the Bubbling Bog's (#567), the Mossy Meadowlands'
// (#570), the Goblin Crags' (#575), the Whispering Amberwood's (#576) and
// the mountain's (#578), by the folder whose sounds they borrow.
var borrowedVoices = map[int]string{
	proto.BarfBlob: "mire_newt", proto.BogGoblinMage: "bloom_spitter",
	proto.SwampBear: "brambleback", proto.BarfHound: "cinderhound",

	proto.MossyRuinGolem: "old_rootmother", proto.MeadowSnake: "mire_newt",
	proto.GlasswingMoth: "bloomwarden", proto.VineLash: "bloom_spitter",

	proto.GoblinScavenger: "sproutling", proto.GoblinSapper: "mire_newt", proto.GoblinShaman: "bloom_spitter",
	proto.CragTroll: "brambleback", proto.CrystalTrollBoss: "old_rootmother",

	proto.LanternMyconid: "sproutling", proto.HollowScarecrow: "drowned_gardener", proto.ShrineWisp: "bloom_spitter",
	proto.AmberTreant: "old_rootmother", proto.ElderOwlbear: "brambleback",

	proto.SkeletonWarrior: "sproutling", proto.SkeletonMage: "bloom_spitter", proto.KeepPhantom: "bloomwarden",
	proto.AshenDreadKnight: "old_rootmother", proto.CinderHatchling: "cinderhound", proto.ObsidianGargoyle: "brambleback",
}

// moodWords name the sounds of the moods a creature is told to be in: only
// those with sounds of their own are heard.
var moodWords = map[int]string{
	proto.StatusGloats: "gloat", proto.StatusEmpty: "empty", proto.StatusPanics: "panic",
	proto.StatusDigs: "dig", proto.StatusPuffed: "puffed", proto.StatusDazed: "dizzy",
	proto.StatusSpots: "notice", proto.StatusBoasts: "boast",
}

// voiceOf gives the folder a creature's sounds are named after
// (creatures.<folder>_hurt), or "" for a thing that is not a creature.
func voiceOf(kind int) string {
	if v, ok := borrowedVoices[kind]; ok {
		return v
	}
	return creatureFolders[kind]
}

// beastSounds hears every creature: it comes, goes about, winds up, hits,
// is dizzy and pops.
func (d *director) beastSounds(g *game, now, dt float64) {
	for id, t := range g.things {
		b := t.beast
		folder := voiceOf(t.kind)
		if b == nil || folder == "" {
			continue
		}
		name := "creatures." + folder
		s := d.beasts[id]
		if s == nil {
			s = &beastSound{pos: b.shown, idle: 3 + 8*d.rnd.Float64(), wind: nil, openAt: b.openAt}
			d.beasts[id] = s
			if b.since > 0 && !b.fading {
				d.stamped(g, name+"_spawn", b.shown, b.since)
			}
			s.faded = b.fading && now-b.fadeAt > audio.Late
		}
		at := up(b.shown, max(b.top, 1)/2)
		s.at = at
		d.clipSounds(g, name, s, b, now)
		if b.fading {
			if !s.faded {
				s.faded = true
				d.stamped(g, name+"_defeat", at, b.fadeAt)
			}
			continue
		}
		if w := b.wind; w != nil {
			d.attack(g, name, s, w, at, id, now)
		}
		if m := b.mood; m.until != s.mood && now < m.until {
			s.mood = m.until
			if word := moodWords[m.what]; word != "" {
				d.may(name+"_"+word, at)
			}
		}
		if h := b.home; h.big && h.at != s.home {
			s.home = h.at
			d.may(name+"_fuse", at)
		} else if !h.big && s.home > 0 {
			s.home = 0
			d.may(name+"_bang", at)
		}
		if b.open && b.openAt > s.openAt && now >= b.openAt {
			s.openAt = b.openAt
			if now >= b.mood.until { // a mood has its own sound
				d.stamped(g, name+"_dizzy", at, b.openAt)
			}
		}
		// Its feet.
		moved := math.Hypot(b.shown[0]-s.pos[0], b.shown[2]-s.pos[2])
		s.pos = b.shown
		busy := b.wind != nil && !b.wind.ended && now < b.wind.start+b.wind.end()
		if moved < 3 && !busy { // farther in a frame is no step
			if s.went += moved; s.went >= stride(t.kind) {
				s.went = 0
				d.may(name+"_move", b.shown)
			}
		}
		if s.idle -= dt; s.idle <= 0 {
			s.idle = 5 + 9*d.rnd.Float64()
			if !busy && !b.open {
				d.may(name+"_idle", at)
			}
		}
	}
	for id, s := range d.beasts {
		if g.things[id] == nil {
			d.clipsGone(g, s, now)
			delete(d.beasts, id)
		}
	}
}

// stride is how far a creature goes between two sounds of its feet, in
// blocks.
func stride(kind int) float64 {
	switch kind {
	case proto.Sproutling, proto.MireNewt, proto.BloomSpitter:
		return 1.7
	case proto.Cinderhound:
		return 2.2
	case proto.BarfBlob, proto.BogGoblinMage: // #567
		return 1.7
	case proto.GoblinScavenger, proto.GoblinSapper, proto.GoblinShaman: // #575
		return 1.7
	case proto.LanternMyconid, proto.HollowScarecrow: // #576
		return 1.7
	case proto.BarfHound: // its gait's stride
		return 3
	case proto.MeadowSproutling, proto.AcornSlinger, proto.MeadowSnake: // #570
		return 1.7
	case proto.SkeletonWarrior, proto.SkeletonMage, proto.CinderHatchling: // #578
		return 1.7
	case proto.Seedling, proto.VineLash, proto.GlasswingMoth, proto.ShrineWisp, proto.KeepPhantom: // rooted, on the wing, or no feet that touch
		return math.Inf(1)
	}
	return 2.6
}

// attackSounds gives the events of an attack: its wind-up's and its hit's.
func attackSounds(name string, w *attacking) (windup, strike string) {
	if boss := bossAttack(w.attack.ID); boss != "" {
		return "bosses." + boss + "_windup", "bosses." + boss + "_attack"
	}
	switch w.attack.ID { // the Acorn Slinger's tricks
	case proto.AcornBomb:
		return name + "_bomb", name + "_bang"
	case proto.AcornBazooka:
		return name + "_load", name + "_fwoomp"
	}
	return name + "_windup", name + "_attack"
}

// attack hears one attack of a creature from its wind-up to where it lands,
// at the moments the server gave it.
func (d *director) attack(g *game, name string, s *beastSound, w *attacking, at [3]float64, id int, now float64) {
	windup, strike := attackSounds(name, w)
	if w.attack.ID == proto.AcornBomb { // it lies there, and bursts there
		if lands := w.start + w.attack.Lands; !s.fused && s.wind == w && !w.ended && now >= lands {
			s.fused = true
			d.stamped(g, name+"_fuse", d.landsAt(g, id, at), lands)
		}
		if s.wind == w && now >= w.start+w.attack.WindUp {
			at = d.landsAt(g, id, at)
		}
	}
	if s.wind != w {
		s.wind, s.struck, s.landed, s.fused = w, false, false, false
		if !w.ended {
			d.stamped(g, windup, at, w.start)
		}
	}
	if w.ended {
		return // it was beaten in its wind-up
	}
	hit := w.start + w.attack.WindUp + w.shift
	thrown := hit
	switch {
	case w.attack.Lob > 0:
		thrown = w.start + w.attack.WindUp // the seed leaves, and lands later
	case w.attack.ID == proto.EmberLunge || w.attack.ID == proto.BrambleRoll || w.attack.ID == proto.HornCharge:
		thrown = w.start + w.attack.Travel // it is heard to run
	}
	if !s.struck && now >= thrown {
		s.struck = true
		d.stamped(g, strike, at, thrown)
	}
	if !s.landed && now >= hit {
		s.landed = true
		if w.attack.Lob > 0 && d.out.Has(name+"_splat") {
			d.stamped(g, name+"_splat", d.landsAt(g, id, at), hit)
		}
	}
}

// landsAt gives where a creature's last attack lands: the middle of its
// warning on the ground.
func (d *director) landsAt(g *game, id int, or [3]float64) [3]float64 {
	for i := len(g.warnings) - 1; i >= 0; i-- {
		if w := g.warnings[i]; w.id == id {
			return [3]float64{float64(w.t.At[0]), float64(w.t.At[1]), float64(w.t.At[2])}
		}
	}
	return or
}

// bossAttack gives the name of an attack that has sounds of its own.
func bossAttack(attack int) string {
	switch attack {
	case proto.ElementalSlam:
		return "root_slam"
	case proto.ElementalSweep:
		return "root_sweep"
	case proto.ThornWalls:
		return "thorn_walls"
	case proto.BloomBlast:
		return "bloom_blast"
	case proto.FallingPetals:
		return "falling_petals"
	}
	return ""
}

// phaseNames are the end boss's phases among the sounds.
var phaseNames = [3]string{proto.PhaseRoots: "roots", proto.PhaseThorns: "thorns", proto.PhaseBlossom: "blossom"}

// bossSounds hears a boss come out, change and heal.
func (d *director) bossSounds(g *game, now float64) {
	b, t := g.bossNow()
	if b == nil {
		return
	}
	at := up(t.beast.shown, 2)
	if d.boss != b.id {
		d.boss, d.phase = b.id, -2
		if !d.first {
			d.cue("bosses.fight_start", at)
		}
	}
	if d.phase != b.phase {
		if b.kind == proto.NatureElemental && b.phase >= 0 && b.phase < len(phaseNames) && !d.first {
			d.cue("bosses.nature_elemental_"+phaseNames[b.phase], at)
		}
		d.phase = b.phase
	}
	from, until := b.mend[0], b.mend[1]
	if until <= from {
		return
	}
	if now >= from && now < until {
		d.out.Loop("mending", "bosses.blossom_mending_loop", b.mendAt, 1)
	}
	if d.passed(from, now) {
		d.cue("bosses.blossom_mending_start", b.mendAt)
	}
	if d.passed(until, now) {
		d.cue("bosses.blossom_mending_end", b.mendAt)
	}
}

const (
	// fightNear is how near a creature must be to be a fight, in blocks, and
	// fightLasts how long after the last one it still is, in seconds.
	fightNear  = 26.0
	fightLasts = 5.0
	// wonFor is how long a won run stays won, for the music.
	wonFor = 9.0
)

// mood says what is going on, for the music (audio.Moods).
func (d *director) mood(g *game, now float64) string {
	if b, _ := g.bossNow(); b != nil {
		return "boss"
	}
	for _, t := range g.things {
		b := t.beast
		if b == nil || b.fading || dist(b.shown, d.ears) > fightNear {
			continue
		}
		// One that only stands about is no fight: it has struck, or it was
		// hit a moment ago.
		if w := b.wind; w != nil && now-w.start < fightLasts || t.struck < fightLasts {
			d.fought = now
		}
	}
	if g.spar != nil && g.spar.phase == proto.SparFight || g.dungeon != nil && g.dungeon.phase == proto.DungeonFight {
		d.fought = now
	}
	switch {
	case g.now() < d.won:
		return "won"
	case now-d.fought < fightLasts:
		return "fight"
	case g.menu.open && g.menu.pane == paneSettings && slides(g.menu.set.row):
		return "menu" // the slider moves something that is heard
	}
	if m := g.cueMood(); m != "" {
		return m // quest_cues.go
	}
	return "calm"
}

// surfaceOf gives what a creature is to hit.
func surfaceOf(kind int) string {
	switch kind {
	case proto.Dummy:
		return "hits.dummy"
	case proto.Brambleback, proto.MeadowBrambleback, proto.OldRootmother, proto.NatureElemental:
		return "hits.wood"
	case proto.DrownedGardener:
		return "hits.water"
	case proto.MossyRuinGolem:
		return "hits.stone"
	case proto.Bloomwarden, proto.Seedling, proto.VineLash:
		return "hits.leaves"
	}
	return "hits.soft"
}
