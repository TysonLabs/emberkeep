package combat

import (
	"errors"
	"fmt"
	"math"
	"slices"
)

// The Crossbow's own parts (#469, docs/storyboards/crossbow.md): what comes
// of a bolt where it ends, the three clicks of the Big Wind-Up, and the two
// boots of the mastery. The server does them
// (internal/server/weapon_crossbow.go).

var (
	_ = OwnPart("washing_line", WashingLine{})
	_ = OwnPart("back_in_stock", BackInStock{})
	_ = OwnPart("lace_pegs", LacePegs{})
	_ = OwnPart("lost_property", LostProperty{})
	_ = OwnPart("wind_up", WindUp{})
	_ = OwnPart("lost_boots", LostBoots{})
)

// WashingLine is a lace that follows a shot and snaps tight where the shot
// ends: every enemy the shot went through hangs on it for Seconds, standing
// still, and Harm is taken from each as it snaps.
type WashingLine struct {
	Seconds float64 `json:"seconds"`
	Harm    int     `json:"harm"`
}

// Check checks its numbers.
func (l WashingLine) Check(at string) error {
	return first(within(at, "seconds", l.Seconds, 0.3, 4), within(at, "harm", float64(l.Harm), 0, 1000))
}

// Scaled gives it with its harm changed.
func (l WashingLine) Scaled(harm, _ func(int) int) Part {
	if l.Harm > 0 {
		l.Harm = harm(l.Harm)
	}
	return l
}

// BackInStock is a shot that waits where it ends for Seconds, and at most
// Past blocks behind the last enemy it went through, so it is never a long
// way to go. Its keeper walks onto it, and the skill is ready at once.
type BackInStock struct {
	Seconds float64 `json:"seconds"`
	Past    float64 `json:"past_blocks"`
}

// Check checks its numbers.
func (b BackInStock) Check(at string) error {
	return errors.Join(within(at, "seconds", b.Seconds, 1, 15), within(at, "past_blocks", b.Past, 0, 16))
}

// Scaled gives it as it is: it harms nobody.
func (b BackInStock) Scaled(_, _ func(int) int) Part { return b }

// LacePegs is a shot that pegs shadows to the floor with a lace: whoever it
// hits, for the shot's pin, and with a Count above 1 the nearest others
// within Reach blocks of there as well, each with the skill's harm.
type LacePegs struct {
	Count int     `json:"count"`
	Reach float64 `json:"reach_blocks,omitempty"`
}

// Check checks its numbers.
func (l LacePegs) Check(at string) error {
	if l.Count < 1 || l.Count > 5 {
		return fmt.Errorf("%s: count %d is not from 1 to 5", at, l.Count)
	}
	if l.Count == 1 {
		return nil
	}
	return within(at, "reach_blocks", l.Reach, 1, 10)
}

// Scaled gives it as it is: its harm is the skill's.
func (l LacePegs) Scaled(_, _ func(int) int) Part { return l }

// LostProperty is a crate that drops on the enemy a skill hit, After
// seconds later. It takes Harm, and the enemy is inside for Seconds: it
// neither walks nor throws.
type LostProperty struct {
	After   float64 `json:"after_s"`
	Harm    int     `json:"harm"`
	Seconds float64 `json:"seconds"`
}

// Check checks its numbers.
func (l LostProperty) Check(at string) error {
	return first(within(at, "after_s", l.After, 0.1, 2), within(at, "harm", float64(l.Harm), 1, 1000), within(at, "seconds", l.Seconds, 0.3, 4))
}

// Scaled gives it with its harm changed.
func (l LostProperty) Scaled(harm, _ func(int) int) Part {
	l.Harm = harm(l.Harm)
	return l
}

// WindUp is a held skill that shoots as it is let go: each turn of the hold
// is one click of the crank, and the shot has the harm of its clicks. Each
// friend within Friends blocks as it goes adds a click, up to the last of
// Harms. Every click after the first makes the shot Wider.
type WindUp struct {
	Harms   []int   `json:"harms"`
	Friends float64 `json:"friends_blocks,omitempty"`
	Speed   float64 `json:"speed_blocks_s"`
	Range   float64 `json:"range_blocks"`
	Width   float64 `json:"width_blocks"`
	Wider   float64 `json:"wider_blocks,omitempty"`
	Assist  float64 `json:"assist_deg"`
	Pierce  bool    `json:"pierce,omitempty"`
}

// Check checks its numbers.
func (w WindUp) Check(at string) error {
	if len(w.Harms) < 1 || len(w.Harms) > 5 {
		return fmt.Errorf("%s: harms has %d, want 1 to 5 clicks", at, len(w.Harms))
	}
	for i, h := range w.Harms {
		if h < 1 || h > 1000 || i > 0 && h <= w.Harms[i-1] {
			return fmt.Errorf("%s: harms %v: each click is from 1 to 1000 and more than the one before", at, w.Harms)
		}
	}
	return first(within(at, "friends_blocks", w.Friends, 0, 8), within(at, "speed_blocks_s", w.Speed, 1, 60), within(at, "range_blocks", w.Range, 1, 32),
		within(at, "width_blocks", w.Width, 1, 4), within(at, "wider_blocks", w.Wider, 0, 1), within(at, "the widest", w.wide(len(w.Harms)), 1, 4), within(at, "assist_deg", w.Assist, 0, 30))
}

// Scaled gives it with the harm of each click changed.
func (w WindUp) Scaled(harm, _ func(int) int) Part {
	w.Harms = slices.Clone(w.Harms)
	for i := range w.Harms {
		w.Harms[i] = harm(w.Harms[i])
	}
	return w
}

func (w WindUp) wide(clicks int) float64 { return w.Width + w.Wider*float64(clicks-1) }

// Shoots gives the skill that a wind-up let go after some clicks shoots: k
// with a shot in place of the hold.
func (w WindUp) Shoots(k *Skill, clicks int) *Skill {
	clicks = max(1, min(len(w.Harms), clicks))
	c := *k
	c.Self, c.Around, c.Held = false, 0, nil
	c.Harm = w.Harms[clicks-1]
	c.Shot = &Shot{Speed: w.Speed, Range: w.Range, Width: w.wide(clicks), Assist: w.Assist * math.Pi / 180, Pierce: w.Pierce}
	return &c
}

// LostBoots are the two giant boots that end the mastery: After seconds
// after the skill's hit they land, together at last, in the middle of its
// ground, on every enemy within Radius.
type LostBoots struct {
	After  float64 `json:"after_s"`
	Harm   int     `json:"harm"`
	Radius float64 `json:"radius_blocks"`
	Knock  float64 `json:"knock_blocks,omitempty"`
}

// Check checks its numbers.
func (l LostBoots) Check(at string) error {
	return first(within(at, "after_s", l.After, 0.3, 5), within(at, "harm", float64(l.Harm), 1, 1000), within(at, "radius_blocks", l.Radius, 1.5, 8), within(at, "knock_blocks", l.Knock, 0, 4))
}

// Scaled gives it with its harm changed.
func (l LostBoots) Scaled(harm, _ func(int) int) Part {
	l.Harm = harm(l.Harm)
	return l
}

// Middle gives where the boots land for a sector from a place: a little
// past its half, where most of it is.
func (l LostBoots) Middle(f *Fan, at [3]float64, yaw float64) [3]float64 {
	if f == nil {
		return at
	}
	sin, cos := math.Sincos(yaw)
	return [3]float64{at[0] + cos*f.Reach*0.6, at[1], at[2] + sin*f.Reach*0.6}
}
