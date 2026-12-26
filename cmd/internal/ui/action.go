package ui

import (
	"image/color"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Action is a slot of the fighting bar: a basic attack, a skill or the
// dodge. See "Action bar" in docs/ui.md (action bar v2).
type Action struct {
	Key     string
	Pressed bool    // its key, or the pointer's button, is held on it
	Aimed   bool    // picked and waiting for the attack button
	Ready   bool    // the dodge's gold ring
	New     bool    // newly unlocked: a gold edge and a soft glow
	Again   bool    // its second press is open: gold, with a small 2 in the corner
	Wait    float32 // the share of a wait left, from 0 to 1
	Seconds int     // the seconds of a wait shown over it; 0 for none
	Flash   bool    // the seconds are white: a press was refused
	Warn    bool    // the edge is danger: a press was refused, with reduced motion
	Still   bool    // reduced motion: a wait is not swept, the icon is dimmed
	// Draw draws the icon in the box given, in real pixels, tinted.
	Draw func(box rl.Rectangle, tint color.RGBA)
}

// The icon of a tile is IconSize across, IconDrop under its top, so that the
// key has its own place at the foot.
const (
	IconSize = 38
	IconDrop = 4
)

// actionLook is how a slot of the fighting bar is drawn.
type actionLook struct {
	body, edge color.RGBA
	width      float32    // of the edge
	tint       color.RGBA // over the icon
	drop       float32    // how far the icon is moved down
	sweep      bool       // the wait is a dark sector that clears
	glow       bool
	pointer    bool       // the small gold triangle above the slot
	number     color.RGBA // the seconds
}

// Cooling icons are drawn at 80%. With reduced motion there is no sweep,
// so a cooling icon is dimmer still, and the seconds tell the wait.
var (
	coolingTint = color.RGBA{0xFF, 0xFF, 0xFF, 0xCC}
	stillTint   = color.RGBA{0x80, 0x80, 0x80, 0xFF}
)

// lookOf works out how a slot looks from what it holds and whether the
// pointer is over it.
func lookOf(a Action, over bool) actionLook {
	l := actionLook{body: PanelRaised, edge: Border, width: BorderWidth, tint: White, number: Text}
	switch {
	case a.Pressed:
		l.body, l.edge, l.drop = SlotPressed, Gold, 1
	case over:
		l.body, l.edge = SlotHover, Gold
	}
	if a.Aimed || a.Ready || a.New || a.Again {
		l.edge, l.width = Gold, SelectWidth
	}
	l.glow = a.Ready || a.New || a.Again
	l.pointer = a.Aimed
	if a.Wait > 0 || a.Seconds > 0 {
		l.sweep = !a.Still && a.Wait > 0
		l.tint = coolingTint
		if a.Still {
			l.tint = stillTint
		}
	}
	if a.Flash {
		l.number = White
	}
	if a.Warn {
		l.edge, l.width = Danger, SelectWidth
	}
	return l
}

// CapWidth gives the width of a slot's key cap.
func (k *Kit) CapWidth(key string) float32 {
	return max(5*Grid, k.Measure(key, TileKey, Strong)+2*Grid)
}

// TileKey is the size of the key in a tile, and in the dodge's pill.
const TileKey = Small

// ActionSlot draws a tile of the fighting bar, with its key inside at its
// foot, and reports whether the pointer is over it. Nothing is used by
// it: the game does what a click on the bar does.
func (k *Kit) ActionSlot(r Rect, a Action) (over bool) {
	st, _, _ := k.part(r, true)
	over = st == hovered || st == pressed
	l := lookOf(a, over)

	k.slotShadow(r)
	if l.glow {
		glow := Rect{r.X - 3, r.Y - 3, r.W + 6, r.H + 6}
		rl.DrawRectangleRounded(k.rec(glow), round(glow), 8, faded(Gold, 0.28))
	}
	// A dark keyline round the edge parts the slot from bright ground.
	k.line(Rect{r.X - 1, r.Y - 1, r.W + 2, r.H + 2}, 1, Ground)
	k.fill(r, l.body)
	if a.Draw != nil {
		icon := Rect{r.X + (r.W-IconSize)/2, r.Y + IconDrop + l.drop, IconSize, IconSize}
		a.Draw(k.rec(icon), l.tint)
	}
	if l.sweep {
		k.Sweep(r, a.Wait)
	}
	k.line(r, l.width, l.edge)
	if a.Seconds > 0 {
		text := itoa(a.Seconds)
		w := k.Measure(text, WaitTime, Strong)
		k.outlined(r.X+(r.W-w)/2, r.Y+(FightCapDrop-float32(WaitTime))/2+2, text, WaitTime, Strong, l.number, OutlineWidth, 0)
	}
	if a.Key != "" {
		w := k.CapWidth(a.Key)
		cap := Rect{r.X + (r.W-w)/2, r.Y + FightCapDrop, w, FightCapTall}
		rl.DrawRectangleRounded(k.rec(cap), 4.0*2/FightCapTall, 6, CapFill)
		rl.DrawRectangleRoundedLinesEx(k.rec(cap.Inset(0.5)), 4.0*2/FightCapTall, 6, k.px(1), Border)
		k.LabelIn(cap, a.Key, TileKey, Strong, Text)
	}
	if a.Again {
		const d = 20
		x, y := r.X+r.W-5, r.Y+5
		k.Dot(x, y, d, Gold, Ground, 2)
		k.LabelIn(Rect{x - d/2, y - d/2, d, d}, "2", PillText, Strong, Ground)
	}
	if l.pointer {
		// A triangle 12 by 7 pointing down at the slot, 2 above it.
		cx, foot := r.X+r.W/2, r.Y-2
		a, b, c := rl.NewVector2(k.px(cx-6), k.px(foot-7)), rl.NewVector2(k.px(cx), k.px(foot)), rl.NewVector2(k.px(cx+6), k.px(foot-7))
		rl.DrawTriangle(a, b, c, Gold)
	}
	return over
}

// dodgeShade is the part of the dodge's pill that is shaded, for the share of
// its wait that is left.
func dodgeShade(r Rect, wait float32) Rect {
	r.W *= max(0, min(1, wait))
	return r
}

// DodgePill draws the dodge: a small pill with its glyph and its key. Its
// wait is a shade that draws back to the left, and its edge is gold when a
// roll is ready. It reports whether the pointer is over it.
func (k *Kit) DodgePill(r Rect, a Action) (over bool) {
	st, _, _ := k.part(r, true)
	over = st == hovered || st == pressed
	l := lookOf(a, over)
	k.line(Rect{r.X - 1, r.Y - 1, r.W + 2, r.H + 2}, 1, Ground)
	k.fill(r, l.body)
	if l.sweep {
		// The whole pill's shade, cut to what is left of the wait: a narrow
		// pill of its own would not fit the round end.
		c := k.rec(dodgeShade(r, a.Wait))
		rl.BeginScissorMode(int32(c.X), int32(c.Y), int32(c.Width), int32(c.Height)+1)
		k.fill(r, CoolShade)
		rl.EndScissorMode()
	}
	k.line(r, BorderWidth, l.edge)
	const glyph = 22
	if a.Draw != nil {
		a.Draw(k.rec(Rect{r.X + 6, r.Y + (r.H-glyph)/2 + l.drop, glyph, glyph}), l.tint)
	}
	k.LabelIn(Rect{r.X + 6 + glyph, r.Y, r.W - glyph - 12, r.H}, a.Key, TileKey, Strong, Text)
	return over
}

// slotShadow is the soft shadow under a slot of the fighting bar: 8 wide,
// black at about 45%, 3 down.
func (k *Kit) slotShadow(r Rect) {
	for i := float32(ShadowReach); i >= 2; i -= 2 {
		box := Rect{r.X - i/2, r.Y + 3 - i/2, r.W + i, r.H + i}
		rl.DrawRectangleRounded(k.rec(box), round(box), 8, color.RGBA{0, 0, 0, 35})
	}
}

// Tinted gives a colour multiplied by a tint, as the graphics library
// tints a texture: for an icon drawn with shapes.
func Tinted(c, tint color.RGBA) color.RGBA {
	m := func(a, b uint8) uint8 { return uint8(uint16(a) * uint16(b) / 255) }
	return color.RGBA{m(c.R, tint.R), m(c.G, tint.G), m(c.B, tint.B), m(c.A, tint.A)}
}

// Pill draws a pill of the HUD, such as the mode pill: the panel's body
// at 86% and fully round ends, with an edge of a width (0 for none).
func (k *Kit) Pill(r Rect, edge color.RGBA, width float32) {
	rl.DrawRectangleRounded(k.rec(r), 1, 12, Panel)
	if width > 0 {
		in := r.Inset(width / 2)
		rl.DrawRectangleRoundedLinesEx(k.rec(in), 1, 12, k.px(width), edge)
	}
}

// Dot draws a filled circle with an outline, centred on x, y: a wave dot,
// or the dot before a mode's name. A width of 0 has no outline.
func (k *Kit) Dot(x, y, d float32, fill, edge color.RGBA, width float32) {
	c := rl.NewVector2(k.px(x), k.px(y))
	// The fill may be see-through: the edge is a ring round it, not a
	// circle under it.
	rl.DrawCircleV(c, k.px(d/2-width), fill)
	if width > 0 {
		rl.DrawRing(c, k.px(d/2-width), k.px(d/2), 0, 360, 36, edge)
	}
}

// Arc draws a part of a ring round x, y, from the top and clockwise: share, 0
// to 1, of a circle of radius r, its line width wide.
func (k *Kit) Arc(x, y, r, width, share float32, c color.RGBA) {
	if share <= 0 {
		return
	}
	rl.DrawRing(rl.NewVector2(k.px(x), k.px(y)), k.px(r-width/2), k.px(r+width/2), -90, -90+360*min(1, share), 64, c)
}

// Outline draws text with a dark outline of a width, and no shadow.
func (k *Kit) Outline(x, y float32, text string, size Size, face Face, c color.RGBA, width float32) {
	k.outlined(x, y, text, size, face, c, width, 0)
}
