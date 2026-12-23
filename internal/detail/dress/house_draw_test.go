package dress

import (
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/detail"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// What the tests of the house's recipes share: the Keep stamped into a
// world, a count of the quads a joining mesher would draw, and a small
// drawer that makes a PNG of the mesher's own quads.

// houseNamed gives the house of a name, as the recipe sees it.
func houseNamed(t testing.TB, name string) *house {
	t.Helper()
	_, _, p := stampedKeep(t)
	for _, h := range p.Yard.Houses {
		if h.Name == name {
			return houseNew(h, *keepSite(p))
		}
	}
	t.Fatalf("the plan has no %q", name)
	return nil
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
