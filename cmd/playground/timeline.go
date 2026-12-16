package main

import (
	"math"

	"github.com/TysonLabs/emberkeep/internal/pose"
)

// A clip is a character's movement laid out in time, so the window can go
// forward, go back and jump to any moment. The pose at a time is worked
// out from the start of the movement in fixed ticks, with the game's own
// animation code, so a time gives the same pose however it was reached:
// by playing, by stepping, by jumping or by dragging the bar. See issue
// #131.
//
// A movement with a Period starts again after it: an action plays, the
// body rests, and the action begins again. The body carries on from one
// playing to the next, as it does in play.

const (
	tick      = pose.StrikeFrame // the step the time line is worked out in, in seconds
	saveTicks = 120              // ticks between kept moments: one a second
	nearly    = 1e-9             // two times this close are the same time
)

// moment is everything the time line works out at one time.
type moment struct {
	anim pose.Animator
}

// clone gives a copy of the moment that shares nothing with it.
func (m moment) clone() moment { return m }

type clip struct {
	m      pose.Motion
	body   pose.Body
	period int      // ticks before the movement starts again; 0 for never
	saves  []moment // saves[i] is the moment at tick i*saveTicks
	now    moment   // the moment at tick k
	k      int
}

func newClip(m pose.Motion, body pose.Body) *clip {
	c := &clip{m: m, body: body}
	if p := m.Period(); p > 0 {
		// Whole ticks, so that each playing starts on a tick.
		c.period = int(math.Ceil(p/tick - nearly))
	}
	first := moment{anim: pose.Animator{Body: body}}
	first.anim.Settle(m)
	c.saves = []moment{first}
	c.now = first.clone()
	return c
}

// starts reports whether the action begins at tick k: at the start, and
// again each period.
func (c *clip) starts(k int) bool {
	return c.m.Act != nil && c.period > 0 && k%c.period == 0
}

// step moves a moment at tick k on by dt seconds, no more than a tick.
func (c *clip) step(mo *moment, k int, dt float64) {
	if c.starts(k) {
		mo.anim.Start(c.m.Act)
	}
	if dt > nearly {
		mo.anim.Advance(c.m.Loop(float64(k)*tick), dt)
	}
}

// reach brings now to tick k, from the nearest kept moment when that is
// closer than going on from now.
func (c *clip) reach(k int) {
	if i := min(k/saveTicks, len(c.saves)-1); k < c.k || i*saveTicks > c.k {
		c.now, c.k = c.saves[i].clone(), i*saveTicks
	}
	for c.k < k {
		c.step(&c.now, c.k, tick)
		c.k++
		if c.k%saveTicks == 0 && c.k/saveTicks == len(c.saves) {
			c.saves = append(c.saves, c.now.clone())
		}
	}
}

// at gives the moment at a time, in seconds from the start of the clip.
// A time before the start is the start.
func (c *clip) at(t float64) moment {
	if !(t > 0) {
		t = 0
	}
	k := int(math.Floor(t/tick + nearly))
	c.reach(k)
	mo := c.now.clone()
	c.step(&mo, k, t-float64(k)*tick)
	return mo
}

// length is how long one playing of the clip is, in seconds, or 0 for a
// movement that does not start again.
func (c *clip) length() float64 { return float64(c.period) * tick }

// cycle gives when the playing a time falls in began, and how far into
// it the time is.
func (c *clip) cycle(t float64) (start, into float64) {
	if c.period == 0 {
		return 0, t
	}
	p := c.length()
	n := math.Floor(t/p + nearly)
	return n * p, t - n*p
}

// marks gives the times in one playing that the window can jump to: the
// start, the end of the wind-up, the hit, the end of the strike and the
// end of the action. A movement with no action has only its start.
func (c *clip) marks() []float64 {
	a := c.m.Act
	if a == nil {
		return []float64{0}
	}
	out := []float64{0, a.WindUp}
	if a.Reach > 0 {
		out = append(out, a.HitTime())
	}
	return append(out, a.WindUp+a.Strike, a.Length())
}

// nextMark gives the first mark after a time, or before it when back is
// set; never before the start of the clip.
func (c *clip) nextMark(t float64, back bool) float64 {
	start, _ := c.cycle(t)
	var all []float64
	for _, n := range []float64{-1, 0, 1} {
		s := start + n*c.length()
		for _, m := range c.marks() {
			all = append(all, s+m)
		}
		if c.period == 0 {
			break // no playing before or after
		}
	}
	best := t
	if back {
		best = 0
		for _, m := range all {
			if m < t-nearly && m > best {
				best = m
			}
		}
		return best
	}
	found := false
	for _, m := range all {
		if m > t+nearly && (!found || m < best) {
			best, found = m, true
		}
	}
	return best
}

// stepFrom gives the time one frame on from t, or back when back is set,
// stopping at a mark on the way, so stepping reaches the hit exactly.
func (c *clip) stepFrom(t float64, back bool) float64 {
	if back {
		to := math.Max(0, t-stepTime)
		if m := c.nextMark(t, true); m >= to-nearly && m < t-nearly {
			return m
		}
		return to
	}
	to := t + stepTime
	if m := c.nextMark(t, false); m > t+nearly && m <= to+nearly {
		return m
	}
	return to
}

// phaseAt names the part of the playing a time is in: a part of the
// action, or rest after it. hit reports whether the hit lands in the frame
// that starts at this time.
func (c *clip) phaseAt(t float64) (phase string, hit bool) {
	a := c.m.Act
	if a == nil {
		return "", false
	}
	_, into := c.cycle(t)
	if into >= a.Length()-nearly {
		return "rest", false
	}
	hitAt := a.HitTime()
	// A mark can fall less than a frame after the hit. Stepping stops there,
	// so end HIT at that mark rather than showing it on a second step.
	hitEnd := min(hitAt+stepTime, a.WindUp+a.Strike)
	hit = a.Reach > 0 && into >= hitAt-nearly && into < hitEnd-nearly
	return a.PhaseAt(into + nearly).String(), hit
}
