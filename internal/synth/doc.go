// Package synth makes Emberkeep's sounds from recipes: the same recipe and
// the same variation always give the same sound, with no recordings and no
// random numbers but the recipe's own.
//
// This package holds the recipes (their format, reader and checks) and the
// making of samples from them. It knows nothing of the game, of places or
// of an audio device. docs/audio.md is its contract.
//
// Lengths of time are in seconds in code and in milliseconds in files
// (fields ending in _ms). Pitches are in Hz.
package synth

// Rate is how many samples a second every sound has.
const Rate = 48000

// Sound is a finished sound: samples from -1 to 1. It is never changed
// after it is made, so the audio thread reads it without a lock.
type Sound struct {
	L, R []float32 // R is nil when both ears hear the same
	Loop bool      // its end runs into its start with no seam
}

// Seconds is how long the sound lasts.
func (s *Sound) Seconds() float64 { return float64(len(s.L)) / Rate }

// Maker makes sounds from a bank of recipes. render.go gives the real one:
//
//	func New(b Bank) Maker
//
// A Maker may be used from many goroutines at once.
type Maker interface {
	// Make gives a recipe's sound in one of its variations, from 0. It is
	// the same each time, but for the last bits of a sample, which another
	// kind of processor may round otherwise. The error is for a name the
	// bank does not have.
	Make(recipe string, variation int) (*Sound, error)
}

// LayerSeed gives the seed of one layer's random numbers. Each variation
// and each layer has its own, so that changing one layer leaves the others
// as they were. A new layer goes at the end of its recipe for that reason.
func LayerSeed(recipe int64, variation, layer int) int64 {
	x := uint64(recipe)*0x9e3779b97f4a7c15 + uint64(variation)*0xbf58476d1ce4e5b9 + uint64(layer)*0x94d049bb133111eb
	x = (x ^ x>>30) * 0xbf58476d1ce4e5b9
	x = (x ^ x>>27) * 0x94d049bb133111eb
	return int64((x ^ x>>31) >> 1)
}
