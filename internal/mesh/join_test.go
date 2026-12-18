package mesh

import (
	"fmt"
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/atlas"
	"github.com/TysonLabs/emberkeep/internal/world"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
)

// unjoined turns joining off for one test: every block face is its own.
func unjoined(t *testing.T) {
	t.Helper()
	joinFaces = false
	t.Cleanup(func() { joinFaces = true })
}

// blockCells breaks a mesh's faces into the block faces they cover, as the
// block shader draws them: for each block face, its place and normal, the
// atlas pixel the shader samples at four points in it (after taking off
// one tile per block counted in Repeats), and its colour at its four
// corners and alpha. Two meshes that give the same cells draw the same
// picture. A joined face whose colours are not all one fails the test.
func blockCells(t *testing.T, m *Mesh) map[string]int {
	t.Helper()
	u0, v0, u1, v1 := atlas.UV(0)
	span := [2]float32{u1 - u0, v0 - v1} // what the shader takes off per block
	out := map[string]int{}
	for i := 0; i < m.VertexCount(); i += vertsPerFace {
		// The vertices at corners (0,0), (1,0), (1,1) and (0,1).
		p0, p1, p2 := vertex(m, i), vertex(m, i+1), vertex(m, i+2)
		e1, e2 := sub(p1, p0), sub(p2, p1)
		wide, high := int(math.Round(length(e1))), int(math.Round(length(e2)))
		at := func(k int, a int) float32 { return m.UVs[(i+k)*2+a] }
		rep := func(k int, a int) float32 { return m.Repeats[(i+k)*2+a] }
		colour := func(k int) [4]uint8 { return [4]uint8(m.Colors[(i+k)*4 : (i+k)*4+4]) }
		corner := [4]int{0, 1, 2, 5}
		var colours [4][4]uint8
		for k, c := range corner {
			colours[k] = colour(c)
		}
		if wide > 1 || high > 1 {
			for k := 0; k < vertsPerFace; k++ {
				if colour(k) != colour(0) {
					t.Fatalf("a joined face of %d by %d blocks at %v has colours %v and %v", wide, high, p0, colour(0), colour(k))
				}
			}
		}
		for a := 0; a < wide; a++ {
			for b := 0; b < high; b++ {
				var middle vec
				for k := 0; k < 3; k++ {
					middle[k] = p0[k] + e1[k]*(float32(a)+0.5)/float32(wide) + e2[k]*(float32(b)+0.5)/float32(high)
				}
				key := fmt.Sprintf("%.2f %.2f %.2f n%v,%v,%v c%v",
					middle[0], middle[1], middle[2], m.Normals[i*3], m.Normals[i*3+1], m.Normals[i*3+2], colours)
				for _, f := range [4][2]float32{{0.1, 0.1}, {0.9, 0.2}, {0.3, 0.8}, {0.7, 0.6}} {
					fa, fb := (float32(a)+f[0])/float32(wide), (float32(b)+f[1])/float32(high)
					for ax := 0; ax < 2; ax++ {
						tc := at(0, ax) + (at(1, ax)-at(0, ax))*fa + (at(2, ax)-at(1, ax))*fb
						r := rep(0, ax) + (rep(1, ax)-rep(0, ax))*fa + (rep(2, ax)-rep(1, ax))*fb
						// The atlas pixel it lands on, as the shader samples it
						// up close.
						key += fmt.Sprintf(" %d", int(math.Floor(float64((tc-span[ax]*float32(math.Floor(float64(r))))*atlas.Size))))
					}
				}
				out[key]++
			}
		}
	}
	return out
}

// sameCells fails the test unless joined and each draw the same block faces.
func sameCells(t *testing.T, name string, joined, each *Mesh) {
	t.Helper()
	checkShape(t, joined)
	a, b := blockCells(t, joined), blockCells(t, each)
	if len(a) != len(b) {
		t.Fatalf("%s: joined faces cover %d block faces, each on its own %d", name, len(a), len(b))
	}
	for k, n := range b {
		if a[k] != n {
			t.Fatalf("%s: block face %s: joined %d, each on its own %d", name, k, a[k], n)
		}
	}
}

// buildBoth meshes a chunk with faces joined and with each face on its own.
func buildBoth(build Builder, w *world.World, c [3]int) (joined, each *ChunkMesh) {
	joined = build(w, c[0], c[1], c[2])
	joinFaces = false
	defer func() { joinFaces = true }()
	return joined, build(w, c[0], c[1], c[2])
}

// TestJoinedFacesLookTheSame: joining faces covers the same block faces,
// with the same piece of texture where the shader samples it and the same
// colour at every corner, as drawing each on its own, in both looks: on
// hills with shadows and nooks, water, a parted block, chunk borders and a
// stretch of the real starting land.
func TestJoinedFacesLookTheSame(t *testing.T) {
	w := ground(t, world.Grass, 10)
	hills(w)
	for x := 150; x < 170; x++ { // a pond, across a chunk border
		for z := 70; z < 90; z++ {
			w.Set(x, 10, z, world.Water)
			w.Set(x, 9, z, world.Sand)
		}
	}
	w.Carve(130, 10, 105, func(_, sy, _ int) bool { return sy >= world.Parts/2 })
	land := worldgen.New(1, 1)
	start := land.Generate()
	x, z := land.Placed()[0][0], land.Placed()[0][1]
	for name, build := range map[string]Builder{"blocky": Build, "lit": BuildLit} {
		for _, c := range [][3]int{{3, 0, 3}, {4, 0, 3}, {4, 0, 2}, {5, 0, 2}} {
			joined, each := buildBoth(build, w, c)
			sameCells(t, fmt.Sprintf("%s chunk %v opaque", name, c), &joined.Opaque, &each.Opaque)
			sameCells(t, fmt.Sprintf("%s chunk %v water", name, c), &joined.Water, &each.Water)
		}
		cx, cz := int(x)/cs, int(z)/cs
		for cy := 0; cy < world.WorldChunksY; cy++ {
			for _, d := range [][2]int{{0, 0}, {3, 1}, {-2, 4}} {
				c := [3]int{cx + d[0], cy, cz + d[1]}
				joined, each := buildBoth(build, start, c)
				sameCells(t, fmt.Sprintf("%s start chunk %v opaque", name, c), &joined.Opaque, &each.Opaque)
				sameCells(t, fmt.Sprintf("%s start chunk %v water", name, c), &joined.Water, &each.Water)
			}
		}
	}
}

// TestJoiningCutsFacesOnFlatGround: a flat field and a pond one block
// deep in one chunk are one face on top and one below in the blocky look, and the starting land has far
// fewer faces in both looks.
func TestJoiningCutsFacesOnFlatGround(t *testing.T) {
	w := ground(t, world.Grass, 10)
	if got := faces(&Build(w, 3, 0, 3).Opaque); got != 2 {
		t.Errorf("a flat chunk of grass has %d faces, want 2", got)
	}
	pond := ground(t, world.Water, 10)
	if got := faces(&Build(pond, 3, 0, 3).Water); got != 2 {
		t.Errorf("a flat chunk of water has %d faces, want 2", got)
	}
	land := worldgen.New(1, 1)
	start := land.Generate()
	x, z := land.Placed()[0][0], land.Placed()[0][1]
	for name, build := range map[string]Builder{"blocky": Build, "lit": BuildLit} {
		var joined, each int
		for cy := 0; cy < world.WorldChunksY; cy++ {
			for dx := -2; dx <= 2; dx++ {
				for dz := -2; dz <= 2; dz++ {
					a, b := buildBoth(build, start, [3]int{int(x)/cs + dx, cy, int(z)/cs + dz})
					joined += faces(&a.Opaque) + faces(&a.Water)
					each += faces(&b.Opaque) + faces(&b.Water)
				}
			}
		}
		t.Logf("%s: %d faces joined, %d each on its own", name, joined, each)
		if joined >= each {
			t.Errorf("%s: joining left %d faces of %d", name, joined, each)
		}
	}
}

// TestDifferentLookStopsAJoin: faces join only where their tile, alpha and
// colour at every corner are the same; a face whose corners differ is
// never joined, even to a face just like it.
func TestDifferentLookStopsAJoin(t *testing.T) {
	plain := func(tile world.Tile, c uint8) blockFace {
		col := [3]uint8{c, c, c}
		return blockFace{shown: true, tile: tile, alpha: 255, colour: [2][2][3]uint8{{col, col}, {col, col}}}
	}
	shaded := plain(world.TileStone, 200)
	shaded.colour[1][1] = [3]uint8{150, 150, 150} // a nook at one corner
	cases := []struct {
		name string
		row  []blockFace
		want int
	}{
		{"all alike", []blockFace{plain(world.TileStone, 200), plain(world.TileStone, 200), plain(world.TileStone, 200)}, 1},
		{"another tile", []blockFace{plain(world.TileStone, 200), plain(world.TileDirt, 200), plain(world.TileStone, 200)}, 3},
		{"another light", []blockFace{plain(world.TileStone, 200), plain(world.TileStone, 201), plain(world.TileStone, 200)}, 3},
		{"a shaded corner", []blockFace{plain(world.TileStone, 200), shaded, plain(world.TileStone, 200)}, 3},
		{"two shaded faces alike", []blockFace{shaded, shaded}, 2},
		{"another alpha", []blockFace{plain(world.TileStone, 200), {shown: true, tile: world.TileStone, alpha: waterAlpha, colour: plain(world.TileStone, 200).colour}}, 2},
	}
	top := &sides[2]
	for _, tc := range cases {
		var plane [cs][cs]blockFace
		copy(plane[0][:], tc.row)
		var m Mesh
		m.join(&plane, top, 0, axisOf(top.normal), axisOf(top.right), axisOf(top.up))
		if got := faces(&m); got != tc.want {
			t.Errorf("%s: %d faces, want %d", tc.name, got, tc.want)
		}
	}
}

// BenchmarkStartingLand meshes every chunk of the land for one player
// (seed 1) and reports the faces it makes, joined and each on its own,
// and the time to mesh it all, in both looks:
//
//	go test -run - -bench StartingLand -benchtime 1x ./internal/mesh/
func BenchmarkStartingLand(b *testing.B) {
	w := worldgen.New(1, 1).Generate()
	var chunks [][3]int
	for cx := 0; cx < world.WorldChunksX; cx++ {
		for cy := 0; cy < world.WorldChunksY; cy++ {
			for cz := 0; cz < world.WorldChunksZ; cz++ {
				if w.Chunk(cx, cy, cz) != nil {
					chunks = append(chunks, [3]int{cx, cy, cz})
				}
			}
		}
	}
	for _, look := range []struct {
		name  string
		build Builder
	}{{"blocky", Build}, {"lit", BuildLit}} {
		for _, join := range []bool{false, true} {
			name := look.name + "/each"
			if join {
				name = look.name + "/joined"
			}
			b.Run(name, func(b *testing.B) {
				joinFaces = join
				defer func() { joinFaces = true }()
				var n int
				for range b.N {
					n = 0
					for _, c := range chunks {
						m := look.build(w, c[0], c[1], c[2])
						n += faces(&m.Opaque) + faces(&m.Water)
					}
				}
				b.ReportMetric(float64(n), "faces")
			})
		}
	}
}
