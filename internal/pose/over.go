package pose

import "math"

// Over gives the pose p with this clip laid over it at t seconds from the
// clip's start: at its first key before that, and at its last key's after
// its end. It is for a body whose own movement goes on in its Animator under
// it, as an Echo's (#486). A foot of a body that is upright is never put
// into the ground: between two keys the hips are raised as much as it takes.
func (a *Action) Over(p Pose, t float64) Pose {
	if len(a.Keys) == 0 {
		return p
	}
	if t >= a.Length() {
		layKey(&a.Keys[len(a.Keys)-1], &p, a.Full, false)
	} else {
		lay(a.Keys, max(t, 0), &p, a.Full, false)
	}
	if s := p.Soles(); a.Full && p.Tumble == 0 {
		p.Hips -= min(s[0], s[1], 0)
	}
	return p
}

// Blended gives the pose a share k of the way from one pose to another. A
// body turned over goes on the shorter way round.
func Blended(from, to Pose, k float64) Pose {
	from.Tumble = to.Tumble + math.Remainder(from.Tumble-to.Tumble, 2*math.Pi)
	mixFrom(&to, &from, clamp(k, 0, 1))
	return to
}
