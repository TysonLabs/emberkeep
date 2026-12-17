package combat

import (
	"github.com/TysonLabs/emberkeep/internal/fluidity"
	"github.com/TysonLabs/emberkeep/internal/pose"
)

// The steps of the one-button combo (#235): the basic attack's blows, in
// the order the attack button chains them. After slash-back the next
// chained blow is the slash again.
const (
	StepSlash     = 0
	StepSlashBack = 1
)

// NextStep gives the combo step of the basic attack's next blow: the
// other step when the press chains the combo, and the slash when it does
// not.
func NextStep(step int, chained bool) int {
	if chained && step == StepSlash {
		return StepSlashBack
	}
	return StepSlash
}

// Going is the blow a player's body is doing, as the chain sees it.
type Going struct {
	Act *pose.Action // nil for none
	// Basic says it is the basic attack: the slash or slash-back.
	Basic bool
	Since float64 // seconds since it began
}

// ms gives how far through the blow it is, and its end, in ms.
func (g Going) ms() (at, end float64) { return g.Since * 1000, g.Act.Length() * 1000 }

// near is a thousandth of a ms: a frame's time in seconds, written in ms,
// is not always exact (0.26 s is 260.00000000000003 ms).
const near = 1e-3

// Chain keeps the one press of the attack button that waits for the blow
// going to end (#235):
//
//   - The combo: a click from combo.window_start_ms to window_end_ms of
//     the slash or slash-back, or buffered from buffer_ms before the
//     window, is kept and chains the next blow of the combo when the blow
//     ends. An earlier click is dropped.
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
	chained bool // the kept press chains the combo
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
	if co := f.Combo; co.Enabled && g.Basic && skill == 0 {
		switch {
		case at < co.WindowStartMS-co.BufferMS-near:
			return false // too early: mashing in the wind-up queues nothing
		case at <= co.WindowEndMS+near:
			c.kept, c.chained, c.skill = true, true, skill
			return false
		}
	}
	if at >= end-f.Buffer.NextBlowMS-near {
		c.kept, c.chained, c.skill = true, false, skill
	}
	return false
}

// Kept says whether a press is kept, and whether it chains the combo.
func (c *Chain) Kept() (kept, chained bool) { return c.kept, c.chained }

// Clear drops the press that is kept.
func (c *Chain) Clear() { *c = Chain{} }

// Release gives the press that is kept, when the blow has ended, and
// keeps nothing more: whether a blow starts, whether it chains the combo,
// and the skill selected when it was pressed.
func (c *Chain) Release() (start, chained bool, skill int) {
	start, chained, skill = c.kept, c.chained, c.skill
	c.Clear()
	return start, chained, skill
}

// CancelOpen says whether a blow is in its late-recovery cancel window
// (#235): from cancel.slash_open_ms (the slash and slash-back) or
// slam_open_ms (the shield slam) to its end. The window is after the hit
// only. In it, a dodge roll or a movement input that starts moving or
// changes direction ends the blow early. No other blow has a window.
func CancelOpen(g Going, f *fluidity.Fluidity) bool {
	if g.Act == nil {
		return false
	}
	open := 0.0
	switch {
	case g.Basic:
		open = f.Cancel.SlashOpenMS
	case g.Act == pose.Slam:
		open = f.Cancel.SlamOpenMS
	default:
		return false
	}
	at, end := g.ms()
	return at >= open-near && at < end && at >= g.Act.HitTime()*1000-near
}

// MoveCancels says whether a movement input ends a blow in its cancel
// window: it starts moving or changes direction. was and now are the
// movement keys' forward and right, from -1 to 1, the frame before and
// this one. Standing still, or holding a direction already held, does
// not cancel, so the recovery plays out.
func MoveCancels(was, now [2]float64) bool {
	return now != [2]float64{} && now != was
}
