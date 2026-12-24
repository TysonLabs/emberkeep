package mesh

import (
	"math"

	"github.com/TysonLabs/emberkeep/internal/world"
)

// Lighter lights points on things drawn over one chunk's blocks that are
// not the blocks' own faces: the fine detail of internal/detail. It gives
// the same packed light BuildLit bakes into a vertex colour (LightCode),
// so the block shader draws it at every hour with no mesh made again.
//
// A Lighter reads the world as BuildLit does, and the same rule holds:
// nothing may write to the world while one is in use.
//
// A Lighter is for ONE goroutine: it fills its corners as they are asked
// for, with no lock. Two workers must never share one, not even for two
// cells of one chunk. detail.BuildChunk keeps the rule: one job is one
// chunk on one worker with one Lighter (docs/detail.md, "Off the frame
// thread"). Two Lighters of one chunk give the same light.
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
// the face looks into. A point outside the chunk takes the nearest corner
// in it.
//
// Detail may be set back into its block by one small cube (a recessed
// panel, a window's reveal, a backing face). The cell in front of such a
// face is the dressed block itself, or the next block of the wall: whole
// blocks, which light does not enter. The face then takes the light of
// the nearest cell that light can be in, if that cell is no further from
// p than a recess is deep (recessDeep). So a recessed panel is lit as the
// flush timber beside it, and a point deep in a wall still gets nothing.
func (t *Lighter) At(p [3]float32, side int) [3]uint8 {
	l, s := t.l, &sides[side]
	near := func(v float32, origin int) int {
		return min(max(int(v+0.5), origin), origin+world.ChunkSize)
	}
	k := l.at(near(p[0], l.ox), near(p[1], l.oy), near(p[2], l.oz))
	var sunShare float32
	towards := facing(s.normal)
	if k.dark < 1 && towards > 0 {
		sunShare = sunlit(l.w, vec(p))
	}
	return lightOf(max(k.sky, hollowDark), sunShare, towards, k.dark, l.lamps.nearPoint(vec(p), s.normal), p[0], p[2])
}

// recessDeep is how far from a point of detail the cell whose lamp light
// it takes may be, in blocks: one small cube (the deepest a recipe may
// set detail back, docs/detail.md) and a little for rounding.
const recessDeep = 1.0/8 + 0.01

// nearPoint gives the light of glowing blocks at a point of detail on a
// face that looks along normal: that of the cell just in front of it or,
// if no light can be there (a whole block), of the nearest of the six
// cells round that one that light can be in and that is within
// recessDeep of the point. Of two as near, the brighter counts, so the
// answer does not depend on the order they are looked at in.
func (l *lamps) nearPoint(at, normal vec) float32 {
	if l == nil {
		return 0
	}
	const ahead = 0.01
	var c [3]int
	for a := range c {
		c[a] = int(math.Floor(float64(at[a] + normal[a]*ahead)))
	}
	if v, ok := l.level(c[0], c[1], c[2]); ok {
		return share(v)
	}
	best, least := float32(0), float32(recessDeep)
	for a := 0; a < 3; a++ {
		for _, d := range [2]int{-1, 1} {
			// How far the point is from the cell next door on this side.
			far := at[a] - float32(c[a])
			if d > 0 {
				far = float32(c[a]+1) - at[a]
			}
			far = max(far, 0)
			if far > least {
				continue
			}
			k := c
			k[a] += d
			v, ok := l.level(k[0], k[1], k[2])
			if !ok {
				continue
			}
			if far < least || v > best {
				best, least = v, far
			}
		}
	}
	return share(best)
}

// SelfLit is the packed light of a face that glows itself: it is drawn in
// its own warm colour at every hour (LightCode's face).
func SelfLit() [3]uint8 { return selfLit }
