package main

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/draw"
	"image/gif"
	"math"
	"sort"
)

// The GIF of -out-gif. It has one palette, made from the colours of every
// frame, and no dither, so a part that stands still keeps its colour and
// does not shimmer. Each frame holds only what changed since the one
// before.

// binBits is how many bits of each of red, green and blue tell colours
// apart when they are counted.
const binBits = 6

// tally counts the colours of a clip's frames.
type tally struct {
	n   []int
	sum [][3]int
}

func newTally() *tally {
	const bins = 1 << (3 * binBits)
	return &tally{n: make([]int, bins), sum: make([][3]int, bins)}
}

func binOf(r, g, b uint8) int {
	const cut = 8 - binBits
	return int(r>>cut)<<(2*binBits) | int(g>>cut)<<binBits | int(b>>cut)
}

func (t *tally) add(img *image.RGBA) {
	for i := 0; i+3 < len(img.Pix); i += 4 {
		r, g, b := img.Pix[i], img.Pix[i+1], img.Pix[i+2]
		at := binOf(r, g, b)
		t.n[at]++
		t.sum[at][0] += int(r)
		t.sum[at][1] += int(g)
		t.sum[at][2] += int(b)
	}
}

// swatch is one counted colour: the mean of its bin.
type swatch struct {
	bin int
	c   [3]float64
	n   float64
}

// paints is a clip's palette: up to 255 colours and, last, a clear one for
// what did not change. near gives the colour nearest to each bin seen.
type paints struct {
	colours color.Palette
	near    map[int]uint8
}

// palette picks the colours: the counted ones are split into boxes, the
// box that is furthest from one colour first, and each box gives its mean.
func (t *tally) palette() paints {
	var all []swatch
	for bin, n := range t.n {
		if n > 0 {
			s := swatch{bin: bin, n: float64(n)}
			for a := range 3 {
				s.c[a] = float64(t.sum[bin][a]) / s.n
			}
			all = append(all, s)
		}
	}
	// spread is how far a box is from its mean, summed over its picture's
	// pixels, and the way it is widest. Few pixels count for more than
	// their share, so that a small bright eye keeps its colour.
	spread := func(box []swatch) (off float64, axis int) {
		var mean, sq [3]float64
		total := 0.0
		for _, s := range box {
			w := math.Sqrt(s.n)
			total += w
			for a := range 3 {
				mean[a] += w * s.c[a]
				sq[a] += w * s.c[a] * s.c[a]
			}
		}
		var by [3]float64
		for a := range 3 {
			by[a] = sq[a] - mean[a]*mean[a]/total
			off += by[a]
			if by[a] > by[axis] {
				axis = a
			}
		}
		return off, axis
	}
	boxes := [][]swatch{all}
	offs := []float64{0}
	if len(all) > 0 {
		offs[0], _ = spread(all)
	}
	for len(boxes) < 255 {
		worst := -1
		for i, box := range boxes {
			if len(box) > 1 && (worst < 0 || offs[i] > offs[worst]) {
				worst = i
			}
		}
		if worst < 0 {
			break
		}
		box := boxes[worst]
		_, axis := spread(box)
		sort.Slice(box, func(i, j int) bool {
			if box[i].c[axis] != box[j].c[axis] {
				return box[i].c[axis] < box[j].c[axis]
			}
			return box[i].bin < box[j].bin
		})
		mean, total := 0.0, 0.0
		for _, s := range box {
			mean += math.Sqrt(s.n) * s.c[axis]
			total += math.Sqrt(s.n)
		}
		mean /= total
		cut := sort.Search(len(box), func(i int) bool { return box[i].c[axis] > mean })
		cut = max(1, min(cut, len(box)-1))
		boxes[worst] = box[:cut:cut]
		boxes = append(boxes, box[cut:])
		offs[worst], _ = spread(boxes[worst])
		off, _ := spread(box[cut:])
		offs = append(offs, off)
	}
	p := paints{near: make(map[int]uint8, len(all))}
	var means [][3]float64
	for _, box := range boxes {
		var m [3]float64
		total := 0.0
		for _, s := range box {
			total += s.n
			for a := range 3 {
				m[a] += s.n * s.c[a]
			}
		}
		if total == 0 {
			continue
		}
		for a := range 3 {
			m[a] = math.Round(m[a] / total)
		}
		means = append(means, m)
		p.colours = append(p.colours, color.RGBA{uint8(m[0]), uint8(m[1]), uint8(m[2]), 255})
	}
	for _, s := range all {
		best := math.Inf(1)
		for i, m := range means {
			d := 0.0
			for a := range 3 {
				d += (m[a] - s.c[a]) * (m[a] - s.c[a])
			}
			if d < best {
				best, p.near[s.bin] = d, uint8(i)
			}
		}
	}
	p.colours = append(p.colours, color.RGBA{})
	return p
}

// draw gives a frame in the palette's colours.
func (p paints) draw(img *image.RGBA) (*image.Paletted, error) {
	out := image.NewPaletted(img.Rect, p.colours)
	for i := range out.Pix {
		at, ok := p.near[binOf(img.Pix[4*i], img.Pix[4*i+1], img.Pix[4*i+2])]
		if !ok {
			return nil, errors.New("a frame drawn again has a colour it did not have before")
		}
		out.Pix[i] = at
	}
	return out, nil
}

// changed gives the part of a frame that is not as in the one before, with
// the pixels in it that did not change left clear.
func (p paints) changed(now, was *image.Paletted) *image.Paletted {
	r := image.Rectangle{}
	w := now.Rect.Dx()
	for i, c := range now.Pix {
		if c != was.Pix[i] {
			r = r.Union(image.Rect(i%w, i/w, i%w+1, i/w+1))
		}
	}
	if r.Empty() {
		r = image.Rect(0, 0, 1, 1) // a frame has to hold something
	}
	out := image.NewPaletted(r, p.colours)
	draw.Draw(out, r, now, r.Min, draw.Src)
	clear := uint8(len(p.colours) - 1)
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			if at := out.PixOffset(x, y); now.Pix[y*w+x] == was.Pix[y*w+x] {
				out.Pix[at] = clear
			} else {
				out.Pix[at] = now.Pix[y*w+x]
			}
		}
	}
	return out
}

// gifDelays shares a clip's length out over n frames, in the whole 1/100 s
// a GIF counts in. Each frame ends where the clip's own time has it, so
// they add up to the whole length, to the nearest 1/100 s.
func gifDelays(length float64, n int) []int {
	total := math.Max(1, math.Round(length*100))
	out := make([]int, n)
	at := 0
	for i := range out {
		end := int(math.Round(total * float64(i+1) / float64(n)))
		out[i], at = end-at, end
	}
	return out
}

// loopGIF makes the GIF of n frames that last length seconds, over and
// over. frame gives each one, and is asked for all of them twice: once to
// pick the colours and once to draw.
func loopGIF(length float64, n int, frame func(i int) (*image.RGBA, error)) ([]byte, error) {
	seen := newTally()
	for i := range n {
		img, err := frame(i)
		if err != nil {
			return nil, err
		}
		seen.add(img)
	}
	p := seen.palette()
	anim := gif.GIF{Delay: gifDelays(length, n)}
	var was *image.Paletted
	for i := range n {
		img, err := frame(i)
		if err != nil {
			return nil, err
		}
		now, err := p.draw(img)
		if err != nil {
			return nil, err
		}
		if was == nil {
			anim.Image = append(anim.Image, now)
			anim.Config = image.Config{ColorModel: p.colours, Width: now.Rect.Dx(), Height: now.Rect.Dy()}
		} else {
			anim.Image = append(anim.Image, p.changed(now, was))
		}
		anim.Disposal = append(anim.Disposal, gif.DisposalNone)
		was = now
	}
	var b bytes.Buffer
	if err := gif.EncodeAll(&b, &anim); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}
