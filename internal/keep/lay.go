package keep

import "github.com/TysonLabs/emberkeep/internal/world"

// The parts of the Hearthyard that the Home Hex is built of too
// (internal/homehex, #549), so both have one look and one rule for where a
// keeper walks in. Each lays its blocks as spans, from its own middle and
// ground, y -1 being the ground's top block; a later span wins.

// Lay lays an arch as it is in the Hearthyard.
func (a Arch) Lay(out func(x, z, y0, y1 int, b world.BlockID)) { a.spans(out) }

// Lay lays the quest board.
func (b Board) Lay(out func(x, z, y0, y1 int, b world.BlockID)) { b.spans(out) }

// Lay lays a prop.
func (pr Prop) Lay(out func(x, z, y0, y1 int, b world.BlockID)) { pr.spans(out) }

// Lay lays a tree.
func (t Tree) Lay(out func(x, z, y0, y1 int, b world.BlockID)) { t.spans(out) }

// Lay lays a hanging.
func (h Hanging) Lay(out func(x, z, y0, y1 int, b world.BlockID)) { h.spans(out) }

// Way gives an arch's passage.
func (a Arch) Way() ArchWay {
	x0, z0 := place(a.At, a.Facing, -a.Width/2, 0)
	x1, z1 := place(a.At, a.Facing, a.Width/2-1, -a.Depth)
	return ArchWay{
		Name: a.Name, Dungeon: a.Dungeon, Sealed: a.Sealed,
		X0: min(x0, x1), Z0: min(z0, z1), X1: max(x0, x1) + 1, Z1: max(z0, z1) + 1,
		Y0: a.Base, Y1: a.Base + a.Height,
	}
}
