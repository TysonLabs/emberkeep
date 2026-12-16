package main

import (
	"testing"

	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/build"
)

func TestWhereTheBuildBarGoes(t *testing.T) {
	n := len(build.Palette)
	for _, screen := range [][2]float32{{1280, 720}, {1920, 1080}, {1280 / 1.5, 720 / 1.5}} {
		w, h := screen[0], screen[1]
		p := planBar(n, w, h)
		// Bottom centre, and all of it on the screen.
		if mid := p.panel.X + p.panel.W/2; mid != w/2 {
			t.Errorf("on %v the bar is centred on %v", screen, mid)
		}
		if p.panel.X < 0 || p.panel.Y < 0 || p.panel.Y+p.panel.H != h-ui.BarMargin {
			t.Errorf("on %v the bar is at %v", screen, p.panel)
		}
		if len(p.slots) != n {
			t.Fatalf("%d slots for %d blocks", len(p.slots), n)
		}
		for i, s := range p.slots {
			// Each slot is the kit's slot, inside the panel, under the
			// first line and clear of the next slot.
			if s.W != ui.SlotSize || s.H != ui.SlotSize {
				t.Errorf("slot %d is %v by %v", i, s.W, s.H)
			}
			if s.X < p.panel.X+barPad || s.X+s.W > p.panel.X+p.panel.W-barPad || s.Y < p.head+barHead {
				t.Errorf("slot %d at %v is not inside the panel %v", i, s, p.panel)
			}
			if i > 0 && s.X-(p.slots[i-1].X+ui.SlotSize) != barGap {
				t.Errorf("slots %d and %d are %v apart", i-1, i, s.X-(p.slots[i-1].X+ui.SlotSize))
			}
		}
		// The names fit under the slots, inside the panel.
		if p.names < p.slots[0].Y+ui.SlotSize || p.names+float32(ui.Small) > p.panel.Y+p.panel.H {
			t.Errorf("the names at %v are not between the slots and the edge of %v", p.names, p.panel)
		}
	}
	// Everything is on the grid.
	p := planBar(n, 1280, 720)
	for _, v := range []float32{p.panel.W, p.panel.H, p.slots[0].X - p.panel.X, p.slots[0].Y - p.panel.Y, p.names - p.panel.Y} {
		if int(v)%ui.Grid != 0 || v != float32(int(v)) {
			t.Errorf("%v is not on the grid", v)
		}
	}
	if title("planks") != "Planks" || title("") != "" || title("Brick") != "Brick" {
		t.Error("a name is not given its large first letter")
	}
}
