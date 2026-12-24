package ui

import "math"

// Heard is what the pointer has done to the parts of a kit since it was
// made, for the sounds of the menus (docs/audio.md, "The director"). The
// kit only counts; who plays the sounds asks each frame what is new.
type Heard struct {
	Moved   int // the pointer came onto a part that can be used
	Used    int // a part was used, with the pointer or a key
	Refused int // one that cannot be used was clicked
}

// Heard gives the counts so far.
func (k *Kit) Heard() Heard { return k.heard }

// hark counts what happened to one part this frame.
func (k *Kit) hark(r Rect, can, over, used bool) {
	switch {
	case used:
		k.heard.Used++
	case over && k.released && !can:
		k.heard.Refused++
	}
	if !over || !can {
		return
	}
	k.heardOver = true
	// A list that moves under the pointer, or a part that sinks a little as
	// it is pressed, is still the same part.
	if math.Abs(float64(r.X-k.over.X)) > 6 || math.Abs(float64(r.Y-k.over.Y)) > 6 || r.W != k.over.W {
		k.heard.Moved++
	}
	k.over = r
}
