package main

import (
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/TysonLabs/emberkeep/cmd/internal/impact"
	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/fluidity"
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

// moment is everything the time line works out at one time: the body,
// and with a preview of the hit, how the hit is felt, what it throws up,
// and how long since a blow landed on the dummy.
type moment struct {
	anim   pose.Animator
	felt   impact.Felt
	thrown impact.Effects
	glows  impact.Glows // the hit's flashes of light
	trail  impact.Trail // the swing's trail
	struck float64
	// With an aim (-aim): how far the hips have turned toward it standing
	// still, on top of the movement's facing, and whether they turn.
	hips    float64
	hipTurn bool
	// body is how far the blows' forward steps (#235) have moved the body
	// from where the playing began, in blocks along x and z; stepping is
	// the step of the blow going.
	body     [2]float64
	stepping combat.Step
	// shot is the arrow an ability effect shows (abilityfx.go).
	shot shotShown
}

// stepFrom starts the forward step of the blow the body has just begun,
// as the game does (#235): for the combo's clip, each of its steps in turn
// (#243). There are no walls or ledges here.
func (m *moment) stepFrom() {
	act, _, _, _ := m.anim.Acting()
	m.stepping = combat.TrackStep(fluidity.Tuned(), comboTrackAction(act), m.anim.Facing())
}

// clone gives a copy of the moment that shares nothing with it.
func (m moment) clone() moment {
	m.thrown = m.thrown.Clone()
	m.glows = m.glows.Clone()
	m.trail = m.trail.Clone()
	return m
}

type clip struct {
	m      pose.Motion
	body   pose.Body
	fx     preview  // how a hit is shown; the zero value shows none
	period int      // ticks before the movement starts again; 0 for never
	saves  []moment // saves[i] is the moment at tick i*saveTicks
	now    moment   // the moment at tick k
	k      int
}

func newClip(m pose.Motion, body pose.Body) *clip { return newClipWith(m, body, preview{}) }

// newClipWith lays out a movement in time, with a preview of its hit.
func newClipWith(m pose.Motion, body pose.Body, fx preview) *clip {
	c := &clip{m: m, body: body, fx: fx}
	if p := m.Period(); p > 0 {
		// Whole ticks, so that each playing starts on a tick.
		c.period = int(math.Ceil(p/tick - nearly))
	}
	first := moment{anim: pose.Animator{Body: body}, struck: neverStruck}
	first.anim.Settle(m)
	first.thrown.Surface = fx.carvedSurface(m) // the crack ring lies in the crater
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
// With a preview of the hit it goes as the game's frame does: the body
// holds while a hit lands, the hit is felt and thrown up in the moment it
// lands, and then what was thrown up moves on.
func (c *clip) step(mo *moment, k int, dt float64) {
	if c.starts(k) {
		if mo.anim.Held() {
			mo.anim.Stop() // a clip that holds holds through the rest
		}
		mo.anim.Start(c.m.Act)
		mo.body = [2]float64{} // each playing starts where the first did
		mo.stepFrom()
		if c.fx.on {
			c.fx.edits(mo) // a Build Mode break's bits, as the swing starts (#280)
		}
	}
	if dt <= nearly {
		return
	}
	at := float64(k) * tick
	if c.m.Next != nil && c.period > 0 {
		// A part may end between ticks (slash ends at 660 ms, for
		// example). Split this tick there so the next clip starts at the
		// exact end, rather than at the nearest whole tick.
		into := float64(k%c.period) * tick
		for i, end := range c.m.PartStarts() {
			if i > 0 && into < end-nearly && into+dt >= end-nearly {
				before := end - into
				c.advance(mo, at, before)
				mo.anim.StartPart(c.m, i)
				mo.stepFrom()
				at, into, dt = at+before, end, dt-before
			}
		}
	}
	c.advance(mo, at, dt)
}

// advance moves a moment through one uninterrupted part of a movement.
func (c *clip) advance(mo *moment, at, dt float64) {
	if dt <= nearly {
		return
	}
	in := c.m.Loop(at)
	c.aimAt(mo, &in, dt)
	dx, dz := mo.stepping.Advance(dt)
	mo.body[0], mo.body[1] = mo.body[0]+dx, mo.body[1]+dz
	if !c.fx.on {
		mo.anim.Advance(in, dt)
		return
	}
	act, _, _, was := mo.anim.Acting()
	mo.anim.Advance(in, mo.felt.Pass(dt))
	if _, _, _, now := mo.anim.Acting(); act != nil && act.Lands(was, now) {
		c.fx.land(mo, act)
	}
	// A dodge roll puffs at its start and its end (#204).
	if c.m.Through {
		before := in.Roll
		after := c.m.Loop(at + dt).Roll
		switch {
		case before == 0 && after > 0:
			c.fx.dodge(mo, true)
		case before > 0 && after == 0:
			c.fx.dodge(mo, false)
		}
	}
	// The swing lays its trail from its blade (#204), and stops with the
	// tuck of a dodge roll that takes it over (#202).
	if c.fx.blade != nil {
		act, _, _, since := mo.anim.Acting()
		low, tip, ok := c.fx.blade(mo.anim.Pose())
		mo.trail.Follow(dt, ok && act != nil && !heavy(act) && act.ShowsHit() && impact.TrailLays(since) && !mo.anim.Tucked(), low, tip)
	}
	c.fx.stageAbility(mo, at+dt)
	mo.thrown.Pass(dt)
	mo.glows.Pass(dt)
	mo.struck = math.Min(neverStruck, mo.struck+dt)
}

// aimAt lays the aim (-aim) on what the body does: the upper body turns
// toward it, and standing still the hips turn toward it as the game's do
// (pose.HipTurn). The body is in fighting mode, as it is when it aims.
func (c *clip) aimAt(mo *moment, in *pose.Input, dt float64) {
	if !c.fx.aimOn {
		return
	}
	facing := in.Facing + mo.hips
	if math.Hypot(in.Forward, in.Right) < 1e-3 && in.Roll == 0 {
		var turned float64
		turned, mo.hipTurn = pose.HipTurn(facing, c.fx.aim, mo.hipTurn, pose.AimNow(), dt)
		mo.hips += turned - facing
		facing = turned
	} else {
		mo.hipTurn = false // the legs follow the movement
	}
	in.Facing = facing
	in.Aim, in.Aiming = math.Remainder(c.fx.aim-facing, 2*math.Pi), true
	in.Ready = true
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
// movement that does not start again. Actions start only on whole ticks,
// but a stance's own loop may end on any millisecond and the editor's
// clock must stay on that exact loop time.
func (c *clip) length() float64 {
	if c.m.Stance != nil && c.m.Next == nil {
		return c.m.Stance.Length()
	}
	return float64(c.period) * tick
}

// cycle gives when the playing a time falls in began, and how far into
// it the time is. A time nearly at the end of a playing is the next one's
// start: nearly is in seconds, so a long loop (Ready's 2.4 s) does not
// wrap a time just inside its end.
func (c *clip) cycle(t float64) (start, into float64) {
	if c.period == 0 {
		return 0, t
	}
	p := c.length()
	n := math.Floor((t + nearly) / p)
	return n * p, t - n*p
}

// edited is the clip file the movement shows: its action's or its
// stance's, or nil.
func (c *clip) edited() *pose.Action {
	if c.m.Act != nil {
		return c.m.Act
	}
	return c.m.Stance
}

// marks gives the times in one playing that the window can jump to: the
// start, the end of the wind-up, the hit, the end of the strike and the
// end of the action. A stance has its keys; any other movement with no
// action has only its start.
func (c *clip) marks() []float64 {
	a := c.m.Act
	if s := c.m.Stance; a == nil && s != nil {
		out := []float64{0}
		for _, k := range s.Keys[1:] {
			out = append(out, k.At)
		}
		for _, k := range s.FP {
			if !slices.ContainsFunc(out, func(m float64) bool { return math.Abs(m-k.At) < nearly }) {
				out = append(out, k.At)
			}
		}
		return out
	}
	if a == nil {
		return []float64{0}
	}
	ends := c.phaseEnds()
	out := []float64{0}
	if !a.NoHit { // a clip that does not hit has only its start and end
		out = append(out, a.WindUp)
		out = append(out, c.hitTimes()...)
		out = append(out, ends[1])
	}
	out = append(out, ends[2])
	// The keys of the clip, later by the hold after the hit, as the time
	// line lays them out.
	hold := c.fx.hold(a)
	for _, k := range slices.Concat(a.Keys, a.FP) {
		at := k.At
		if hold > 0 && at > a.HitTime()+nearly {
			at += hold
		}
		if !slices.ContainsFunc(out, func(m float64) bool { return math.Abs(m-at) < nearly }) {
			out = append(out, at)
		}
	}
	return out
}

// laterHits gives the later hits of a clip of the combo (#243), in seconds
// from its start: slash up's, and the finisher's. The clip's own hit is
// slash down's. They are the combo's rules (fluidity.json), not the
// clip's, so the tools show them as the game lands them.
func laterHits(a *pose.Action) []float64 {
	f := fluidity.Tuned()
	switch comboTrackAction(a) {
	case pose.Combo:
		return []float64{f.StepHitMS(combat.StepSlashBack) / 1000, f.StepHitMS(combat.StepFinisher) / 1000}
	case pose.ComboBroken:
		return []float64{f.StepHitMS(combat.StepSlashBack) / 1000}
	}
	return nil
}

// blowShape gives the ground of the blow a clip shows at a time, in
// seconds from its start: for the combo, from the finisher's start, the
// finisher's rectangle (#243); otherwise the clip's own.
func blowShape(a *pose.Action, since float64) *pose.Action {
	f := fluidity.Tuned()
	if comboTrackAction(a) == pose.Combo && since*1000 >= f.StepStartMS(combat.StepFinisher) {
		return combat.FinisherShape(f)
	}
	return a
}

// comboTrackAction gives the built-in action whose combo rules a clip
// uses. A version is a distinct Action pointer but keeps the built-in
// action's name (pose.UseVersions), so it has the same later hits, ground
// and forward steps as the clip it previews.
func comboTrackAction(a *pose.Action) *pose.Action {
	if a == nil {
		return nil
	}
	switch a.Name {
	case pose.Combo.Name:
		return pose.Combo
	case pose.ComboBroken.Name:
		return pose.ComboBroken
	}
	return a
}

// justHit says one of the clip's hits landed less than 80 ms before a time,
// in seconds from its start: the ground is bright then.
func justHit(a *pose.Action, since float64) bool {
	for _, h := range append([]float64{a.HitTime()}, laterHits(a)...) {
		if since >= h && since < h+0.08 {
			return true
		}
	}
	return false
}

// laterLands says a later hit of a clip of the combo lands in the time
// from was to now, in seconds from the clip's start.
func laterLands(a *pose.Action, was, now float64) bool {
	return slices.ContainsFunc(laterHits(a), func(h float64) bool { return was < h && now >= h })
}

// hitTimes gives every hit of the action on the playing's clock: its own,
// and for a clip of the combo its later ones, later by the hold after the
// first hit. None for an action that shows no hit.
func (c *clip) hitTimes() []float64 {
	a := c.m.Act
	if a == nil || !a.ShowsHit() {
		return nil
	}
	hold := c.fx.hold(a)
	out := []float64{a.HitTime()}
	for _, h := range laterHits(a) {
		out = append(out, h+hold)
	}
	return out
}

// phaseEnds gives the end of the wind-up, strike and recovery on the
// clip's clock. While the hit lands the body holds, so the latter two
// come that much later. A clip that does not hit is all one part: its
// wind-up and strike end at its start.
func (c *clip) phaseEnds() [3]float64 {
	a := c.m.Act
	if a.NoHit {
		return [3]float64{0, 0, a.Length()}
	}
	hold := c.fx.hold(a)
	return [3]float64{a.WindUp, a.WindUp + a.Strike + hold, a.Length() + hold}
}

// actionTime gives how far into the action the body is at a time into the
// playing: the same up to the hit, held at the hit while the body holds,
// and that much behind after it.
func (c *clip) actionTime(into float64) float64 {
	a := c.m.Act
	hold := c.fx.hold(a)
	switch hit := a.HitTime(); {
	case hold <= 0 || into <= hit:
		return into
	case into <= hit+hold:
		return hit
	default:
		return into - hold
	}
}

// nextMark gives the first mark after a time, or before it when back is
// set; never before the start of the clip.
func (c *clip) nextMark(t float64, back bool) float64 {
	start, _ := c.cycle(t)
	return nextMarkIn(c.marks(), start, c.length(), c.period > 0, t, back)
}

// nextMarkIn gives the first mark after a time, or before it when back is
// set, never before 0: marks are times in a playing that began at start
// and lasts length, and in the playings either side when it repeats.
func nextMarkIn(marks []float64, start, length float64, repeats bool, t float64, back bool) float64 {
	var all []float64
	for _, n := range []float64{-1, 0, 1} {
		s := start + n*length
		for _, m := range marks {
			all = append(all, s+m)
		}
		if !repeats {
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
//
// Steps keep to the frame grid (multiples of stepTime) and stop at each
// mark on the way, so a mark off the grid (a first-person key at 470 ms)
// does not shift the frames after it: ten steps on and ten back come back
// to the same frame.
func (c *clip) stepFrom(t float64, back bool) float64 { return stepFromIn(c.nextMark, t, back) }

// stepFromIn is stepFrom with the marks of next.
func stepFromIn(next func(t float64, back bool) float64, t float64, back bool) float64 {
	const onGrid = 1e-6 // in frames: t is on the grid within this
	if back {
		to := math.Max(0, (math.Ceil(t/stepTime-onGrid)-1)*stepTime)
		if m := next(t, true); m >= to-nearly && m < t-nearly {
			return m
		}
		return to
	}
	to := (math.Floor(t/stepTime+onGrid) + 1) * stepTime
	if m := next(t, false); m > t+nearly && m <= to+nearly {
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
	acted := c.actionTime(into)
	if acted >= a.Length()-nearly {
		if a.Hold {
			return "held", false // the last pose, through the rest
		}
		return "rest", false
	}
	// HIT is the hit's own moment: stepping stops on it, and a sheet or -at
	// asks for it. Playing passes it between frames; the viewer shows HIT
	// on the frame that crossed it (see hitBetween).
	hit = slices.ContainsFunc(c.hitTimes(), func(h float64) bool { return math.Abs(into-h) < nearly })
	if hit && c.m.RollCancels() {
		return "cancelled", false // a dodge roll took the blow over before its hit (#202)
	}
	return a.PhaseAt(acted + nearly).String(), hit
}

// hitBetween reports whether the action's hit falls after from and no
// later than to: a frame of playing that crossed it.
func (c *clip) hitBetween(from, to float64) bool {
	a := c.m.Act
	if a == nil || !a.ShowsHit() || !(to > from) || c.m.RollCancels() {
		return false
	}
	start, _ := c.cycle(from)
	for _, h := range c.hitTimes() {
		for hit := start + h; hit <= to+nearly; hit += c.length() {
			if hit > from+nearly {
				return true
			}
			if c.period == 0 {
				break // played once: no hit after this one
			}
		}
	}
	return false
}

// moments are the names -at gives the marks of an action by, in order,
// and saying are how a sheet labels them.
var (
	moments = []string{"start", "windup", "hit", "strike", "end"}
	saying  = []string{"start", "wind-up ends", "hit", "strike ends", "end"}
)

// timeNamed gives the time a moment of -at asks for: a name in moments,
// or a number of ms from the start of the playing. It gives how a sheet
// labels the moment too, or "" for a time in ms.
func (c *clip) timeNamed(asked string) (t float64, name string, err error) {
	asked = strings.ToLower(strings.TrimSpace(asked))
	if i := slices.Index(moments, asked); i >= 0 {
		a := c.m.Act
		if a == nil {
			if i == 0 {
				return 0, saying[0], nil
			}
			return 0, "", fmt.Errorf("-at %s: the movement is not an action, so it has no %s; give a time in ms", asked, asked)
		}
		if a.NoHit && i > 0 && i < 4 {
			return 0, "", fmt.Errorf("-at %s: %s does not hit, so it has no %s; give start, end or a time in ms", asked, a.Name, asked)
		}
		hold := c.fx.hold(a)
		at := []float64{0, a.WindUp, a.HitTime(), a.WindUp + a.Strike + hold, a.Length() + hold}[i]
		if i == 2 && !a.ShowsHit() {
			return 0, "", fmt.Errorf("-at hit: the action reaches nothing, so it has no hit")
		}
		return at, saying[i], nil
	}
	ms, ok := typed(asked)
	if !ok || ms < 0 {
		return 0, "", fmt.Errorf("-at %q: give a moment by name (%s) or a time in ms from 0", asked, strings.Join(moments, ", "))
	}
	t = ms / 1000
	if l := c.length(); l > 0 && t > l+nearly {
		return 0, "", fmt.Errorf("-at %s: the movement plays for %d ms", asked, int(math.Round(l*1000)))
	}
	return t, "", nil
}
