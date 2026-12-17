// Package fluidity reads data/movement/fluidity.json (#235): the timings,
// distances, angles and blend times that make third-person movement and
// combat feel fluid. They are the one-button combo (slash, then
// slash-back), the input buffer for the next blow, the late-recovery
// cancels, the small forward step on a blow, the upper body's aim apart
// from the legs, and the leans and settles of grounded movement.
//
// Design tunes every value here without code: the playground's -validate
// checks the file, and the game's and the playground's -data read it again
// when it changes. The format is in docs/movement.md.
//
// The reader is strict (internal/strictjson): an unknown, misspelt or
// missing field is refused with the file and the field, and every value
// has a range. The times of a blow (its hit and its end) come from its
// clip, so the file is read against the clips in use, as the blending
// file is.
//
// It does not use the graphics library.
package fluidity

import (
	"fmt"
	"io/fs"
	"math"
	"sync"
	"sync/atomic"

	"github.com/TysonLabs/emberkeep/data"
	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/strictjson"
)

// File is where the file is, in the data folder.
const File = "movement/fluidity.json"

// version is the version of fluidity.json this code reads.
const version = 1

// The clips whose times the file is checked against. SlashBack is checked
// only when the clips have it; until then the slash stands in for it.
const (
	Slash     = "slash"
	SlashBack = "slash-back"
	Slam      = "slam"
)

// Fluidity is a fluidity.json as it is read. Each name ends in its unit:
// ms, blocks, deg, deg_s (degrees a second). Times are from the start of
// the action. The struct is never changed once read; Use puts another in
// its place.
type Fluidity struct {
	Version    int        `json:"$schema_version"`
	Combo      Combo      `json:"combo"`
	Step       Step       `json:"step"`
	Cancel     Cancel     `json:"cancel"`
	Buffer     Buffer     `json:"buffer"`
	Aim        Aim        `json:"aim"`
	Locomotion Locomotion `json:"locomotion"`
}

// Combo is the one-button combo: slash, then slash-back, then slash.
type Combo struct {
	// Enabled turns the combo on. Off, every click is a slash, as before.
	Enabled bool `json:"enabled"`
	// A click from WindowStartMS to WindowEndMS of a slash (or slash-back)
	// queues the next blow of the combo, which starts at the blow's end.
	WindowStartMS float64 `json:"window_start_ms"`
	WindowEndMS   float64 `json:"window_end_ms"`
	// BufferMS is how long before the window a click is kept and counts
	// as a click at the window's start. A click before it is dropped.
	BufferMS float64 `json:"buffer_ms"`
	// CrossfadeMS is how long the body blends from one blow of the combo
	// into the next.
	CrossfadeMS float64 `json:"crossfade_ms"`
}

// Step is the small forward step a blow takes into its hit.
type Step struct {
	// How far each blow steps, in blocks. 0 is no step.
	SlashBlocks     float64 `json:"slash_blocks"`
	SlashBackBlocks float64 `json:"slash_back_blocks"`
	SlamBlocks      float64 `json:"slam_blocks"`
	// When the step starts. It ends at the blow's hit. The slash's start
	// is slash-back's too.
	SlashStartMS float64 `json:"slash_start_ms"`
	SlamStartMS  float64 `json:"slam_start_ms"`
	// MaxDropBlocks is the highest drop the step may carry the body off:
	// at a taller ledge it stops at the edge.
	MaxDropBlocks float64 `json:"max_drop_blocks"`
	// Curve is how the step's distance grows over its time: a cubic
	// Bézier from (0, 0) to (1, 1) with the handles (x1, y1) and (x2, y2),
	// written [x1, y1, x2, y2] as CSS writes cubic-bezier. The default
	// eases out: quick at first, settling into the hit.
	Curve [4]float64 `json:"curve"`
}

// Cancel is the late-recovery cancel: after the hit, a roll or a new
// movement input ends the blow early.
type Cancel struct {
	// When the window opens. It closes at the blow's end. Opening at the
	// blow's end turns the cancel off.
	SlashOpenMS float64 `json:"slash_open_ms"`
	SlamOpenMS  float64 `json:"slam_open_ms"`
	// BlendMS is how long the upper body blends from the blow to the
	// movement or Ready pose.
	BlendMS float64 `json:"blend_ms"`
}

// Buffer is how long a press is kept before it is allowed.
type Buffer struct {
	// NextBlowMS: a blow press this long before the next blow is allowed
	// is kept and starts the blow as soon as it is allowed.
	NextBlowMS float64 `json:"next_blow_ms"`
	// RollEndBufferMS would keep a blow press from this long before a
	// roll ends and start it when the roll ends. It is 0: a player cannot
	// start a blow during a roll, and presses during a roll are dropped.
	RollEndBufferMS float64 `json:"roll_end_buffer_ms"`
}

// Aim is the upper body turning toward the aim apart from the legs, in
// fighting mode in third person. Angles are yaw from the hips' facing.
type Aim struct {
	ChestMaxDeg float64 `json:"chest_max_deg"`
	// NeckMaxDeg is on top of the chest. The two together are at most 90.
	NeckMaxDeg float64 `json:"neck_max_deg"`
	// Standing still, the hips turn toward an aim more than
	// StandTurnStartDeg from them, and stop within StandTurnStopDeg.
	StandTurnStartDeg float64 `json:"stand_turn_start_deg"`
	StandTurnStopDeg  float64 `json:"stand_turn_stop_deg"`
	HipTurnDegS       float64 `json:"hip_turn_deg_s"`
	UpperTurnDegS     float64 `json:"upper_turn_deg_s"`
	// UpperSmoothMS smooths the upper body's turn, so a quick cursor move
	// does not snap the torso.
	UpperSmoothMS float64 `json:"upper_smooth_ms"`
	// BlowTurnMS is how long the body takes to face the aim when a blow
	// starts.
	BlowTurnMS float64 `json:"blow_turn_ms"`
}

// Locomotion is the leans and settles of grounded movement. They are pose
// only: they never move the body.
type Locomotion struct {
	LeanStartDeg float64 `json:"lean_start_deg"` // forward, on starting to move
	LeanStopDeg  float64 `json:"lean_stop_deg"`  // back, on stopping
	LeanSideDeg  float64 `json:"lean_side_deg"`  // to the side, on a change of direction
	// The start lean builds over LeanBuildMS and eases back over
	// LeanEaseMS once at speed; the side lean takes the same times.
	LeanBuildMS float64 `json:"lean_build_ms"`
	LeanEaseMS  float64 `json:"lean_ease_ms"`
	// The stop lean builds over StopLeanMS and settles over StopSettleMS.
	StopLeanMS   float64 `json:"stop_lean_ms"`
	StopSettleMS float64 `json:"stop_settle_ms"`
	// CombatRunLeanDeg is the forward lean of a run in fighting mode.
	CombatRunLeanDeg float64 `json:"combat_run_lean_deg"`
	LandSettleMS     float64 `json:"land_settle_ms"`
	// Out of a roll the knees bend by RollSettleKneeDeg and the body
	// rises again over RollSettleMS.
	RollSettleMS      float64 `json:"roll_settle_ms"`
	RollSettleKneeDeg float64 `json:"roll_settle_knee_deg"`
}

// The bounds of the values that have no clip to measure against.
const (
	mostStepBlocks = 2    // a step, not a dash
	mostDropBlocks = 2    // the step's highest ledge
	mostFadeMS     = 2000 // as a crossfade in blending.json
	mostHoldMS     = 300  // no player skill holds the player longer (rule 7)
	mostBufferMS   = 1000 // a press kept longer is not meant for the next blow
	mostLeanDeg    = 20
	mostSettleMS   = 1000
	mostTurnDegS   = 3600
	mostKneeDeg    = 45
	mostNeckDeg    = 40 // the neck's own range
	mostUpperDeg   = 90 // the body never twists backward
)

// Read reads a fluidity.json. name is the file's name, for messages.
// clips are the clips in use: the file is checked against the times of
// the slash, slash-back (when there is one) and the slam.
func Read(name string, b []byte, clips map[string]*pose.Action) (*Fluidity, error) {
	f, err := read(b, clips)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	return f, nil
}

func read(b []byte, clips map[string]*pose.Action) (*Fluidity, error) {
	if _, err := strictjson.Version(b, version); err != nil {
		return nil, err
	}
	var f Fluidity
	if err := strictjson.Decode(b, &f); err != nil {
		return nil, err
	}
	if err := f.check(clips); err != nil {
		return nil, err
	}
	return &f, nil
}

// blow is a blow's times, in ms from its start.
type blow struct{ hit, end float64 }

func blowOf(clips map[string]*pose.Action, name string) (blow, error) {
	a := clips[name]
	if a == nil || a.Loop || a.NoHit {
		return blow{}, fmt.Errorf("the clips have no %q blow to check against", name)
	}
	return blow{hit: ms(a.HitTime()), end: ms(a.Length())}, nil
}

// ms gives seconds in ms, to a thousandth of a ms: a clip's times are
// whole ms, and 0.66 s is not exactly 660 ms in floating point.
func ms(s float64) float64 { return math.Round(s*1e6) / 1e3 }

// check checks every value's range, and the blows' times against the
// clips. The first mistake is said, with the field.
func (f *Fluidity) check(clips map[string]*pose.Action) error {
	slash, err := blowOf(clips, Slash)
	if err != nil {
		return err
	}
	slam, err := blowOf(clips, Slam)
	if err != nil {
		return err
	}
	back := slash
	if clips[SlashBack] != nil {
		if back, err = blowOf(clips, SlashBack); err != nil {
			return err
		}
	}
	// The blows the combo and the slash's numbers apply to: the slash,
	// and slash-back.
	chain := blow{hit: math.Min(slash.hit, back.hit), end: math.Min(slash.end, back.end)}
	// The slash's cancel opens after the hit of both, and before either ends.
	chainHit := math.Max(slash.hit, back.hit)

	c := f.Combo
	s := f.Step
	k := f.Cancel
	a := f.Aim
	l := f.Locomotion
	checks := []struct {
		field   string
		v       float64
		lo, hi  float64
		explain string
	}{
		{"combo.window_start_ms", c.WindowStartMS, 0, c.WindowEndMS, "from 0 to window_end_ms"},
		{"combo.window_end_ms", c.WindowEndMS, 0, chain.end, fmt.Sprintf("at most the end of the slash and slash-back (%v)", chain.end)},
		{"combo.buffer_ms", c.BufferMS, 0, c.WindowStartMS, "from 0 to window_start_ms: the buffer starts inside the blow"},
		{"combo.crossfade_ms", c.CrossfadeMS, 0, mostFadeMS, ""},

		{"step.slash_blocks", s.SlashBlocks, 0, mostStepBlocks, ""},
		{"step.slash_back_blocks", s.SlashBackBlocks, 0, mostStepBlocks, ""},
		{"step.slam_blocks", s.SlamBlocks, 0, mostStepBlocks, ""},
		{"step.slash_start_ms", s.SlashStartMS, 0, chain.hit, fmt.Sprintf("from 0 to the hit of the slash and slash-back (%v): the step ends at the hit", chain.hit)},
		{"step.slam_start_ms", s.SlamStartMS, 0, slam.hit, fmt.Sprintf("from 0 to the slam's hit (%v): the step ends at the hit", slam.hit)},
		{"step.max_drop_blocks", s.MaxDropBlocks, 0, mostDropBlocks, ""},

		{"cancel.slash_open_ms", k.SlashOpenMS, chainHit, chain.end, fmt.Sprintf("from the hit of the slash and slash-back (%v) to their end (%v): the cancel is after the hit only", chainHit, chain.end)},
		{"cancel.slam_open_ms", k.SlamOpenMS, slam.hit, slam.end, fmt.Sprintf("from the slam's hit (%v) to its end (%v): the cancel is after the hit only", slam.hit, slam.end)},
		{"cancel.blend_ms", k.BlendMS, 0, mostFadeMS, ""},

		{"buffer.next_blow_ms", f.Buffer.NextBlowMS, 0, mostBufferMS, ""},
		{"buffer.roll_end_buffer_ms", f.Buffer.RollEndBufferMS, 0, ms(pose.RollTime), "from 0 to the roll's length"},

		{"aim.chest_max_deg", a.ChestMaxDeg, 0, mostUpperDeg, ""},
		{"aim.neck_max_deg", a.NeckMaxDeg, 0, math.Min(mostNeckDeg, mostUpperDeg-a.ChestMaxDeg), fmt.Sprintf("from 0 to %v (the neck's range), and chest_max_deg and neck_max_deg together at most %v: the body never twists backward", float64(mostNeckDeg), float64(mostUpperDeg))},
		{"aim.stand_turn_start_deg", a.StandTurnStartDeg, a.StandTurnStopDeg, 180, "from stand_turn_stop_deg to 180"},
		{"aim.stand_turn_stop_deg", a.StandTurnStopDeg, 0, 180, ""},
		{"aim.hip_turn_deg_s", a.HipTurnDegS, 1, mostTurnDegS, ""},
		{"aim.upper_turn_deg_s", a.UpperTurnDegS, 1, mostTurnDegS, ""},
		{"aim.upper_smooth_ms", a.UpperSmoothMS, 0, mostHoldMS, ""},
		{"aim.blow_turn_ms", a.BlowTurnMS, 0, mostHoldMS, "from 0 to 300: no skill holds the player longer"},

		{"locomotion.lean_start_deg", l.LeanStartDeg, 0, mostLeanDeg, ""},
		{"locomotion.lean_stop_deg", l.LeanStopDeg, 0, mostLeanDeg, ""},
		{"locomotion.lean_side_deg", l.LeanSideDeg, 0, mostLeanDeg, ""},
		{"locomotion.lean_build_ms", l.LeanBuildMS, 0, mostSettleMS, ""},
		{"locomotion.lean_ease_ms", l.LeanEaseMS, 0, mostSettleMS, ""},
		{"locomotion.stop_lean_ms", l.StopLeanMS, 0, mostSettleMS, ""},
		{"locomotion.stop_settle_ms", l.StopSettleMS, 0, mostSettleMS, ""},
		{"locomotion.combat_run_lean_deg", l.CombatRunLeanDeg, 0, mostLeanDeg, ""},
		{"locomotion.land_settle_ms", l.LandSettleMS, 0, mostSettleMS, ""},
		{"locomotion.roll_settle_ms", l.RollSettleMS, 0, mostSettleMS, ""},
		{"locomotion.roll_settle_knee_deg", l.RollSettleKneeDeg, 0, mostKneeDeg, ""},
	}
	for _, ch := range checks {
		if math.IsNaN(ch.v) || ch.v < ch.lo || ch.v > ch.hi {
			if ch.explain == "" {
				ch.explain = fmt.Sprintf("from %v to %v", ch.lo, ch.hi)
			}
			return fmt.Errorf("%s is %v: it is %s", ch.field, ch.v, ch.explain)
		}
	}
	// The curve's handles: x inside the step's time, so the curve is a
	// function of time, and y never going down, so the step never goes
	// back and never passes its distance.
	x1, y1, x2, y2 := s.Curve[0], s.Curve[1], s.Curve[2], s.Curve[3]
	inside := func(v float64) bool { return v >= 0 && v <= 1 }
	if !inside(x1) || !inside(x2) || !inside(y1) || !inside(y2) || y1 > y2 {
		return fmt.Errorf("step.curve is %v: [x1, y1, x2, y2] with each from 0 to 1, and y1 at most y2, so the step never goes back", s.Curve)
	}
	return nil
}

// BuiltIn reads the fluidity.json built into the program, against the
// clips in use.
func BuiltIn() (*Fluidity, error) {
	return BuiltInFor(pose.AllClips())
}

// BuiltInFor reads the built-in fluidity.json against a set of clips:
// those that a data folder is putting in use.
func BuiltInFor(clips map[string]*pose.Action) (*Fluidity, error) {
	b, err := fs.ReadFile(data.Movement, File)
	if err != nil {
		return nil, err
	}
	return Read(File, b, clips)
}

// MustBuiltIn is BuiltIn for a program that cannot run without it. The
// built-in file is checked by the tests.
func MustBuiltIn() *Fluidity {
	f, err := builtIn()
	if err != nil {
		panic(err)
	}
	return f
}

var builtIn = sync.OnceValues(func() (*Fluidity, error) {
	clips, err := pose.BuiltInClips()
	if err != nil {
		return nil, err
	}
	return BuiltInFor(clips)
})

var tuned atomic.Pointer[Fluidity]

// Tuned gives the values in use: those of Use, or the built-in ones.
func Tuned() *Fluidity {
	if f := tuned.Load(); f != nil {
		return f
	}
	return MustBuiltIn()
}

// Use puts values in use, as a game or the playground does when design's
// -data folder has a fluidity.json. nil goes back to the built-in ones.
func Use(f *Fluidity) { tuned.Store(f) }

// AimLimits gives the aim block as the animator and the game take it
// (pose.AimLimits).
func (f *Fluidity) AimLimits() pose.AimLimits {
	a := f.Aim
	return pose.AimLimits{
		ChestDeg: a.ChestMaxDeg, NeckDeg: a.NeckMaxDeg,
		StandStartDeg: a.StandTurnStartDeg, StandStopDeg: a.StandTurnStopDeg, HipDegS: a.HipTurnDegS,
		UpperDegS: a.UpperTurnDegS, UpperSmoothMS: a.UpperSmoothMS,
		BlowTurnMS: a.BlowTurnMS,
	}
}

// TunedAim gives the aim twist's values in use, from Tuned. The game and
// the playground give it to pose.AimFrom.
func TunedAim() pose.AimLimits { return Tuned().AimLimits() }

// Leans gives the locomotion block as the animator takes it (pose.Leans).
func (f *Fluidity) Leans() pose.Leans {
	l := f.Locomotion
	return pose.Leans{
		StartDeg: l.LeanStartDeg, StopDeg: l.LeanStopDeg, SideDeg: l.LeanSideDeg,
		BuildMS: l.LeanBuildMS, EaseMS: l.LeanEaseMS,
		StopMS: l.StopLeanMS, StopSettleMS: l.StopSettleMS,
		CombatRunDeg: l.CombatRunLeanDeg,
		LandSettleMS: l.LandSettleMS,
		RollSettleMS: l.RollSettleMS, RollKneeDeg: l.RollSettleKneeDeg,
	}
}

// TunedLeans gives the leans in use, from Tuned. The game and the
// playground give it to pose.LeansFrom, so every body takes the values a
// -data reload puts in use.
func TunedLeans() pose.Leans { return Tuned().Leans() }
