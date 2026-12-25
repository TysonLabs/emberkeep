package ui

import (
	"image/color"
	"testing"
)

func TestTheFightingBarIsCentredAtTheBottom(t *testing.T) {
	// Five tiles, and the dodge after them, on the smallest screen and up.
	for _, size := range [][2]float32{{1024, 600}, {1280, 720}, {1097, 617}} {
		w, h := size[0], size[1]
		row := FightRow(6, w, h)
		if a, b := row[0].X, w-row[4].X-row[4].W; a != b {
			t.Errorf("on %v the tiles are %v from the left and %v from the right", size, a, b)
		}
		for i, r := range row {
			if r.Y+r.H != h-BarMargin || i > 0 && r.X != row[i-1].X+row[i-1].W+BarGap {
				t.Errorf("on %v slot %d is at %+v", size, i, r)
			}
		}
		if d := row[5]; d.W != DodgeWide || d.H != DodgeTall {
			t.Errorf("the dodge is %+v", d)
		}
	}
	// The dodge alone, with bare hands, is in the middle.
	if d := FightRow(1, 1280, 720)[0]; d.X+d.W/2 != 640 {
		t.Errorf("the dodge alone is at %+v", d)
	}
	band := FightBand(3, 1280, 720)
	if band.Y != 610 || band.Y+band.H != 704 {
		t.Errorf("the bar's band is %+v, want from the mode pill to the tiles' foot", band)
	}
	if p := PromptAbove(band.Y, 120, 1280); p.X != 580 || p.Y+p.H != band.Y-PromptGap {
		t.Errorf("the prompt is %+v", p)
	}
	if len(FightRow(0, 1280, 720)) != 0 {
		t.Error("a bar of no slots has slots")
	}
	// The icon and the key have each their own place in the tile.
	if IconDrop+IconSize > FightCapDrop || FightCapDrop+FightCapTall > SlotSize || float32(TileKey) > FightCapTall {
		t.Error("a tile's icon and key do not fit in it")
	}
}

func TestHowAFightingSlotLooks(t *testing.T) {
	ready := lookOf(Action{}, false)
	if ready.body != PanelRaised || ready.edge != Border || ready.width != 1 || ready.tint != White || ready.drop != 0 {
		t.Errorf("ready: %+v", ready)
	}
	hover := lookOf(Action{}, true)
	if hover.body != SlotHover || hover.edge != Gold || hover.width != 1 {
		t.Errorf("hover: %+v", hover)
	}
	pressed := lookOf(Action{Pressed: true}, true)
	if pressed.body != SlotPressed || pressed.edge != Gold || pressed.drop != 1 {
		t.Errorf("pressed: %+v", pressed)
	}
	aimed := lookOf(Action{Aimed: true}, false)
	if aimed.edge != Gold || aimed.width != 2 || !aimed.pointer || aimed.glow {
		t.Errorf("aimed: %+v", aimed)
	}
	for _, a := range []Action{{Ready: true}, {New: true}} {
		if l := lookOf(a, false); l.edge != Gold || l.width != 2 || !l.glow || l.pointer {
			t.Errorf("%+v: %+v", a, l)
		}
	}
	// Cooling: swept, the icon at 80%. With reduced motion: no sweep, the
	// icon dimmed further.
	cool := lookOf(Action{Wait: 0.5, Seconds: 3}, false)
	if !cool.sweep || cool.tint != coolingTint || cool.tint.A != 204 {
		t.Errorf("cooling: %+v", cool)
	}
	still := lookOf(Action{Wait: 0.5, Seconds: 3, Still: true}, false)
	if still.sweep || still.tint != stillTint {
		t.Errorf("cooling, reduced motion: %+v", still)
	}
	// A refused press flashes the seconds white; with reduced motion the
	// edge turns danger as well.
	if l := lookOf(Action{Seconds: 3, Flash: true}, false); l.number != White || l.edge != Border {
		t.Errorf("refused: %+v", l)
	}
	if l := lookOf(Action{Seconds: 3, Flash: true, Warn: true, Aimed: true}, false); l.edge != Danger || l.width != 2 {
		t.Errorf("refused, reduced motion: %+v", l)
	}
}

func TestTinted(t *testing.T) {
	if got := Tinted(Gold, White); got != Gold {
		t.Errorf("white tint changed gold to %v", got)
	}
	if got := Tinted(color.RGBA{200, 100, 50, 255}, color.RGBA{255, 255, 255, 204}); got != (color.RGBA{200, 100, 50, 204}) {
		t.Errorf("an 80%% tint gives %v", got)
	}
	if got := Tinted(color.RGBA{200, 100, 50, 255}, color.RGBA{0x80, 0x80, 0x80, 255}); got.R != 100 || got.A != 255 {
		t.Errorf("a dim tint gives %v", got)
	}
}

func TestTheFightingBarTypeMatchesTheMockUps(t *testing.T) {
	// The design answer on #162 (16 December 2026): each mock-up size
	// divided by 0.85, rounded.
	for _, c := range []struct {
		name      string
		got, want Size
	}{
		{"key in a tile", TileKey, Small},
		{"clean-dodge count", TallyCount, 28},
		{"clean-dodge count, popping", TallyPop, 33},
		{"wait seconds", WaitTime, 33},
	} {
		if c.got != c.want {
			t.Errorf("the %s is %v px, want %v", c.name, c.got, c.want)
		}
	}
	// The type fits in its boxes: the key in its cap and in the dodge's
	// pill, the words in the mode pill.
	if SlotSize != 64 || float32(TileKey) > FightCapTall || float32(Small) > FightPillTall || float32(TileKey) > DodgeTall {
		t.Error("the type is taller than its box, or a tile changed size")
	}
	// The shared key hints elsewhere keep the small size.
	if Small != 13 {
		t.Errorf("small is %v", Small)
	}
}

// A slot whose second press is open does not look like one that is ready.
func TestAnOpenSecondPressShows(t *testing.T) {
	l := lookOf(Action{Again: true}, false)
	if l.edge != Gold || l.width != SelectWidth || !l.glow || l.pointer {
		t.Errorf("%+v", l)
	}
}

// The dodge's shade goes down with its wait to nothing, and never stands still.
func TestTheDodgeShadeGoesToNothing(t *testing.T) {
	r := Rect{10, 20, 68, 28}
	for _, wait := range []float32{1, 0.4, 0.2, 0.1, 0} {
		if got := dodgeShade(r, wait); got.W != r.W*wait || got.X != r.X || got.H != r.H {
			t.Errorf("wait %v: the shade is %+v", wait, got)
		}
	}
}
