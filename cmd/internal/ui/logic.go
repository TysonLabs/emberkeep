package ui

import (
	"image/color"
	"math"
	"strings"
)

// Rect is a box in design units.
type Rect struct{ X, Y, W, H float32 }

// Has reports whether a point is in the box.
func (r Rect) Has(x, y float32) bool {
	return x >= r.X && x < r.X+r.W && y >= r.Y && y < r.Y+r.H
}

// Inset gives the box made smaller by d on every side.
func (r Rect) Inset(d float32) Rect {
	return Rect{r.X + d, r.Y + d, r.W - 2*d, r.H - 2*d}
}

// state is how a part looks.
type state int

const (
	idle state = iota
	hovered
	pressed
	disabled
)

// look works out how a part looks from what the pointer and the keys are
// doing. A disabled part never looks hovered or pressed.
func look(can, over, down bool) state {
	switch {
	case !can:
		return disabled
	case over && down:
		return pressed
	case over:
		return hovered
	}
	return idle
}

// focus keeps which part the keyboard is on. Parts are counted in the
// order they are drawn, from 0, each frame.
type focus struct {
	at    int // the part the keyboard is on, or -1
	count int // how many parts could take the keyboard last frame
	next  int // the number the next part gets this frame
}

// begin starts a frame. move is +1 or -1 when the player asked to go to
// the next or the last part, and 0 otherwise.
func (f *focus) begin(move int) {
	f.count, f.next = f.next, 0
	if f.count == 0 {
		f.at = -1
		return
	}
	if f.at >= f.count {
		f.at = f.count - 1
	}
	switch {
	case move > 0:
		f.at = (f.at + 1) % f.count
	case move < 0 && f.at <= 0:
		f.at = f.count - 1
	case move < 0:
		f.at--
	}
}

// take gives a part its number, and reports whether the keyboard is on it.
// A part that cannot be used takes no number, so the keyboard skips it.
func (f *focus) take(can bool) bool {
	if !can {
		return false
	}
	n := f.next
	f.next++
	return n == f.at
}

// drop takes the keyboard off every part.
func (f *focus) drop() { f.at = -1 }

// Wrap breaks text into lines no wider than width, at spaces. A word wider
// than a line has a line of its own. A line end in the text is kept.
func Wrap(text string, width float32, measure func(string) float32) []string {
	var out []string
	for _, para := range strings.Split(text, "\n") {
		line := ""
		for _, word := range strings.Fields(para) {
			switch {
			case line == "":
				line = word
			case measure(line+" "+word) <= width:
				line += " " + word
			default:
				out = append(out, line)
				line = word
			}
		}
		out = append(out, line)
	}
	return out
}

// Contrast gives the contrast ratio of two opaque colours, from 1 to 21,
// as the Web Content Accessibility Guidelines define it. Text needs 4.5.
func Contrast(a, b color.RGBA) float64 {
	la, lb := luminance(a), luminance(b)
	if la < lb {
		la, lb = lb, la
	}
	return (la + 0.05) / (lb + 0.05)
}

func luminance(c color.RGBA) float64 {
	lin := func(v uint8) float64 {
		f := float64(v) / 255
		if f <= 0.03928 {
			return f / 12.92
		}
		return math.Pow((f+0.055)/1.055, 2.4)
	}
	return 0.2126*lin(c.R) + 0.7152*lin(c.G) + 0.0722*lin(c.B)
}

// over gives the colour seen when a partly clear colour lies on an opaque
// one.
func over(top, under color.RGBA) color.RGBA {
	a := float64(top.A) / 255
	mix := func(t, u uint8) uint8 { return uint8(float64(t)*a + float64(u)*(1-a) + 0.5) }
	return color.RGBA{mix(top.R, under.R), mix(top.G, under.G), mix(top.B, under.B), 255}
}

// TooltipPlace gives where a tooltip of a size goes for an anchor: above
// it and centred, below it if there is no room above, and moved sideways
// to stay on a screen of w by h.
func TooltipPlace(anchor Rect, tw, th, w, h float32) Rect {
	const gap = 2 * Grid
	x := anchor.X + anchor.W/2 - tw/2
	y := anchor.Y - th - gap
	if y < gap {
		y = anchor.Y + anchor.H + gap
	}
	if x+tw > w-gap {
		x = w - gap - tw
	}
	if x < gap {
		x = gap
	}
	if y+th > h-gap {
		y = h - gap - th
	}
	return Rect{x, y, tw, th}
}
