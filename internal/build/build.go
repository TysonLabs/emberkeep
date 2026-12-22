// Package build changes the blocks of the world the way a player does: it
// breaks and places groups of blocks, and reports which chunks must be drawn
// again. It does not depend on a graphics library.
package build

import (
	"math"
	"sort"

	"github.com/TysonLabs/emberkeep/internal/world"
)

// MaxSize is the largest brush: a cube this many blocks on each side.
const MaxSize = 8

// MaxChip is the largest radius of a chip, in blocks.
const MaxChip = 4

// Edit is the result of a change to the world.
type Edit struct {
	Changed     int      // how many blocks changed
	Chunks      [][3]int // the chunks whose look changed, as chunk coordinates, in a fixed order
	GlowChanged bool     // a glowing block was added or removed
}

// Box is a region of space in blocks, from Min up to Max on each axis.
type Box struct{ Min, Max [3]float64 }

// floorTo returns the largest multiple of size that is not above v.
func floorTo(v, size int) int {
	r := v % size
	if r < 0 {
		r += size
	}
	return v - r
}

// Group returns the lowest corner of the group of blocks a cell belongs to.
// Groups are cubes of size blocks on each side, lined up on a grid from the
// world's origin, so two edits side by side never overlap or leave a gap.
// A size outside 1 to MaxSize counts as 1.
func Group(cell [3]int, size int) [3]int {
	size = usable(size)
	return [3]int{floorTo(cell[0], size), floorTo(cell[1], size), floorTo(cell[2], size)}
}

func usable(size int) int {
	if size < 1 || size > MaxSize {
		return 1
	}
	return size
}

// May says whether the block at (x, y, z) may be changed: whether it is on
// the player's own land, and not part of a road. A nil May allows all.
type May func(x, y, z int) bool

func (m May) allows(x, y, z int) bool { return m == nil || m(x, y, z) }

// Break turns every block in a cell's group to air. Water is left alone.
func Break(w *world.World, cell [3]int, size int) Edit { return BreakIf(w, cell, size, nil) }

// BreakIf is Break for the blocks that may be changed. The others are left.
func BreakIf(w *world.World, cell [3]int, size int, may May) Edit {
	size = usable(size)
	return PlanBreak(w, Group(cell, size), size, may).Do(w, world.Air)
}

// Placeable reports whether a block type can be placed by a player.
func Placeable(b world.BlockID) bool {
	return b.Known() && b != world.Air && !b.Liquid()
}

// Place fills the empty cells of a cell's group with a block. Empty means air
// or water; blocks already there are kept. It changes nothing when the block
// type cannot be placed, or when a cell it would fill overlaps one of the
// keepOut boxes, such as a player's body.
func Place(w *world.World, cell [3]int, size int, b world.BlockID, keepOut ...Box) Edit {
	return PlaceIf(w, cell, size, b, nil, keepOut...)
}

// PlaceIf is Place for the cells that may be changed. The others are left
// empty, so a group placed across a border is cut at the border.
func PlaceIf(w *world.World, cell [3]int, size int, b world.BlockID, may May, keepOut ...Box) Edit {
	size = usable(size)
	return PlanPlace(w, Group(cell, size), size, b, may, keepOut...).Do(w, b)
}

// overlaps reports whether a box shares any space with a cell. Touching
// faces do not count.
func overlaps(k Box, x, y, z int) bool {
	c := [3]float64{float64(x), float64(y), float64(z)}
	for a := range c {
		if !(k.Min[a] < c[a]+1 && k.Max[a] > c[a]) {
			return false
		}
	}
	return true
}

// ChunksOf lists the chunks to draw again when the blocks of the cells
// changed, as an Edit's Chunks does: the server sends them when water
// moves (#388). Water moving does not change where the light of glowing
// blocks goes (light passes water as it passes air), so it does not widen
// the list as an edit near one does.
func ChunksOf(cells [][3]int) [][3]int { return result(nil, cells, false).Chunks }

// ChangedIn lists the chunks to draw again when the server itself changed
// the blocks of the cells in w (the Keep's secret doors and levers, #444),
// as an edit's Chunks does: with every chunk whose light may have changed,
// glow says whether a glowing block came or went.
func ChangedIn(w *world.World, cells [][3]int, glow bool) [][3]int {
	return result(w, cells, glow).Chunks
}

// result lists the chunks to draw again for a set of changed cells: each
// cell's own chunk, and the chunk next door for a cell on a chunk border,
// because that neighbour's faces against the cell may now show or hide.
// When a glow changed it also includes every chunk its light can reach.
// So does a change near a glowing block: light goes round walls and not
// through them (#400), so a block put in its way, or taken out, changes
// the light in every chunk it could reach. A nil world skips that.
func result(w *world.World, changed [][3]int, glowChanged bool) Edit {
	if len(changed) == 0 {
		return Edit{}
	}
	seen := map[[3]int]bool{}
	lit := map[[3]int]bool{} // chunks with a glowing block, by chunk
	nearLight := func(c [3]int) bool {
		if w == nil {
			return false
		}
		for cy := max(0, c[1]-world.GlowReach) / world.ChunkSize; cy <= min(world.WorldSizeY-1, c[1]+world.GlowReach)/world.ChunkSize; cy++ {
			for cz := max(0, c[2]-world.GlowReach) / world.ChunkSize; cz <= min(world.WorldSizeZ-1, c[2]+world.GlowReach)/world.ChunkSize; cz++ {
				for cx := max(0, c[0]-world.GlowReach) / world.ChunkSize; cx <= min(world.WorldSizeX-1, c[0]+world.GlowReach)/world.ChunkSize; cx++ {
					k := [3]int{cx, cy, cz}
					has, ok := lit[k]
					if !ok {
						ch := w.Chunk(cx, cy, cz)
						has = ch != nil && ch.Glowing() > 0
						lit[k] = has
					}
					if has {
						return true
					}
				}
			}
		}
		return false
	}
	for _, c := range changed {
		home := [3]int{c[0] / world.ChunkSize, c[1] / world.ChunkSize, c[2] / world.ChunkSize}
		seen[home] = true
		for a := range c {
			for _, d := range [2]int{-1, 1} {
				n := c
				n[a] += d
				if world.InWorld(n[0], n[1], n[2]) {
					seen[[3]int{n[0] / world.ChunkSize, n[1] / world.ChunkSize, n[2] / world.ChunkSize}] = true
				}
			}
		}
		if glowChanged || nearLight(c) {
			lo := [3]int{max(0, c[0]-world.GlowReach), max(0, c[1]-world.GlowReach), max(0, c[2]-world.GlowReach)}
			hi := [3]int{min(world.WorldSizeX-1, c[0]+world.GlowReach), min(world.WorldSizeY-1, c[1]+world.GlowReach), min(world.WorldSizeZ-1, c[2]+world.GlowReach)}
			for cy := lo[1] / world.ChunkSize; cy <= hi[1]/world.ChunkSize; cy++ {
				for cz := lo[2] / world.ChunkSize; cz <= hi[2]/world.ChunkSize; cz++ {
					for cx := lo[0] / world.ChunkSize; cx <= hi[0]/world.ChunkSize; cx++ {
						seen[[3]int{cx, cy, cz}] = true
					}
				}
			}
		}
	}
	chunks := make([][3]int, 0, len(seen))
	for c := range seen {
		chunks = append(chunks, c)
	}
	sort.Slice(chunks, func(i, j int) bool {
		a, b := chunks[i], chunks[j]
		if a[1] != b[1] {
			return a[1] < b[1]
		}
		if a[2] != b[2] {
			return a[2] < b[2]
		}
		return a[0] < b[0]
	})
	return Edit{Changed: len(changed), Chunks: chunks, GlowChanged: glowChanged}
}

// Palette is the blocks a player can place, in the Build Library's order
// (proto.BarSlot Index). A new player's bar holds the first 8; the lights
// after them (#400) are put on the bar from the Library.
var Palette = []world.BlockID{
	world.Planks, world.Brick, world.Stone, world.Dirt, world.Grass, world.Sand, world.Log, world.Leaves,
	world.Torch, world.Lantern, world.LitWindow,
}

// DefaultSize is the brush a player starts with: 2 blocks, which is 1 m.
const DefaultSize = 2

// Turn moves a hotbar slot by a number of places and wraps round at the ends.
func Turn(slot, by int) int {
	n := len(Palette)
	return ((slot+by)%n + n) % n
}

// ChipStep is the distance between the places Chip looks at along its line,
// in blocks: half a small cube.
const ChipStep = 1.0 / (2 * world.Parts)

// Chip knocks a ball-shaped piece out of whatever a line first meets. It
// follows the line from a point, in a direction, for at most reach blocks,
// and stops at the first small cube that is still there; a whole block is
// all small cubes. Every small cube whose middle is within radius of that
// place is taken, from any block the ball reaches. A block left with nothing
// becomes air. Water is passed through and is never taken.
//
// A line that starts inside something solid, that meets nothing, or that is
// not a real direction, changes nothing.
func Chip(w *world.World, from, dir [3]float64, reach, radius float64) Edit {
	return ChipIf(w, from, dir, reach, radius, nil)
}

// ChipIf is Chip for the blocks that may be changed. The ball takes nothing
// from the others.
func ChipIf(w *world.World, from, dir [3]float64, reach, radius float64, may May) Edit {
	length := math.Sqrt(dir[0]*dir[0] + dir[1]*dir[1] + dir[2]*dir[2])
	if !(length > 0) || math.IsInf(length, 0) || !(reach > 0) || !(radius > 0) || math.IsInf(reach, 0) || radius > MaxChip {
		return Edit{}
	}
	there := func(p [3]float64) bool {
		x, y, z := int(math.Floor(p[0])), int(math.Floor(p[1])), int(math.Floor(p[2]))
		if !w.At(x, y, z).Opaque() {
			return false
		}
		part := w.PartAt(x, y, z)
		if part == nil {
			return true
		}
		return part.Has(int((p[0]-float64(x))*world.Parts), int((p[1]-float64(y))*world.Parts), int((p[2]-float64(z))*world.Parts))
	}
	for i := range from {
		if math.IsNaN(from[i]) || math.IsInf(from[i], 0) {
			return Edit{}
		}
	}
	if there(from) {
		return Edit{}
	}
	var hit [3]float64
	found := false
	for d := ChipStep; d <= reach && !found; d += ChipStep {
		for i := range hit {
			hit[i] = from[i] + dir[i]/length*d
		}
		found = there(hit)
	}
	if !found {
		return Edit{}
	}

	var changed [][3]int
	glowChanged := false
	lo, hi := [3]int{}, [3]int{}
	for i := range hit {
		lo[i], hi[i] = int(math.Floor(hit[i]-radius)), int(math.Floor(hit[i]+radius))
	}
	for y := lo[1]; y <= hi[1]; y++ {
		for z := lo[2]; z <= hi[2]; z++ {
			for x := lo[0]; x <= hi[0]; x++ {
				if !may.allows(x, y, z) {
					continue
				}
				thereGlowed := w.At(x, y, z).Glows()
				took := w.Carve(x, y, z, func(sx, sy, sz int) bool {
					dx := float64(x) + (float64(sx)+0.5)/world.Parts - hit[0]
					dy := float64(y) + (float64(sy)+0.5)/world.Parts - hit[1]
					dz := float64(z) + (float64(sz)+0.5)/world.Parts - hit[2]
					return dx*dx+dy*dy+dz*dz <= radius*radius
				})
				if took > 0 {
					changed = append(changed, [3]int{x, y, z})
					glowChanged = glowChanged || w.At(x, y, z).Glows() != thereGlowed
				}
			}
		}
	}
	e := result(w, changed, glowChanged)
	e.Changed = len(changed)
	return e
}
