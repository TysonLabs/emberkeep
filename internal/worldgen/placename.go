package worldgen

import (
	"strconv"

	"github.com/TysonLabs/emberkeep/internal/hexgrid"
)

// PlaceName names the land at a place in words: whose it is, or its zone.
func (l Land) PlaceName(x, z float64) string {
	h := l.Grid().At(x, z)
	switch l.Kind(h) {
	case Heart:
		if l.Layout == hexgrid.Home {
			return "the Home Hex"
		}
		return "the heart"
	case Plot:
		return "the land of player " + strconv.Itoa(l.Owner(h))
	case Bog:
		return "the Bubbling Bog"
	case Meadow:
		return "the Mossy Meadowlands"
	case Crags:
		return "the Goblin Crags"
	case Amberwood:
		return "the Whispering Amberwood"
	case Mountain:
		return "Dragon's Mountain Keep"
	case Wild:
		return "the wild"
	case Fog:
		return "fogged land"
	}
	return "no land"
}
