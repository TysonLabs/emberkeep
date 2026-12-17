package creature

import "math"

// The open cue: stars over a creature while it is open. The design's
// times (creatures_sparring_v1.md, section 4).
const (
	StarsIn   = 0.150 // the stars fade in over this long, from the start of the open time
	StarsOut  = 0.200 // and out over this long, from its end, as the recovery starts
	StarsTurn = 0.700 // they go once round in this long
)

// StarsShow gives how much the stars show, 0 to 1: sinceOpen seconds after
// the open time began, and sinceClose seconds after it ended, which is
// below zero while it has not.
func StarsShow(sinceOpen, sinceClose float64) float64 {
	if !(sinceOpen >= 0) || math.IsInf(sinceOpen, 0) {
		return 0
	}
	show := math.Min(1, sinceOpen/StarsIn)
	if sinceClose >= 0 {
		show = math.Min(show, 1-sinceClose/StarsOut)
	}
	return clamp(show, 0, 1)
}
