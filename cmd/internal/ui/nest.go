package ui

import (
	"image/color"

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
