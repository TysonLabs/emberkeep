package ui

import (
	"image/color"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// SmallBox is Box with the small radius, for a part so small that the kit's
// one radius would make a circle of it: a slot of a grid of small tiles.
func (k *Kit) SmallBox(r Rect, body, edge color.RGBA, width float32) {
	if body.A > 0 {
		rl.DrawRectangleRounded(k.rec(r), roundTo(r, SmallRadius), 8, body)
	}
	k.smallLine(r, width, edge)
}
