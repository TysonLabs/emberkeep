package impact

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"slices"
	"sort"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/data"
	"github.com/TysonLabs/emberkeep/internal/strictjson"
)

// The effects of the weapons' abilities (#353), in
// data/effects/abilities.json: for each ability, by its name, the
// emitters that follow its arrow or bolt, loop over its circle on the
// ground, sit at the weapon's tip or the hand, or fire once when it is
// cast, when it ends or when it hits. Each emitter's motes change over
// their life: a colour gradient, a size, an opacity, a rise and a drag,
// so embers cool and flames lick upward. The caps of each effects
// quality and what Reduced motion calms are in the file too. Design
// changes the file, not the code. See "Ability effects" in
// docs/animation.md.

// abilitiesVersion is the version of abilities.json this code reads.
const abilitiesVersion = 1

// AbilitiesFile is the file data/effects/abilities.json.
type AbilitiesFile struct {
	Version int `json:"$schema_version"`
	// Quality is the caps of each effects quality.
	Quality AbilityQualityFile `json:"quality"`
	// ReducedMotion is what the Reduced motion setting calms.
	ReducedMotion ReducedMotionFile `json:"reduced_motion"`
	// Abilities are the effects of each ability, by its name
	// (AbilityNames). An ability left out shows no effect from here.
	Abilities map[string]AbilityFile `json:"abilities"`
	// Creatures are effects of the creatures' own, by any other name, that
	// a clip's event starts at a bone; Cues are how each cue of a clip
	// looks, by its name (creature.CueNames). See bonefx.go.
	Creatures map[string]AbilityFile `json:"creatures,omitempty"`
	Cues      map[string]AbilityFile `json:"cues,omitempty"`
}

// AbilityQualityFile is the caps of High, Low and Off.
type AbilityQualityFile struct {
	High AbilityCapsFile `json:"high"`
	Low  AbilityCapsFile `json:"low"`
	Off  AbilityCapsFile `json:"off"`
}

// AbilityCapsFile caps the ability effects at one effects quality.
type AbilityCapsFile struct {
	// MotesOnScreen is how many motes may show at once, of every
	// ability together. Past it no new mote starts until one ends.
	MotesOnScreen int `json:"motes_on_screen"`
	// RateShare is the share of each emitter's rate and count kept.
	RateShare float64 `json:"rate_share"`
	// Glow draws the soft halos round the motes and ribbons that have
	// one (#354).
	Glow bool `json:"glow"`
	// Decals draws the runes and rings on the ground under an area.
	Decals bool `json:"decals"`
}

// ReducedMotionFile is what Reduced motion keeps of the motion of the
// ability effects. Their colours and places stay: they tell the player
// where an ability is.
type ReducedMotionFile struct {
	RateShare    float64 `json:"rate_share"`    // of each emitter's rate and count
	FlickerShare float64 `json:"flicker_share"` // of each emitter's flicker
	SwayShare    float64 `json:"sway_share"`    // of each emitter's sway and spin
}

// AbilityFile is the effect of one ability.
type AbilityFile struct {
	// Weapon is the weapon whose shape of light shows at its hit
	// (beats.json, weapons); left out, none does.
	Weapon string `json:"weapon,omitempty"`
	// Ground is the cubes of the ground its hit throws up (#479); left
	// out, none.
	Ground   *GroundThrowFile     `json:"ground,omitempty"`
	Emitters []AbilityEmitterFile `json:"emitters"`
}

// GroundThrowFile is the cubes of the ground an ability's hit throws up.
// Their colour is the ground's, and their size and how they fly are the
// ground's answer to it (beats.json, grounds).
type GroundThrowFile struct {
	Cubes      int        `json:"cubes"`        // how many, at the first stage of growth
	AreaShare  [2]float64 `json:"area_share"`   // where they start, as shares of the circle's radius
	OutBlocksS [2]float64 `json:"out_blocks_s"` // outward speed, least and most
	UpBlocksS  [2]float64 `json:"up_blocks_s"`  // upward speed, least and most
}

// AbilityEmitterFile is one emitter of an ability's effect: what it
// makes, where it is attached, when it makes them and how they change
// over their life. Fields that are not of its attachment, its moment or
// its kind are left out of the file.
type AbilityEmitterFile struct {
	// Kind is what it makes: ember (a glowing speck), mote (a soft
	// round light), spark (a streak along its flight), sparkle (a small
	// star), flame (a tongue of flame that licks upward), ring_wave (a
	// ring on the ground that grows), glyph (a rune on the ground),
	// ribbon (a band that follows a projectile or the weapon's tip,
	// #354) or decal (a picture on the ground under an area, as long as
	// the area lasts, #354).
	Kind string `json:"kind"`
	// Beat is which of the four beats it is of (#479): gather, release,
	// hit or leave. In a blow with a clock (Anchor.Timed) it shows in that
	// beat alone. Left out, what it does tells it.
	Beat string `json:"beat,omitempty"`
	// FromLevel is the weapon's level it shows from; left out, always.
	FromLevel int `json:"from_level,omitempty"`
	// Flash marks a bright flash: the cap on flashes counts it, and a
	// friend's effect shows none (beats.json).
	Flash bool `json:"flash,omitempty"`
	// Sprite is the picture each is drawn with (SpriteNames); left out,
	// the kind's own. FramesS plays its frames, this many a second;
	// left out, each keeps one frame, picked at random.
	Sprite  string  `json:"sprite,omitempty"`
	FramesS float64 `json:"frames_s,omitempty"`
	// GlowSize and GlowShare draw a soft halo round each, GlowSize times
	// as large and GlowShare as opaque, when the effects quality has
	// glow. A ribbon's halo is a wider band under it.
	GlowSize  float64 `json:"glow_size,omitempty"`
	GlowShare float64 `json:"glow_share,omitempty"`
	// Attach is what it follows: projectile (the arrow, the bolt, the
	// wave), area (the ability's circle on the ground, as big as the
	// ability makes it) or socket (the weapon's tip or the hand).
	Attach string `json:"attach"`
	// Area is the part of the circle it makes them in, for an area:
	// circle (anywhere in it), ring (near its edge) or cone (a slice
	// ahead, cone_degrees wide). AreaShare is how far out, as shares of
	// the circle's radius, least and most.
	Area        string    `json:"area,omitempty"`
	AreaShare   []float64 `json:"area_share,omitempty"`
	ConeDegrees float64   `json:"cone_degrees,omitempty"`
	// Socket is the place it sits at, for a socket: weapon_tip or hand, or
	// bone for a creature's effect or a cue, which has no other.
	Socket string `json:"socket,omitempty"`
	// When is when it makes them: loop (all the time the thing it
	// follows lasts, rate_s a second: a ribbon lays a point of itself
	// each time), always (a decal: one, all the area's life) or once,
	// count of them, at cast_start (when the ability starts), cast_end
	// (when it ends) or hit (where the projectile hits).
	When  string  `json:"when"`
	RateS float64 `json:"rate_s,omitempty"`
	Count int     `json:"count,omitempty"`
	// JitterBlocks moves each a random way, up to this far, from where
	// it would start.
	JitterBlocks float64 `json:"jitter_blocks"`
	// BackBlocks starts each this far behind a projectile, least and
	// most, so a trail starts behind its head. Left out, at its head.
	BackBlocks []float64 `json:"back_blocks,omitempty"`
	// AcrossShare spreads each across a projectile's width (#355), as
	// shares of half of it, least and most: -1 is its left edge, 1 its
	// right, so [-1, 1] fills it and [1, 1] keeps to its right edge.
	// BowBlocks sweeps its edges back by this much, so it bows forward:
	// a crescent. Left out, at its middle.
	AcrossShare []float64 `json:"across_share,omitempty"`
	BowBlocks   float64   `json:"bow_blocks,omitempty"`
	// LiftBlocks starts each this far above (or below, under 0) where it
	// would start, least and most (#355): arrows that fall from the sky.
	LiftBlocks []float64 `json:"lift_blocks,omitempty"`
	// After is, for an emitter that fires after another, which of the
	// ability's emitters (from 1): it fires count of them where each of
	// that one's ends (#355): a puff where each falling arrow lands.
	After int `json:"after,omitempty"`
	// Aim is the way each starts to move: up, down, out (away from the
	// middle of the area or the place), back (against the projectile's
	// way), facing (along it) or around (any way), within spread_degrees
	// of it.
	Aim           string     `json:"aim"`
	SpreadDegrees float64    `json:"spread_degrees"`
	SpeedBlocksS  [2]float64 `json:"speed_blocks_s"`
	// RiseBlocksS2 pushes each up (or down, below 0) all its life:
	// flames lick upward, sparks fall.
	RiseBlocksS2 float64 `json:"rise_blocks_s2"`
	// DragS slows each: it keeps e^(-drag_s × seconds) of its speed.
	DragS  float64    `json:"drag_s"`
	LifeMS [2]float64 `json:"life_ms"` // how long each lasts, least and most
	// SizeBlocks, Alpha and Colour change over each one's life: 2 to 4
	// stops, evenly spaced from its start to its end. A size is across
	// (a ring's radius); an alpha from 0 to 1; a colour #RRGGBB. A
	// ribbon's change along it instead, from its head to its tail; a
	// decal's over its area's life, its size a share of the radius.
	SizeBlocks []float64 `json:"size_blocks"`
	Alpha      []float64 `json:"alpha"`
	Colour     []string  `json:"colour"`
	// Stretch is how long a flame or a spark is for its size (a flame
	// is this many times taller than wide), or how wide a ring_wave's
	// band is as a share of its radius.
	Stretch float64 `json:"stretch,omitempty"`
	// FlickerShare dims each by up to this share, flickering.
	FlickerShare float64 `json:"flicker_share,omitempty"`
	// SwayBlocks rocks a flame's tip to the side by this much.
	SwayBlocks float64 `json:"sway_blocks,omitempty"`
	// SpinTurnsS turns a glyph or a sparkle, the fastest, or a decal.
	SpinTurnsS float64 `json:"spin_turns_s,omitempty"`
	// PulseMS and PulseShare make a decal's opacity breathe: down by up
	// to PulseShare and back, every PulseMS.
	PulseMS    float64 `json:"pulse_ms,omitempty"`
	PulseShare float64 `json:"pulse_share,omitempty"`
}

// Side is whose an ability is: the player's or an enemy's. A player's
// effects may not use the enemies' danger orange or red.
type Side int

const (
	PlayerSide Side = iota
	EnemySide
)

// AbilityNames are the abilities the file may have, in the order the
// tools list them, with whose each is.
var AbilityNames = []string{
	"arrow",          // the Bow's arrow: draw glint, flight and hit
	"rain_of_arrows", // the Bow's skill
	"fire_bolt",      // the Fire Staff's Lantern Bolt
	"burning_ground", // the Fire Staff's skill: its cast and its flames
	"hearth_mend",    // the Ember Censer's crescent
	"ring_of_embers", // the Ember Censer's healing ring
	"weak_glow",      // the Nature Elemental's gold glow while it is weak (#340)
	"double_spark",   // the ×2 spark of a blow on its weak spot (#340)
	"bow_draw",       // the glint at the Bow's nock at a full draw (#341)
	"level_up",       // the burst of gold light on a keeper who gains a level (#367 part 4)
	// The weapon skills of levels 2 to 8 (#371 S5, docs/skills.md).
	"shield_raise",   // Raise Shield: the gold arc and the glint while the shield is up
	"shield_bang",    // Shield Bang: rings of sound round the body at the hit
	"spin_slash",     // Spin Slash: the blade's full circle at the hit
	"shield_charge",  // Shield Charge: dust and sparks along the dash
	"leap_back",      // Leap Back: dust where the feet leave and land
	"triple_shot",    // Triple Shot: each arrow's gold-tipped trail
	"piercing_arrow", // Piercing Arrow: the long bright trail
	"snare",          // Snare Arrow: vines round a held enemy's feet
	"fire_ring",      // Fire Ring: flames round the body at the hit
	"flame_line",     // Flame Line: low flames along the strip
	"fireball",       // Fireball: the big ball of fire in flight
	"fireball_burst", // Fireball: the burst where it lands
	"meteor_fall",    // Meteor: the falling star over the cast
	"meteor",         // Meteor: the landing, then burning ground
	"warm_glow",      // Warm Glow: the warm glow at the feet
	"ember_shield",   // Ember Shield: the flash as its wards are given
	"ember_ward",     // a ward: the shell round a warded keeper, cracking at its end
	"drowsy_smoke",   // Drowsy Smoke: slow violet puffs
	"rekindle",       // Rekindle: the burst and the rising sparks
	// The gather of each weapon's skills (#479): a little light at the hand
	// while the body winds up.
	"gather_sword_shield",
	"gather_bow",
	"gather_fire_staff",
	"gather_ember_censer",
	"power_shot",      // the Bow's power shot (#606): the arrow's trail, thicker
	"volley",          // Volley (#606): three gold trails and a ring at the bow
	"arcane_nova",     // Arcane Nova (#606): a gold and cream ring that runs out from the body
	"sanctuary_pulse", // Sanctuary Pulse (#606): a sky and a cream ring that run out from the body
}

// abilitySides gives whose each ability is. Every ability today is the
// player's or helps the player: the weak glow is the player's gold.
var abilitySides = map[string]Side{}

func init() {
	for _, n := range AbilityNames {
		abilitySides[n] = PlayerSide
	}
}

// The kinds an ability's emitter makes.
const (
	kindMote     = "mote"
	kindFlame    = "flame"
	kindRingWave = "ring_wave"
	kindGlyph    = "glyph"
	kindRibbon   = "ribbon"
	kindDecal    = "decal"
	kindPool     = "pool" // a soft pool of light on the ground (#479)
)

var abilityKinds = []string{kindEmber, kindMote, kindSpark, kindSparkle, kindFlame, kindRingWave, kindGlyph, kindRibbon, kindDecal, kindPool}

// onGround reports whether a kind lies flat on the ground.
func onGround(kind string) bool { return kind == kindRingWave || kind == kindGlyph || kind == kindPool }

// The moments of an ability.
const (
	whenLoop      = "loop"
	whenCastStart = "cast_start"
	whenCastEnd   = "cast_end"
	whenHit       = "hit"
	whenAlways    = "always"
	whenAfter     = "after"
)

// ReadAbilities reads an abilities.json file. name is for messages.
func ReadAbilities(name string, b []byte) (AbilitiesFile, error) {
	var f AbilitiesFile
	if _, err := strictjson.Version(b, abilitiesVersion); err != nil {
		return AbilitiesFile{}, fmt.Errorf("%s: %w", name, err)
	}
	if err := strictjson.Decode(b, &f); err != nil {
		return AbilitiesFile{}, fmt.Errorf("%s: %w", name, err)
	}
	if err := f.check(); err != nil {
		return AbilitiesFile{}, fmt.Errorf("%s: %w", name, err)
	}
	return f, nil
}

// WriteAbilities writes an abilities.json file the same way every time.
func WriteAbilities(f AbilitiesFile) []byte {
	b, err := json.MarshalIndent(f, "", "  ")
	if err != nil {
		panic(err) // the file holds only numbers, strings and lists
	}
	return append(b, '\n')
}

func (f *AbilitiesFile) check() error {
	var problems []string
	say := func(format string, a ...any) { problems = append(problems, fmt.Sprintf(format, a...)) }
	q := f.Quality
	caps := []struct {
		name string
		c    AbilityCapsFile
	}{{"high", q.High}, {"low", q.Low}, {"off", q.Off}}
	for i, c := range caps {
		n := "quality." + c.name
		if c.c.MotesOnScreen < 0 || c.c.MotesOnScreen > 10000 {
			say("%s.motes_on_screen is %d: from 0 to 10000", n, c.c.MotesOnScreen)
		}
		if !(c.c.RateShare >= 0 && c.c.RateShare <= 1) {
			say("%s.rate_share is %v: from 0 to 1", n, c.c.RateShare)
		}
		if i > 0 && (c.c.MotesOnScreen > caps[i-1].c.MotesOnScreen || c.c.RateShare > caps[i-1].c.RateShare ||
			(c.c.Glow && !caps[i-1].c.Glow) || (c.c.Decals && !caps[i-1].c.Decals)) {
			say("quality.%s keeps more than quality.%s", c.name, caps[i-1].name)
		}
	}
	r := f.ReducedMotion
	for _, s := range []struct {
		name string
		v    float64
	}{{"rate_share", r.RateShare}, {"flicker_share", r.FlickerShare}, {"sway_share", r.SwayShare}} {
		if !(s.v >= 0 && s.v <= 1) {
			say("reduced_motion.%s is %v: from 0 to 1", s.name, s.v)
		}
	}
	for name := range f.Abilities {
		if _, known := abilitySides[name]; !known {
			say("abilities has %q: the abilities are %s", name, strings.Join(AbilityNames, ", "))
		}
	}
	problems = append(problems, checkBoneEffects(f)...)
	return joined(append(problems, checkAbilities(f.Abilities)...))
}

// joined gives the problems as one error, or nil for none.
func joined(problems []string) error {
	if len(problems) == 0 {
		return nil
	}
	sort.Strings(problems)
	return errors.New(strings.Join(problems, "; "))
}

// checkAbilities checks the emitters of abilities. One that abilitySides does
// not have is the player's.
func checkAbilities(abilities map[string]AbilityFile) []string {
	var problems []string
	for name, a := range abilities {
		problems = append(problems, checkEffect("abilities."+name, a, abilitySides[name])...)
	}
	return problems
}

// checkEffect checks one effect, named n in messages, of a side.
func checkEffect(n string, a AbilityFile, side Side) []string {
	var problems []string
	say := func(format string, a ...any) { problems = append(problems, fmt.Sprintf(format, a...)) }
	if len(a.Emitters) > 16 {
		say("%s has %d emitters: at most 16", n, len(a.Emitters))
	}
	if a.Weapon != "" && !slices.Contains(WeaponNames, a.Weapon) {
		say("%s.weapon is %q: %s", n, a.Weapon, strings.Join(WeaponNames, ", "))
	}
	if g := a.Ground; g != nil {
		n := n + ".ground"
		if g.Cubes < 1 || g.Cubes > 100 {
			say("%s.cubes is %d: from 1 to 100", n, g.Cubes)
		}
		for _, p := range []struct {
			name string
			v    [2]float64
			most float64
		}{{"area_share", g.AreaShare, 1.5}, {"out_blocks_s", g.OutBlocksS, 20}, {"up_blocks_s", g.UpBlocksS, 20}} {
			if !(p.v[0] >= 0 && p.v[0] <= p.v[1] && p.v[1] <= p.most) {
				say("%s.%s is %v: the least and the most, from 0 to %v", n, p.name, p.v, p.most)
			}
		}
	}
	// The big picture is one picture: one flash and one thick trail.
	flashes, ribbons := 0, 0
	for _, e := range a.Emitters {
		if e.Flash {
			flashes++
		}
		if e.Kind == kindRibbon {
			ribbons++
		}
	}
	if flashes > 1 {
		say("%s has %d flashes: at most one", n, flashes)
	}
	if ribbons > 1 {
		say("%s has %d ribbons: at most one trail", n, ribbons)
	}
	for i := range a.Emitters {
		n := fmt.Sprintf("%s.emitters[%d]", n, i+1)
		problems = append(problems, a.Emitters[i].check(n, side)...)
		if a.Emitters[i].When != whenAfter {
			continue
		}
		switch to := a.Emitters[i].After; {
		case to < 1 || to > len(a.Emitters):
			say("%s.after is %d: one of this ability's emitters, from 1 to %d", n, to, len(a.Emitters))
		case to == i+1:
			say("%s.after is itself", n)
		case a.Emitters[to-1].When == whenAfter || a.Emitters[to-1].Kind == kindRibbon || a.Emitters[to-1].Kind == kindDecal:
			say("%s.after is %d: an emitter of motes that is not itself after another", n, to)
		}
	}
	return problems
}

// check checks one emitter, named n in messages, of an ability of a side.
func (e *AbilityEmitterFile) check(n string, side Side) []string {
	var problems []string
	say := func(format string, a ...any) { problems = append(problems, fmt.Sprintf(format, a...)) }
	amount := func(name string, v, least, most float64) {
		if !(v >= least && v <= most) {
			say("%s.%s is %v: from %v to %v", n, name, v, least, most)
		}
	}
	pair := func(name string, v [2]float64, least, most float64) {
		amount(name, v[0], least, most)
		amount(name, v[1], least, most)
		if v[0] > v[1] {
			say("%s.%s: the least is above the most", n, name)
		}
	}
	notHere := func(name string, set bool, why string) {
		if set {
			say("%s.%s: %s", n, name, why)
		}
	}
	if !slices.Contains(abilityKinds, e.Kind) {
		say("%s.kind is %q: %s", n, e.Kind, strings.Join(abilityKinds, ", "))
	}
	if e.Beat != "" && !slices.Contains(BeatNames, e.Beat) {
		say("%s.beat is %q: %s", n, e.Beat, strings.Join(BeatNames, ", "))
	}
	if e.FromLevel < 0 || e.FromLevel > 10 {
		say("%s.from_level is %d: from 1 to 10", n, e.FromLevel)
	}
	if e.Flash && (beatOf(*e) != BeatHit || e.When == whenLoop) {
		say("%s.flash: only the hit flashes, once: light before it would spoil it", n)
	}
	switch e.Attach {
	case "projectile", "socket", "area":
	default:
		say("%s.attach is %q: projectile, area or socket", n, e.Attach)
	}
	if e.Attach == "area" {
		switch e.Area {
		case "circle", "ring", "cone":
		default:
			say("%s.area is %q: circle, ring or cone", n, e.Area)
		}
		if len(e.AreaShare) != 2 {
			say("%s.area_share has %d values: the least and the most", n, len(e.AreaShare))
		} else {
			pair("area_share", [2]float64(e.AreaShare), 0, 1.5)
		}
		if e.Area == "cone" {
			amount("cone_degrees", e.ConeDegrees, 1, 360)
		} else {
			notHere("cone_degrees", e.ConeDegrees != 0, "only a cone has a width")
		}
	} else {
		notHere("area", e.Area != "", "only an area attachment has one")
		notHere("area_share", e.AreaShare != nil, "only an area attachment has one")
		notHere("cone_degrees", e.ConeDegrees != 0, "only a cone has a width")
	}
	if e.Attach == "socket" {
		if e.Socket != "weapon_tip" && e.Socket != "hand" {
			say("%s.socket is %q: weapon_tip or hand", n, e.Socket)
		}
	} else {
		notHere("socket", e.Socket != "", "only a socket attachment has one")
	}
	switch {
	case e.BackBlocks == nil:
	case e.Attach != "projectile":
		say("%s.back_blocks: only a projectile's emitter starts behind it", n)
	case len(e.BackBlocks) != 2:
		say("%s.back_blocks has %d values: the least and the most", n, len(e.BackBlocks))
	default:
		pair("back_blocks", [2]float64(e.BackBlocks), 0, 16)
	}
	pairOf := func(name string, v []float64, least, most float64) {
		if v == nil {
			return
		}
		if len(v) != 2 {
			say("%s.%s has %d values: the least and the most", n, name, len(v))
			return
		}
		pair(name, [2]float64(v), least, most)
	}
	if e.Attach == "projectile" {
		pairOf("across_share", e.AcrossShare, -1, 1)
		amount("bow_blocks", e.BowBlocks, 0, 8)
	} else {
		notHere("across_share", e.AcrossShare != nil, "only a projectile's emitter is spread across it")
		notHere("bow_blocks", e.BowBlocks != 0, "only a projectile's emitter bows")
	}
	pairOf("lift_blocks", e.LiftBlocks, -16, 32)
	switch e.When {
	case whenLoop:
		amount("rate_s", e.RateS, 0.1, 1000)
		notHere("count", e.Count != 0, "a loop has a rate_s, not a count")
	case whenAlways:
		notHere("rate_s", e.RateS != 0, "always is one, as long as its area: it has no rate_s")
		notHere("count", e.Count != 0, "always is one, as long as its area: it has no count")
	case whenCastStart, whenCastEnd, whenHit, whenAfter:
		if e.Count < 1 || e.Count > 500 {
			say("%s.count is %d: from 1 to 500", n, e.Count)
		}
		notHere("rate_s", e.RateS != 0, "only a loop has a rate_s")
		if e.When == whenHit && e.Attach != "projectile" {
			say("%s.when is hit: only a projectile hits", n)
		}
	default:
		say("%s.when is %q: loop, always, cast_start, cast_end, hit or after", n, e.When)
	}
	if e.When == whenAfter {
		if e.Attach != "projectile" {
			say("%s: after starts where another's mote ends: attach projectile", n)
		}
	} else {
		notHere("after", e.After != 0, "only an emitter that fires after another names it")
	}
	switch {
	case e.Kind == kindDecal && (e.Attach != "area" || e.When != whenAlways):
		say("%s: a decal lies under an area: attach area, when always", n)
	case e.Kind != kindDecal && e.When == whenAlways:
		say("%s.when is always: only a decal is", n)
	case e.Kind == kindRibbon && (e.Attach == "area" || e.When != whenLoop):
		say("%s: a ribbon follows a projectile or a socket: when loop", n)
	}
	if e.Sprite != "" {
		switch {
		case !slices.Contains(SpriteNames, e.Sprite):
			say("%s.sprite is %q: %s", n, e.Sprite, strings.Join(SpriteNames, ", "))
		case e.Kind == kindSpark || e.Kind == kindRibbon || e.Kind == kindPool:
			say("%s.sprite: a %s is soft light, drawn with no sprite", n, e.Kind)
		}
	}
	amount("frames_s", e.FramesS, 0, 60)
	amount("glow_size", e.GlowSize, 0, 8)
	amount("glow_share", e.GlowShare, 0, 1)
	if (e.GlowSize > 0) != (e.GlowShare > 0) {
		say("%s: a glow has a glow_size of 1 or more and a glow_share above 0, or neither", n)
	} else if e.GlowSize > 0 && e.GlowSize < 1 {
		say("%s.glow_size is %v: a halo is at least as large as what it is round", n, e.GlowSize)
	}
	notHere("glow_size", e.GlowSize > 0 && e.Kind == kindDecal, "a decal has no halo")
	amount("pulse_ms", e.PulseMS, 0, 20000)
	amount("pulse_share", e.PulseShare, 0, 1)
	notHere("pulse_ms", e.PulseMS != 0 && e.Kind != kindDecal, "only a decal pulses")
	if e.Kind == kindDecal && (e.PulseMS > 0) != (e.PulseShare > 0) {
		say("%s: a pulse has a pulse_ms and a pulse_share, or neither", n)
	}
	amount("jitter_blocks", e.JitterBlocks, 0, 8)
	switch e.Aim {
	case "up", "down", "out", "back", "facing", "around":
	default:
		say("%s.aim is %q: up, down, out, back, facing or around", n, e.Aim)
	}
	amount("spread_degrees", e.SpreadDegrees, 0, 180)
	pair("speed_blocks_s", e.SpeedBlocksS, 0, 100)
	amount("rise_blocks_s2", e.RiseBlocksS2, -100, 100)
	amount("drag_s", e.DragS, 0, 100)
	pair("life_ms", e.LifeMS, 1, 20000)
	stops := func(name string, k int) bool {
		if k < 2 || k > 4 {
			say("%s.%s has %d stops: from 2 to 4", n, name, k)
			return false
		}
		return true
	}
	if stops("size_blocks", len(e.SizeBlocks)) {
		for i, v := range e.SizeBlocks {
			amount(fmt.Sprintf("size_blocks[%d]", i+1), v, 0, 16)
		}
	}
	if stops("alpha", len(e.Alpha)) {
		for i, v := range e.Alpha {
			amount(fmt.Sprintf("alpha[%d]", i+1), v, 0, 1)
		}
	}
	if stops("colour", len(e.Colour)) {
		ok := true
		for i, c := range e.Colour {
			if _, err := HexColour(c); err != nil {
				say("%s.colour[%d]: %v", n, i+1, err)
				ok = false
			}
		}
		if ok && side == PlayerSide {
			if where, c, bad := dangerInGradient(e.Colour); bad {
				say("%s.%s: a player's effect may not use the enemies' danger orange or red (%s or near it)", n, where, c)
			}
		}
	}
	switch e.Kind {
	case kindFlame, kindSpark:
		amount("stretch", e.Stretch, 1, 16)
	case kindRingWave:
		amount("stretch", e.Stretch, 0.01, 1)
	default:
		notHere("stretch", e.Stretch != 0, "only a flame, a spark or a ring_wave is stretched")
	}
	amount("flicker_share", e.FlickerShare, 0, 1)
	amount("sway_blocks", e.SwayBlocks, 0, 4)
	notHere("sway_blocks", e.SwayBlocks != 0 && e.Kind != kindFlame, "only a flame sways")
	amount("spin_turns_s", e.SpinTurnsS, 0, 10)
	notHere("spin_turns_s", e.SpinTurnsS != 0 && e.Kind != kindGlyph && e.Kind != kindSparkle && e.Kind != kindDecal, "only a glyph, a sparkle or a decal spins")
	return problems
}

// The enemies' danger colours (docs/ui.md): orange and red are theirs
// alone.
var dangerColours = []string{"#FF8A24", "#FF5A1F"}

// isDanger reports whether a colour reads as the enemies' danger orange
// or red: a strong, bright colour of a hue from red to orange. The
// player's amber gold (#D9A441, a hue of 39°) and gold (#E6B84C, 42°)
// stay outside it; orange (#FF8A24, 28°), red-orange (#FF5A1F, 16°),
// copper and red fall in it.
func isDanger(c rl.Color) bool {
	r, g, b := float64(c.R)/255, float64(c.G)/255, float64(c.B)/255
	hi, lo := math.Max(r, math.Max(g, b)), math.Min(r, math.Min(g, b))
	if hi == 0 || hi-lo < 1e-9 {
		return false // a grey has no hue
	}
	sat := (hi - lo) / hi
	var hue float64
	switch hi {
	case r:
		hue = math.Mod(60*(g-b)/(hi-lo)+360, 360)
	case g:
		hue = 60*(b-r)/(hi-lo) + 120
	default:
		hue = 60*(r-g)/(hi-lo) + 240
	}
	reddish := hue >= 340 || hue <= 33
	return reddish && sat >= 0.5 && hi >= 0.7
}

// dangerInGradient reports whether a gradient shows danger anywhere: at
// a stop, or on the way between two stops. It says where, and the danger
// colour it is nearest.
func dangerInGradient(stops []string) (where, near string, bad bool) {
	cs := make([]rl.Color, len(stops))
	for i, s := range stops {
		cs[i], _ = HexColour(s)
	}
	for i, c := range cs {
		if isDanger(c) {
			return fmt.Sprintf("colour[%d] %s", i+1, stops[i]), nearestDanger(c), true
		}
	}
	for i := 0; i+1 < len(cs); i++ {
		if c, bad := dangerBetween(cs[i], cs[i+1]); bad {
			return fmt.Sprintf("colour[%d] to colour[%d] passes through %s, which", i+1, i+2, colourHex(c)), nearestDanger(c), true
		}
	}
	return "", "", false
}

// dangerBetween reports whether the byte colours the game's straight
// gradient can show between a and b include a danger colour. Each colour
// channel changes only where its rounded value crosses a half-integer;
// checking those crossings and the intervals between them checks every
// colour the gradient can display, including a very short interval that
// fixed-step sampling could skip.
func dangerBetween(a, b rl.Color) (rl.Color, bool) {
	cuts := []float64{0, 1}
	for _, ch := range [][2]uint8{{a.R, b.R}, {a.G, b.G}, {a.B, b.B}} {
		x, y := float64(ch[0]), float64(ch[1])
		lo, hi := math.Min(x, y), math.Max(x, y)
		for n := math.Ceil(lo - 0.5); float64(n)+0.5 < hi; n++ {
			u := (float64(n) + 0.5 - x) / (y - x)
			if u > 0 && u < 1 {
				cuts = append(cuts, u)
			}
		}
	}
	sort.Float64s(cuts)
	for i, u := range cuts {
		if c := mixColour(a, b, u); isDanger(c) {
			return c, true
		}
		if i+1 < len(cuts) && cuts[i+1] > u {
			if c := mixColour(a, b, (u+cuts[i+1])/2); isDanger(c) {
				return c, true
			}
		}
	}
	return rl.Color{}, false
}

// colourHex writes a colour as #RRGGBB.
func colourHex(c rl.Color) string { return fmt.Sprintf("#%02X%02X%02X", c.R, c.G, c.B) }

// nearestDanger gives the danger colour nearest a colour.
func nearestDanger(c rl.Color) string {
	best, far := dangerColours[0], math.Inf(1)
	for _, s := range dangerColours {
		d, _ := HexColour(s)
		dr, dg, db := float64(c.R)-float64(d.R), float64(c.G)-float64(d.G), float64(c.B)-float64(d.B)
		if v := dr*dr + dg*dg + db*db; v < far {
			best, far = s, v
		}
	}
	return best
}

// mixColour mixes two colours: u 0 is a, 1 is b.
func mixColour(a, b rl.Color, u float64) rl.Color {
	return rl.NewColor(mixByte(a.R, b.R, u), mixByte(a.G, b.G, u), mixByte(a.B, b.B, u), mixByte(a.A, b.A, u))
}

// curve is values evenly spaced over a life, from its start to its end.
type curve []float64

// at gives the value at a share u of the life, from 0 to 1, straight
// between the stops.
func (c curve) at(u float64) float64 {
	switch len(c) {
	case 0:
		return 0
	case 1:
		return c[0]
	}
	u = math.Max(0, math.Min(1, u))
	x := u * float64(len(c)-1)
	i := min(int(x), len(c)-2)
	return c[i] + (c[i+1]-c[i])*(x-float64(i))
}

// gradient is colours evenly spaced over a life.
type gradient []rl.Color

// at gives the colour at a share u of the life, from 0 to 1.
func (g gradient) at(u float64) rl.Color {
	switch len(g) {
	case 0:
		return rl.Color{}
	case 1:
		return g[0]
	}
	u = math.Max(0, math.Min(1, u))
	x := u * float64(len(g)-1)
	i := min(int(x), len(g)-2)
	return mixColour(g[i], g[i+1], x-float64(i))
}

// abilityEmitter is an emitter ready to use: times in seconds, angles in
// radians, colours read.
type abilityEmitter struct {
	kind, attach, area, socket, when, aim string
	areaShare                             [2]float64
	cone, spread                          float64
	rate                                  float64 // a second
	count                                 int
	jitter                                float64
	back                                  [2]float64
	across, lift                          [2]float64
	bow                                   float64
	followers                             []*abilityEmitter // those that fire after each of its motes ends
	speed                                 [2]float64
	rise, drag                            float64
	life                                  [2]float64
	size, alpha                           curve
	colour                                gradient
	stretch, flicker, sway, spin          float64
	sprite                                string // "" for a soft streak
	frames                                int    // the sprite's frames
	framesS                               float64
	glowSize, glowShare                   float64
	pulse, pulseShare                     float64 // seconds, share
	beat                                  string
	fromLevel                             int
	flash                                 bool
}

func readyAbilityEmitter(f AbilityEmitterFile) *abilityEmitter {
	rad := math.Pi / 180
	e := &abilityEmitter{
		kind: f.Kind, attach: f.Attach, area: f.Area, socket: f.Socket, when: f.When, aim: f.Aim,
		cone: f.ConeDegrees * rad, spread: f.SpreadDegrees * rad,
		rate: f.RateS, count: f.Count, jitter: f.JitterBlocks, speed: f.SpeedBlocksS,
		rise: f.RiseBlocksS2, drag: f.DragS, life: [2]float64{f.LifeMS[0] / 1000, f.LifeMS[1] / 1000},
		size: slices.Clone(f.SizeBlocks), alpha: slices.Clone(f.Alpha),
		stretch: f.Stretch, flicker: f.FlickerShare, sway: f.SwayBlocks, spin: f.SpinTurnsS * 2 * math.Pi,
		sprite: f.Sprite, framesS: f.FramesS, glowSize: f.GlowSize, glowShare: f.GlowShare,
		pulse: f.PulseMS / 1000, pulseShare: f.PulseShare,
		beat: beatOf(f), fromLevel: f.FromLevel, flash: f.Flash,
	}
	if e.sprite == "" {
		e.sprite = defaultSprite[f.Kind]
	}
	if e.sprite != "" {
		e.frames = spriteFrames(e.sprite)
	}
	copy(e.areaShare[:], f.AreaShare)
	copy(e.back[:], f.BackBlocks)
	copy(e.across[:], f.AcrossShare)
	copy(e.lift[:], f.LiftBlocks)
	e.bow = f.BowBlocks
	for _, s := range f.Colour {
		c, _ := HexColour(s)
		e.colour = append(e.colour, c)
	}
	return e
}

// Set from abilities.json (UseAbilities).
var (
	tunedAbilities AbilitiesFile
	abilityUses    = map[string][]*abilityEmitter{}
	abilityHits    = map[string]string{} // the moment each ability's hit is, when it has no clock
	reducedMotion  bool
)

// TunedAbilities gives the abilities.json in use.
func TunedAbilities() AbilitiesFile { return tunedAbilities }

// UseAbilities puts an abilities.json in use. It must have been read
// with ReadAbilities. Effects already showing take up the new emitters
// at once; motes already made keep the look they were made with. It is
// not safe to call while effects are drawn or passed on another
// goroutine.
func UseAbilities(f AbilitiesFile) {
	tunedAbilities = f
	readyAbilities()
}

// readyAbilities makes ready the emitters of abilities.json and of each
// weapon's own file (weaponfiles.go).
func readyAbilities() {
	abilityUses = map[string][]*abilityEmitter{}
	abilityHits = map[string]string{}
	for name, a := range tunedAbilities.Abilities {
		readyAbility(name, a)
	}
	for _, f := range weaponEffects {
		for name, a := range f.Abilities {
			readyAbility(name, a.AbilityFile)
		}
	}
	readyBoneEffects()
}

func readyAbility(name string, a AbilityFile) {
	abilityUses[name] = readyEmitters(a)
	abilityHits[name] = hitMoment(a)
}

// readyEmitters makes ready an effect's emitters.
func readyEmitters(a AbilityFile) []*abilityEmitter {
	ems := make([]*abilityEmitter, len(a.Emitters))
	for i, e := range a.Emitters {
		ems[i] = readyAbilityEmitter(e)
	}
	for i, e := range a.Emitters {
		if e.When == whenAfter {
			ems[e.After-1].followers = append(ems[e.After-1].followers, ems[i])
		}
	}
	return ems
}

// hitMoment gives the moment an ability's hit is, when it has no clock.
func hitMoment(a AbilityFile) string {
	for _, e := range a.Emitters {
		if e.Attach == "projectile" && e.When != whenAfter {
			return whenHit // it hits where it stops
		}
	}
	return whenCastStart
}

// HasAbility reports whether the abilities.json in use has an effect for
// an ability.
func HasAbility(name string) bool { return len(abilityUses[name]) > 0 }

// SetReducedMotion puts the Reduced motion setting in use for the
// ability effects. It is not safe to call while effects are drawn or
// passed on another goroutine.
func SetReducedMotion(on bool) { reducedMotion = on }

// AbilityCaps are what one effects quality, with Reduced motion or not,
// allows the ability effects.
type AbilityCaps struct {
	Motes        int     // at once, every ability together, a ribbon's points too
	RateShare    float64 // of each emitter's rate and count
	Glow, Decals bool    // the halos, and the pictures on the ground
	FlickerShare float64 // of each emitter's flicker
	SwayShare    float64 // of each emitter's sway and spin
}

// AbilityCapsOf gives the caps of an effects quality, with Reduced
// motion or not.
func AbilityCapsOf(q Quality, reduced bool) AbilityCaps {
	c := tunedAbilities.Quality.High
	switch q {
	case Low:
		c = tunedAbilities.Quality.Low
	case EffectsOff:
		c = tunedAbilities.Quality.Off
	}
	out := AbilityCaps{Motes: c.MotesOnScreen, RateShare: c.RateShare, Glow: c.Glow, Decals: c.Decals, FlickerShare: 1, SwayShare: 1}
	if reduced {
		r := tunedAbilities.ReducedMotion
		out.RateShare *= r.RateShare
		out.FlickerShare, out.SwayShare = r.FlickerShare, r.SwayShare
	}
	return out
}

// BuiltInAbilities reads the abilities.json built into the program.
func BuiltInAbilities() (AbilitiesFile, error) {
	b, err := data.Effects.ReadFile("effects/abilities.json")
	if err != nil {
		return AbilitiesFile{}, err
	}
	return ReadAbilities("abilities.json", b)
}
