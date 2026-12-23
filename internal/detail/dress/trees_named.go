package dress

import (
	"strings"

	"github.com/TysonLabs/emberkeep/internal/detail"
	"github.com/TysonLabs/emberkeep/internal/keep"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// treesNamed is the Place of one of the Keep's five named trees. It draws
// the bark and the leaves of the trees recipe, of one kind for the whole
// tree, joins the loose blocks of its roots into roots, and adds what
// belongs to that tree: the old oak has the mice's town hall at its foot,
// their windows up its trunk, a swing and lanterns; the orchard has
// apples, and a ladder with a basket beside it; the lime is hung with ivy.
type treesNamed struct {
	tree       keep.Tree
	ox, oy, oz int // where the tree's middle is in the world: the corner of four columns, at its foot
	kind       int
	fruit      bool
	extras     map[[3]int][]treesExtra // by the block, from the middle, that places them
}

// treesExtra is one thing that belongs to one tree. It is placed with the
// block it is kept under, and may stand far from it: the Keep is no
// player's land, so nothing can be built where it hangs, and
// TestWhatHangsFromANamedTreeHangsFree holds that nothing is there.
type treesExtra struct {
	piece string
	side  int    // the side of the block it is put against, or -1: at is then where its anchor goes
	at    [3]int // y up and shift along the side, or the anchor's voxel from the block's
	flip  bool
}

func init() { detail.RegisterPlace("trees_named", treesPlaces) }

func treesPlaces(site detail.Site) []detail.Place {
	if site.Plan == nil || site.Plan.Yard == nil {
		return nil
	}
	var out []detail.Place
	for _, t := range site.Plan.Yard.Trees {
		p := &treesNamed{tree: t, ox: site.X + t.At[0], oy: site.Y, oz: site.Z + t.At[1], extras: map[[3]int][]treesExtra{}}
		switch {
		case t.Name == "the old oak":
			p.furnishOak()
		case strings.Contains(t.Name, "lime"):
			p.kind = treesLime
			// Ivy from the foot's shoulder up the trunk's west side.
			p.put([3]int{-2, 4, 0}, treesExtra{piece: "ivy_climb", side: 1})
			p.put([3]int{-1, 5, 1}, treesExtra{piece: "keepext_ivy_spray", side: 4, at: [3]int{8, 0, 0}})
		case strings.Contains(t.Name, "orchard"):
			p.fruit = true
			if strings.HasSuffix(t.Name, "first tree") {
				// The ladder stands against the foot and goes on up the trunk
				// from its shoulder; the picking of the day is beside it.
				p.put([3]int{-1, 0, 2}, treesExtra{piece: "trees_ladder", side: 4})
				p.put([3]int{-1, 4, 1}, treesExtra{piece: "trees_ladder", side: 4})
				p.put([3]int{1, 0, 2}, treesExtra{piece: "trees_basket", side: -1, at: [3]int{8, 0, 24}})
			}
		}
		out = append(out, p)
	}
	return out
}

func (p *treesNamed) put(block [3]int, e treesExtra) { p.extras[block] = append(p.extras[block], e) }

// Where the oak's crown is over its swing and its lanterns, in blocks
// above the foot. TestWhatHangsFromANamedTreeHangsFree finds it if the
// plan's oak changes.
const treesSwingLimb = 16

// treesLanterns are the oak's lanterns: the column, the height of the
// lowest leaves over it, and how many blocks of rope each hangs on.
var treesLanterns = [6]struct{ x, z, leaf, rope int }{
	{8, 0, 15, 6}, {7, 7, 16, 8}, {-3, 7, 20, 11}, {-10, 2, 20, 10}, {-5, -9, 16, 7}, {5, -7, 16, 5},
}

func (p *treesNamed) furnishOak() {
	// The mice's town hall: a keeper's door in the foot's south side.
	p.put([3]int{-1, 0, 2}, treesExtra{piece: "trees_oak_door", side: 4, at: [3]int{0, 8, 0}})
	// Their windows, climbing the trunk by the south, the east, the north
	// and the west.
	for _, w := range []struct {
		at   [3]int
		side int
	}{{[3]int{-1, 5, 1}, 4}, {[3]int{1, 7, 0}, 0}, {[3]int{0, 9, -2}, 5}, {[3]int{-2, 10, -1}, 1}, {[3]int{0, 11, 1}, 4}, {[3]int{0, 7, 1}, 4}, {[3]int{1, 11, -1}, 0}} {
		p.put(w.at, treesExtra{piece: "trees_mouse_window", side: w.side, at: [3]int{4, 0, 0}})
	}
	p.put([3]int{2, 2, 0}, treesExtra{piece: "trees_heart", side: 0, at: [3]int{2, 0, 0}})
	// The swing, on the south-east side: two ropes a block apart from the
	// crown to the seat. Its seat and the ropes' lowest lengths are placed by
	// the foot, so they are drawn with the ground they are over.
	const seat = 14 // voxels over the ground: a keeper's knee
	foot := [3]int{2, 0, 1}
	from := func(x, y, z int) [3]int { // a voxel from the tree's middle, from the foot block
		return [3]int{x - foot[0]*detail.Voxels, y - foot[1]*detail.Voxels, z - foot[2]*detail.Voxels}
	}
	const x, z = 5 * detail.Voxels, 6*detail.Voxels + 8
	p.put(foot, treesExtra{piece: "trees_swing", side: -1, at: from(x, seat, z)})
	for _, rope := range [2]int{x - 8, x + 8} {
		p.put(foot, treesExtra{piece: "trees_rope", side: -1, at: from(rope, seat+2+63, z)})
		p.put(foot, treesExtra{piece: "trees_rope", side: -1, at: from(rope, seat+2+127, z)})
		limb := [3]int{4, treesSwingLimb, 6}
		if rope > x {
			limb[0] = 5
		}
		top := rope - limb[0]*detail.Voxels
		p.put(limb, treesExtra{piece: "trees_rope", side: -1, at: [3]int{top, -1, 8}})
		p.put(limb, treesExtra{piece: "trees_rope", side: -1, at: [3]int{top, -65, 8}})
	}
	for _, l := range treesLanterns {
		at := [3]int{l.x, l.leaf, l.z}
		for k := 0; k < l.rope; {
			piece, long := "trees_rope", 4
			if l.rope-k < 4 {
				piece, long = "trees_rope_short", 1
			}
			p.put(at, treesExtra{piece: piece, side: -1, at: [3]int{8, -1 - k*detail.Voxels, 8}})
			k += long
		}
		p.put(at, treesExtra{piece: "trees_lantern", side: -1, at: [3]int{8, -2 - l.rope*detail.Voxels, 8}})
	}
}

func (p *treesNamed) Name() string { return "trees_named" }

// Bounds is the tree's own: its roots and its crown.
func (p *treesNamed) Bounds() (lo, hi [3]int) {
	reach := p.tree.Crown*2 + 2 // keep.Tree.spans
	return [3]int{p.ox - reach, p.oy, p.oz - reach}, [3]int{p.ox + reach, p.oy + p.tree.Height + 1, p.oz + reach}
}

// rootAt gives how far out on a diagonal a column's root is, 1 for the
// first past the foot, or 0 for no root: keep.Tree.spans.
func (p *treesNamed) rootAt(x, z int) int {
	dx, dz := iabs(2*x+1), iabs(2*z+1)
	if dx != dz || dx < 5 || dx > 9 {
		return 0
	}
	return (dx - 3) / 2
}

// Claims takes the tree's own logs and leaves: its foot, its trunk and its
// roots as the plan lays them, and above half the trunk's height, where
// nothing else of the yard is, every log and leaf in the box. What stands
// on the ground round it is the yard's.
func (p *treesNamed) Claims(c *detail.Context) bool {
	if c.Block != world.Log && c.Block != world.Leaves {
		return false
	}
	x, y, z := c.X-p.ox, c.Y-p.oy, c.Z-p.oz
	trunk := p.tree.Height * 6 / 10
	if y >= trunk/2 {
		return true
	}
	if c.Block == world.Leaves {
		return false
	}
	dx, dz := 2*x+1, 2*z+1
	d := dx*dx + dz*dz
	return d <= 16 || d <= 36 && y < 4 || y == 0 && p.rootAt(x, z) > 0
}

func (p *treesNamed) Dress(c *detail.Context, out *detail.Block) {
	if c.Block == world.Leaves {
		treesLeaves(c, out, p.kind)
		if hang := c.Hash(treesSaltFruit); p.fruit && open(c, 3) && hang%6 == 0 {
			out.Place("trees_apples", 6+int(hang>>8%3)*2, -2, 6+int(hang>>12%3)*2, 0, hang>>16&1 == 0)
		} else {
			treesSprays(c, out, p.kind)
		}
	} else {
		if c.Y == p.oy && p.rootAt(c.X-p.ox, c.Z-p.oz) > 0 {
			treesRootBlock(c, out, p.kind)
		} else {
			treesLog(c, out, p.kind, 1, true)
		}
		treesBoughs(c, out)
		p.roots(c, out)
	}
	for _, e := range p.extras[[3]int{c.X - p.ox, c.Y - p.oy, c.Z - p.oz}] {
		if e.side >= 0 {
			treesOn(out, e.side, e.piece, e.at[0], e.at[1], e.at[2], e.flip)
		} else {
			out.Place(e.piece, e.at[0], e.at[1], e.at[2], 0, e.flip)
		}
	}
}

// roots joins the blocks of the tree's roots, which touch only at their
// corners, and puts small roots between them round the foot.
func (p *treesNamed) roots(c *detail.Context, out *detail.Block) {
	x, y, z := c.X-p.ox, c.Y-p.oy, c.Z-p.oz
	if y != 0 {
		return
	}
	if r := p.rootAt(x, z); r > 0 {
		p.root(c, out, x > 0, z > 0, r == 3)
		return
	}
	at := [3]int{x, y, z}
	for i, side := range walls {
		h := c.Hash(treesSaltRoot + uint32(i)<<16)
		if !open(c, side) || h%2 != 0 || p.holds(at, side) {
			continue
		}
		piece := "trees_root_a"
		if h>>1&1 == 0 {
			piece = "trees_root_b"
		}
		treesOn(out, side, piece, 0, 0, 0, h>>2&1 == 0)
	}
}

// treesRootBlock draws a whole block of a great root: worn round on every
// edge, its bark in long level bands, and moss along its back.
func treesRootBlock(c *detail.Context, out *detail.Block, kind int) {
	k := &treesOf[kind]
	out.Grid.Fill(k.barkEast)
	const last = detail.Cubes - 1
	for y := 0; y < detail.Cubes; y++ {
		for z := 0; z < detail.Cubes; z++ {
			for x := 0; x < detail.Cubes; x++ {
				n := 0
				for i, at := range [6]bool{x == last, x == 0, y == last, false, z == last, z == 0} {
					if at && open(c, i) {
						n++
					}
				}
				switch {
				case n > 1:
					out.Grid.Set(x, y, z, detail.Empty)
				case y == last && detail.Hash(fdiv(c.X*detail.Cubes+x, 3), 0, fdiv(c.Z*detail.Cubes+z, 3), treesSaltMoss)%5 != 0:
					out.Grid.Set(x, y, z, treesMoss)
				case y == 4 || y == 5:
					out.Grid.Set(x, y, z, k.lightEast)
				}
			}
		}
	}
}

// root joins one block of a diagonal root to the next one out, over the
// corner where the two touch. The last one, at the tip, runs out into the
// ground instead.
func (p *treesNamed) root(c *detail.Context, out *detail.Block, east, south, tip bool) {
	if tip {
		x, z := 1, 5
		if east {
			x = 0
		}
		if south {
			z = 4
		}
		for i, side := range [2]int{x, z} {
			if open(c, side) {
				treesOn(out, side, [2]string{"trees_root_a", "trees_root_b"}[i], 0, 0, 0, east)
			}
		}
		return
	}
	v, turn := [2]int{}, 0
	if east {
		v[0] = detail.Voxels
	}
	if south {
		v[1] = detail.Voxels
	}
	if east != south {
		// Turned about the middle of its anchor voxel, the piece moves one
		// voxel over the corner.
		turn = 1
		v[0]--
	}
	out.Place("trees_root_bridge", v[0], 0, v[1], turn, false)
}

// holds reports whether something of the tree's own, a door or a ladder,
// is against a side of the foot at a block or at the one beside it: no
// root grows through it.
func (p *treesNamed) holds(at [3]int, side int) bool {
	for d := -1; d <= 1; d++ {
		b := at
		b[along(side)] += d
		for _, e := range p.extras[b] {
			if e.side == side || e.piece == "trees_basket" {
				return true
			}
		}
	}
	return false
}
