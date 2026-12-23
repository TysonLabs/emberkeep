package ui

import (
	"image/color"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// SheetW and SheetH are the size of the sheet in design units.
const SheetW, SheetH = 1280, 880

// as draws parts in one forced state.
func (k *Kit) as(s state, ring bool, draw func()) {
	k.forced, k.ringed = &s, ring
	draw()
	k.forced, k.ringed = nil, false
}

// Sheet draws every part of the kit in every state, for review. It is the
// picture in docs/ui.md. Call it between Begin and End.
func (k *Kit) Sheet() {
	k.Fill(Ground)
	// A band that stands for the world, so that a panel's own opacity
	// shows.
	rl.DrawRectangleGradientV(0, 0, int32(k.px(SheetW)), int32(k.px(96)), color.RGBA{0x6F, 0x8F, 0xA6, 255}, color.RGBA{0x4F, 0x6B, 0x3A, 255})
	k.PlainPanel(Rect{24, 16, 560, 64})
	k.Label(44, 30, "EMBERKEEP", Title, Display, Ember)
	k.Label(300, 42, "the UI kit, at "+itoa(int(k.scale*100+0.5))+"%", Body, Plain, TextDim)

	head := func(x, y float32, text string) { k.Label(x, y, text, Small, Strong, Gold) }

	// Type.
	head(24, 112, "TYPE")
	k.Label(24, 134, "SKILLS", Title, Display, Gold)
	k.Label(200, 142, "Heading 20, strong", Heading, Strong, Text)
	k.Label(400, 146, "Body 16: a cone in front of you.", Body, Plain, Text)
	k.Label(660, 148, "Small 13, dim: last joined today", Small, Plain, TextDim)

	// Colour.
	head(24, 190, "COLOUR")
	for i, sw := range []struct {
		name string
		c    color.RGBA
	}{{"panel", Panel}, {"raised", PanelRaised}, {"active", PanelActive}, {"border", Border}, {"gold", Gold}, {"copper", Copper},
		{"ember", Ember}, {"text", Text}, {"dim", TextDim}, {"danger", Danger}, {"good", Good}} {
		x := 24 + float32(i)*88
		k.fill(Rect{x, 212, 72, 40}, sw.c)
		k.line(Rect{x, 212, 72, 40}, BorderWidth, Border)
		k.Label(x, 256, sw.name, Small, Plain, TextDim)
	}

	// Buttons: a row for each kind, a column for each state.
	head(24, 296, "BUTTONS")
	states := []struct {
		name string
		s    state
		ring bool
		can  bool
	}{{"idle", idle, false, true}, {"hover", hovered, false, true}, {"pressed", pressed, false, true},
		{"keyboard", idle, true, true}, {"disabled", idle, false, false}}
	for c, st := range states {
		k.Label(24+float32(c)*200, 318, st.name, Small, Plain, TextDim)
	}
	for r, kind := range []struct {
		label string
		kind  Kind
	}{{"JOIN A GAME", Quiet}, {"PLAY ALONE", Primary}, {"QUIT", Destructive}} {
		for c, st := range states {
			box := Rect{24 + float32(c)*200, 340 + float32(r)*64, 184, ButtonHeight}
			k.as(st.s, st.ring, func() { k.Button(box, kind.label, kind.kind, st.can) })
		}
	}

	// Slots.
	head(24, 544, "SLOTS")
	block := func(c color.RGBA) func(rl.Rectangle) {
		return func(b rl.Rectangle) { rl.DrawRectangleRounded(b, 0.2, 4, c) }
	}
	slots := []struct {
		name string
		s    Slot
		st   state
		ring bool
	}{
		{"empty", Slot{}, idle, false},
		{"filled", Slot{Key: "1", Draw: block(color.RGBA{0x9A, 0x6B, 0x3E, 255})}, idle, false},
		{"hover", Slot{Key: "2", Draw: block(color.RGBA{0x8E, 0x3A, 0x2C, 255})}, hovered, false},
		{"selected", Slot{Key: "3", Draw: block(color.RGBA{0x8A, 0x8A, 0x86, 255}), Selected: true}, idle, false},
		{"waiting", Slot{Key: "4", Draw: block(color.RGBA{0x5A, 0x7A, 0x3A, 255}), Cooling: 0.6}, idle, false},
		{"stack", Slot{Draw: block(color.RGBA{0xC9, 0xB5, 0x7A, 255}), Count: 64}, idle, false},
		{"quality", Slot{Draw: block(color.RGBA{0x55, 0x6B, 0x8A, 255}), Edge: Ember}, idle, false},
		{"keyboard", Slot{Key: "8", Draw: block(color.RGBA{0x3F, 0x6B, 0x3A, 255})}, idle, true},
	}
	for i, sl := range slots {
		box := Rect{24 + float32(i)*88, 566, SlotSize, SlotSize}
		k.as(sl.st, sl.ring, func() { k.Slot(box, sl.s) })
		k.Label(box.X, 634, sl.name, Small, Plain, TextDim)
	}

	// Fields.
	head(24, 676, "FIELDS")
	k.as(idle, false, func() {
		k.Field(Rect{24, 722, 280, FieldHeight}, &Field{Label: "YOUR NAME", Text: "Ktrl", Max: 24})
		on := &Field{Label: "THE SERVER'S ADDRESS", Text: "192.168.1.115", Max: 80, on: true}
		k.caretT = 0
		k.drawField(Rect{328, 722, 280, FieldHeight}, on, false)
		k.drawField(Rect{632, 722, 280, FieldHeight}, &Field{Label: "PASSWORD", Text: "hearth", Max: 64, Secret: true}, false)
	})

	// Sliders.
	head(944, 690, "SLIDERS")
	for i, sl := range []struct {
		share float32
		s     state
		ring  bool
		can   bool
	}{{0.8, idle, false, true}, {0.5, hovered, false, true}, {0.35, idle, true, true}, {0.65, idle, false, false}} {
		box := Rect{944 + float32(i%2)*164, 710 + float32(i/2)*52, 144, MinTarget}
		k.as(sl.s, false, func() { k.Slider(box, sl.share, 0.05, sl.can, sl.ring) })
	}

	// Small parts.
	head(24, 800, "TAGS, KEYS AND BARS")
	x := float32(24)
	x += k.Tag(x, 822, "BUILD MODE", Gold, TextOnLight) + 12
	x += k.Tag(x, 822, "UP TO DATE", faded(Good, 0.25), Good) + 12
	x += k.KeyCap(x, 822, "B") + 8
	x += k.KeyCap(x, 822, "ESC") + 8
	k.Label(x, 827, "Close", Small, Plain, TextDim)
	k.Bar(Rect{420, 826, 220, 16}, 0.72, Danger)
	k.Bar(Rect{664, 826, 220, 16}, 0.4, Gold)
	k.Bar(Rect{908, 826, 120, 16}, 0, Gold)

	// A panel, with a tooltip on one of its slots.
	head(1040, 296, "A PANEL AND A TOOLTIP")
	p := Rect{1040, 318, 216, 232}
	k.Panel(p)
	k.Label(p.X+16, p.Y+16, "BLOCKS", Heading, Display, Gold)
	k.Rule(p.X+16, p.Y+48, p.W-32)
	h := k.Lines(p.X+16, p.Y+60, p.W-32, "Left button breaks. Right button places. The wheel changes the size.", Body, Plain, Text)
	anchor := Rect{p.X + 16, p.Y + 76 + h, SlotSize, SlotSize}
	k.as(idle, false, func() { k.Slot(anchor, Slot{Key: "2", Draw: block(color.RGBA{0x8E, 0x3A, 0x2C, 255}), Selected: true}) })
	// The tooltip is shown under the panel, so that both can be seen.
	k.ShowTooltip(Rect{p.X + p.W - 140, p.Y + p.H + 120, 0, 0}, "Brick", "A block for walls. Free on your own land.")
}
