package creature

import (
	"math"

	"github.com/TysonLabs/emberkeep/internal/rig"
)

// How a creature shows what was done to it (#639): it flinches with its
// hurt clip, falls with its death clip, and wears another look when it is
// badly hurt. All of it is only shown: the server knows nothing of it.

// The clips a creature reacts with, by the names of their files.
const (
	hurtClip  = "hurt"
	deathClip = "death"
)

// The looks a creature may wear in a fight, by their names in its file.
const (
	StaggeredLook = "staggered"
	DamagedLook   = "damaged"
)

const (
	// FlinchTime is how long a flinch lasts, in seconds, whatever the
	// length of the clip: the whole clip is played in it.
	FlinchTime = 0.25
	// flinchLeave is the last share of a flinch, over which it lets go of
	// the body, as a clip need not end as it began.
	flinchLeave = 0.3
)

// action gives one of the kind's clips by name, or nil when it has none
// or the clip is a loop.
func (k *Kind) action(name string) *Clip {
	if k == nil {
		return nil
	}
	if c := k.Clips[name]; c != nil && !c.Loop && len(c.Keys) > 1 {
		return c
	}
	return nil
}

// HurtClip gives the clip the kind flinches with, or nil.
func (k *Kind) HurtClip() *Clip { return k.action(hurtClip) }

// DeathClip gives the clip the kind falls with when it is defeated, or nil.
func (k *Kind) DeathClip() *Clip { return k.action(deathClip) }

// LookOf gives the look a creature wears: StaggeredLook while it is
// staggered, else DamagedLook below half its health, else "", its own.
// A look the kind does not have is passed over.
func (k *Kind) LookOf(staggered bool, health, most int) string {
	if k == nil {
		return ""
	}
	if _, ok := k.Looks[StaggeredLook]; ok && staggered {
		return StaggeredLook
	}
	if _, ok := k.Looks[DamagedLook]; ok && health*2 < most {
		return DamagedLook
	}
	return ""
}

// HasLook says whether the kind has a look by a name.
func (k *Kind) HasLook(name string) bool {
	if k == nil {
		return false
	}
	_, ok := k.Looks[name]
	return ok
}

// FlinchAt puts the creature since seconds into a flinch, over whatever
// else it does. A time outside the flinch ends it, and a kind with no
// hurt clip never flinches.
func (a *Animator) FlinchAt(since float64) {
	a.flinching = since >= 0 && since < FlinchTime && a.Kind.HurtClip() != nil
	a.flinchAt = since
}

// DieAt puts the creature since seconds into its death clip, in place of
// all else. After the clip's end it lies as the last key has it. A kind
// with no death clip stays as it is.
func (a *Animator) DieAt(since float64) {
	c := a.Kind.DeathClip()
	if c == nil {
		return
	}
	a.flinching = false
	a.attacking, a.playing = true, c
	a.attackAt = clamp(since, 0, c.Keys[len(c.Keys)-1].At)
}

// flinch gives the place in the hurt clip and how much of it shows.
func (a *Animator) flinch() (c *Clip, t, share float64) {
	c = a.Kind.HurtClip()
	u := a.flinchAt / FlinchTime
	return c, u * c.Length(), math.Min(1, (1-u)/flinchLeave)
}

// flinched adds a flinch to a stance and the root's height: how far the
// hurt clip has moved each joint since its first key, on top of what the
// joint does already. So the legs go on walking under it, and an attack's
// recovery goes on. The clip's root.forward and root.side are left out:
// where a creature is, the server says.
func (a *Animator) flinched(s rig.Stance, lift float64) (rig.Stance, float64) {
	if !a.flinching {
		return s, lift
	}
	k := a.Kind
	c, t, share := a.flinch()
	vals, touched := a.room()
	k.under(s, lift, vals)
	first := append(a.first[:0], vals...)
	now := append(a.now[:0], vals...)
	a.first, a.now = first, now
	c.lay(k, c.Keys[0].At, first, touched)
	c.lay(k, t, now, touched)
	for i := range vals {
		by := share * (now[i] - first[i])
		vals[i] += by
		touched[i] = by != 0 // a bone it leaves alone keeps the gait's own order of turns
	}
	return k.set(s, lift, vals, touched)
}

// flinchSquash is how far a flinch squashes the whole body.
func (a *Animator) flinchSquash() float64 {
	if !a.flinching {
		return 1
	}
	k := a.Kind
	sq := k.move(MoveSquash)
	at := func(c *Clip, t float64) float64 {
		vals, touched := a.room()
		vals[sq] = 1
		c.lay(k, t, vals, touched)
		return vals[sq]
	}
	c, t, share := a.flinch()
	return 1 + share*(at(c, t)/at(c, c.Keys[0].At)-1)
}
