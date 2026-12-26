package creature

import "math"

// Timing is when one attack of a creature happens, against its own times:
// Shift later (a lob's flight, a delayed blow) or sooner (a Heroic boss), and
// then spent for Rest before it rises (#635).
type Timing struct {
	Attack      *Attack
	Shift, Rest float64
}

// End is when the attack's recovery ends, from its start.
func (t Timing) End() float64 { return t.Attack.RecoverEnd + t.Shift + t.Rest }

// part gives the part of the clip an attack plays up to its hit.
func (a *Attack) part(played *Attack) (from, hit float64) {
	if a.ClipHit > 0 {
		return a.ClipFrom, a.ClipHit
	}
	return 0, played.WindUp
}

// ClipAt gives where in its clip a creature is, since seconds into its attack.
// Its own attack and its special play as made; a lob throws on time, and its
// seed flies after. Another attack with no clip of its own (#325: the Old
// Rootmother's slam, the Nature Elemental's patterns), or a wind-up of the
// boss's own length, is its kind's clip stretched: the wind-up to the clip's
// hit, the rest to its end.
func (k *Kind) ClipAt(t Timing, since float64) float64 {
	ka, _ := k.Played(t.Attack)
	a, shift := t.Attack, t.Shift
	since = min(since, max(a.OpenEnd+shift, since-t.Rest)) // it stood spent
	if a.holds(shift) {
		since, shift = a.Clock(since, shift), 0
	}
	if a == ka && (shift == 0 || a.Lob > 0) {
		return since
	}
	from, hit := a.part(ka)
	wu, end := a.WindUp+shift, a.RecoverEnd+shift
	if since < wu {
		return from + since*(hit-from)/wu
	}
	return hit + (since-wu)*(ka.RecoverEnd-hit)/math.Max(end-wu, 1e-6)
}

// SinceAt gives how many seconds into an attack a moment of the clip it plays
// comes: ClipAt the other way round.
func (k *Kind) SinceAt(t Timing, at float64) float64 {
	ka, _ := k.Played(t.Attack)
	a, shift := t.Attack, t.Shift
	held := a.holds(shift)
	if held {
		shift = 0
	}
	if a != ka || shift != 0 && a.Lob == 0 {
		from, hit := a.part(ka)
		wu := a.WindUp + shift
		if at <= hit {
			at = (at - from) * wu / (hit - from)
		} else {
			at = wu + (at-hit)*(a.RecoverEnd-a.WindUp)/(ka.RecoverEnd-hit)
		}
	}
	if held && at > a.Hold {
		at += t.Shift
	}
	if at > a.OpenEnd+t.Shift {
		at += t.Rest
	}
	return at
}
