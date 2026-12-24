package main

import "math"

// What the icons are made of. A giant is cream and gold, as in the world;
// a keeper has a teal coat.

// eyes are two eyes g apart about (x, y): open, shut (a smile), up, or wide.
func (c *canvas) eyes(x, y, g int, how string) {
	for _, e := range []int{x - g, x + g} {
		switch how {
		case "shut":
			c.rect(e-2, y, e+2, y+1, ink)
			c.px(e-2, y+1, ink)
			c.px(e+1, y+1, ink)
		case "asleep":
			c.rect(e-2, y+1, e+2, y+2, ink)
			c.px(e-3, y, ink)
			c.px(e+2, y, ink)
		case "wide":
			c.disc(float64(e), float64(y)+0.5, 3.2, white)
			c.rect(e-1, y-1, e+1, y+2, ink)
		case "up":
			c.rect(e-2, y-2, e+2, y+2, white)
			c.rect(e-1, y-2, e+1, y, ink)
		default:
			c.rect(e-1, y-1, e+1, y+2, ink)
		}
	}
}

func (c *canvas) mouth(x, y int, how string) {
	switch how {
	case "smile":
		c.rect(x-3, y, x+3, y+1, ink)
		c.px(x-4, y-1, ink)
		c.px(x+3, y-1, ink)
	case "grin":
		c.rect(x-4, y-1, x+4, y+1, ink)
		c.rect(x-3, y+1, x+3, y+2, ink)
		c.rect(x-3, y-1, x+3, y, white)
	case "oh":
		c.oval(float64(x), float64(y)+0.5, 2, 2.6, ink)
	case "sad":
		c.rect(x-3, y, x+3, y+1, ink)
		c.px(x-4, y+1, ink)
		c.px(x+3, y+1, ink)
	case "flat":
		c.rect(x-3, y, x+3, y+1, ink)
	}
}

func (c *canvas) cheeks(x, y, g int) {
	for _, e := range []int{x - g, x + g} {
		c.rect(e-1, y, e+2, y+2, pink)
	}
}

// bust is head and shoulders, the head's middle at (24, y).
func (c *canvas) bust(y float64, skin, coat col) {
	c.fill(coat, func(x, v float64) bool { return v > y+10 && sq((x-24)/19)+sq((v-48)/(38-y+2)) <= 1.02 })
	c.oval(24, y, 11.5, 11.5, skin)
	c.cheeks(24, int(y)+3, 8)
}

// smallPerson stands with its feet at (x, y), 17 high.
func (c *canvas) smallPerson(x, y int, coat, hat col) {
	c.rect(x-3, y-4, x-1, y, woodDk)
	c.rect(x+1, y-4, x+3, y, woodDk)
	c.rect(x-3, y-10, x+3, y-3, coat)
	c.rect(x-3, y-15, x+3, y-10, furLt)
	c.rect(x-4, y-16, x+4, y-14, hat)
	c.rect(x-2, y-18, x+2, y-16, hat)
	c.px(x-2, y-13, ink)
	c.px(x+1, y-13, ink)
}

func (c *canvas) keeper(x, y int) { c.smallPerson(x, y, teal, red) }

// pip is the little flame with a face.
func (c *canvas) pip(x, y float64, r float64) {
	c.fill(gold, func(a, b float64) bool {
		if b > y {
			return math.Hypot(a-x, b-y) <= r
		}
		t := (y - b) / (r * 2)
		return t < 1 && math.Abs(a-x) < r*sqrt(1-t*t*0.9)*(1-t*0.7)
	})
	c.oval(x, y+r*0.2, r*0.72, r*0.7, goldLt)
	c.eyes(int(x), int(y), max(2, int(r*0.35)), "open")
	c.mouth(int(x), int(y+r*0.5), "smile")
}

func (c *canvas) arrow(x, y int, dir string, k col) {
	p := []string{"...y..", "...yy.", "yyyyyy", "yyyyyy", "...yy.", "...y.."}
	q := make([]string, 6)
	for r := range 6 {
		row := make([]byte, 6)
		for i := range 6 {
			switch dir {
			case "right":
				row[i] = p[r][i]
			case "left":
				row[i] = p[r][5-i]
			case "up":
				row[i] = p[i][5-r]
			case "down":
				row[i] = p[i][r]
			}
		}
		q[r] = string(row)
	}
	for r := range 6 {
		for i := range 6 {
			if q[r][i] != '.' {
				c.rect(x+i*2, y+r*2, x+i*2+2, y+r*2+2, k)
			}
		}
	}
}

func (c *canvas) starAt(x, y, r float64, k col) {
	c.fill(k, func(a, b float64) bool { return inStar(a-x, y-b, r) })
}

// zed is one z of sleep.
func (c *canvas) zed(x, y, k int) {
	c.stamp(x, y, k, []string{"VVVV", "..V.", ".V..", "VVVV"})
}

func (c *canvas) steam(x, y int) {
	for i, d := range []int{0, 1, 1, 0, 0, -1, -1, 0} {
		c.rect(x+d, y+i, x+d+2, y+i+1, violetLt)
	}
}

// wall is a wall of stones from (x0, y0) to (x1, y1).
func (c *canvas) wall(x0, y0, x1, y1 int, k, line col) {
	c.rect(x0, y0, x1, y1, k)
	for r := 0; y0+r*8 < y1; r++ {
		y := y0 + r*8
		c.rect(x0, min(y+7, y1-1), x1, min(y+8, y1), line)
		for x := x0 + 5 + r%2*6; x < x1; x += 12 {
			c.rect(x, y, x+1, min(y+7, y1), line)
		}
	}
}

// panel is a round-cornered ground.
func (c *canvas) panel(x0, y0, x1, y1 int, k col) {
	c.rect(x0+2, y0, x1-2, y1, k)
	c.rect(x0+1, y0+1, x1-1, y1-1, k)
	c.rect(x0, y0+2, x1, y1-2, k)
}

// sheetOf is a page with a folded corner.
func (c *canvas) sheetOf(x0, y0, x1, y1 int) {
	c.rect(x0, y0, x1, y1, paper)
	c.rect(x0, y1-2, x1, y1, paperDk)
	c.rect(x1-6, y0, x1, y0+6, none)
	c.poly(paperDk, float64(x1-6), float64(y0), float64(x1), float64(y0+6), float64(x1-6), float64(y0+6))
}

func (c *canvas) scarf(x0, y0, x1, y1 int) {
	c.rect(x0, y0, x1, y1, redLt)
	for x := x0 + 3; x < x1; x += 6 {
		c.rect(x, y0, min(x+3, x1), y1, cream)
	}
}

// hut is a small house with its door on (x, y), the middle of its foot.
func (c *canvas) roof(x0, x1, y0, y1 int, k col) {
	m := float64(x0+x1) / 2
	c.poly(k, float64(x0), float64(y1), m, float64(y0), float64(x1), float64(y1))
}

func (c *canvas) bigEgg(x, y, rx, ry float64) {
	c.fill(goldLt, func(a, b float64) bool {
		h := ry
		if b < y {
			h = ry * 1.35
		}
		return sq((a-x)/rx)+sq((b-y)/h) <= 1
	})
	for i, p := range [][2]float64{{-0.5, -0.5}, {0.3, -0.8}, {0.45, -0.1}, {-0.2, 0.1}, {-0.6, 0.35}, {0.2, 0.55}} {
		c.disc(x+p[0]*rx, y+p[1]*ry, 1.2+float64(i%2)*0.6, gold)
	}
}
