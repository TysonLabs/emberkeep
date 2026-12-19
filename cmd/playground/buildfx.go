package main

import (
	"math"

	"github.com/TysonLabs/emberkeep/cmd/internal/buildfx"
	"github.com/TysonLabs/emberkeep/cmd/internal/carving"
	"github.com/TysonLabs/emberkeep/cmd/internal/impact"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// Build Mode's feedback (#280): -vfx build-break and -vfx build-place show
// a break's bits and a place's pop with the swing, drawn by the game's own
// code (cmd/internal/buildfx). The edit is a 2x2x2 cube of the -material's
// block in front of the character, as the game's default brush; it happens
// as the swing starts, as in the game. See "Reviewing effects" in
// docs/playground.md.

// buildShown is which Build Mode edit an effect shows.
type buildShown int

const (
	buildNone buildShown = iota
	buildBreak
	buildPlace
)

// editCells are the cells of the edit, in the carved ground's world: the
// two layers on the ground 3 and 4 blocks in front of the character, one
// block to each side of its middle line.
func editCells() [][3]int {
	var out [][3]int
	for dy := range 2 {
		for dz := -1; dz <= 0; dz++ {
			for dx := 3; dx <= 4; dx++ {
				out = append(out, [3]int{carvedOrigin[0] + dx, carvedOrigin[1] + 1 + dy, carvedOrigin[2] + dz})
			}
		}
	}
	return out
}

// edits shows what a Build Mode edit throws up as the swing starts: a
// break's bits, on the stage, from the cube. A place shows on the carved
// ground (placedPop).
func (p preview) edits(mo *moment) {
	if p.build != buildBreak {
		return
	}
	h, ok := buildfx.BreakHit(editCells(), p.block, impact.HitSeed(int64(p.seed), int64(impact.MoveBuildBreak)))
	if !ok {
		return
	}
	// From the carved ground's world onto the stage.
	at := func(v [3]float64) [3]float64 {
		return [3]float64{v[0] + float64(toStage[0]), v[1] + float64(toStage[1]), v[2] + float64(toStage[2])}
	}
	h.At, h.From = at(h.At), at(h.From)
	shape := *h.Shape
	shape.Squares = nil
	for _, q := range h.Shape.Squares {
		shape.Squares = append(shape.Squares, [3]float32{q[0] + toStage[0], q[1] + toStage[1], q[2] + toStage[2]})
	}
	h.Shape = &shape
	mo.thrown.Emit(h)
}

// placedPop places the cube of a block on a world of its own (not the
// one the ground is meshed from) and gives its pop as the game draws it,
// starting at 0; whole, with no pop, for Reduced motion.
func placedPop(w *world.World, block world.BlockID, whole bool) *buildfx.Pops {
	cells := editCells()
	for _, c := range cells {
		w.Set(c[0], c[1], c[2], block)
	}
	pops := new(buildfx.Pops)
	start := 0.0
	if whole {
		start = math.Inf(-1) // over long ago: drawn at its whole size
	}
	pops.Add(w, cells, start, buildfx.Light(carving.LitLight(w)))
	return pops
}
