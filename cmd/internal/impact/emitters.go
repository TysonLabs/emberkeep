package impact

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"slices"
	"sort"
	"strings"

	"github.com/TysonLabs/emberkeep/data"
	"github.com/TysonLabs/emberkeep/internal/strictjson"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// The emitters of what a hit throws up (issue #204, spec
// vfx_destruction_v1.md sections 5, 6, 9 and 10), in
// data/effects/emitters.json: for each move, the pieces of the ground,
// puffs, blades, sparks and splinters it throws; for each material, what
// it adds; the caps of each effects quality; and what is held back inside
// an enemy's telegraph. Each name ends in its unit. Design changes the
// file, not the code. See "Effect settings" in docs/animation.md.

// emittersVersion is the version of emitters.json this code reads.
const emittersVersion = 1

// EmittersFile is the file data/effects/emitters.json.
type EmittersFile struct {
	Version int `json:"$schema_version"`
	// Quality is the caps of each effects quality.
	Quality EmitterQualityFile `json:"quality"`
	// CapShrinkMS is how long a piece takes to shrink away when it is
	// the oldest and a new one comes past the cap: no piece pops.
	CapShrinkMS float64 `json:"cap_shrink_ms"`
	// Debris is how the pieces of the ground look.
	Debris DebrisLookFile `json:"debris"`
	// InTelegraph is what is held back inside an enemy's telegraph while
	// it shows, so the telegraph stays easy to read.
	InTelegraph InTelegraphFile `json:"in_telegraph"`
	// Moves are what each move throws up, by its name (MoveNames).
	Moves map[string]MoveFile `json:"moves"`
	// Materials are what each material adds to a move's hit, by name.
	Materials map[string]MaterialFile `json:"materials"`
}

// EmitterQualityFile is the caps of High, Low and Off.
type EmitterQualityFile struct {
	High QualityCapsFile `json:"high"`
	Low  QualityCapsFile `json:"low"`
	Off  QualityCapsFile `json:"off"`
}

// QualityCapsFile caps what is thrown up at one effects quality.
type QualityCapsFile struct {
	DebrisPerHit   int `json:"debris_per_hit"`   // pieces of the ground one hit throws
	DebrisOnScreen int `json:"debris_on_screen"` // pieces of the ground at once
	PuffsOnScreen  int `json:"puffs_on_screen"`  // dust puffs at once
	BitsOnScreen   int `json:"bits_on_screen"`   // sparks, grass blades and splinters at once
}

// DebrisLookFile is how a piece of the ground looks.
type DebrisLookFile struct {
	// EdgeShade is how bright a piece's edge is beside its face.
	EdgeShade float64 `json:"edge_shade"`
}

// InTelegraphFile is what is held back inside an enemy's telegraph.
type InTelegraphFile struct {
	DustOpacityMost float64 `json:"dust_opacity_most"` // a new puff there is never more opaque than this
	DebrisShare     float64 `json:"debris_share"`      // of the new pieces there, this share is kept
	Sparks          bool    `json:"sparks"`            // false: no new sparks there
	GroundFlash     bool    `json:"ground_flash"`      // false: the ground flash leaves out that ground
}

// MoveFile is what one move throws up.
type MoveFile struct {
	// AtBlocks moves where the move throws from, forward and to the right
	// of the place the game gives, along the way the move faces: the
	// swing's blade tip, or a dodge's puffs behind the feet.
	AtBlocks [2]float64 `json:"at_blocks"`
	// Extras is which column of the materials' extras the move adds:
	// swing, slam, or none.
	Extras string `json:"extras"`
	// Emitters are what the move throws, whatever the ground.
	Emitters []EmitterFile `json:"emitters"`
}

// MaterialFile is what a material adds to a hit.
type MaterialFile struct {
	// Blocks are the names of the blocks of this material. A material
	// with none (snow, metal) waits for its block.
	Blocks []string      `json:"blocks"`
	Swing  []EmitterFile `json:"swing"`
	Slam   []EmitterFile `json:"slam"`
}

// EmitterFile is one emitter: a number of one kind of thing, where they
// start, how they fly and how they look. Fields that are not of a kind
// are left out of the file.
type EmitterFile struct {
	// Kind is what it throws: debris (a cube of the ground), dust (a
	// puff), blade (a grass blade), spark (a streak drawn adding light),
	// splinter (a thin stick of wood), ember (a glowing speck that
	// cools, drawn over the telegraphs; marks.json only) or sparkle (a
	// small star that rises).
	Kind  string `json:"kind"`
	Count int    `json:"count"`
	// From is where each starts: disc, a random place between the two
	// radii about the place the move throws from; or shape, a random
	// square of the ground the move covers.
	From         string     `json:"from"`
	RadiusBlocks [2]float64 `json:"radius_blocks"`
	// Aim is the way each flies: away (from the one who struck), facing
	// (the way the move faces), back (the other way), sides (to the left
	// or the right) or around (any way).
	Aim           string  `json:"aim"`
	SpreadDegrees float64 `json:"spread_degrees"` // each side of the aim; around ignores it
	// BiasShare of them fly within BiasDegrees of the aim, the rest
	// anywhere in the spread. 0 spreads them evenly.
	BiasShare    float64    `json:"bias_share,omitempty"`
	BiasDegrees  float64    `json:"bias_degrees,omitempty"`
	OutBlocksS   [2]float64 `json:"out_blocks_s"` // outward speed, least and most
	UpBlocksS    [2]float64 `json:"up_blocks_s"`  // upward speed, least and most
	Gravity      float64    `json:"gravity_blocks_s2"`
	BounceShares []float64  `json:"bounce_shares,omitempty"` // the share of speed kept at each bounce, in turn; then it lies still
	LifeMS       [2]float64 `json:"life_ms"`                 // how long each lasts, least and most
	ShrinkMS     float64    `json:"shrink_ms,omitempty"`     // the end of its life it shrinks over, scale 1 to 0, ease-in quad
	SpinTurnsS   float64    `json:"spin_turns_s,omitempty"`  // the fastest spin
	// SizeBlocks is the size of a piece, blade, spark or splinter: across,
	// up and along. A blade and a spark are flat: their third is 0.
	SizeBlocks [3]float64 `json:"size_blocks"`
	// GrowBlocks is a puff's size at its start and its end.
	GrowBlocks [2]float64 `json:"grow_blocks,omitempty"`
	RiseBlocks float64    `json:"rise_blocks,omitempty"` // how high a puff rises over its life
	// Colour is ground (the average of the top of the block under it) or
	// a colour written as #RRGGBB.
	Colour     string  `json:"colour"`
	TailColour string  `json:"tail_colour,omitempty"` // a spark's tail
	Opacity    float64 `json:"opacity"`
	// BrightnessJitter makes each a little lighter or darker: ±this
	// share of its brightness.
	BrightnessJitter float64 `json:"brightness_jitter,omitempty"`
	FlutterDegreesS  float64 `json:"flutter_degrees_s,omitempty"` // a blade rocks back and forth this fast
	// DelayMS starts each a random time after the hit, least and most;
	// with WaveBlocksS, the further out the later, as a ring moving out.
	DelayMS     [2]float64 `json:"delay_ms,omitempty"`
	WaveBlocksS float64    `json:"wave_blocks_s,omitempty"`
}

// Move is a move that throws something up.
type Move int

const (
	MoveSwing           Move = iota // the swing's blade tip in the ground
	MoveSwingTarget                 // a swing on a creature or the dummy
	MoveSlam                        // the shield slam in the ground
	MoveSlamTarget                  // the shield slam on a creature or the dummy
	MoveSproutlingLand              // the Sproutling lands its hop
	MoveCinderhoundSkid             // the Cinderhound skids at the end of its lunge
	MoveBramblebackRoll             // the Brambleback rolls (wave 4, off for now)
	MoveDodgeStart                  // a dodge starts: puffs behind the feet
	MoveDodgeEnd                    // a dodge ends: puffs at the feet
	MoveBuildBreak                  // a block broken in Build Mode: a small puff of bits of it (#280)
	Moves                           // how many there are; keep last
)

// MoveNames are the moves' names in the file, in the order of Move.
var MoveNames = [Moves]string{"swing", "swing_target", "slam", "slam_target", "sproutling_land", "cinderhound_skid", "brambleback_roll", "dodge_start", "dodge_end", "build_break"}

func (m Move) String() string {
	if m < 0 || m >= Moves {
		return fmt.Sprintf("Move(%d)", int(m))
	}
	return MoveNames[m]
}

// The kinds of thing an emitter throws.
const (
	kindDebris   = "debris"
	kindDust     = "dust"
	kindBlade    = "blade"
	kindSpark    = "spark"
	kindSplinter = "splinter"
	kindEmber    = "ember"   // a glowing speck that rises and cools: a creature's
	kindSparkle  = "sparkle" // a small pale star that rises: a creature's defeat
)

var emitterKinds = []string{kindDebris, kindDust, kindBlade, kindSpark, kindSplinter, kindEmber, kindSparkle}

// MaterialNames are the materials the file must have.
var MaterialNames = []string{"sand", "dirt", "grass", "stone", "brick", "wood", "snow", "metal"}

// ReadEmitters reads an emitters.json file. name is for messages.
func ReadEmitters(name string, b []byte) (EmittersFile, error) {
	var f EmittersFile
	if _, err := strictjson.Version(b, emittersVersion); err != nil {
		return EmittersFile{}, fmt.Errorf("%s: %w", name, err)
	}
	if err := strictjson.Decode(b, &f); err != nil {
		return EmittersFile{}, fmt.Errorf("%s: %w", name, err)
	}
	if err := f.check(); err != nil {
		return EmittersFile{}, fmt.Errorf("%s: %w", name, err)
	}
	return f, nil
}

// WriteEmitters writes an emitters.json file the same way every time.
func WriteEmitters(f EmittersFile) []byte {
	b, err := json.MarshalIndent(f, "", "  ")
	if err != nil {
		panic(err) // the file holds only numbers, strings and lists
	}
	return append(b, '\n')
}

// blockNamed gives a block by its name, as the game names it.
func blockNamed(name string) (world.BlockID, bool) {
	for b := world.BlockID(1); b.Known(); b++ {
		if strings.EqualFold(b.String(), name) {
			return b, true
		}
	}
	return 0, false
}

func (f *EmittersFile) check() error {
	var problems []string
	say := func(format string, a ...any) { problems = append(problems, fmt.Sprintf(format, a...)) }
	count := func(name string, v, least, most int) {
		if v < least || v > most {
			say("%s is %d: from %d to %d", name, v, least, most)
		}
	}
	amount := func(name string, v, least, most float64) {
		if !(v >= least && v <= most) {
			say("%s is %v: from %v to %v", name, v, least, most)
		}
	}
	q := f.Quality
	for _, c := range []struct {
		name string
		c    QualityCapsFile
	}{{"high", q.High}, {"low", q.Low}, {"off", q.Off}} {
		n := "quality." + c.name
		count(n+".debris_per_hit", c.c.DebrisPerHit, 0, 1000)
		count(n+".debris_on_screen", c.c.DebrisOnScreen, 0, 10000)
		count(n+".puffs_on_screen", c.c.PuffsOnScreen, 0, 10000)
		count(n+".bits_on_screen", c.c.BitsOnScreen, 0, 10000)
	}
	for _, c := range []struct {
		name    string
		hi, low int
	}{
		{"debris_per_hit", q.High.DebrisPerHit, q.Low.DebrisPerHit},
		{"debris_on_screen", q.High.DebrisOnScreen, q.Low.DebrisOnScreen},
		{"puffs_on_screen", q.High.PuffsOnScreen, q.Low.PuffsOnScreen},
		{"bits_on_screen", q.High.BitsOnScreen, q.Low.BitsOnScreen},
	} {
		if c.low > c.hi {
			say("quality.low.%s is above quality.high.%s", c.name, c.name)
		}
	}
	if q.Off.DebrisOnScreen > q.Low.DebrisOnScreen || q.Off.PuffsOnScreen > q.Low.PuffsOnScreen || q.Off.BitsOnScreen > q.Low.BitsOnScreen || q.Off.DebrisPerHit > q.Low.DebrisPerHit {
		say("quality.off has a cap above quality.low's")
	}
	amount("cap_shrink_ms", f.CapShrinkMS, 1, 10000)
	amount("debris.edge_shade", f.Debris.EdgeShade, 0, 1)
	amount("in_telegraph.dust_opacity_most", f.InTelegraph.DustOpacityMost, 0, 1)
	amount("in_telegraph.debris_share", f.InTelegraph.DebrisShare, 0, 1)
	for _, name := range MoveNames {
		m, ok := f.Moves[name]
		if !ok {
			say("moves has no %q", name)
			continue
		}
		n := "moves." + name
		amount(n+".at_blocks[0]", m.AtBlocks[0], -16, 16)
		amount(n+".at_blocks[1]", m.AtBlocks[1], -16, 16)
		if m.Extras != "swing" && m.Extras != "slam" && m.Extras != "none" {
			say("%s.extras is %q: swing, slam or none", n, m.Extras)
		}
		for i := range m.Emitters {
			problems = append(problems, m.Emitters[i].check(fmt.Sprintf("%s.emitters[%d]", n, i+1))...)
		}
	}
	for name := range f.Moves {
		if !slices.Contains(MoveNames[:], name) {
			say("moves has %q: the moves are %s", name, strings.Join(MoveNames[:], ", "))
		}
	}
	owner := map[world.BlockID]string{}
	for _, name := range MaterialNames {
		m, ok := f.Materials[name]
		if !ok {
			say("materials has no %q", name)
			continue
		}
		n := "materials." + name
		for _, bn := range m.Blocks {
			b, known := blockNamed(bn)
			switch {
			case !known:
				say("%s.blocks has %q: no block has that name", n, bn)
			case owner[b] != "":
				say("%s.blocks has %q, which is already %s's", n, bn, owner[b])
			default:
				owner[b] = name
			}
		}
		for i := range m.Swing {
			problems = append(problems, m.Swing[i].check(fmt.Sprintf("%s.swing[%d]", n, i+1))...)
		}
		for i := range m.Slam {
			problems = append(problems, m.Slam[i].check(fmt.Sprintf("%s.slam[%d]", n, i+1))...)
		}
	}
	for name := range f.Materials {
		if !slices.Contains(MaterialNames, name) {
			say("materials has %q: the materials are %s", name, strings.Join(MaterialNames, ", "))
		}
	}
	if len(problems) > 0 {
		sort.Strings(problems)
		return errors.New(strings.Join(problems, "; "))
	}
	return nil
}

// check checks one emitter, named n in messages.
func (e *EmitterFile) check(n string) []string {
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
	if !slices.Contains(emitterKinds, e.Kind) {
		say("%s.kind is %q: %s", n, e.Kind, strings.Join(emitterKinds, ", "))
	}
	if e.Count < 0 || e.Count > 1000 {
		say("%s.count is %d: from 0 to 1000", n, e.Count)
	}
	if e.From != "disc" && e.From != "shape" {
		say("%s.from is %q: disc or shape", n, e.From)
	}
	pair("radius_blocks", e.RadiusBlocks, 0, 16)
	switch e.Aim {
	case "away", "facing", "back", "sides", "around":
	default:
		say("%s.aim is %q: away, facing, back, sides or around", n, e.Aim)
	}
	amount("spread_degrees", e.SpreadDegrees, 0, 180)
	amount("bias_share", e.BiasShare, 0, 1)
	amount("bias_degrees", e.BiasDegrees, 0, 180)
	pair("out_blocks_s", e.OutBlocksS, 0, 100)
	pair("up_blocks_s", e.UpBlocksS, -100, 100)
	amount("gravity_blocks_s2", e.Gravity, 0, 1000)
	if len(e.BounceShares) > 8 {
		say("%s.bounce_shares has %d: at most 8", n, len(e.BounceShares))
	}
	for i, s := range e.BounceShares {
		amount(fmt.Sprintf("bounce_shares[%d]", i+1), s, 0, 1)
	}
	pair("life_ms", e.LifeMS, 1, 60000)
	amount("shrink_ms", e.ShrinkMS, 0, e.LifeMS[0])
	amount("spin_turns_s", e.SpinTurnsS, 0, 100)
	for i, s := range e.SizeBlocks {
		amount(fmt.Sprintf("size_blocks[%d]", i+1), s, 0, 4)
	}
	switch e.Kind {
	case kindDebris, kindSplinter:
		if !(e.SizeBlocks[0] > 0 && e.SizeBlocks[1] > 0 && e.SizeBlocks[2] > 0) {
			say("%s.size_blocks: a %s has a size each way", n, e.Kind)
		}
	case kindBlade, kindSpark, kindEmber, kindSparkle:
		if !(e.SizeBlocks[0] > 0 && e.SizeBlocks[1] > 0) {
			say("%s.size_blocks: a %s has a width and a length", n, e.Kind)
		}
	case kindDust:
		if !(e.GrowBlocks[0] > 0 && e.GrowBlocks[1] > 0) {
			say("%s.grow_blocks: a puff has a size at its start and its end", n)
		}
	}
	pair("grow_blocks", e.GrowBlocks, 0, 16)
	amount("rise_blocks", e.RiseBlocks, 0, 16)
	if e.Colour != "ground" {
		if _, err := HexColour(e.Colour); err != nil {
			say("%s.colour: ground, or %v", n, err)
		}
	}
	if e.Kind == kindSpark || e.Kind == kindEmber {
		if _, err := HexColour(e.TailColour); err != nil {
			say("%s.tail_colour: %v", n, err)
		}
	} else if e.TailColour != "" {
		say("%s.tail_colour: only a spark or an ember has a tail", n)
	}
	amount("opacity", e.Opacity, 0, 1)
	amount("brightness_jitter", e.BrightnessJitter, 0, 1)
	amount("flutter_degrees_s", e.FlutterDegreesS, 0, 3600)
	pair("delay_ms", e.DelayMS, 0, 10000)
	amount("wave_blocks_s", e.WaveBlocksS, 0, 100)
	return problems
}

// emitter is an emitter ready to use: times in seconds, angles in
// radians, colours read.
type emitter struct {
	kind                 string
	count                int
	fromShape            bool
	radius               [2]float64
	aim                  string
	spread, bias, biasAt float64
	out, up              [2]float64
	gravity              float64
	bounces              []float64
	life                 [2]float64
	shrink               float64
	spin                 float64 // degrees a second, the fastest
	size                 [3]float64
	sizeJitter           float64 // each larger or smaller by up to this share (#479)
	drop                 float64 // the share of them made but not kept (#479)
	grow                 [2]float64
	rise                 float64
	ground               bool // the colour of the ground under it
	colour, tail         [3]uint8
	opacity, jitter      float64
	flutter              float64 // degrees a second
	delay                [2]float64
	wave                 float64
}

func readyEmitter(f EmitterFile) emitter {
	rad := math.Pi / 180
	e := emitter{
		kind: f.Kind, count: f.Count, fromShape: f.From == "shape", radius: f.RadiusBlocks,
		aim: f.Aim, spread: f.SpreadDegrees * rad, bias: f.BiasShare, biasAt: f.BiasDegrees * rad,
		out: f.OutBlocksS, up: f.UpBlocksS, gravity: f.Gravity, bounces: slices.Clone(f.BounceShares),
		life: [2]float64{f.LifeMS[0] / 1000, f.LifeMS[1] / 1000}, shrink: f.ShrinkMS / 1000,
		spin: f.SpinTurnsS * 360, size: f.SizeBlocks, grow: f.GrowBlocks, rise: f.RiseBlocks,
		ground: f.Colour == "ground", opacity: f.Opacity, jitter: f.BrightnessJitter,
		flutter: f.FlutterDegreesS, delay: [2]float64{f.DelayMS[0] / 1000, f.DelayMS[1] / 1000}, wave: f.WaveBlocksS,
	}
	if e.aim == "around" {
		e.spread = math.Pi
	}
	if !e.ground {
		c, _ := HexColour(f.Colour)
		e.colour = [3]uint8{c.R, c.G, c.B}
	}
	if f.TailColour != "" {
		c, _ := HexColour(f.TailColour)
		e.tail = [3]uint8{c.R, c.G, c.B}
	}
	return e
}

// moveUse is a move ready to use.
type moveUse struct {
	at       [2]float64
	extras   string
	emitters []emitter
}

// materialUse is a material ready to use.
type materialUse struct {
	name        string
	swing, slam []emitter
}

// Set from emitters.json (UseEmitters).
var (
	tunedEmitters EmittersFile
	moveUses      [Moves]moveUse
	materialOf    = map[world.BlockID]*materialUse{}
)

// TunedEmitters gives the emitters.json in use.
func TunedEmitters() EmittersFile { return tunedEmitters }

// UseEmitters puts an emitters.json in use. It must have been read with
// ReadEmitters. It is not safe to call while effects are drawn or passed
// on another goroutine.
func UseEmitters(f EmittersFile) {
	tunedEmitters = f
	ready := func(fs []EmitterFile) []emitter {
		out := make([]emitter, len(fs))
		for i, e := range fs {
			out[i] = readyEmitter(e)
		}
		return out
	}
	for m, name := range MoveNames {
		mf := f.Moves[name]
		moveUses[m] = moveUse{at: mf.AtBlocks, extras: mf.Extras, emitters: ready(mf.Emitters)}
	}
	materialOf = map[world.BlockID]*materialUse{}
	for _, name := range MaterialNames {
		mf := f.Materials[name]
		u := &materialUse{name: name, swing: ready(mf.Swing), slam: ready(mf.Slam)}
		for _, bn := range mf.Blocks {
			if b, ok := blockNamed(bn); ok {
				materialOf[b] = u
			}
		}
	}
}

// Caps are what one effects quality allows.
type Caps struct {
	DebrisPerHit, Debris, Puffs, Bits int
}

// CapsOf gives the caps of an effects quality.
func CapsOf(q Quality) Caps {
	c := tunedEmitters.Quality.High
	switch q {
	case Low:
		c = tunedEmitters.Quality.Low
	case EffectsOff:
		c = tunedEmitters.Quality.Off
	}
	return Caps{DebrisPerHit: c.DebrisPerHit, Debris: c.DebrisOnScreen, Puffs: c.PuffsOnScreen, Bits: c.BitsOnScreen}
}

// BuiltInEmitters reads the emitters.json built into the program.
func BuiltInEmitters() (EmittersFile, error) {
	b, err := data.Effects.ReadFile("effects/emitters.json")
	if err != nil {
		return EmittersFile{}, err
	}
	return ReadEmitters("emitters.json", b)
}
