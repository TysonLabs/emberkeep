package carve

import (
	"math"
	"slices"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// Hit is one move that carves: where it is done and which way.
type Hit struct {
	Move string // Swing, Slam, SproutlingLand, CinderhoundSkid or BramblebackRoll
	// Origin is the feet of the one who moves, or for a Sproutling the
	// middle of its circle. Its height is the floor's top: the blocks
	// carved are the row under it.
	Origin [3]float64
	// Facing is the way the move goes, as a yaw: 0 is +X, and it grows
	// towards +Z (see combat.Turn).
	Facing float64
	// Travel is how far the move travels from Origin along Facing, in
	// blocks: where a Path zone ends.
	Travel float64
	// BlowLength and BlowWidth are the blow's own rectangle, from Origin
	// along Facing, for a move with ClipToBlow.
	BlowLength, BlowWidth float64
	// Step and Steps, for a move that grows (Move.GrowSteps): with Steps
	// 2 or more, the hit carves only the Step-th (from 1) of Steps equal
	// parts of each path, counted from the path's start. 0 carves it all.
	Step, Steps int
}

// want is what a hit asks of one block's top: the columns it asks one layer
// of, and those it asks two of.
type want struct{ one, two uint64 }

// footprint gives, for each block column (x, z) the hit reaches, what it
// asks of it. A column is in a zone when its middle is.
func (r *Rules) footprint(h Hit) map[[2]int]want {
	m, ok := r.Moves[h.Move]
	if !ok || !finite(h.Origin[0], h.Origin[1], h.Origin[2], h.Facing, h.Travel, h.BlowLength, h.BlowWidth) {
		return nil
	}
	sin, cos := math.Sincos(h.Facing)
	local := func(x, z float64) (forward, right float64) {
		dx, dz := x-h.Origin[0], z-h.Origin[2]
		return dx*cos + dz*sin, -dx*sin + dz*cos
	}
	travel := max(0, min(h.Travel, maxReach))
	if h.Steps >= 2 && (h.Step < 1 || h.Step > h.Steps) {
		return nil
	}
	out := map[[2]int]want{}
	for _, zone := range m.Zones {
		// The zone's bounds, in the move's own directions.
		var fLo, fHi, rLo, rHi float64
		switch zone.Shape {
		case Ellipse:
			fLo, fHi = zone.Ahead-zone.Along, zone.Ahead+zone.Along
			rLo, rHi = zone.Right-zone.Across, zone.Right+zone.Across
		case Path:
			fLo, fHi = max(0, travel-zone.Last), travel
			if h.Steps >= 2 {
				// The part of this step: a furrow grows from its start.
				start, long := fLo, fHi-fLo
				fLo, fHi = start+long*float64(h.Step-1)/float64(h.Steps), start+long*float64(h.Step)/float64(h.Steps)
			}
			rLo, rHi = -zone.Width/2, zone.Width/2
		}
		// The world box round the four corners.
		lo := [2]float64{math.Inf(1), math.Inf(1)}
		hi := [2]float64{math.Inf(-1), math.Inf(-1)}
		for _, f := range [2]float64{fLo, fHi} {
			for _, rt := range [2]float64{rLo, rHi} {
				dx, dz := combat.Turn(h.Facing, f, rt)
				x, z := h.Origin[0]+dx, h.Origin[2]+dz
				lo = [2]float64{min(lo[0], x), min(lo[1], z)}
				hi = [2]float64{max(hi[0], x), max(hi[1], z)}
			}
		}
		const n = world.Parts
		for pz := int(math.Floor(lo[1] * n)); float64(pz) < hi[1]*n; pz++ {
			for px := int(math.Floor(lo[0] * n)); float64(px) < hi[0]*n; px++ {
				f, rt := local((float64(px)+0.5)/n, (float64(pz)+0.5)/n)
				if m.ClipToBlow && (f < 0 || f > h.BlowLength || math.Abs(rt) > h.BlowWidth/2) {
					continue
				}
				in := false
				switch zone.Shape {
				case Ellipse:
					a, b := (f-zone.Ahead)/zone.Along, (rt-zone.Right)/zone.Across
					in = a*a+b*b <= 1
				case Path:
					in = f >= fLo && f <= fHi && math.Abs(rt) <= zone.Width/2
				}
				if !in {
					continue
				}
				bx, bz := floorDiv(px, n), floorDiv(pz, n)
				bit := uint64(1) << ((pz-bz*n)*n + (px - bx*n))
				w := out[[2]int{bx, bz}]
				w.one |= bit
				if zone.Layers >= 2 {
					w.two |= bit
				}
				out[[2]int{bx, bz}] = w
			}
		}
	}
	return out
}

func floorDiv(a, b int) int {
	q := a / b
	if a%b != 0 && (a < 0) != (b < 0) {
		q--
	}
	return q
}

// Cell is one carved block as it is now: the columns gone from its top
// layer and from the layer under it (see world.TopLayers).
type Cell = proto.CarvedCell

// plan works out what a hit does to a world, without changing it: the
// blocks whose top changes and how each is after. A block is carved if it
// is of a material the hit's weight carves, its top is open to the air, and
// protected does not say no. A column is never deeper than MostLayers.
func (r *Rules) plan(w *world.World, h Hit, protected func(x, y, z int) bool) []Cell {
	m, ok := r.Moves[h.Move]
	if !ok {
		return nil
	}
	feet := h.Origin[1]
	if !finite(feet) {
		return nil
	}
	y := int(math.Floor(feet+1e-9)) - 1
	foot := r.footprint(h)
	keys := make([][2]int, 0, len(foot))
	for k := range foot {
		keys = append(keys, k)
	}
	// The same order every time, so every game is told the same.
	slices.SortFunc(keys, func(a, b [2]int) int {
		if a[1] != b[1] {
			return a[1] - b[1]
		}
		return a[0] - b[0]
	})
	var out []Cell
	for _, k := range keys {
		x, z := k[0], k[1]
		if !world.InWorld(x, y, z) || w.At(x, y+1, z) != world.Air || (protected != nil && protected(x, y, z)) {
			continue
		}
		mat, ok := r.Materials[w.At(x, y, z).String()]
		if !ok {
			continue
		}
		most := mat.Light
		if m.Weight == Heavy {
			most = mat.Heavy
		}
		if most == 0 {
			continue
		}
		top, second := w.TopLayers(x, y, z)
		nt, ns := top, second
		want := foot[k]
		for bit := uint64(1); bit != 0; bit <<= 1 {
			take := 0
			switch {
			case want.two&bit != 0:
				take = 2
			case want.one&bit != 0:
				take = 1
			}
			take = min(take, most)
			if take == 0 {
				continue
			}
			depth := 0
			if second&bit != 0 {
				depth = 2
			} else if top&bit != 0 {
				depth = 1
			}
			depth = min(r.MostLayers, depth+take)
			if depth >= 1 {
				nt |= bit
			}
			if depth >= 2 {
				ns |= bit
			}
		}
		if nt != top || ns != second {
			out = append(out, Cell{Block: [3]int{x, y, z}, Top: nt, Second: ns})
		}
	}
	return out
}

// Apply puts a Carved event's cells in a world: each block is as the cell
// says. A cell outside the world, or on what is not a block, changes
// nothing. It gives the blocks that changed.
func Apply(w *world.World, cells []Cell) [][3]int {
	var changed [][3]int
	for _, c := range cells {
		b := c.Block
		if world.InWorld(b[0], b[1], b[2]) && w.SetTopLayers(b[0], b[1], b[2], c.Top, c.Second) {
			changed = append(changed, b)
		}
	}
	return changed
}

// Heal makes the blocks of a Healed event whole. It gives those that
// changed.
func Heal(w *world.World, blocks [][3]int) [][3]int {
	var changed [][3]int
	for _, b := range blocks {
		if world.InWorld(b[0], b[1], b[2]) && w.SetTopLayers(b[0], b[1], b[2], 0, 0) {
			changed = append(changed, b)
		}
	}
	return changed
}

// Chunks gives the chunks to draw again after these blocks changed: each
// block's own, and the chunk beside it where it is on the chunk's edge,
// since a carved top shows the sides of the blocks next to it. In order,
// each once.
func Chunks(blocks [][3]int) [][3]int {
	seen := map[[3]int]bool{}
	var out [][3]int
	add := func(x, y, z int) {
		if !world.InWorld(x, y, z) {
			return
		}
		c := [3]int{x / world.ChunkSize, y / world.ChunkSize, z / world.ChunkSize}
		if !seen[c] {
			seen[c] = true
			out = append(out, c)
		}
	}
	for _, b := range blocks {
		add(b[0], b[1], b[2])
		for _, d := range [...][3]int{{-1, 0, 0}, {1, 0, 0}, {0, 0, -1}, {0, 0, 1}, {0, 1, 0}} {
			add(b[0]+d[0], b[1]+d[1], b[2]+d[2])
		}
	}
	return out
}
