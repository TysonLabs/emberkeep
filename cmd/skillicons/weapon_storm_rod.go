package main

import "math"

// The pictures of the Storm Rod's skills (#469): lightning is one bold
// zigzag of lilac white with a dark violet edge, from star to star.
var _ = iconsOf("storm_rod",
	weaponIcon{Icon: Icon{ID: "storm_rod_basic", Name: "Spark", draw: sparkIcon}},
	weaponIcon{Icon: Icon{ID: "leapfrog", Name: "Leapfrog", draw: leapfrogIcon}},
	weaponIcon{Icon: Icon{ID: "blink", Name: "Blink", draw: blinkIcon}},
	weaponIcon{Icon: Icon{ID: "static_socks", Name: "Static Socks", draw: staticSocksIcon}},
	weaponIcon{Icon: Icon{ID: "weather_vane", Name: "Weather Vane", draw: weatherVaneIcon}},
	weaponIcon{Icon: Icon{ID: "join_the_stars", Name: "Join the Stars", draw: joinTheStarsIcon}},
)

var (
	boltLit  = addColour(0xF4, 0xEC, 0xFF)
	boltMid  = addColour(0xC4, 0xA6, 0xF4)
	boltEdge = addColour(0x6C, 0x4F, 0xB4)
	night    = addColour(0x3E, 0x3A, 0x6C)
	nightLit = addColour(0x5E, 0x58, 0xA2)
	frogDark = addColour(0x4A, 0x3E, 0x8C)
)

// zigzag draws lightning through some points: its edge first, then its core.
func (c *canvas) zigzag(w float64, pts ...float64) {
	for i, col := range []uint8{boltEdge, boltLit} {
		for j := 0; j+3 < len(pts); j += 2 {
			c.line(pts[j], pts[j+1], pts[j+2], pts[j+3], w+3-3*float64(i), col)
		}
	}
}

// starIcon draws a five-pointed star with a violet edge.
func (c *canvas) starIcon(x, y, r, turn float64) {
	for i, col := range []uint8{boltEdge, boltLit} {
		var pts []float64
		q := r - 2.2*float64(i)
		for j := range 10 {
			d := q
			if j%2 == 1 {
				d = q * 0.48
			}
			px, py := polar(x, y, d, float64(j)*36-90+turn)
			pts = append(pts, px, py)
		}
		c.poly(col, pts...)
	}
}

// A poke: one short bolt off the tip of a finger, and the little zap.
func sparkIcon(c *canvas) {
	c.line(3, 45, 17, 31, 8, cream)
	c.line(3, 45, 16, 32, 4, goldLight)
	c.zigzag(3.6, 18, 29, 27, 27, 25, 19, 35, 14)
	c.starIcon(36, 12, 11, 8)
	for _, p := range [][2]float64{{22, 9}, {43, 29}, {32, 34}} {
		c.disc(p[0], p[1], 1.8, boltMid)
	}
}

// A frog in the middle of its leap, over three hops of lightning.
func leapfrogIcon(c *canvas) {
	c.zigzag(3, 2, 42, 8, 32, 12, 37, 18, 43, 25, 33, 29, 38, 34, 43, 40, 31, 46, 34)
	c.line(20, 21, 8, 26, 4.4, frogDark) // the back leg
	c.line(8, 26, 4, 20, 3.4, frogDark)
	c.line(30, 21, 40, 26, 3.4, frogDark)
	c.ellipse(24, 17, 13, 8, nightLit)
	c.ellipse(24, 20, 9, 4, boltMid)
	for _, x := range []float64{27, 36} {
		c.disc(x, 8, 4.4, nightLit)
		c.disc(x, 7.6, 3, white)
		c.disc(x+0.8, 7.8, 1.5, ink)
	}
	c.line(28, 15.5, 36, 14, 1.4, ink)
	c.disc(15, 15, 1.6, boltLit)
	c.disc(20, 12, 1.2, boltLit)
}

// Gone, and there: an empty outline, a line, and a keeper of light.
func blinkIcon(c *canvas) {
	for i := range 7 { // the dashes of who was there
		a := float64(i) * 360 / 7
		c.band(10, 14, 6, 6, 2.2, a, a+30, boltMid)
	}
	for _, p := range [][4]float64{{5, 24, 5, 29}, {15, 24, 15, 29}, {5, 34, 6, 39}, {15, 34, 14, 39}} {
		c.line(p[0], p[1], p[2], p[3], 2.2, boltMid)
	}
	for i := range 3 {
		y := 18 + float64(i)*8
		c.line(18, y, 28, y, 2.4, boltLit)
	}
	c.disc(37, 13, 6.6, boltLit)
	c.poly(nightLit, 30, 21, 44, 21, 46, 36, 28, 36)
	c.line(33, 36, 32, 44, 4.6, night)
	c.line(41, 36, 42, 44, 4.6, night)
	c.line(31, 23, 25, 14, 3.6, nightLit)
	c.line(43, 23, 46.5, 14, 3.6, nightLit)
	c.starIcon(37, 28, 6, 0)
}

// Two woolly socks that shuffle, with stars that crackle off them.
func staticSocksIcon(c *canvas) {
	sock := func(x, y float64) {
		c.rect(int(x), int(y), int(x)+10, int(y)+17, nightLit)
		c.ellipse(x+9, y+18, 10, 5, nightLit)
		c.rect(int(x)-1, int(y), int(x)+11, int(y)+5, cream)
		c.rect(int(x), int(y)+8, int(x)+10, int(y)+11, gold)
		c.disc(x+17, y+18, 4, gold)
	}
	sock(20, 12)
	sock(5, 19)
	c.zigzag(2.4, 24, 45, 29, 40, 33, 45, 39, 39, 46, 42)
	c.starIcon(41, 8, 6.5, 10)
	c.starIcon(10, 8, 5.6, -8)
	c.starIcon(43, 25, 4.6, 0)
}

// The planted rod with its arrow, and the bolt that goes where it points.
func weatherVaneIcon(c *canvas) {
	c.line(17, 46, 17, 22, 6, night)
	c.line(15.6, 46, 15.6, 22, 2, nightLit)
	c.rect(12, 28, 22, 31, gold)
	c.ellipse(17, 45, 10, 2.6, goldDark)
	c.band(17, 14, 9.5, 9.5, 2.8, -50, 230, gold)
	c.line(2, 20, 28, 20, 2.8, goldLight)
	c.poly(goldLight, 27, 14.5, 36, 20, 27, 25.5)
	c.poly(goldLight, 1, 15, 7, 20, 1, 25)
	c.starIcon(17, 12, 9, 0)
	c.zigzag(3.4, 33, 23, 41, 27, 35, 34, 44, 44)
}

// Three stars and the lines between them, with the light inside.
func joinTheStarsIcon(c *canvas) {
	pts := [3][2]float64{{24, 9}, {40, 38}, {8, 38}}
	c.poly(nightLit, 24, 9, 40, 38, 8, 38)
	for i, p := range pts {
		q := pts[(i+1)%3]
		mx, my := (p[0]+q[0])/2, (p[1]+q[1])/2
		dx, dy := q[0]-p[0], q[1]-p[1]
		l := math.Hypot(dx, dy)
		nx, ny := -dy/l*3, dx/l*3
		c.zigzag(2.4, p[0], p[1], mx+nx, my+ny, mx-nx, my-ny, q[0], q[1])
	}
	for i, p := range pts {
		c.starIcon(p[0], p[1], 9, float64(i)*12-10)
	}
	c.disc(24, 29, 3.4, goldLight)
}
