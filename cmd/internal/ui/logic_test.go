package ui

import (
	"image/color"
	"math"
	"strings"
	"testing"
)

func TestTextCanBeRead(t *testing.T) {
	// Every pair of colours the kit puts text on. 4.5 is the least for
	// text; a panel is partly clear, so it is tried over a dark world and
	// over a bright one.
	dark, bright := color.RGBA{20, 30, 20, 255}, color.RGBA{0x9F, 0xB3, 0x9B, 255}
	for _, under := range []color.RGBA{dark, bright} {
		for _, world := range []bool{false, true} {
			panel := over(Panel, under)
			if world { // a full-screen menu dims the world first
				panel = over(Panel, over(Scrim, under))
			}
			for name, text := range map[string]color.RGBA{"Text": Text, "TextDim": TextDim, "Gold": Gold, "Good": Good, "Danger": Danger, "Ember": Ember, "Cream": Cream} {
				if c := Contrast(text, panel); c < 4.5 {
					t.Errorf("%s on a panel over %v (dimmed %v) has contrast %.2f", name, under, world, c)
				}
			}
		}
	}
	pairs := []struct {
		name     string
		text, on color.RGBA
	}{
		{"Text on a raised part", Text, PanelRaised}, {"TextDim on a raised part", TextDim, PanelRaised},
		{"Gold on a raised part", Gold, PanelRaised}, {"Gold on an active part", Gold, PanelActive},
		{"Text on an active part", Text, PanelActive}, {"text on copper", TextOnLight, Copper},
		{"text on gold", TextOnLight, Gold}, {"text on a lit copper", TextOnLight, lit(Copper, 0.18)},
		{"a destructive label", DangerText, DangerPanel}, {"Text on the ground", Text, Ground},
		{"TextDim on the ground", TextDim, Ground}, {"Ember on the ground", Ember, Ground},
		{"Text in a bar's well", Text, Well}, {"Cream on the ground", Cream, Ground},
	}
	for _, p := range pairs {
		if c := Contrast(p.text, p.on); c < 4.5 {
			t.Errorf("%s has contrast %.2f", p.name, c)
		}
	}
	if c := Contrast(color.RGBA{255, 255, 255, 255}, color.RGBA{0, 0, 0, 255}); math.Abs(c-21) > 0.01 {
		t.Errorf("white on black is %.2f", c)
	}
}

func TestSizes(t *testing.T) {
	for _, v := range []int{Radius, ButtonHeight, FieldHeight, SlotSize, MinTarget, ShadowReach} {
		if v%2 != 0 {
			t.Errorf("%d is not on the grid", v)
		}
	}
	for _, v := range []int{ButtonHeight, FieldHeight, SlotSize, MinTarget, ShadowReach} {
		if v%Grid != 0 {
			t.Errorf("%d is not a multiple of the grid", v)
		}
	}
	if ButtonHeight < MinTarget || FieldHeight < MinTarget || SlotSize < MinTarget {
		t.Error("a part a player presses is smaller than the least target")
	}
	if Small < 13 || !(Small < Body && Body < Heading && Heading < Title) {
		t.Error("the sizes of type are out of order")
	}
	for in, want := range map[float32]float32{0: 1, 0.5: 1, 1: 1, 1.25: 1.25, 1.5: 1.5, 3: 3, 4: 3, float32(math.NaN()): 1, float32(math.Inf(1)): 3} {
		if got := ClampScale(in); got != want {
			t.Errorf("a scale of %v is drawn at %v, want %v", in, got, want)
		}
	}
}

func TestHowAPartLooks(t *testing.T) {
	for _, c := range []struct {
		can, over, down bool
		want            state
	}{
		{true, false, false, idle}, {true, true, false, hovered}, {true, true, true, pressed},
		{true, false, true, idle}, // the button is down somewhere else
		{false, true, true, disabled}, {false, false, false, disabled},
	} {
		if got := look(c.can, c.over, c.down); got != c.want {
			t.Errorf("look(%v, %v, %v) = %v, want %v", c.can, c.over, c.down, got, c.want)
		}
	}
	if faded(Text, DisabledAlpha).A > 128 || faded(Text, DisabledAlpha).A < 100 {
		t.Errorf("a disabled part is %d of 255 opaque", faded(Text, DisabledAlpha).A)
	}
	if got := lit(Copper, 0.2); got.R <= Copper.R || got.G <= Copper.G || got.A != 255 {
		t.Errorf("a lit copper is %v", got)
	}
	if got := lit(color.RGBA{250, 250, 250, 255}, 1); got != (color.RGBA{255, 255, 255, 255}) {
		t.Errorf("a colour lit all the way is %v", got)
	}
}

func TestEnterUsesOnlyAPartWhoseRingShows(t *testing.T) {
	box := Rect{0, 0, 40, 40}
	// The keyboard was used last: the ring shows, and Enter uses the part.
	k := &Kit{focus: focus{at: 0}, mx: -1, my: -1, activate: true, keys: true}
	if _, ringed, used := k.part(box, true); !ringed || !used {
		t.Errorf("with the ring showing: ringed %v, used %v", ringed, used)
	}
	// The pointer moved: the ring is hidden, and Enter uses nothing.
	k = &Kit{focus: focus{at: 0}, mx: -1, my: -1, activate: true, keys: false}
	if _, ringed, used := k.part(box, true); ringed || used {
		t.Errorf("with the ring hidden: ringed %v, used %v", ringed, used)
	}
	// A part that cannot be used is never used.
	k = &Kit{focus: focus{at: 0}, mx: 5, my: 5, released: true, activate: true, keys: true}
	if s, _, used := k.part(box, false); used || s != disabled {
		t.Errorf("a part that cannot be used: state %v, used %v", s, used)
	}
	// The pointer uses the part it is released on.
	k = &Kit{focus: focus{at: -1}, mx: 5, my: 5, released: true}
	if _, _, used := k.part(box, true); !used {
		t.Error("a click did not use the part")
	}
}

func TestDroppingFocusHandsTheKeysBackToTheScreen(t *testing.T) {
	k := &Kit{keys: true, focus: focus{at: 2}}
	k.DropFocus()
	if k.Keys() || k.focus.at != -1 {
		t.Fatalf("keyboard focus remains: keys %v, part %d", k.Keys(), k.focus.at)
	}
}

func TestEveryButtonLabelHasTextContrast(t *testing.T) {
	for _, kind := range []Kind{Quiet, Primary, Destructive, Positive} {
		for _, state := range []state{idle, hovered, pressed, disabled} {
			body, _, word := buttonColours(kind, state)
			if c := Contrast(word, body); c < 4.5 {
				t.Errorf("kind %d in state %d has text contrast %.2f", kind, state, c)
			}
		}
	}
}

// frame draws parts for one frame and reports which one has the keyboard.
func frame(f *focus, move int, can ...bool) int {
	f.begin(move)
	on := -1
	for i, c := range can {
		if f.take(c) {
			on = i
		}
	}
	return on
}

func TestTheKeyboardMovesBetweenParts(t *testing.T) {
	f := &focus{at: -1}
	all := []bool{true, true, true}
	if got := frame(f, 0, all...); got != -1 {
		t.Fatalf("before any key the keyboard is on part %d", got)
	}
	// Tab goes forward and round; back goes the other way.
	for i, want := range []int{0, 1, 2, 0} {
		if got := frame(f, +1, all...); got != want {
			t.Fatalf("Tab %d went to part %d, want %d", i+1, got, want)
		}
	}
	for i, want := range []int{2, 1, 0, 2} {
		if got := frame(f, -1, all...); got != want {
			t.Fatalf("back %d went to part %d, want %d", i+1, got, want)
		}
	}
	// Back from nowhere goes to the last part.
	f = &focus{at: -1}
	frame(f, 0, all...)
	if got := frame(f, -1, all...); got != 2 {
		t.Errorf("back from nowhere went to part %d", got)
	}
	// A part that cannot be used is skipped.
	f = &focus{at: -1}
	mixed := []bool{true, false, true}
	frame(f, 0, mixed...)
	if got := frame(f, +1, mixed...); got != 0 {
		t.Errorf("the first Tab went to part %d", got)
	}
	if got := frame(f, +1, mixed...); got != 2 {
		t.Errorf("Tab did not skip the part that cannot be used: part %d", got)
	}
	// A screen with fewer parts than the last does not lose the keyboard.
	if got := frame(f, 0, true); got != -1 {
		// The frame that shrinks still counts the old parts.
		t.Logf("the frame that shrinks has the keyboard on part %d", got)
	}
	if got := frame(f, 0, true); got != 0 {
		t.Errorf("after a screen got smaller the keyboard is on part %d", got)
	}
	// A screen with no parts, then parts again.
	frame(f, 0)
	frame(f, 0)
	if f.at != -1 {
		t.Errorf("with no parts the keyboard is on part %d", f.at)
	}
	frame(f, 0, all...)
	if got := frame(f, +1, all...); got != 0 {
		t.Errorf("Tab on a new screen went to part %d", got)
	}
	f.drop()
	if got := frame(f, 0, all...); got != -1 {
		t.Errorf("after the pointer took over the keyboard is on part %d", got)
	}
}

func TestWrap(t *testing.T) {
	width := func(s string) float32 { return float32(len(s)) } // one unit a letter
	for _, c := range []struct {
		text string
		w    float32
		want string
	}{
		{"a cone in front of you", 10, "a cone in|front of|you"},
		{"short", 10, "short"},
		{"", 10, ""},
		{"exactly ten", 11, "exactly ten"},
		{"averyverylongword and more", 6, "averyverylongword|and|more"},
		{"two\nparagraphs here", 20, "two|paragraphs here"},
		{"  many   spaces  ", 20, "many spaces"},
	} {
		if got := strings.Join(Wrap(c.text, c.w, width), "|"); got != c.want {
			t.Errorf("Wrap(%q, %v) = %q, want %q", c.text, c.w, got, c.want)
		}
	}
}

func TestWhereATooltipGoes(t *testing.T) {
	const w, h = 1280, 720
	// Above the anchor and centred on it.
	a := Rect{600, 400, 64, 64}
	if got := TooltipPlace(a, 200, 80, w, h); got != (Rect{532, 312, 200, 80}) {
		t.Errorf("in the open: %v", got)
	}
	// No room above: below.
	if got := TooltipPlace(Rect{600, 20, 64, 64}, 200, 80, w, h); got.Y != 92 {
		t.Errorf("at the top edge: %v", got)
	}
	// At the sides it stays on the screen.
	if got := TooltipPlace(Rect{0, 400, 64, 64}, 200, 80, w, h); got.X != 8 {
		t.Errorf("at the left edge: %v", got)
	}
	if got := TooltipPlace(Rect{1240, 400, 40, 64}, 200, 80, w, h); got.X+got.W != w-8 {
		t.Errorf("at the right edge: %v", got)
	}
	// It never covers its anchor when there is room.
	for _, anchor := range []Rect{{600, 400, 64, 64}, {600, 20, 64, 64}, {600, 640, 64, 64}} {
		got := TooltipPlace(anchor, 200, 80, w, h)
		if got.Y < anchor.Y+anchor.H && got.Y+got.H > anchor.Y {
			t.Errorf("the tooltip %v covers its anchor %v", got, anchor)
		}
	}
	if !a.Has(600, 400) || a.Has(664, 400) || a.Has(599, 400) || a.Inset(4) != (Rect{604, 404, 56, 56}) {
		t.Error("a box does not know what is in it")
	}
}

// The table of scales in "Window and scale", docs/ui.md (issue #92).
func TestTheScaleFollowsTheWindow(t *testing.T) {
	for _, c := range []struct {
		w, h int
		want float32
	}{
		{1024, 600, 1}, {1280, 720, 1}, {1366, 768, 1}, {1600, 900, 1.25},
		{1920, 1080, 1.5}, {2560, 1440, 2}, {3440, 1440, 2}, {3840, 2160, 3},
		{800, 500, 1},   // smaller than the least window: never below 1
		{7680, 4320, 3}, // never above the most
		{0, 0, 1},
	} {
		if got := AutoScale(c.w, c.h, 0); got != c.want {
			t.Errorf("%dx%d is drawn at %v, want %v", c.w, c.h, got, c.want)
		}
	}
	// The player's choice moves the scale, within what fits.
	for _, c := range []struct {
		w, h   int
		offset float32
		want   float32
	}{
		{1920, 1080, -0.5, 1}, {1920, 1080, 0.5, 1.75}, {1920, 1080, 1, 1.75},
		{1280, 720, 0.5, 1}, {1024, 600, 1, 1}, {1280, 720, -0.5, 1},
		{3840, 2160, 1, 3},
	} {
		if got := AutoScale(c.w, c.h, c.offset); got != c.want {
			t.Errorf("%dx%d with %+v is drawn at %v, want %v", c.w, c.h, c.offset, got, c.want)
		}
	}
}
