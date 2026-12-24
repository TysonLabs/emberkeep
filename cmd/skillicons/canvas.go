package main

import (
	"image"
	"image/color"
	"math"
)

// Size is an icon's width and height in pixels: a fighting-bar slot's icon.
const Size = 48

// The palette of the approved slot icons (cmd/emberkeep/art), and the few
// colours the new skills add: vine greens, smoke violets and dust. Fire is
// drawn in the player's golds: orange and red are the enemies' danger
// colours (docs/ui.md), never a keeper's skill.
var palette = []color.NRGBA{
	clear:     {},
	ink:       {0x14, 0x11, 0x0F, 0xFF}, // the outline
	gold:      {0xD9, 0xA4, 0x41, 0xFF},
	goldDark:  {0xA8, 0x78, 0x2A, 0xFF},
	goldLight: {0xF6, 0xD9, 0x8A, 0xFF},
	cream:     {0xFF, 0xF4, 0xDC, 0xFF},
	white:     {0xFF, 0xFD, 0xF5, 0xFF},
	steel:     {0xC9, 0xCD, 0xD3, 0xFF},
	steelDark: {0x8E, 0x94, 0x9C, 0xFF},
	steelLit:  {0xEE, 0xF1, 0xF4, 0xFF},
	blue:      {0x3E, 0x5F, 0x8A, 0xFF},
	blueDark:  {0x2E, 0x4A, 0x70, 0xFF},
	amber:     {0xFF, 0xD2, 0x7A, 0xFF},
	wood:      {0x5C, 0x38, 0x1F, 0xFF},
	woodLit:   {0xA0, 0x6C, 0x42, 0xFF},
	sky:       {0x58, 0xC4, 0xFF, 0xFF},
	skyDark:   {0x2B, 0x7B, 0xB9, 0xFF},
	skyLight:  {0xAE, 0xE4, 0xFF, 0xFF},
	leaf:      {0x6F, 0xB0, 0x4A, 0xFF},
	leafDark:  {0x3C, 0x6E, 0x33, 0xFF},
	leafLight: {0xB4, 0xDE, 0x78, 0xFF},
	smoke:     {0x9A, 0x8F, 0xB8, 0xFF},
	smokeDark: {0x6A, 0x60, 0x8A, 0xFF},
	smokeLit:  {0xCF, 0xC8, 0xE6, 0xFF},
	dust:      {0xC8, 0xB0, 0x8A, 0xFF},
	dustLit:   {0xE8, 0xD8, 0xB8, 0xFF},
}

const (
	clear = iota
	ink
	gold
	goldDark
	goldLight
	cream
	white
	steel
	steelDark
	steelLit
	blue
	blueDark
	amber
	wood
	woodLit
	sky
	skyDark
	skyLight
	leaf
	leafDark
	leafLight
	smoke
	smokeDark
	smokeLit
	dust
	dustLit
)

// canvas is an icon being drawn: a palette index for each pixel, 0 clear.
type canvas [Size][Size]uint8

// fill sets every pixel whose centre is inside.
func (c *canvas) fill(col uint8, inside func(x, y float64) bool) {
	// A hair off the middle of the pixel: an edge drawn right through it is
	// else on one side or the other as the processor rounds.
	const hairX, hairY = 1.0e-6, 1.7e-6
	for py := 0; py < Size; py++ {
		for px := 0; px < Size; px++ {
			if inside(float64(px)+0.5+hairX, float64(py)+0.5+hairY) {
				c[py][px] = col
			}
		}
	}
}

func (c *canvas) px(x, y int, col uint8) {
	if x >= 0 && y >= 0 && x < Size && y < Size {
		c[y][x] = col
	}
}

func (c *canvas) disc(cx, cy, r float64, col uint8) {
	c.ellipse(cx, cy, r, r, col)
}

func (c *canvas) ellipse(cx, cy, rx, ry float64, col uint8) {
	c.fill(col, func(x, y float64) bool {
		dx, dy := (x-cx)/rx, (y-cy)/ry
		return dx*dx+dy*dy <= 1
	})
}

// band is an ellipse's edge t pixels thick, from angle a0 to a1 in degrees
// (0 to the right, 90 down), or the whole edge when a0 == a1.
func (c *canvas) band(cx, cy, rx, ry, t, a0, a1 float64, col uint8) {
	c.fill(col, func(x, y float64) bool {
		dx, dy := (x-cx)/rx, (y-cy)/ry
		ix, iy := (x-cx)/(rx-t), (y-cy)/(ry-t)
		if dx*dx+dy*dy > 1 || ix*ix+iy*iy < 1 {
			return false
		}
		return within(math.Atan2(y-cy, x-cx)*180/math.Pi, a0, a1)
	})
}

// within says whether angle a (degrees) is on the way from a0 to a1,
// turning clockwise on screen; a0 == a1 is the whole turn.
func within(a, a0, a1 float64) bool {
	if a0 == a1 {
		return true
	}
	norm := func(v float64) float64 { return math.Mod(math.Mod(v, 360)+360, 360) }
	return norm(a-a0) <= norm(a1-a0)
}

// line is a stroke w pixels wide from (x0, y0) to (x1, y1), round ends.
func (c *canvas) line(x0, y0, x1, y1, w float64, col uint8) {
	c.fill(col, func(x, y float64) bool {
		return segDist(x, y, x0, y0, x1, y1) <= w/2
	})
}

func segDist(x, y, x0, y0, x1, y1 float64) float64 {
	dx, dy := x1-x0, y1-y0
	t := 0.0
	if l := dx*dx + dy*dy; l > 0 {
		t = math.Max(0, math.Min(1, ((x-x0)*dx+(y-y0)*dy)/l))
	}
	ex, ey := x0+t*dx-x, y0+t*dy-y
	return math.Hypot(ex, ey)
}

// poly fills a polygon given as x, y pairs.
func (c *canvas) poly(col uint8, pts ...float64) {
	c.fill(col, func(x, y float64) bool {
		in := false
		n := len(pts) / 2
		for i, j := 0, n-1; i < n; j, i = i, i+1 {
			xi, yi, xj, yj := pts[2*i], pts[2*i+1], pts[2*j], pts[2*j+1]
			if (yi > y) != (yj > y) && x < (xj-xi)*(y-yi)/(yj-yi)+xi {
				in = !in
			}
		}
		return in
	})
}

func (c *canvas) rect(x0, y0, x1, y1 int, col uint8) {
	for y := y0; y <= y1; y++ {
		for x := x0; x <= x1; x++ {
			c.px(x, y, col)
		}
	}
}

// sparkle is the small four-point twinkle of the approved icons: a cream
// cross with a white heart, n pixels from the middle to each point.
func (c *canvas) sparkle(x, y, n int) {
	for i := -n; i <= n; i++ {
		c.px(x+i, y, cream)
		c.px(x, y+i, cream)
	}
	c.px(x, y, white)
}

// flame is a tongue of fire standing on (x, y), h high and w wide: an
// outer colour, then lighter inner layers.
func (c *canvas) flame(x, y, w, h float64, outer, mid, core uint8) {
	tongue := func(s float64, col uint8) {
		hw, hh := w*s/2, h*s
		c.poly(col, x-hw, y, x-hw*0.8, y-hh*0.45, x-hw*0.2, y-hh*0.8, x, y-hh, x+hw*0.35, y-hh*0.7, x+hw*0.9, y-hh*0.4, x+hw, y)
		c.ellipse(x, y-hw*0.15, hw, hw*0.55, col)
	}
	tongue(1, outer)
	tongue(0.66, mid)
	tongue(0.33, core)
}

// arrowHead is a tip at (x, y) pointing along (dx, dy).
func (c *canvas) arrowHead(x, y, dx, dy, size float64, col uint8) {
	l := math.Hypot(dx, dy)
	dx, dy = dx/l, dy/l
	bx, by := x-dx*size, y-dy*size
	nx, ny := -dy*size*0.55, dx*size*0.55
	c.poly(col, x, y, bx+nx, by+ny, bx-nx, by-ny)
}

// outline puts the dark edge round everything drawn, on every clear pixel
// next to a coloured one (the eight neighbours), as the approved icons have.
func (c *canvas) outline() {
	src := *c
	for y := 0; y < Size; y++ {
		for x := 0; x < Size; x++ {
			if src[y][x] != clear {
				continue
			}
		near:
			for dy := -1; dy <= 1; dy++ {
				for dx := -1; dx <= 1; dx++ {
					nx, ny := x+dx, y+dy
					if nx >= 0 && ny >= 0 && nx < Size && ny < Size && src[ny][nx] != clear && src[ny][nx] != ink {
						c[y][x] = ink
						break near
					}
				}
			}
		}
	}
}

// image gives the picture with a clear background.
func (c *canvas) image() *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, Size, Size))
	for y := 0; y < Size; y++ {
		for x := 0; x < Size; x++ {
			img.SetNRGBA(x, y, palette[c[y][x]])
		}
	}
	return img
}

func sqrt(v float64) float64 { return math.Sqrt(v) }

// polar is the point r from (x, y) at angle a degrees.
func polar(x, y, r, a float64) (float64, float64) {
	s, co := math.Sincos(a * math.Pi / 180)
	return x + co*r, y + s*r
}
