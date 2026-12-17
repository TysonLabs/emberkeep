package creature

import (
	"math"

	"github.com/TysonLabs/emberkeep/internal/rig"
)

// Showing any one of a kind's clips at a moment, and reading and setting
// the values of its joints, for the playground's creature editor (#131).

// Show puts the creature into a movement with one of its clips laid over
// it, t seconds from the clip's start: the gait as the movement has it at
// that time, and the clip on top. A loop is laid round its length; an
// action after its end leaves the gait alone. Show gives the same pose for
// the same time, however it was reached, so an editor can go back.
func (a *Animator) Show(m Motion, c *Clip, t float64) {
	k := a.Kind
	*a = Animator{Kind: k}
	a.Settle(m)
	t = math.Max(0, t)
	a.pass(m, t)
	if c == nil || (!c.Loop && t > c.Length()) {
		return
	}
	a.attacking, a.attackAt, a.playing = true, t, c
}

// clip gives the clip that is laid over the gait: one Show chose, or the
// attack's.
func (a *Animator) clip() *Clip {
	if a.playing != nil {
		return a.playing
	}
	return a.Kind.AttackClip
}

// Values gives the value of every joint now, as a clip writes it, by the
// place in Joints: the gait, with the clip being played laid over it. It
// writes into out, which is made longer if it is too short.
func (a *Animator) Values(out []float64) []float64 {
	k := a.Kind
	s, lift := a.gait(nil)
	if cap(out) < len(k.Joints) {
		out = make([]float64, len(k.Joints))
	}
	out = out[:len(k.Joints)]
	vals, touched := a.room()
	k.under(s, lift, vals)
	if a.attacking {
		a.clip().lay(k, a.attackAt, vals, touched)
	}
	for i := range k.Joints {
		out[i] = k.Joints[i].FromInner(vals[i])
	}
	return out
}

// under puts in vals, by the place in Joints and as the rig takes them,
// the values of a stance and a root's height: what a clip is laid over.
func (k *Kind) under(s rig.Stance, lift float64, vals []float64) {
	for i := range k.Joints {
		j := &k.Joints[i]
		vals[i] = 0
		switch j.Move {
		case MoveUp:
			vals[i] = lift - k.Stand
		case MoveSquash:
			vals[i] = 1
		case 0:
			for _, turn := range s[j.Bone] {
				if turn.Axis == j.Axis {
					vals[i] = turn.Angle
				}
			}
		}
	}
}

// Posed gives the creature as values set by hand have it: from, the
// values of the moment it was posed at (Values), and vals, the values set,
// both as a clip writes them. A bone none of whose joints were changed
// stays as the Animator has it, in the gait's own order of turns; a bone
// set by hand is turned in its file's order, as a clip turns it. It gives
// the stance, the root's height above the ground, how far it is carried
// forwards and sideways, and its squash.
func (a *Animator) Posed(from, vals []float64, s rig.Stance) (out rig.Stance, lift, shift, side, squash float64) {
	k := a.Kind
	s, lift = a.Stance(s)
	changed := make([]bool, len(k.Rig.Bones))
	for i := range k.Joints {
		if i < len(from) && i < len(vals) && from[i] != vals[i] && k.Joints[i].Move == 0 {
			changed[k.Joints[i].Bone] = true
		}
	}
	for b := range changed {
		if !changed[b] {
			continue
		}
		var turns rig.Turns
		p := 0
		for q := range k.Joints {
			if o := &k.Joints[q]; o.Bone == b && o.Move == 0 && p < len(turns) && q < len(vals) {
				turns[p] = rig.Turn{Axis: o.Axis, Angle: o.ToInner(vals[q])}
				p++
			}
		}
		s[b] = turns
	}
	at := func(m int) float64 {
		if i := k.move(m); i >= 0 && i < len(vals) {
			return vals[i]
		}
		return 0
	}
	return s, k.Stand + at(MoveUp), at(MoveForward), at(MoveSide), at(MoveSquash)
}

// isAttack says whether the clip laid is the kind's attack's.
func (a *Animator) isAttack() bool {
	return a.Kind.Attack != nil && a.clip() == a.Kind.AttackClip
}
