package creature

import (
	"math"
	"slices"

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
	// BothLook is for one that is both, so that a part it lost below half
	// its health stays lost while it is staggered.
	BothLook = "damaged_staggered"
)

const (
	// FlinchTime is how long a flinch lasts, in seconds, whatever the
	// length of the clip: the whole clip is played in it.
	FlinchTime = 0.25
	// flinchLeave is the last share of a flinch, over which it lets go of
	// the body, as a clip need not end as it began.
	flinchLeave = 0.3

	// slumpMore is how much further than a flinch a staggered body goes: it
	// must be read from across an arena.
	slumpMore = 1.5
	// slumpHang is how far a body with no hurt clip hangs over, in radians
	// for each of its slumpBones, and slumpSink how far it sinks.
	slumpHang = 0.3
	slumpSink = 0.05
)

// slumpBones are the bones that hang over in a stagger, in a body with no
// hurt clip.
var slumpBones = []string{"body.pitch", "head.pitch", "head_l.pitch", "head_r.pitch"}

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
// staggered, BothLook when it is also below half its health, else
// DamagedLook below half its health, else "", its own.
// A look the kind does not have is passed over.
func (k *Kind) LookOf(staggered bool, health, most int) string {
	if k == nil {
		return ""
	}
	damaged := health*2 < most
	if staggered && damaged && k.HasLook(BothLook) {
		return BothLook
	}
	if staggered && k.HasLook(StaggeredLook) {
		return StaggeredLook
	}
	if damaged && k.HasLook(DamagedLook) {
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

// Slump holds the creature in its stagger, by a share from 0 (none) to 1:
// how its hurt clip has it when the blow lands, only further, or hanging
// over when it has no such clip. It takes the place of a flinch. Whoever
// draws it eases the share in, and out again before the creature acts.
func (a *Animator) Slump(share float64) { a.slump = clamp(share, 0, 1) }

// DieAt puts the creature since seconds into its death clip, in place of
// all else. After the clip's end it lies as the last key has it. A kind
// with no death clip stays as it is.
func (a *Animator) DieAt(since float64) {
	c := a.Kind.DeathClip()
	if c == nil {
		return
	}
	a.flinching, a.slump = false, 0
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
	if a.slump > 0 {
		return a.slumped(s, lift)
	}
	if !a.flinching {
		return s, lift
	}
	c, t, share := a.flinch()
	return a.moved(c, t, share, s, lift)
}

// moved adds a share of how far a clip has moved each joint since its first
// key, t seconds in, to a stance and the root's height.
func (a *Animator) moved(c *Clip, t, share float64, s rig.Stance, lift float64) (rig.Stance, float64) {
	k := a.Kind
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

// slumped adds the held stagger to a stance and the root's height.
func (a *Animator) slumped(s rig.Stance, lift float64) (rig.Stance, float64) {
	k := a.Kind
	if c := k.HurtClip(); c != nil {
		return a.moved(c, c.Keys[1].At, a.slump*slumpMore, s, lift)
	}
	vals, touched := a.room()
	k.under(s, lift, vals)
	for i := range k.Joints {
		if slices.Contains(slumpBones, k.Joints[i].Name) {
			vals[i] -= a.slump * slumpHang
			touched[i] = true
		}
	}
	return k.set(s, lift, vals, touched)
}

// flinchSquash is how far a flinch squashes the whole body.
func (a *Animator) flinchSquash() float64 {
	if !a.flinching && a.slump <= 0 {
		return 1
	}
	k := a.Kind
	if a.slump > 0 && k.HurtClip() == nil {
		return 1 - a.slump*slumpSink
	}
	sq := k.move(MoveSquash)
	at := func(c *Clip, t float64) float64 {
		vals, touched := a.room()
		vals[sq] = 1
		c.lay(k, t, vals, touched)
		return vals[sq]
	}
	c, t, share := a.flinch()
	if a.slump > 0 {
		t, share = c.Keys[1].At, a.slump*slumpMore
	}
	return 1 + share*(at(c, t)/at(c, c.Keys[0].At)-1)
}
