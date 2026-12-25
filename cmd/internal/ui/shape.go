package ui

import (
	"image/color"
	"strconv"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Shape draws a filled shape round a middle, for example a rarity's badge.
// Its corners go round anticlockwise as they are seen, X to the right and Y
// up, and size is how far 1 is, in design units. Every corner must be in
// sight of the middle.
func (k *Kit) Shape(x, y, size float32, corners [][2]float64, c color.RGBA) {
	p := func(at [2]float64) rl.Vector2 {
		return rl.NewVector2(k.px(x+size*float32(at[0])), k.px(y-size*float32(at[1])))
	}
	for i := range corners {
		rl.DrawTriangle(p([2]float64{}), p(corners[i]), p(corners[(i+1)%len(corners)]), c)
	}
}

// Change draws how a number changes, from x to the right: an arrow up in
// Better or down in Worse, and the number with its sign. No change draws
// nothing: that is what it means.
func (k *Kit) Change(x, y float32, by int) {
	if by == 0 {
		return
	}
	up, down := [][2]float64{{0, 1}, {-1, -0.7}, {1, -0.7}}, [][2]float64{{0, -1}, {1, 0.7}, {-1, 0.7}}
	arrow, ink := up, Better
	if by < 0 {
		arrow, ink = down, Worse
	}
	k.Shape(x+6, y+float32(Heading)/2+1, 6, arrow, ink)
	k.Label(x+18, y, Signed(by), Heading, Strong, ink)
}

// Signed gives a change with its sign: +3, −6. The minus is as wide as the
// plus.
func Signed(by int) string {
	if by < 0 {
		return "−" + strconv.Itoa(-by)
	}
	return "+" + strconv.Itoa(by)
}
