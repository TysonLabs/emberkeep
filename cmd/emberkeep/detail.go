package main

import (
	"github.com/TysonLabs/emberkeep/internal/detail"
	_ "github.com/TysonLabs/emberkeep/internal/detail/dress" // the recipes register themselves
	"github.com/TysonLabs/emberkeep/internal/keep"
	"github.com/TysonLabs/emberkeep/internal/mesh"
	"github.com/TysonLabs/emberkeep/internal/world"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
)

// OWNER: ENGINE. The fine detail of #459 (docs/detail.md) in the client:
// this file and the other cmd/emberkeep/detail*.go. What is here is only
// the wiring that already holds: how the client makes detail's inputs
// from a world. Nothing calls it yet, so the game draws as before.

// detailInputs gives what detail.Build needs for world w on land l: the
// recipes of this world (with the Keep's places, if the land has a Keep),
// the game's pieces, and the light of the lit look. Call it once for a
// world, before detail.Palette.
func detailInputs(w *world.World, l worldgen.Land) (detail.Inputs, error) {
	pieces, err := detail.ShippedPieces()
	if err != nil {
		return detail.Inputs{}, err
	}
	var site *detail.Site
	if _, _, _, _, ok := l.KeepFar(); ok {
		x, y, z := l.KeepOrigin()
		site = &detail.Site{Plan: keep.MustShipped(), X: x, Y: y, Z: z}
	}
	return detail.Inputs{
		Set:    detail.NewSet(site),
		Pieces: pieces,
		Light:  func(cx, cy, cz int) detail.Light { return mesh.NewLighter(w, cx, cy, cz) },
	}, nil
}

// detailDresser gives the chunk mesher's question for a Set: the faces of
// the blocks it dresses go to mesh.ChunkMesh.Dressed (mesh.BuildLitWith).
// A nil Set gives nil: every face stays in Opaque, as with detail off.
// The mesher hands it the world it is meshing, which for the workshop's
// chunk is the copy without its hidden layers (scene.builder).
func detailDresser(s *detail.Set) mesh.Dresser {
	if s == nil {
		return nil
	}
	return s.Dresses
}

var _ = detailInputs
var _ = detailDresser
