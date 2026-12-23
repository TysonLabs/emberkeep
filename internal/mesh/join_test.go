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
// picture.
//
// The colour of a block face inside a joined face is what the graphics
// card draws there: the joined face's corner colours, in a straight line
// between them. A joined face fails the test unless its colours run in
// one straight line over both its triangles (so it does not matter how
// it is cut into them) and are whole steps of 255 at every block's
// corner (so nothing is rounded): then each block face in it is drawn
// exactly as with its own four corner colours. With joinShaded off, a
// joined face whose colours are not all one fails the test.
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
				if !joinShaded && colour(k) != colour(0) {
					t.Fatalf("a joined face of %d by %d blocks at %v has colours %v and %v", wide, high, p0, colour(0), colour(k))
				}
			}
			for k := 0; k < 4; k++ {
				if k == 3 && (colours[1][3] != colours[0][3] || colours[2][3] != colours[0][3] || colours[3][3] != colours[0][3]) {
					t.Fatalf("a joined face of %d by %d blocks at %v has alphas %v", wide, high, p0, colours)
				}
				if int(colours[0][k])+int(colours[2][k]) != int(colours[1][k])+int(colours[3][k]) {
					t.Fatalf("a joined face of %d by %d blocks at %v has colours %v, which do not run in a straight line", wide, high, p0, colours)
				}
			}
		}
		// The colour the joined face has at the corner (x, y) of its
		// blocks.
		colourAt := func(x, y int) (out [4]uint8) {
			for k := 0; k < 4; k++ {
				right, up := (int(colours[1][k])-int(colours[0][k]))*x, (int(colours[2][k])-int(colours[1][k]))*y
				if right%wide != 0 || up%high != 0 {
					t.Fatalf("a joined face of %d by %d blocks at %v has colours %v, which are not whole steps at the corner %d, %d of its blocks", wide, high, p0, colours, x, y)
				}
				out[k] = uint8(int(colours[0][k]) + right/wide + up/high)
			}
			return out
		}
		for a := 0; a < wide; a++ {
			for b := 0; b < high; b++ {
				var middle vec
				for k := 0; k < 3; k++ {
					middle[k] = p0[k] + e1[k]*(float32(a)+0.5)/float32(wide) + e2[k]*(float32(b)+0.5)/float32(high)
				}
				key := fmt.Sprintf("%.2f %.2f %.2f n%v,%v,%v c%v",
					middle[0], middle[1], middle[2], m.Normals[i*3], m.Normals[i*3+1], m.Normals[i*3+2],
					[4][4]uint8{colourAt(a, b), colourAt(a+1, b), colourAt(a+1, b+1), colourAt(a, b+1)})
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
// stretch of the real starting land. It holds for the shaded-edge join
// (the lit look is where faces are shaded) and for the rule before it.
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
	defer func(was bool) { joinShaded = was }(joinShaded)
	shadedFaces := 0
	for _, shaded := range []bool{true, false} {
		joinShaded = shaded
		for name, build := range map[string]Builder{"blocky": Build, "lit": BuildLit} {
			name = fmt.Sprintf("%s, shaded joins %v", name, shaded)
			for _, c := range [][3]int{{3, 0, 3}, {4, 0, 3}, {4, 0, 2}, {5, 0, 2}} {
				joined, each := buildBoth(build, w, c)
				sameCells(t, fmt.Sprintf("%s chunk %v opaque", name, c), &joined.Opaque, &each.Opaque)
				sameCells(t, fmt.Sprintf("%s chunk %v water", name, c), &joined.Water, &each.Water)
				shadedFaces += shadedJoins(&joined.Opaque)
			}
			cx, cz := int(x)/cs, int(z)/cs
			for cy := 0; cy < world.WorldChunksY; cy++ {
				for _, d := range [][2]int{{0, 0}, {3, 1}, {-2, 4}} {
					c := [3]int{cx + d[0], cy, cz + d[1]}
					joined, each := buildBoth(build, start, c)
					sameCells(t, fmt.Sprintf("%s start chunk %v opaque", name, c), &joined.Opaque, &each.Opaque)
					sameCells(t, fmt.Sprintf("%s start chunk %v water", name, c), &joined.Water, &each.Water)
					shadedFaces += shadedJoins(&joined.Opaque)
				}
			}
		}
		if shaded && shadedFaces < 100 {
			t.Errorf("%d joined faces are shaded: the test does not test the shaded-edge join", shadedFaces)
		}
	}
}

// shadedJoins counts the faces of more than one block whose corners are
// not all one colour: the shaded-edge join's.
func shadedJoins(m *Mesh) (n int) {
	for i := 0; i < m.VertexCount(); i += vertsPerFace {
		p0, p1, p2 := vertex(m, i), vertex(m, i+1), vertex(m, i+2)
		if length(sub(p1, p0)) < 1.5 && length(sub(p2, p1)) < 1.5 {
			continue
		}
		for k := 1; k < vertsPerFace; k++ {
			if [4]uint8(m.Colors[(i+k)*4:(i+k)*4+4]) != [4]uint8(m.Colors[i*4:i*4+4]) {
				n++
				break
			}
		}
	}
	return n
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
	defer func(was bool) { joinShaded = was }(joinShaded)
	for name, build := range map[string]Builder{"blocky": Build, "lit": BuildLit} {
		// With the shaded-edge join.
		joinShaded = true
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
		// The same with the rule before the shaded-edge join: faces of
		// one colour alone.
		joinShaded = false
		var even int
		for cy := 0; cy < world.WorldChunksY; cy++ {
			for dx := -2; dx <= 2; dx++ {
				for dz := -2; dz <= 2; dz++ {
					m := build(start, int(x)/cs+dx, cy, int(z)/cs+dz)
					even += faces(&m.Opaque) + faces(&m.Water)
				}
			}
		}
		t.Logf("%s: %d faces with the shaded-edge join, %d with faces of one colour alone joined, %d each on its own", name, joined, even, each)
		if even >= each {
			t.Errorf("%s: joining left %d faces of %d", name, even, each)
		}
		if name == "blocky" && joined != even || name == "lit" && joined >= even {
			t.Errorf("%s: %d faces with the shaded-edge join and %d without: want the same in the blocky look, which has no shading, and fewer in the lit look", name, joined, even)
		}
	}
}

// TestFacesJoinAcrossAShadedEdge: faces whose colour runs on in one
// straight line from each to the next are one face, with the colours of
// its own corners, and it draws what they drew; anything else that
// differs still stops the join.
func TestFacesJoinAcrossAShadedEdge(t *testing.T) {
	defer func(was bool) { joinShaded = was }(joinShaded)
	joinShaded = true
	// A face that is c at its corner (0,0) and changes by right along the
	// row and by up along the column, in all three parts of its colour.
	sloped := func(c, right, up int) blockFace {
		f := blockFace{shown: true, tile: world.TileStone, alpha: 255}
		for r := 0; r < 2; r++ {
			for u := 0; u < 2; u++ {
				v := uint8(c + r*right + u*up)
				f.colour[r][u] = [3]uint8{v, v / 2, 255 - v}
			}
		}
		return f
	}
	twisted := sloped(100, 10, 0)
	twisted.colour[1][1] = [3]uint8{90, 90, 90}
	otherTile := sloped(110, 10, 0)
	otherTile.tile = world.TileDirt
	onePart := sloped(110, 10, 0)
	onePart.colour[1][0][2]++ // the lamps' part alone does not run on
	onePart.colour[1][1][2]++
	cases := []struct {
		name string
		rows [][]blockFace
		want int
	}{
		{"a slope along the row", [][]blockFace{{sloped(100, 10, 0), sloped(110, 10, 0), sloped(120, 10, 0), sloped(130, 10, 0)}}, 1},
		{"a slope down the row", [][]blockFace{{sloped(250, -50, 0), sloped(200, -50, 0), sloped(150, -50, 0), sloped(100, -50, 0), sloped(50, -50, 0)}}, 1},
		{"the slope changes", [][]blockFace{{sloped(100, 10, 0), sloped(110, 10, 0), sloped(120, 4, 0), sloped(124, 4, 0)}}, 2},
		{"a step in a slope", [][]blockFace{{sloped(100, 10, 0), sloped(115, 10, 0)}}, 2},
		{"one colour, then a slope", [][]blockFace{{sloped(100, 0, 0), sloped(100, 0, 0), sloped(100, 10, 0)}}, 2},
		{"another tile in a slope", [][]blockFace{{sloped(100, 10, 0), otherTile, sloped(120, 10, 0)}}, 3},
		{"one part of the colour does not run on", [][]blockFace{{sloped(100, 10, 0), onePart}}, 2},
		{"a face that is not straight", [][]blockFace{{twisted, twisted}}, 2},
		{"the dark foot of a wall", [][]blockFace{
			{sloped(140, 0, 60), sloped(140, 0, 60), sloped(140, 0, 60)},
			{sloped(200, 0, 0), sloped(200, 0, 0), sloped(200, 0, 0)},
			{sloped(200, 0, 0), sloped(200, 0, 0), sloped(200, 0, 0)}}, 2},
		{"a slope along the row and up the column", [][]blockFace{
			{sloped(100, 10, 8), sloped(110, 10, 8), sloped(120, 10, 8)},
			{sloped(108, 10, 8), sloped(118, 10, 8), sloped(128, 10, 8)}}, 1},
		{"the row over it does not run on", [][]blockFace{
			{sloped(100, 10, 7), sloped(110, 10, 7)},
			{sloped(107, 10, 7), sloped(118, 10, 7)}}, 3},
	}
	// The south side: its right and up are the chunk's own x and y, so
	// the rows below are as they read.
	south := &sides[4]
	meshOn := func(s *side, rows [][]blockFace) *Mesh {
		var plane [cs][cs]blockFace
		for v, row := range rows {
			copy(plane[v][:], row)
		}
		var m Mesh
		m.join(&plane, s, 0, axisOf(s.normal), axisOf(s.right), axisOf(s.up))
		return &m
	}
	mesh := func(rows [][]blockFace) *Mesh { return meshOn(south, rows) }
	// On every side, also those whose right or up runs against the
	// chunk's axis: one slope of light over a field of 5 by 4 blocks,
	// given by where each corner is in the chunk, is one face; and the
	// same field with the slope turned round in each face (a sawtooth)
	// is not joined at all.
	for i := range sides {
		s := &sides[i]
		ra, ua := axisOf(s.right), axisOf(s.up)
		field := func(turned bool) [][]blockFace {
			rows := make([][]blockFace, 4)
			for v := range rows {
				rows[v] = make([]blockFace, 5)
				for u := range rows[v] {
					f := blockFace{shown: true, tile: world.TileStone, alpha: 255}
					for r := 0; r < 2; r++ {
						for c := 0; c < 2; c++ {
							// The corner's place in the slice.
							x, y := u+r, v+c
							if (s.right[ra] < 0) != turned {
								x = u + 1 - r
							}
							if (s.up[ua] < 0) != turned {
								y = v + 1 - c
							}
							l := uint8(20 + 9*x + 13*y)
							f.colour[r][c] = [3]uint8{l, 255 - l, 2 * l}
						}
					}
					rows[v][u] = f
				}
			}
			return rows
		}
		joined := meshOn(s, field(false))
		if got := faces(joined); got != 1 {
			t.Errorf("side %d: one slope of light over 5 by 4 blocks is %d faces, want 1", i, got)
		}
		joinFaces = false
		each := meshOn(s, field(false))
		joinFaces = true
		sameCells(t, fmt.Sprintf("side %d, one slope", i), joined, each)
		saw := meshOn(s, field(true))
		if got := faces(saw); got != 20 {
			t.Errorf("side %d: a sawtooth of light over 5 by 4 blocks is %d faces, want 20", i, got)
		}
	}
	for _, tc := range cases {
		joined := mesh(tc.rows)
		if got := faces(joined); got != tc.want {
			t.Errorf("%s: %d faces, want %d", tc.name, got, tc.want)
		}
		joinFaces = false
		each := mesh(tc.rows)
		joinFaces = true
		sameCells(t, tc.name, joined, each)
		// The rule before: only faces of one colour are joined.
		joinShaded = false
		before := mesh(tc.rows)
		joinShaded = true
		sameCells(t, tc.name+", without the shaded-edge join", before, each)
		if faces(before) < faces(joined) {
			t.Errorf("%s: %d faces without the shaded-edge join, and %d with it", tc.name, faces(before), faces(joined))
		}
	}
	// The joined face has the colours of the faces at its corners.
	m := mesh(cases[0].rows)
	first, last := sloped(100, 10, 0), sloped(130, 10, 0)
	got := map[[3]uint8]bool{}
	for i := 0; i < vertsPerFace; i++ {
		got[[3]uint8(m.Colors[i*4:i*4+3])] = true
	}
	if !got[first.colour[0][0]] || !got[last.colour[1][0]] || len(got) != 2 {
		t.Errorf("a slope along the row, joined, has corner colours %v, want %v and %v", got, first.colour[0][0], last.colour[1][0])
	}
	// A banner's cloth is still never joined.
	banner := []blockFace{sloped(100, 0, 0), sloped(100, 0, 0)}
	banner[0].alpha, banner[1].alpha = BannerAlpha, BannerAlpha
	if got := faces(mesh([][]blockFace{banner})); got != 2 {
		t.Errorf("two faces of banner cloth: %d faces, want 2", got)
	}
}

// TestDifferentLookStopsAJoin: faces of one colour join only where their
// tile, alpha and colour are the same; a face with one dark corner is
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
		// each: every face on its own. even: faces of one colour joined,
		// the rule before the shaded-edge join. joined: today's.
		for _, kind := range []string{"each", "even", "joined"} {
			name := look.name + "/" + kind
			b.Run(name, func(b *testing.B) {
				joinFaces, joinShaded = kind != "each", kind == "joined"
				defer func(was bool) { joinFaces, joinShaded = true, was }(joinShaded)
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
