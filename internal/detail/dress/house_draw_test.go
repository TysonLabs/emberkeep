package dress

import (
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"sync"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/detail"
	"github.com/TysonLabs/emberkeep/internal/keep"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// What the tests of the house's recipes share: the Keep stamped into a
// world, a count of the quads a joining mesher would draw, and a small
// drawer that makes a PNG of the mesher's own quads.

// keepMid is where the tests stamp the Keep.
const keepMid = 1024

var stamped struct {
	once sync.Once
	w    *world.World
	in   detail.Inputs
	plan *keep.Plan
	err  error
}

// stampedKeep gives a world with the shipped Keep in it, and detail's
// inputs for it: every registered recipe, and the game's pieces.
func stampedKeep(t testing.TB) (*world.World, detail.Inputs, *keep.Plan) {
	t.Helper()
	stamped.once.Do(func() {
		p := keep.MustShipped()
		w := new(world.World)
		p.Stamp(w, keep.Site{X: keepMid, Z: keepMid, Floor: 160})
		lib, err := detail.ShippedPieces()
		stamped.w, stamped.plan, stamped.err = w, p, err
		stamped.in = detail.Inputs{Set: detail.NewSet(keepSite(p)), Pieces: lib}
	})
	if stamped.err != nil {
		t.Fatal(stamped.err)
	}
	return stamped.w, stamped.in, stamped.plan
}

func keepSite(p *keep.Plan) *detail.Site {
	return &detail.Site{Plan: p, X: keepMid, Y: p.Base(), Z: keepMid}
}

// houseNamed gives the house of a name, as the recipe sees it.
func houseNamed(t testing.TB, name string) *house {
	t.Helper()
	_, _, p := stampedKeep(t)
	for _, h := range p.Yard.Houses {
		if h.Name == name {
			return newHouse(h, *keepSite(p))
		}
	}
	t.Fatalf("the plan has no %q", name)
	return nil
}

// cellsOf lists the cells that hold a box of blocks, hi not included.
func cellsOf(lo, hi [3]int) []detail.Cell {
	a, b := detail.CellOf(lo[0], lo[1], lo[2]), detail.CellOf(hi[0]-1, hi[1]-1, hi[2]-1)
	var out []detail.Cell
	for y := a[1]; y <= b[1]; y++ {
		for z := a[2]; z <= b[2]; z++ {
			for x := a[0]; x <= b[0]; x++ {
				out = append(out, detail.Cell{x, y, z})
			}
		}
	}
	return out
}

// reach is the box of a house and a block round it, where its pieces
// hang.
func (p *house) reach() (lo, hi [3]int) {
	lo, hi = p.Bounds()
	for a := range lo {
		lo[a]--
		hi[a]++
	}
	return lo, hi
}

// inBox keeps the quads of a cell's mesh that lie in a box of blocks.
func inBox(cell detail.Cell, quads []detail.Quad, lo, hi [3]int) []detail.Quad {
	o := cell.Origin()
	var out []detail.Quad
	for _, q := range quads {
		ok := true
		for a := 0; a < 3; a++ {
			v := o[a]*detail.Voxels + int(q.At[a])
			ok = ok && v >= lo[a]*detail.Voxels && v <= hi[a]*detail.Voxels
		}
		if ok {
			out = append(out, q)
		}
	}
	return out
}

// joined counts the quads a mesher would draw for these if it joined the
// faces of one material that lie side by side in one plane into
// rectangles, as large as they go (internal/mesh/join.go's greedy rule),
// under one even light. MESHER's joins and PIECES' are not merged yet;
// until they are, this is the measure the budgets are held to. The real
// mesher joins only where the light allows, so it will draw somewhat
// more.
func joined(quads []detail.Quad) int {
	type plane struct {
		side uint8
		at   int16
		mat  detail.Material
	}
	planes := map[plane]map[[2]int16]bool{}
	var order []plane
	for i := range quads {
		q := &quads[i]
		s := &detail.Sides[q.Side]
		k := plane{q.Side, q.At[s.Axis], q.Mat}
		m := planes[k]
		if m == nil {
			m = map[[2]int16]bool{}
			planes[k] = m
			order = append(order, k)
		}
		var size [3]int16
		size[s.RightAxis], size[s.UpAxis] = int16(q.W), int16(q.H)
		a, b := s.RightAxis, s.UpAxis
		for v := q.At[b]; v < q.At[b]+size[b]; v++ {
			for u := q.At[a]; u < q.At[a]+size[a]; u++ {
				m[[2]int16{u, v}] = true
			}
		}
	}
	n := 0
	for _, k := range order {
		m := planes[k]
		cells := make([][2]int16, 0, len(m))
		for c := range m {
			cells = append(cells, c)
		}
		sort.Slice(cells, func(i, j int) bool {
			if cells[i][1] != cells[j][1] {
				return cells[i][1] < cells[j][1]
			}
			return cells[i][0] < cells[j][0]
		})
		for _, c := range cells {
			if !m[c] {
				continue
			}
			w := int16(1)
			for m[[2]int16{c[0] + w, c[1]}] {
				w++
			}
			h := int16(1)
		grow:
			for {
				for u := int16(0); u < w; u++ {
					if !m[[2]int16{c[0] + u, c[1] + h}] {
						break grow
					}
				}
				h++
			}
			for v := int16(0); v < h; v++ {
				for u := int16(0); u < w; u++ {
					m[[2]int16{c[0] + u, c[1] + v}] = false
				}
			}
			n++
		}
	}
	return n
}

// shot is one picture: where the eye is from the middle, and how large a
// block is.
type shot struct {
	name   string
	middle [3]float64 // in world blocks
	eye    [3]float64 // the way from the middle to the eye
	scale  float64    // pixels a block
	w, h   int
}

type drawn struct {
	corners [4][3]float64
	side    uint8
	mat     detail.Material
}

// quadsOf gives a cell's detail and the plain blocks round it as faces
// in the world: the mesher's own quads for the dressed blocks, and for
// every other opaque block the faces the chunk mesher draws, in the
// block's base colour.
func quadsOf(w *world.World, in detail.Inputs, cell detail.Cell, level detail.Level) []drawn {
	var out []drawn
	o := cell.Origin()
	m := detail.Build(w, in, cell, level)
	for _, list := range [][]detail.Quad{m.Shell, m.Pieces} {
		for i := range list {
			q := &list[i]
			d := drawn{side: q.Side, mat: q.Mat}
			for k, c := range q.Corners() {
				for a := 0; a < 3; a++ {
					d.corners[k][a] = float64(o[a]) + float64(c[a])
				}
			}
			out = append(out, d)
		}
	}
	for y := 0; y < detail.CellSize; y++ {
		for z := 0; z < detail.CellSize; z++ {
			for x := 0; x < detail.CellSize; x++ {
				wx, wy, wz := o[0]+x, o[1]+y, o[2]+z
				b := w.At(wx, wy, wz)
				if !b.Opaque() || in.Set.Dresses(w, wx, wy, wz) {
					continue
				}
				for side := range detail.Sides {
					n := &detail.Sides[side].Normal
					if w.Covers(wx+n[0], wy+n[1], wz+n[2]) {
						continue
					}
					q := detail.Quad{At: [3]int16{int16(x * detail.Voxels), int16(y * detail.Voxels), int16(z * detail.Voxels)}, Side: uint8(side), W: detail.Voxels, H: detail.Voxels}
					if n[detail.Sides[side].Axis] > 0 {
						q.At[detail.Sides[side].Axis] += detail.Voxels
					}
					d := drawn{side: uint8(side), mat: detail.BaseOf(b)}
					for k, c := range q.Corners() {
						for a := 0; a < 3; a++ {
							d.corners[k][a] = float64(o[a]) + float64(c[a])
						}
					}
					out = append(out, d)
				}
			}
		}
	}
	return out
}

func dot(a, b [3]float64) float64 { return a[0]*b[0] + a[1]*b[1] + a[2]*b[2] }

func cross(a, b [3]float64) [3]float64 {
	return [3]float64{a[1]*b[2] - a[2]*b[1], a[2]*b[0] - a[0]*b[2], a[0]*b[1] - a[1]*b[0]}
}

func unit(a [3]float64) [3]float64 {
	l := math.Sqrt(dot(a, a))
	return [3]float64{a[0] / l, a[1] / l, a[2] / l}
}

// draw makes a picture of faces as an eye far away sees them (no
// perspective), nearest face in front, each in its material's colour,
// darker the more it turns from the light. A material that glows is
// drawn in its full colour.
func draw(faces []drawn, s shot) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, s.w, s.h))
	sky := color.RGBA{118, 170, 232, 255}
	for i := 0; i < s.w*s.h; i++ {
		img.Pix[i*4], img.Pix[i*4+1], img.Pix[i*4+2], img.Pix[i*4+3] = sky.R, sky.G, sky.B, 255
	}
	depth := make([]float64, s.w*s.h)
	for i := range depth {
		depth[i] = math.Inf(-1)
	}
	e := unit(s.eye)
	r := unit(cross([3]float64{0, 1, 0}, e))
	u := cross(e, r)
	sun := unit([3]float64{0.45*e[0] - 0.5*r[0], 0.9, 0.45*e[2] - 0.5*r[2]})
	for i := range faces {
		f := &faces[i]
		n := detail.Sides[f.side].Normal
		nf := [3]float64{float64(n[0]), float64(n[1]), float64(n[2])}
		if dot(nf, e) <= 0 {
			continue
		}
		def := f.mat.Def()
		shade := 0.66 + 0.34*math.Max(0, dot(nf, sun))
		if def.Glow {
			shade = 1
		}
		col := [3]uint8{uint8(float64(def.RGB[0]) * shade), uint8(float64(def.RGB[1]) * shade), uint8(float64(def.RGB[2]) * shade)}
		var px, py, pd [4]float64
		for k, c := range f.corners {
			d := [3]float64{c[0] - s.middle[0], c[1] - s.middle[1], c[2] - s.middle[2]}
			px[k] = float64(s.w)/2 + dot(d, r)*s.scale
			py[k] = float64(s.h)/2 - dot(d, u)*s.scale
			pd[k] = dot(d, e)
		}
		for _, tri := range [2][3]int{{0, 1, 2}, {0, 2, 3}} {
			a, b, c := tri[0], tri[1], tri[2]
			x0 := int(math.Floor(math.Min(px[a], math.Min(px[b], px[c]))))
			x1 := int(math.Ceil(math.Max(px[a], math.Max(px[b], px[c]))))
			y0 := int(math.Floor(math.Min(py[a], math.Min(py[b], py[c]))))
			y1 := int(math.Ceil(math.Max(py[a], math.Max(py[b], py[c]))))
			area := (px[b]-px[a])*(py[c]-py[a]) - (px[c]-px[a])*(py[b]-py[a])
			if area == 0 {
				continue
			}
			for y := max(y0, 0); y <= min(y1, s.h-1); y++ {
				for x := max(x0, 0); x <= min(x1, s.w-1); x++ {
					fx, fy := float64(x)+0.5, float64(y)+0.5
					w0 := ((px[b]-fx)*(py[c]-fy) - (px[c]-fx)*(py[b]-fy)) / area
					w1 := ((px[c]-fx)*(py[a]-fy) - (px[a]-fx)*(py[c]-fy)) / area
					w2 := 1 - w0 - w1
					if w0 < 0 || w1 < 0 || w2 < 0 {
						continue
					}
					d := w0*pd[a] + w1*pd[b] + w2*pd[c]
					if i := y*s.w + x; d > depth[i] {
						depth[i] = d
						img.Pix[i*4], img.Pix[i*4+1], img.Pix[i*4+2] = col[0], col[1], col[2]
					}
				}
			}
		}
	}
	return img
}

// shotsDir is where the pictures go: the folder named by
// EMBERKEEP_HOUSE_SHOTS. Without it no picture is made.
func shotsDir(t *testing.T) string {
	dir := os.Getenv("EMBERKEEP_HOUSE_SHOTS")
	if dir == "" {
		t.Skip("set EMBERKEEP_HOUSE_SHOTS to a folder to draw the pictures")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	return dir
}

func savePNG(t *testing.T, dir, name string, img image.Image) {
	t.Helper()
	f, err := os.Create(filepath.Join(dir, name+".png"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
	t.Logf("wrote %s", f.Name())
}

// TestDrawTheHouse draws the baker's house, and the weaver's door, from
// the mesher's own quads, to set beside the study's pictures. It is not
// a check: look at what it draws.
func TestDrawTheHouse(t *testing.T) {
	dir := shotsDir(t)
	w, in, _ := stampedKeep(t)
	// faces gives what to draw of a house: its own cells' faces, cut to
	// the house and the block round it, and the ground grow blocks out.
	// (Without the cut, the slices of the Keep's walls that happen to be
	// in the house's cells stand in the picture.)
	faces := func(p *house, level detail.Level, grow int) []drawn {
		lo, hi := p.reach()
		for _, a := range [2]int{0, 2} {
			lo[a] -= grow
			hi[a] += grow
		}
		lo[1] -= 2
		var out []drawn
		for _, c := range cellsOf(lo, hi) {
			for _, f := range quadsOf(w, in, c, level) {
				keep := true
				for _, a := range [2]int{0, 2} {
					edge := float64(grow)
					if f.corners[0][1] <= float64(p.oy)+0.5 {
						edge = 0
					}
					m := (f.corners[0][a] + f.corners[2][a]) / 2
					keep = keep && m >= float64(lo[a])+edge && m <= float64(hi[a])-edge
				}
				if keep {
					out = append(out, f)
				}
			}
		}
		return out
	}
	baker := houseNamed(t, "the baker's house")
	lo, hi := baker.Bounds()
	mid := [3]float64{float64(lo[0]+hi[0]) / 2, float64(lo[1]+hi[1])/2 - 1, float64(lo[2]+hi[2]) / 2}
	full := faces(baker, detail.Full, 6)
	savePNG(t, dir, "baker-front", draw(full, shot{middle: mid, eye: [3]float64{0.62, 0.42, -0.8}, scale: 44, w: 1500, h: 1500}))
	savePNG(t, dir, "baker-back", draw(full, shot{middle: mid, eye: [3]float64{-0.75, 0.45, 0.62}, scale: 44, w: 1500, h: 1500}))
	west := [3]float64{float64(lo[0] + 2), float64(lo[1]) + 6, float64(lo[2]+hi[2])/2 + 3}
	savePNG(t, dir, "baker-windows", draw(full, shot{middle: west, eye: [3]float64{-0.8, 0.3, 0.55}, scale: 110, w: 1500, h: 1200}))
	gable := [3]float64{float64(lo[0]+hi[0]) / 2, float64(lo[1]) + 15, float64(hi[2] - 2)}
	savePNG(t, dir, "baker-gable", draw(full, shot{middle: gable, eye: [3]float64{-0.3, 0.2, 0.95}, scale: 80, w: 1500, h: 1300}))
	savePNG(t, dir, "baker-fine", draw(faces(baker, detail.Fine, 6), shot{middle: mid, eye: [3]float64{0.62, 0.42, -0.8}, scale: 44, w: 1500, h: 1500}))
	savePNG(t, dir, "baker-coarse", draw(faces(baker, detail.Coarse, 6), shot{middle: mid, eye: [3]float64{0.62, 0.42, -0.8}, scale: 44, w: 1500, h: 1500}))

	weaver := houseNamed(t, "the weaver's house")
	wl, wh := weaver.Bounds()
	door := [3]float64{float64(wl[0]+wh[0]) / 2, float64(wl[1]) + 4, float64(wl[2] + 2)}
	savePNG(t, dir, "weaver-door", draw(faces(weaver, detail.Full, 4), shot{middle: door, eye: [3]float64{0.45, 0.28, -0.85}, scale: 110, w: 1500, h: 1200}))
}

// wallCorner gives a world with two walls of one block type, each 16
// blocks square and one thick, that cross in the middle of a cell: the
// wall every block type's recipe is held to its budget on (docs/detail.md,
// rule 9).
func wallCorner(b world.BlockID) (*world.World, detail.Cell) {
	w := new(world.World)
	cell := detail.Cell{56, 4, 56}
	o := cell.Origin()
	for y := 0; y < detail.CellSize; y++ {
		for a := 0; a < detail.CellSize; a++ {
			w.Set(o[0]+a, o[1]+y, o[2]+8, b)
			w.Set(o[0]+8, o[1]+y, o[2]+a, b)
		}
	}
	return w, cell
}

// checkRecipe holds a block type's recipe to what every recipe must keep,
// on wallCorner: two builds are the same; it names no piece that is not
// in data/pieces; the shell's quads, joined, are within detail.ShellBudget
// at 6 cm and at 12 cm; and no small cube is taken but from the outermost
// layer of a side that can be seen.
func checkRecipe(t *testing.T, b world.BlockID) {
	t.Helper()
	w, cell := wallCorner(b)
	lib, err := detail.ShippedPieces()
	if err != nil {
		t.Fatal(err)
	}
	in := detail.Inputs{Set: detail.NewSet(nil), Pieces: lib}
	for _, level := range []detail.Level{detail.Fine, detail.Coarse} {
		m, again := detail.Build(w, in, cell, level), detail.Build(w, in, cell, level)
		if !reflect.DeepEqual(m, again) {
			t.Errorf("%v at %v: two builds of the same wall differ", b, level)
		}
		// Both walls, but the blocks inside the corner that no side of
		// can be seen.
		if m.Blocks < 2*detail.CellSize*detail.CellSize-2*detail.CellSize {
			t.Fatalf("%v: %d blocks dressed, want both walls", b, m.Blocks)
		}
		if m.Missing != 0 {
			t.Errorf("%v at %v: %d pieces are not in data/pieces", b, level, m.Missing)
		}
		n := joined(m.Shell)
		t.Logf("%v at %v: %d sides seen, %d quads as the mesher is now, %d joined (%.2f a side, the budget is %d)", b, level, m.Faces, len(m.Shell), n, float64(n)/float64(m.Faces), detail.ShellBudget[level])
		if n > detail.ShellBudget[level]*m.Faces {
			t.Errorf("%v at %v: %d quads joined for %d sides: over the budget of %d a side", b, level, n, m.Faces, detail.ShellBudget[level])
		}
	}
	checkDepth(t, w, in, cell, nil)
}

// checkDepth holds a cell to rule 3 and rule 4 of docs/detail.md. Of
// every dressed block for which in reports true (nil: all of the cell):
// a small cube is missing only from the outermost layer of a side that
// can be seen, so detail is never more than 1/8 block inside the solid
// block and never outside it. Of every piece those blocks place: each
// voxel is in a block that hides nothing, or in the gap a recipe took
// from a dressed block, never in solid matter; and a piece a body cannot
// pass through stays within one small cube of a whole block.
func checkDepth(t *testing.T, w *world.World, in detail.Inputs, cell detail.Cell, within func(x, y, z int) bool) (blocks, gone, voxels int) {
	t.Helper()
	d := detail.Dress(w, in.Set, cell)
	o := cell.Origin()
	// empty reports whether the voxel v of the world is in no solid
	// matter: in a block that hides nothing, or in a gap of a dressed one.
	grids := map[[3]int]*detail.Grid{}
	gridAt := func(x, y, z int) *detail.Grid {
		k := [3]int{x, y, z}
		g, ok := grids[k]
		if !ok {
			if r, c := in.Set.For(w, x, y, z); r != nil {
				b := detail.NewBlock(x, y, z)
				r.Dress(c, b)
				g = &b.Grid
			}
			grids[k] = g
		}
		return g
	}
	empty := func(v [3]int) bool {
		x, y, z := v[0]>>4, v[1]>>4, v[2]>>4
		if !w.Covers(x, y, z) {
			return true
		}
		g := gridAt(x, y, z)
		return g != nil && g.At(v[0]&15>>1, v[1]&15>>1, v[2]&15>>1) == detail.Empty
	}
	bad := 0
	fail := func(format string, args ...any) {
		if bad++; bad <= 8 {
			t.Errorf(format, args...)
		}
	}
	for y := 0; y < detail.CellSize; y++ {
		for z := 0; z < detail.CellSize; z++ {
			for x := 0; x < detail.CellSize; x++ {
				wx, wy, wz := o[0]+x, o[1]+y, o[2]+z
				b := d.Block(x, y, z)
				if b == nil || within != nil && !within(wx, wy, wz) {
					continue
				}
				blocks++
				if b.Grid.Count() == 0 {
					fail("the block at %d, %d, %d has no cube", wx, wy, wz)
				}
				for cy := 0; cy < detail.Cubes; cy++ {
					for cz := 0; cz < detail.Cubes; cz++ {
						for cx := 0; cx < detail.Cubes; cx++ {
							if b.Grid.At(cx, cy, cz) != detail.Empty {
								continue
							}
							gone++
							ok := false
							for i := range detail.Sides {
								s := &detail.Sides[i]
								n := s.Normal
								layer := 0
								if n[s.Axis] > 0 {
									layer = detail.Cubes - 1
								}
								ok = ok || [3]int{cx, cy, cz}[s.Axis] == layer && !w.Covers(wx+n[0], wy+n[1], wz+n[2])
							}
							if !ok {
								fail("the %v at %d, %d, %d has lost the cube %d, %d, %d, which is not in the outermost layer of a side that can be seen", w.At(wx, wy, wz), wx, wy, wz, cx, cy, cz)
							}
						}
					}
				}
				for _, pl := range b.Places() {
					p := in.Pieces.Piece(pl.Piece)
					if p == nil {
						fail("the block at %d, %d, %d places %q, which is not in data/pieces", wx, wy, wz, pl.Piece)
						continue
					}
					for py := 0; py < p.Size[1]; py++ {
						for pz := 0; pz < p.Size[2]; pz++ {
							for px := 0; px < p.Size[0]; px++ {
								if p.At(px, py, pz) == detail.Empty {
									continue
								}
								voxels++
								v := pl.Voxel(p.Anchor, px, py, pz)
								if !empty(v) {
									fail("%q of the block at %d, %d, %d has a voxel in solid matter, at voxel %v (block %d, %d, %d, %v)", pl.Piece, wx, wy, wz, v, v[0]>>4, v[1]>>4, v[2]>>4, w.At(v[0]>>4, v[1]>>4, v[2]>>4))
								}
								if p.Passable {
									continue
								}
								// Within one small cube (two voxels) of a
								// whole block.
								near := false
								for i := range detail.Sides {
									n := detail.Sides[i].Normal
									for step := 0; step <= 2 && !near; step++ {
										q := [3]int{v[0] + n[0]*step, v[1] + n[1]*step, v[2] + n[2]*step}
										near = w.Covers(q[0]>>4, q[1]>>4, q[2]>>4)
									}
								}
								if !near {
									fail("%q of the block at %d, %d, %d cannot be passed through, and its voxel %v is more than a small cube from any whole block", pl.Piece, wx, wy, wz, v)
								}
							}
						}
					}
				}
			}
		}
	}
	if bad > 8 {
		t.Errorf("and %d more", bad-8)
	}
	return blocks, gone, voxels
}
