package ui

import (
	"image/color"
	"testing"
)

// The launcher's words can be read on every body they are drawn on, and
// over the brightest and the darkest art behind a panel.
func TestSlateCanBeRead(t *testing.T) {
	for _, art := range []color.RGBA{{0, 0, 0, 255}, {255, 255, 255, 255}} {
		panel := over(Slate.Panel, art)
		for _, on := range []color.RGBA{panel, Slate.Raised, Slate.Active, Slate.Hover} {
			for _, word := range []color.RGBA{Slate.Text, Slate.Dim, Slate.Gold, Danger} {
				if c := Contrast(word, on); c < 4.5 {
					t.Errorf("%v on %v: contrast %.2f, want 4.5", word, on, c)
				}
			}
		}
	}
	// PLAY and JOIN are large, bold words: they need 3.
	for _, body := range []color.RGBA{Slate.PlayTop, Slate.PlayFoot, lit(Slate.PlayTop, 0.08)} {
		if c := Contrast(Slate.PlayText, body); c < 3 {
			t.Errorf("PLAY on %v: contrast %.2f, want 3", body, c)
		}
	}
}

// Orange #FF8A24 and red are for danger: no part of the look is near them.
func TestSlateKeepsDangerColoursForDanger(t *testing.T) {
	near := func(a, b color.RGBA) bool {
		d := func(x, y uint8) int { return max(int(x), int(y)) - min(int(x), int(y)) }
		return d(a.R, b.R)+d(a.G, b.G)+d(a.B, b.B) < 60
	}
	s := Slate
	for _, c := range []color.RGBA{s.Panel, s.Raised, s.Active, s.Hover, s.Edge, s.Gold, s.Text, s.Dim, s.Well, s.Ground, s.PlayTop, s.PlayFoot, s.PlayEdge, s.PlayText} {
		if near(c, Ember) || near(c, Danger) {
			t.Errorf("%v is too near a danger colour", c)
		}
	}
}

// The game's kit draws as it did before there were looks, and a warning
// looks the same in both.
func TestTheGameKeepsItsLook(t *testing.T) {
	game, launcher := &Kit{}, &Kit{theme: &Slate}
	for _, kind := range []Kind{Quiet, Primary, Destructive, Positive} {
		for _, s := range []state{idle, hovered, pressed, disabled} {
			b, e, w := buttonColours(kind, s)
			if gb, ge, gw := game.buttonColours(kind, s); gb != b || ge != e || gw != w {
				t.Errorf("the game's button %d in state %d changed", kind, s)
			}
			if lb, _, lw := launcher.buttonColours(kind, s); kind == Destructive && s != disabled && (lb != b || lw != w) {
				t.Errorf("the launcher's warning button in state %d is not the kit's", s)
			}
		}
	}
	box := Rect{0, 0, 200, 48}
	if game.round(box) != round(box) || launcher.round(box) != 0.5 {
		t.Errorf("corners: game %v, launcher %v", game.round(box), launcher.round(box))
	}
}

func TestAPictureCoversItsBox(t *testing.T) {
	for _, c := range []struct {
		tw, th, w, h float32
		want         Rect
	}{
		{200, 100, 100, 100, Rect{50, 0, 100, 100}},
		{100, 200, 100, 100, Rect{0, 50, 100, 100}},
		{160, 90, 320, 180, Rect{0, 0, 160, 90}},
	} {
		if got := Cover(c.tw, c.th, c.w, c.h); got != c.want {
			t.Errorf("Cover(%v, %v, %v, %v) = %v, want %v", c.tw, c.th, c.w, c.h, got, c.want)
		}
	}
	if corner(12, 12) != 0 || corner(12, 0) != 12 || corner(12, 40) != 0 {
		t.Error("a round corner does not run from the full radius to nothing")
	}
}
