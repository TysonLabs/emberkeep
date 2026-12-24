package wildlife

import (
	"math"

	"github.com/TysonLabs/emberkeep/internal/world"
)

// Terrain is what the animals know of the land: the world as it is now,
// with what players have built, and where animals may be.
type Terrain struct {
	W *world.World
	// Allowed says whether animals may be placed in a column. Nil means
	// everywhere. The game leaves out the fogged land and every world that
	// is not the land.
	Allowed func(x, z int) bool
	// Biome gives a column's biome, or "" for every biome. Nil gives "".
	// Biomes are not built yet: it is the hook for them (docs/design.md,
	// "The land").
	Biome func(x, z int) string
	// Hearths are the middles of the players' hearths, across the ground.
	Hearths [][2]float64
	// hearthside is how far the hearthside reaches from one: the herd sets
	// it from its tuning.
	hearthside float64
}

// Column is what stands in a column of the world, from above.
type Column struct {
	OK bool // there is ground to stand on or water to swim in
	// Ground is the height the feet stand at: the top of the block under
	// them. Over water it is the water's surface.
	Ground int
	// Surface is the block stood on, or Water.
	Surface world.BlockID
	// Bed is the top of the ground under water, for a column of water.
	Bed int
	// Canopy says leaves or a trunk are over the ground.
	Canopy bool
	// Perch is the height a bird stands at on the column's top: a tree's
	// crown or something built at least 2 blocks tall. 0: no perch.
	Perch int
}

// natural says whether a block is ground the land is made of.
func natural(b world.BlockID) bool {
	switch b {
	case world.Grass, world.Dirt, world.Stone, world.Sand:
		return true
	}
	return false
}

// byPlayer says whether a block was put there by a player: not ground, water,
// a trunk or leaves.
func byPlayer(b world.BlockID) bool {
	if b.Liquid() {
		return false
	}
	switch b {
	case world.Air, world.Grass, world.Dirt, world.Stone, world.Sand, world.Water, world.Log, world.Leaves:
		return false
	}
	return true
}

// Column looks down the column at (x, z).
func (t Terrain) Column(x, z int) Column {
	var c Column
	if t.W == nil {
		return c
	}
	y := t.W.Ceiling(x, z) - 1
	for y >= 0 && t.W.At(x, y, z) == world.Air {
		y--
	}
	if y < 0 {
		return c
	}
	top := t.W.At(x, y, z)
	if top == world.Leaves || (byPlayer(top) && !natural(t.W.At(x, y-1, z)) && !t.W.At(x, y-1, z).Liquid()) {
		c.Perch = y + 1
	}
	for ; y >= 0; y-- {
		b := t.W.At(x, y, z)
		if b.Liquid() {
			b = world.Water // still or flowing (#388)
		}
		switch b {
		case world.Air:
			continue
		case world.Leaves, world.Log:
			c.Canopy = true
			continue
		case world.Water:
			c.OK, c.Surface, c.Ground = true, world.Water, y+1
			for y--; y >= 0 && t.W.At(x, y, z).Liquid(); y-- {
			}
			c.Bed = y + 1
			return c
		}
		c.OK, c.Surface, c.Ground = true, b, y+1
		if under := t.W.At(x, y-1, z); b.Keep() || under.Keep() {
			// The Keep and its Crag, their grass and trees included, are
			// no animal's habitat and no bird's perch.
			c.Perch = 0
			if !b.Keep() {
				c.Surface = under
			}
		}
		return c
	}
	return c
}

// allowed says whether animals may be placed in a column.
func (t Terrain) allowed(x, z int) bool { return t.Allowed == nil || t.Allowed(x, z) }

func (t Terrain) biome(x, z int) string {
	if t.Biome == nil {
		return ""
	}
	return t.Biome(x, z)
}

// byHearth says whether a place is within blocks of a player's hearth.
func (t Terrain) byHearth(x, z, blocks float64) bool {
	for _, h := range t.Hearths {
		if math.Hypot(h[0]-x, h[1]-z) <= blocks {
			return true
		}
	}
	return false
}

// edgeReach is how far a tree may be from the edge of the woods, in blocks.
const edgeReach = 6

// shoreReach is how far water may be from a column of shore, in blocks.
const shoreReach = 3

// fits says whether a column is a habitat, and gives the height an animal
// of it is placed at.
func (t Terrain) fits(h Habitat, x, z int) (Column, bool) {
	c := t.Column(x, z)
	if !c.OK {
		return c, false
	}
	switch h {
	case Meadow:
		return c, c.Surface == world.Grass && !c.Canopy
	case Woods:
		return c, c.Surface == world.Grass && c.Canopy
	case WoodsEdge:
		if c.Surface != world.Grass || c.Canopy {
			return c, false
		}
		for d := 2; d <= edgeReach; d += 2 {
			for _, s := range [4][2]int{{d, 0}, {-d, 0}, {0, d}, {0, -d}} {
				if t.Column(x+s[0], z+s[1]).Canopy {
					return c, true
				}
			}
		}
		return c, false
	case Hearthside:
		return c, natural(c.Surface) && t.byHearth(float64(x)+0.5, float64(z)+0.5, t.hearthside)
	case Shore:
		if c.Surface != world.Grass && c.Surface != world.Sand {
			return c, false
		}
		for d := 1; d <= shoreReach; d++ {
			for _, s := range [4][2]int{{d, 0}, {-d, 0}, {0, d}, {0, -d}} {
				if w := t.Column(x+s[0], z+s[1]); w.OK && w.Surface == world.Water {
					return c, true
				}
			}
		}
		return c, false
	case Water:
		return c, c.Surface == world.Water && c.Ground-c.Bed >= 2
	case Perch:
		return c, c.Perch > 0
	}
	return c, false
}

// walkable says whether a ground animal at height y may step into a
// column: dry ground at most one block up or down.
func walkable(c Column, y float64) bool {
	if !c.OK || c.Surface == world.Water {
		return false
	}
	d := float64(c.Ground) - y
	return d <= 1.01 && d >= -1.01
}
