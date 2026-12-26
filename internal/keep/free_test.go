package keep

import (
	"testing"

	"github.com/TysonLabs/emberkeep/internal/build"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// A free piece's number is in saves, so the order is fixed; each one is read
// whole and holds only what a player may place one by one.
func TestFreePieces(t *testing.T) {
	want := []string{"Banquet Table", "Giant Throne", "Bunk Bed", "Writing Desk", "Map Table", "Bookshelf Wall",
		"Big Fireplace", "Cauldron", "Forge and Anvil", "Weapon Rack", "Chandelier", "Tall Brazier", "Torch Post",
		"Banner Stand", "Keeper Bust", "Bell", "Stack of Barrels", "Stack of Crates", "Pile of Chests"}
	list := FreePieces()
	if len(list) < len(want) {
		t.Fatalf("%d free pieces, want %d at least", len(list), len(want))
	}
	may := map[world.BlockID]bool{}
	for _, b := range build.Palette {
		may[b] = true
	}
	for i, p := range list {
		if i < len(want) && p.Name != want[i] {
			t.Errorf("piece %d is %s, want %s: a saved bar would hold another thing", i, p.Name, want[i])
		}
		if p.Shape == nil || Free(FreeSlot+i) != &list[i] {
			t.Errorf("%s can not be read", p.Name)
			continue
		}
		if p.Shape.Fittings != 0 {
			t.Errorf("%s holds small things: the server must check them", p.Name)
		}
		for y := p.Shape.Lo[1]; y < p.Shape.Hi[1]; y++ {
			for z := p.Shape.Lo[2]; z < p.Shape.Hi[2]; z++ {
				for x := p.Shape.Lo[0]; x < p.Shape.Hi[0]; x++ {
					if b := p.Shape.World().At(x, y, z); b != world.Air && !may[b] {
						t.Fatalf("%s holds %s, which a player may not place", p.Name, b)
					}
				}
			}
		}
	}
	for _, slot := range []int{-1, 0, FreeSlot - 1, FreeSlot + len(list)} {
		if Free(slot) != nil {
			t.Errorf("slot %d is a free piece", slot)
		}
	}
	for _, f := range freeFiles {
		if f.file == "armour_stand" {
			t.Error("the armour stand is free")
		}
	}
}
