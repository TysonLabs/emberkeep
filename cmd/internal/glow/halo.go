package glow

// Halo is the soft light seen round something that glows of itself, such as
// a creature's eyes or its lantern (#557): a round, soft picture that faces
// the eye and adds its light to what is behind it. It lights nothing round
// it, as a Light does.
//
// The figure package works out where a creature's halos are, and the impact
// package draws them, as the effects quality allows.
type Halo struct {
	At       [3]float64 // its middle, in blocks
	Radius   float64    // how far it reaches from there, in blocks
	Ahead    float64    // how far nearer the eye it is drawn, to clear what glows
	Colour   [3]uint8
	Strength float64 // from 0 to 1
}
