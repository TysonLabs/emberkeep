package combat

import "fmt"

// The Spear's own parts (#469, docs/storyboards/spear.md). The server's half
// is internal/server/weapon_spear.go, and the body's own game does the waits
// and the floating (cmd/emberkeep/weapon_spear.go). None of them heals.

var (
	_ = OwnPart("spear_waits", SpearWaits{})
	_ = OwnPart("spear_stare", SpearStare{})
	_ = OwnPart("spear_face", SpearFace{})
	_ = OwnPart("spear_perch", SpearPerch{})
	_ = OwnPart("spear_slings", SpearSlings{})
	_ = OwnPart("spear_fence", SpearFence{})
	_ = OwnPart("spear_floats", SpearFloats{})
	_ = OwnPart("spear_breeze", SpearBreeze{})
)

// SpearWaits is the stillness before a move: the body goes only Seconds
// after the blow began, and stands like a gate until then. With Walks it may
// walk meanwhile, and the line begins where it is by then.
type SpearWaits struct {
	Seconds float64 `json:"seconds"`
	Walks   bool    `json:"walks,omitempty"`
}

// Check gives what is wrong with its numbers. No skill holds a keeper still
// for longer than 0.3 seconds (docs/skills.md).
func (w SpearWaits) Check(at string) error {
	if w.Walks {
		return within(at, "seconds", w.Seconds, 0.05, 1.5)
	}
	return within(at, "seconds", w.Seconds, 0.05, 0.3)
}

// Scaled gives it as it is.
func (w SpearWaits) Scaled(_, _ func(int) int) Part { return w }

// SpearStare makes the first enemy on the line stand still (Staring Contest).
// It blinks at last and falls flat on its back, which takes Falls from it.
type SpearStare struct {
	Seconds float64 `json:"seconds"`
	Falls   int     `json:"falls_harm"`
}

// Check gives what is wrong with its numbers.
func (v SpearStare) Check(at string) error {
	return first(spearHarm(at, v.Falls), within(at, "seconds", v.Seconds, 0.3, 4))
}

// Scaled gives a copy with its harm changed.
func (v SpearStare) Scaled(harm, _ func(int) int) Part {
	v.Falls = harm(v.Falls)
	return v
}

// spearHarm says whether a part's own harm is out of its range.
func spearHarm(at string, harm int) error {
	if harm < 1 || harm > 1000 {
		return fmt.Errorf("%s: harm %d is not from 1 to 1000", at, harm)
	}
	return nil
}

// SpearFace is the guardian's great face: from the start of the blow every
// enemy on the line to come stands still for so long (First One to Blink).
type SpearFace struct {
	Seconds float64 `json:"seconds"`
}

// Check gives what is wrong with its numbers.
func (v SpearFace) Check(at string) error { return within(at, "seconds", v.Seconds, 0.3, 2) }

// Scaled gives it as it is.
func (v SpearFace) Scaled(_, _ func(int) int) Part { return v }

// SpentAt is the start of the blow: the enemies stand still from then on.
func (v SpearFace) SpentAt(s *Skill) float64 {
	if _, stares := SpearFaceOf(s); !stares {
		return s.Act.HitTime()
	}
	return 0
}

// SpearFaceOf gives the face that stares down a skill's line, and false for
// one with none. There is none on the way home of There and Back.
func SpearFaceOf(s *Skill) (SpearFace, bool) {
	v, ok := Own[SpearFace](s)
	if !ok || s.Move == nil || s.Move.To == ToHome {
		return SpearFace{}, false
	}
	return v, true
}

// SpearPerch stands the spear up under its keeper, who is on top of it for
// so long or until they hop off (Perch). The point goes in with a thump,
// which takes Harm from everyone within Thump blocks and pushes them away.
type SpearPerch struct {
	Seconds float64 `json:"seconds"`
	Height  float64 `json:"height_blocks"`
	Thump   float64 `json:"thump_blocks"`
	Harm    int     `json:"thump_harm"`
	Knock   float64 `json:"knock_blocks"`
}

// Check gives what is wrong with its numbers. It is higher than any blow
// from the ground reaches.
func (v SpearPerch) Check(at string) error {
	return first(spearHarm(at, v.Harm), within(at, "seconds", v.Seconds, 0.5, 4), within(at, "height_blocks", v.Height, Tall+0.1, 4.5),
		within(at, "thump_blocks", v.Thump, 1, 5), within(at, "knock_blocks", v.Knock, 0.5, 4))
}

// Scaled gives a copy with its harm changed.
func (v SpearPerch) Scaled(harm, _ func(int) int) Part {
	v.Harm = harm(v.Harm)
	return v
}

// SpearPole is how thick the spear is to stand on, in blocks from its middle.
const SpearPole = 0.45

// SpearSlings throws the keeper forward again, After seconds after their
// feet left the ground, boots first through a strip (Slingshot).
type SpearSlings struct {
	After  float64 `json:"after_s"`
	Blocks float64 `json:"blocks"`
	Width  float64 `json:"width_blocks"`
	Harm   int     `json:"harm"`
	Knock  float64 `json:"knock_blocks"`
}

// Check gives what is wrong with its numbers.
func (v SpearSlings) Check(at string) error {
	return first(spearHarm(at, v.Harm), within(at, "after_s", v.After, 0.2, 1), within(at, "blocks", v.Blocks, 2, 16), within(at, "width_blocks", v.Width, 1, 4), within(at, "knock_blocks", v.Knock, 0.5, 4))
}

// Scaled gives a copy with its harm changed.
func (v SpearSlings) Scaled(harm, _ func(int) int) Part {
	v.Harm = harm(v.Harm)
	return v
}

// SpearFlight is how long the way back of a Slingshot is, in seconds.
const SpearFlight = 0.3

// Flight gives the move of the body as the shaft lets go: so many blocks
// forward, for a wall may be in the way.
func (v SpearSlings) Flight(blocks float64) *Move {
	return &Move{Blocks: blocks, Seconds: SpearFlight, Up: 0.6}
}

// SpearFence is what a raised fence does to an enemy that walks into it: it
// takes the skill's harm and bounces off by Knock blocks, once in Every
// seconds (Hold the Line, Ring Fence).
type SpearFence struct {
	Knock float64 `json:"knock_blocks"`
	Every float64 `json:"every_s"`
}

// Check gives what is wrong with its numbers.
func (v SpearFence) Check(at string) error {
	return first(within(at, "knock_blocks", v.Knock, 0.5, 4), within(at, "every_s", v.Every, 0.3, 5))
}

// Scaled gives it as it is: the harm is the skill's.
func (v SpearFence) Scaled(_, _ func(int) int) Part { return v }

// SpearFloats lifts the keeper while a held skill goes on: Up blocks into
// the air, and down from there no faster than Sink (Propeller). What comes
// along the ground goes by under them.
type SpearFloats struct {
	Up   float64 `json:"up_blocks"`
	Sink float64 `json:"sink_blocks_s"`
}

// Check gives what is wrong with its numbers.
func (v SpearFloats) Check(at string) error {
	return first(within(at, "up_blocks", v.Up, 1, 4), within(at, "sink_blocks_s", v.Sink, 0.1, 4))
}

// Scaled gives it as it is.
func (v SpearFloats) Scaled(_, _ func(int) int) Part { return v }

// SpearBreeze is a wind down a strip that each hit of a held skill sends out
// (Big Breeze). It pushes light enemies along; a steady one only leans.
type SpearBreeze struct {
	Length float64 `json:"length_blocks"`
	Width  float64 `json:"width_blocks"`
	Speed  float64 `json:"blocks_s"`
	Thick  float64 `json:"thick_blocks"`
	Harm   int     `json:"harm"`
	Knock  float64 `json:"knock_blocks"`
}

// Wave gives the wind as a shape that travels.
func (v SpearBreeze) Wave() *Wave {
	return &Wave{Length: v.Length, Width: v.Width, Speed: v.Speed, Thick: v.Thick}
}

// Check gives what is wrong with its numbers.
func (v SpearBreeze) Check(at string) error {
	return first(spearHarm(at, v.Harm), v.Wave().check(at), within(at, "knock_blocks", v.Knock, 0.5, 4))
}

// Scaled gives a copy with its harm changed.
func (v SpearBreeze) Scaled(harm, _ func(int) int) Part {
	v.Harm = harm(v.Harm)
	return v
}

// After gives a move that has not begun as one that begins only seconds from
// now (SpearWaits). One that waits already, or is on its way, stays as it is.
func (s Step) After(seconds float64) Step {
	if !s.on || s.at > 0 || s.parts[0].start > 0 || !(seconds > 0) {
		return s
	}
	for i := range s.n {
		s.parts[i].start += seconds
		s.parts[i].end += seconds
	}
	return s
}

// Waits says whether a move is still to begin.
func (s *Step) Waits() bool { return s.on && s.n > 0 && s.at < s.parts[0].start }
