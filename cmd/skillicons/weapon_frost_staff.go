package main

import "math"

// The pictures of the Frost Staff's skills (#469): ice in white and pale
// mint, never the sky blue of a heal, with the library's cream and green.
var _ = iconsOf("frost_staff",
	weaponIcon{Icon: Icon{ID: "frost_staff_basic", Name: "Ice Shard", draw: iceShardIcon}},
	weaponIcon{Icon: Icon{ID: "frost_path", Name: "Frost Path", draw: frostPathIcon}},
	weaponIcon{Icon: Icon{ID: "cold_snap", Name: "Cold Snap", draw: coldSnapIcon}},
	weaponIcon{Icon: Icon{ID: "shush", Name: "Shush!", draw: shushIcon}},
	weaponIcon{Icon: Icon{ID: "snow_globe", Name: "Snow Globe", draw: snowGlobeIcon}},
	weaponIcon{Icon: Icon{ID: "overdue", Name: "Overdue", draw: overdueIcon}},
)

// flakeIcon draws a six-armed flake.
func flakeIcon(c *canvas, x, y, r, w float64, col uint8) {
	for a := 30.0; a < 390; a += 60 {
		px, py := polar(x, y, r, a)
		c.line(x, y, px, py, w, col)
		bx, by := polar(x, y, r*0.58, a)
		for _, s := range []float64{-55, 55} {
			qx, qy := polar(bx, by, r*0.34, a+s)
			c.line(bx, by, qx, qy, w*0.8, col)
		}
	}
}

// A long six-sided spike that flies to the upper right, and its splinters.
func iceShardIcon(c *canvas) {
	c.poly(icePale, 6, 38, 14, 24, 43, 5, 25, 34, 11, 43)
	c.poly(white, 14, 24, 43, 5, 18, 32, 6, 38)
	c.poly(iceDeep, 11, 43, 18, 32, 43, 5, 25, 34)
	c.line(18, 32, 43, 5, 1.4, white)
	for _, p := range [][2]float64{{7, 20}, {27, 42}, {5, 29}} {
		c.poly(white, p[0], p[1], p[0]+5, p[1]-5, p[0]+3, p[1]+1)
	}
}

// A road of plates that runs away from you, and two marks of speed on it.
func frostPathIcon(c *canvas) {
	c.poly(gold, 2, 46, 17, 4, 31, 4, 46, 46)
	c.poly(iceDeep, 5, 46, 18.5, 5, 29.5, 5, 43, 46)
	for _, p := range [][4]float64{{14, 39, 8, 5}, {33, 39, 8, 5}, {24, 30, 6.4, 4}, {17, 22, 4.6, 3}, {30, 22, 4.6, 3}, {24, 15, 3.8, 2.4}, {24, 8, 3, 1.6}} {
		c.poly(white, p[0]-p[2], p[1], p[0]-p[2]/2, p[1]-p[3], p[0]+p[2]/2, p[1]-p[3], p[0]+p[2], p[1], p[0]+p[2]/2, p[1]+p[3], p[0]-p[2]/2, p[1]+p[3])
		c.poly(icePale, p[0]-p[2]+2, p[1], p[0]-p[2]/2+1, p[1]-p[3]+1.4, p[0]+p[2]/2-1, p[1]-p[3]+1.4, p[0]+p[2]-2, p[1], p[0]+p[2]/2-1, p[1]+p[3]-1.4, p[0]-p[2]/2+1, p[1]+p[3]-1.4)
	}
	for _, y := range []float64{25, 35} { // friends slide
		c.line(17, y+4, 24, y-3, 3, gold)
		c.line(24, y-3, 31, y+4, 3, gold)
	}
}

// Ice that leaps out all round, seen from above, and a flake in its middle.
func coldSnapIcon(c *canvas) {
	for i := range 12 {
		a := float64(i) * 30
		r := 22.0
		if i%2 == 1 {
			r = 17
		}
		x, y := polar(24, 24, r, a)
		p, q := polar(24, 24, 11, a-13)
		u, v := polar(24, 24, 11, a+13)
		c.poly([]uint8{white, icePale}[i%2], x, y, p, q, u, v)
	}
	c.disc(24, 24, 13, gold)
	c.disc(24, 24, 11.4, iceDeep)
	flakeIcon(c, 24, 24, 10, 2, white)
}

// A finger before a mouth of ice, and rings that stop.
func shushIcon(c *canvas) {
	for i, r := range []float64{22, 17} {
		c.band(17, 24, r, r, 2.6, 315, 45, []uint8{icePale, white}[i])
	}
	c.disc(17, 25, 12, cream)
	c.disc(10.6, 21, 1.9, ink)
	c.disc(23.4, 21, 1.9, ink)
	c.ellipse(17, 30, 3.4, 2, ink)
	c.line(17, 22.6, 17, 43, 5.6, ink)
	c.line(17, 23, 17, 43, 4, goldLight)
	c.line(12, 41, 22, 41, 6, goldLight)
	flakeIcon(c, 41, 10, 5.6, 1.6, white)
}

// A globe with a fir in it and snow coming down, on a foot of gold.
func snowGlobeIcon(c *canvas) {
	c.poly(goldDark, 9, 45, 39, 45, 35, 36, 13, 36)
	c.poly(gold, 11, 42, 37, 42, 35, 36, 13, 36)
	c.disc(24, 21, 18, white)
	c.disc(24, 21, 16, iceDeep)
	c.fill(white, func(x, y float64) bool {
		return math.Hypot(x-24, y-21) < 16 && y > 30-1.5*math.Cos((x-24)/6)
	})
	for i := range 3 {
		y, w := 12+float64(i)*6, 4+float64(i)*2
		c.poly(bookEdge, 24, y-4, 24+w, y+5, 24-w, y+5)
	}
	for _, p := range [][2]float64{{13, 17}, {17, 10}, {30, 9}, {35, 17}, {33, 25}, {14, 26}, {24, 7}} {
		c.disc(p[0], p[1], 1.4, white)
	}
	c.band(24, 21, 13.4, 13.4, 1.8, 200, 250, white)
}

// A date stamp that comes down on a page: three marks, one crossed off.
func overdueIcon(c *canvas) {
	c.poly(cream, 5, 33, 43, 33, 46, 46, 2, 46)
	c.line(8, 37, 14, 37, 1.2, pageLine)
	c.line(34, 37, 41, 37, 1.2, pageLine)
	c.line(6, 42, 13, 42, 1.2, pageLine)
	c.line(35, 42, 43, 42, 1.2, pageLine)
	c.rect(14, 28, 34, 40, white)
	c.rect(15, 32, 33, 40, icePale)
	c.disc(24, 7, 5.4, woodLit)
	c.line(24, 10, 24, 20, 5, wood)
	c.rect(12, 18, 36, 30, bookEdge)
	c.rect(12, 18, 36, 20, gold)
	for i := range 3 {
		c.disc(17.5+float64(i)*6.5, 24.6, 2.4, []uint8{white, white, iceDeep}[i])
	}
	for _, s := range []float64{-1, 1} { // splinters
		c.poly(white, 24+s*13, 31, 24+s*21, 26, 24+s*15, 34)
	}
}
