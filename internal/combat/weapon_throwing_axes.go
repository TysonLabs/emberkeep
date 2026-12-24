package combat

import (
	"fmt"
	"math"
)

// The Throwing Axes' own parts (#469, docs/storyboards/throwing-axes.md).
// The server's half is internal/server/weapon_throwing_axes.go. All of them
// only harm (rule 9).

var (
	_ = OwnPart("cleaver_way", CleaverWay{})
	_ = OwnPart("cleaver_slide", CleaverSlide{})
	_ = OwnPart("cleaver_chop", CleaverChop{})
	_ = OwnPart("cleaver_pan", CleaverPan{})
	_ = OwnPart("cleaver_sink", CleaverSink{})
)

// CleaverWay is how a skill's recalled cleavers go: straight home with
// nothing set. With Wide each swings out to its side by so many blocks and
// closes in, and carries what it meets up to Carry blocks to the middle
// (Long Way Home). With Out they go round the keeper's back and out again
// that far, for OutHarm, and stick there (Out Again).
type CleaverWay struct {
	Wide    float64 `json:"wide_blocks,omitempty"`
	Carry   float64 `json:"carry_blocks,omitempty"`
	Out     float64 `json:"out_blocks,omitempty"`
	OutHarm int     `json:"out_harm,omitempty"`
}

// Check gives what is wrong with its numbers.
func (w CleaverWay) Check(at string) error {
	switch {
	case w.Wide != 0 && w.Out != 0:
		return fmt.Errorf("%s: wide_blocks and out_blocks are two ways: one of them", at)
	case (w.Wide == 0) != (w.Carry == 0):
		return fmt.Errorf("%s: wide_blocks and carry_blocks go together", at)
	case (w.Out == 0) != (w.OutHarm == 0) || w.OutHarm < 0 || w.OutHarm > 1000:
		return fmt.Errorf("%s: out_harm is 1 to 1000, with out_blocks", at)
	case w.Wide != 0:
		return first(within(at, "wide_blocks", w.Wide, 1, 8), within(at, "carry_blocks", w.Carry, 0.5, 4))
	case w.Out != 0:
		return within(at, "out_blocks", w.Out, 4, 16)
	}
	return nil
}

// Scaled gives a copy with its harm changed.
func (w CleaverWay) Scaled(harm, _ func(int) int) Part {
	if w.OutHarm > 0 {
		w.OutHarm = harm(w.OutHarm)
	}
	return w
}

// CleaverSlide takes the keeper Blocks to the side they walk while they
// throw. With Tray they then hold a tray up for so many seconds, and thrown
// shots bounce back off it for TrayHarm (Tea Tray). With Drops they drop
// that many cleavers on the way in place of the throw, each for the skill's
// harm within Near blocks (Butterfingers).
type CleaverSlide struct {
	Blocks   float64 `json:"blocks"`
	Seconds  float64 `json:"seconds"`
	Tray     float64 `json:"tray_s,omitempty"`
	TrayHarm int     `json:"tray_harm,omitempty"`
	Drops    int     `json:"drops,omitempty"`
	Near     float64 `json:"near_blocks,omitempty"`
}

// Check gives what is wrong with its numbers.
func (c CleaverSlide) Check(at string) error {
	switch {
	case c.Tray != 0 && c.Drops != 0:
		return fmt.Errorf("%s: a tray or drops, not both", at)
	case (c.Tray == 0) != (c.TrayHarm == 0) || c.TrayHarm < 0 || c.TrayHarm > 1000:
		return fmt.Errorf("%s: tray_harm is 1 to 1000, with tray_s", at)
	case (c.Drops == 0) != (c.Near == 0) || c.Drops < 0 || c.Drops > 4:
		return fmt.Errorf("%s: drops is 1 to 4, with near_blocks", at)
	}
	if c.Tray != 0 {
		if err := within(at, "tray_s", c.Tray, 0.3, 3); err != nil {
			return err
		}
	}
	if c.Drops != 0 {
		if err := within(at, "near_blocks", c.Near, 1, 4); err != nil {
			return err
		}
	}
	return first(within(at, "blocks", c.Blocks, 2, mostMove), within(at, "seconds", c.Seconds, 0.2, 0.8))
}

// Scaled gives a copy with its harm changed.
func (c CleaverSlide) Scaled(harm, _ func(int) int) Part {
	if c.TrayHarm > 0 {
		c.TrayHarm = harm(c.TrayHarm)
	}
	return c
}

// Side gives the way of the slide of a keeper who faces yaw: to the side
// they walk (right is above 0 for the right), and to the right when they
// stand still.
func (c CleaverSlide) Side(yaw, right float64) float64 {
	if right < 0 {
		return yaw - math.Pi/2
	}
	return yaw + math.Pi/2
}

// Step gives the slide of a keeper who faces yaw, as a dash is.
func (c CleaverSlide) Step(yaw, right float64) Step {
	return MoveStep(&Move{Blocks: c.Blocks, Seconds: c.Seconds}, c.Side(yaw, right))
}

// TrayArc and TrayReach are the ground before a tray, in radians and blocks.
const (
	TrayArc   = 2 * math.Pi
	TrayReach = 2.5
)

// CleaverChop throws a skill's cleavers one after the other, Every seconds
// apart: left, right and the middle. With Up the last comes in low and
// tosses what it hits (Toss the Salad). With Hooks they all go to one enemy
// (Coat Hooks).
type CleaverChop struct {
	Every float64 `json:"every_s"`
	Up    float64 `json:"up_blocks,omitempty"`
	Hooks bool    `json:"hooks,omitempty"`
}

// Check gives what is wrong with its numbers.
func (c CleaverChop) Check(at string) error {
	if c.Up != 0 {
		if err := within(at, "up_blocks", c.Up, 1, 4); err != nil {
			return err
		}
		if c.Hooks {
			return fmt.Errorf("%s: up_blocks or hooks, not both", at)
		}
	}
	return within(at, "every_s", c.Every, 0.04, 0.3)
}

// Scaled gives it as it is: it harms nothing by itself.
func (c CleaverChop) Scaled(_, _ func(int) int) Part { return c }

// First gives the skill of the cleavers before the last: they toss nobody.
func (c CleaverChop) First(s *Skill) *Skill {
	c.Up = 0
	return s.with("cleaver_chop", c)
}

// CleaverPan is what the pan does besides bouncing. With Egg each enemy it
// hits wears an egg while it wanders (Sunny Side Up). With Gong its last
// bounce is a circle that wide: it pushes by Push blocks, takes Harm and
// stops wind-ups (Dinner Gong).
type CleaverPan struct {
	Egg  bool    `json:"egg,omitempty"`
	Gong float64 `json:"gong_blocks,omitempty"`
	Push float64 `json:"push_blocks,omitempty"`
	Harm int     `json:"gong_harm,omitempty"`
}

// Check gives what is wrong with its numbers.
func (c CleaverPan) Check(at string) error {
	switch {
	case c.Egg && c.Gong != 0:
		return fmt.Errorf("%s: an egg or a gong, not both", at)
	case c.Gong == 0 && (c.Push != 0 || c.Harm != 0):
		return fmt.Errorf("%s: push_blocks and gong_harm go with gong_blocks", at)
	case c.Harm < 0 || c.Harm > 1000:
		return fmt.Errorf("%s: gong_harm %d is not from 0 to 1000", at, c.Harm)
	case c.Gong == 0:
		return nil
	}
	return first(within(at, "gong_blocks", c.Gong, 1.5, 6), within(at, "push_blocks", c.Push, 0.5, 4))
}

// Scaled gives a copy with its harm changed.
func (c CleaverPan) Scaled(harm, _ func(int) int) Part {
	if c.Harm > 0 {
		c.Harm = harm(c.Harm)
	}
	return c
}

// CleaverSink is the sink that lands as a storm ends, Ahead blocks before
// the keeper: it falls for Falls seconds and takes Harm within Radius blocks
// (And the Kitchen Sink).
type CleaverSink struct {
	Harm   int     `json:"harm"`
	Radius float64 `json:"radius_blocks"`
	Ahead  float64 `json:"ahead_blocks"`
	Falls  float64 `json:"falls_s"`
}

// Check gives what is wrong with its numbers.
func (c CleaverSink) Check(at string) error {
	if c.Harm < 1 || c.Harm > 1000 {
		return fmt.Errorf("%s: harm %d is not from 1 to 1000", at, c.Harm)
	}
	return first(within(at, "radius_blocks", c.Radius, 1.5, 6), within(at, "ahead_blocks", c.Ahead, 1, 10), within(at, "falls_s", c.Falls, 0.3, 1.5))
}

// Scaled gives a copy with its harm changed.
func (c CleaverSink) Scaled(harm, _ func(int) int) Part {
	c.Harm = harm(c.Harm)
	return c
}
