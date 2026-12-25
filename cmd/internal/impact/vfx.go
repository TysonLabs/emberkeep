package impact

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/TysonLabs/emberkeep/data"
	"github.com/TysonLabs/emberkeep/internal/carve"
	"github.com/TysonLabs/emberkeep/internal/strictjson"
)

// The effect numbers that are not tuned per kind of hit, in
// data/effects/vfx.json: how fast the view's shake turns, how white a
// struck thing flashes and how fast it rocks, how high the ground flash
// lies, how high the marks on the ground lie, and the pop of a block
// placed in Build Mode. The caps of each effects
// quality are in emitters.json. Each name ends in its unit. See "Effect settings" in
// docs/animation.md, and issue #207.

// vfxVersion is the version of vfx.json this code reads.
// Version 2 (#204) moved the caps of each effects quality to
// emitters.json. Version 3 (#203) dropped crack_depth, as the ground
// really carves (data/effects/carve.json); its lift_blocks, which the
// crack ring and the scorch lie at, is decals.lift_blocks.
const vfxVersion = 3

// VFX is the file data/effects/vfx.json.
type VFX struct {
	Version     int             `json:"$schema_version"`
	Shake       ShakeFile       `json:"shake"`
	Target      TargetLookFile  `json:"target"`
	GroundFlash GroundFlashFile `json:"ground_flash"`
	Decals      DecalsFile      `json:"decals"`
	BuildPop    BuildPopFile    `json:"build_pop"`
}

// BuildPopFile is the pop of a block placed in Build Mode (#280, decision
// 5): the placed blocks grow from StartScale of their size to their whole
// size over GrowMS, about the middle of what was placed. Reduced motion
// shows no pop. A GrowMS of 0 shows none either.
type BuildPopFile struct {
	StartScale float64 `json:"start_scale"` // the share of their size the blocks start at
	GrowMS     float64 `json:"grow_ms"`     // how long they take to grow to their whole size
}

// DecalsFile is where the marks on the ground lie: the crack ring and the
// scorch (marks.json).
type DecalsFile struct {
	LiftBlocks float64 `json:"lift_blocks"` // above the ground under them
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

// ReadVFX reads a vfx.json file. name is for messages.
func ReadVFX(name string, b []byte) (VFX, error) {
	var v VFX
	if _, err := strictjson.Version(b, vfxVersion); err != nil {
		return VFX{}, fmt.Errorf("%s: %w", name, err)
	}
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
	var problems []string
	amount := func(name string, x, least, most float64) {
		if !(x >= least && x <= most) {
			problems = append(problems, fmt.Sprintf("%s is %v: from %v to %v", name, x, least, most))
		}
	}
	amount("shake.side_hz", v.Shake.SideHz, 0, 120)
	amount("shake.up_hz", v.Shake.UpHz, 0, 120)
	amount("target.flash_white_share", v.Target.FlashWhiteShare, 0, 1)
	amount("target.rock_wobble_radians_s", v.Target.RockWobbleRadiansS, 0, 1000)
	amount("ground_flash.lift_blocks", v.GroundFlash.LiftBlocks, 0, 0.5)
	amount("decals.lift_blocks", v.Decals.LiftBlocks, 0, 0.5)
	amount("build_pop.start_scale", v.BuildPop.StartScale, 0.5, 1)
	amount("build_pop.grow_ms", v.BuildPop.GrowMS, 0, 500)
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
	decalLift = float32(v.Decals.LiftBlocks)
}

// BuiltInVFX reads the vfx.json built into the program.
func BuiltInVFX() (VFX, error) {
	b, err := data.Effects.ReadFile("effects/vfx.json")
	if err != nil {
		return VFX{}, err
	}
	return ReadVFX("vfx.json", b)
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
	{"emitters.json", func(path string, b []byte) (func(), error) {
		f, err := ReadEmitters(path, b)
		return func() { UseEmitters(f) }, err
	}},
	{"marks.json", func(path string, b []byte) (func(), error) {
		f, err := ReadMarks(path, b)
		return func() { UseMarks(f) }, err
	}},
	{"feel.json", func(path string, b []byte) (func(), error) {
		f, err := ReadWeaponFeel(path, b)
		return func() { UseWeaponFeel(f) }, err
	}},
	{"carve.json", func(path string, b []byte) (func(), error) {
		r, err := carve.Read(path, b)
		return func() { carve.Use(r) }, err
	}},
	{"beats.json", func(path string, b []byte) (func(), error) {
		f, err := ReadBeats(path, b)
		return func() { UseBeats(f) }, err
	}},
	{"abilities.json", func(path string, b []byte) (func(), error) {
		f, err := ReadAbilities(path, b)
		return func() { UseAbilities(f) }, err
	}},
	{"loot.json", func(path string, b []byte) (func(), error) {
		f, err := ReadLoot(path, b)
		return func() { UseLoot(f) }, err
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
