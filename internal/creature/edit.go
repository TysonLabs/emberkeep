package creature

import (
	"errors"
	"fmt"
	"math"
	"slices"

	"github.com/TysonLabs/emberkeep/internal/pose"
)

// Editing a creature's clip, for the playground's clip editor (#131), as
// a person's clip is edited (pose/edit.go). Every change is checked by
// writing the clip and reading it back with the strict reader, so a
// change the game could not read is refused with the reader's own
// message, and changes nothing. Times are kept to whole milliseconds.

// keyGap is the least time between two keys, and the least length of a
// phase: one millisecond.
const keyGap = 0.001

// toMS rounds a time to a whole millisecond.
func toMS(t float64) float64 { return math.Round(t*1000) / 1000 }

// ClipState is everything about a clip that its file holds and the editor
// changes, for undo and redo.
type ClipState struct {
	ms    [3]float64
	hit   float64
	blend float64
	keys  []Key
	marks []pose.SoundMark
	bones []BoneMark
}

// cloneKeys copies keys, sharing nothing with them.
func cloneKeys(keys []Key) []Key {
	out := make([]Key, len(keys))
	for i, k := range keys {
		k.vals = append([]float64(nil), k.vals...)
		k.has = append([]bool(nil), k.has...)
		out[i] = k
	}
	return out
}

// State gives a copy of the clip, sharing nothing with it.
func (c *Clip) State() ClipState {
	return ClipState{ms: c.ms, hit: c.Hit, blend: c.Blend, keys: cloneKeys(c.Keys), marks: append([]pose.SoundMark(nil), c.Sounds...), bones: slices.Clone(c.Marks)}
}

// SetState puts a clip back, as State gave it.
func (c *Clip) SetState(s ClipState) {
	c.ms, c.Hit, c.Blend, c.Keys = s.ms, s.hit, s.blend, cloneKeys(s.keys)
	c.Sounds = append([]pose.SoundMark(nil), s.marks...)
	c.Marks = slices.Clone(s.bones)
	c.WindUp, c.Strike, c.Recover = c.ms[0]/1000, c.ms[1]/1000, c.ms[2]/1000
}

// KeyAt gives the place of the key at a time, to the millisecond, or -1.
func (c *Clip) KeyAt(t float64) int {
	for i := range c.Keys {
		if math.Abs(c.Keys[i].At-t) < keyGap/2 {
			return i
		}
	}
	return -1
}

// KeyBefore gives the place of the last key at or before a time, or -1
// before the first: the key whose easing the time is in.
func (c *Clip) KeyBefore(t float64) int {
	at := -1
	for i, k := range c.Keys {
		if k.At <= t+keyGap/2 {
			at = i
		}
	}
	return at
}

// Edit makes a change to one of the kind's clips. A change that fails, or
// leaves a clip the game cannot read, is taken back, and its error says
// why. A change to the clip of the kind's attack or special gives that
// attack its new times.
func (k *Kind) Edit(c *Clip, change func() error) error {
	before := c.State()
	undo := func() {
		c.SetState(before)
		_ = k.rearm(c)
	}
	if err := change(); err != nil {
		undo()
		return err
	}
	if _, err := k.ReadClip(c.Name+".json", k.WriteClip(c)); err != nil {
		undo()
		return err
	}
	if err := k.rearm(c); err != nil {
		undo()
		return err
	}
	return nil
}

// rearm gives the attack that is played from a clip the clip's times again.
func (k *Kind) rearm(c *Clip) error {
	switch c {
	case k.AttackClip:
		return k.arm(k.Attack, c)
	case k.SpecialClip:
		return k.armSpecial(k.Special, c)
	case k.WildClip:
		return k.armWild(k.Wild, c)
	}
	for _, t := range k.Tricks {
		if t.Clip == c {
			return k.armTrick(t.Attack, c)
		}
	}
	return nil
}

// AddKey puts a key in a clip at a time, holding the creature as it is
// there: each joint the keys either side set is set to its value at that
// time, so adding a key changes nothing that is seen. vals are the values
// at the time, by the place in Joints, as a clip writes them (see
// Animator.Values). It gives the new key's place.
func (k *Kind) AddKey(c *Clip, t float64, vals []float64) (int, error) {
	t = toMS(t)
	if !(t > 0) || t >= c.Length() {
		return -1, errors.New("a new key goes between the first and the last")
	}
	if c.KeyAt(t) >= 0 {
		return -1, errors.New("a key is already here")
	}
	i := c.KeyBefore(t)
	from, to := &c.Keys[i], &c.Keys[i+1]
	if t-from.At < keyGap || to.At-t < keyGap {
		return -1, errors.New("too near a key: keys are at least 1 ms apart")
	}
	key := Key{At: t, Ease: from.Ease}
	for j := range vals {
		if j < len(from.has) && from.has[j] || j < len(to.has) && to.has[j] {
			key.Set(k, j, vals[j])
		}
	}
	c.Keys = append(c.Keys[:i+1], append([]Key{key}, c.Keys[i+1:]...)...)
	return i + 1, nil
}

// inner says no to a change of the first or the last key's place.
func (c *Clip) inner(i int) error {
	switch {
	case i < 0 || i >= len(c.Keys):
		return errors.New("no key here: ] and [ go to the keys")
	case i == 0:
		return errors.New("the first key stays at the start")
	case i == len(c.Keys)-1:
		return errors.New("the last key stays at the end")
	}
	return nil
}

// DeleteKey takes a key out. The first and the last stay.
func (c *Clip) DeleteKey(i int) error {
	if err := c.inner(i); err != nil {
		return err
	}
	c.Keys = append(c.Keys[:i], c.Keys[i+1:]...)
	return nil
}

// MoveKey moves a key to a time, between the keys either side of it.
func (c *Clip) MoveKey(i int, t float64) error {
	if err := c.inner(i); err != nil {
		return err
	}
	t = toMS(t)
	if t-c.Keys[i-1].At < keyGap || c.Keys[i+1].At-t < keyGap {
		return errors.New("a key stays between the keys either side of it")
	}
	c.Keys[i].At = t
	return nil
}

// SetEase changes how the joints move from a key to the next.
func (c *Clip) SetEase(i int, e pose.Ease) error {
	if i < 0 || i >= len(c.Keys)-1 {
		return errors.New("the last key has no easing: nothing comes after it")
	}
	c.Keys[i].Ease = e
	return nil
}

// KeyJoint makes a key set a joint to a value, as a clip writes it.
func (k *Kind) KeyJoint(c *Clip, i, joint int, v float64) error {
	if i < 0 || i >= len(c.Keys) || joint < 0 || joint >= len(k.Joints) {
		return errors.New("no such key or joint")
	}
	j := &k.Joints[joint]
	if !c.InLayer(j.Bone) {
		return fmt.Errorf("%s is not in the clip's layer, %s", k.Rig.Bones[j.Bone].Name, c.Layer)
	}
	if math.IsNaN(v) || math.IsInf(v, 0) || v < j.Lo || v > j.Hi {
		return fmt.Errorf("%s is %v: it is from %v to %v", j.Name, v, j.Lo, j.Hi)
	}
	c.Keys[i].Set(k, joint, v)
	return nil
}

// UnsetJoint makes a key leave a joint to what is under the clip.
func (c *Clip) UnsetJoint(i, joint int) error {
	if i < 0 || i >= len(c.Keys) {
		return errors.New("no key here")
	}
	if joint < 0 || joint >= len(c.Keys[i].has) || !c.Keys[i].has[joint] {
		return errors.New("this key does not set it")
	}
	c.Keys[i].Unset(joint)
	return nil
}

// hitsAtWindUp says whether the hit is at the end of the wind-up, as a
// creature's attack's is: moving the end of the wind-up moves it too.
func (c *Clip) hitsAtWindUp() bool { return c.Hit == c.WindUp }

// setPhases sets the phases, in ms, keeps the hit in the strike, and puts
// the last key at the end.
func (c *Clip) setPhases(ms [3]float64, hitMS float64) error {
	for i, p := range ms {
		if !(p >= keyGap*1000) {
			return fmt.Errorf("%s would be %v ms: each part lasts at least 1 ms", [3]string{"the wind-up", "the strike", "the recovery"}[i], p)
		}
	}
	end := (ms[0] + ms[1] + ms[2]) / 1000
	for i := 1; i < len(c.Keys)-1; i++ {
		if c.Keys[i].At > end-keyGap {
			return fmt.Errorf("key %d is at %v ms, after the new end: move or delete it first", i+1, c.Keys[i].At*1000)
		}
	}
	hitMS = math.Max(ms[0], math.Min(hitMS, ms[0]+ms[1]))
	c.ms, c.Hit = ms, hitMS/1000
	c.WindUp, c.Strike, c.Recover = ms[0]/1000, ms[1]/1000, ms[2]/1000
	c.Keys[len(c.Keys)-1].At = c.Length()
	return nil
}

// SetHit moves the hit of one of the kind's clips to a time in the
// strike. While the kind's attack hits as its wind-up ends, its hit moves
// only with the end of the wind-up.
func (k *Kind) SetHit(c *Clip, t float64) error {
	if c.Loop {
		return errors.New("a stance that loops has no hit")
	}
	if (c == k.AttackClip || c == k.SpecialClip || c == k.WildClip) && c.hitsAtWindUp() {
		return errors.New("this creature's attack hits as its wind-up ends: ctrl 1 moves both")
	}
	t = toMS(t)
	if t < c.WindUp || t > c.OpenEnd() {
		return fmt.Errorf("the hit stays in the strike, from %v to %v ms", c.ms[0], c.ms[0]+c.ms[1])
	}
	c.Hit = t
	return nil
}

// EndWindUp ends the wind-up at a time, keeping where the strike ends. A
// hit at the end of the wind-up moves with it.
func (c *Clip) EndWindUp(t float64) error {
	if c.Loop {
		return errors.New("a stance that loops has no phases")
	}
	w := toMS(t) * 1000
	open := c.ms[0] + c.ms[1]
	hit := c.Hit * 1000
	if c.hitsAtWindUp() {
		hit = w
	}
	return c.setPhases([3]float64{w, open - w, c.ms[2]}, hit)
}

// EndStrike ends the strike at a time, keeping where the clip ends.
func (c *Clip) EndStrike(t float64) error {
	if c.Loop {
		return errors.New("a stance that loops has no phases")
	}
	s := toMS(t)*1000 - c.ms[0]
	end := c.ms[0] + c.ms[1] + c.ms[2]
	return c.setPhases([3]float64{c.ms[0], s, end - c.ms[0] - s}, c.Hit*1000)
}

// EndAt ends the clip at a time: the recovery, or a loop's length.
func (c *Clip) EndAt(t float64) error {
	t = toMS(t)
	if c.Loop {
		if len(c.Keys) > 1 && t-c.Keys[len(c.Keys)-2].At < keyGap {
			return errors.New("a loop ends after its last key but one")
		}
		c.Keys[len(c.Keys)-1].At = t
		return nil
	}
	return c.setPhases([3]float64{c.ms[0], c.ms[1], t*1000 - c.ms[0] - c.ms[1]}, c.Hit*1000)
}
