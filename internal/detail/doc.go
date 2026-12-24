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
//	BuildChunk   all of it, for cells of one chunk: the
//	             background job, which can be called off  (build.go)
//	Build        the same for one whole cell, for tests    (build.go)
//
// Every cell is closed by itself (shell.go): it is drawn in detail or as
// plain blocks whatever the cells round it are. After an edit the cells
// of CellsNear are forgotten (cell.go).
//
// Recipes live in internal/detail/dress, one file each, and register
// themselves. This package must not import a graphics library, nor
// internal/mesh: the client hands Build a Light (mesh.Lighter).
package detail
