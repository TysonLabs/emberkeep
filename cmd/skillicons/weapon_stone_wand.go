package main

import "image/color"

// The Stone Wand's pictures (#469, docs/storyboards/stone-wand.md): bricks
// with golden mortar, always one short, and what each skill builds of them.
var _ = iconsOf("stone_wand",
	weaponIcon{Icon: Icon{"stone_wand_basic", "Brick", wandBrick}, tint: wandTint},
	weaponIcon{Icon: Icon{"up_you_go", "Up You Go", wandUpYouGo}, tint: wandTint},
	weaponIcon{Icon: Icon{"little_wall", "Little Wall", wandLittleWall}, tint: wandTint},
	weaponIcon{Icon: Icon{"stepping_stones", "Stepping Stones", wandSteppingStones}, tint: wandTint},
	weaponIcon{Icon: Icon{"stone_teeth", "Stone Teeth", wandStoneTeeth}, tint: wandTint},
	weaponIcon{Icon: Icon{"one_brick_short", "One Brick Short", wandOneBrickShort}, tint: wandTint},
)

// wandTint gives the steel of the palette the colours of brick, and its hollow
// the pale stone's.
var wandTint = map[uint8]color.NRGBA{
	steel:     {0xB0, 0x59, 0x3D, 255},
	steelLit:  {0xCF, 0x7B, 0x58, 255},
	steelDark: {0x86, 0x3E, 0x2B, 255},
	hollow:    {0xD6, 0xCB, 0xB6, 255},
}

// wandBricks draws rows of bricks with golden mortar in a turned frame, from
// (x0, y0) to (x1, y1), y going up, with row 0 at the bottom. gone says which are left out.
func wandBricks(c *canvas, cx, cy, lean, x0, y0, x1, y1, high, long float64, gone func(row, i int) bool) {
	at := turned(cx, cy, lean)
	pick := func(edge float64, col func(row, i int) uint8) func(x, y float64) (uint8, bool) {
		return func(x, y float64) (uint8, bool) {
			u, v := at(x, y)
			if u < x0-edge || u >= x1+edge || v < y0-edge || v >= y1+edge {
				return 0, false
			}
			u, v = min(max(u, x0), x1-0.01), min(max(v, y0), y1-0.01) // the ink goes round what is there
			row := int((v - y0) / high)
			off := 0.0
			if row%2 == 1 {
				off = long / 2
			}
			i := int((u - x0 + off) / long)
			if gone != nil && gone(row, i) {
				return 0, false
			}
			return col(row, i), true
		}
	}
	paint := func(col uint8, f func(x, y float64) (uint8, bool)) {
		c.fill(col, func(x, y float64) bool { got, ok := f(x, y); return ok && got == col })
	}
	paint(ink, pick(1.4, func(int, int) uint8 { return ink }))
	paint(gold, pick(0, func(int, int) uint8 { return gold }))
	for _, col := range []uint8{steel, steelLit, steelDark, hollow} {
		c.fill(col, func(x, y float64) bool {
			u, v := at(x, y)
			if u < x0 || u >= x1 || v < y0 || v >= y1 {
				return false
			}
			row := int((v - y0) / high)
			off := 0.0
			if row%2 == 1 {
				off = long / 2
			}
			i := int((u - x0 + off) / long)
			if gone != nil && gone(row, i) || (v-y0)-float64(row)*high > high-1.3 || (u-x0+off)-float64(i)*long < 1.3 && u-x0 > 1.3 {
				return false
			}
			return [4]uint8{steel, steelLit, hollow, steelDark}[(row*2+i*3)%4] == col
		})
	}
}

// Brick: one brick on its way, with gold behind it.
func wandBrick(c *canvas) {
	c.poly(gold, 2, 44, 20, 18, 31, 32)
	c.poly(cream, 9, 38, 21, 23, 27, 30)
	at := turned(30, 20, -28)
	for _, b := range []struct {
		w, h float64
		col  uint8
	}{{15.5, 9.5, ink}, {14, 8, steel}} {
		c.fill(b.col, func(x, y float64) bool {
			u, v := at(x, y)
			return u >= -b.w && u < b.w && v >= -b.h && v < b.h
		})
	}
	c.fill(steelLit, func(x, y float64) bool { u, v := at(x, y); return u >= -14 && u < 14 && v >= -8 && v < -4 })
	c.fill(steelDark, func(x, y float64) bool { u, v := at(x, y); return u >= -14 && u < 14 && v >= 5 && v < 8 })
	c.fill(gold, func(x, y float64) bool { u, v := at(x, y); return u >= -2 && u < 2 && v >= -8 && v < 8 })
}

// Up You Go: a pillar, and an arrow up.
func wandUpYouGo(c *canvas) {
	c.ellipse(24, 42, 19, 5, goldDark)
	c.ellipse(24, 42, 15, 3.2, gold)
	wandBricks(c, 24, 24, 0, -9, -18, 9, 4, 5.5, 9, nil)
	c.poly(ink, 24, 0, 36.5, 13, 29.5, 13, 29.5, 21, 18.5, 21, 18.5, 13, 11.5, 13)
	c.poly(gold, 24, 2.5, 33, 11.6, 28, 11.6, 28, 19.6, 20, 19.6, 20, 11.6, 15, 11.6)
	c.poly(cream, 24, 5, 28, 9.5, 24, 9.5, 24, 18, 21.5, 18, 21.5, 10, 19.5, 10)
}

// Little Wall: four rows, one brick short.
func wandLittleWall(c *canvas) {
	c.line(3, 42, 45, 42, 3, goldDark)
	wandBricks(c, 24, 24, 0, -20, -17, 20, 17, 8.5, 13.4, func(row, i int) bool { return row == 3 && i == 3 })
}

// Stepping Stones: four of them, each one higher.
func wandSteppingStones(c *canvas) {
	for i := range 4 {
		x, y := 2+11*float64(i), 36-9.5*float64(i)
		col := uint8(hollow)
		if i%2 == 1 {
			col = steelLit
		}
		c.rect(int(x)-1, int(y)-1, int(x)+11, int(y)+8, ink)
		c.rect(int(x), int(y), int(x)+10, int(y)+4, col)
		c.rect(int(x), int(y)+5, int(x)+10, int(y)+7, gold)
	}
}

// Stone Teeth: three blunt ones, small to big, on golden feet.
func wandStoneTeeth(c *canvas) {
	c.line(2, 44, 46, 44, 3, goldDark)
	for _, t := range [][3]int{{9, 13, 5}, {22, 22, 6}, {38, 33, 7}} {
		x, h, w := t[0], t[1], t[2]
		foot := 41
		c.rect(x-w-1, foot-h*6/10-1, x+w+1, foot+1, ink)
		c.rect(x-w+1, foot-h*9/10-1, x+w-1, foot-h*6/10, ink)
		c.rect(x-w+3, foot-h-1, x+w-3, foot-h*9/10, ink)
		c.rect(x-w, foot-h*6/10, x+w, foot, dust)
		c.rect(x-w+2, foot-h*9/10, x+w-2, foot-h*6/10-1, hollow)
		c.rect(x-w+4, foot-h, x+w-4, foot-h*9/10-1, cream)
		c.rect(x-w-1, foot-1, x+w+1, foot+2, gold)
	}
}

// One Brick Short: a tower that leans, and the brick that came out of it.
func wandOneBrickShort(c *canvas) {
	c.line(3, 45, 45, 45, 2.5, goldDark)
	wandBricks(c, 24, 25, 14, -8.5, -19, 8.5, 22, 5.86, 8.5, func(row, i int) bool { return row == 1 && i == 0 })
	c.rect(2, 33, 14, 41, ink)
	c.rect(3, 34, 13, 40, steelLit)
	c.rect(3, 38, 13, 40, steelDark)
	for i := range 3 {
		c.line(5+2*float64(i), 9+6*float64(i), 15+2*float64(i), 6+6*float64(i), 2.4, gold)
	}
}
