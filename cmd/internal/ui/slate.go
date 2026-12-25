package ui

import (
	"image/color"
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Theme is the look the kit draws its parts in. The game has Hearth, the
// values of tokens.go. The launcher has Slate (issue #540).
type Theme struct {
	Panel  color.RGBA // the body of a panel
	Raised color.RGBA // a button, a field, a row inside a panel
	Active color.RGBA // a raised part that is selected
	Hover  color.RGBA // a part with no body of its own, under the pointer
	Edge   color.RGBA // the line round a panel or a part
	Gold   color.RGBA // small headings, the selected outline, the focus ring
	Text   color.RGBA
	Dim    color.RGBA // secondary text
	Well   color.RGBA // the empty part of a bar
	Ground color.RGBA // behind everything
	Radius float32    // the corner of every panel, button, field and picture

	// The primary button: its body from top to foot, its line, its words.
	PlayTop, PlayFoot, PlayEdge, PlayText color.RGBA

	Big Face // the face of the one large button
}

// Hearth is the game's look: the tokens of tokens.go.
var Hearth = Theme{
	Panel: Panel, Raised: PanelRaised, Active: PanelActive, Hover: SlotHover, Edge: Border,
	Gold: Gold, Text: Text, Dim: TextDim, Well: Well, Ground: Ground, Radius: Radius,
	PlayTop: Copper, PlayFoot: Copper, PlayEdge: Gold, PlayText: TextOnLight,
	Big: Display,
}

// Slate is the launcher's look, approved on issue #540: clear dark slate
// over the campfire art, a one-pixel line of muted gold, 12 px corners and
// a flat copper PLAY. The website and the README take their values from
// here too: see "The slate look" in docs/ui.md.
var Slate = Theme{
	Panel:  color.RGBA{0x16, 0x18, 0x20, 0xEB}, // 92% opaque
	Raised: color.RGBA{0x20, 0x23, 0x2C, 0xFF},
	Active: color.RGBA{0x2E, 0x2A, 0x26, 0xFF},
	Hover:  color.RGBA{0x24, 0x27, 0x31, 0xFF},
	Edge:   color.RGBA{0x7A, 0x63, 0x3E, 0xFF},
	Gold:   color.RGBA{0xD9, 0xA9, 0x62, 0xFF},
	Text:   color.RGBA{0xF5, 0xF2, 0xEC, 0xFF},
	Dim:    color.RGBA{0xA9, 0xAB, 0xB3, 0xFF},
	Well:   color.RGBA{0x0F, 0x11, 0x16, 0xFF},
	Ground: color.RGBA{0x14, 0x16, 0x1C, 0xFF},
	Radius: 12,

	PlayTop:  color.RGBA{0xB8, 0x72, 0x35, 0xFF},
	PlayFoot: color.RGBA{0x96, 0x55, 0x22, 0xFF},
	PlayEdge: color.RGBA{0xD9, 0xA9, 0x62, 0xFF},
	PlayText: color.RGBA{0xFF, 0xFA, 0xF2, 0xFF},
	Big:      Strong,
}

// Use sets the look the kit draws in. A kit that was told none has Hearth.
func (k *Kit) Use(t *Theme) { k.theme = t }

func (k *Kit) style() *Theme {
	if k.theme == nil {
		return &Hearth
	}
	return k.theme
}

// buttonColours gives a button's colours in the kit's look.
func (k *Kit) buttonColours(kind Kind, s state) (body, edge, word color.RGBA) {
	body, edge, word = buttonColours(kind, s)
	t := k.style()
	if t == &Hearth || kind == Destructive && s != disabled || kind == Positive && s != disabled {
		return body, edge, word // a warning looks the same everywhere
	}
	body, edge, word = t.Raised, t.Edge, t.Text
	if kind == Primary {
		body, edge, word = t.PlayFoot, t.PlayEdge, t.PlayText
	}
	switch s {
	case hovered:
		body, edge = lit(body, 0.08), t.Gold
	case pressed:
		edge = t.Gold
	case disabled:
		body, edge, word = t.Raised, faded(t.Edge, DisabledAlpha), t.Dim
	}
	return body, edge, word
}

// body fills a button: flat, or from top to foot for a primary button of
// a look that has two colours for it.
func (k *Kit) body(r Rect, kind Kind, s state, c color.RGBA) {
	t := k.style()
	if kind != Primary || s == disabled || t.PlayTop == t.PlayFoot {
		k.fill(r, c)
		return
	}
	top := t.PlayTop
	if s == hovered {
		top = lit(top, 0.08)
	}
	k.gradient(r, top, c)
}

// corner gives how far in a row of pixels starts inside a rounded corner:
// the row's middle is at from the top (or the foot) of the box.
func corner(radius, at float32) float32 {
	d := radius - at
	if d <= 0 {
		return 0
	}
	return radius - float32(math.Sqrt(float64(radius*radius-d*d)))
}

// rows calls draw for each row of pixels of a rounded box, with how far in
// the row starts on both sides.
func (k *Kit) rows(r Rect, draw func(row rl.Rectangle, share float32)) {
	b := k.rec(r)
	radius := min(k.px(k.style().Radius), b.Width/2, b.Height/2)
	for y := float32(0); y < b.Height; y++ {
		h := min(1, b.Height-y)
		mid := y + h/2
		in := corner(radius, min(mid, b.Height-mid))
		draw(rl.NewRectangle(b.X+in, b.Y+y, b.Width-2*in, h), mid/b.Height)
	}
}

// gradient fills a rounded box from one colour at its top to another at
// its foot.
func (k *Kit) gradient(r Rect, top, foot color.RGBA) {
	mix := func(a, b uint8, s float32) uint8 { return uint8(float32(a) + (float32(b)-float32(a))*s + 0.5) }
	k.rows(r, func(row rl.Rectangle, s float32) {
		rl.DrawRectangleRec(row, color.RGBA{mix(top.R, foot.R, s), mix(top.G, foot.G, s), mix(top.B, foot.B, s), 0xFF})
	})
}

// Picture draws a picture in a box with the look's round corners and its
// line. The middle of the picture is cut to the box's shape. A picture
// that is not there leaves an empty well.
func (k *Kit) Picture(r Rect, t rl.Texture2D) {
	if t.ID == 0 || t.Width == 0 || t.Height == 0 {
		k.fill(r, k.style().Well)
		k.line(r, BorderWidth, k.style().Edge)
		return
	}
	src := Cover(float32(t.Width), float32(t.Height), r.W, r.H)
	b := k.rec(r)
	sx, sy := src.W/b.Width, src.H/b.Height
	k.rows(r, func(row rl.Rectangle, _ float32) {
		from := rl.NewRectangle(src.X+(row.X-b.X)*sx, src.Y+(row.Y-b.Y)*sy, row.Width*sx, row.Height*sy)
		rl.DrawTexturePro(t, from, row, rl.Vector2{}, 0, rl.White)
	})
	k.line(r, BorderWidth, k.style().Edge)
}

// Cover gives the middle part of a picture tw by th that has the shape of
// a box w by h, so that the picture covers the box and is not stretched.
func Cover(tw, th, w, h float32) Rect {
	sw, sh := tw, tw*h/w
	if sh > th {
		sw, sh = th*w/h, th
	}
	return Rect{(tw - sw) / 2, (th - sh) / 2, sw, sh}
}

// Part is a part the caller draws itself, that the pointer and the
// keyboard both use. ringed says the keyboard is on it: the caller draws
// Ring after the part.
func (k *Kit) Part(r Rect, can bool) (used, over, ringed bool) {
	s, focused, used := k.part(r, can)
	return used, s == hovered || s == pressed, focused
}

// Ring draws the mark of the part the keyboard is on.
func (k *Kit) Ring(r Rect) { k.ring(r) }

// Card draws a panel's body and its line, in the kit's look.
func (k *Kit) Card(r Rect) { k.Box(r, k.style().Panel, k.style().Edge, BorderWidth) }
