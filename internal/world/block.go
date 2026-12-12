// Package world holds the block types and chunk storage shared by the client
// and the server. It must not import a graphics library.
package world

// BlocksPerMetre is the world scale: one block is 0.5 m.
const BlocksPerMetre = 2

// BlockID identifies a block type. The zero value is Air.
type BlockID uint8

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

	blockCount // number of defined block types; keep last
)

// Face is the side of a block a texture is applied to.
type Face uint8

// Block faces, as far as texturing is concerned.
const (
	FaceTop Face = iota
	FaceSide
	FaceBottom
)

// Tile identifies one 32×32 texture in the block atlas.
type Tile uint8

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

	TileCount // number of tiles; keep last
)

type blockInfo struct {
	name   string
	solid  bool    // fills its cell: things cannot move through it
	opaque bool    // hides whatever is behind it
	tiles  [3]Tile // indexed by Face
}

func uniform(t Tile) [3]Tile { return [3]Tile{t, t, t} }

var blocks = [blockCount]blockInfo{
	Air:    {name: "air"},
	Grass:  {name: "grass", solid: true, opaque: true, tiles: [3]Tile{FaceTop: TileGrassTop, FaceSide: TileGrassSide, FaceBottom: TileDirt}},
	Dirt:   {name: "dirt", solid: true, opaque: true, tiles: uniform(TileDirt)},
	Stone:  {name: "stone", solid: true, opaque: true, tiles: uniform(TileStone)},
	Sand:   {name: "sand", solid: true, opaque: true, tiles: uniform(TileSand)},
	Water:  {name: "water", tiles: uniform(TileWater)},
	Log:    {name: "log", solid: true, opaque: true, tiles: [3]Tile{FaceTop: TileLogTop, FaceSide: TileLogSide, FaceBottom: TileLogTop}},
	Leaves: {name: "leaves", solid: true, opaque: true, tiles: uniform(TileLeaves)},
	Planks: {name: "planks", solid: true, opaque: true, tiles: uniform(TilePlanks)},
	Brick:  {name: "brick", solid: true, opaque: true, tiles: uniform(TileBrick)},
}

// Known reports whether b is a defined block type.
func (b BlockID) Known() bool { return b < blockCount }

// Solid reports whether the block fills its cell, so nothing can move through
// it. Water is not solid. An unknown ID counts as solid.
func (b BlockID) Solid() bool {
	if !b.Known() {
		return true
	}
	return blocks[b].solid
}

// Opaque reports whether the block hides whatever is behind it. Air and water
// are not opaque. An unknown ID counts as opaque, so it is drawn as a full
// block and not skipped.
func (b BlockID) Opaque() bool {
	if !b.Known() {
		return true
	}
	return blocks[b].opaque
}

// Tile returns the atlas tile for one face of the block. An unknown ID, or a
// face outside the three defined ones, gives TileMissing.
func (b BlockID) Tile(f Face) Tile {
	if !b.Known() || f > FaceBottom {
		return TileMissing
	}
	return blocks[b].tiles[f]
}

// String returns the block's name.
func (b BlockID) String() string {
	if !b.Known() {
		return "unknown"
	}
	return blocks[b].name
}
