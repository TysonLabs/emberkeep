// Package fluidity reads data/movement/fluidity.json (#235): the timings,
// distances, angles and blend times that make third-person movement and
// combat feel fluid. They are the one-button combo (slash down, slash up,
// then the shield finisher, #243) and the finisher's balance, the input
// buffer for the next blow, the late-recovery cancels, the small forward
// step on a blow, the upper body's aim apart from the legs, the leans
// and settles of grounded movement, and the slower walk while a blow
// plays (#339).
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

// The clips whose times the file is checked against: the slash, the
// combo and the combo broken after its second hit (#243), and the slam.
const (
	Slash      = "slash"
	ComboClip  = "combo"
	BrokenClip = "combo-broken"
	Slam       = "slam"
)

// The steps of the one-button combo (#243), in the order the attack
// button chains them.
const (
	StepSlash     = 0 // slash down
	StepSlashBack = 1 // slash up
	StepFinisher  = 2 // the shield finisher
	Steps         = 3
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
	Finisher   Finisher   `json:"finisher"`
	Relaxed    Relaxed    `json:"relaxed"`
	Attack     Attack     `json:"attack"`
	Roll       Roll       `json:"roll"`
	JumpCrit   JumpCrit   `json:"jump_crit"`
	Block      Block      `json:"block"`
}

// Block is the shield held up with the right mouse button, and the Perfect
// Parry (#635). The server judges both.
type Block struct {
	// HarmShare is the share of a hit's harm that gets through, for a hit
	// from within ArcDeg of the way the keeper faces.
	HarmShare float64 `json:"harm_share"`
	ArcDeg    float64 `json:"arc_deg"`
	// MoveShare is the share of its speed the body keeps behind the shield.
	MoveShare float64 `json:"move_share"`
	// ParryMS is how long before a melee blow lands the shield may have gone
	// up to parry it. A press sooner than ParryRestMS after the last one only
	// blocks.
	ParryMS     float64 `json:"parry_ms"`
	ParryRestMS float64 `json:"parry_rest_ms"`
	// ReelMS is how long a common creature reels from a parry. CounterMS is
	// how long the keeper's next blow then stays a counter, which does
	// CounterHarmFactor times the harm.
	ReelMS            float64 `json:"reel_ms"`
	CounterMS         float64 `json:"counter_ms"`
	CounterHarmFactor float64 `json:"counter_harm_factor"`
}

// Roll is what a dodge roll does for the keeper besides moving them (#635).
// The server judges it.
type Roll struct {
	// From UntouchableStartMS of the roll, for UntouchableMS, no attack of
	// a creature touches the keeper. It is the middle of the roll only: its
	// start and its end are open. 0 for UntouchableMS turns it off.
	UntouchableStartMS float64 `json:"untouchable_start_ms"`
	UntouchableMS      float64 `json:"untouchable_ms"`
}

// JumpCrit is a melee hit while the keeper falls from a jump (#635).
type JumpCrit struct {
	// HarmFactor is times the harm of the hit. 1 turns it off.
	HarmFactor float64 `json:"harm_factor"`
}

// Attack is how the body moves while it attacks (#339).
type Attack struct {
	// MoveShare is the share of its speed the body keeps while an attack
	// clip plays (a blow, a shot or a cast, a skill's too): walking,
	// sprinting and in the air. A dodge roll and swimming are not slowed, and the full
	// speed comes back when the clip ends. 1 turns the slow off.
	MoveShare float64 `json:"move_share"`
}

// Combo is the one-button combo (#243): slash down, slash up, then the
// shield finisher, as one motion on one clock. Its steps start StepMS
// apart; the times of a step's window and split are from its start.
type Combo struct {
	// Enabled turns the combo on. Off, every click is a slash, as before.
	Enabled bool `json:"enabled"`
	// A click from WindowStartMS to WindowEndMS of a step (slash down or
	// slash up) continues the combo into the next step.
	WindowStartMS float64 `json:"window_start_ms"`
	WindowEndMS   float64 `json:"window_end_ms"`
	// BufferMS is how long before the window a click is kept and counts
	// as a click at the window's start. A click before it is dropped.
	BufferMS float64 `json:"buffer_ms"`
	// CrossfadeMS is how long the body blends from where it is into the
	// combo, for a click after the split.
	CrossfadeMS float64 `json:"crossfade_ms"`
	// SplitMS is where the clips part: up to it, the combo, the slash (and
	// the combo broken after hit 2, a step on) are the same, so a click by
	// it continues the combo as authored, with no blend.
	SplitMS float64 `json:"split_ms"`
	// StepMS is how far apart the steps start: slash up at StepMS, the
	// finisher at twice it.
	StepMS float64 `json:"step_ms"`
	// The hits of slash up and the finisher, from the start of the combo.
	// Slash down's is the slash clip's. Each is a key of the combo clip.
	SlashBackHitMS float64 `json:"slash_back_hit_ms"`
	FinisherHitMS  float64 `json:"finisher_hit_ms"`
}

// Finisher is the shield finisher's balance (#243): the combo's third
// step, a lighter shield smack than the Shield slam skill. It has no
// cooldown.
type Finisher struct {
	Damage int `json:"damage"`
	// The ground it hits: a rectangle in front, as the slam's.
	LengthBlocks float64 `json:"length_blocks"`
	WidthBlocks  float64 `json:"width_blocks"`
	// Not used: the combo is locked and has neither until Design decides
	// (#606). Other pushes are internal/knockback's.
	KnockbackBlocks float64 `json:"knockback_blocks"`
	StaggerMS       float64 `json:"stagger_ms"`
}

// Step is the small forward step a blow takes into its hit.
type Step struct {
	// How far each blow steps, in blocks. 0 is no step.
	SlashBlocks     float64 `json:"slash_blocks"`
	SlashBackBlocks float64 `json:"slash_back_blocks"`
	SlamBlocks      float64 `json:"slam_blocks"`
	FinisherBlocks  float64 `json:"finisher_blocks"`
	// When the step starts. It ends at the blow's hit. The slash's start
	// is from the start of its step, so it is slash up's too. The
	// finisher's is from the start of the combo.
	SlashStartMS    float64 `json:"slash_start_ms"`
	SlamStartMS     float64 `json:"slam_start_ms"`
	FinisherStartMS float64 `json:"finisher_start_ms"`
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
	// blow's end turns the cancel off. The slash's is from the start of
	// its step, so it is slash up's too; the finisher's is from the start
	// of the combo.
	SlashOpenMS    float64 `json:"slash_open_ms"`
	SlamOpenMS     float64 `json:"slam_open_ms"`
	FinisherOpenMS float64 `json:"finisher_open_ms"`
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

// Relaxed is the open world's relaxed idle and run (#270): the breath
// of the stand, the way the hands carry the weapon and the shield in
// Fighting Mode, and how a blow comes up into the Ready guard and back
// down. Third person only.
type Relaxed struct {
	// One breath takes BreathMS. A full breath lifts each shoulder by
	// BreathShoulderDeg, tips the chest back by BreathChestDeg (the head
	// stays level) and opens the arms by BreathArmDeg; the out-breath
	// takes them as far the other way.
	BreathMS          float64 `json:"breath_ms"`
	BreathShoulderDeg float64 `json:"breath_shoulder_deg"`
	BreathChestDeg    float64 `json:"breath_chest_deg"`
	BreathArmDeg      float64 `json:"breath_arm_deg"`
	// BladeDropDeg turns the weapon down in the fist from the way the
	// stand holds it, so it hangs down and back. BladeSteady is the share
	// of the arm's swing the fist takes back, 0 to 1: 1 keeps the blade's
	// angle through the run.
	BladeDropDeg float64 `json:"blade_drop_deg"`
	BladeSteady  float64 `json:"blade_steady"`
	// WeaponOutDeg and ShieldOutDeg open each arm out from the side, so
	// what it holds clears the leg; ShieldTurnDeg turns the shield to
	// face out from the body.
	WeaponOutDeg  float64 `json:"weapon_out_deg"`
	ShieldOutDeg  float64 `json:"shield_out_deg"`
	ShieldTurnDeg float64 `json:"shield_turn_deg"`
	// A blow comes up from the relaxed pose into the Ready guard over
	// BlowInMS, the guard stays BlowHoldMS after the blow, and the arms
	// go back down over BlowOutMS.
	BlowInMS   float64 `json:"blow_in_ms"`
	BlowHoldMS float64 `json:"blow_hold_ms"`
	BlowOutMS  float64 `json:"blow_out_ms"`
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
	mostDamage     = 100
	mostShapeBlks  = 12 // the finisher's ground: the slam's is 6 long
	mostPushBlocks = 4
	mostStaggerMS  = 2000
	// The relaxed rest's: a breath from a pant to a slow sigh, and small
	// enough to read as breathing, not a bounce; the weapon's turn in the
	// fist within the Wrist joint's range; an arm opened no further than
	// the stand's own reach; a shield turned at most edge on.
	leastBreathMS  = 1000
	mostBreathMS   = 10000
	mostBreathDeg  = 6
	mostDropDeg    = 180
	mostArmOutDeg  = 30
	mostShieldTurn = 90
	// The open start and end of a dodge roll (#635), in ms: a roll is never
	// untouchable from end to end.
	leastRollOpen = 50
	mostCritHarm  = 2 // of a jump crit
	// The attack slow (#339): design tunes it from 40% to 50%; 1 is off.
	leastMoveShare = 0.4
)

// Read reads a fluidity.json. name is the file's name, for messages.
// clips are the clips in use: the file is checked against the times of
// the slash, the combo, the combo broken after hit 2 and the slam.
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
	combo, err := blowOf(clips, ComboClip)
	if err != nil {
		return err
	}
	broken, err := blowOf(clips, BrokenClip)
	if err != nil {
		return err
	}
	// The combo is one clock: its first hit is the slash's, and it is the
	// same as the slash up to the first split, and as the combo broken
	// after hit 2 up to the second (#243).
	if combo.hit != slash.hit || broken.hit != slash.hit {
		return fmt.Errorf("the combo's clips hit first at %v ms (%s) and %v ms (%s): both must be the slash's %v ms", combo.hit, ComboClip, broken.hit, BrokenClip, slash.hit)
	}
	sameSlash := ms(pose.SameUntil(clips[ComboClip], clips[Slash]))
	sameBroken := ms(pose.SameUntil(clips[ComboClip], clips[BrokenClip]))

	c := f.Combo
	s := f.Step
	k := f.Cancel
	a := f.Aim
	l := f.Locomotion
	fin := f.Finisher
	r := f.Relaxed
	hit2 := c.SlashBackHitMS - c.StepMS // slash up's hit, from its step's start
	checks := []struct {
		field   string
		v       float64
		lo, hi  float64
		explain string
	}{
		{"combo.split_ms", c.SplitMS, 0, math.Min(sameSlash, sameBroken-c.StepMS), fmt.Sprintf("from 0 to where the clips part: the combo and the slash are the same up to %v ms, and the combo and the combo broken after hit 2 up to %v ms, which is step_ms (%v) and %v", sameSlash, sameBroken, c.StepMS, sameBroken-c.StepMS)},
		{"combo.window_start_ms", c.WindowStartMS, 0, c.WindowEndMS, "from 0 to window_end_ms"},
		{"combo.window_end_ms", c.WindowEndMS, c.SplitMS, math.Min(slash.end, broken.end-c.StepMS), fmt.Sprintf("from split_ms to the slash's end (%v), and step_ms and it at most the end of the combo broken after hit 2 (%v)", slash.end, broken.end)},
		{"combo.buffer_ms", c.BufferMS, 0, c.WindowStartMS, "from 0 to window_start_ms: the buffer starts inside the blow"},
		{"combo.crossfade_ms", c.CrossfadeMS, 0, mostFadeMS, ""},
		{"combo.step_ms", c.StepMS, math.Max(c.SplitMS, slash.hit), slash.end, fmt.Sprintf("from split_ms and the slash's hit (%v) to the slash's end (%v): the next step starts after the split and after slash down has landed", slash.hit, slash.end)},
		{"combo.slash_back_hit_ms", c.SlashBackHitMS, c.StepMS, c.StepMS + c.SplitMS, "from step_ms to step_ms and split_ms: slash up hits before the clips part for the finisher"},
		{"combo.finisher_hit_ms", c.FinisherHitMS, 2 * c.StepMS, combo.end, fmt.Sprintf("from twice step_ms, where the finisher starts, to the combo's end (%v)", combo.end)},

		{"step.slash_blocks", s.SlashBlocks, 0, mostStepBlocks, ""},
		{"step.slash_back_blocks", s.SlashBackBlocks, 0, mostStepBlocks, ""},
		{"step.slam_blocks", s.SlamBlocks, 0, mostStepBlocks, ""},
		{"step.finisher_blocks", s.FinisherBlocks, 0, mostStepBlocks, ""},
		{"step.slash_start_ms", s.SlashStartMS, 0, math.Min(slash.hit, hit2), fmt.Sprintf("from 0 to the hit of slash down and slash up, from their step's start (%v): the step ends at the hit", math.Min(slash.hit, hit2))},
		{"step.slam_start_ms", s.SlamStartMS, 0, slam.hit, fmt.Sprintf("from 0 to the slam's hit (%v): the step ends at the hit", slam.hit)},
		{"step.finisher_start_ms", s.FinisherStartMS, 2 * c.StepMS, c.FinisherHitMS, "from the finisher's start (twice combo.step_ms) to its hit (combo.finisher_hit_ms): the step ends at the hit"},
		{"step.max_drop_blocks", s.MaxDropBlocks, 0, mostDropBlocks, ""},

		{"cancel.slash_open_ms", k.SlashOpenMS, math.Max(slash.hit, hit2), math.Min(slash.end, broken.end-c.StepMS), fmt.Sprintf("from the hit of slash down and slash up, from their step's start (%v), to the end of the slash and of the combo broken after hit 2 (%v): the cancel is after the hit only", math.Max(slash.hit, hit2), math.Min(slash.end, broken.end-c.StepMS))},
		{"cancel.slam_open_ms", k.SlamOpenMS, slam.hit, slam.end, fmt.Sprintf("from the slam's hit (%v) to its end (%v): the cancel is after the hit only", slam.hit, slam.end)},
		{"cancel.finisher_open_ms", k.FinisherOpenMS, c.FinisherHitMS, combo.end, fmt.Sprintf("from the finisher's hit (combo.finisher_hit_ms) to the combo's end (%v): the cancel is after the hit only", combo.end)},
		{"cancel.blend_ms", k.BlendMS, 0, mostFadeMS, ""},

		{"finisher.damage", float64(fin.Damage), 0, mostDamage, ""},
		{"finisher.length_blocks", fin.LengthBlocks, 0.5, mostShapeBlks, ""},
		{"finisher.width_blocks", fin.WidthBlocks, 0.5, mostShapeBlks, ""},
		{"finisher.knockback_blocks", fin.KnockbackBlocks, 0, mostPushBlocks, ""},
		{"finisher.stagger_ms", fin.StaggerMS, 0, mostStaggerMS, ""},

		{"buffer.next_blow_ms", f.Buffer.NextBlowMS, 0, mostBufferMS, ""},
		{"buffer.roll_end_buffer_ms", f.Buffer.RollEndBufferMS, 0, ms(pose.RollTime), "from 0 to the roll's length"},

		{"roll.untouchable_start_ms", f.Roll.UntouchableStartMS, leastRollOpen, ms(pose.RollTime) - leastRollOpen, "in the middle of the roll: its first and last 50 ms are open"},
		{"roll.untouchable_ms", f.Roll.UntouchableMS, 0, ms(pose.RollTime) - leastRollOpen - f.Roll.UntouchableStartMS, fmt.Sprintf("from 0, and with untouchable_start_ms at most %v: the last 50 ms of the roll are open", ms(pose.RollTime)-leastRollOpen)},
		{"jump_crit.harm_factor", f.JumpCrit.HarmFactor, 1, mostCritHarm, ""},
		{"block.harm_share", f.Block.HarmShare, 0, 1, ""},
		{"block.arc_deg", f.Block.ArcDeg, 30, 360, ""},
		{"block.move_share", f.Block.MoveShare, leastMoveShare, 1, ""},
		{"block.parry_ms", f.Block.ParryMS, 180, 220, ""},
		{"block.parry_rest_ms", f.Block.ParryRestMS, 2 * f.Block.ParryMS, 2000, "from twice parry_ms to 2000: tapping never parries all the time"},
		{"block.reel_ms", f.Block.ReelMS, 0, 2000, ""},
		{"block.counter_ms", f.Block.CounterMS, 0, 10000, ""},
		{"block.counter_harm_factor", f.Block.CounterHarmFactor, 1, mostCritHarm, ""},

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

		{"relaxed.breath_ms", r.BreathMS, leastBreathMS, mostBreathMS, ""},
		{"relaxed.breath_shoulder_deg", r.BreathShoulderDeg, 0, mostBreathDeg, ""},
		{"relaxed.breath_chest_deg", r.BreathChestDeg, 0, mostBreathDeg, ""},
		{"relaxed.breath_arm_deg", r.BreathArmDeg, 0, mostBreathDeg, ""},
		{"relaxed.blade_drop_deg", r.BladeDropDeg, 0, mostDropDeg, ""},
		{"relaxed.blade_steady", r.BladeSteady, 0, 1, ""},
		{"relaxed.weapon_out_deg", r.WeaponOutDeg, 0, mostArmOutDeg, ""},
		{"relaxed.shield_out_deg", r.ShieldOutDeg, 0, mostArmOutDeg, ""},
		{"relaxed.shield_turn_deg", r.ShieldTurnDeg, -mostShieldTurn, mostShieldTurn, ""},
		{"relaxed.blow_in_ms", r.BlowInMS, 0, mostFadeMS, ""},
		{"relaxed.blow_hold_ms", r.BlowHoldMS, 0, mostFadeMS, ""},
		{"relaxed.blow_out_ms", r.BlowOutMS, 0, mostFadeMS, ""},

		{"attack.move_share", f.Attack.MoveShare, leastMoveShare, 1, ""},
	}
	for _, ch := range checks {
		if math.IsNaN(ch.v) || ch.v < ch.lo || ch.v > ch.hi {
			if ch.explain == "" {
				ch.explain = fmt.Sprintf("from %v to %v", ch.lo, ch.hi)
			}
			return fmt.Errorf("%s is %v: it is %s", ch.field, ch.v, ch.explain)
		}
	}
	// A hit of the combo is the moment of a key of its clip: the hit's pose is authored there.
	for _, h := range []struct {
		field string
		v     float64
	}{{"combo.slash_back_hit_ms", c.SlashBackHitMS}, {"combo.finisher_hit_ms", c.FinisherHitMS}} {
		if !pose.KeyedAt(clips[ComboClip], h.v/1000) {
			return fmt.Errorf("%s is %v: it is the moment of a key of the combo's clip (%s.json)", h.field, h.v, ComboClip)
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

// StepStartMS gives when a step of the combo starts, in ms from the
// start of the combo: as authored, StepMS apart.
func (f *Fluidity) StepStartMS(step int) float64 { return float64(step) * f.Combo.StepMS }

// SplitAtMS gives the split of a step, in ms from the start of the combo:
// a click in the step by it continues the combo as authored.
func (f *Fluidity) SplitAtMS(step int) float64 { return f.StepStartMS(step) + f.Combo.SplitMS }

// StepHitMS gives when a step of the combo hits, in ms from the start of
// the combo: slash down at the slash clip's hit, slash up and the
// finisher at theirs.
func (f *Fluidity) StepHitMS(step int) float64 {
	switch step {
	case StepSlash:
		return ms(pose.Slash.HitTime())
	case StepSlashBack:
		return f.Combo.SlashBackHitMS
	}
	return f.Combo.FinisherHitMS
}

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

// RelaxedRest gives the relaxed block as the animator takes it
// (pose.Relaxed).
func (f *Fluidity) RelaxedRest() pose.Relaxed {
	r := f.Relaxed
	return pose.Relaxed{
		BreathMS:          r.BreathMS,
		BreathShoulderDeg: r.BreathShoulderDeg, BreathChestDeg: r.BreathChestDeg, BreathArmDeg: r.BreathArmDeg,
		BladeDropDeg: r.BladeDropDeg, BladeSteady: r.BladeSteady,
		WeaponOutDeg: r.WeaponOutDeg, ShieldOutDeg: r.ShieldOutDeg, ShieldTurnDeg: r.ShieldTurnDeg,
		BlowInMS: r.BlowInMS, BlowOutMS: r.BlowOutMS, BlowHoldMS: r.BlowHoldMS,
	}
}

// TunedRelaxed gives the relaxed rest in use, from Tuned. The game and
// the playground give it to pose.RelaxedFrom.
func TunedRelaxed() pose.Relaxed { return Tuned().RelaxedRest() }

// TunedLeans gives the leans in use, from Tuned. The game and the
// playground give it to pose.LeansFrom, so every body takes the values a
// -data reload puts in use.
func TunedLeans() pose.Leans { return Tuned().Leans() }
