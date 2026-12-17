package impact

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/glow"
	"github.com/TysonLabs/emberkeep/data"
	"github.com/TysonLabs/emberkeep/internal/strictjson"
)

// Effect settings: the numbers of how each kind of hit looks and feels, in
// data/effects/impact.json, built into the game and the playground (the
// rest are in vfx.json, vfx.go). Each name ends in its unit. The file is read strictly when the program
// starts: anything wrong stops it with a message. See "Effect settings"
// in docs/animation.md.

// settingsVersion is the version of the settings format this code reads.
const settingsVersion = 1

// Settings is the effect settings file.
type Settings struct {
	Version int        `json:"$schema_version"`
	Kinds   KindsFile  `json:"kinds"`
	Debris  DebrisFile `json:"debris"`
	Dust    DustFile   `json:"dust"`
	Flash   FlashFile  `json:"flash"`
	Cracks  CracksFile `json:"cracks"`
	Shape   ShapeFile  `json:"ground_shape"`
	Target  TargetFile `json:"target"`
	Lights  LightsFile `json:"lights"`
}

// KindsFile is how each kind of hit is felt and what it throws up.
type KindsFile struct {
	Light    KindFile `json:"light"`
	Heavy    KindFile `json:"heavy"`
	Ground   KindFile `json:"ground"`
	Stone    KindFile `json:"stone"`
	Creature KindFile `json:"creature"`
	Crystal  KindFile `json:"crystal"`
}

// All gives the kinds in the order of Kind.
func (k *KindsFile) All() [Kinds]*KindFile {
	return [Kinds]*KindFile{Light: &k.Light, Heavy: &k.Heavy, Ground: &k.Ground, Stone: &k.Stone, Creature: &k.Creature, Crystal: &k.Crystal}
}

// KindNames are the names of the kinds in the file, in the order of Kind.
var KindNames = [Kinds]string{"light", "heavy", "ground", "stone", "creature", "crystal"}

// KindFile is one kind of hit.
type KindFile struct {
	HoldMS  float64 `json:"hold_ms"`  // how long the body holds
	ShakePX float64 `json:"shake_px"` // how far the view shakes, in pixels of a 720 high screen
	ShakeMS float64 `json:"shake_ms"` // how long the shake lasts
	Pieces  int     `json:"pieces"`   // pieces of the ground thrown up
	Puffs   int     `json:"puffs"`    // puffs of dust
	FlashMS float64 `json:"flash_ms"` // how long the flash over the shape lasts; 0 for none
}

// DebrisFile is the pieces of the ground a hit throws up.
type DebrisFile struct {
	LifeMS        float64    `json:"life_ms"`
	WholeMS       float64    `json:"whole_ms"` // whole before it shrinks and fades
	Gravity       float64    `json:"gravity_blocks_s2"`
	OutBlocksS    [2]float64 `json:"out_blocks_s"` // outward speed, least and most
	UpBlocksS     [2]float64 `json:"up_blocks_s"`  // upward speed, least and most
	SpreadRadians float64    `json:"spread_radians"`
	SizesBlocks   []float64  `json:"sizes_blocks"`
	SpinTurnsS    float64    `json:"spin_turns_s"` // the fastest spin
	BounceShare   float64    `json:"bounce_share"` // of the speed kept at the one bounce
	EdgeShade     float64    `json:"edge_shade"`   // how bright a piece's edge is beside its face
	Most          int        `json:"most"`         // pieces at once; the oldest go first
}

// DustFile is the puffs of dust.
type DustFile struct {
	LifeMS       float64    `json:"life_ms"`
	RiseBlocks   float64    `json:"rise_blocks"`
	SizeBlocks   [2]float64 `json:"size_blocks"` // at the start and at the end
	SpreadBlocks float64    `json:"spread_blocks"`
	Most         int        `json:"most"`
}

// FlashFile is the pale flash over the shape on the ground.
type FlashFile struct {
	Opacity float64 `json:"opacity"` // at its start
	Colour  string  `json:"colour"`
}

// CracksFile is the cracks a hit on the ground leaves.
type CracksFile struct {
	Blocks int     `json:"blocks"` // blocks cracked, the nearest the shape's middle first
	StayMS float64 `json:"stay_ms"`
	FadeMS float64 `json:"fade_ms"` // at the end of its stay
	Most   int     `json:"most"`
}

// ShapeFile is the shape of a blow on the ground.
type ShapeFile struct {
	Colour    string  `json:"colour"`
	EdgeDark  string  `json:"edge_dark"`
	EdgePale  string  `json:"edge_pale"`
	AimFill   float64 `json:"aim_fill"`
	BlowFill  float64 `json:"blow_fill"`
	HitFill   float64 `json:"hit_fill"`
	HitGlowMS float64 `json:"hit_glow_ms"`
	HitFadeMS float64 `json:"hit_fade_ms"`
	// The flash of the pale inner line when the player releases a skill
	// (issue #167): its width, how long it holds, and how long it takes
	// to go back to the normal line.
	ReleaseLineBlocks float64 `json:"release_line_blocks"`
	ReleaseHoldMS     float64 `json:"release_hold_ms"`
	ReleaseFadeMS     float64 `json:"release_fade_ms"`
}

// TargetFile is how a thing that is hit shows it.
type TargetFile struct {
	FlashMS     float64 `json:"flash_ms"`
	RockMS      float64 `json:"rock_ms"`
	RockDegrees float64 `json:"rock_degrees"`
}

// LightsFile is the flash of light a kind of hit gives (issue #205): how
// many lights may shine at once for each effects quality, and each kind's
// light.
type LightsFile struct {
	MostByQuality MostByQualityFile `json:"most_by_quality"`
	Kinds         LightKindsFile    `json:"kinds"`
}

// MostByQualityFile is how many lights may shine at once: the oldest goes
// when another comes past it.
type MostByQualityFile struct {
	High int `json:"high"`
	Low  int `json:"low"`
	Off  int `json:"off"`
}

// LightKindsFile is the light of each kind of hit. A kind with a peak of
// 0 gives no light.
type LightKindsFile struct {
	Light    LightFile `json:"light"`
	Heavy    LightFile `json:"heavy"`
	Ground   LightFile `json:"ground"`
	Stone    LightFile `json:"stone"`
	Creature LightFile `json:"creature"`
	Crystal  LightFile `json:"crystal"`
}

// All gives the lights in the order of Kind.
func (k *LightKindsFile) All() [Kinds]*LightFile {
	return [Kinds]*LightFile{Light: &k.Light, Heavy: &k.Heavy, Ground: &k.Ground, Stone: &k.Stone, Creature: &k.Creature, Crystal: &k.Crystal}
}

// LightFile is one kind's light. It rises from 0 to its peak over
// attack_ms, stays there for hold_ms, then eases out to 0 at length_ms
// from its start.
type LightFile struct {
	Colour       string  `json:"colour"`      // at its middle
	EdgeColour   string  `json:"edge_colour"` // at its reach; the same as colour for one colour
	RadiusBlocks float64 `json:"radius_blocks"`
	LiftBlocks   float64 `json:"lift_blocks"` // above the place it is lit from
	Peak         float64 `json:"peak"`        // how much it adds to the baked light at its middle; 0 for no light
	AttackMS     float64 `json:"attack_ms"`
	HoldMS       float64 `json:"hold_ms"`
	LengthMS     float64 `json:"length_ms"`
	Ease         string  `json:"ease"` // how it goes out: linear, quad or cubic
}

// ReadSettings reads an effect settings file. name is for messages.
func ReadSettings(name string, b []byte) (Settings, error) {
	var s Settings
	if err := strictjson.Decode(b, &s); err != nil {
		return Settings{}, fmt.Errorf("%s: %w", name, err)
	}
	if err := s.check(); err != nil {
		return Settings{}, fmt.Errorf("%s: %w", name, err)
	}
	return s, nil
}

// WriteSettings writes effect settings the same way every time: the fields
// in the order of Settings, two spaces for each level.
func WriteSettings(s Settings) []byte {
	b, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		panic(err) // Settings holds only numbers and strings
	}
	return append(b, '\n')
}

// check checks every value is one the effects can use.
func (s *Settings) check() error {
	if s.Version != settingsVersion {
		return fmt.Errorf("$schema_version %d: this game reads version %d", s.Version, settingsVersion)
	}
	var problems []string
	time := func(name string, v float64) {
		if !(v >= 0) || math.IsInf(v, 0) || v > 600000 {
			problems = append(problems, fmt.Sprintf("%s is %v: a time from 0 to 600000 ms", name, v))
		}
	}
	share := func(name string, v float64) {
		if !(v >= 0 && v <= 1) {
			problems = append(problems, fmt.Sprintf("%s is %v: a share from 0 to 1", name, v))
		}
	}
	amount := func(name string, v, most float64) {
		if !(v >= 0 && v <= most) {
			problems = append(problems, fmt.Sprintf("%s is %v: from 0 to %v", name, v, most))
		}
	}
	count := func(name string, v, least, most int) {
		if v < least || v > most {
			problems = append(problems, fmt.Sprintf("%s is %d: from %d to %d", name, v, least, most))
		}
	}
	colour := func(name, v string) {
		if _, err := HexColour(v); err != nil {
			problems = append(problems, fmt.Sprintf("%s: %v", name, err))
		}
	}
	for i, f := range s.Kinds.All() {
		name := "kinds." + KindNames[i]
		time(name+".hold_ms", f.HoldMS)
		amount(name+".shake_px", f.ShakePX, 100)
		time(name+".shake_ms", f.ShakeMS)
		count(name+".pieces", f.Pieces, 0, 1000)
		count(name+".puffs", f.Puffs, 0, 1000)
		time(name+".flash_ms", f.FlashMS)
	}
	d := &s.Debris
	time("debris.life_ms", d.LifeMS)
	time("debris.whole_ms", d.WholeMS)
	if !(d.LifeMS > d.WholeMS) {
		problems = append(problems, "debris.life_ms is not longer than debris.whole_ms")
	}
	amount("debris.gravity_blocks_s2", d.Gravity, 1000)
	for _, r := range []struct {
		name string
		v    [2]float64
	}{{"debris.out_blocks_s", d.OutBlocksS}, {"debris.up_blocks_s", d.UpBlocksS}} {
		amount(r.name, r.v[0], 100)
		amount(r.name, r.v[1], 100)
		if r.v[0] > r.v[1] {
			problems = append(problems, r.name+": the least is above the most")
		}
	}
	amount("debris.spread_radians", d.SpreadRadians, math.Pi)
	if len(d.SizesBlocks) == 0 {
		problems = append(problems, "debris.sizes_blocks has no sizes")
	}
	for _, v := range d.SizesBlocks {
		if !(v > 0 && v <= 1) {
			problems = append(problems, fmt.Sprintf("debris.sizes_blocks has %v: a size above 0, at most a block", v))
		}
	}
	amount("debris.spin_turns_s", d.SpinTurnsS, 100)
	share("debris.bounce_share", d.BounceShare)
	share("debris.edge_shade", d.EdgeShade)
	count("debris.most", d.Most, 1, 1000)
	time("dust.life_ms", s.Dust.LifeMS)
	if !(s.Dust.LifeMS > 0) {
		problems = append(problems, "dust.life_ms is 0: a puff lasts some time")
	}
	amount("dust.rise_blocks", s.Dust.RiseBlocks, 10)
	for _, v := range s.Dust.SizeBlocks {
		if !(v > 0 && v <= 10) {
			problems = append(problems, fmt.Sprintf("dust.size_blocks has %v: a size above 0, at most 10 blocks", v))
		}
	}
	amount("dust.spread_blocks", s.Dust.SpreadBlocks, 10)
	count("dust.most", s.Dust.Most, 1, 1000)
	share("flash.opacity", s.Flash.Opacity)
	colour("flash.colour", s.Flash.Colour)
	count("cracks.blocks", s.Cracks.Blocks, 0, 64)
	time("cracks.stay_ms", s.Cracks.StayMS)
	time("cracks.fade_ms", s.Cracks.FadeMS)
	if !(s.Cracks.StayMS > s.Cracks.FadeMS) {
		problems = append(problems, "cracks.stay_ms is not longer than cracks.fade_ms")
	}
	count("cracks.most", s.Cracks.Most, 1, 1000)
	colour("ground_shape.colour", s.Shape.Colour)
	colour("ground_shape.edge_dark", s.Shape.EdgeDark)
	colour("ground_shape.edge_pale", s.Shape.EdgePale)
	share("ground_shape.aim_fill", s.Shape.AimFill)
	share("ground_shape.blow_fill", s.Shape.BlowFill)
	share("ground_shape.hit_fill", s.Shape.HitFill)
	time("ground_shape.hit_glow_ms", s.Shape.HitGlowMS)
	time("ground_shape.hit_fade_ms", s.Shape.HitFadeMS)
	if v := s.Shape.ReleaseLineBlocks; !(v > 0 && v <= Step/2) {
		problems = append(problems, fmt.Sprintf("ground_shape.release_line_blocks is %v: a width above 0, at most %v block", v, Step/2))
	}
	time("ground_shape.release_hold_ms", s.Shape.ReleaseHoldMS)
	time("ground_shape.release_fade_ms", s.Shape.ReleaseFadeMS)
	time("target.flash_ms", s.Target.FlashMS)
	time("target.rock_ms", s.Target.RockMS)
	if !(s.Target.RockMS > 0) {
		problems = append(problems, "target.rock_ms is 0: the rock lasts some time")
	}
	amount("target.rock_degrees", s.Target.RockDegrees, 90)
	m := s.Lights.MostByQuality
	count("lights.most_by_quality.high", m.High, 0, glow.Most)
	count("lights.most_by_quality.low", m.Low, 0, m.High)
	count("lights.most_by_quality.off", m.Off, 0, m.Low)
	for i, l := range s.Lights.Kinds.All() {
		name := "lights.kinds." + KindNames[i]
		colour(name+".colour", l.Colour)
		colour(name+".edge_colour", l.EdgeColour)
		amount(name+".peak", l.Peak, 4)
		amount(name+".lift_blocks", l.LiftBlocks, 10)
		time(name+".attack_ms", l.AttackMS)
		time(name+".hold_ms", l.HoldMS)
		time(name+".length_ms", l.LengthMS)
		if _, ok := eases[l.Ease]; !ok {
			problems = append(problems, fmt.Sprintf("%s.ease is %q: linear, quad or cubic", name, l.Ease))
		}
		if l.Peak == 0 {
			continue // no light: its reach and times are not used
		}
		if !(l.RadiusBlocks > 0 && l.RadiusBlocks <= 32) {
			problems = append(problems, fmt.Sprintf("%s.radius_blocks is %v: above 0, at most 32", name, l.RadiusBlocks))
		}
		if !(l.LengthMS > l.AttackMS+l.HoldMS) {
			problems = append(problems, name+".length_ms is not longer than attack_ms and hold_ms together")
		}
	}
	if len(problems) > 0 {
		return errors.New(strings.Join(problems, "; "))
	}
	return nil
}

// HexColour reads a colour written as #RRGGBB.
func HexColour(s string) (rl.Color, error) {
	if len(s) != 7 || s[0] != '#' {
		return rl.Color{}, fmt.Errorf("%q is not a colour written as #RRGGBB", s)
	}
	v, err := strconv.ParseUint(s[1:], 16, 32)
	if err != nil {
		return rl.Color{}, fmt.Errorf("%q is not a colour written as #RRGGBB", s)
	}
	return rl.NewColor(uint8(v>>16), uint8(v>>8), uint8(v), 255), nil
}

// tuned are the settings in use.
var tuned Settings

// Tuned gives the settings in use.
func Tuned() Settings { return tuned }

// Use puts settings in use. They must have been read with ReadSettings.
// It is not safe to call while effects are drawn or passed on another
// goroutine.
func Use(s Settings) {
	tuned = s
	ms := func(v float64) float64 { return v / 1000 }
	for k, f := range s.Kinds.All() {
		Feels[k] = Feel{Hold: ms(f.HoldMS), Shake: f.ShakePX, Last: ms(f.ShakeMS)}
		Throws[k] = Throw{Pieces: f.Pieces, Puffs: f.Puffs, Flash: ms(f.FlashMS)}
	}
	useLights(s.Lights)
	debrisLife, debrisWhole, debrisFall = ms(s.Debris.LifeMS), ms(s.Debris.WholeMS), s.Debris.Gravity
	debrisSpin = s.Debris.SpinTurnsS * 2 * math.Pi
	maxPieces, maxPuffs = s.Debris.Most, s.Dust.Most
	PuffLife, puffRise = ms(s.Dust.LifeMS), s.Dust.RiseBlocks
	flashShare, pieceEdge = s.Flash.Opacity, s.Debris.EdgeShade
	crackBlocks, crackHold, crackFade, maxCracks = s.Cracks.Blocks, ms(s.Cracks.StayMS), ms(s.Cracks.FadeMS), s.Cracks.Most
	Friendly, _ = HexColour(s.Shape.Colour)
	EdgeDark, _ = HexColour(s.Shape.EdgeDark)
	EdgePale, _ = HexColour(s.Shape.EdgePale)
	flashColour, _ = HexColour(s.Flash.Colour)
	AimFill, BlowFill, HitFill = s.Shape.AimFill, s.Shape.BlowFill, s.Shape.HitFill
	HitGlow, HitFade = ms(s.Shape.HitGlowMS), ms(s.Shape.HitFadeMS)
	ReleaseLine = float32(s.Shape.ReleaseLineBlocks)
	ReleaseHold, ReleaseFade = ms(s.Shape.ReleaseHoldMS), ms(s.Shape.ReleaseFadeMS)
	HitFlash, DummyRock, dummyLean = ms(s.Target.FlashMS), ms(s.Target.RockMS), s.Target.RockDegrees
}

// BuiltInSettings reads the effect settings built into the program.
func BuiltInSettings() (Settings, error) {
	b, err := data.Effects.ReadFile("effects/impact.json")
	if err != nil {
		return Settings{}, err
	}
	return ReadSettings("impact.json", b)
}

func init() {
	if err := UseBuiltIn(); err != nil {
		panic("emberkeep: the built-in effect settings: " + err.Error())
	}
}
