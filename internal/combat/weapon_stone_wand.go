package combat

import (
	"fmt"
	"math"
)

// The parts only the Stone Wand has (#469, docs/storyboards/stone-wand.md).
// What each does is in internal/server/weapon_stone_wand.go. Everything it
// raises is short-lived and never a block of the land. None of them heals.

var (
	_ = OwnPart("wand_dust", WandDust{})
	_ = OwnPart("wand_catapult", WandCatapult{})
	_ = OwnPart("wand_lookout", WandLookout{})
	_ = OwnPart("wand_flop", WandFlop{})
	_ = OwnPart("wand_steps", WandSteps{})
	_ = OwnPart("wand_teeth", WandTeeth{})
	_ = OwnPart("wand_tower", WandTower{})
)

// WandDust shows the ground a raised thing comes out of, for a moment. It
// does nothing more.
type WandDust struct{}

// WandCatapult makes a pillar that flicks: the enemies on its ground fly
// Blocks the way the blow faces, Up high, and After seconds later so do the
// keepers on it, in Seconds.
type WandCatapult struct {
	Blocks  float64 `json:"blocks"`
	Up      float64 `json:"up_blocks"`
	Seconds float64 `json:"seconds"`
	After   float64 `json:"after_s"`
}

// Throw gives a keeper's way through the air as a move of the body.
func (c WandCatapult) Throw() *Move { return &Move{Blocks: c.Blocks, Seconds: c.Seconds, Up: c.Up} }

// WandLookout makes the shots of a keeper on top of the pillar fly Further
// times as far.
type WandLookout struct {
	Further float64 `json:"further"`
}

// WandFlop lets a wall that has walked fall flat ahead of it: Harm to each
// enemy on the Length blocks before it.
type WandFlop struct {
	Harm   int     `json:"harm"`
	Length float64 `json:"length_blocks"`
}

// WandSteps are stones in the air that keepers climb and nothing else
// touches: Count of them up a strip from the body, the last High blocks up,
// for Seconds. With Drop a stone falls once a keeper has stepped off it, or
// at the end, and takes that harm from who is under it. With Follow they come
// up under its keeper's feet instead, wherever they go, each for Lasts
// seconds, and one that comes up under an enemy takes Bump from it.
type WandSteps struct {
	Count   int     `json:"count,omitempty"`
	Length  float64 `json:"length_blocks,omitempty"`
	Width   float64 `json:"width_blocks"`
	High    float64 `json:"high_blocks,omitempty"`
	Seconds float64 `json:"seconds"`
	Drop    int     `json:"drop_harm,omitempty"`
	Follow  bool    `json:"follow,omitempty"`
	Lasts   float64 `json:"lasts_s,omitempty"`
	Bump    int     `json:"bump_harm,omitempty"`
}

// WandTeeth are the stones of a Stone Teeth as they are seen: Count of them
// for Stands seconds. With a raised ring, whoever is inside it is bumped out
// as well.
type WandTeeth struct {
	Count  int     `json:"count"`
	Stands float64 `json:"stands_s"`
}

// WandTower is a tower that builds itself Ahead blocks before the body in
// Builds seconds and stands for Stands more. The second press has Pull: it
// falls the way that press faces, and after Falls seconds takes the skill's
// harm on Length by Width blocks. Nobody has to pull: at its time it falls by
// itself, the way it was first faced. Towers of them stand in a row, and each
// knocks the next over, Every seconds later, down the same Length.
type WandTower struct {
	Ahead  float64 `json:"ahead_blocks"`
	Length float64 `json:"length_blocks"`
	Width  float64 `json:"width_blocks"`
	Builds float64 `json:"builds_s"`
	Stands float64 `json:"stands_s"`
	Falls  float64 `json:"falls_s"`
	Towers int     `json:"towers"`
	Every  float64 `json:"every_s,omitempty"`
	Pull   bool    `json:"pull,omitempty"`
}

// Ground gives where the tower, or the row of them, falls for a body at a
// place.
func (w WandTower) Ground(at [3]float64, yaw float64) Area {
	sin, cos := math.Sincos(yaw)
	return Area{Form: Strip, At: [3]float64{at[0] + cos*w.Ahead, at[1], at[2] + sin*w.Ahead}, Length: w.Length, Width: w.Width, Facing: yaw}
}

// Strip gives the ground of the steps for a body at a place.
func (w WandSteps) Strip(at [3]float64, yaw float64) Area {
	return Area{Form: Strip, At: at, Length: w.Length, Width: w.Width, Facing: yaw}
}

func (WandDust) Check(string) error { return nil }
func (c WandCatapult) Check(at string) error {
	return first(within(at, "blocks", c.Blocks, 2, mostMove), within(at, "up_blocks", c.Up, 1, 5), within(at, "seconds", c.Seconds, 0.2, 1), within(at, "after_s", c.After, 0.1, 1))
}
func (l WandLookout) Check(at string) error { return within(at, "further", l.Further, 1.1, 2) }
func (f WandFlop) Check(at string) error {
	return first(within(at, "harm", float64(f.Harm), 1, 1000), within(at, "length_blocks", f.Length, 1, 6))
}
func (w WandSteps) Check(at string) error {
	if err := first(within(at, "width_blocks", w.Width, 1, 4), within(at, "seconds", w.Seconds, 1, 10),
		within(at, "drop_harm", float64(w.Drop), 0, 1000), within(at, "bump_harm", float64(w.Bump), 0, 1000)); err != nil {
		return err
	}
	if w.Follow {
		if w.Drop != 0 {
			return fmt.Errorf("%s: drop_harm is for stones that stay in the air, not for follow", at)
		}
		return within(at, "lasts_s", w.Lasts, 1, 4)
	}
	if w.Lasts != 0 || w.Bump != 0 {
		return fmt.Errorf("%s: lasts_s and bump_harm go with follow", at)
	}
	// Half a block for each step, and no gap, so that a child walks up.
	return first(within(at, "count", float64(w.Count), 2, 10), within(at, "length_blocks", w.Length, 2, 16), within(at, "high_blocks", w.High, 0.5, 0.75*float64(w.Count)))
}
func (w WandTeeth) Check(at string) error {
	return first(within(at, "count", float64(w.Count), 2, 12), within(at, "stands_s", w.Stands, 0.5, 5))
}
func (w WandTower) Check(at string) error {
	if w.Towers != 1 && !(w.Every >= 0.1 && w.Every <= 1) {
		return fmt.Errorf("%s: more towers than one need every_s, from 0.1 to 1", at)
	}
	return first(within(at, "ahead_blocks", w.Ahead, 1, 4), within(at, "length_blocks", w.Length, 2, 16), within(at, "width_blocks", w.Width, 1, 4),
		within(at, "builds_s", w.Builds, 0.2, 2), within(at, "stands_s", w.Stands, 1, 8), within(at, "falls_s", w.Falls, 0.2, 1), within(at, "towers", float64(w.Towers), 1, 4))
}

func (d WandDust) Scaled(_, _ func(int) int) Part     { return d }
func (c WandCatapult) Scaled(_, _ func(int) int) Part { return c }
func (l WandLookout) Scaled(_, _ func(int) int) Part  { return l }
func (w WandTeeth) Scaled(_, _ func(int) int) Part    { return w }
func (w WandTower) Scaled(_, _ func(int) int) Part    { return w }
func (f WandFlop) Scaled(harm, _ func(int) int) Part  { f.Harm = harm(f.Harm); return f }
func (w WandSteps) Scaled(harm, _ func(int) int) Part {
	w.Drop, w.Bump = harm(w.Drop), harm(w.Bump)
	return w
}

// WandGround gives the ground of an aimed skill that only one of these parts
// knows, for a body at a place, and whether there is one.
func WandGround(s *Skill, at [3]float64, yaw float64) (Area, bool) {
	if w, ok := Own[WandTower](s); ok && !w.Pull {
		return w.Ground(at, yaw), true
	}
	if w, ok := Own[WandSteps](s); ok && !w.Follow {
		return w.Strip(at, yaw), true
	}
	return Area{}, false
}
