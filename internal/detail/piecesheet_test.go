package detail

import (
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"strings"
	"testing"
)

// OWNER: PIECES. The contact sheet: every piece of data/pieces drawn to
// one picture, to look at before a piece is called done.
//
//	go test ./internal/detail -run TestThePiecesContactSheet -sheet /tmp/pieces.png
//	go test ./internal/detail -run TestThePiecesContactSheet -sheet /tmp/cat.png -sheet-only cat_sleeping,bench -sheet-scale 12 -sheet-cols 2
//
// Each piece is drawn three times: large from the front (its south side,
// a little from the east and from above), small from behind, and small
// at half fineness (the stand-in of Level Fine). The anchor voxel is
// outlined in pink. Under it are its name, its size and anchor in
// voxels, its faces at every voxel and at half fineness, and P for
// passable, S for a piece that sways, G for one that glows. It is drawn
// by this file alone, in flat light: no window, no graphics card.
var (
	sheetPath  = flag.String("sheet", "", "write the contact sheet of data/pieces to this PNG file")
	sheetOnly  = flag.String("sheet-only", "", "draw only these pieces on the sheet: names with commas between")
	sheetScale = flag.Float64("sheet-scale", 5, "pixels a voxel in the sheet's large view")
	sheetCols  = flag.Int("sheet-cols", 6, "pieces in a row of the sheet")
)

// The shipped pieces draw to a sheet: each shows from the front, from
// behind and at half fineness. With -sheet the picture is kept.
func TestThePiecesContactSheet(t *testing.T) {
	pieces := shippedPieces(t)
	if *sheetOnly != "" {
		var only []*Piece
		for _, n := range strings.Split(*sheetOnly, ",") {
			found := false
			for _, p := range pieces {
				if p.Name == strings.TrimSpace(n) {
					only, found = append(only, p), true
				}
			}
			if !found {
				t.Fatalf("-sheet-only: no piece %q", n)
			}
		}
		pieces = only
	}
	img, drawn := contactSheet(pieces, *sheetScale, *sheetCols)
	for i, p := range pieces {
		if drawn[i][0] == 0 || drawn[i][1] == 0 || drawn[i][2] == 0 {
			t.Errorf("%s: %d, %d and %d pixels drawn from the front, from behind and at half fineness", p.Name, drawn[i][0], drawn[i][1], drawn[i][2])
		}
	}
	// The same picture every time.
	if again, _ := contactSheet(pieces, *sheetScale, *sheetCols); string(again.Pix) != string(img.Pix) {
		t.Error("two sheets of the same pieces differ")
	}
	if *sheetPath == "" {
		return
	}
	f, err := os.Create(*sheetPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	t.Logf("%d pieces drawn to %s, %d x %d", len(pieces), *sheetPath, img.Rect.Dx(), img.Rect.Dy())
}

var (
	sheetGround = color.RGBA{206, 200, 186, 255}
	sheetPanel  = color.RGBA{222, 216, 202, 255}
	sheetInk    = color.RGBA{52, 44, 38, 255}
	sheetAnchor = color.RGBA{255, 0, 200, 255}
)

// contactSheet draws the pieces, across a row, and gives for each how many
// pixels its three views filled.
func contactSheet(pieces []*Piece, scale float64, across int) (*image.RGBA, [][3]int) {
	// A cell holds the largest piece at this scale.
	var most [2]float64
	for _, p := range pieces {
		v := sheetView{grid: gridOf(p, false), scale: scale}
		w, h := v.extent()
		most[0], most[1] = math.Max(most[0], w), math.Max(most[1], h)
	}
	small := scale / 2
	cellW := int(most[0]*1.55) + 40
	cellH := int(most[1]) + 64
	cellW, cellH = max(cellW, 330), max(cellH, 200)
	cols := min(max(1, across), max(1, len(pieces)))
	rows := (len(pieces) + cols - 1) / cols
	img := image.NewRGBA(image.Rect(0, 0, cols*cellW, rows*cellH))
	for i := range img.Pix {
		img.Pix[i] = [4]uint8{sheetGround.R, sheetGround.G, sheetGround.B, 255}[i%4]
	}
	drawn := make([][3]int, len(pieces))
	for i, p := range pieces {
		x0, y0 := i%cols*cellW, i/cols*cellH
		for y := y0 + 4; y < y0+cellH-4; y++ {
			for x := x0 + 4; x < x0+cellW-4; x++ {
				img.SetRGBA(x, y, sheetPanel)
			}
		}
		// The large view stands on the cell's floor at the left; the two
		// small ones are one over the other at the right.
		floor := float64(y0 + cellH - 44)
		left := float64(x0 + 16)
		full := sheetView{grid: gridOf(p, false), scale: scale, piece: p}
		drawn[i][0] = full.draw(img, left, floor)
		right := left + most[0] + 14
		back := sheetView{grid: gridOf(p, false), scale: small, back: true, piece: p}
		drawn[i][1] = back.draw(img, right, float64(y0+16)+most[1]/2)
		half := sheetView{grid: gridOf(p, true), scale: small, piece: p}
		drawn[i][2] = half.draw(img, right, floor)
		flags := ""
		for _, f := range []struct {
			on bool
			s  string
		}{{p.Passable, "P"}, {p.Sways, "S"}, {p.Glows, "G"}} {
			if f.on {
				flags += " " + f.s
			}
		}
		sheetText(img, x0+12, y0+cellH-36, 2, p.Name+flags)
		sheetText(img, x0+12, y0+cellH-20, 2, fmt.Sprintf("%dx%dx%d a %d,%d,%d  %d/%d", p.Size[0], p.Size[1], p.Size[2],
			p.Anchor[0], p.Anchor[1], p.Anchor[2], len(p.Quads(false)), len(p.Quads(true))))
	}
	return img, drawn
}

// sheetView draws one grid of a piece without perspective: from the
// south, a little from the east and from above, or the same from behind
// (the north-west).
type sheetView struct {
	grid  *pieceGrid
	scale float64
	back  bool
	piece *Piece
}

const (
	sheetYaw   = 28 * math.Pi / 180
	sheetPitch = 26 * math.Pi / 180
)

// at gives the voxel the view sees at c: from behind, x and z run the
// other way.
func (v *sheetView) at(c [3]int) pieceVoxel {
	if v.back {
		c[0], c[2] = v.grid.n[0]-1-c[0], v.grid.n[2]-1-c[2]
	}
	return v.grid.at(c)
}

// project gives where a point of the grid (in its places) falls, in
// pixels right and down from where the view's own corner falls.
func (v *sheetView) project(x, y, z float64) (float64, float64) {
	s := v.scale * float64(v.grid.step)
	depth := x*math.Sin(sheetYaw) + z*math.Cos(sheetYaw)
	return s * (x*math.Cos(sheetYaw) - z*math.Sin(sheetYaw)), s * (depth*math.Sin(sheetPitch) - y*math.Cos(sheetPitch))
}

// bounds gives the view's box on the screen.
func (v *sheetView) bounds() (lo, hi [2]float64) {
	lo, hi = [2]float64{math.Inf(1), math.Inf(1)}, [2]float64{math.Inf(-1), math.Inf(-1)}
	n := v.grid.n
	for i := 0; i < 8; i++ {
		x, y := v.project(float64(i&1*n[0]), float64(i>>1&1*n[1]), float64(i>>2&1*n[2]))
		lo[0], lo[1], hi[0], hi[1] = math.Min(lo[0], x), math.Min(lo[1], y), math.Max(hi[0], x), math.Max(hi[1], y)
	}
	return lo, hi
}

func (v *sheetView) extent() (w, h float64) {
	lo, hi := v.bounds()
	return hi[0] - lo[0], hi[1] - lo[1]
}

// draw draws the view with its box's left at left and its bottom at
// floor, and gives how many pixels it filled. Voxels are drawn from the
// far ones to the near ones, each its top, its south and its east side.
func (v *sheetView) draw(img *image.RGBA, left, floor float64) int {
	lo, hi := v.bounds()
	ox, oy := left-lo[0], floor-hi[1]
	filled := 0
	n := v.grid.n
	faces := [3]struct {
		normal [3]int
		quad   [4][3]float64
		shade  float64
	}{
		{[3]int{0, 1, 0}, [4][3]float64{{0, 1, 0}, {1, 1, 0}, {1, 1, 1}, {0, 1, 1}}, 1},
		{[3]int{0, 0, 1}, [4][3]float64{{0, 0, 1}, {1, 0, 1}, {1, 1, 1}, {0, 1, 1}}, 0.82},
		{[3]int{1, 0, 0}, [4][3]float64{{1, 0, 0}, {1, 0, 1}, {1, 1, 1}, {1, 1, 0}}, 0.64},
	}
	var anchor [][4][2]float64
	a := v.piece.Anchor
	for k := range a {
		a[k] = floorDiv(a[k]-v.grid.lo[k], v.grid.step)
	}
	if v.back {
		a[0], a[2] = n[0]-1-a[0], n[2]-1-a[2]
	}
	for y := 0; y < n[1]; y++ {
		for z := 0; z < n[2]; z++ {
			for x := 0; x < n[0]; x++ {
				c := [3]int{x, y, z}
				vox := v.at(c)
				for _, f := range faces {
					var pts [4][2]float64
					for i, q := range f.quad {
						px, py := v.project(float64(x)+q[0], float64(y)+q[1], float64(z)+q[2])
						pts[i] = [2]float64{ox + px, oy + py}
					}
					if c == a {
						anchor = append(anchor, pts)
					}
					if vox.mat == Empty || v.at([3]int{x + f.normal[0], y + f.normal[1], z + f.normal[2]}).mat != Empty {
						continue
					}
					d := vox.mat.Def()
					shade := f.shade
					if d.Glow {
						shade = 1
					}
					filled += sheetFill(img, pts, color.RGBA{uint8(float64(d.RGB[0]) * shade), uint8(float64(d.RGB[1]) * shade), uint8(float64(d.RGB[2]) * shade), 255})
				}
			}
		}
	}
	// The anchor voxel's outline goes over everything, so that it shows
	// where it is even inside the piece.
	for _, pts := range anchor {
		for i := range pts {
			sheetLine(img, pts[i], pts[(i+1)%4], sheetAnchor)
		}
	}
	return filled
}

// sheetFill fills a four-cornered face and gives how many pixels it did.
func sheetFill(img *image.RGBA, p [4][2]float64, c color.RGBA) int {
	lo, hi := p[0], p[0]
	for _, q := range p[1:] {
		lo[0], lo[1], hi[0], hi[1] = math.Min(lo[0], q[0]), math.Min(lo[1], q[1]), math.Max(hi[0], q[0]), math.Max(hi[1], q[1])
	}
	n := 0
	for y := int(math.Floor(lo[1])); y <= int(math.Ceil(hi[1])); y++ {
		for x := int(math.Floor(lo[0])); x <= int(math.Ceil(hi[0])); x++ {
			// Inside when the pixel's middle is on one side of all four
			// edges; a little is added so that faces leave no gap.
			px, py := float64(x)+0.5, float64(y)+0.5
			pos, neg := false, false
			for i := range p {
				a, b := p[i], p[(i+1)%4]
				s := (b[0]-a[0])*(py-a[1]) - (b[1]-a[1])*(px-a[0])
				if s > 0.5 {
					pos = true
				} else if s < -0.5 {
					neg = true
				}
			}
			if pos && neg || !image.Pt(x, y).In(img.Rect) {
				continue
			}
			img.SetRGBA(x, y, c)
			n++
		}
	}
	return n
}

func sheetLine(img *image.RGBA, a, b [2]float64, c color.RGBA) {
	steps := int(math.Max(math.Abs(b[0]-a[0]), math.Abs(b[1]-a[1]))) + 1
	for i := 0; i <= steps; i++ {
		t := float64(i) / float64(steps)
		if p := image.Pt(int(a[0]+(b[0]-a[0])*t), int(a[1]+(b[1]-a[1])*t)); p.In(img.Rect) {
			img.SetRGBA(p.X, p.Y, c)
		}
	}
}

// sheetFont is the sheet's letters, three dots wide and five tall, each
// row a digit of three bits.
var sheetFont = map[rune]string{
	'a': "25755", 'b': "65656", 'c': "34443", 'd': "65556", 'e': "74647", 'f': "74644", 'g': "34553",
	'h': "55755", 'i': "72227", 'j': "11152", 'k': "55655", 'l': "44447", 'm': "57755", 'n': "65555",
	'o': "25552", 'p': "65644", 'q': "25573", 'r': "65655", 's': "34216", 't': "72222", 'u': "55557",
	'v': "55552", 'w': "55775", 'x': "55255", 'y': "55222", 'z': "71247",
	'0': "75557", '1': "26227", '2': "61247", '3': "61216", '4': "55711", '5': "74616", '6': "34757",
	'7': "71222", '8': "75757", '9': "75716", '_': "00007", '/': "11244", ',': "00024", '-': "00700",
}

// sheetText writes a line of small letters, each dot size pixels.
func sheetText(img *image.RGBA, x, y, size int, s string) {
	for _, r := range strings.ToLower(s) {
		for row, bits := range sheetFont[r] {
			for col := 0; col < 3; col++ {
				if (bits-'0')>>(2-col)&1 == 0 {
					continue
				}
				for dy := 0; dy < size; dy++ {
					for dx := 0; dx < size; dx++ {
						if p := image.Pt(x+col*size+dx, y+row*size+dy); p.In(img.Rect) {
							img.SetRGBA(p.X, p.Y, sheetInk)
						}
					}
				}
			}
		}
		x += 4 * size
	}
}
