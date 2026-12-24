package main

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"math"
	"strings"
)

// The sheets, to look at before anything is called done. They are drawn by
// this file alone: no window and no graphics card.

var (
	sheetGround = color.NRGBA{206, 200, 186, 255}
	sheetPanel  = color.NRGBA{224, 218, 204, 255}
	sheetInk    = color.NRGBA{52, 44, 38, 255}
	sheetKeeper = color.NRGBA{120, 128, 150, 255}
)

const (
	cellW, cellH = 260, 250
	keeperHigh   = 2.95 // blocks (internal/physics)
	yaw          = 28 * math.Pi / 180
	pitch        = 26 * math.Pi / 180
)

// propSheet draws shapes in rows. Each is as large as its cell allows; the
// grey bar beside it is a keeper's height at the same scale.
func propSheet(shapes []shape, across int) *image.NRGBA {
	rows := (len(shapes) + across - 1) / across
	img := image.NewNRGBA(image.Rect(0, 0, across*cellW, rows*cellH))
	draw.Draw(img, img.Rect, image.NewUniform(sheetGround), image.Point{}, draw.Src)
	for i, h := range shapes {
		x0, y0 := i%across*cellW, i/across*cellH
		draw.Draw(img, image.Rect(x0+3, y0+3, x0+cellW-3, y0+cellH-3), image.NewUniform(sheetPanel), image.Point{}, draw.Src)
		if h.at == hung && h.size[1] <= 6 {
			h = h.under() // a thing for a ceiling is looked at from below
		}
		scale := math.Min(7, h.fit(cellW-34, cellH-48))
		h.view(img, float64(x0+24), float64(y0+cellH-34), scale)
		high := keeperHigh * float64(h.perBlock()) * scale * math.Cos(pitch)
		top := math.Max(float64(y0+8), float64(y0+cellH-34)-high)
		draw.Draw(img, image.Rect(x0+10, int(top), x0+15, y0+cellH-34), image.NewUniform(sheetKeeper), image.Point{}, draw.Src)
		kind := "piece"
		if h.isModel() {
			kind = "model"
		}
		text(img, x0+8, y0+cellH-28, 2, strings.TrimPrefix(h.name, prefix), sheetInk)
		text(img, x0+8, y0+cellH-14, 1, fmt.Sprintf("q%d %s %dx%dx%d", h.quest, kind, h.size[0], h.size[1], h.size[2]), sheetInk)
	}
	return img
}

func project(x, y, z float64) (float64, float64) {
	return x*math.Cos(yaw) - z*math.Sin(yaw), (x*math.Sin(yaw)+z*math.Cos(yaw))*math.Sin(pitch) - y*math.Cos(pitch)
}

func (h shape) extent() (lo, hi [2]float64) {
	n := h.size
	lo, hi = [2]float64{math.Inf(1), math.Inf(1)}, [2]float64{math.Inf(-1), math.Inf(-1)}
	for i := range 8 {
		x, y := project(float64(i&1*n[0]), float64(i>>1&1*n[1]), float64(i>>2&1*n[2]))
		lo[0], lo[1], hi[0], hi[1] = math.Min(lo[0], x), math.Min(lo[1], y), math.Max(hi[0], x), math.Max(hi[1], y)
	}
	return lo, hi
}

func (h shape) fit(w, high float64) float64 {
	lo, hi := h.extent()
	return math.Min(w/(hi[0]-lo[0]), high/(hi[1]-lo[1]))
}

// view draws the shape from the south, a little from the east and above,
// its box's lower left corner at (left, floor).
func (h shape) view(img *image.NRGBA, left, floor, scale float64) {
	lo, hi := h.extent()
	ox, oy := left-lo[0]*scale, floor-hi[1]*scale
	n := h.size
	faces := [3]struct {
		n     vec
		quad  [4][3]float64
		shade float64
	}{
		{vec{0, 1, 0}, [4][3]float64{{0, 1, 0}, {1, 1, 0}, {1, 1, 1}, {0, 1, 1}}, 1},
		{vec{0, 0, 1}, [4][3]float64{{0, 0, 1}, {1, 0, 1}, {1, 1, 1}, {0, 1, 1}}, 0.84},
		{vec{1, 0, 0}, [4][3]float64{{1, 0, 0}, {1, 0, 1}, {1, 1, 1}, {1, 1, 0}}, 0.66},
	}
	for y := range n[1] {
		for z := range n[2] {
			for x := range n[0] {
				c := h.vox[vec{x, y, z}]
				if c == none {
					continue
				}
				for _, f := range faces {
					if h.vox[vec{x + f.n[0], y + f.n[1], z + f.n[2]}] != none {
						continue
					}
					var pts [4][2]float64
					for i, q := range f.quad {
						px, py := project(float64(x)+q[0], float64(y)+q[1], float64(z)+q[2])
						pts[i] = [2]float64{ox + px*scale, oy + py*scale}
					}
					rgb, shade := c.rgba(), f.shade
					if inks[c].glow {
						shade = 1
					}
					quad(img, pts, color.NRGBA{uint8(float64(rgb.R) * shade), uint8(float64(rgb.G) * shade), uint8(float64(rgb.B) * shade), 255})
				}
			}
		}
	}
}

func quad(img *image.NRGBA, p [4][2]float64, c color.NRGBA) {
	lo, hi := p[0], p[0]
	for _, q := range p[1:] {
		lo[0], lo[1], hi[0], hi[1] = math.Min(lo[0], q[0]), math.Min(lo[1], q[1]), math.Max(hi[0], q[0]), math.Max(hi[1], q[1])
	}
	for y := int(math.Floor(lo[1])); y <= int(math.Ceil(hi[1])); y++ {
		for x := int(math.Floor(lo[0])); x <= int(math.Ceil(hi[0])); x++ {
			px, py := float64(x)+0.5, float64(y)+0.5
			pos, neg := false, false
			for i := range p {
				a, b := p[i], p[(i+1)%4]
				v := (b[0]-a[0])*(py-a[1]) - (b[1]-a[1])*(px-a[0])
				pos, neg = pos || v > 0.4, neg || v < -0.4
			}
			if pos && neg || !image.Pt(x, y).In(img.Rect) {
				continue
			}
			img.SetNRGBA(x, y, c)
		}
	}
}

// iconSheet draws every icon large, and small at its true size on the
// panel's dark and on a light ground.
func iconSheet(list []icon, across int) *image.NRGBA {
	const k, w, high = 3, Size*3 + 16, Size*3 + 80
	rows := (len(list) + across - 1) / across
	img := image.NewNRGBA(image.Rect(0, 0, across*w, rows*high))
	draw.Draw(img, img.Rect, image.NewUniform(color.NRGBA{0x2A, 0x26, 0x30, 255}), image.Point{}, draw.Src)
	for i, ic := range list {
		x0, y0 := i%across*w+8, i/across*high+6
		pic := ic.picture()
		for y := range Size * k {
			for x := range Size * k {
				if c := pic.NRGBAAt(x/k, y/k); c.A != 0 {
					img.SetNRGBA(x0+x, y0+y, c)
				}
			}
		}
		draw.Draw(img, pic.Rect.Add(image.Pt(x0, y0+Size*k+4)), pic, image.Point{}, draw.Over)
		light := pic.Rect.Add(image.Pt(x0+60, y0+Size*k+4))
		draw.Draw(img, light, image.NewUniform(sheetPanel), image.Point{}, draw.Src)
		draw.Draw(img, light, pic, image.Point{}, draw.Over)
		text(img, x0, y0+Size*k+58, 1, ic.id, color.NRGBA{235, 225, 205, 255})
	}
	return img
}

var font = map[rune]string{
	'a': "25755", 'b': "65656", 'c': "34443", 'd': "65556", 'e': "74647", 'f': "74644", 'g': "34553",
	'h': "55755", 'i': "72227", 'j': "11152", 'k': "55655", 'l': "44447", 'm': "57755", 'n': "65555",
	'o': "25552", 'p': "65644", 'q': "25573", 'r': "65655", 's': "34216", 't': "72222", 'u': "55557",
	'v': "55552", 'w': "55775", 'x': "55255", 'y': "55222", 'z': "71247",
	'0': "75557", '1': "26227", '2': "61247", '3': "61216", '4': "55711", '5': "74616", '6': "34757",
	'7': "71222", '8': "75757", '9': "75716", '_': "00007", '/': "11244", '-': "00700",
}

func text(img *image.NRGBA, x, y, size int, s string, c color.NRGBA) {
	for _, r := range strings.ToLower(s) {
		for row, bits := range font[r] {
			for column := range 3 {
				if (bits-'0')>>(2-column)&1 == 1 {
					draw.Draw(img, image.Rect(x+column*size, y+row*size, x+(column+1)*size, y+(row+1)*size), image.NewUniform(c), image.Point{}, draw.Src)
				}
			}
		}
		x += 4 * size
	}
}

// under gives the shape upside down, to see its under side.
func (h shape) under() shape {
	v := map[vec]col{}
	for p, c := range h.vox {
		v[vec{p[0], h.size[1] - 1 - p[1], p[2]}] = c
	}
	h.vox = v
	return h
}
