package pose

import "math"

// The combo's clips share one clock (#243): the combo, the slash and the
// combo broken after hit 2 are the same up to where they part, so the game
// changes from one to another there with no seam (Animator.Continue).
// SameUntil finds where two clips part, and KeyedAt checks a hit's moment
// against a clip's keys.

// SameUntil gives how long two clips are the same from their start, in
// seconds: until the first key that differs in its moment or its pose, or until a key whose ease differs (the
// curve after it differs). A clip that ends first ends what they share.
// Clips laid differently (Full) or hitting at different moments share
// nothing.
func SameUntil(a, b *Action) float64 {
	if a == nil || b == nil || a.Full != b.Full || a.HitTime() != b.HitTime() {
		return 0
	}
	return keysSameUntil(a.Keys, b.Keys)
}

// keysSameUntil is SameUntil for two lists of keys.
func keysSameUntil(a, b []Key) float64 {
	n := min(len(a), len(b))
	if n == 0 {
		return 0
	}
	for i := 0; i < n; i++ {
		if a[i].At != b[i].At || !samePose(&a[i], &b[i]) {
			if i == 0 {
				return 0
			}
			return a[i-1].At // the part that ends at key i differs
		}
		if a[i].Ease != b[i].Ease || (a[i].Ease == Curve && a[i].Handles != b[i].Handles) {
			return a[i].At // the part after key i differs
		}
	}
	return a[n-1].At
}

// samePose says two keys set the same joints to the same values. Their names, which are only for design, do not count.
func samePose(a, b *Key) bool {
	return a.vals == b.vals && a.has == b.has
}

// KeyedAt says a clip has a key at a moment, in seconds from its start.
func KeyedAt(a *Action, at float64) bool {
	if a == nil {
		return false
	}
	for i := range a.Keys {
		if math.Abs(a.Keys[i].At-at) < 1e-6 {
			return true
		}
	}
	return false
}
