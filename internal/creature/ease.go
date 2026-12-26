package creature

import (
	"math"

	"github.com/TysonLabs/emberkeep/internal/rig"
)

// eased turns the pose from one clip into the next over fadeTime, for a kind
// with no Life of its own (life.go does the same for those): when another clip
// starts, or none, or the one that plays goes back (#635).
func (a *Animator) eased(s rig.Stance, lift float64) (rig.Stance, float64) {
	k := a.Kind
	var c *Clip
	at := 0.0
	if a.attacking {
		c, at = a.clip(), a.attackAt
	}
	if len(a.easing) != len(k.Joints) {
		a.easing = make([]float64, len(k.Joints))
	}
	vals := a.easing
	k.under(s, lift, vals)
	if (c != a.lastClip || at < a.lastAt-1e-9) && len(a.last) == len(vals) {
		a.from, a.fade = append(a.from[:0], a.last...), 1
	}
	a.lastClip, a.lastAt = c, at
	if a.fade > 0 && len(a.from) == len(vals) {
		f := smooth(a.fade)
		vals, touched := a.easing, make([]bool, len(vals))
		for i := range vals {
			off := a.from[i] - vals[i]
			if k.Joints[i].Move == 0 {
				off = math.Remainder(off, 2*math.Pi)
			}
			vals[i] += f * off
			touched[i] = k.Joints[i].Move == 0 || k.Joints[i].Move == MoveUp
		}
		s, lift = k.set(s, lift, vals, touched)
	}
	a.last = append(a.last[:0], vals...)
	return s, lift
}
