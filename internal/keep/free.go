package keep

import (
	"sync"

	"github.com/TysonLabs/emberkeep/data"
	"github.com/TysonLabs/emberkeep/internal/build"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// The Keep's pieces that a player may stamp on their own land (#637). They
// are read from the game's data by the game and by the server, so no message
// carries one: a build bar slot (proto.BarBlueprint) and proto.Stamp name
// one by its number, which follows the player's own blueprint slots.

// FreeSlot is the number of the first free piece: the player's own
// blueprints are 0 to build.Slots-1.
const FreeSlot = build.Slots

// FreePiece is one of them, with the name the Build Library shows.
type FreePiece struct {
	Name  string
	Shape *build.Shape
}

// freeFiles are the pieces in the order of their numbers. A number is in
// saves (a player's build bar): add at the end, and never take one out.
// armour_stand is not one of them, and must not become one: an armour stand
// is not free.
var freeFiles = []struct{ file, name string }{
	{"banquet_table", "Banquet Table"},
	{"giant_throne", "Giant Throne"},
	{"bunk_bed", "Bunk Bed"},
	{"writing_desk", "Writing Desk"},
	{"map_table", "Map Table"},
	{"bookshelf_wall", "Bookshelf Wall"},
	{"fireplace", "Big Fireplace"},
	{"cauldron", "Cauldron"},
	{"anvil_forge", "Forge and Anvil"},
	{"weapon_rack", "Weapon Rack"},
	{"chandelier", "Chandelier"},
	{"tall_brazier", "Tall Brazier"},
	{"torch_post", "Torch Post"},
	{"banner_stand", "Banner Stand"},
	{"keeper_bust", "Keeper Bust"},
	{"bell", "Bell"},
	{"barrel_stack", "Stack of Barrels"},
	{"crate_stack", "Stack of Crates"},
	{"chest_pile", "Pile of Chests"},
}

// FreePieces gives the free pieces in the order of their numbers. One whose
// file cannot be read has no Shape. The slice must not be changed.
var FreePieces = sync.OnceValue(func() []FreePiece {
	out := make([]FreePiece, len(freeFiles))
	for i, f := range freeFiles {
		out[i].Name = f.name
		if b, err := data.Keep.ReadFile(PieceDir + "/" + f.file + ".bp"); err == nil {
			out[i].Shape = stillWater(b)
		}
	}
	return out
})

// stillWater reads a piece with a bog pool, which is a block, in place of
// any water: no player may place water, so the Keep's cauldron would never
// be placed whole.
func stillWater(b []byte) *build.Shape {
	s, err := build.ReadBlueprint(b)
	if err != nil || s == nil {
		return nil
	}
	w, wet := s.World(), false
	for y := s.Lo[1]; y < s.Hi[1]; y++ {
		for z := s.Lo[2]; z < s.Hi[2]; z++ {
			for x := s.Lo[0]; x < s.Hi[0]; x++ {
				if w.At(x, y, z).Liquid() {
					w.Set(x, y, z, world.BogPool)
					wet = true
				}
			}
		}
	}
	if wet {
		s, _ = build.ReadBlueprint(build.TakeBlueprint(w, [3]int{})) // counts its blocks again
	}
	return s
}

// Free gives the free piece with a number, or nil when there is none.
func Free(slot int) *FreePiece {
	list := FreePieces()
	if i := slot - FreeSlot; i >= 0 && i < len(list) && list[i].Shape != nil {
		return &list[i]
	}
	return nil
}
