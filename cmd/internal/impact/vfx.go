package impact

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strings"

	"github.com/TysonLabs/emberkeep/data"
	"github.com/TysonLabs/emberkeep/internal/strictjson"
)

// The effect numbers that are not tuned per kind of hit, in
// data/effects/vfx.json: how fast the view's shake turns, how white a
// struck thing flashes and how fast it rocks, how high the ground flash
// and the cracks lie, how deep a crack shows, and the caps of each
// effects quality. Each name ends in its unit. See "Effect settings" in
// docs/animation.md, and issue #207.

// vfxVersion is the version of vfx.json this code reads.
const vfxVersion = 1

// VFX is the file data/effects/vfx.json.
type VFX struct {
	Version     int             `json:"$schema_version"`
	Shake       ShakeFile       `json:"shake"`
	Target      TargetLookFile  `json:"target"`
	GroundFlash GroundFlashFile `json:"ground_flash"`
	CrackDepth  CrackDepthFile  `json:"crack_depth"`
	Quality     QualityFile     `json:"quality"`
}

// ShakeFile is how fast the shaken view turns: to the side and up and
// down, in turns a second. How far and how long are per kind of hit, in
// impact.json.
type ShakeFile struct {
	SideHz float64 `json:"side_hz"`
	UpHz   float64 `json:"up_hz"`
}

// TargetLookFile is how a struck thing shows the blow. How long it
// flashes and rocks is in impact.json.
type TargetLookFile struct {
	// FlashWhiteShare is how white the flash is: 0 keeps the colour, 1
	// is pure white.
	FlashWhiteShare float64 `json:"flash_white_share"`
	// RockWobbleRadiansS is how fast the rock swings back and forth.
	RockWobbleRadiansS float64 `json:"rock_wobble_radians_s"`
}

// GroundFlashFile is where the pale flash over a blow's shape lies.
type GroundFlashFile struct {
	LiftBlocks float64 `json:"lift_blocks"` // above the ground
}

// CrackDepthFile is how deep the chip a crack stands for is, in parts of
// a block (eighths: one world part), and which picture shows it.
type CrackDepthFile struct {
	HeavyParts       int     `json:"heavy_parts"`        // a heavy hit, at the edge of its shape
	MiddleExtraParts int     `json:"middle_extra_parts"` // more for the block in the shape's middle
	DeepestParts     int     `json:"deepest_parts"`      // never deeper, however often it is hit
	Stage1MostParts  int     `json:"stage_1_most_parts"` // the first picture, up to this depth
	Stage2MostParts  int     `json:"stage_2_most_parts"` // the second, up to this; the third past it
	LiftBlocks       float64 `json:"lift_blocks"`        // above the block's top
}

// QualityFile is the caps of each effects quality below High. High is
// the numbers of impact.json as they are (debris.most, dust.most and each
// kind's pieces). The flash and the cracks show at every quality: the
// cracks stand for the chips the ground takes, which are always there.
type QualityFile struct {
	Low QualityCaps `json:"low"`
	Off QualityCaps `json:"off"`
}

// QualityCaps caps what is thrown up at one quality. Each cap only ever
// lowers the number in impact.json.
type QualityCaps struct {
	DebrisPerHitMost int `json:"debris_per_hit_most"` // pieces one hit throws up
	DebrisMost       int `json:"debris_most"`         // pieces at once
	DustMost         int `json:"dust_most"`           // puffs at once
}

// ReadVFX reads a vfx.json file. name is for messages.
func ReadVFX(name string, b []byte) (VFX, error) {
	var v VFX
	if err := strictjson.Decode(b, &v); err != nil {
		return VFX{}, fmt.Errorf("%s: %w", name, err)
	}
	if err := v.check(); err != nil {
		return VFX{}, fmt.Errorf("%s: %w", name, err)
	}
	return v, nil
}

// WriteVFX writes a vfx.json file the same way every time.
func WriteVFX(v VFX) []byte {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		panic(err) // VFX holds only numbers
	}
	return append(b, '\n')
}

func (v *VFX) check() error {
	if v.Version != vfxVersion {
		return fmt.Errorf("$schema_version %d: this game reads version %d", v.Version, vfxVersion)
	}
	var problems []string
	amount := func(name string, x, least, most float64) {
		if !(x >= least && x <= most) {
			problems = append(problems, fmt.Sprintf("%s is %v: from %v to %v", name, x, least, most))
		}
	}
	count := func(name string, x, least, most int) {
		if x < least || x > most {
			problems = append(problems, fmt.Sprintf("%s is %d: from %d to %d", name, x, least, most))
		}
	}
	amount("shake.side_hz", v.Shake.SideHz, 0, 120)
	amount("shake.up_hz", v.Shake.UpHz, 0, 120)
	amount("target.flash_white_share", v.Target.FlashWhiteShare, 0, 1)
	amount("target.rock_wobble_radians_s", v.Target.RockWobbleRadiansS, 0, 1000)
	amount("ground_flash.lift_blocks", v.GroundFlash.LiftBlocks, 0, 0.5)
	c := &v.CrackDepth
	count("crack_depth.heavy_parts", c.HeavyParts, 0, 8)
	count("crack_depth.middle_extra_parts", c.MiddleExtraParts, 0, 8)
	count("crack_depth.deepest_parts", c.DeepestParts, 1, 8)
	count("crack_depth.stage_1_most_parts", c.Stage1MostParts, 0, 8)
	count("crack_depth.stage_2_most_parts", c.Stage2MostParts, 0, 8)
	if c.HeavyParts > c.DeepestParts {
		problems = append(problems, "crack_depth.heavy_parts is above crack_depth.deepest_parts")
	}
	if c.HeavyParts+c.MiddleExtraParts > c.DeepestParts {
		problems = append(problems, "crack_depth.heavy_parts plus middle_extra_parts is above crack_depth.deepest_parts")
	}
	if c.Stage1MostParts > c.Stage2MostParts {
		problems = append(problems, "crack_depth.stage_1_most_parts is above crack_depth.stage_2_most_parts")
	}
	amount("crack_depth.lift_blocks", c.LiftBlocks, 0, 0.5)
	for _, q := range []struct {
		name string
		c    QualityCaps
	}{{"quality.low", v.Quality.Low}, {"quality.off", v.Quality.Off}} {
		count(q.name+".debris_per_hit_most", q.c.DebrisPerHitMost, 0, 1000)
		count(q.name+".debris_most", q.c.DebrisMost, 0, 1000)
		count(q.name+".dust_most", q.c.DustMost, 0, 1000)
	}
	if len(problems) > 0 {
		return errors.New(strings.Join(problems, "; "))
	}
	return nil
}

// tunedVFX is the vfx.json in use.
var tunedVFX VFX

// TunedVFX gives the vfx.json in use.
func TunedVFX() VFX { return tunedVFX }

// UseVFX puts a vfx.json in use. It must have been read with ReadVFX. It
// is not safe to call while effects are drawn or passed on another
// goroutine.
func UseVFX(v VFX) {
	tunedVFX = v
	flashLift = float32(v.GroundFlash.LiftBlocks)
	crackLift = float32(v.CrackDepth.LiftBlocks)
}

// BuiltInVFX reads the vfx.json built into the program.
func BuiltInVFX() (VFX, error) {
	b, err := data.Effects.ReadFile("effects/vfx.json")
	if err != nil {
		return VFX{}, err
	}
	return ReadVFX("vfx.json", b)
}

// Quality is how much the effects throw up: Settings, GRAPHICS,
// "Effects" in the design (vfx_destruction_v1.md, section 10). The game
// has no such setting yet and plays at High; the playground's -quality
// picks one. Lanes that add effects (#204 debris, #205 lights) cap theirs
// by it.
type Quality int

const (
	High Quality = iota // the numbers of impact.json as they are
	Low
	Off
)

// QualityNames are the qualities by name, in order.
var QualityNames = []string{"high", "low", "off"}

func (q Quality) String() string {
	if q < 0 || int(q) >= len(QualityNames) {
		return fmt.Sprintf("Quality(%d)", int(q))
	}
	return QualityNames[q]
}

// QualityNamed gives a quality by its name.
func QualityNamed(name string) (Quality, bool) {
	for i, n := range QualityNames {
		if strings.EqualFold(n, name) {
			return Quality(i), true
		}
	}
	return High, false
}

// quality is the effects quality in use.
var quality Quality

// UseQuality puts an effects quality in use. As UseVFX, it is not safe to
// call while effects are drawn or passed on another goroutine.
func UseQuality(q Quality) {
	if q < High || q > Off {
		q = High
	}
	quality = q
}

// QualityInUse gives the effects quality in use.
func QualityInUse() Quality { return quality }

// caps gives the caps of the quality in use: pieces a hit throws up,
// pieces at once and puffs at once. At High they are impact.json's.
func caps() (perHit, pieces, puffs int) {
	perHit, pieces, puffs = math.MaxInt, maxPieces, maxPuffs
	var c QualityCaps
	switch quality {
	case Low:
		c = tunedVFX.Quality.Low
	case Off:
		c = tunedVFX.Quality.Off
	default:
		return perHit, pieces, puffs
	}
	return c.DebrisPerHitMost, min(pieces, c.DebrisMost), min(puffs, c.DustMost)
}

// File is one file of data/effects: read strictly, and put in use only
// once every file read is good. Files lists them all; a lane that adds a
// file of its own (lights, carving, debris, breakables) adds it there, so
// the game's -data, the playground's -data and the built-in data read it
// the same way. See "Effect settings" in docs/animation.md.
type File struct {
	Name string // in data/effects, such as "impact.json"
	// Read reads the file and gives what puts it in use. path is for
	// messages.
	Read func(path string, b []byte) (use func(), err error)
}

// Files are the files of data/effects, in the order they are read.
var Files = []File{
	{"impact.json", func(path string, b []byte) (func(), error) {
		s, err := ReadSettings(path, b)
		return func() { Use(s) }, err
	}},
	{"vfx.json", func(path string, b []byte) (func(), error) {
		v, err := ReadVFX(path, b)
		return func() { UseVFX(v) }, err
	}},
}

// BuiltIn reads a file of data/effects built into the program.
func (f File) BuiltIn() (use func(), err error) {
	b, err := data.Effects.ReadFile("effects/" + f.Name)
	if err != nil {
		return nil, err
	}
	return f.Read(f.Name, b)
}

// UseBuiltIn puts every built-in file of data/effects in use.
func UseBuiltIn() error {
	uses := make([]func(), 0, len(Files))
	for _, f := range Files {
		use, err := f.BuiltIn()
		if err != nil {
			return err
		}
		uses = append(uses, use)
	}
	for _, use := range uses {
		use()
	}
	return nil
}
