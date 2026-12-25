// Package smallmap works out the picture of the HUD's small map: one pixel
// for each column of the world round the player, coloured by its top block,
// north up. It keeps the top of each column it has read, a chunk column at a
// time, so moving the picture is a copy and not a new scan of the world.
// It draws nothing; cmd/emberkeep puts the picture on the screen. See
// "HUD" in docs/ui.md and issue #165.
package smallmap

import (
	"image/color"
	"math"

	"github.com/TysonLabs/emberkeep/internal/atlas"
	"github.com/TysonLabs/emberkeep/internal/world"
)

const (
	// Across is how many blocks the map shows from edge to edge (64 m).
	Across = 128
	// Pad is how many more columns the picture holds on each side, so it
	// can slide under the player between two builds.
	Pad = 8
	// Side is the width and height of the picture, in pixels: one a column.
	Side = Across + 2*Pad
	// Every is the least time between two builds, in seconds.
	Every = 0.1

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

// Map is the small map's picture and what it was built from. The zero
// value is empty and ready to use.
type Map struct {
	cols   map[[2]int]*column // by chunk column
	centre [2]int             // the column the picture was built round
	built  bool               // Pixels holds a picture
	dirty  bool               // a chunk under the picture changed since
	since  float64            // seconds since the last build

	// Pixels is the picture, Side by Side, row by row from the north
	// (lowest z) and west (lowest x) first. A column with no ground is
	// clear.
	Pixels []color.RGBA
}

// Reset forgets everything: call it when the player goes into another
// world.
func (m *Map) Reset() { *m = Map{Pixels: m.Pixels} }

// Centre gives the column the picture is built round: its pixel
// (Side/2, Side/2) is that column.
func (m *Map) Centre() [2]int { return m.centre }

// Built says whether Pixels holds a picture.
func (m *Map) Built() bool { return m.built }

// Forget drops what is known of the chunks given, by chunk coordinates,
// because their blocks changed. The picture is built again at the next
// Update that may build when one of them lies under it.
func (m *Map) Forget(chunks [][3]int) {
	lo := [2]int{m.centre[0] - Side/2, m.centre[1] - Side/2}
	for _, c := range chunks {
		delete(m.cols, [2]int{c[0], c[2]})
		x, z := c[0]*world.ChunkSize, c[2]*world.ChunkSize
		if x < lo[0]+Side && x+world.ChunkSize > lo[0] && z < lo[1]+Side && z+world.ChunkSize > lo[1] {
			m.dirty = true
		}
	}
}

// Update builds the picture again round the player, standing at (x, z) in
// blocks, when it is due: the player has moved to another column or a
// chunk under the picture has changed, and Every seconds have passed since
// the last build. A player who has slid Pad columns from the centre gets a
// new picture at once, so the picture never runs out under them. dt is
// the seconds since the last call. It reports whether it built.
func (m *Map) Update(w *world.World, x, z, dt float64) bool {
	m.since += dt
	at := [2]int{int(math.Floor(x)), int(math.Floor(z))}
	if m.built {
		if !m.dirty && at == m.centre {
			return false
		}
		far := max(abs(at[0]-m.centre[0]), abs(at[1]-m.centre[1])) >= Pad
		if m.since < Every && !far {
			return false
		}
	}
	m.build(w, at)
	return true
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

// build makes the picture round the column at, and lets go of the columns
// it has read that are far from it.
func (m *Map) build(w *world.World, at [2]int) {
	if len(m.Pixels) != Side*Side {
		m.Pixels = make([]color.RGBA, Side*Side)
	}
	m.centre, m.built, m.dirty, m.since = at, true, false, 0
	x0, z0 := at[0]-Side/2, at[1]-Side/2
	// One row more to the north, for the relief of the first row.
	north := make([]int, Side)
	for i := range north {
		_, north[i] = m.top(w, x0+i, z0-1)
	}
	for j := 0; j < Side; j++ {
		for i := 0; i < Side; i++ {
			b, h := m.top(w, x0+i, z0+j)
			m.Pixels[j*Side+i] = Colour(b, h, north[i])
			north[i] = h
		}
	}
	m.trim(x0, z0)
}

// top gives the top block of the column (x, z) and the height of its top
// face. Outside the world, or with no ground, it gives Air and 0.
func (m *Map) top(w *world.World, x, z int) (world.BlockID, int) {
	if x < 0 || z < 0 || x >= world.WorldSizeX || z >= world.WorldSizeZ {
		return world.Air, 0
	}
	key := [2]int{x / world.ChunkSize, z / world.ChunkSize}
	c := m.cols[key]
	if c == nil {
		c = read(w, key[0], key[1], Skipped)
		if m.cols == nil {
			m.cols = map[[2]int]*column{}
		}
		m.cols[key] = c
	}
	i := (z%world.ChunkSize)*world.ChunkSize + x%world.ChunkSize
	return c.top[i], int(c.high[i])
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

// trim lets go of the chunk columns more than one chunk away from the
// picture whose north-west column is (x0, z0), so a long walk does not
// keep the whole world.
func (m *Map) trim(x0, z0 int) {
	lo := [2]int{x0/world.ChunkSize - 1, z0/world.ChunkSize - 1}
	hi := [2]int{(x0+Side)/world.ChunkSize + 1, (z0+Side)/world.ChunkSize + 1}
	for k := range m.cols {
		if k[0] < lo[0] || k[0] > hi[0] || k[1] < lo[1] || k[1] > hi[1] {
			delete(m.cols, k)
		}
	}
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
