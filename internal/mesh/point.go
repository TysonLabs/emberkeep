package mesh

import "github.com/TysonLabs/emberkeep/internal/world"

// Lighter lights points on things drawn over one chunk's blocks that are
// not the blocks' own faces: the fine detail of internal/detail. It gives
// the same packed light BuildLit bakes into a vertex colour (LightCode),
// so the block shader draws it at every hour with no mesh made again.
//
// A Lighter reads the world as BuildLit does, and the same rule holds:
// nothing may write to the world while one is in use. It is for one
// goroutine.
type Lighter struct{ l *lighter }

// NewLighter makes the Lighter of chunk (cx, cy, cz). It works out the
// light of the glowing blocks round the chunk once, as BuildLit does, so
// make one for a chunk and use it for everything in that chunk.
func NewLighter(w *world.World, cx, cy, cz int) *Lighter {
	l := &lighter{
		w:  w,
		ox: cx * world.ChunkSize, oy: cy * world.ChunkSize, oz: cz * world.ChunkSize,
		corners: make([]corner, cornersPerSide*cornersPerSide*cornersPerSide),
	}
	l.lamps = findLamps(w, cx, cy, cz)
	return &Lighter{l}
}

// At gives the light of a small face at p, in world blocks, that looks
// along side: 0 to 5 for +X, -X, +Y, -Y, +Z, -Z (the order of
// detail.Sides). The sky's light and the darkness under rock are those of
// the nearest corner of the block grid in the chunk, the sun is looked
// for from p itself, and the light of glowing blocks is that of the cell
// the face looks into: what a parted block's small faces get. A point
// outside the chunk takes the nearest corner in it.
func (t *Lighter) At(p [3]float32, side int) [3]uint8 {
	l, s := t.l, &sides[side]
	near := func(v float32, origin int) int {
		return min(max(int(v+0.5), origin), origin+world.ChunkSize)
	}
	k := l.at(near(p[0], l.ox), near(p[1], l.oy), near(p[2], l.oz))
	var sunShare float32
	if k.dark < 1 {
		sunShare = sunlit(l.w, vec(p))
	}
	return lightOf(max(k.sky, hollowDark), sunShare, facing(s.normal), k.dark, l.lamps.atPoint(vec(p), s.normal), p[0], p[2])
}

// SelfLit is the packed light of a face that glows itself: it is drawn in
// its own warm colour at every hour (LightCode's face).
func SelfLit() [3]uint8 { return selfLit }
