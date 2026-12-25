package ui

import (
	"image/color"
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Parts inside a panel (#542): a box whose corners fit in a panel's, and
// the hairlines that divide a list in place of a box round each row.

// HairShare is how strong a hairline inside a panel is, of the panel's own
// line.
const HairShare = 0.45

// Inner draws a box inside another part, with the smaller radius: nested
// corners then follow the ones round them.
func (k *Kit) Inner(r Rect, body, edge color.RGBA, width float32) {
	rl.DrawRectangleRounded(k.rec(r), roundTo(r, SmallRadius), 8, body)
	if width > 0 {
		k.smallLine(r, width, edge)
	}
}

// Hair draws a hairline across, between two rows inside a panel.
func (k *Kit) Hair(x, y, w float32) {
	rl.DrawRectangleRec(k.rec(Rect{x, y, w, BorderWidth}), faded(k.style().Edge, HairShare))
}

// HairDown draws a hairline down, between two columns inside a panel.
func (k *Kit) HairDown(x, y, h float32) {
	rl.DrawRectangleRec(k.rec(Rect{x, y, BorderWidth, h}), faded(k.style().Edge, HairShare))
}

// PlayInk is the ink of the main button's words, for a shape drawn beside
// them.
func (k *Kit) PlayInk() color.RGBA { return k.style().PlayText }

// InnerPicture draws a picture inside another part, with the smaller
// radius and no line: the middle of it, cut to the box's shape, in a tint
// (White for the picture as it is). A picture that is not there leaves an
// empty well.
func (k *Kit) InnerPicture(r Rect, t rl.Texture2D, tint color.RGBA) {
	if t.ID == 0 || t.Width == 0 || t.Height == 0 {
		k.Inner(r, Well, faded(k.style().Edge, HairShare), BorderWidth)
		return
	}
	b := k.rec(r)
	src := Cover(float32(t.Width), float32(t.Height), r.W, r.H)
	sx, sy := src.W/b.Width, src.H/b.Height
	radius := min(k.px(SmallRadius), b.Width/2, b.Height/2)
	part := func(x, y, w, h float32) {
		rl.DrawTexturePro(t, rl.NewRectangle(src.X+x*sx, src.Y+y*sy, w*sx, h*sy), rl.NewRectangle(b.X+x, b.Y+y, w, h), rl.Vector2{}, 0, tint)
	}
	for y := float32(0); y < radius; y++ {
		in := corner(radius, y+0.5)
		part(in, y, b.Width-2*in, 1)
		part(in, b.Height-y-1, b.Width-2*in, 1)
	}
	edge := float32(math.Ceil(float64(radius)))
	part(0, edge, b.Width, b.Height-2*edge)
}
