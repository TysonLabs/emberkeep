// Package detail derives the fine detail the client draws over the world's
// blocks (#459, docs/detail.md): small cubes of 6 cm, several materials in
// one block, and pieces modelled in 3 cm voxels. Nothing here is saved or
// sent: the same blocks and the same Keep plan give the same detail on
// every machine.
//
// The path of one cell of the world (CellSize blocks a side):
//
//	Set.For      which Recipe dresses a block, if any      (registry.go)
//	Dress        every dressed block's Grid and Placements (cell.go)
//	meshShell    the Grids' faces as Quads                 (shell.go)
//	meshPieces   the placed Pieces' faces as Quads         (piecequads.go)
//	Build        all of it, for one cell at one Level      (build.go)
//
// Recipes live in internal/detail/dress, one file each, and register
// themselves. This package must not import a graphics library, nor
// internal/mesh: the client hands Build a Light (mesh.Lighter).
package detail
