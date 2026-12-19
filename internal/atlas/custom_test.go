package atlas

import (
	"testing"

	"github.com/TysonLabs/emberkeep/internal/world"
)

func TestTheAtlasHoldsEveryCustomTile(t *testing.T) {
	if tilesPerRow*tilesPerRow < int(world.TileTotal) {
		t.Fatalf("the atlas holds %d tiles, not %d", tilesPerRow*tilesPerRow, world.TileTotal)
	}
	last := world.TileTotal - 1
	if x, y := origin(last); x == 0 && y == 0 {
		t.Error("the last custom tile is drawn as the missing one")
	}
	if Size>>MaxMipLevel < tilesPerRow {
		t.Error("the last mipmap level blends tiles")
	}
}
