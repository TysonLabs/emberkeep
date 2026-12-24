package main

import (
	"image"
	"math"
)

// Size is an icon's width and height in pixels, as a slot's icon on the
// fighting bar has (docs/ui.md, "Icons").
const Size = 48

// icon is the picture of one kind of step: the id a quest file gives.
type icon struct {
	id   string
	draw func(c *canvas)
}

var icons []icon

func pic(id string, draw func(c *canvas)) { icons = append(icons, icon{id, draw}) }

// canvas is an icon being drawn, as in cmd/skillicons, in this command's
// colours: a clear ground, and a dark outline put round everything at the
// end.
type canvas [Size][Size]col

func (ic icon) picture() *image.NRGBA {
	var c canvas
	ic.draw(&c)
	c.outline()
	img := image.NewNRGBA(image.Rect(0, 0, Size, Size))
	for y := range Size {
		for x := range Size {
			img.SetNRGBA(x, y, c[y][x].rgba())
		}
	}
	return img
}

func (c *canvas) fill(k col, inside func(x, y float64) bool) {
	for y := range Size {
		for x := range Size {
			if inside(float64(x)+0.5, float64(y)+0.5) {
				c[y][x] = k
			}
		}
	}
}

func (c *canvas) px(x, y int, k col) {
	if x >= 0 && y >= 0 && x < Size && y < Size {
		c[y][x] = k
	}
}

func (c *canvas) oval(cx, cy, rx, ry float64, k col) {
	c.fill(k, func(x, y float64) bool { return sq((x-cx)/rx)+sq((y-cy)/ry) <= 1 })
}

func (c *canvas) disc(cx, cy, r float64, k col) { c.oval(cx, cy, r, r, k) }

// arc is a circle's edge t thick, from angle a0 to a1 in degrees clockwise
// from the right; the whole edge when they are the same.
func (c *canvas) arc(cx, cy, r, t, a0, a1 float64, k col) {
	norm := func(v float64) float64 { return math.Mod(math.Mod(v, 360)+360, 360) }
	c.fill(k, func(x, y float64) bool {
		d := math.Hypot(x-cx, y-cy)
		a := math.Atan2(y-cy, x-cx) * 180 / math.Pi
		return d <= r && d > r-t && (a0 == a1 || norm(a-a0) <= norm(a1-a0))
	})
}

func (c *canvas) line(x0, y0, x1, y1, w float64, k col) {
	dx, dy := x1-x0, y1-y0
	l := dx*dx + dy*dy
	c.fill(k, func(x, y float64) bool {
		t := 0.0
		if l > 0 {
			t = math.Max(0, math.Min(1, ((x-x0)*dx+(y-y0)*dy)/l))
		}
		return math.Hypot(x0+t*dx-x, y0+t*dy-y) <= w/2
	})
}

func (c *canvas) poly(k col, p ...float64) {
	n := len(p) / 2
	c.fill(k, func(x, y float64) bool {
		in := false
		for i, j := 0, n-1; i < n; j, i = i, i+1 {
			xi, yi, xj, yj := p[2*i], p[2*i+1], p[2*j], p[2*j+1]
			if (yi > y) != (yj > y) && x < (xj-xi)*(y-yi)/(yj-yi)+xi {
				in = !in
			}
		}
		return in
	})
}

// rect fills from (x0, y0) to (x1, y1), which is not in it.
func (c *canvas) rect(x0, y0, x1, y1 int, k col) {
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			c.px(x, y, k)
		}
	}
}

// stamp puts a little picture, its upper left corner at (x, y), each dot k
// pixels wide.
func (c *canvas) stamp(x, y, k int, p []string) {
	for r, row := range p {
		for i := range len(row) {
			if q := letters[row[i]]; q != none {
				c.rect(x+i*k, y+r*k, x+(i+1)*k, y+(r+1)*k, q)
			}
		}
	}
}

// sparkle is a four-point twinkle, n from the middle to each point.
func (c *canvas) sparkle(x, y, n int) {
	for i := -n; i <= n; i++ {
		c.px(x+i, y, cream)
		c.px(x, y+i, cream)
	}
	c.px(x, y, white)
}

// rim puts a dark line round what is drawn now, so what comes next stands
// out from it.
func (c *canvas) rim() { c.outline() }

func (c *canvas) outline() {
	src := *c
	for y := range Size {
		for x := range Size {
			if src[y][x] != none {
				continue
			}
			for _, d := range [][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}, {-1, -1}, {1, -1}, {-1, 1}, {1, 1}} {
				if p, q := x+d[0], y+d[1]; p >= 0 && q >= 0 && p < Size && q < Size && src[q][p] != none && src[q][p] != ink {
					c[y][x] = ink
					break
				}
			}
		}
	}
}

// over draws on a clean canvas, puts a dark line round it, and lays it on
// this one.
func (c *canvas) over(draw func(c *canvas)) {
	var o canvas
	draw(&o)
	o.outline()
	for y := range Size {
		for x := range Size {
			if o[y][x] != none {
				c[y][x] = o[y][x]
			}
		}
	}
}
