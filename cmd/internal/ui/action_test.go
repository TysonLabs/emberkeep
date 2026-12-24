package ui

import (
	"image/color"
	"strings"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/progress"
)

func TestTheFightingBarIsCentredAtTheBottom(t *testing.T) {
	row := FightRow(3, 1280, 720)
	for i, x := range []float32{536, 608, 680} {
		if row[i] != (Rect{X: x, Y: 616, W: SlotSize, H: SlotSize}) {
			t.Errorf("slot %d is %+v, want 64 by 64 at %v, 616", i, row[i], x)
		}
	}
	// Six slots, as the bar may grow to: from 428 to 852.
	six := FightRow(6, 1280, 720)
	if six[0].X != 428 || six[5].X+six[5].W != 852 {
		t.Errorf("six slots run from %v to %v", six[0].X, six[5].X+six[5].W)
	}
	// The key caps and the names fit above the bottom: names end 9 up.
	if row[0].Y+FightCapDrop+FightCapTall != row[0].Y+row[0].H+10 {
		t.Error("the key cap does not overlap the slot's foot by 10")
	}
	if row[0].Y+FightNameFoot != 720-9 || FightNameDrop != 694-616 {
		t.Errorf("the names end at %v", row[0].Y+FightNameFoot)
	}
	band := FightBand(3, 1280, 720)
	if band != (Rect{X: 536, Y: 580, W: 208, H: 131}) {
		t.Errorf("the bar's band is %+v, want from the pill at 580 to the names' foot", band)
	}
	// The travel prompt sits 20 above the pill, where it was above the
	// old panel.
	if p := PromptAbove(band.Y, 120, 1280); p.Y != 524 || p.X != 580 || p.Y+p.H != band.Y-PromptGap {
		t.Errorf("the prompt is %+v", p)
	}
	if len(FightRow(0, 1280, 720)) != 0 {
		t.Error("a bar of no slots has slots")
	}
}

func TestHowAFightingSlotLooks(t *testing.T) {
	ready := lookOf(Action{}, false)
	if ready.body != PanelRaised || ready.edge != Border || ready.width != 1 || ready.tint != White || ready.drop != 0 || ready.name != TextDim {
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
	if aimed.edge != Gold || aimed.width != 2 || !aimed.pointer || aimed.name != Gold || aimed.glow {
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
		{"mode pill", PillText, 15},
		{"slot name", SlotName, 16},
		{"key cap", SlotKey, 19},
		{"health", HealthText, 21},
		{"clean-dodge count", TallyCount, 28},
		{"clean-dodge count, popping", TallyPop, 33},
		{"wait seconds", WaitTime, 33},
	} {
		if c.got != c.want {
			t.Errorf("the %s is %v px, want %v", c.name, c.got, c.want)
		}
	}
	// The boxes stay as they were, and the type fits in them: the key in
	// its cap, the words in the pill, the names above the bottom.
	if FightCapTall != 20 || FightPillTall != 24 || SlotSize != 64 {
		t.Error("a box of the fighting bar changed size")
	}
	if SlotKey > FightCapTall || PillText > FightPillTall {
		t.Error("the type is taller than its box")
	}
	if FightNameDrop+float32(SlotName) > FightNameFoot {
		t.Errorf("the names end %v below the slots, past %v", FightNameDrop+float32(SlotName), FightNameFoot)
	}
	// The shared key hints elsewhere keep the small size.
	if Small != 13 {
		t.Errorf("small is %v", Small)
	}
}

// barMeasure measures the strong face as Kit.Measure does, with no window.
func barMeasure(t *testing.T) func(string, Size) float32 {
	t.Helper()
	const px = 64
	g := glyphs()
	info := rl.LoadFontData(strongFace, px, g, int32(len(g)), 0)
	if len(info) != len(g) {
		t.Fatalf("%d letters of %d", len(info), len(g))
	}
	wide := map[rune]float32{}
	for _, l := range info {
		wide[rune(l.Value)] = float32(l.AdvanceX)
	}
	return func(text string, size Size) (w float32) {
		for _, r := range text {
			w += wide[r]
		}
		return w * float32(size) / px
	}
}

// No name on the bar reaches its neighbour's, whichever skills are beside each
// other: each stays in its own slot's pitch, whole and no smaller than need be.
func TestSlotNamesKeepClearOfEachOther(t *testing.T) {
	measure := barMeasure(t)
	pitch := FightRow(2, 1280, 720)
	apart := pitch[1].X - pitch[0].X
	long := 0
	for _, f := range progress.AllBuilt() {
		w := combat.Of(f)
		names := []string{w.Basic.Name, "Dodge"}
		for _, s := range w.Skills {
			names = append(names, s.Name)
		}
		for _, n := range names {
			lines, size := NameLines(n, measure)
			if strings.Join(lines, " ") != n {
				t.Errorf("%q is set as %q", n, lines)
			}
			if size < Small { // docs/ui.md: nothing is smaller
				t.Errorf("%q is only %v px", n, size)
			}
			for _, l := range lines {
				if got := measure(l, size) + 2*nameOutline; got > apart {
					t.Errorf("%q of %q is %.1f wide, and the slots are %v apart", l, n, got, apart)
				}
			}
			if len(lines) > 2 {
				t.Errorf("%q takes %d lines", n, len(lines))
			}
			if len(lines) == 2 {
				long++
			}
		}
	}
	if long == 0 {
		t.Error("no name is long: is this test measuring anything?")
	}
	if FightNameTwo < FightCapDrop+FightCapTall || FightNameTwo+FightNameStep+float32(Small)+nameOutline > FightFoot {
		t.Error("two lines run under the key cap or off the screen")
	}
}

// A slot whose second press is open does not look like one that is ready.
func TestAnOpenSecondPressShows(t *testing.T) {
	l := lookOf(Action{Again: true}, false)
	if l.edge != Gold || l.width != SelectWidth || !l.glow || l.name != Gold || l.pointer {
		t.Errorf("%+v", l)
	}
}
