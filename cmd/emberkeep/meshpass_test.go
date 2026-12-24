package main

import (
	"slices"
	"testing"

	"github.com/TysonLabs/emberkeep/cmd/internal/carving"
	"github.com/TysonLabs/emberkeep/internal/detail"
	"github.com/TysonLabs/emberkeep/internal/mesh"
)

// passMesh is a mesh of n vertices, each with numbers of its own from tag
// on, with texture repeats or without.
func passMesh(tag float32, n int, repeats bool) mesh.Mesh {
	var m mesh.Mesh
	for i := range n {
		v := tag + float32(i)
		m.Positions = append(m.Positions, v, v, v)
		m.UVs = append(m.UVs, v, v)
		m.Colors = append(m.Colors, uint8(v), 0, 0, 255)
		if repeats {
			m.Repeats = append(m.Repeats, v, v)
		}
	}
	return m
}

// TestAChunksSolidFacesAreOneMeshInTheOrderTheyAreDrawn: every part is
// whole in the chunk's one mesh, in the run named for it, and a part
// without repeats has 0 for them beside one that has some.
func TestAChunksSolidFacesAreOneMeshInTheOrderTheyAreDrawn(t *testing.T) {
	m := &mesh.ChunkMesh{Opaque: passMesh(10, 6, true), Split: true}
	m.Dressed[1], m.Near[1], m.Near[4] = passMesh(30, 12, false), passMesh(60, 6, true), passMesh(90, 6, false)
	all, opaque, dressed, near := solidMesh(m)
	if all.VertexCount() != 30 || len(all.UVs) != 60 || len(all.Colors) != 120 || len(all.Repeats) != 60 {
		t.Fatalf("%d vertices, %d UVs, %d colours, %d repeats", all.VertexCount(), len(all.UVs), len(all.Colors), len(all.Repeats))
	}
	at := int32(0)
	for _, c := range []struct {
		name string
		part *mesh.Mesh
		run  meshRun
	}{{"opaque", &m.Opaque, opaque}, {"dressed 1", &m.Dressed[1], dressed[1]}, {"near 1", &m.Near[1], near[1]}, {"near 4", &m.Near[4], near[4]}} {
		n := int32(c.part.VertexCount())
		if c.run != (meshRun{at, n}) {
			t.Fatalf("%s is run %v, want from %d, %d long", c.name, c.run, at, n)
		}
		repeats := c.part.Repeats
		if repeats == nil {
			repeats = make([]float32, 2*n)
		}
		if !slices.Equal(all.Positions[3*at:3*(at+n)], c.part.Positions) || !slices.Equal(all.UVs[2*at:2*(at+n)], c.part.UVs) ||
			!slices.Equal(all.Colors[4*at:4*(at+n)], c.part.Colors) || !slices.Equal(all.Repeats[2*at:2*(at+n)], repeats) {
			t.Errorf("%s is not whole in its run", c.name)
		}
		at += n
	}
	if dressed[0].VertexCount != 0 || near[7].VertexCount != 0 {
		t.Error("a part with no faces has a run")
	}
	if all, _, _, _ := solidMesh(&mesh.ChunkMesh{Split: true}); all.VertexCount() != 0 {
		t.Error("an empty chunk has a mesh")
	}
}

// TestAChunkWithNoCellInDetailIsOneCall: splitting a chunk's faces for
// detail costs a call only where a cell is in detail (#459): drawing
// every part by itself cost 3 to 4 ms a frame.
func TestAChunkWithNoCellInDetailIsOneCall(t *testing.T) {
	f := newDetailFixture(t, detail.High)
	f.floor(0, 31, 40, 0, 31) // four cells of planks
	chunk := [3]int{0, 1, 0}
	f.mesh(chunk)
	d := &f.s.chunks[f.s.where[chunk]]
	runs, hidden := d.plainRuns(nil, f.v)
	if len(runs) != 1 || runs[0] != (meshRun{0, d.solid.VertexCount}) || hidden != 0 {
		t.Fatalf("a plain chunk of %d vertices is drawn as %v, %d faces hidden, want one run of all of it", d.solid.VertexCount, runs, hidden)
	}
	// One cell in detail in the middle: the faces before it, and those
	// after it.
	f.settle([3]float64{8, 44, 8})
	for k := range d.cells {
		if c := d.cells[k]; c != nil && k != 1 {
			f.v.forget1(c)
		}
	}
	f.v.now = nil
	runs, hidden = d.plainRuns(runs, f.v)
	drawn := int32(0)
	for _, r := range runs {
		drawn += r.VertexCount
	}
	if len(f.v.now) != 1 || f.v.now[0] != d.cells[1] || hidden != d.partFaces[1] {
		t.Fatalf("%d cells in detail, %d faces hidden", len(f.v.now), hidden)
	}
	if len(runs) != 2 || drawn+int32(6*hidden) != d.solid.VertexCount || runs[0].first+runs[0].VertexCount != d.dressed[1].first {
		t.Errorf("drawn as %v round the cell's %v", runs, d.dressed[1])
	}
}

// TestSolidFacesHaveNoAlpha: the land's solid faces are drawn without
// blending (startSolid), so no texel of the atlas may be see-through.
// Water's is in its vertices, and it is not drawn so.
func TestSolidFacesHaveNoAlpha(t *testing.T) {
	img, _ := carving.Atlas()
	for i := 3; i < len(img.Pix); i += 4 {
		if img.Pix[i] != 255 {
			p := i / 4
			t.Fatalf("the texel at %d,%d of the atlas has an alpha of %d", p%img.Rect.Dx(), p/img.Rect.Dx(), img.Pix[i])
		}
	}
}
