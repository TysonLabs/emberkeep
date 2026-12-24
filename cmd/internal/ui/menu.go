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
	IconSword
	IconShield
	IconSkull
	IconTarget
	IconBlock
	IconHexagon
	IconFlame
	IconMap
	IconLock
	IconSearch
	IconHome
	IconFriends
	IconSatchel // the Herb Satchel: a bag with a leaf (#468)
	IconBell    // what is new
	IconArrow   // on to the next place
)

// iconNames are the names data files give icons by.
var iconNames = map[string]Icon{
	"play": IconPlay, "book": IconBook, "chart": IconChart, "trophy": IconTrophy,
	"flag": IconFlag, "gear": IconGear, "door": IconDoor, "sword": IconSword,
	"shield": IconShield, "skull": IconSkull, "target": IconTarget, "block": IconBlock,
	"hexagon": IconHexagon, "flame": IconFlame, "map": IconMap, "lock": IconLock,
	"search": IconSearch, "home": IconHome, "friends": IconFriends, "satchel": IconSatchel,
	"bell": IconBell, "arrow": IconArrow,
}

// IconNamed gives the icon a data file names, or NoIcon.
func IconNamed(name string) Icon { return iconNames[name] }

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
	used = can && over && k.released
	k.hark(r, can, over, used)
	return look(can, over, k.down), used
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
	return k.ChoiceIf(r, label, kind, true, marked)
}

// ChoiceIf is Choice for a button that may not be usable now: can false
// draws it disabled, and the pointer cannot use it.
func (k *Kit) ChoiceIf(r Rect, label string, kind Kind, can, marked bool) bool {
	s, used := k.pointed(r, can)
	body, edge, word := k.buttonColours(kind, s)
	if s == pressed {
		r.Y++
	}
	k.body(r, kind, s, body)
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
	k.line(r, BorderWidth, k.style().Edge)
	cx, cy, s := x+w/2, y+3*Grid, float32(Grid)+1
	p := func(dx, dy float32) rl.Vector2 { return rl.NewVector2(k.px(cx+dx), k.px(cy+dy)) }
	// The points go round anticlockwise on the screen, as raylib wants.
	switch a {
	case ArrowUp:
		rl.DrawTriangle(p(0, -s), p(-s, s*0.7), p(s, s*0.7), k.style().Text)
	case ArrowDown:
		rl.DrawTriangle(p(0, s), p(s, -s*0.7), p(-s, -s*0.7), k.style().Text)
	case ArrowLeft:
		rl.DrawTriangle(p(-s, 0), p(s*0.7, s), p(s*0.7, -s), k.style().Text)
	case ArrowRight:
		rl.DrawTriangle(p(s, 0), p(-s*0.7, -s), p(-s*0.7, s), k.style().Text)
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
	hole := k.style().Raised // what shows through an icon's holes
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
		rl.DrawCircleV(mid, k.px(side*0.13), hole)
	case IconSword:
		rl.DrawLineEx(p(0.22, 0.78), p(0.84, 0.16), k.px(side*0.1), c)
		rl.DrawLineEx(p(0.14, 0.58), p(0.42, 0.86), k.px(side*0.08), c)
		rl.DrawLineEx(p(0.1, 0.9), p(0.24, 0.76), k.px(side*0.1), c)
	case IconShield:
		rl.DrawLineEx(p(0.18, 0.14), p(0.82, 0.14), thick, c)
		rl.DrawLineEx(p(0.18, 0.14), p(0.18, 0.5), thick, c)
		rl.DrawLineEx(p(0.82, 0.14), p(0.82, 0.5), thick, c)
		rl.DrawLineEx(p(0.18, 0.5), p(0.5, 0.88), thick, c)
		rl.DrawLineEx(p(0.82, 0.5), p(0.5, 0.88), thick, c)
	case IconSkull:
		rl.DrawCircleV(p(0.5, 0.42), k.px(side*0.32), c)
		box(0.32, 0.6, 0.36, 0.24)
		rl.DrawCircleV(p(0.38, 0.44), k.px(side*0.08), hole)
		rl.DrawCircleV(p(0.62, 0.44), k.px(side*0.08), hole)
	case IconTarget:
		rl.DrawRing(p(0.5, 0.5), k.px(side*0.32), k.px(side*0.42), 0, 360, 32, c)
		rl.DrawRing(p(0.5, 0.5), k.px(side*0.12), k.px(side*0.2), 0, 360, 24, c)
	case IconBlock:
		rl.DrawTriangle(p(0.5, 0.1), p(0.12, 0.3), p(0.88, 0.3), c)
		rl.DrawTriangle(p(0.12, 0.3), p(0.5, 0.5), p(0.88, 0.3), c)
		box(0.12, 0.34, 0.36, 0.5)
		box(0.52, 0.34, 0.36, 0.5)
	case IconHexagon:
		for t := 0; t < 6; t++ {
			a0, a1 := float64(t)*math.Pi/3+math.Pi/6, float64(t+1)*math.Pi/3+math.Pi/6
			rl.DrawLineEx(p(0.5+0.4*float32(math.Cos(a0)), 0.5+0.4*float32(math.Sin(a0))),
				p(0.5+0.4*float32(math.Cos(a1)), 0.5+0.4*float32(math.Sin(a1))), thick, c)
		}
	case IconFlame:
		rl.DrawCircleV(p(0.5, 0.64), k.px(side*0.26), c)
		rl.DrawTriangle(p(0.5, 0.08), p(0.25, 0.6), p(0.75, 0.6), c)
	case IconMap:
		rl.DrawCircleV(p(0.5, 0.38), k.px(side*0.26), c)
		rl.DrawTriangle(p(0.26, 0.46), p(0.5, 0.92), p(0.74, 0.46), c)
		rl.DrawCircleV(p(0.5, 0.38), k.px(side*0.1), hole)
	case IconLock:
		rl.DrawRing(p(0.5, 0.4), k.px(side*0.16), k.px(side*0.24), 180, 360, 16, c)
		box(0.22, 0.42, 0.56, 0.46)
	case IconSearch:
		rl.DrawRing(p(0.42, 0.42), k.px(side*0.22), k.px(side*0.3), 0, 360, 24, c)
		rl.DrawLineEx(p(0.62, 0.62), p(0.88, 0.88), k.px(side*0.12), c)
	case IconHome:
		rl.DrawTriangle(p(0.5, 0.1), p(0.08, 0.48), p(0.92, 0.48), c)
		box(0.2, 0.46, 0.6, 0.44)
		box(0.42, 0.62, 0.16, 0.28)
		if c.A > 0 {
			rl.DrawRectangleRec(k.rec(Rect{x + 0.42*side, y + 0.62*side, 0.16 * side, 0.28 * side}), hole)
		}
	case IconSatchel:
		rl.DrawRing(p(0.5, 0.42), k.px(side*0.26), k.px(side*0.34), 180, 360, 20, c)
		box(0.12, 0.42, 0.76, 0.46)
		rl.DrawRing(p(0.5, 0.56), k.px(side*0.2), k.px(side*0.26), 20, 160, 16, hole)
		rl.DrawCircleV(p(0.5, 0.72), k.px(side*0.06), hole)
	case IconFriends:
		rl.DrawCircleV(p(0.32, 0.3), k.px(side*0.15), c)
		rl.DrawCircleV(p(0.68, 0.3), k.px(side*0.15), c)
		rl.DrawEllipse(int32(p(0.32, 0.78).X), int32(p(0.32, 0.78).Y), k.px(side*0.24), k.px(side*0.24), c)
		rl.DrawEllipse(int32(p(0.68, 0.78).X), int32(p(0.68, 0.78).Y), k.px(side*0.24), k.px(side*0.24), c)
		box(0.04, 0.78, 0.92, 0.14)
	case IconBell:
		rl.DrawCircleV(p(0.5, 0.14), k.px(side*0.07), c)
		rl.DrawCircleSector(p(0.5, 0.44), k.px(side*0.28), 180, 360, 24, c)
		box(0.22, 0.43, 0.56, 0.25)
		rl.DrawTriangle(p(0.22, 0.6), p(0.1, 0.76), p(0.22, 0.76), c)
		rl.DrawTriangle(p(0.78, 0.6), p(0.78, 0.76), p(0.9, 0.76), c)
		box(0.22, 0.67, 0.56, 0.09)
		rl.DrawCircleSector(p(0.5, 0.8), k.px(side*0.11), 0, 180, 16, c)
	case IconArrow:
		rl.DrawLineEx(p(0.12, 0.5), p(0.84, 0.5), thick, c)
		rl.DrawLineEx(p(0.58, 0.24), p(0.86, 0.52), thick, c)
		rl.DrawLineEx(p(0.58, 0.76), p(0.86, 0.48), thick, c)
	case IconDoor:
		outline(0.12, 0.1, 0.45, 0.8)
		box(0.4, 0.46, 0.42, 0.08)
		rl.DrawTriangle(p(0.92, 0.5), p(0.74, 0.34), p(0.74, 0.66), c)
	}
}

// SolidFrame draws a frame with a body nothing shows through: a menu over
// the world, or a question over a menu. It is the panel's nine-slice frame
// over a solid body, or, on a box too small for it, the meter's frame.
func (k *Kit) SolidFrame(r Rect) {
	k.shadow(r)
	solid := Panel
	solid.A = 0xFF
	if Framed(r) {
		// The body stays inside the frame's rounded edge.
		k.fill(r.Inset(2), solid)
		if k.frame(r) {
			return
		}
	}
	k.fill(r, solid)
	k.Frame(r)
}

// Chip draws a small outlined label in a colour, and gives its width.
func (k *Kit) Chip(x, y float32, text string, c color.RGBA) float32 {
	w := k.Measure(text, Small, Strong) + 4*Grid
	r := Rect{x, y, w, 6 * Grid}
	k.fill(r, faded(c, 0.12))
	k.line(r, BorderWidth, c)
	k.LabelIn(r, text, Small, Strong, c)
	return w
}

// ChipWidth gives the width of a chip without drawing it.
func (k *Kit) ChipWidth(text string) float32 { return k.Measure(text, Small, Strong) + 4*Grid }

// ChipButton draws a chip the pointer can use, and reports whether it was.
// can false draws it dim and unusable; marked draws the focus ring.
func (k *Kit) ChipButton(x, y float32, text string, can, marked bool) bool {
	r := Rect{x, y, k.ChipWidth(text), 6 * Grid}
	s, used := k.pointed(r, can)
	c := Gold
	switch {
	case !can:
		c = TextDim
	case s == hovered || s == pressed:
		c = lit(Gold, 0.3)
	}
	k.Chip(x, y, text, c)
	if marked && can {
		k.ring(r)
	}
	return used
}

// Search draws a search box. It takes what is typed while on, and reports
// whether the pointer pressed it. An empty box shows its hint.
func (k *Kit) Search(r Rect, text *string, on bool, hint string) (pressed bool) {
	_, pressed = k.pointed(r, true)
	if on {
		t := []rune(*text)
		for _, c := range k.typed {
			if len(t) < 40 && c >= 32 {
				t = append(t, c)
			}
		}
		if k.erase && len(t) > 0 {
			t = t[:len(t)-1]
		}
		*text = string(t)
	}
	k.fill(r, Well)
	edge := Border
	if on {
		edge = Gold
	}
	k.line(r, BorderWidth, edge)
	k.Icon(r.X+4*Grid, r.Y+(r.H-5*Grid)/2, 5*Grid, IconSearch, TextDim)
	tx, ty := r.X+11*Grid, r.Y+(r.H-float32(Body))/2-1
	if *text == "" {
		k.Label(tx, ty, hint, Body, Plain, TextDim)
	} else {
		k.Label(tx, ty, *text, Body, Plain, Text)
	}
	if on && int(k.caretT*2)%2 == 0 {
		cx := tx + k.Measure(*text, Body, Plain) + 1
		rl.DrawRectangleRec(k.rec(Rect{cx, ty, 2, float32(Body)}), Gold)
	}
	return pressed
}

// Box draws a box with a body and an edge.
func (k *Kit) Box(r Rect, body, edge color.RGBA, width float32) {
	k.fill(r, body)
	k.line(r, width, edge)
}

// Swatch draws a square of a colour with a darker edge: a block's colour.
func (k *Kit) Swatch(r Rect, c color.RGBA) {
	dark := color.RGBA{c.R / 2, c.G / 2, c.B / 2, 0xFF}
	rl.DrawRectangleRec(k.rec(r), c)
	rl.DrawRectangleLinesEx(k.rec(r), k.px(2), dark)
}

// Pressed reports whether the pointer used a box this frame, for a part
// the caller draws itself; can false never does. over says the pointer is
// on it.
func (k *Kit) Pressed(r Rect, can bool) (used, over bool) {
	s, used := k.pointed(r, can)
	return used, s == hovered || s == pressed
}

// Focus puts the keyboard in a field, as a click on it does.
func (f *Field) Focus() { f.on = true }

// Keys says whether the keyboard is moving between parts: a ring shows on
// one, and Enter uses that part. A screen with an Enter of its own uses it
// only when this is false.
func (k *Kit) Keys() bool { return k.keys }

// DropFocus gives the keyboard back to a screen that keeps its own marked
// selection, such as a row of cards moved with the arrow keys.
func (k *Kit) DropFocus() {
	k.keys = false
	k.focus.drop()
}

// BigButton draws the one large primary button of a screen, such as PLAY:
// copper, its label in the title face beside an icon. It reports whether
// it was used. A long label is drawn smaller so that it fits.
func (k *Kit) BigButton(r Rect, label string, icon Icon, can bool) bool {
	s, focused, used := k.part(r, can)
	body, edge, word := k.buttonColours(Primary, s)
	if s == pressed {
		r.Y++
	}
	k.body(r, Primary, s, body)
	k.line(r, BorderWidth, edge)
	size := Harm // 36
	for _, smaller := range []Size{Title, Dialog, Heading} {
		if k.Measure(label, size, k.style().Big)+2*float32(size) <= r.W-8*Grid {
			break
		}
		size = smaller
	}
	side := float32(size) * 0.8
	w := side + 3*Grid + k.Measure(label, size, k.style().Big)
	x := r.X + (r.W-w)/2
	if icon != NoIcon {
		k.Icon(x, r.Y+(r.H-side)/2, side, icon, word)
		x += side + 3*Grid
	} else {
		x = r.X + (r.W-k.Measure(label, size, k.style().Big))/2
	}
	k.Label(x, r.Y+(r.H-float32(size))/2-2, label, size, k.style().Big, word)
	if focused {
		k.ring(r)
	}
	return used
}
