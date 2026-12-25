package main

import (
	"strings"
	"testing"

	kit "github.com/TysonLabs/emberkeep/cmd/internal/ui"
)

func TestTheHighlightsInTheLauncherAreRight(t *testing.T) {
	h, err := parseHighlights(highlightsJSON)
	if err != nil {
		t.Fatalf("highlights.json: %v", err)
	}
	found := false
	for _, n := range loadNotes() {
		found = found || n.Version == h.Version
	}
	if !found {
		t.Errorf("the highlights are of %q, which has no note", h.Version)
	}
	have := map[string]bool{}
	for _, path := range artPaths() {
		if _, err := readArt(path); err != nil {
			t.Errorf("%s: %v", path, err)
		}
		name, _, _ := strings.Cut(path, ".")
		have[name] = true
	}
	for _, c := range h.Cards {
		if !have[c.Picture] {
			t.Errorf("%q has no picture %q", c.Title, c.Picture)
		}
	}
}

func TestHighlightsFollowTheNewestNote(t *testing.T) {
	own, err := parseHighlights(highlightsJSON)
	if err != nil {
		t.Fatal(err)
	}
	if got := highlightsOf([]note{{Version: own.Version, Title: "T", New: []string{"a"}}}, "0.0.0"); got.Cards[0].Picture == "" || got.Short != own.Short {
		t.Errorf("the version of the pictures has %+v", got)
	}
	// A newer version with no pictures yet shows its own new things, and
	// never the notice for grown-ups.
	n := note{Version: "99.0.0", Title: "Soon", New: []string{"Grown-ups first: worlds do not open.", "A boat", "A kite"}, Better: []string{"Faster", "Louder", "Softer"}}
	got := highlightsOf([]note{n}, "0.0.0")
	if got.Short != "Soon" || len(got.Cards) != cardsMax-1 || got.Cards[0].Line != "A boat" {
		t.Errorf("a version with no pictures has %+v", got)
	}
	if got := highlightsOf(nil, ""); len(got.Cards) != 0 {
		t.Errorf("no notes: %+v", got)
	}
}

func TestHighlightCardsFit(t *testing.T) {
	for _, size := range [][2]float32{{1280, 720}, {1024, 600}} {
		x, w := contentOf(size[0])
		box := kit.Rect{X: x, Y: bodyTop, W: w, H: size[1] - bodyTop - pageFoot}
		for n := 1; n <= cardsMax; n++ {
			for i, r := range highlightRects(box, n) {
				if r.X+r.W > box.X+box.W+0.1 || r.Y+r.H > box.Y+box.H+0.1 || r.H < 200 || r.W < 230 {
					t.Errorf("%v: card %d of %d: %v", size, i, n, r)
				}
			}
		}
	}
}
