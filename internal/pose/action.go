package pose

import "math"

// An action is a thing the body does on top of how it moves: a swing of a
// sword, a block, a spell. It takes over the arms and the turn of the body
// for a short time, and the legs carry on walking or standing under it.
//
// An action has three parts. In the wind-up the body draws back, which
// tells anyone watching what is coming. In the strike it goes through to
// the end, and at one moment of the strike the hit lands. In the recovery
// it comes back to rest.

// Action is one action.
type Action struct {
	Name string
	// Version is the name of a version of a built-in clip (version.go),
	// or "" for the clip itself.
	Version string
	// How long each part lasts, in seconds.
	WindUp, Strike, Recover float64
	// Hit is when the hit lands, in seconds from the start: in the strike.
	Hit float64
	// Keys are the body at chosen moments, from the start of the action to
	// its end. An action from a clip file has at least two; one with none
	// (a creature's bite) lays nothing over the pose.
	Keys []Key
	// FP is the first-person block's keys, at times of their own on the
	// same clock: none when the clip has no block (firstperson.go).
	FP []Key
	// Sounds are the clip's sound marks, in time order: a sound event each
	// and when it starts. Only the client plays them (soundmark.go).
	Sounds []SoundMark
	// Chain guides the Ember Censer's hanging lantern (chain.go).
	Chain []ChainKey
	// Full says the action may set the legs and the hips too. Otherwise it
	// is laid over the upper body, and the legs carry on under it.
	Full bool
	// Loop marks a stance that plays round and round, as long as the body
	// is in it, such as the fighting Ready: it has keys but no phases and
	// no hit, and its length is its last key's time. Blend is how long the
	// body takes to go into the stance and out of it, in seconds.
	Loop  bool
	Blend float64
	// NoHit marks a clip that plays once and does not hit, such as an
	// emote, a hit reaction or a death: it has keys but no phases and no
	// hit, and its length is its last key's time. Only a new movement
	// (Moves) can be one.
	NoHit bool
	// Hold keeps the body in the last key's pose after a clip that plays
	// once has ended, until the clip is stopped (Animator.Stop): a death
	// stays down. Only a new movement (Moves) can hold.
	Hold bool
	// Arms says which arms the action takes over: right, left. It follows
	// from the keys.
	Arms [2]bool
	// Reach is how far from the middle of the body the hit reaches with an
	// empty hand, in blocks; what is held adds its length when Armed is
	// set. An action that hits nothing has a Reach of 0.
	//
	// The shape of the hit is a sector or a rectangle. A sector has an Arc:
	// how far to each side of straight ahead it reaches, in radians. A
	// rectangle has a Wide: its whole width in blocks, centred on the way
	// the body faces. It starts at the middle of the body and is Reach
	// long. A Wide of 0 makes a sector.
	Reach, Arc, Wide float64
	Armed            bool
	// Steps says the clip moves the feet itself, as a lunge or a crouch
	// does (#478): they are not planted where they were while it plays
	// (ik.go). It is set in the code, as the hit's shape is.
	Steps bool
}

// Phase is a part of an action.
type Phase uint8

const (
	Idle Phase = iota // no action
	WindUp
	Striking
	Recovering
	Moving // the whole of a clip that does not hit (NoHit): it has no phases
)

func (p Phase) String() string {
	return [...]string{"idle", "wind-up", "strike", "recovery", "move"}[p]
}

// Length is how long the whole action lasts, in seconds.
func (a *Action) Length() float64 {
	if a.Loop || a.NoHit {
		if n := len(a.Keys); n > 0 {
			return a.Keys[n-1].At
		}
		return 0
	}
	return a.WindUp + a.Strike + a.Recover
}

// HitTime is when the hit lands, in seconds from the start.
func (a *Action) HitTime() float64 { return clamp(a.Hit, a.WindUp, a.WindUp+a.Strike) }

// ShowsHit says whether a tool shows the hit's moment: an action that
// reaches something, or a new movement (Moves) that has a hit_ms. Its
// reach and shape are code, which a new movement has not got yet, so it
// does not land.
func (a *Action) ShowsHit() bool {
	return a.Reach > 0 || (!a.Loop && !a.NoHit && Moves[a.Name] == a)
}

// Lands says whether the hit lands in the time from was to now, both in
// seconds from the start of the action. Each hit lands once.
func (a *Action) Lands(was, now float64) bool {
	return a.Reach > 0 && was < a.HitTime() && now >= a.HitTime()
}

// Hits says whether the hit reaches something. forward and right are where
// it is from the middle of the body, along the way the body faces and to
// its right, in blocks. reach is how far the hit reaches: see ReachWith.
func (a *Action) Hits(reach, forward, right float64) bool {
	switch {
	case !(reach > 0):
		return false
	case a.Wide > 0:
		return forward >= 0 && forward <= reach && math.Abs(right) <= a.Wide/2
	case a.Arc > 0:
		return math.Hypot(forward, right) <= reach && math.Abs(math.Atan2(right, forward)) <= a.Arc
	}
	return false
}

// ReachWith is how far the hit reaches with something of a length in the
// hand, in blocks.
func (a *Action) ReachWith(length float64) float64 {
	if a.Reach <= 0 {
		return 0
	}
	if a.Armed && length > 0 {
		return a.Reach + length
	}
	return a.Reach
}

// Moments gives n times to look at the action, in seconds from its start:
// from the start to just before the end. When the action hits and there are
// three moments or more, one of them is exactly when the hit lands.
func (a *Action) Moments(n int) []float64 {
	if n < 1 {
		return nil
	}
	end := a.Length() * 0.999
	out := make([]float64, n)
	hit := a.HitTime()
	if !a.ShowsHit() || n < 3 || !(hit > 0 && hit < end) {
		for i := 1; i < n; i++ {
			out[i] = end * float64(i) / float64(n-1)
		}
		return out
	}
	at := int(math.Round(float64(n-1) * hit / end))
	at = max(1, min(n-2, at))
	for i := 1; i < n; i++ {
		switch {
		case i == at:
			out[i] = hit // exactly: hit*3/3 is not always hit
		case i < at:
			out[i] = hit * float64(i) / float64(at)
		default:
			out[i] = hit + (end-hit)*float64(i-at)/float64(n-1-at)
		}
	}
	return out
}

// PhaseAt is the part of the action at a time, in seconds from its start.
func (a *Action) PhaseAt(t float64) Phase {
	phase, _ := a.at(t)
	return phase
}

// at gives the part of the action at a time, and how far through that
// part.
func (a *Action) at(t float64) (phase Phase, share float64) {
	switch {
	case t < 0 || t >= a.Length():
		return Idle, 0
	case a.NoHit:
		return Moving, t / a.Length()
	case t < a.WindUp:
		return WindUp, t / a.WindUp
	case t < a.WindUp+a.Strike:
		return Striking, (t - a.WindUp) / a.Strike
	}
	// Rounding can put the first moment of the recovery a hair before it.
	return Recovering, clamp((t-a.WindUp-a.Strike)/a.Recover, 0, 1)
}

// Start begins an action. It says no when an action is already going (a
// clip held at its end too: Stop it first), or the action has no length.
func (a *Animator) Start(act *Action) bool {
	switch {
	case a.act != nil || act == nil || act.Loop:
		return false
	case act.NoHit && !(act.Length() > 0):
		return false
	case !act.NoHit && !(act.WindUp > 0 && act.Strike > 0 && act.Recover > 0):
		return false
	}
	if a.tucked != nil {
		// The action a roll took over is not seen: the new one fades in
		// from the movement alone, not from that action.
		if a.fade.from == a.tucked {
			a.fade.from = nil
		}
		a.tucked, a.tuckW, a.tuckFor, a.endTuck = nil, 0, 0, false
	}
	a.fadeInto(act)
	a.act, a.actAt, a.holding, a.heldFor = act, 0, false, 0
	return true
}

// Stop ends the action that is going, or the clip held at its end. The
// body blends from where the action had it to what is under it, over the
// crossfade time.
func (a *Animator) Stop() {
	if a.act != nil {
		a.fadeOut(a.act, math.Min(a.actAt, a.act.Length()))
	}
	a.act, a.actAt, a.holding, a.heldFor = nil, 0, false, 0
}

// StartOver is Start with a crossfade of its own, in seconds, in place of
// the blending file's: the one-button combo (#235) blends from one blow
// into the next over its own time. A tool's time (SetFade) still wins.
func (a *Animator) StartOver(act *Action, seconds float64) bool {
	return a.withFade(seconds, func() bool { return a.Start(act) })
}

// Continue puts another clip in place of the action going, at a time of
// its own, in seconds from its start: the combo track (#243), whose clips
// share one clock. With seconds 0 the change is seamless: the clips are
// the same up to that time, so the body goes on as it was, and a
// crossfade or a dodge roll's takeover going on goes on into the new
// clip. Above 0 the body blends from the old clip, held where it was,
// into the new over that time (a tool's own time, SetFade, wins). With no
// action going it starts the clip at that time, blending from what is
// under it. It says no for a clip that cannot be an action, or a time
// outside it.
func (a *Animator) Continue(act *Action, at, seconds float64) bool {
	switch {
	case act == nil || act.Loop || act.NoHit || !(act.WindUp > 0 && act.Strike > 0 && act.Recover > 0):
		return false
	case !(at >= 0) || at >= act.Length() || !(seconds >= 0) || math.IsInf(seconds, 0):
		return false
	case a.act == nil:
		if !a.withFade(seconds, func() bool { return a.Start(act) }) {
			return false
		}
		a.actAt = at
		return true
	}
	old, was := a.act, a.actAt
	a.holding, a.heldFor = false, 0
	if a.tucked == old {
		a.tucked = act // the roll takes the new clip over as far as the old
	}
	a.act, a.actAt = act, at
	if seconds > 0 {
		length := seconds
		if a.fadeOwn {
			length = a.fadeOver
		}
		a.fade = fade{from: old, fromName: old.Name, at: math.Min(was, old.Length()), length: length}
		a.fade.on = a.fade.length > 0
	}
	return true
}

// StopOver is Stop with a crossfade of its own, in seconds: a
// late-recovery move cancel (#235) blends the upper body from the blow to
// what is under it over its own time.
func (a *Animator) StopOver(seconds float64) {
	a.withFade(seconds, func() bool { a.Stop(); return true })
}

// withFade runs do with every crossfade taking seconds, unless a tool set
// a time of its own.
func (a *Animator) withFade(seconds float64, do func() bool) bool {
	if a.fadeOwn || !(seconds >= 0) || math.IsInf(seconds, 0) {
		return do()
	}
	a.fadeOwn, a.fadeOver = true, seconds
	defer func() { a.fadeOwn, a.fadeOver = false, 0 }()
	return do()
}

// EndTucked ends an action a dodge roll has taken over (Tucked), so its
// timer holds nothing more: a roll in the late-recovery window (#235). It
// ends once the roll has taken it over wholly, within the crossfade to
// the roll (80 ms), so the body blends to the roll exactly as before and
// never shows the action again. It does nothing to an action not tucked.
func (a *Animator) EndTucked() {
	if !a.Tucked() {
		return
	}
	if a.tuckW < 1 {
		a.endTuck = true
		return
	}
	a.act, a.actAt, a.fade = nil, 0, fade{}
	a.tucked, a.tuckW, a.tuckFor, a.endTuck = nil, 0, 0, false
}

// Held says whether a clip that holds (Action.Hold) has ended and holds
// its last pose.
func (a *Animator) Held() bool {
	return a.act != nil && a.act.Hold && a.actAt >= a.act.Length()
}

// Acting gives the action that is going, the part of it, how far through
// that part, and how long since it began. With no action, it gives nil and
// Idle.
func (a *Animator) Acting() (act *Action, phase Phase, share, since float64) {
	if a.act == nil {
		return nil, Idle, 0, 0
	}
	phase, share = a.act.at(a.actAt)
	return a.act, phase, share, a.actAt
}

// act moves the action on by a time, and ends it when it is over.
func (a *Animator) advanceAction(dt float64) {
	if a.act == nil {
		return
	}
	if a.holding {
		a.heldFor += dt
		return
	}
	if a.actAt += dt; a.actAt >= a.act.Length() {
		if a.act.Hold {
			a.actAt = a.act.Length() // the last pose stays until Stop
			return
		}
		a.fadeOut(a.act, a.act.Length())
		a.act = nil
	}
}

// overlay lays the action over a pose of the body.
// Under gives the pose of the movement alone, without the action laid over
// it: what a joint a key leaves out follows. The clip editor keys a pose
// against it.
func (a *Animator) Under() Pose {
	c := *a
	c.act, c.fade, c.plantW, c.plantShown = nil, fade{}, 0, 0
	return c.Pose()
}

// overlay lays the action over a pose of the body, and the clip it is
// fading out of, if any. While the body moves (move above 0) the layer
// mask keeps the movement's own pose in the bones it gives less than 1.
func (a *Animator) overlay(p *Pose, move float64) {
	fading := a.fade.on && a.fade.length > 0
	if a.act == nil && !fading {
		return
	}
	under, underOff := *p, Offsets{}
	if a.fp != nil {
		underOff = *a.fp
	}
	if a.act != nil {
		a.layClip(a.act, a.actAt, a.wrapFrom(), a.Held(), p, a.fp)
		a.maskClip(p, &under, a.act.Name, move)
	}
	if fading {
		// From the clip faded out of, as it was left, to what is laid now:
		// joints and first-person placement alike.
		out, outOff := under, underOff
		if f := a.fade.from; f != nil {
			off := &outOff
			if a.fp == nil {
				off = nil
			}
			a.layClip(f, a.fade.at, a.fade.at, a.fade.at >= f.Length(), &out, off)
			a.maskClip(&out, &under, f.Name, move)
		}
		k := ease(a.fade.since / a.fade.length)
		mixFrom(p, &out, k)
		if a.fp != nil {
			for side := range a.fp {
				for c := range a.fp[side] {
					a.fp[side][c] = outOff[side][c] + (a.fp[side][c]-outOff[side][c])*k
				}
			}
		}
	}
	// The relaxed rest (#270): a blow comes up from the relaxed pose, with
	// the Ready guard coming in under it, over the relaxed block's time:
	// the joints its own keys set from its first key too. Third person.
	if k := a.guardIn(); k < 1 && a.act != nil {
		mixFrom(p, &under, k)
	}
	// A dodge roll takes the action over (issue #202): the body blends
	// from the action to what is under it, joints and placement alike.
	if h := a.tuckShare(); h > 0 {
		mixFrom(p, &under, 1-h)
		if a.fp != nil {
			for side := range a.fp {
				for c := range a.fp[side] {
					a.fp[side][c] = underOff[side][c] + (a.fp[side][c]-underOff[side][c])*(1-h)
				}
			}
		}
	}
	// Reduced motion: the action moves only part of the way from what is
	// under it, joints and placement alike.
	if w := a.travel; w > 0 && w < 1 {
		mixFrom(p, &under, w)
		if a.fp != nil {
			for side := range a.fp {
				for c := range a.fp[side] {
					a.fp[side][c] = underOff[side][c] + (a.fp[side][c]-underOff[side][c])*w
				}
			}
		}
	}
}

// maskClip lays a clip's layer mask on its pose. This is done before a
// crossfade, so clips with different masks each keep their own share of
// the movement throughout the fade.
func (a *Animator) maskClip(p, under *Pose, clip string, move float64) {
	if w, all1 := jointWeights(clip, move); !all1 {
		for j := range w {
			w[j] = 1 - w[j] // the share of the way back to the movement
		}
		mixEach(p, under, &w)
	}
}

// layClip lays a clip's keys over a pose at a time from its start: its
// last key's exact pose when held is set (a clip held at its end, or one
// that has ended). since is when a blend of the clip that still goes on
// began, or at for none (layFrom). off, when not nil, takes its
// first-person block's placement, and the pose its first-person joints.
func (a *Animator) layClip(c *Action, at, since float64, held bool, p *Pose, off *Offsets) {
	if held {
		if len(c.Keys) > 0 {
			layKey(&c.Keys[len(c.Keys)-1], p, c.Full, false)
		}
		if off != nil && c != a.fpSkip && len(c.FP) > 0 {
			layFPKey(&c.FP[len(c.FP)-1], p, off)
		}
		return
	}
	layFrom(c.Keys, at, since, p, c.Full, false)
	if off != nil && c != a.fpSkip {
		layFP(c.FP, at, p, off)
	}
}

// wrapFrom gives when the earliest blend of the action going that still
// goes on began, in seconds from the action's start: a crossfade into it,
// a dodge roll taking it over, or the legs' layer mask changing as the
// body starts or stops moving. With none it is now. A joint that wraps
// is laid on from that time the same way round (layFrom), so a blend
// over the combo's half-turn wrap (#243) does not unwind.
func (a *Animator) wrapFrom() float64 {
	from := a.actAt
	if a.fade.on && a.fade.from != a.act {
		from = math.Min(from, a.actAt-a.fade.since)
	}
	if a.tucked == a.act && a.tuckW < 1 {
		from = math.Min(from, a.actAt-a.tuckW*a.tuckFor)
	}
	if a.layerMove > 0 && a.layerMove < 1 {
		from = math.Min(from, a.actAt-(a.clock-a.moveSince))
	}
	return from
}

// stance lays the fighting Ready over the movement, as far as the body has
// gone into it. Actions are laid over it in turn, so an action's joints
// that a key leaves out follow Ready: an attack starts from Ready and goes
// back to it. In the air and in the water the movement's own arms win.
func (a *Animator) stance(p *Pose, move float64) {
	st := a.stanceClip()
	w := ease(a.readyW) * a.guard() * (1 - a.air) * (1 - a.swim)
	if w <= 0 || len(st.Keys) < 2 || !(st.Length() > 0) {
		return
	}
	laid, off := a.layStance(st, math.Mod(a.readyAt, st.Length()), *p)
	// The loop plays only while the body stands still (#232). On foot it
	// holds the loop's first key, so a walk, a run or a sprint keeps a
	// still Ready over its stride. The change takes the blending file's
	// crossfade between the stance and walking, as layerMove does.
	if moving := ease(a.layerMove); moving > 0 {
		held, heldOff := a.layStance(st, 0, *p)
		mixToward(&laid, &held, moving)
		for side := range off {
			for c := range off[side] {
				off[side][c] += (heldOff[side][c] - off[side][c]) * moving
			}
		}
	}
	if a.fp != nil && len(st.FP) > 0 && a.fpSkip != st {
		for side := range off {
			for c := range off[side] {
				a.fp[side][c] += (off[side][c] - a.fp[side][c]) * w
			}
		}
	}
	// While the body moves, the layer mask keeps the movement in the bones
	// it gives less than 1: the stance's shifts of the legs give way to
	// the stride.
	ws, all1 := jointWeights(st.Name, move)
	if all1 {
		mixToward(p, &laid, w)
		return
	}
	for j := range ws {
		ws[j] *= w
	}
	mixEach(p, &laid, &ws)
}

// layStance gives a stance's keys laid over a pose at a time in its loop,
// and, while FirstPerson works out a pose, its first-person block's
// placement over the offsets so far.
func (a *Animator) layStance(st *Action, at float64, under Pose) (Pose, Offsets) {
	laid, off := under, Offsets{}
	lay(st.Keys, at, &laid, st.Full, false)
	if a.fp != nil {
		off = *a.fp
		if len(st.FP) > 0 && a.fpSkip != st {
			layFP(st.FP, at, &laid, &off)
		}
	}
	return laid, off
}

// advanceStance moves the body into the Ready stance or out of it, over
// the stance's blend time, and the stance's own loop on. A dodge roll
// leaves the stance, and the body goes back into it after. While the body
// is wholly on the move the loop waits at its start, so it plays again
// from its first key when the body stands still (#232).
func (a *Animator) advanceStance(in Input, dt float64) {
	// At one speed, so the blend takes exactly Blend; the stance eases it.
	st := a.stanceClip()
	advance := func(w *float64, target float64) {
		if step := dt / st.Blend; st.Blend > 0 && math.Abs(target-*w) > step {
			*w += math.Copysign(step, target-*w)
		} else {
			*w = target
		}
	}
	mode := b2f(in.Ready)
	advance(&a.armedW, mode)
	// A dodge roll leaves the Ready stance, but not Fighting Mode: the
	// relaxed carry and the items return with the roll itself, not with a
	// second stance blend after it.
	target := mode
	if in.Roll > 0 {
		target = 0
	}
	advance(&a.readyW, target)
	if a.readyW > 0 && a.layerMove < 1 {
		a.readyAt += dt
		if l := st.Length(); l > 0 {
			a.readyAt = math.Mod(a.readyAt, l)
		}
	} else {
		a.readyAt = 0
	}
}

// stanceClip is the stance Input.Ready takes the body into: Ready, or for
// a tool a new movement's loop (Settle sets it).
func (a *Animator) stanceClip() *Action {
	if st := a.resting.Ready(); st != nil {
		return st // a weapon's own Ready (#341)
	}
	// A -data reload can remove the movement or turn the same preserved
	// *Action into a clip that no longer loops. Do not keep using that
	// cached pointer as a stance.
	if a.loop != nil && a.loop.Loop && Moves[a.loop.Name] == a.loop {
		return a.loop
	}
	return Ready
}

// Stance gives how far the body is in the Ready stance, from 0 to 1, and
// how far through the stance's loop, in seconds.
func (a *Animator) Stance() (weight, at float64) { return a.readyW, a.readyAt }

// UnderStance gives the pose of the movement alone, with neither the
// stance nor an action laid over it: what the stance's keys are laid on.
func (a *Animator) UnderStance() Pose {
	c := *a
	c.act, c.readyW, c.fade, c.plantW, c.plantShown = nil, 0, fade{}, 0, 0
	return c.Pose()
}

// The actions that can be asked for by name. Their timing and their keys
// come from the clip files in data/animation, read when the program
// starts (see clipfile.go); what each hits is set here, in the code, as
// issue #131 keeps the hit shapes out of the files.
var (
	Slash = &Action{Name: "slash", Reach: 3.0, Arc: 65 * math.Pi / 180, Armed: true} // 4.5 blocks with the arming sword
	// Combo is the whole one-button combo (#243) as one clip: slash down,
	// slash up, then the shield finisher, back to Ready at its end. Its
	// clip, combo.json, is the slash's up to the split (410 ms), so the
	// game changes from the slash into it there with no seam. Its hit and
	// shape are the slash's: the hits of the later steps and their shapes
	// are the combo's rules (internal/combat), not the clip's.
	Combo = &Action{Name: "combo", Reach: 3.0, Arc: 65 * math.Pi / 180, Armed: true}
	// ComboBroken is the combo broken after its second hit: slash down and
	// slash up, then back to Ready. Its clip is the combo's up to the
	// second split (910 ms).
	ComboBroken = &Action{Name: "combo-broken", Reach: 3.0, Arc: 65 * math.Pi / 180, Armed: true}
	Chop        = &Action{Name: "chop", Reach: 2.5, Arc: 25 * math.Pi / 180, Armed: true}   // 4.0 blocks with the arming sword
	Thrust      = &Action{Name: "thrust", Reach: 3.5, Arc: 15 * math.Pi / 180, Armed: true} // 5.0 blocks with the arming sword
	Block       = &Action{Name: "block"}
	// Slam drives the shield forward. It is the shield's own blow: the
	// length of the weapon in the other hand adds nothing to its reach. It
	// hits a straight strip of ground in front, 6 blocks long and 3 wide.
	Slam = &Action{Name: "slam", Reach: 6, Wide: 3}
	Cast = &Action{Name: "cast"}
	// The Bow's own clips (#341). BowShot is one arrow: its wind-up is
	// the draw, which the game holds while the attack button is held
	// (Animator.Hold), its strike the release, when the arrow leaves,
	// and its recovery the follow-through. Volley lifts the bow high for
	// Rain of Arrows. They hit nothing where the body stands: what they
	// throw is the weapon's shot or spot (internal/combat).
	BowShot = &Action{Name: "bow-shot"}
	Volley  = &Action{Name: "volley"}
	// The Fire Staff's own clips (#342). StaffBolt points the staff and
	// throws a Lantern Bolt from its head. StaffCast raises the staff high
	// over the chosen spot for Burning Ground: its wind-up is the cast
	// bar, and the flames start at its hit.
	StaffBolt = &Action{Name: "staff-bolt"}
	StaffCast = &Action{Name: "staff-cast"}
	// The Ember Censer's own clips (#343). CenserSwing swings the censer
	// forward and sends the Hearth-Mend ahead. Blessing whirls it
	// once overhead for Ring of Embers.
	CenserSwing = &Action{Name: "censer-swing"}
	Blessing    = &Action{Name: "blessing"}
	// Each other skill of the Ember Censer has a body of its own (#478):
	// CenserHug holds the lantern close for Warm Glow, CenserSpin turns
	// once on one toe and opens the arms for Ember Shield, CenserBlow
	// blows over it for Drowsy Smoke, and CenserSet stands it on the
	// ground for Rekindle. Their timings are those of the clips the skills
	// played before: Blessing's, and CenserSwing's for CenserBlow.
	CenserHug  = &Action{Name: "censer-hug"}
	CenserSpin = &Action{Name: "censer-spin"}
	CenserBlow = &Action{Name: "censer-blow"}
	CenserSet  = &Action{Name: "censer-set"}
	// CenserMend is Hearth-Mend and CenserPulse is Sanctuary Pulse (#606):
	// CenserSwing and Blessing, quicker, until design draws their own.
	CenserMend  = &Action{Name: "censer-mend"}
	CenserPulse = &Action{Name: "censer-pulse"}
	// The weapon skills' own clips (#371 S5, docs/skills.md). Spin turns
	// the whole body round with the sword held out, for Spin Slash;
	// ShieldBang bangs the sword's pommel on the raised shield, for
	// Shield Bang; ShieldCharge leans in behind the shield for Shield
	// Charge's dash, and hits the slam's strip; BowLeap hops back for Leap
	// Back. What Spin Slash and Shield Bang hit is their circle round the
	// body (Skill.Around), not the clip's reach, and the dashes' moves are
	// the skill's (Skill.Move).
	Spin         = &Action{Name: "spin"}
	ShieldBang   = &Action{Name: "shield-bang"}
	ShieldCharge = &Action{Name: "shield-charge", Reach: 6, Wide: 3}
	BowLeap      = &Action{Name: "bow-leap"}
	// A body of its own for each of the Bow's shots (#478): BowTriple sits
	// wide with the bow laid flat, BowPierce sinks back and lunges,
	// BowSnare goes down on one knee. They have BowShot's timing.
	BowTriple = &Action{Name: "bow-triple"}
	BowPierce = &Action{Name: "bow-pierce"}
	BowSnare  = &Action{Name: "bow-snare"}
	// BowVolley is Volley (#606): BowTriple's body in a fifth of a second.
	BowVolley = &Action{Name: "bow-volley"}
)

// Actions are the actions by name.
var Actions = map[string]*Action{"slash": Slash, "combo": Combo, "combo-broken": ComboBroken, "chop": Chop, "thrust": Thrust, "block": Block, "slam": Slam, "cast": Cast, "bow-shot": BowShot, "volley": Volley, "staff-bolt": StaffBolt, "staff-cast": StaffCast, "censer-swing": CenserSwing, "blessing": Blessing,
	"spin": Spin, "shield-bang": ShieldBang, "shield-charge": ShieldCharge, "bow-leap": BowLeap,
	"censer-hug": CenserHug, "censer-spin": CenserSpin, "censer-blow": CenserBlow, "censer-set": CenserSet, "censer-mend": CenserMend, "censer-pulse": CenserPulse,
	"bow-triple": BowTriple, "bow-pierce": BowPierce, "bow-snare": BowSnare, "bow-volley": BowVolley}

// Ready is the fighting stance: the sword up and the shield in front,
// held while the body is in fighting mode (Input.Ready). Its keys come
// from data/animation/ready.json.
var Ready = &Action{Name: "ready", Loop: true}

// Stances are the stances by name: clips that loop, under the actions.
var Stances = map[string]*Action{"ready": Ready,
	// The Bow's own idle and Ready (#341, weaponrest.go).
	"bow-idle": {Name: "bow-idle", Loop: true}, "bow-ready": {Name: "bow-ready", Loop: true},
	// The Fire Staff's planted idle, forward carry and Ready (#342).
	"staff-idle": {Name: "staff-idle", Loop: true}, "staff-run": {Name: "staff-run", Loop: true},
	"staff-ready": {Name: "staff-ready", Loop: true},
	// The Ember Censer's swaying idle and Ready (#343).
	"censer-idle": {Name: "censer-idle", Loop: true}, "censer-ready": {Name: "censer-ready", Loop: true}}

// Moves are the new movements: clips read from files whose names no
// built-in action or stance has, such as an emote, a hit reaction or a
// death (docs/animation.md, "Adding a new movement"). UseClips fills them,
// and puts each in Motions, so the playground lists and plays it. The game
// plays one only when gameplay code starts it.
var Moves = map[string]*Action{}

// BuildSwing is the name of Build Mode's swing (#280): the short swing of
// the right arm on each place and break, data/animation/build-swing.json.
// It is a new movement that does not hit: the game plays it when the
// player places or breaks, and plays nothing when a data folder has no
// such clip.
const BuildSwing = "build-swing"

// AllClips gives every clip by name: the built-in actions and stances,
// and the new movements.
func AllClips() map[string]*Action {
	out := Clips()
	for n, a := range Moves {
		out[n] = a
	}
	return out
}

// Clips gives every built-in action and stance, by name: each has a clip
// file, which the program needs to start.
func Clips() map[string]*Action {
	out := make(map[string]*Action, len(Actions)+len(Stances))
	for n, a := range Actions {
		out[n] = a
	}
	for n, a := range Stances {
		out[n] = a
	}
	return out
}

// A crossfade (issue #202): when the clip the body shows gives way to
// another, the body blends from the first, held as it was left, to the
// second over the time the blending file gives the pair. With no time
// for the pair it snaps, as before.
type fade struct {
	on       bool
	from     *Action // the clip faded out of; nil for the stance or the movement alone
	fromName string  // its name, or the stance's, FadeStand or FadeWalk
	at       float64 // where in from the body was left, in seconds
	since    float64 // seconds since the fade began
	length   float64 // seconds it takes
}

// crossfade gives the time to fade from one name to another: the blending
// file's, or a tool's own (SetFade).
func (a *Animator) crossfade(from, to string) float64 {
	if a.fadeOwn {
		return a.fadeOver
	}
	return Crossfade(from, to)
}

// SetFade makes every crossfade of the animator take a time of its own,
// in seconds, in place of the blending file's: for a tool's preview
// (-blend). Below 0 goes back to the file's times.
func (a *Animator) SetFade(seconds float64) {
	a.fadeOwn, a.fadeOver = seconds >= 0 && !math.IsInf(seconds, 0), seconds
}

// restName is what is under an action: the stance the body is in, or
// walking or standing.
func (a *Animator) restName() string {
	switch {
	case a.readyW > 0:
		return a.stanceClip().Name
	case a.layerMove >= 0.5:
		return FadeWalk
	}
	return FadeStand
}

// fadeOut starts a fade from a clip, left at a time, to what is under it.
func (a *Animator) fadeOut(from *Action, at float64) {
	a.fade = fade{from: from, fromName: from.Name, at: at, length: a.crossfade(from.Name, a.restName())}
	a.fade.on = a.fade.length > 0
}

// fadeInto starts the fade into an action that starts: from the clip a
// fade is going from, if one is, or else from the stance or the movement.
func (a *Animator) fadeInto(act *Action) {
	if a.fade.on {
		// The pair's own time, from the same share of the way: the body
		// does not jump back to the old clip's pose, and the rest of the
		// way takes the rest of the pair's time.
		share := a.fade.since / a.fade.length
		if !(a.fade.length > 0) {
			share = 0
		}
		a.fade.length = a.crossfade(a.fade.fromName, act.Name)
		a.fade.since = share * a.fade.length
		a.fade.on = a.fade.length > 0 && a.fade.since < a.fade.length
		return
	}
	name := a.restName()
	a.fade = fade{fromName: name, length: a.crossfade(name, act.Name)}
	a.fade.on = a.fade.length > 0
}

// advanceFade moves a fade on by a time, and ends it when it is over.
func (a *Animator) advanceFade(dt float64) {
	if !a.fade.on {
		return
	}
	if a.fade.since += dt; a.fade.since >= a.fade.length {
		a.fade = fade{}
	}
}

// Fading gives the clip the body is fading out of, by name (a clip, a
// stance, FadeStand or FadeWalk), and how far through the fade, from 0
// to 1. With no fade it gives "" and 1.
func (a *Animator) Fading() (from string, share float64) {
	if !a.fade.on {
		return "", 1
	}
	return a.fade.fromName, a.fade.since / a.fade.length
}
