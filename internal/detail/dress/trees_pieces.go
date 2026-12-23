package dress

import (
	"github.com/TysonLabs/emberkeep/internal/detail"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// The pieces of a wild tree: roots, boughs, the mouse's door and windows,
// toadstools, brackets and ivy on the trunk, and sprays of leaves that
// break a crown's outline.

// The chances of the pieces: one in so many.
const (
	treesDoorOneIn   = 9    // trees that are a mouse's home
	treesWindowOneIn = 5    // logs of such a tree, up its trunk
	treesStoolOneIn  = 5    // roots with toadstools beside them
	treesTrunkOneIn  = 11   // logs of a trunk with brackets, and as many with ivy
	treesSprayOneIn  = 9    // sides of leaves with a spray
	treesTuftOneIn   = 20   // tops of leaves with a tuft
	treesHangOneIn   = 24   // undersides of leaves with a sprig hanging
	treesNestOneIn   = 1200 // tops of leaves with a nest
)

// treesOn puts a piece whose anchor is the middle of its back against a
// side of the block: y voxels up, shift voxels off the side's middle and
// away voxels from the side. Shift and away must be even: the piece at half fineness then stays on the 6 cm
// grid, whichever way it is turned.
func treesOn(out *detail.Block, side int, piece string, y, shift, away int, mirror bool) {
	s := &detail.Sides[side]
	f := turns[side]
	var v [3]int
	v[along(side)] = detail.Voxels/2 + shift
	if !f.with {
		v[along(side)]--
	}
	v[1] = y
	v[s.Axis] = -1 - away
	if s.Normal[s.Axis] > 0 {
		v[s.Axis] = detail.Voxels + away
	}
	out.Place(piece, v[0], v[1], v[2], f.turn, mirror)
}

// treesFree reports whether a log stands by itself, as a tree's trunk
// does: each of the eight blocks level with it hides nothing, or is the
// land. A post in a wall or beside a doorway is not free, and grows
// nothing at its foot.
func treesFree(c *detail.Context) bool {
	for dz := -1; dz <= 1; dz++ {
		for dx := -1; dx <= 1; dx++ {
			if dx == 0 && dz == 0 || c.Open(dx, 0, dz) {
				continue
			}
			switch c.At(dx, 0, dz) {
			case world.Grass, world.Dirt, world.Sand, world.Stone:
			default:
				return false
			}
		}
	}
	return true
}

// treesDoor gives the side a tree's mouse door is on, or -1 for a tree
// with none. It is a matter of the column alone, so the windows up the
// trunk know it.
func treesDoor(x, z int) int {
	if detail.Hash(x, 0, z, treesSaltDoor)%treesDoorOneIn != 0 {
		return -1
	}
	return walls[detail.Hash(x, 0, z, treesSaltDoorWay)%4]
}

// treesWild places the pieces of a wild tree's log.
func treesWild(c *detail.Context, out *detail.Block) {
	if c.At(0, 1, 0) == world.Log && treesFree(c) {
		if treesSoil(c.At(0, -1, 0)) {
			treesFoot(c, out)
			return
		}
		treesTrunk(c, out)
	}
	treesBoughs(c, out)
}

// treesFoot places what grips the ground round a trunk's lowest log.
func treesFoot(c *detail.Context, out *detail.Block) {
	door := treesDoor(c.X, c.Z)
	for i, side := range walls {
		if !open(c, side) {
			continue
		}
		n := &detail.Sides[side].Normal
		h := c.Hash(treesSaltRoot + uint32(i)<<16)
		if c.Open(n[0], -1, n[2]) {
			// The land falls away here: the root hangs over the edge.
			treesOn(out, side, "trees_root_drop", 0, 0, 0, h&1 == 0)
			continue
		}
		if side == door {
			treesOn(out, side, "trees_mouse_door", 0, 0, 0, false)
			continue
		}
		treesOn(out, side, "trees_flare", 0, 0, 0, false)
		piece := "trees_root_a"
		if h>>1&1 == 0 {
			piece = "trees_root_b"
		}
		treesOn(out, side, piece, 0, 0, 0, h&1 == 0)
		if h>>3%treesStoolOneIn == 0 {
			treesOn(out, side, "trees_toadstools", 0, 0, 6, h&1 == 1)
		}
	}
}

// treesTrunk places what grows on a trunk above its foot.
func treesTrunk(c *detail.Context, out *detail.Block) {
	if door := treesDoor(c.X, c.Z); door >= 0 && open(c, door) && c.Hash(treesSaltWindow)%treesWindowOneIn == 0 {
		treesOn(out, door, "trees_mouse_window", 4, 0, 0, false)
		return
	}
	h := c.Hash(treesSaltTrunk)
	side := walls[h>>8&3]
	if !open(c, side) {
		return
	}
	n := &detail.Sides[side].Normal
	switch h % treesTrunkOneIn {
	case 0:
		treesOn(out, side, "trees_shelf", 4, 0, 0, h>>10&1 == 0)
	case 1:
		if c.Open(n[0], 1, n[2]) {
			treesOn(out, side, "keepext_ivy_spray", 8, 0, 0, h>>10&1 == 0)
		}
	}
}

// treesBoughs places a bough on each side of a log that has leaves over
// the block beside it: it reaches out and up into them.
func treesBoughs(c *detail.Context, out *detail.Block) {
	for i, side := range walls {
		n := &detail.Sides[side].Normal
		if open(c, side) && c.At(n[0], 1, n[2]) == world.Leaves && c.Hash(treesSaltBough+uint32(i)<<16)%4 != 0 {
			treesOn(out, side, "trees_bough", 0, 0, 0, false)
		}
	}
}

// treesSprays places the leaves that stand out of a crown.
func treesSprays(c *detail.Context, out *detail.Block, kind int) {
	name := treesPieceKind[kind]
	// Leaves on anything but leaves, wood or air are a hedge, a bush or a
	// bed of herbs: they are kept trimmed.
	trimmed := !open(c, 3) && c.At(0, -1, 0) != world.Leaves && c.At(0, -1, 0) != world.Log
	for i, side := range walls {
		h := c.Hash(treesSaltSpray + uint32(i)<<16)
		if trimmed || !open(c, side) || h%treesSprayOneIn != 0 {
			continue
		}
		piece := "trees_sprig_"
		if h>>16%6 == 0 {
			piece = [2]string{"trees_spray_a_", "trees_spray_b_"}[h>>18&1]
		}
		// Mirrored, the widest spray reaches one voxel further to one hand:
		// it is not shifted that way, and so stays before its own block.
		shift, mirror := int(h>>12%3)*2-2, h>>20&1 == 0
		if mirror && turns[side].with {
			shift = min(shift, 0)
		} else if mirror {
			shift = max(shift, 0)
		}
		treesOn(out, side, piece+name, 6+int(h>>8%3)*2, shift, 0, mirror)
	}
	if h := c.Hash(treesSaltTuft); open(c, 2) {
		switch {
		case !trimmed && c.Hash(treesSaltNest)%treesNestOneIn == 0:
			out.Place("fall_nest", 8, detail.Voxels, 8, 0, false)
		case h%treesTuftOneIn == 0:
			out.Place("trees_tuft_"+name, 6+int(h>>8%2)*2, detail.Voxels, 6+int(h>>12%3)*2, 0, h>>16&1 == 0)
		}
	}
	if h := c.Hash(treesSaltHang); open(c, 3) && h%treesHangOneIn == 0 {
		out.Place("trees_hang_"+name, 6+int(h>>8%3)*2, -2, 6+int(h>>12%3)*2, 0, h>>16&1 == 0)
	}
}
