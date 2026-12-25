package main

import (
	"errors"
	"fmt"
	"math"
	"slices"
	"sort"

	"github.com/TysonLabs/emberkeep/internal/creature"
	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/rig"
)

// A creature's clips are played, posed and edited as a person's are
// (issue #131): its movement is laid out in time on the bar, its joints
// are set by hand on the joints' panel, and the clip editor's keys key,
// move, ease and delete its keys and move its hit and the ends of its
// phases. The changes go through the editor's own undo and save. This
// file holds what is a creature's own: its time line, its joints' rows,
// and its changes. See "A creature's clips" in docs/playground.md.

// beast gives the creature joint of a creature's row.
func (r row) beast() *creature.Joint { return &r.k.Joints[r.ch] }

// sliderBounds gives how far a row's slider goes: its bounds, or for a
// turn that spins, once round each way.
func (r row) sliderBounds() (lo, hi float64) {
	if r.k != nil && r.beast().Spin {
		return -360, 360
	}
	return r.bounds()
}

// sign says what a positive value of a creature's row does, as
// docs/models.md gives the signs, and how far it may go.
func (r row) sign() string {
	if j := r.joint(); j != nil {
		return fmt.Sprintf("%s; %v to %v", j.of.Sign, j.lo, j.hi)
	}
	if r.k == nil {
		return ""
	}
	j := r.beast()
	var plus string
	switch j.Move {
	case creature.MoveUp:
		plus = "+ is up, in blocks"
	case creature.MoveForward:
		plus = "+ is forwards, in blocks"
	case creature.MoveSide:
		plus = "+ is to the right, in blocks"
	case creature.MoveSquash:
		plus = "1 is its own height"
	default:
		plus = map[rig.Axis]string{rig.Pitch: "+ raises the front", rig.Yaw: "+ turns right", rig.Tilt: "+ tips the right side down"}[j.Axis]
		if j.Flip {
			plus = map[rig.Axis]string{rig.Yaw: "+ turns left (mirrored)", rig.Tilt: "+ tips the left side down (mirrored)"}[j.Axis]
		}
	}
	if j.Spin {
		return plus + "; it spins"
	}
	return fmt.Sprintf("%s; %v to %v", plus, j.Lo, j.Hi)
}

// beastMotions gives the movements a creature can be shown in: those
// every creature has, then each of its clips that is not its attack's.
func beastMotions(k *creature.Kind) []string {
	out := creature.MotionNames()
	attack, err := attackOf(k)
	if isExternal(k) && (attack == nil || err != nil) {
		out = slices.DeleteFunc(out, func(name string) bool { return creature.Motions[name].Attack })
	}
	var more []string
	for name, c := range k.Clips {
		if c != attack && !slices.Contains(out, name) {
			more = append(more, name)
		}
	}
	sort.Strings(more)
	return append(out, more...)
}

// beastClip gives the clip the creature's movement plays: its attack's,
// one of its clips, or nil for a movement of its gait alone.
func (v *viewer) beastClip() *creature.Clip {
	k := v.beast.Kind
	if k == nil || v.motion < 0 || v.motion >= len(v.motions) {
		return nil
	}
	return clipOf(k, v.motions[v.motion])
}

// beastMotion gives the movement of the gait under the clip.
func (v *viewer) beastMotion() creature.Motion {
	return gaitUnder(v.beastClip(), v.motions[v.motion])
}

// beastPeriod gives how long one playing of a creature's clip is: a loop
// once round, or an action and the rest after it.
func beastPeriod(c *creature.Clip) float64 {
	if c.Loop {
		return c.Length()
	}
	return c.Length() + creature.AttackRest
}

// beastCycle gives when the playing a time falls in began, and how far
// into it the time is.
func beastCycle(c *creature.Clip, t float64) (start, into float64) {
	p := beastPeriod(c)
	n := math.Floor(t/p + nearly)
	return n * p, t - n*p
}

// showBeast puts the creature where the clock is in its clip.
func (v *viewer) showBeast() {
	if spinning {
		return
	}
	c := v.beastClip()
	if c == nil {
		return
	}
	_, into := beastCycle(c, v.clock)
	v.beast.Show(v.beastMotion(), c, into)
}

// beastMarks gives the times in one playing of a creature's clip that the
// window can jump to: its start, the end of its wind-up, its hit, the end
// of its strike, its end, and its keys.
func beastMarks(c *creature.Clip) []float64 {
	out := []float64{0}
	if !c.Loop {
		out = append(out, c.WindUp, c.Hit, c.OpenEnd(), c.Length())
	}
	for _, k := range c.Keys {
		out = append(out, k.At)
	}
	slices.Sort(out)
	return slices.CompactFunc(out, func(a, b float64) bool { return math.Abs(a-b) < nearly })
}

// beastPhase names the part of the playing the clock is in, and whether
// it is at the hit.
func (v *viewer) beastPhase() (phase string, hit bool) {
	c := v.beastClip()
	if c == nil || c.Loop {
		return "", false
	}
	_, into := beastCycle(c, v.clock)
	switch {
	case into >= c.Length()-nearly:
		return "rest", false
	case into < c.WindUp:
		phase = "wind-up"
	case into < c.OpenEnd():
		phase = "strike"
	default:
		phase = "recovery"
	}
	return phase, c.Area != nil && math.Abs(into-c.Hit) < nearly
}

// timed reports whether the movement shown is laid out on the bar: a
// person's, or a creature's clip.
func (v *viewer) timed() bool {
	if v.beast.Kind != nil {
		return v.beastClip() != nil
	}
	return v.clip != nil
}

// beastEditing gives the creature and the clip being posed, and how far
// into the clip the moment is, when a creature is posed at a moment of a
// clip.
func (v *viewer) beastEditing() (k *creature.Kind, c *creature.Clip, t float64, ok bool) {
	k, c = v.posed.kind, v.beastClip()
	if !v.posed.on || k == nil || k != v.beast.Kind || c == nil {
		return nil, nil, 0, false
	}
	_, into := beastCycle(c, v.clock)
	if c.Loop {
		return k, c, math.Min(into, c.Length()), true
	}
	if into > c.Length()+nearly {
		return nil, nil, 0, false // resting after the clip
	}
	return k, c, math.Min(into, c.Length()), true
}

// beastClockAt gives the clock's time, in this playing, of a time into
// the creature's clip.
func (v *viewer) beastClockAt(t float64) float64 {
	start, _ := beastCycle(v.beastClip(), v.clock)
	return start + t
}

// reposeBeast takes the creature's joints to set from the moment shown.
func (v *viewer) reposeBeast() {
	paused := v.posed.paused
	v.posed.startBeast(v.beast.Kind, v.beast.Values(nil), v.describe())
	v.posed.paused = paused
	v.ed.posedAt = v.clock
}

// changeBeast makes a change to the creature's clip being posed. The
// creature's own checks, those of its clip files, judge it: a change
// they refuse changes nothing and says why.
func (v *viewer) changeBeast(done string, do func(k *creature.Kind, c *creature.Clip, t float64) error) {
	k, c, t, ok := v.beastEditing()
	if !ok {
		v.ed.say("go to a moment of a clip, and pose (P), to change it", true)
		return
	}
	if isExternal(k) {
		v.ed.say("a -creature-dir creature is shown as its files are: change its clip's file, and it plays here again", true)
		return
	}
	before := snapshot{bkind: k, bclip: c, bstate: c.State(), bvals: slices.Clone(v.posed.vals)}
	if err := k.Edit(c, func() error { return do(k, c, t) }); err != nil {
		v.ed.say(err.Error(), true)
		return
	}
	v.ed.undo = append(v.ed.undo, before)
	v.ed.redo = nil
	v.markBeastDirty(k, c)
	v.ed.say(done, false)
	v.relayout()
}

func (v *viewer) markBeastDirty(k *creature.Kind, c *creature.Clip) {
	if v.ed.beastDirty == nil {
		v.ed.beastDirty = map[*creature.Clip]*creature.Kind{}
	}
	v.ed.beastDirty[c] = k
}

// keyBeast keys the creature's joints set by hand into the key at the
// moment shown, making the key when there is none, as keyPose does for
// a person.
func (v *viewer) keyBeast() {
	var set []int
	for _, r := range v.posed.rows() {
		if v.posed.changed(r) {
			set = append(set, r.ch)
		}
	}
	vals, at := slices.Clone(v.posed.vals), slices.Clone(v.posed.valsAt)
	v.changeBeast("keyed", func(k *creature.Kind, c *creature.Clip, t float64) error {
		i := c.KeyAt(t)
		if i < 0 {
			var err error
			if i, err = k.AddKey(c, t, at); err != nil {
				return err
			}
		} else if len(set) == 0 {
			return errors.New("a key is already here: set a joint first, then K")
		}
		for _, j := range set {
			if err := k.KeyJoint(c, i, j, vals[j]); err != nil {
				return err
			}
		}
		return nil
	})
}

// beastKeyHere gives the key of a creature's clip at a time, or says
// there is none.
func beastKeyHere(c *creature.Clip, t float64) (int, error) {
	if i := c.KeyAt(t); i >= 0 {
		return i, nil
	}
	return -1, errors.New("no key here: ] and [ go to the keys")
}

// The clip editor's keys, for a creature: what each does to its clip.

func (v *viewer) unsetBeastRow() {
	r := v.posed.row()
	v.changeBeast(r.name()+" left to what is under it", func(_ *creature.Kind, c *creature.Clip, t float64) error {
		i, err := beastKeyHere(c, t)
		if err != nil {
			return err
		}
		if _, set := c.Keys[i].Value(r.k, r.ch); !set {
			return fmt.Errorf("this key does not set %s", r.name())
		}
		return c.UnsetJoint(i, r.ch)
	})
}

func (v *viewer) deleteBeastKey() {
	v.changeBeast("key deleted", func(_ *creature.Kind, c *creature.Clip, t float64) error {
		i, err := beastKeyHere(c, t)
		if err != nil {
			return err
		}
		return c.DeleteKey(i)
	})
}

func (v *viewer) easeBeastKey() {
	v.changeBeast("easing changed", func(_ *creature.Kind, c *creature.Clip, t float64) error {
		i := c.KeyBefore(t)
		if i == len(c.Keys)-1 {
			i-- // at the end: the easing into it
		}
		if i < 0 {
			return errors.New("no key before this moment")
		}
		return c.SetEase(i, pose.NextEase(c.Keys[i].Ease))
	})
}

// moveBeastKey moves the key at the moment shown, and the time with it.
func (v *viewer) moveBeastKey(by float64) {
	var to float64
	v.changeBeast("key moved", func(_ *creature.Kind, c *creature.Clip, t float64) error {
		i, err := beastKeyHere(c, t)
		if err != nil {
			return err
		}
		to = c.Keys[i].At + by
		return c.MoveKey(i, to)
	})
	if !v.ed.noteBad {
		v.clock = v.beastClockAt(math.Round(to*1000) / 1000)
		v.showBeast()
		v.reposeBeast()
	}
}

// beastPhaseKey moves the hit (0) or the end of a phase (1 to 3) of the
// creature's clip to the moment shown.
func (v *viewer) beastPhaseKey(which int) {
	words := []string{"the hit moved here", "the wind-up ends here", "the strike ends here", "the clip ends here"}
	v.changeBeast(words[which], func(k *creature.Kind, c *creature.Clip, t float64) error {
		switch which {
		case 0:
			return k.SetHit(c, t)
		case 1:
			return c.EndWindUp(t)
		case 2:
			return c.EndStrike(t)
		}
		return c.EndAt(t)
	})
}

// beastClipWords describes the creature's clip at the moment shown, for
// the readout while posing: the key here or the keys either side, the
// timing, and the telegraph rule.
func (v *viewer) beastClipWords() []string {
	k, c, t, ok := v.beastEditing()
	if !ok {
		return nil
	}
	ms := func(s float64) int { return int(math.Round(s * 1000)) }
	var here string
	if i := c.KeyAt(t); i >= 0 {
		key := c.Keys[i]
		here = fmt.Sprintf("key %d of %d", i+1, len(c.Keys))
		if key.Name != "" {
			here += ", " + key.Name
		}
		if i < len(c.Keys)-1 {
			here += ", " + key.Ease.String()
		}
	} else if i := c.KeyBefore(t); i >= 0 && i < len(c.Keys)-1 {
		here = fmt.Sprintf("between keys %d and %d, %s", i+1, i+2, c.Keys[i].Ease)
	}
	layer := c.Layer + " layer"
	timing := fmt.Sprintf("wind-up %d, strike %d, recovery %d ms; hit at %d ms; %s", ms(c.WindUp), ms(c.Strike), ms(c.Recover), ms(c.Hit), layer)
	if c.Loop {
		timing = fmt.Sprintf("loop %d ms; blend %d ms; %s", ms(c.Length()), ms(c.Blend), layer)
	}
	out := []string{fmt.Sprintf("%s %s at %d ms: %s", k.Folder, c.Name, ms(t), here), timing}
	if rule := telegraphRule(c); rule != "" {
		out = append(out, rule)
	}
	return out
}

// telegraphRule says how a clip that hits stands with the telegraph rule:
// a wind-up of at least 400 ms, warned of under 600 ms. "" for a clip
// that hits nothing.
func telegraphRule(c *creature.Clip) string {
	if c == nil || c.Area == nil {
		return ""
	}
	if w := c.Warning(); w != "" {
		return "warning: " + w
	}
	return fmt.Sprintf("wind-up %d ms (the rule: at least %d, warned under %d)", int(math.Round(c.WindUp*1000)), int(creature.MinWindUp*1000), int(creature.WarnWindUp*1000))
}

// beastKeyTimes gives the clock's times of the creature's clip's keys, in
// the playing at the time shown.
func (v *viewer) beastKeyTimes() []float64 {
	c := v.beastClip()
	if c == nil {
		return nil
	}
	var out []float64
	for _, k := range c.Keys {
		out = append(out, v.beastClockAt(k.At))
	}
	return out
}

// beastAt gives how the creature stands at a time of the clock, for an
// onion skin's ghost.
func (v *viewer) beastAt(t float64) (s rig.Stance, lift, shift, side, squash float64) {
	c := v.beastClip()
	a := creature.Animator{Kind: v.beast.Kind}
	_, into := beastCycle(c, t)
	a.Show(v.beastMotion(), c, into)
	s, lift = a.Stance(nil)
	return s, lift, a.Shift(), a.Side(), a.Squash()
}

// beastNextMark gives the first mark of the creature's clip after a time,
// or before it when back is set.
func (v *viewer) beastNextMark(t float64, back bool) float64 {
	c := v.beastClip()
	start, _ := beastCycle(c, t)
	return nextMarkIn(beastMarks(c), start, beastPeriod(c), true, t, back)
}
