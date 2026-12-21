package mesh

import (
	"github.com/TysonLabs/emberkeep/internal/atlas"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// Flowing water (#388) is drawn lower the shallower it is: its surface is
// at world.World.WaterHeight, and its sides reach from that of the water
// or air next to it up to its own. Its top shows the way it runs with a
// tile whose streaks the block shader moves that way; its sides have
// streaks that move down.

// waterFace says how the face of the water block b at (x, y, z) on side s
// is drawn: from lo to hi up the block on a side face (a top face is at
// hi), with tile. show is false for a face that is not drawn. A whole
// face (0 to 1 with the block's own tile) is drawn and joined as still
// water's faces always were.
func waterFace(w *world.World, b world.BlockID, x, y, z int, s *side) (lo, hi float32, tile world.Tile, show bool) {
	h := float32(w.WaterHeight(x, y, z))
	nx, ny, nz := x+s.offset[0], y+s.offset[1], z+s.offset[2]
	switch {
	case s.offset[1] > 0: // the top
		if h < 1 {
			return h, h, runTile(w, x, y, z, h), true
		}
		return 0, 1, b.Tile(s.face), faceVisible(w, b, nx, ny, nz)
	case s.offset[1] < 0: // the bottom
		return 0, 1, b.Tile(s.face), faceVisible(w, b, nx, ny, nz)
	}
	if ny < 0 || nx < 0 || nx >= world.WorldSizeX || nz < 0 || nz >= world.WorldSizeZ {
		return 0, 0, 0, false // the world's walls are never drawn
	}
	n := w.At(nx, ny, nz)
	switch {
	case n == world.Air || n.Shape() != nil:
		// A torch or a lantern (#400) hides almost none of the face.
		return 0, h, b.Tile(s.face), true
	case n.Liquid():
		// Only the part over shallower water next to it shows.
		if nh := float32(w.WaterHeight(nx, ny, nz)); nh < h {
			return nh, h, b.Tile(s.face), true
		}
	}
	return 0, 0, 0, false
}

// runTile gives the tile of the top of flowing water h deep at (x, y, z):
// streaks that run the way the water runs, towards the sides where it is
// lowest; still water's tile where it runs no way.
func runTile(w *world.World, x, y, z int, h float32) world.Tile {
	// How much lower the surface is on each side: air is as low as can be,
	// and a block holds the water as high as it is.
	drop := func(dx, dz int) float32 {
		n := w.At(x+dx, y, z+dz)
		switch {
		case n.Liquid():
			return h - float32(w.WaterHeight(x+dx, y, z+dz))
		case n == world.Air:
			return h
		}
		return 0
	}
	east, south := drop(1, 0)-drop(-1, 0), drop(0, 1)-drop(0, -1)
	switch {
	case east == 0 && south == 0:
		return world.TileWater
	case abs32(east) >= abs32(south) && east > 0:
		return world.TileFlowRight
	case abs32(east) >= abs32(south):
		return world.TileFlowLeft
	case south > 0:
		return world.TileFlowDown // a top's tile runs down to +Z
	}
	return world.TileFlowUp
}

func abs32(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}

// addWaterFace adds one face of a water block at cell (in the chunk), drawn
// from lo to hi up the block on a side and at hi on a top: a face that is
// not whole, so it is never joined to another. The tile is cut to the part
// of the face that shows, so its streaks keep their size.
func (m *Mesh) addWaterFace(cell [3]int, s *side, lo, hi float32, f *blockFace) {
	u0, v0, u1, v1 := atlas.UV(f.tile)
	for _, c := range corners {
		up := c[1]
		for a := 0; a < 3; a++ {
			k := 0.5 + s.normal[a]*0.5 + s.right[a]*(c[0]-0.5) + s.up[a]*(c[1]-0.5)
			if a == 1 {
				switch {
				case s.normal[1] > 0:
					k = hi
				case s.normal[1] == 0:
					k = lo + (hi-lo)*k
					up = k // a side's tile is cut to the part that shows
				}
			}
			m.Positions = append(m.Positions, float32(cell[a])+k)
		}
		u := u0
		if c[0] == 1 {
			u = u1
		}
		// The top of the tile image (v0) is at the top of the face.
		m.UVs = append(m.UVs, u, v1+(v0-v1)*up)
		m.Repeats = append(m.Repeats, 0, 0)
		m.Normals = append(m.Normals, s.normal[0], s.normal[1], s.normal[2])
		col := f.colour[int(c[0])][int(c[1])]
		m.Colors = append(m.Colors, col[0], col[1], col[2], f.alpha)
	}
}

// addWaterTopGapFace adds the part of a shallow water surface visible
// through one missing small cube in a parted block above it. The surface is
// at height rather than at the boundary between the two blocks.
func (m *Mesh) addWaterTopGapFace(cell, small [3]int, s *side, height float32, tile world.Tile, colour [3]uint8, alpha uint8) {
	const n = world.Parts
	u0, v0, u1, v1 := atlas.UV(tile)
	for _, c := range corners {
		var across, along float32
		for a := 0; a < 3; a++ {
			k := (float32(small[a]) + 0.5 + s.right[a]*(c[0]-0.5) + s.up[a]*(c[1]-0.5)) / n
			if a == 1 {
				k = height
			}
			m.Positions = append(m.Positions, float32(cell[a])+k)
			across += (k - 0.5) * s.right[a]
			along += (k - 0.5) * s.up[a]
		}
		across, along = across+0.5, along+0.5
		m.UVs = append(m.UVs, u0+(u1-u0)*across, v1+(v0-v1)*along)
		m.Repeats = append(m.Repeats, 0, 0)
		m.Normals = append(m.Normals, s.normal[0], s.normal[1], s.normal[2])
		m.Colors = append(m.Colors, colour[0], colour[1], colour[2], alpha)
	}
}
