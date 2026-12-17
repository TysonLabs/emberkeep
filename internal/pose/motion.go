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
	// Act is the action the body does while it is watched, if any. It is
	// watched from its start to its end.
	Act *Action
	// Stance is the stance the movement shows, if any: the body holds it,
	// and one playing is one turn of its loop.
	Stance *Action
}

var standing = Input{Ground: true}

// readyStanding stands in fighting mode: in the Ready stance, as the body
// is when it attacks in the game.
var readyStanding = Input{Ground: true, Ready: true}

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

	"ready": {Lead: readyStanding, Then: readyStanding, Still: 30, Stance: Ready},
	// On foot and sprinting in fighting mode: Ready held, for the
	// first-person bob.
	"ready run":    {Lead: Input{Forward: 9, Ground: true, Ready: true}, Then: Input{Forward: 9, Ground: true, Ready: true}, Still: 30},
	"ready sprint": {Lead: Input{Forward: 14, Ground: true, Ready: true}, Then: Input{Forward: 14, Ground: true, Ready: true}, Still: 30},
	"slash":        {Lead: readyStanding, Then: readyStanding, Act: Slash},
	"chop":         {Lead: readyStanding, Then: readyStanding, Act: Chop},
	"thrust":       {Lead: readyStanding, Then: readyStanding, Act: Thrust},
	"block":        {Lead: readyStanding, Then: readyStanding, Act: Block},
	"slam":         {Lead: readyStanding, Then: readyStanding, Act: Slam},
	"cast":         {Lead: readyStanding, Then: readyStanding, Act: Cast},
}

// codeMotions are the names of the movements of the code: a new
// movement's clip may not take one.
var codeMotions = func() map[string]bool {
	out := map[string]bool{}
	for n := range Motions {
		out[n] = true
	}
	return out
}()

// moveMotion is how a tool shows a new movement. A loop is held as a
// stance, in place of Ready. A clip that hits is an attack, from the
// Ready stance as the built-in attacks are; one that does not hit (an
// emote, a hit reaction, a death) is from standing.
func moveMotion(a *Action) Motion {
	switch {
	case a.Loop:
		return Motion{Lead: readyStanding, Then: readyStanding, Still: 30, Stance: a}
	case a.NoHit:
		return Motion{Lead: standing, Then: standing, Act: a}
	}
	return Motion{Lead: readyStanding, Then: readyStanding, Act: a}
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
	a.loop = nil
	if m.Stance != nil && m.Stance != Ready {
		a.loop = m.Stance // a new movement's loop, in place of Ready
	}
	for i := 0; i < leadFrames; i++ {
		a.Advance(m.Lead, StrikeFrame)
	}
	if m.Lead.Ready {
		// Fully in the stance, at the start of its loop, so a playing
		// starts where the stance's clip does.
		a.readyW, a.readyAt = 1, 0
	}
}

// Strike puts the body into a movement at the moment that shows it best in
// one picture. For an action that is the moment its hit lands, or the
// middle of its strike if it hits nothing.
func (a *Animator) Strike(m Motion) {
	a.Settle(m)
	if m.Act != nil {
		a.Start(m.Act)
		till := m.Act.HitTime()
		switch {
		case m.Act.NoHit:
			till = m.Act.Length() / 2
		case !m.Act.ShowsHit():
			till = m.Act.WindUp + m.Act.Strike/2
		}
		a.pass(m.Then, till)
		return
	}
	for i := 0; i < m.Still; i++ {
		a.Advance(m.Then, StrikeFrame)
	}
}

// pass moves the body on by a time, a frame at a time.
func (a *Animator) pass(in Input, time float64) {
	steps := int(time / StrikeFrame)
	for s := 0; s < steps; s++ {
		a.Advance(in, StrikeFrame)
	}
	if rest := time - float64(steps)*StrikeFrame; rest > 1e-9 {
		a.Advance(in, rest)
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
	var times []float64
	if m.Act != nil {
		a.Start(m.Act)
		times = m.Act.Moments(n)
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
		} else if times != nil {
			if i > 0 {
				a.pass(in, times[i]-times[i-1])
			}
		} else if i > 0 {
			a.pass(in, every)
		}
		see(i, a.Pose())
	}
}

// ActionRest is how long the body rests between one playing of an action
// and the next, in seconds.
const ActionRest = 0.7

// Play moves a movement on by a time, when it is played over and over.
// clock is how long it has been playing, in seconds. An action is begun
// again each time the body has rested after the last.
func (a *Animator) Play(m Motion, clock, dt float64) {
	if m.Act != nil && (a.act == nil || a.Held()) {
		if a.rest += dt; a.rest >= ActionRest {
			a.rest = 0
			a.Stop() // a clip that holds holds through the rest
			a.Start(m.Act)
		}
	}
	a.Advance(m.Loop(clock), dt)
}

// How long each part of a movement plays when it is shown over and over.
const (
	loopLead    = 0.9 // seconds of the lead
	loopThen    = 0.7 // seconds of the movement itself
	loopThrough = 0.5 // seconds a movement that runs Through takes
)

// Period is how long a movement takes before it starts again when it is
// played over and over, in seconds: an action and the rest after it, or a
// lead and the movement after it. A movement that is the same all the way
// through, such as a run, does not start again: its Period is 0.
func (m Motion) Period() float64 {
	switch {
	case m.Act != nil:
		return m.Act.Length() + ActionRest
	case m.Stance != nil:
		return m.Stance.Length()
	case m.Through:
		return loopLead + loopThrough
	case m.Lead != m.Then:
		return loopLead + loopThen
	}
	return 0
}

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
