// Package build changes the blocks of the world the way a player does: it
// breaks and places groups of blocks, and reports which chunks must be drawn
// again. It does not depend on a graphics library.
package build

import (
	"bytes"
	"cmp"
	"math"
	"slices"

	"github.com/TysonLabs/emberkeep/internal/world"
)

// MaxSize is the largest brush: a cube this many blocks on each side.
const MaxSize = 8

// MaxChip is the largest radius of a chip, in blocks.
const MaxChip = 4

// Edit is the result of a change to the world.
type Edit struct {
	Changed int      // how many blocks changed
	Chunks  [][3]int // the chunks whose look changed, as chunk coordinates, in a fixed order
	// Later is the chunks of Chunks that may be drawn again a few frames
	// late: only their light may have changed, or what shows through a
	// small cube at their side. The others (Now) must be drawn again at
	// once, or a hole shows. So one click near a lamp is not eight chunks
	// in one frame (docs/fine-building.md, "One click").
	Later       [][3]int
	GlowChanged bool // a glowing block was added or removed
}

// Now gives the chunks to draw again at once: Chunks without Later.
func (e Edit) Now() [][3]int {
	if len(e.Later) == 0 {
		return e.Chunks
	}
	later := make(map[[3]int]bool, len(e.Later))
	for _, c := range e.Later {
		later[c] = true
	}
	var now [][3]int
	for _, c := range e.Chunks {
		if !later[c] {
			now = append(now, c)
		}
	}
	return now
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
func ChunksOf(cells [][3]int) [][3]int {
	t := tally{}
	for _, c := range cells {
		t.cells = append(t.cells, touched{at: c, covers: true})
	}
	return t.edit().Chunks
}

// ChangedIn lists the chunks to draw again when the server itself changed
// the blocks of the cells in w (the Keep's secret doors and levers, #444),
// as an edit's Chunks does: with every chunk whose light may have changed,
// glow says whether a glowing block came or went.
func ChangedIn(w *world.World, cells [][3]int, glow bool) [][3]int {
	t := tally{w: w}
	for _, c := range cells {
		t.cells = append(t.cells, touched{at: c, covers: true, light: glow})
	}
	return t.edit().Chunks
}

// PutCell makes the block at (x, y, z) what a proto.Cell says it is, the
// bytes of world.AppendCell. It is no Edit when the block is so already, or
// the bytes are not a block.
func PutCell(w *world.World, at [3]int, data []byte) Edit {
	if !world.InWorld(at[0], at[1], at[2]) || bytes.Equal(w.AppendCell(nil, at[0], at[1], at[2]), data) {
		return Edit{}
	}
	t, was := tally{w: w}, stand(w, at)
	if w.LoadCell(at[0], at[1], at[2], data) != nil {
		return Edit{}
	}
	t.add(at, was)
	return t.edit()
}

// stance is what a block does to the chunks round it: whether it hides
// what is behind it and stops light, and how far its own light reaches.
type stance struct {
	covers bool
	light  int
}

func stand(w *world.World, c [3]int) stance {
	return stance{covers: w.Covers(c[0], c[1], c[2]), light: w.LightAt(c[0], c[1], c[2])}
}

// touched is a block an edit changed, and what of its stance changed.
type touched struct {
	at            [3]int
	covers, light bool
}

// tally collects the blocks an edit changes. Take a block's stance before
// the change (stand) and add it after.
type tally struct {
	w     *world.World
	cells []touched
}

func (t *tally) add(c [3]int, was stance) {
	now := stand(t.w, c)
	t.cells = append(t.cells, touched{at: c, covers: was.covers != now.covers, light: was.light != now.light})
}

// edit lists the chunks to draw again for the blocks changed: each block's
// own chunk, and the chunk next door for a block on a chunk border, because
// that neighbour's faces against the block may now show or hide. When the
// light a block gives changed it also includes every chunk that light can
// reach. So does a change of what a block near a glowing one hides: light
// goes round walls and not through them (#400), so a block put in its way,
// or taken out, changes the light in every chunk it could reach. A block
// that hides as much as before, and gives the same light, changes no light:
// most edits of small cubes. A nil world has no light.
func (t *tally) edit() Edit {
	if len(t.cells) == 0 {
		return Edit{}
	}
	e := Edit{Changed: len(t.cells)}
	soon := map[[3]int]bool{} // every chunk; true for those to draw at once
	mark := func(c [3]int, now bool) { soon[c] = soon[c] || now }
	lit := map[[3]int]bool{} // chunks with a glowing block, by chunk
	const n = world.ChunkSize
	// reached calls do for each chunk within GlowReach of a block, until
	// do gives true, and says whether it did.
	reached := func(c [3]int, do func(chunk [3]int) bool) bool {
		const r = world.GlowReach
		for cy := max(0, c[1]-r) / n; cy <= min(world.WorldSizeY-1, c[1]+r)/n; cy++ {
			for cz := max(0, c[2]-r) / n; cz <= min(world.WorldSizeZ-1, c[2]+r)/n; cz++ {
				for cx := max(0, c[0]-r) / n; cx <= min(world.WorldSizeX-1, c[0]+r)/n; cx++ {
					if do([3]int{cx, cy, cz}) {
						return true
					}
				}
			}
		}
		return false
	}
	glows := func(k [3]int) bool {
		has, ok := lit[k]
		if !ok {
			has = t.w.Glowing(k[0], k[1], k[2]) > 0
			lit[k] = has
		}
		return has
	}
	for _, q := range t.cells {
		c := q.at
		e.GlowChanged = e.GlowChanged || q.light
		mark([3]int{c[0] / n, c[1] / n, c[2] / n}, true)
		for a := range c {
			for _, d := range [2]int{-1, 1} {
				b := c
				b[a] += d
				if world.InWorld(b[0], b[1], b[2]) {
					mark([3]int{b[0] / n, b[1] / n, b[2] / n}, q.covers)
				}
			}
		}
		if q.light || q.covers && t.w != nil && reached(c, glows) {
			reached(c, func(k [3]int) bool { mark(k, false); return false })
		}
	}
	for c, now := range soon {
		e.Chunks = append(e.Chunks, c)
		if !now {
			e.Later = append(e.Later, c)
		}
	}
	sortChunks(e.Chunks)
	sortChunks(e.Later)
	return e
}

// sortChunks puts chunks in the order of an Edit: up, then z, then x.
func sortChunks(chunks [][3]int) {
	slices.SortFunc(chunks, func(a, b [3]int) int {
		return cmp.Or(cmp.Compare(a[1], b[1]), cmp.Compare(a[2], b[2]), cmp.Compare(a[0], b[0]))
	})
}

// Palette is the blocks a player can place. A block's place in it is its
// number on a build bar (proto.BarSlot Index), which is saved: add blocks at
// the end, with a save form that no release has (docs/architecture.md, "Saved
// worlds carry forward"), and never move one or take one out. A new player's bar holds the
// first 8; the first Everyday are the plain blocks and the lights (#400), and
// the rest are those of the Keep and the zones (#637). The Build Library puts
// them under its tabs (cmd/emberkeep/libtabs.go).
//
// Not in it: water; the Keep's lever, gold key and gold lock, which only the
// server moves; ember ore; and the plants and other small shapes, which are to
// be small things and not blocks.
var Palette = []world.BlockID{
	world.Planks, world.Brick, world.Stone, world.Dirt, world.Grass, world.Sand, world.Log, world.Leaves,
	world.Torch, world.Lantern, world.LitWindow,

	// The Keep's.
	world.KeepStone, world.KeepStonePale, world.KeepStoneDark, world.MossStone, world.CrackedStone, world.Ivy,
	world.CragRock, world.CragRockDark, world.Flagstone, world.Slate, world.RoofTile, world.Plaster, world.Timber,
	world.Crate, world.Barrel, world.Chest, world.Bookshelf, world.Iron, world.IronBars, world.IronBarsZ,
	world.Banner, world.BannerBlue, world.StainedGlass, world.Embers,
	// The Mossy Meadowlands'.
	world.Clover, world.GlassAqua, world.GlassLavender, world.GlassGold,
	// The Goblin Crags'.
	world.CragEarth, world.Terracotta, world.TerracottaPale, world.TerracottaDark, world.CragScree,
	world.QuarrySlate, world.QuarrySlateDark, world.CrystalVein, world.CyanCrystal, world.ScrapMetal,
	world.ScrapPlate, world.TentHide, world.TentHideDark, world.GoblinEmbers,
	// The Bubbling Bog's.
	world.Peat, world.PeatMoss, world.SwampSlate, world.BogPool, world.CypressLog, world.CypressLeaves,
	world.BogPlanks, world.BogLantern, world.GlowCapTeal, world.GlowCapLime, world.GlowStem,
	// The Whispering Amberwood's.
	world.AmberLitter, world.AmberMoss, world.AmberEarth, world.AmberBark, world.AmberLeavesGold,
	world.AmberLeavesHoney, world.AmberLeavesRusset, world.ShrineStone, world.ShrineRune, world.BridgeStone,
	world.LanternCap, world.LanternGill,
	// The Dragon's Mountain Keep's.
	world.Basalt, world.BasaltPale, world.AshEarth, world.MountainBrick, world.MountainBrickWorn,
	world.CourtPaving, world.DragonScale, world.DragonHorn, world.DragonEye, world.EmberVent, world.EmberCrack,
	world.FireBowl, world.SummitDoor,
}

// Everyday is how many blocks at the start of Palette are everyday ones: the
// plain blocks and the lights.
const Everyday = 11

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

	t := tally{w: w}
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
				was := stand(w, [3]int{x, y, z})
				took := w.Carve(x, y, z, func(sx, sy, sz int) bool {
					dx := float64(x) + (float64(sx)+0.5)/world.Parts - hit[0]
					dy := float64(y) + (float64(sy)+0.5)/world.Parts - hit[1]
					dz := float64(z) + (float64(sz)+0.5)/world.Parts - hit[2]
					return dx*dx+dy*dy+dz*dz <= radius*radius
				})
				if took > 0 {
					t.add([3]int{x, y, z}, was)
				}
			}
		}
	}
	return t.edit()
}
