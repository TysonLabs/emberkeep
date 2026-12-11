// Package worldgen generates terrain. The same seed always gives the same
// world, on the client and on the server.
package worldgen

import (
	"math"

	"github.com/TysonLabs/emberkeep/internal/world"
)

const (
	// sandLevel is the highest surface height, in blocks, that is sand.
	sandLevel = 10
	// soilDepth is how many blocks of dirt or sand lie under the surface block.
	soilDepth = 3 * world.BlocksPerMetre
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

// Height returns the number of solid blocks in the column at world block
// coordinates (x, z). The surface block is at Height-1. It is always at
// least 1.
func Height(seed uint32, x, z int) int {
	h := 14 + (fbm(float64(x)/40, float64(z)/40, seed)-0.5)*36
	if h < 1 {
		return 1
	}
	return int(h)
}

// blockAt returns the block at world height y in a column of the given height.
func blockAt(height, y int) world.BlockID {
	sandy := height <= sandLevel
	switch {
	case y >= height:
		return world.Air
	case y == height-1 && !sandy:
		return world.Grass
	case y >= height-1-soilDepth:
		if sandy {
			return world.Sand
		}
		return world.Dirt
	default:
		return world.Stone
	}
}

// Chunk generates the chunk at chunk coordinates (cx, cy, cz).
func Chunk(seed uint32, cx, cy, cz int) *world.Chunk {
	c := new(world.Chunk)
	for x := 0; x < world.ChunkSize; x++ {
		for z := 0; z < world.ChunkSize; z++ {
			height := Height(seed, cx*world.ChunkSize+x, cz*world.ChunkSize+z)
			for y := 0; y < world.ChunkSize; y++ {
				c.Set(x, y, z, blockAt(height, cy*world.ChunkSize+y))
			}
		}
	}
	return c
}
