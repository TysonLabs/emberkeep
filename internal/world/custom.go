package world

// A player's own blocks (My Blocks, #297): each player has CustomSlots of
// them, painted in the game. Their IDs and atlas tiles are fixed by the
// owner's number and the slot, so every game and server agree on them
// without a table: owner o's slot s is CustomBase + o*CustomSlots + s, and
// its tiles are three in a row after the built-in ones (top, side,
// bottom). A custom block is solid and opaque; how it looks is its tiles,
// which the server keeps and sends.

const (
	// CustomBase is the first custom block ID. The IDs below it are for
	// built-in block types, with room for more.
	CustomBase BlockID = 256
	// CustomSlots is how many blocks a player can paint: 100 to start.
	CustomSlots = 100
	// CustomOwners is how many players can have custom blocks: the most
	// players a land has (worldgen.MaxPlayers, which a test checks).
	CustomOwners = 18
	// customEnd is just past the last custom block ID.
	customEnd = CustomBase + CustomOwners*CustomSlots
	// TileTotal is how many tiles there are, the custom ones included.
	TileTotal = TileCount + CustomOwners*CustomSlots*3
)

// Custom gives the ID of a player's custom block: owner is the player's
// number, from 0, and slot is from 0 to CustomSlots-1. ok is false for an
// owner or a slot out of range.
func Custom(owner, slot int) (b BlockID, ok bool) {
	if owner < 0 || owner >= CustomOwners || slot < 0 || slot >= CustomSlots {
		return Air, false
	}
	return CustomBase + BlockID(owner*CustomSlots+slot), true
}

// CustomOf gives the owner and slot of a custom block, and false for any
// other block.
func (b BlockID) CustomOf() (owner, slot int, ok bool) {
	if !b.custom() {
		return 0, 0, false
	}
	n := int(b - CustomBase)
	return n / CustomSlots, n % CustomSlots, true
}

func (b BlockID) custom() bool { return b >= CustomBase && b < customEnd }

// customTile gives the tile of one face of a custom block.
func customTile(b BlockID, f Face) Tile {
	return TileCount + Tile(int(b-CustomBase)*3+int(f))
}

// CustomTiles gives the three tiles of a custom block (top, side,
// bottom), and false for any other block.
func (b BlockID) CustomTiles() (tiles [3]Tile, ok bool) {
	if !b.custom() {
		return tiles, false
	}
	return [3]Tile{customTile(b, FaceTop), customTile(b, FaceSide), customTile(b, FaceBottom)}, true
}
