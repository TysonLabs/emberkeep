package ui

import (
	"image/color"
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Parts of a menu: rows with an icon, buttons the caller moves the keys
// over, the rule under a menu's title, and the strip that says who plays.
// The keys of a menu are the caller's: these parts answer the pointer only,
// and are told which one the keys are on.

// Icon is a small picture drawn with lines and shapes.
type Icon int

const (
	NoIcon Icon = iota
	IconPlay
	IconBook
	IconChart
	IconTrophy
	IconFlag
	IconGear
	IconDoor
)

// The sizes of a menu row, in design units.
const (
	RowHeight   = 56
	RowGap      = 2 * Grid
	RowIcon     = 28 // the icon's side
	RowIconLeft = 20 // from the row's left to the icon
	RowText     = 64 // from the row's left to the label
	RowBar      = 4  // the gold bar at the left of a hovered or selected row
	soonShare   = 0.6
)

// Row is one row of a menu.
type Row struct {
	Label    string
	Icon     Icon
	Soon     bool // not built yet: dimmed, tagged "Coming soon", cannot be chosen
	Danger   bool // leaving the game
	Selected bool // the row the menu opened on, or the keys are on
	Focused  bool // the keys were used last: the focus ring shows
}

// pointed works out how a part looks, and whether the pointer used it,
// without the keys: a menu moves its own keys.
func (k *Kit) pointed(r Rect, can bool) (s state, used bool) {
	if k.forced != nil {
		if !can {
			return disabled, false
		}
		return *k.forced, false
	}
	over := r.Has(k.mx, k.my)
	return look(can, over, k.down), can && over && k.released
}

// MenuRow draws a row and reports whether the pointer chose it.
func (k *Kit) MenuRow(r Rect, row Row) (used bool) {
	s, used := k.pointed(r, !row.Soon)
	if s == pressed {
		r.Y++
	}
	body, edge, word, mark := PanelRaised, Border, Text, Gold
	edgeWidth := float32(BorderWidth)
	if row.Danger {
		b, e, w := buttonColours(Destructive, s)
		body, edge, word, mark = b, e, w, w
	} else if s == hovered || s == pressed {
		body, edge = PanelActive, Gold
	}
	if row.Soon {
		body, word, mark = faded(PanelRaised, soonShare), TextDim, TextDim
	}
	if row.Selected && !row.Soon {
		edge, edgeWidth = Gold, SelectWidth
	}
	k.fill(r, body)
	k.line(r, edgeWidth, edge)
	if !row.Soon && (row.Selected || s == hovered || s == pressed) {
		rl.DrawRectangleRec(k.rec(Rect{r.X + edgeWidth, r.Y + 2*Grid, RowBar, r.H - 4*Grid}), Gold)
	}
	k.Icon(r.X+RowIconLeft, r.Y+(r.H-RowIcon)/2, RowIcon, row.Icon, mark)
	k.Label(r.X+RowText, r.Y+(r.H-float32(Item))/2-2, row.Label, Item, Strong, word)
	if row.Soon {
		const soon = "Coming soon"
		w := k.Measure(soon, Small, Strong) + 4*Grid
		t := Rect{r.X + r.W - 4*Grid - w, r.Y + (r.H-5*Grid)/2, w, 5 * Grid}
		k.line(t, BorderWidth, Border)
		k.LabelIn(t, soon, Small, Strong, TextDim)
	}
	if row.Focused {
		k.ring(r)
	}
	return used
}

// Choice draws a button that only the pointer uses, and reports whether it
// was used. marked draws the focus ring: the keys are on it.
func (k *Kit) Choice(r Rect, label string, kind Kind, marked bool) bool {
	s, used := k.pointed(r, true)
	body, edge, word := buttonColours(kind, s)
	if s == pressed {
		r.Y++
	}
	k.fill(r, body)
	k.line(r, BorderWidth, edge)
	k.LabelIn(r, label, Heading, Strong, word)
	if marked {
		k.ring(r)
	}
	return used
}

// TitleRule draws the line under a menu's title, centred on x, with a
// small ember flame in its middle.
func (k *Kit) TitleRule(x, y, w float32) {
	const gap = 4 * Grid
	half := w/2 - gap
	k.Rule(x-w/2, y, half)
	k.Rule(x+gap, y, half)
	k.flame(x, y, 3*Grid)
}

// flame draws a small flame of a height, its middle at x, y.
func (k *Kit) flame(x, y, tall float32) {
	r := tall * 0.32
	base := rl.NewVector2(k.px(x), k.px(y+tall/2-r))
	rl.DrawCircleV(base, k.px(r), Ember)
	rl.DrawTriangle(rl.NewVector2(k.px(x), k.px(y-tall/2)), rl.NewVector2(k.px(x-r), base.Y), rl.NewVector2(k.px(x+r), base.Y), Ember)
}

// Strip draws a dark strip with words at its left and at its right.
func (k *Kit) Strip(r Rect, left, right string) {
	k.fill(r, faded(Well, 0.85))
	k.Label(r.X+4*Grid, r.Y+(r.H-float32(Body))/2-1, left, Body, Strong, Text)
	w := k.Measure(right, Small, Plain)
	k.Label(r.X+r.W-4*Grid-w, r.Y+(r.H-float32(Small))/2-1, right, Small, Plain, TextDim)
}

// Darken lays a black of an opacity over the whole screen.
func (k *Kit) Darken(share float32) {
	k.Fill(faded(color.RGBA{A: 0xFF}, share))
}

// Arrow is the direction of an arrow key.
type Arrow int

const (
	ArrowUp Arrow = iota
	ArrowDown
	ArrowLeft
	ArrowRight
)

// ArrowCap draws an arrow key's box, and gives its width.
func (k *Kit) ArrowCap(x, y float32, a Arrow) float32 {
	w := float32(6 * Grid)
	r := Rect{x, y, w, 6 * Grid}
	k.line(r, BorderWidth, Border)
	cx, cy, s := x+w/2, y+3*Grid, float32(Grid)+1
	p := func(dx, dy float32) rl.Vector2 { return rl.NewVector2(k.px(cx+dx), k.px(cy+dy)) }
	// The points go round anticlockwise on the screen, as raylib wants.
	switch a {
	case ArrowUp:
		rl.DrawTriangle(p(0, -s), p(-s, s*0.7), p(s, s*0.7), Text)
	case ArrowDown:
		rl.DrawTriangle(p(0, s), p(s, -s*0.7), p(-s, -s*0.7), Text)
	case ArrowLeft:
		rl.DrawTriangle(p(-s, 0), p(s*0.7, s), p(s*0.7, -s), Text)
	case ArrowRight:
		rl.DrawTriangle(p(s, 0), p(-s*0.7, -s), p(-s*0.7, s), Text)
	}
	return w
}

// Icon draws an icon in a square of a side, its top left at x, y.
func (k *Kit) Icon(x, y, side float32, i Icon, c color.RGBA) {
	// p is a point of the square, from 0 to 1 across and down.
	p := func(u, v float32) rl.Vector2 { return rl.NewVector2(k.px(x+u*side), k.px(y+v*side)) }
	box := func(u, v, w, h float32) {
		rl.DrawRectangleRec(k.rec(Rect{x + u*side, y + v*side, w * side, h * side}), c)
	}
	thick := k.px(side * 0.08)
	outline := func(u, v, w, h float32) {
		rl.DrawRectangleLinesEx(k.rec(Rect{x + u*side, y + v*side, w * side, h * side}), thick, c)
	}
	switch i {
	case IconPlay:
		rl.DrawTriangle(p(0.25, 0.15), p(0.25, 0.85), p(0.85, 0.5), c)
	case IconBook:
		outline(0.1, 0.15, 0.8, 0.7)
		box(0.1, 0.15, 0.8, 0.16)
		box(0.46, 0.15, 0.08, 0.7)
	case IconChart:
		box(0.12, 0.55, 0.18, 0.33)
		box(0.41, 0.35, 0.18, 0.53)
		box(0.7, 0.12, 0.18, 0.76)
	case IconTrophy:
		box(0.22, 0.12, 0.56, 0.1)
		rl.DrawTriangle(p(0.22, 0.22), p(0.5, 0.55), p(0.78, 0.22), c)
		box(0.45, 0.5, 0.1, 0.25)
		box(0.3, 0.75, 0.4, 0.1)
	case IconFlag:
		box(0.2, 0.1, 0.08, 0.8)
		rl.DrawTriangle(p(0.28, 0.1), p(0.28, 0.5), p(0.82, 0.3), c)
	case IconGear:
		mid := p(0.5, 0.5)
		for t := 0; t < 8; t++ {
			a := float64(t) * math.Pi / 4
			dx, dy := float32(math.Cos(a)), float32(math.Sin(a))
			rl.DrawLineEx(mid, rl.NewVector2(mid.X+dx*k.px(side*0.46), mid.Y+dy*k.px(side*0.46)), k.px(side*0.16), c)
		}
		rl.DrawCircleV(mid, k.px(side*0.32), c)
		rl.DrawCircleV(mid, k.px(side*0.13), PanelRaised)
	case IconDoor:
		outline(0.12, 0.1, 0.45, 0.8)
		box(0.4, 0.46, 0.42, 0.08)
		rl.DrawTriangle(p(0.92, 0.5), p(0.74, 0.34), p(0.74, 0.66), c)
	}
}

// SolidFrame draws a frame with a body nothing shows through: a menu over
// the world, or a question over a menu.
func (k *Kit) SolidFrame(r Rect) {
	k.shadow(r)
	solid := Panel
	solid.A = 0xFF
	k.fill(r, solid)
	k.Frame(r)
}
