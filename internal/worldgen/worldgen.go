// Package worldgen generates the valley. The same seed always gives the same
// world on the same machine. The server is the source of truth for the world,
// so clients on other machines receive it instead of generating it.
package worldgen

import (
	"math"

	"github.com/TysonLabs/emberkeep/internal/world"
)

// All lengths are in blocks (0.5 m).
const (
	// WaterLevel is the height of the lake surface: water fills every empty
	// block below it.
	WaterLevel = 26
	// beachHeight is how far above the water the sand reaches.
	beachHeight = 2
	// rockLine is the height above which the surface is bare stone.
	rockLine = 74
	// soilDepth is how many blocks of dirt or sand lie under the surface block.
	soilDepth = 3 * world.BlocksPerMetre
	// maxHeight leaves the top layers of the world free.
	maxHeight = world.WorldSizeY - 2
	// treeMargin keeps tree canopies inside the world.
	treeMargin = 8
	// treeChance is the chance that a grass column grows a tree.
	treeChance = 0.0035
)

// Valley layout, as fractions of the world's width and depth measured from
// its centre (-0.5 to 0.5).
const (
	lakeZ, lakeRadius = -0.08, 0.085
	peakZ, peakRadius = 0.36, 0.11
)

// Salts keep the noise fields independent of each other.
const (
	saltHills uint32 = iota * 7919
	saltDetail
	saltRock
	saltTree
	saltTreeShape
	saltLeaf
)

func hash(x, y int, seed uint32) float64 {
	n := uint32(x)*374761393 + uint32(y)*668265263 + seed*2246822519
	n = (n ^ (n >> 13)) * 1274126177
	n ^= n >> 16
	return float64(n&0xffffff) / 16777216
}

// valueNoise is smooth noise in [0, 1) with one lattice point per unit.
func valueNoise(x, y float64, seed uint32) float64 {
	xi, yi := math.Floor(x), math.Floor(y)
	fx, fy := x-xi, y-yi
	fx, fy = fx*fx*(3-2*fx), fy*fy*(3-2*fy)
	ix, iy := int(xi), int(yi)
	a, b := hash(ix, iy, seed), hash(ix+1, iy, seed)
	c, d := hash(ix, iy+1, seed), hash(ix+1, iy+1, seed)
	return (a*(1-fx)+b*fx)*(1-fy) + (c*(1-fx)+d*fx)*fy
}

func fbm(x, y float64, seed uint32) float64 {
	sum, amp, total := 0.0, 1.0, 0.0
	for octave := uint32(0); octave < 4; octave++ {
		sum += amp * valueNoise(x, y, seed+octave)
		total += amp
		amp *= 0.5
		x, y = x*2, y*2
	}
	return sum / total
}

func smoothstep(e0, e1, x float64) float64 {
	t := math.Min(1, math.Max(0, (x-e0)/(e1-e0)))
	return t * t * (3 - 2*t)
}

func bump(du, dv, radius float64) float64 {
	return math.Exp(-(du*du + dv*dv) / (2 * radius * radius))
}

// Height returns the number of solid ground blocks in the column at world
// block coordinates (x, z); the surface block is at Height-1. Trees and water
// are not counted. It is always between 1 and the world's height less 2.
//
// The valley is rolling hills with a lake basin near the middle, a ring of
// mountains around the edge, and one peak at the far (+Z) end.
func Height(seed uint32, x, z int) int {
	fx, fz := float64(x), float64(z)
	u := (fx+0.5)/world.WorldSizeX - 0.5
	v := (fz+0.5)/world.WorldSizeZ - 0.5

	h := 38 + (fbm(fx/90, fz/90, seed+saltHills)-0.5)*40
	h += 62 * smoothstep(0.55, 1.05, 2*math.Hypot(u, v))
	h -= 26 * bump(u, v-lakeZ, lakeRadius)
	h += 46 * bump(u, v-peakZ, peakRadius)
	h += (fbm(fx/14, fz/14, seed+saltDetail) - 0.5) * 5

	return int(math.Min(maxHeight, math.Max(1, h)))
}

// surface returns the block on top of a column of the given height.
func surface(seed uint32, x, z, height int) world.BlockID {
	switch {
	case height <= WaterLevel+beachHeight:
		return world.Sand
	case float64(height) > rockLine+8*(valueNoise(float64(x)/6, float64(z)/6, seed+saltRock)-0.5):
		return world.Stone
	default:
		return world.Grass
	}
}

// blockAt returns the terrain block at height y in a column: the surface
// block on top, soil under it, stone below, and water above up to the lake
// surface.
func blockAt(top world.BlockID, height, y int) world.BlockID {
	switch {
	case y >= height:
		if y < WaterLevel {
			return world.Water
		}
		return world.Air
	case y == height-1:
		return top
	case y >= height-1-soilDepth && top != world.Stone:
		if top == world.Sand {
			return world.Sand
		}
		return world.Dirt
	default:
		return world.Stone
	}
}

// Generate builds the whole world for a seed.
func Generate(seed uint32) *world.World {
	w := new(world.World)
	for x := 0; x < world.WorldSizeX; x++ {
		for z := 0; z < world.WorldSizeZ; z++ {
			height := Height(seed, x, z)
			top := surface(seed, x, z, height)
			fill := height
			if fill < WaterLevel {
				fill = WaterLevel
			}
			for y := 0; y < fill; y++ {
				w.Set(x, y, z, blockAt(top, height, y))
			}
		}
	}
	for x := treeMargin; x < world.WorldSizeX-treeMargin; x++ {
		for z := treeMargin; z < world.WorldSizeZ-treeMargin; z++ {
			if hash(x, z, seed+saltTree) < treeChance {
				plantTree(w, seed, x, z)
			}
		}
	}
	return w
}

// LeafClearance is how many blocks of open air a tree leaves above the ground
// under its canopy. It is taller than a player plus one step, so nobody is
// stopped by a canopy, even where the ground rises under it.
const LeafClearance = 6

// plantTree grows a tree on the column at (x, z) if its surface is grass.
// Leaves never replace another block; the trunk does.
func plantTree(w *world.World, seed uint32, x, z int) {
	base := Height(seed, x, z)
	if w.At(x, base-1, z) != world.Grass {
		return
	}
	trunk := 11 + int(hash(x, z, seed+saltTreeShape)*6)
	radius := 4.2 + 1.6*hash(z, x, seed+saltTreeShape)
	radiusY := radius * 0.8
	crown := base + trunk - 1
	reach := int(radius) + 1
	for dx := -reach; dx <= reach; dx++ {
		for dz := -reach; dz <= reach; dz++ {
			lowest := Height(seed, x+dx, z+dz) + LeafClearance
			for dy := -int(radiusY * 0.45); dy <= int(radiusY)+1; dy++ {
				if crown+dy < lowest {
					continue
				}
				d := float64(dx*dx+dz*dz)/(radius*radius) + float64(dy*dy)/(radiusY*radiusY)
				ragged := (hash(x+dx+(crown+dy)*57, z+dz, seed+saltLeaf) - 0.5) * 0.5
				if d < 0.85+ragged && w.At(x+dx, crown+dy, z+dz) == world.Air {
					w.Set(x+dx, crown+dy, z+dz, world.Leaves)
				}
			}
		}
	}
	for y := base; y < base+trunk; y++ {
		w.Set(x, y, z, world.Log)
	}
}
