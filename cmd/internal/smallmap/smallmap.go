// Package smallmap works out the picture of the Map (M): the whole land from
// above, coloured by the top block of each place, north up (whole.go). It
// draws nothing; cmd/emberkeep puts the picture on the screen. See "The Map"
// in docs/ui.md.
package smallmap

import (
	"image/color"
	"math"

	"github.com/TysonLabs/emberkeep/internal/atlas"
	"github.com/TysonLabs/emberkeep/internal/world"
)

const (
	// relief is how much lighter a column is for each block it stands
	// above the column north of it, and darker below; reliefMost caps the
	// step it counts.
	relief     = 0.07
	reliefMost = 3
)

// Skipped says whether the map looks through a block to the ground under
// it: air, and the leaves and trunks of trees. The land border's posts
// stand on the same ground (groundAt in cmd/emberkeep/plot.go).
func Skipped(b world.BlockID) bool {
	return b == world.Air || b == world.Leaves || b == world.Log
}

// column is the top of each column of one chunk column: the block and the
// height of its top face, in blocks. A height of 0 is a column with no
// ground at all.
type column struct {
	top  [world.ChunkSize * world.ChunkSize]world.BlockID
	high [world.ChunkSize * world.ChunkSize]uint16
}

// read finds the top of every column of the chunk column (cx, cz), from the
// highest chunk down, skipping chunks that hold nothing. It looks through
// the blocks that through says.
func read(w *world.World, cx, cz int, through func(world.BlockID) bool) *column {
	c := new(column)
	left := len(c.top)
	for cy := world.WorldChunksY - 1; cy >= 0 && left > 0; cy-- {
		ch := w.Chunk(cx, cy, cz)
		if ch == nil {
			continue
		}
		for i := range c.top {
			if c.high[i] != 0 {
				continue
			}
			lx, lz := i%world.ChunkSize, i/world.ChunkSize
			for ly := world.ChunkSize - 1; ly >= 0; ly-- {
				if b := ch.At(lx, ly, lz); !through(b) {
					c.top[i], c.high[i] = b, uint16(cy*world.ChunkSize+ly+1)
					left--
					break
				}
			}
		}
	}
	return c
}

// Colour gives a column's pixel: the colour of its top block's top face
// from afar, lighter where it stands above the column north of it and
// darker below, so hills and steps show. Water is flat. A column with no
// ground is clear.
func Colour(b world.BlockID, high, north int) color.RGBA {
	if high == 0 {
		return color.RGBA{}
	}
	c := atlas.Average(b.Tile(world.FaceTop))
	if b.Liquid() || north == 0 {
		return c
	}
	step := float64(max(-reliefMost, min(reliefMost, high-north)))
	f := 1 + relief*step
	shade := func(v uint8) uint8 { return uint8(math.Round(math.Min(255, float64(v)*f))) }
	return color.RGBA{shade(c.R), shade(c.G), shade(c.B), 255}
}

// Place gives where something dx, dz blocks from the player is drawn on a
// square map that shows half blocks from its middle to each edge, as an
// offset from the middle in blocks. Something beyond the edge is pinned to
// the edge, on the line from the player towards it, and out says so.
func Place(dx, dz, half float64) (x, z float64, out bool) {
	far := math.Max(math.Abs(dx), math.Abs(dz))
	if far <= half {
		return dx, dz, false
	}
	return dx * half / far, dz * half / far, true
}
