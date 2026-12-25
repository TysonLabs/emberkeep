package main

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	kit "github.com/TysonLabs/emberkeep/cmd/internal/ui"
)

// The highlights of What's New: a few pictures a child can look at, for
// the newest version (issue #540). They are a file of their own, so
// notes.json keeps the form it has.

//go:embed highlights.json
var highlightsJSON []byte

// highlights are the pictures of one version.
type highlights struct {
	Version string      `json:"version"` // the version of the note they belong to
	Short   string      `json:"short"`   // what Home's button says of it
	Cards   []highlight `json:"cards"`
}

// highlight is one card: a picture in art, with no ending, and a few words.
type highlight struct {
	Picture string `json:"picture,omitempty"`
	Title   string `json:"title"`
	Line    string `json:"line"`
}

// The most and the fewest cards, and the most letters of a card's words:
// they fit the smallest window.
const (
	cardsMin, cardsMax = 3, 5
	cardTitleMax       = 24
	cardLineMax        = 50
	cardShortMax       = 30
)

func parseHighlights(b []byte) (highlights, error) {
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	var h highlights
	if err := dec.Decode(&h); err != nil {
		return highlights{}, err
	}
	if h.Version == "" || h.Short == "" || len([]rune(h.Short)) > cardShortMax {
		return highlights{}, errors.New("the version or the short line is missing or too long")
	}
	if len(h.Cards) < cardsMin || len(h.Cards) > cardsMax {
		return highlights{}, fmt.Errorf("%d cards, want %d to %d", len(h.Cards), cardsMin, cardsMax)
	}
	for i, c := range h.Cards {
		if c.Title == "" || c.Line == "" || len([]rune(c.Title)) > cardTitleMax || len([]rune(c.Line)) > cardLineMax {
			return highlights{}, fmt.Errorf("card %d has a title or a line that is missing or too long", i+1)
		}
	}
	return h, nil
}

// highlightsOf gives the highlights of the newest note: the ones in the
// launcher if they are of that version, or else its first new things,
// with no pictures. What is for grown-ups is on their own tab.
func highlightsOf(notes []note, build string) highlights {
	if len(notes) == 0 {
		return highlights{}
	}
	n := notes[0]
	if h, err := parseHighlights(highlightsJSON); err != nil {
		llog.Printf("the highlights of What's new could not be read: %v", err)
	} else if h.Version == n.Version || h.Version == noteVersion(n, build) {
		return h
	}
	h := highlights{Version: n.Version, Short: n.Title}
	for _, item := range append(append([]string(nil), n.New...), n.Better...) {
		if len(h.Cards) == cardsMax-1 {
			break
		}
		if !strings.HasPrefix(strings.ToLower(item), "grown-ups") {
			h.Cards = append(h.Cards, highlight{Line: item})
		}
	}
	return h
}

// highlightRects places the cards: two in a row, or three when that fills
// the rows better.
func highlightRects(box kit.Rect, n int) []kit.Rect {
	cols := 2
	if n == 3 || n > 4 {
		cols = 3
	}
	return gridRects(box, n, cols, 340)
}

// drawHighlights draws the cards of the newest version.
func (u *ui) drawHighlights(box kit.Rect) {
	k := u.kit
	for i, r := range highlightRects(box, len(u.high.Cards)) {
		c := u.high.Cards[i]
		k.Card(r)
		if c.Title == "" { // a line of the notes, with no picture
			k.Icon(r.X+20, r.Y+20, 28, kit.IconBell, slate.Gold)
			u.linesIn(r.X+20, r.Y+62, r.W-40, r.H-76, c.Line)
			continue
		}
		foot := float32(78)
		if lines := kit.Wrap(c.Line, r.W-36, func(t string) float32 { return k.Measure(t, kit.Body, kit.Plain) }); len(lines) > 1 {
			foot += 22
		}
		k.Picture(kit.Rect{X: r.X + 8, Y: r.Y + 8, W: r.W - 16, H: r.H - foot - 8}, u.art[c.Picture])
		y := r.Y + r.H - foot + 10
		k.Label(r.X+18, y, c.Title, kit.Item, kit.Strong, slate.Text)
		k.Lines(r.X+18, y+32, r.W-36, c.Line, kit.Body, kit.Plain, slate.Dim)
	}
}

// linesIn draws text in a width, cut with "…" to the lines a height holds.
func (u *ui) linesIn(x, y, w, h float32, text string) {
	k := u.kit
	const step = 22
	lines := kit.Wrap(text, w, func(t string) float32 { return k.Measure(t, kit.Body, kit.Plain) })
	if fits := max(1, int(h/step)); len(lines) > fits {
		lines = append(lines[:fits-1:fits-1], u.clip(lines[fits-1]+" …", w, kit.Body, kit.Plain))
	}
	for i, l := range lines {
		k.Label(x, y+float32(i)*step, l, kit.Body, kit.Plain, slate.Text)
	}
}
