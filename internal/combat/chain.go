package combat

import (
	"github.com/TysonLabs/emberkeep/internal/fluidity"
	"github.com/TysonLabs/emberkeep/internal/pose"
)

// The steps of the one-button combo (#235, #243): the basic attack's
// blows, in the order the attack button chains them. After the finisher
// the next blow is slash down again.
const (
	StepSlash     = fluidity.StepSlash     // slash down
	StepSlashBack = fluidity.StepSlashBack // slash up
	StepFinisher  = fluidity.StepFinisher  // the shield finisher
)

// NextStep gives the combo step of the basic attack's next blow: the next
// step when the press continues the combo, and slash down when it does
// not or the finisher was the last.
func NextStep(step int, chained bool) int {
	if chained && step >= StepSlash && step < StepFinisher {
		return step + 1
	}
	return StepSlash
}

// The combo is one motion on one clock (#243): the combo's clip, from
// slash down to the finisher. The slash is the same up to the first split,
// and the combo broken after hit 2 up to the second, so the body plays
// whichever of the three the presses so far call for, changing at the
// same time on the clock (pose.Animator.Continue).

// TrackClip gives the clip the body plays in a step of the combo: the
// combo's when a press continues it (chained) or in the finisher, and
// otherwise what a break there plays: the slash in slash down, the combo
// broken after hit 2 in slash up.
func TrackClip(step int, chained bool) *pose.Action {
	switch {
	case chained || step == StepFinisher:
		return pose.Combo
	case step == StepSlashBack:
		return pose.ComboBroken
	}
	return pose.Slash
}

// OnTrack says a clip is one of the combo's: the slash, the combo, or the
// combo broken after hit 2.
func OnTrack(act *pose.Action) bool {
	return act != nil && (act == pose.Slash || act == pose.Combo || act == pose.ComboBroken)
}

// Going is the blow a player's body is doing, as the chain sees it.
type Going struct {
	Act *pose.Action // nil for none
	// Basic says it is the basic attack: a step of the combo.
	Basic bool
	// Step is the basic attack's combo step. Since is from the start of
	// the combo then: its clips share one clock.
	Step  int
	Since float64 // seconds since it began
}

// ms gives how far through the blow it is, and its end, in ms.
func (g Going) ms() (at, end float64) { return g.Since * 1000, g.Act.Length() * 1000 }

// near is a thousandth of a ms: a frame's time in seconds, written in ms,
// is not always exact (0.26 s is 260.00000000000003 ms).
const near = 1e-3

// Chain keeps the one press of the attack button that waits for the blow
// going (#235, #243):
//
//   - The combo: a click from combo.window_start_ms to window_end_ms of
//     slash down or slash up, from the step's start, or buffered from
//     buffer_ms before the window, is kept and continues the combo into the
//     next step. An earlier click is dropped. The finisher does not
//     continue: after it the next blow is slash down.
//   - The next-blow buffer: any other blow press in the last
//     buffer.next_blow_ms before the blow ends is kept, and starts as soon
//     as the blow ends. The slam does not chain: a slam press during a
//     slash follows this rule only.
//
// Only one press is kept: more do nothing. A press during a dodge roll is
// dropped: a player cannot start a blow during a roll. A roll, being
// downed, leaving fighting mode and a late-recovery move cancel clear
// what is kept (Clear).
//
// The zero Chain keeps nothing.
type Chain struct {
	kept    bool
	chained bool // the kept press continues the combo
	skill   int  // the skill selected by the kept press: 0 the basic attack
}

// Click is a press of the attack button. g is the blow going, skill is the
// selected skill (0 for the basic attack), and rolling says a dodge roll
// is under way. It says whether a blow may start now: there is no blow
// going and no roll. Otherwise the press is kept or dropped.
func (c *Chain) Click(g Going, skill int, rolling bool, f *fluidity.Fluidity) (now bool) {
	switch {
	case rolling:
		return false
	case g.Act == nil:
		return true
	case c.kept:
		return false // only one press is kept
	}
	at, end := g.ms()
	if co := f.Combo; co.Enabled && g.Basic && skill == 0 && g.Step < StepFinisher {
		switch in := at - f.StepStartMS(g.Step); {
		case in < co.WindowStartMS-co.BufferMS-near:
			return false // too early: mashing in the wind-up queues nothing
		case in <= co.WindowEndMS+near:
			c.kept, c.chained, c.skill = true, true, skill
			return false
		}
	}
	if at >= end-f.Buffer.NextBlowMS-near {
		c.kept, c.chained, c.skill = true, false, skill
	}
	return false
}

// Kept says whether a press is kept, and whether it continues the combo.
func (c *Chain) Kept() (kept, chained bool) { return c.kept, c.chained }

// Clear drops the press that is kept.
func (c *Chain) Clear() { *c = Chain{} }

// Release gives the press that is kept and keeps nothing more: whether a
// blow starts, whether it continues the combo, and the skill selected when
// it was pressed. A press that continues the combo is released when its
// step starts; any other when the blow has ended.
func (c *Chain) Release() (start, chained bool, skill int) {
	start, chained, skill = c.kept, c.chained, c.skill
	c.Clear()
	return start, chained, skill
}

// CancelOpen says whether a blow is in its late-recovery cancel window
// (#235): from cancel.slash_open_ms of slash down or slash up (from the
// step's start), finisher_open_ms of the finisher (from the combo's
// start), or slam_open_ms of the shield slam, to its end. The window is
// after the step's hit only. In it, a dodge roll or a movement input that
// starts moving or changes direction ends the blow early. No other blow
// has a window.
func CancelOpen(g Going, f *fluidity.Fluidity) bool {
	if g.Act == nil {
		return false
	}
	open, hit := 0.0, 0.0
	switch {
	case g.Basic && g.Step == StepFinisher:
		open, hit = f.Cancel.FinisherOpenMS, f.StepHitMS(g.Step)
	case g.Basic:
		open, hit = f.StepStartMS(g.Step)+f.Cancel.SlashOpenMS, f.StepHitMS(g.Step)
	case g.Act == pose.Slam || g.Act == pose.ShieldCharge:
		open, hit = f.Cancel.SlamOpenMS, g.Act.HitTime()*1000
	default:
		return false
	}
	at, end := g.ms()
	return at >= open-near && at < end-near && at >= hit-near
}

// MoveCancels says whether a movement input ends a blow in its cancel
// window: it starts moving or changes direction. was and now are the
// movement keys' forward and right, from -1 to 1, the frame before and
// this one. Standing still, or holding a direction already held, does
// not cancel, so the recovery plays out.
func MoveCancels(was, now [2]float64) bool {
	return now != [2]float64{} && now != was
}
