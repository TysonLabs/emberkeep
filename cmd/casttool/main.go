// Command casttool draws the cast (#463) to a picture, with no window and
// no graphics card: who they are, how they move, and their black shapes,
// which must tell them apart. See docs/cast.md.
//
//	go run ./cmd/casttool -out cast.png                       everyone, at one scale
//	go run ./cmd/casttool -out cast.png -shape                their black shapes
//	go run ./cmd/casttool -out pip.png -who pip -clip talk    a clip, moment by moment
//	go run ./cmd/casttool -out g.png -who gardener -rest kneel -turn 40 -keeper
package main

import (
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"strings"

	"github.com/TysonLabs/emberkeep/internal/castmodel"
)

func main() {
	out := flag.String("out", "cast.png", "the picture to write")
	who := flag.String("who", "", "whom to draw, by id, with commas between; empty for everyone")
	clip := flag.String("clip", "", "the clip to play: the picture has -frames moments of it for each figure")
	rest := flag.String("rest", castmodel.Stand, "the posture: stand, kneel, sit or seat")
	frames := flag.Int("frames", 6, "with -clip: how many moments")
	turn := flag.Float64("turn", 25, "how far the figure is turned from the viewer, in degrees")
	shape := flag.Bool("shape", false, "draw black shapes only")
	keeper := flag.Bool("keeper", false, "draw a box as tall as a keeper before each figure, and have it look there")
	size := flag.Int("size", 0, "pixels a block (default: so that each figure is about 300 high)")
	cols := flag.Int("cols", 7, "pictures in a row")
	with := flag.String("with", "", "the extras to show, with commas between, for example shield,bow")
	flag.Parse()
	if err := run(*out, *who, *clip, *rest, *frames, *turn, *shape, *keeper, *size, *cols, *with); err != nil {
		fmt.Fprintln(os.Stderr, "casttool:", err)
		os.Exit(1)
	}
}

func run(out, who, clip, rest string, frames int, turn float64, shape, keeper bool, size, cols int, with string) error {
	c, err := castmodel.Shipped()
	if err != nil {
		return err
	}
	var ids []string
	for _, f := range c.Figures {
		ids = append(ids, f.ID)
	}
	if who != "" {
		ids = strings.Split(who, ",")
	}
	if clip == "" {
		frames = 1
	}
	if frames < 1 || cols < 1 {
		return fmt.Errorf("-frames and -cols must be 1 or more")
	}
	n := len(ids) * frames
	cols = min(cols, n)
	const w, h = 300, 340
	img := image.NewRGBA(image.Rect(0, 0, cols*w, (n+cols-1)/cols*h))
	for i := range img.Pix {
		img.Pix[i] = [4]uint8{44, 50, 82, 255}[i%4]
		if shape {
			img.Pix[i] = 255
		}
	}
	for i, id := range ids {
		for k := range frames {
			a := c.New(id, 1)
			if a == nil {
				return fmt.Errorf("no figure %q", id)
			}
			if !a.Rest(rest, true) || !a.Play(clip) {
				return fmt.Errorf("%s has no posture %q or no clip %q", id, rest, clip)
			}
			tall := a.Figure.Top
			if keeper {
				a.Look = &[3]float64{0, 2.7, tall * 0.62}
			}
			if clip != "" {
				const step = 1.0 / 60
				for t := 0.0; t < 6*float64(k)/float64(max(frames-1, 1)) && a.Playing() != "" || t < step; t += step {
					a.Update(step)
				}
			}
			a.Settle()
			px := float64(size)
			if size == 0 {
				px = 290 / max(tall, 1)
				if tall > 4 {
					px = 290 / 28.0 // the giants at one scale
				}
			}
			at := i*frames + k
			v := view{img: img, x0: at % cols * w, y0: at / cols * h, w: w, h: h, px: px, turn: turn, shape: shape}
			v.depth = make([]float64, w*h)
			v.figure(a, strings.Split(with, ","))
			if keeper {
				z := tall * 0.62
				v.box([3]float64{-0.5, 0, z - 0.4}, [3]float64{0.5, 3, z + 0.4})
			}
		}
	}
	f, err := os.Create(out)
	if err != nil {
		return err
	}
	if err := png.Encode(f, img); err != nil {
		_ = f.Close()
		return err
	}
	return f.Close()
}

// view is one picture of the sheet, seen from ahead and a little above.
type view struct {
	img          *image.RGBA
	x0, y0, w, h int
	px, turn     float64
	shape        bool
	depth        []float64
}

func (v *view) figure(a *castmodel.Actor, extras []string) {
	p := a.Pose()
	for _, part := range a.Figure.Sculpt() {
		shown := p.Shows(part.Show)
		for _, e := range extras {
			shown = shown || e != "" && e == part.Show
		}
		if part.Show == "crook" {
			shown = true
		}
		if !shown {
			continue
		}
		b := p.Bones[part.Bone]
		for _, q := range part.Quads {
			var at [4][3]float64
			for i, c := range q.At {
				at[i] = b.To([3]float64{float64(c[0]), float64(c[1]), float64(c[2])})
			}
			n := b.Turn
			to := castmodel.Placed{Turn: n}.To([3]float64{float64(q.Normal[0]), float64(q.Normal[1]), float64(q.Normal[2])})
			v.quad(at, to, q.Colour, float64(q.Glow), q.Shade)
		}
	}
}

func (v *view) box(lo, hi [3]float64) {
	f := [6][4][3]int{{{0, 0, 1}, {1, 0, 1}, {1, 1, 1}, {0, 1, 1}}, {{0, 0, 0}, {0, 1, 0}, {1, 1, 0}, {1, 0, 0}}, {{1, 0, 0}, {1, 1, 0}, {1, 1, 1}, {1, 0, 1}}, {{0, 0, 0}, {0, 0, 1}, {0, 1, 1}, {0, 1, 0}}, {{0, 1, 0}, {0, 1, 1}, {1, 1, 1}, {1, 1, 0}}}
	normals := [6][3]float64{{0, 0, 1}, {0, 0, -1}, {1, 0, 0}, {-1, 0, 0}, {0, 1, 0}}
	for i := range 5 {
		var at [4][3]float64
		for k, c := range f[i] {
			for a := range 3 {
				at[k][a] = lo[a] + float64(c[a])*(hi[a]-lo[a])
			}
		}
		v.quad(at, normals[i], [3]uint8{170, 60, 50}, 0, [4]float32{1, 1, 1, 1})
	}
}

// see turns the figure to the viewer: x and y on the picture, z to the eye.
func (v *view) see(p [3]float64) [3]float64 {
	s, c := math.Sincos(v.turn * math.Pi / 180)
	x, z := c*p[0]+s*p[2], -s*p[0]+c*p[2]
	const down = 0.12
	return [3]float64{x, p[1]*math.Cos(down) - z*math.Sin(down), p[1]*math.Sin(down) + z*math.Cos(down)}
}

func (v *view) quad(at [4][3]float64, normal [3]float64, c [3]uint8, glow float64, shade [4]float32) {
	light := normal[0]*0.35 + normal[1]*0.6 + normal[2]*0.55
	light = 0.62 + 0.38*light
	light += (1 - light) * glow
	var s [4][3]float64
	for i := range at {
		p := v.see(at[i])
		s[i] = [3]float64{float64(v.w)/2 + p[0]*v.px, float64(v.h) - 24 - p[1]*v.px, p[2]}
	}
	for _, t := range [2][3]int{{0, 1, 2}, {0, 2, 3}} {
		a, b, d := s[t[0]], s[t[1]], s[t[2]]
		area := (b[0]-a[0])*(d[1]-a[1]) - (b[1]-a[1])*(d[0]-a[0])
		if area >= 0 { // facing away: y goes down on a picture
			continue
		}
		for y := int(math.Max(0, min(a[1], b[1], d[1]))); y <= int(math.Min(float64(v.h-1), max(a[1], b[1], d[1]))); y++ {
			for x := int(math.Max(0, min(a[0], b[0], d[0]))); x <= int(math.Min(float64(v.w-1), max(a[0], b[0], d[0]))); x++ {
				px, py := float64(x)+0.5, float64(y)+0.5
				w0 := ((b[0]-px)*(d[1]-py) - (b[1]-py)*(d[0]-px)) / area
				w1 := ((d[0]-px)*(a[1]-py) - (d[1]-py)*(a[0]-px)) / area
				w2 := 1 - w0 - w1
				if w0 < 0 || w1 < 0 || w2 < 0 {
					continue
				}
				z := w0*a[2] + w1*b[2] + w2*d[2] + 1000
				if z <= v.depth[y*v.w+x] {
					continue
				}
				v.depth[y*v.w+x] = z
				if v.shape {
					v.img.SetRGBA(v.x0+x, v.y0+y, color.RGBA{A: 255})
					continue
				}
				k := light * (0.6 + 0.4*(w0*float64(shade[t[0]])+w1*float64(shade[t[1]])+w2*float64(shade[t[2]])))
				to := func(c uint8) uint8 { return uint8(math.Min(255, float64(c)*k)) }
				v.img.SetRGBA(v.x0+x, v.y0+y, color.RGBA{to(c[0]), to(c[1]), to(c[2]), 255})
			}
		}
	}
}
