package pose

import (
	"math"
	"sort"
)

// Motion is a movement to look at, by name: what the body does to get into
// it, and then what it does while it is watched. It is for pictures and
// tools, not for play.
type Motion struct {
	Lead Input // what the body does first, for long enough to settle
	Then Input // what it does while it is watched
	// Still is how many frames of Then, at StrikeFrame, show the movement
	// at its clearest in one picture.
	Still int
	// Through is set for a movement that Input.Roll carries from start to
	// end, such as a dodge roll: to watch it, Roll must go from 0 to 1.
	Through bool
}

// StrikeFrame is the length of one frame of a Motion, in seconds.
const StrikeFrame = 1.0 / 120

// leadFrames is how many frames of Lead settle the body.
const leadFrames = 170

// Motions are the movements that can be asked for by name.
var Motions = map[string]Motion{
	"stand":  {Lead: Input{Ground: true}, Then: Input{Ground: true}, Still: 30},
	"walk":   {Lead: Input{Forward: 3, Ground: true}, Then: Input{Forward: 3, Ground: true}, Still: 30},
	"run":    {Lead: Input{Forward: 9, Ground: true}, Then: Input{Forward: 9, Ground: true}, Still: 30},
	"sprint": {Lead: Input{Forward: 14, Ground: true}, Then: Input{Forward: 14, Ground: true}, Still: 30},
	"back":   {Lead: Input{Forward: -6, Ground: true}, Then: Input{Forward: -6, Ground: true}, Still: 30},
	"strafe": {Lead: Input{Right: 8, Ground: true}, Then: Input{Right: 8, Ground: true}, Still: 30},
	"jump":   {Lead: Input{Forward: 9, Ground: true}, Then: Input{Forward: 9, Up: 14}, Still: 30},
	"fall":   {Lead: Input{Forward: 4, Up: 5}, Then: Input{Forward: 4, Up: -30}, Still: 30},
	"land":   {Lead: Input{Forward: 4, Up: -30}, Then: Input{Forward: 4, Ground: true}, Still: 12}, // the bottom of the crouch
	"roll":   {Lead: Input{Forward: 9, Ground: true}, Then: Input{Forward: 19, Ground: true, Roll: 0.4}, Still: 30, Through: true},
	"swim":   {Lead: Input{Forward: 5, Swim: true}, Then: Input{Forward: 5, Swim: true}, Still: 30},
	"tread":  {Lead: Input{Swim: true}, Then: Input{Swim: true}, Still: 30},
}

// MotionNames returns the names of the Motions, in order.
func MotionNames() []string {
	names := make([]string, 0, len(Motions))
	for n := range Motions {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}

// Settle runs the lead of a movement, so that the body is ready to be
// watched doing it.
func (a *Animator) Settle(m Motion) {
	for i := 0; i < leadFrames; i++ {
		a.Advance(m.Lead, StrikeFrame)
	}
}

// Strike puts the body into a movement at the moment that shows it best in
// one picture.
func (a *Animator) Strike(m Motion) {
	a.Settle(m)
	for i := 0; i < m.Still; i++ {
		a.Advance(m.Then, StrikeFrame)
	}
}

// Watch settles the body into a movement and then calls see with the pose
// at each of n moments, every seconds apart. A movement that runs Through
// goes from its start to its end over the n moments.
func (a *Animator) Watch(m Motion, n int, every float64, see func(i int, p Pose)) {
	a.Settle(m)
	if every < StrikeFrame {
		every = StrikeFrame
	}
	for i := 0; i < n; i++ {
		in := m.Then
		if m.Through {
			in.Roll = 0
			if n > 1 {
				in.Roll = float64(i) / float64(n-1)
			}
			// Roll says how far through; nothing has to pass between
			// moments for it to move on.
			a.Advance(in, StrikeFrame)
		} else if i > 0 {
			steps := int(every / StrikeFrame)
			for s := 0; s < steps; s++ {
				a.Advance(in, StrikeFrame)
			}
			if rest := every - float64(steps)*StrikeFrame; rest > 0 {
				a.Advance(in, rest)
			}
		}
		see(i, a.Pose())
	}
}

// How long each part of a movement plays when it is shown over and over.
const (
	loopLead    = 0.9 // seconds of the lead
	loopThen    = 0.7 // seconds of the movement itself
	loopThrough = 0.5 // seconds a movement that runs Through takes
)

// Loop gives what the body does at a time, in seconds, when a movement is
// played over and over. A movement that is the same all the way through,
// such as a run, just carries on. One that has a lead, such as a jump,
// plays its lead and then itself, and starts again.
func (m Motion) Loop(t float64) Input {
	if !m.Through && m.Lead == m.Then {
		return m.Then
	}
	then := loopThen
	if m.Through {
		then = loopThrough
	}
	at := math.Mod(t, loopLead+then)
	if at < 0 || math.IsNaN(at) {
		at = 0
	}
	if at < loopLead {
		return m.Lead
	}
	in := m.Then
	if m.Through {
		in.Roll = (at - loopLead) / then
	}
	return in
}
