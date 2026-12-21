// Package world holds the block types and chunk storage shared by the client
// and the server. It must not import a graphics library.
package world

// BlocksPerMetre is the world scale: one block is 0.5 m.
const BlocksPerMetre = 2

// BlockID identifies a block type. The zero value is Air. Built-in types
// are below CustomBase; a player's own blocks (My Blocks, #297) are from
// it up (custom.go).
type BlockID uint16

// Block types. New types are added at the end so stored IDs stay stable.
const (
	Air BlockID = iota
	Grass
	Dirt
	Stone
	Sand
	Water
	Log
	Leaves
	Planks
	Brick
	// EmberOre is rock with veins of ember in it, in the roofs and floors
	// of the caverns (#368). It glows: it lights itself and what is near
	// it (Glows).
	EmberOre
	// Flowing water (#388, water.go): water that has run out of a source.
	// FlowN is N eighths of a block deep. Falling is water falling: fed
	// from above, it is as deep as a block.
	Flow1
	Flow2
	Flow3
	Flow4
	Flow5
	Flow6
	Flow7
	Falling

	blockCount // number of defined block types; keep last
)

// GlowReach is how far, in blocks, the light of a glowing block reaches.
// Edits use it to name every chunk whose lighting may have changed.
const GlowReach = 9

// Face is the side of a block a texture is applied to.
type Face uint8

// Block faces, as far as texturing is concerned.
const (
	FaceTop Face = iota
	FaceSide
	FaceBottom
)

// Tile identifies one 32×32 texture in the block atlas. The built-in
// tiles are below TileCount; each custom block has three after them
// (custom.go).
type Tile uint16

// Atlas tiles. TileMissing marks a block type that has no definition, so a bad
// ID shows up on screen instead of vanishing.
const (
	TileMissing Tile = iota
	TileGrassTop
	TileGrassSide
	TileDirt
	TileStone
	TileSand
	TileWater
	TileLogSide
	TileLogTop
	TileLeaves
	TilePlanks
	TileBrick
	// The faces a carve or a chip lays bare (see BlockID.Exposed): the
	// tile they are made from, a little darker or lighter. The atlas
	// paints them by the share the caller gives (internal/carve).
	TileSandExposed
	TileDirtExposed
	TileStoneExposed
	TileEmberOre
	// Flowing water (#388): the water tile with streaks that the block
	// shader moves the way each is named, on the tile as painted:
	// TileFlowDown towards its bottom edge (the sides of flowing water,
	// and a top flowing to +Z), TileFlowUp towards its top (-Z),
	// TileFlowRight to +X and TileFlowLeft to -X.
	TileFlowDown
	TileFlowUp
	TileFlowRight
	TileFlowLeft

	TileCount // number of tiles; keep last
)

type blockInfo struct {
	name   string
	solid  bool    // fills its cell: things cannot move through it
	opaque bool    // hides whatever is behind it
	tiles  [3]Tile // indexed by Face
	// exposed is the tile of a face laid bare inside the block; 0 for its
	// bottom tile.
	exposed Tile
	glows   bool // gives light of its own
}

func uniform(t Tile) [3]Tile { return [3]Tile{t, t, t} }

var blocks = [blockCount]blockInfo{
	Air:    {name: "air"},
	Grass:  {name: "grass", solid: true, opaque: true, tiles: [3]Tile{FaceTop: TileGrassTop, FaceSide: TileGrassSide, FaceBottom: TileDirt}},
	Dirt:   {name: "dirt", solid: true, opaque: true, tiles: uniform(TileDirt), exposed: TileDirtExposed},
	Stone:  {name: "stone", solid: true, opaque: true, tiles: uniform(TileStone), exposed: TileStoneExposed},
	Sand:   {name: "sand", solid: true, opaque: true, tiles: uniform(TileSand), exposed: TileSandExposed},
	Water:  {name: "water", tiles: uniform(TileWater)},
	Log:    {name: "log", solid: true, opaque: true, tiles: [3]Tile{FaceTop: TileLogTop, FaceSide: TileLogSide, FaceBottom: TileLogTop}},
	Leaves: {name: "leaves", solid: true, opaque: true, tiles: uniform(TileLeaves)},
	Planks: {name: "planks", solid: true, opaque: true, tiles: uniform(TilePlanks)},
	Brick:  {name: "brick", solid: true, opaque: true, tiles: uniform(TileBrick)},
	// Inside, ember ore looks like the stone it is set in.
	EmberOre: {name: "ember ore", solid: true, opaque: true, tiles: uniform(TileEmberOre), exposed: TileStoneExposed, glows: true},
	Flow1:    flowing,
	Flow2:    flowing,
	Flow3:    flowing,
	Flow4:    flowing,
	Flow5:    flowing,
	Flow6:    flowing,
	Flow7:    flowing,
	Falling:  flowing,
}

// flowing is every flowing water block: water, with streaks on its sides.
// The mesher gives a flowing top the streaks of the way it runs.
var flowing = blockInfo{name: "water", tiles: [3]Tile{FaceTop: TileWater, FaceSide: TileFlowDown, FaceBottom: TileWater}}

// Known reports whether b is a defined block type: a built-in one, or an
// ID in the custom range (whether a player has painted it or not).
func (b BlockID) Known() bool { return b < blockCount || b.custom() }

// Solid reports whether the block fills its cell, so nothing can move through
// it. Water, still or flowing, is not solid. An unknown ID counts as solid.
func (b BlockID) Solid() bool {
	if !b.Known() || b.custom() {
		return true
	}
	return blocks[b].solid
}

// Opaque reports whether the block hides whatever is behind it. Air and water
// (still or flowing) are not opaque. An unknown ID counts as opaque, so it is drawn as a full
// block and not skipped.
func (b BlockID) Opaque() bool {
	if !b.Known() || b.custom() {
		return true
	}
	return blocks[b].opaque
}

// Glows reports whether the block gives light of its own: it is drawn
// lit whatever is round it, and lights the faces near it. Only built-in
// blocks glow.
func (b BlockID) Glows() bool { return b < blockCount && blocks[b].glows }

// Tile returns the atlas tile for one face of the block. An unknown ID, or a
// face outside the three defined ones, gives TileMissing.
func (b BlockID) Tile(f Face) Tile {
	if !b.Known() || f > FaceBottom {
		return TileMissing
	}
	if b.custom() {
		return customTile(b, f)
	}
	return blocks[b].tiles[f]
}

// Exposed returns the tile of a face that a carve or a chip lays bare: one
// that was inside the block. It is what the block is made of: the dirt
// tile for grass, and for sand, dirt and stone a tile of their own (see
// Tile.MadeFrom) that the atlas paints darker or lighter. Any other block
// shows its bottom tile.
func (b BlockID) Exposed() Tile {
	if !b.Known() {
		return TileMissing
	}
	if b.custom() {
		return customTile(b, FaceSide) // inside, a custom block looks like its side
	}
	if t := blocks[b].exposed; t != 0 {
		return t
	}
	return blocks[b].tiles[FaceBottom]
}

// MadeFrom gives the tile an exposed tile is painted from, and true; for
// any other tile, the tile itself and false.
func (t Tile) MadeFrom() (Tile, bool) {
	switch t {
	case TileSandExposed:
		return TileSand, true
	case TileDirtExposed:
		return TileDirt, true
	case TileStoneExposed:
		return TileStone, true
	}
	return t, false
}

// String returns the block's name.
func (b BlockID) String() string {
	if !b.Known() {
		return "unknown"
	}
	if b.custom() {
		return "my block"
	}
	return blocks[b].name
}
