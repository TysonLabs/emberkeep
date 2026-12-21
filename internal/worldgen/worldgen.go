// Package worldgen generates the land: the heart, the players' hexagons, the
// fogged hexagons round them, and the roads between. The same seed and the
// same number of players always give the same world on the same machine.
// The server is the source of truth for the world, so clients on other
// machines receive it instead of generating it.
package worldgen

import (
	"math"

	"github.com/TysonLabs/emberkeep/internal/world"
)

// All lengths are in blocks (0.5 m).
const (
	// Lift is how far the land stands above the bottom of the world: the
	// depth of the rock under it. The first worlds were 128 blocks tall with
	// the land at the bottom; the land kept its shape and moved up by Lift
	// when the world grew taller (#368), with solid rock under it.
	Lift = 160
	// WaterLevel is the height of the water surface: water fills every empty
	// block below it.
	WaterLevel = Lift + 26
	// beachHeight is how far above the water the sand reaches.
	beachHeight = 2
	// rockLine is the height above which the surface is bare stone.
	rockLine = Lift + 66
	// soilDepth is how many blocks of dirt or sand lie under the surface block.
	soilDepth = 3 * world.BlocksPerMetre
	// maxHeight leaves the top layers of the world free.
	maxHeight = world.WorldSizeY - 2
	// treeChance is the chance that a grass column grows a tree.
	treeChance = 0.0035
	// maxTreeReach is the furthest a canopy reaches from its trunk. Trees
	// rooted at the edge of generated land may put leaves this far beyond it.
	maxTreeReach = 6
)

// Salts keep the noise fields independent of each other.
const (
	saltHills uint32 = iota * 7919
	saltDetail
	saltRock
	saltTree
	saltTreeShape
	saltLeaf
	saltRidge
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

// Height returns the natural height of the ground at world block coordinates
// (x, z), before roads and hearths: the number of solid blocks a column
// would have. It is defined everywhere, also where no land is placed, so
// that land placed later meets land placed earlier. It is always between 1
// and the world's height less 2.
//
// The land is rolling hills, with ponds in the hollows and here and there a
// higher, rocky hill.
// landShift keeps the shape of the land where it was when the world box
// grew: see world.LandShift.
const landShift = world.LandShift

func Height(seed uint32, x, z int) int {
	return int(natural(seed, float64(x)+0.5, float64(z)+0.5))
}

func natural(seed uint32, fx, fz float64) float64 {
	fx, fz = fx-landShift, fz-landShift
	h := Lift + 34 + (fbm(fx/90, fz/90, seed+saltHills)-0.5)*38
	h += 26 * smoothstep(0.6, 0.8, fbm(fx/170, fz/170, seed+saltRidge))
	h += (fbm(fx/14, fz/14, seed+saltDetail) - 0.5) * 5
	return math.Min(maxHeight, math.Max(1, h))
}

// surface returns the block on top of a column of the given height.
func surface(seed uint32, x, z, height int) world.BlockID {
	x, z = x-landShift, z-landShift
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

// LeafClearance is how many blocks of open air a tree leaves above the ground
// under its canopy. It is taller than a player plus one step, so nobody is
// stopped by a canopy, even where the ground rises under it.
const LeafClearance = 6

// plantTree grows a tree on the column at (x, z) if its surface is grass.
// Leaves never replace another block; the trunk does.
func (l Land) plantTree(w *world.World, x, z int) {
	seed := l.Seed
	base := l.Ground(x, z)
	if w.At(x, base-1, z) != world.Grass {
		return
	}
	sx, sz := x-landShift, z-landShift // where the tree is in the shape of the land
	trunk := 11 + int(hash(sx, sz, seed+saltTreeShape)*6)
	radius := 4.2 + 1.6*hash(sz, sx, seed+saltTreeShape)
	radiusY := radius * 0.8
	crown := base + trunk - 1
	reach := int(radius) + 1 // at most maxTreeReach
	for dx := -reach; dx <= reach; dx++ {
		for dz := -reach; dz <= reach; dz++ {
			lowest := l.Ground(x+dx, z+dz) + LeafClearance
			for dy := -int(radiusY * 0.45); dy <= int(radiusY)+1; dy++ {
				if crown+dy < lowest {
					continue
				}
				d := float64(dx*dx+dz*dz)/(radius*radius) + float64(dy*dy)/(radiusY*radiusY)
				// Measured from Lift, so a canopy kept its shape when the
				// land was lifted (#368).
				ragged := (hash(sx+dx+(crown+dy-Lift)*57, sz+dz, seed+saltLeaf) - 0.5) * 0.5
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
