package world

// Water (#388). Water is the still water the land is made with: a source,
// which never moves. Water that runs out of a source is flowing water
// (Flow1 to Flow7, by depth) or, where it falls, Falling. internal/flow
// moves it.

// FullDepth is the depth of a block full of water, in eighths of a block:
// a source, and falling water.
const FullDepth = 8

// Liquid reports whether the block is water: still or flowing. Water is
// what a body swims in, what a build may fill, and what a break leaves.
func (b BlockID) Liquid() bool { return b == Water || (b >= Flow1 && b <= Falling) }

// Flowing reports whether the block is flowing water: water that is not
// a source.
func (b BlockID) Flowing() bool { return b >= Flow1 && b <= Falling }

// Depth is how deep the water of the block is, in eighths of a block:
// FullDepth for a source and for falling water, 1 to 7 for flowing water,
// and 0 for a block that is not water.
func (b BlockID) Depth() int {
	switch {
	case b == Water || b == Falling:
		return FullDepth
	case b >= Flow1 && b <= Flow7:
		return int(b-Flow1) + 1
	}
	return 0
}

// FlowOf gives the flowing water of a depth: Flow1 to Flow7 for 1 to 7,
// Falling for FullDepth, and Air for 0 or less. It is never a source.
func FlowOf(depth int) BlockID {
	switch {
	case depth <= 0:
		return Air
	case depth >= FullDepth:
		return Falling
	}
	return Flow1 + BlockID(depth-1)
}

// WaterHeight is how high the water in the block at (x, y, z) reaches, as
// a share of the block from its bottom: 1 for still and falling water and
// for any water with water over it, depth/8 for other flowing water, and 0
// where there is no water. The mesher draws the surface there, and a body
// is in the water below it.
func (w *World) WaterHeight(x, y, z int) float64 {
	b := w.At(x, y, z)
	if d := b.Depth(); d < FullDepth && d > 0 && !w.At(x, y+1, z).Liquid() {
		return float64(d) / FullDepth
	}
	if b.Liquid() {
		return 1
	}
	return 0
}
