package mesh

import (
	"math"

	"github.com/TysonLabs/emberkeep/internal/world"
)

// The light of glowing blocks (#368, #400): torches, lanterns, lit windows,
// a hearth's embers and ember ore. It spreads from each one through the
// cells that let light by, one step a block, and is one level weaker each
// step, as far as the block's own Light. A wall stops it; it goes round
// through a door or a tunnel. Where light from more than one meets, the
// strongest counts.
//
// It is worked out for the chunk and GlowReach blocks round it, each time
// the chunk is meshed. A path that leaves that box and comes back into it
// is not followed: it is longer than any light reaches.

// lamps is the light of glowing blocks for the box round one chunk: a level
// for each cell, 0 for none, up to world.GlowReach.
type lamps struct {
	w      *world.World
	lo     [3]int // the box's lowest cell, in world blocks
	levels []uint8
}

const (
	lampReach = world.GlowReach
	lampSide  = world.ChunkSize + 2*lampReach
)

// findLamps works out the light of the glowing blocks near the chunk, or
// gives nil when there are none. Only chunks that hold some are looked
// through.
func findLamps(w *world.World, cx, cy, cz int) *lamps {
	const n = world.ChunkSize
	l := &lamps{w: w, lo: [3]int{cx*n - lampReach, cy*n - lampReach, cz*n - lampReach}}
	var queue [lampReach + 1][]int32 // cells to spread from, by level
	for dx := -1; dx <= 1; dx++ {
		for dy := -1; dy <= 1; dy++ {
			for dz := -1; dz <= 1; dz++ {
				c := w.Chunk(cx+dx, cy+dy, cz+dz)
				if c == nil || c.Glowing() == 0 {
					continue
				}
				bx, by, bz := (cx+dx)*n, (cy+dy)*n, (cz+dz)*n
				for y := max(by, l.lo[1]); y < min(by+n, l.lo[1]+lampSide); y++ {
					for z := max(bz, l.lo[2]); z < min(bz+n, l.lo[2]+lampSide); z++ {
						for x := max(bx, l.lo[0]); x < min(bx+n, l.lo[0]+lampSide); x++ {
							level := c.At(x-bx, y-by, z-bz).Light()
							if level == 0 {
								continue
							}
							if l.levels == nil {
								l.levels = make([]uint8, lampSide*lampSide*lampSide)
							}
							i := l.index(x, y, z)
							if int(l.levels[i]) < level {
								l.levels[i] = uint8(level)
								queue[level] = append(queue[level], int32(i))
							}
						}
					}
				}
			}
		}
	}
	if l.levels == nil {
		return nil
	}
	// Spread from the brightest down, so each cell is set once to the
	// most light that reaches it.
	steps := [6]int{1, -1, lampSide, -lampSide, lampSide * lampSide, -lampSide * lampSide}
	for level := lampReach; level > 1; level-- {
		for _, i := range queue[level] {
			if int(l.levels[i]) != level {
				continue // a brighter path reached it first
			}
			x, rest := int(i)%lampSide, int(i)/lampSide
			z, y := rest%lampSide, rest/lampSide
			for k, step := range steps {
				// Stay in the box.
				switch k {
				case 0:
					if x == lampSide-1 {
						continue
					}
				case 1:
					if x == 0 {
						continue
					}
				case 2:
					if z == lampSide-1 {
						continue
					}
				case 3:
					if z == 0 {
						continue
					}
				case 4:
					if y == lampSide-1 {
						continue
					}
				case 5:
					if y == 0 {
						continue
					}
				}
				j := int(i) + step
				if int(l.levels[j]) >= level-1 {
					continue
				}
				jx, jrest := j%lampSide, j/lampSide
				jz, jy := jrest%lampSide, jrest/lampSide
				if w.Covers(l.lo[0]+jx, l.lo[1]+jy, l.lo[2]+jz) {
					continue
				}
				l.levels[j] = uint8(level - 1)
				queue[level-1] = append(queue[level-1], int32(j))
			}
		}
	}
	return l
}

func (l *lamps) index(x, y, z int) int {
	return ((y-l.lo[1])*lampSide+z-l.lo[2])*lampSide + x - l.lo[0]
}

// level gives the light in the cell at (x, y, z), in world blocks, and
// whether light can be there at all: false for a cell that light does not
// pass, or one outside the box.
func (l *lamps) level(x, y, z int) (float32, bool) {
	if x < l.lo[0] || y < l.lo[1] || z < l.lo[2] || x >= l.lo[0]+lampSide || y >= l.lo[1]+lampSide || z >= l.lo[2]+lampSide {
		return 0, false
	}
	if l.w.Covers(x, y, z) {
		return 0, false
	}
	return float32(l.levels[l.index(x, y, z)]), true
}

// share turns a level into the light it gives, as a share of glowLight
// (the blue of a code): strongest next to a lamp and falling off as the
// square of the level, so a torch makes a bright pool 2 or 3 blocks
// round it that fades out by about 7.
func share(level float32) float32 {
	f := max(level, 0) / lampReach
	return f * f
}

// atFace gives the light of glowing blocks at corner (r, u) of the face s
// of the block at (x, y, z), in world blocks: the mean over the four cells
// in front of the face that meet at that corner, of those light can be in.
func (l *lamps) atFace(x, y, z int, s *side, r, u int) float32 {
	if l == nil {
		return 0
	}
	front := [3]int{x + s.offset[0], y + s.offset[1], z + s.offset[2]}
	dr, du := float32(2*r-1), float32(2*u-1)
	var sum float32
	var count int
	for _, k := range [4][2]float32{{0, 0}, {dr, 0}, {0, du}, {dr, du}} {
		var c [3]int
		for a := range c {
			c[a] = front[a] + int(k[0]*s.right[a]+k[1]*s.up[a])
		}
		if v, ok := l.level(c[0], c[1], c[2]); ok {
			sum += v
			count++
		}
	}
	if count == 0 {
		return 0
	}
	return share(sum / float32(count))
}

// atPoint gives the light of glowing blocks at a point on a face that
// looks along normal: that of the cell just in front of it.
func (l *lamps) atPoint(at, normal vec) float32 {
	if l == nil {
		return 0
	}
	const ahead = 0.01
	v, _ := l.level(
		int(math.Floor(float64(at[0]+normal[0]*ahead))),
		int(math.Floor(float64(at[1]+normal[1]*ahead))),
		int(math.Floor(float64(at[2]+normal[2]*ahead))),
	)
	return share(v)
}

// Lamps is the light of glowing blocks round one chunk, for what is drawn
// on its own over the land, such as ground cover (#400). The zero Lamps
// gives no light.
type Lamps struct{ l *lamps }

// LampsNear works out the light of the glowing blocks round chunk (cx, cy,
// cz), as BuildLit does. The same rules about reading the world apply.
func LampsNear(w *world.World, cx, cy, cz int) Lamps {
	return Lamps{findLamps(w, cx, cy, cz)}
}

// At gives the light of glowing blocks in the cell at (x, y, z), in world
// blocks, as a share of the lamp colour of LightCode: 0 to 1. A cell
// outside the chunk's box, or one light does not pass, has none.
func (l Lamps) At(x, y, z int) float32 {
	if l.l == nil {
		return 0
	}
	v, _ := l.l.level(x, y, z)
	return share(v)
}
