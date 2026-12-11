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

	TileCount // number of tiles; keep last
)

type blockInfo struct {
	name  string
	solid bool
	tiles [3]Tile // indexed by Face
}

func uniform(t Tile) [3]Tile { return [3]Tile{t, t, t} }

var blocks = [blockCount]blockInfo{
	Air:   {name: "air"},
	Grass: {name: "grass", solid: true, tiles: [3]Tile{FaceTop: TileGrassTop, FaceSide: TileGrassSide, FaceBottom: TileDirt}},
	Dirt:  {name: "dirt", solid: true, tiles: uniform(TileDirt)},
	Stone: {name: "stone", solid: true, tiles: uniform(TileStone)},
	Sand:  {name: "sand", solid: true, tiles: uniform(TileSand)},
}

// Known reports whether b is a defined block type.
func (b BlockID) Known() bool { return b < blockCount }

// Solid reports whether the block fills its cell and hides the faces of its
// neighbours. An unknown ID counts as solid so it is drawn, not skipped.
func (b BlockID) Solid() bool {
	if !b.Known() {
		return true
	}
	return blocks[b].solid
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
