package ui

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The slider: a line with a knob that the pointer drags, for a share from
// 0 to 1 such as a loudness. A screen moves it by the keys itself, with
// Slide, as it does every part drawn with Choice.

// The sizes of a slider, in design units. The whole box takes the
// pointer, so a slider is drawn in a box at least MinTarget tall.
const (
	SliderLine  = 8  // how thick its line is
	SliderKnobW = 20 // the knob
	SliderKnobH = 28
)

// Slide gives a slider's share moved by a number of steps, on a step and
// between 0 and 1: Right is 1, Left is -1. A share between two steps goes
// to the next one that way.
func Slide(share, step float32, by int) float32 {
	at := float64(clampShare(share) / step)
	switch {
	case by > 0:
		at = math.Floor(at+1e-3) + float64(by)
	case by < 0:
		at = math.Ceil(at-1e-3) + float64(by)
	}
	return snapShare(float32(at)*step, step)
}

// snapShare gives the step nearest to a share, between 0 and 1.
func snapShare(share, step float32) float32 {
	return clampShare(float32(math.Round(float64(clampShare(share)/step))) * step)
}

// sliderShare gives the share under a pointer at mx, and sliderKnob where
// the middle of the knob is for a share. The knob stays inside the box.
func sliderShare(r Rect, mx, step float32) float32 {
	return snapShare((mx-r.X-SliderKnobW/2)/(r.W-SliderKnobW), step)
}

func sliderKnob(r Rect, share float32) float32 {
	return r.X + SliderKnobW/2 + clampShare(share)*(r.W-SliderKnobW)
}

// grip keeps which part the pointer holds. A part taken hold of keeps the
// pointer until the button comes up, wherever the pointer goes, and a
// button that was pressed somewhere else takes hold of nothing.
type grip struct {
	on  bool
	box Rect
}

// begin starts a frame. It reports whether the button's coming up only
// lets go of what was held: it then uses no other part under the pointer.
func (g *grip) begin(down bool) (letGo bool) {
	if down {
		return false
	}
	letGo, g.on = g.on, false
	return letGo
}

// take reports whether the pointer holds a part. fresh says the button
// went down this frame, and over that the pointer is on the part.
func (g *grip) take(r Rect, can, over, fresh bool) bool {
	if can && over && fresh {
		g.on, g.box = true, r
	}
	return can && g.on && g.box == r
}

// Slider draws a slider at a share from 0 to 1 and gives the share the
// pointer moved it to, on a step, or the same share. A press anywhere in
// its box moves the knob there. can false draws it dim, and the pointer
// cannot move it. marked draws the focus ring: the keys are on it.
func (k *Kit) Slider(r Rect, share, step float32, can, marked bool) float32 {
	s, _ := k.pointed(r, can)
	if k.forced == nil && k.grip.take(r, can, r.Has(k.mx, k.my), k.fresh) {
		s = pressed
		if to := sliderShare(r, k.mx, step); to != snapShare(share, step) {
			share = to
		}
	}
	t := k.style()
	fill, knob, edge := t.Gold, Cream, t.Edge
	switch s {
	case hovered, pressed:
		knob, edge = White, t.Gold
	case disabled:
		fill, knob = t.Edge, t.Dim
	}
	x, mid := sliderKnob(r, share), r.Y+r.H/2
	line := Rect{r.X, mid - SliderLine/2, r.W, SliderLine}
	k.fill(line, t.Well)
	if share > 0 {
		k.fill(Rect{line.X, line.Y, x - line.X, line.H}, fill)
	}
	k.line(line, BorderWidth, t.Edge)
	b := Rect{x - SliderKnobW/2, mid - SliderKnobH/2, SliderKnobW, SliderKnobH}
	rl.DrawRectangleRounded(k.rec(b), 0.5, 6, knob)
	rl.DrawRectangleRoundedLinesEx(k.rec(b), 0.5, 6, k.px(SelectWidth), edge)
	if marked && can {
		k.ring(r)
	}
	return share
}
