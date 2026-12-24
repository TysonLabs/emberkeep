// Package gpumesh puts meshes on the graphics card and takes them off. It
// is the one place in the programs that does (#229).
//
// The ownership rule:
//
//   - A mesh is built from Go slices. Upload copies them to the graphics
//     card and then clears the mesh's pointers to them: from then on the
//     card holds the only copy, and the mesh is only the card's names for
//     it (its vertex array and its buffers). Meshes are therefore drawn
//     without an index array: rl.DrawMesh uses one only while the mesh
//     points to it.
//   - Free gives back only what the card holds: the vertex array, the
//     buffers and the list of buffer names that raylib made in Upload. It
//     never passes a vertex, colour or index array to C's free(). Go
//     memory passed to free() aborts the program on Linux (glibc says
//     "free(): invalid pointer") and is often silent on macOS.
//   - Each upload has one owner, by its list of buffer names. Free of a
//     mesh whose owner is gone does nothing. A mesh copied by value and
//     freed through both copies is freed once, not twice.
//
// rl.UnloadMesh is not used directly for these meshes: it decides what to
// free by the vertex array's number (raylib-go's own list of uploaded
// meshes), and frees every array a mesh still points to when the number
// is not on that list. A test in this package keeps the programs from
// calling it, or rl.UploadMesh, anywhere else.
//
// The window must be open to Upload or Free. Only one goroutine, the one
// that draws, may use the package.
package gpumesh

import (
	rl "github.com/gen2brain/raylib-go/raylib"
)

// owners holds the buffer-name list of each mesh on the card.
var owners = map[*uint32]bool{}

// uploads, frees and bytes count what Upload and Free did (Count).
var uploads, frees, bytes int

// Count gives how many meshes were put on the card and taken off it so
// far, and the bytes of vertices sent: for the measuring flight.
func Count() (up, freed, sent int) { return uploads, frees, bytes }

// size is what a mesh's vertices take on the card.
func size(m *rl.Mesh) int {
	each := 0
	if m.Vertices != nil {
		each += 12
	}
	if m.Texcoords != nil {
		each += 8
	}
	if m.Texcoords2 != nil {
		each += 8
	}
	if m.Normals != nil {
		each += 12
	}
	if m.Colors != nil {
		each += 4
	}
	return each * int(m.VertexCount)
}

// release takes a mesh's vertex array and buffers off the card, and frees
// its list of buffer names. Tests replace it, as they have no window.
var release = func(vao uint32, vbo *uint32) {
	// Only the names: raylib-go and raylib then free nothing else.
	rl.UnloadMesh(&rl.Mesh{VaoID: vao, VboID: vbo})
}

// upload puts a mesh on the card. Tests replace it.
var upload = func(m *rl.Mesh) { rl.UploadMesh(m, false) }

// Upload puts m on the graphics card. Its arrays point into Go slices,
// which must stay unchanged during the call; afterwards m no longer
// points to them. m may not use an index array (see the rule above). A
// mesh with no vertices is left empty: there is nothing to draw or to
// free.
func Upload(m *rl.Mesh) {
	if m.Indices != nil {
		panic("gpumesh: a mesh with an index array would draw wrongly once uploaded")
	}
	if m.VertexCount == 0 {
		*m = rl.Mesh{}
		return
	}
	uploads, bytes = uploads+1, bytes+size(m)
	upload(m)
	m.Vertices, m.Texcoords, m.Texcoords2, m.Normals, m.Tangents = nil, nil, nil, nil, nil
	m.Colors, m.Indices, m.BoneIndices, m.BoneWeights = nil, nil, nil, nil
	m.AnimVertices, m.AnimNormals = nil, nil
	if m.VboID != nil {
		owners[m.VboID] = true
	}
}

// Free takes m off the graphics card and clears it, so that it is empty
// and safe to Free again. A copy of a mesh that was already freed, or a
// mesh that was never uploaded, frees nothing.
func Free(m *rl.Mesh) {
	if m.VboID != nil && owners[m.VboID] {
		delete(owners, m.VboID)
		frees++
		release(m.VaoID, m.VboID)
	}
	*m = rl.Mesh{}
}

// Live is how many meshes are on the card.
func Live() int { return len(owners) }

// Plane makes a flat square of width by length blocks, centred on the
// origin and facing up, and puts it on the card: the triangles of
// rl.GenMeshPlane(width, length, 1, 1), whose arrays raylib allocates.
// They are listed in full, not by index: rl.DrawMesh draws by index only
// while the mesh still points to its index array.
func Plane(width, length float32) rl.Mesh {
	w, l := width/2, length/2
	// The corners, and GenMeshPlane's two triangles of them.
	corners := [4][3]float32{{-w, 0, -l}, {w, 0, -l}, {-w, 0, l}, {w, 0, l}}
	uvs := [4][2]float32{{0, 0}, {1, 0}, {0, 1}, {1, 1}}
	order := [6]int{2, 1, 0, 2, 3, 1}
	var pos, nrm, uv []float32
	for _, c := range order {
		pos = append(pos, corners[c][:]...)
		nrm = append(nrm, 0, 1, 0)
		uv = append(uv, uvs[c][:]...)
	}
	m := rl.Mesh{VertexCount: 6, TriangleCount: 2, Vertices: &pos[0], Normals: &nrm[0], Texcoords: &uv[0]}
	Upload(&m)
	return m
}
