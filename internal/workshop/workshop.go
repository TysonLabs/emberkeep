// Package workshop is the shape of a player's workshop: a blank, private
// place with a floor and room to build, where every brush works and
// nothing else happens. The server makes one for each player who goes
// there; the game and the server both ask Inside which blocks may be
// changed in it.
package workshop

import (
	"math"

	"github.com/TysonLabs/emberkeep/internal/world"
)

// The room to build, in blocks: a box Size wide and deep and Height high,
// standing on the floor. One block is 0.5 m, so it is 16 m on each side.
//
// The room is exactly one chunk, Chunk, so a build is saved as that
// chunk's bytes (a blueprint) with the chunk's own checks.
const (
	Min    = world.ChunkSize // the lowest x and z inside
	Size   = world.ChunkSize // how many blocks wide and deep
	Floor  = world.ChunkSize // the height of the floor's top: feet stand here
	Height = world.ChunkSize // how many blocks high
	rim    = 4               // the floor that runs on outside the room, to stand on
	line   = 4               // a lighter line on the floor every so many blocks: 2 m
)

// Lo and Hi are the room to build as a box: Lo its lowest corner, inside
// it, and Hi the corner just past it.
var (
	Lo = [3]int{Min, Floor, Min}
	Hi = [3]int{Min + Size, Floor + Height, Min + Size}
)

// Chunk is the chunk that is the room to build.
var Chunk = [3]int{Min / world.ChunkSize, Floor / world.ChunkSize, Min / world.ChunkSize}

// Inside reports whether the block at (x, y, z) is in the room to build:
// above the floor and within the box. Only these may be changed.
func Inside(x, y, z int) bool {
	return x >= Min && x < Min+Size && z >= Min && z < Min+Size && y >= Floor && y < Floor+Height
}

// Start is where a player arrives: on the rim, in the middle of one side,
// facing into the room (yaw Pi/2 looks along +Z).
var (
	Start    = [3]float64{Min + Size/2, Floor, Min - 2}
	StartYaw = math.Pi / 2
)

// Build makes a new, empty workshop: a floor of stone with a lighter line
// every 2 m inside the room, so a builder can measure, and a rim of sand
// outside it.
func Build() *world.World {
	w := new(world.World)
	for x := Min - rim; x < Min+Size+rim; x++ {
		for z := Min - rim; z < Min+Size+rim; z++ {
			in := x >= Min && x < Min+Size && z >= Min && z < Min+Size
			top := world.Sand
			if in && (x-Min)%line != 0 && (z-Min)%line != 0 {
				top = world.Stone
			}
			for y := Floor - 2; y < Floor-1; y++ {
				w.Set(x, y, z, world.Stone)
			}
			w.Set(x, Floor-1, z, top)
		}
	}
	return w
}

// Sliced gives a copy of the room of a world with only its lowest layers
// layers kept, for the toolbar's layer slicer (#296): the game draws and
// aims at the room from it, so what is hidden cannot be clicked. The copy
// holds the room's chunk and nothing else.
func Sliced(w *world.World, layers int) *world.World {
	c := new(world.World)
	data := w.AppendRuns(nil, Chunk[0], Chunk[1], Chunk[2])
	if c.LoadChunk(Chunk[0], Chunk[1], Chunk[2], data) != nil {
		return c
	}
	for y := Floor + max(layers, 0); y < Floor+Height; y++ {
		for z := Min; z < Min+Size; z++ {
			for x := Min; x < Min+Size; x++ {
				c.ClearFittings(x, y, z)
				if c.At(x, y, z) != world.Air {
					c.Set(x, y, z, world.Air)
				}
			}
		}
	}
	return c
}
