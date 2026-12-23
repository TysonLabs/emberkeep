package detail

import (
	"github.com/TysonLabs/emberkeep/internal/fitting"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// FittingPlacement gives the placement that draws a fitting a player put
// in the block home (#459, docs/fine-building.md). s is its kind.
func FittingPlacement(s *fitting.Spec, home [3]int, f world.Fitting) Placement {
	p := Placement{Piece: s.Piece, Turn: f.Turn, Mirror: f.Mirror}
	for a := range home {
		p.At[a] = int32(home[a]*Voxels + int(f.At[a]))
	}
	return p
}
