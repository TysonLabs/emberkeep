package worldgen

import "github.com/TysonLabs/emberkeep/internal/homehex"

// StarterRack gives the foot of the Starter Weapon Rack (#609): the middle of
// its columns, in the courtyard by the Central Hearth. It is a prop and no
// blocks, as the waystones are, so saved land is never made again for it, and
// nobody may build where it stands.
func (l Land) StarterRack() (at [3]float64, ok bool) {
	x, y, z, ok := l.KeepHearth()
	if !ok {
		return at, false
	}
	return [3]float64{float64(x+homehex.Rack.X) + 0.5, float64(y), float64(z+homehex.Rack.Z) + 0.5}, true
}
