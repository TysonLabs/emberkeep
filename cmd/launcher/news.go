package main

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"image/color"
	"strings"
	"time"

	rl "github.com/gen2brain/raylib-go/raylib"

	kit "github.com/TysonLabs/emberkeep/cmd/internal/ui"
)

// What's new: the notes of each version, and the card on Home (issue #92
// phase 6; see "What's new" in docs/launcher.md and docs/ui.md).
//
// The notes are a file in the launcher, not a file of the release: the
// launcher is signed and updates itself every release, so its notes are
// current and need no network. A new kind of file in the release's list
// would also break every launcher already installed, which refuses kinds
// it does not know.

//go:embed notes.json
var notesJSON []byte

// nextVersion is the version of the notes of the release being made. The
// launcher shows it as its own version, or as "Coming next" in a build
// that is not a release.
const nextVersion = "next"

// note is what changed in one version.
type note struct {
	Version  string   `json:"version"`
	Date     string   `json:"date,omitempty"` // 2006-01-02; none for "next"
	Title    string   `json:"title"`
	New      []string `json:"new,omitempty"`
	Better   []string `json:"better,omitempty"`
	Fixed    []string `json:"fixed,omitempty"`
	GrownUps string   `json:"grown_ups,omitempty"`
}

// parseNotes reads the notes, newest first, and checks them: each has a
// version, a title and at least one item; a date, if any, is a day; and
// only the first may be "next".
func parseNotes(b []byte) ([]note, error) {
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	var list []note
	if err := dec.Decode(&list); err != nil {
		return nil, err
	}
	if dec.More() {
		return nil, errors.New("more than one list")
	}
	if len(list) == 0 {
		return nil, errors.New("no notes")
	}
	seen := map[string]bool{}
	for i, n := range list {
		at := fmt.Sprintf("note %d (%q)", i+1, n.Version)
		switch {
		case strings.TrimSpace(n.Version) == "":
			return nil, fmt.Errorf("note %d has no version", i+1)
		case n.Version == nextVersion && i > 0:
			return nil, fmt.Errorf("%s: only the first note may be %q", at, nextVersion)
		case seen[n.Version]:
			return nil, fmt.Errorf("%s: the version is there twice", at)
		case strings.TrimSpace(n.Title) == "":
			return nil, fmt.Errorf("%s has no title", at)
		}
		seen[n.Version] = true
		items := 0
		for _, part := range [][]string{n.New, n.Better, n.Fixed} {
			for _, item := range part {
				if strings.TrimSpace(item) == "" {
					return nil, fmt.Errorf("%s has an empty item", at)
				}
				items++
			}
		}
		if items == 0 {
			return nil, fmt.Errorf("%s has nothing new, better or fixed", at)
		}
		if n.Date == "" && n.Version != nextVersion {
			return nil, fmt.Errorf("%s has no date", at)
		}
		if _, err := time.Parse(time.DateOnly, n.Date); n.Date != "" && err != nil {
			return nil, fmt.Errorf("%s: the date is not a day such as 2026-12-15", at)
		}
	}
	return list, nil
}

// loadNotes gives the notes in the launcher, or none if they cannot be
// read: a test makes sure they can.
func loadNotes() []note {
	list, err := parseNotes(notesJSON)
	if err != nil {
		llog.Printf("the notes of What's new could not be read: %v", err)
		return nil
	}
	return list
}

// noteVersion gives the version a note is of: "next" is this launcher's
// own version, or "" in a build that is not a release.
func noteVersion(n note, build string) string {
	if n.Version != nextVersion {
		return n.Version
	}
	if build == "" || build == "0.0.0" {
		return ""
	}
	return build
}

// noteName gives a note's name, such as "Version 0.2.0" or "Coming next".
func noteName(n note, build string) string {
	if v := noteVersion(n, build); v != "" {
		return "Version " + v
	}
	return "Coming next"
}

// noteDate gives a note's day: "15 Dec", or long, "Released 15 December
// 2026". A note with no day has none, or "Not released yet" in a build
// that is not a release.
func noteDate(n note, build string, long bool) string {
	t, err := time.Parse(time.DateOnly, n.Date)
	switch {
	case err == nil && long:
		return "Released " + t.Format("2 January 2006")
	case err == nil:
		return t.Format("2 Jan")
	case noteVersion(n, build) == "":
		return "Not released yet"
	}
	return ""
}

// noteLine gives the line the Home card shows: the first new thing, or
// the first better or fixed one if nothing is new.
func noteLine(n note) string {
	for _, part := range [][]string{n.New, n.Better, n.Fixed} {
		if len(part) > 0 {
			return part[0]
		}
	}
	return ""
}

// openNews opens What's new at the newest note.
func (u *ui) openNews() {
	u.say("", false)
	u.newsAt, u.newsScroll = 0, 0
	u.show(atNews)
}

// moveNews chooses the note so many above or below the chosen one.
func (u *ui) moveNews(by int) {
	u.chooseNews(u.newsAt + by)
}

// chooseNews chooses a note, and shows its top.
func (u *ui) chooseNews(i int) {
	i = min(max(i, 0), len(u.notes)-1)
	if i != u.newsAt {
		u.newsAt, u.newsScroll = i, 0
	}
}

// The sizes of What's new, in design units, from the design.
const (
	newsTop      = 132
	newsListW    = 280
	newsGap      = 24
	newsRowH     = 56
	newsRowGap   = 8
	newsPad      = 28
	newsStep     = 48 // how far a turn of the wheel scrolls the notes
	newsCardNeed = 180
	newsCardGap  = 16
	noteHead     = kit.Size(28)
)

// drawNews draws What's new: the versions on the left, the chosen one's
// notes on the right.
func (u *ui) drawNews(s status) {
	k := u.kit
	x, w := u.content()
	u.pageHead(x, w, "What's new", "What changed in each version of Emberkeep.")
	if len(u.notes) == 0 {
		k.Lines(x, newsTop, w, "This launcher has no notes.", kit.Body, kit.Plain, kit.TextDim)
		return
	}
	switch {
	case rl.IsKeyPressed(rl.KeyUp) || rl.IsKeyPressed(rl.KeyLeft):
		k.DropFocus()
		u.moveNews(-1)
	case rl.IsKeyPressed(rl.KeyDown) || rl.IsKeyPressed(rl.KeyRight):
		k.DropFocus()
		u.moveNews(1)
	}
	h := max(k.H()-newsTop-56, 300)

	// The versions.
	list := kit.Rect{X: x, Y: newsTop, W: newsListW, H: h}
	k.Box(list, kit.Panel, kit.Border, kit.BorderWidth)
	k.Label(list.X+24, list.Y+24, "VERSIONS", kit.Small, kit.Strong, kit.Gold)
	fits := max(1, int((list.H-52-16+newsRowGap)/(newsRowH+newsRowGap)))
	first := listStart(u.newsAt, fits, len(u.notes))
	for i := first; i < len(u.notes) && i < first+fits; i++ {
		r := kit.Rect{X: list.X + 16, Y: list.Y + 52 + float32(i-first)*(newsRowH+newsRowGap), W: list.W - 32, H: newsRowH}
		u.newsRow(r, i, s)
	}

	// The chosen note.
	p := kit.Rect{X: x + newsListW + newsGap, Y: newsTop, W: w - newsListW - newsGap, H: h}
	k.Box(p, kit.Panel, kit.Border, kit.BorderWidth)
	view := p.H - 2*24
	_, over := k.Pressed(p, true)
	if over {
		u.newsScroll -= rl.GetMouseWheelMove() * newsStep
	}
	if rl.IsKeyPressed(rl.KeyPageDown) {
		u.newsScroll += view - newsStep
	}
	if rl.IsKeyPressed(rl.KeyPageUp) {
		u.newsScroll -= view - newsStep
	}
	u.newsScroll = min(max(u.newsScroll, 0), max(u.newsTall-view, 0))
	sc := k.Scale()
	rl.BeginScissorMode(int32(p.X*sc), int32((p.Y+1)*sc), int32(p.W*sc), int32((p.H-2)*sc))
	u.newsTall = u.noteBody(p.X+newsPad, p.Y+24-u.newsScroll, p.W-2*newsPad-8, u.notes[u.newsAt])
	rl.EndScissorMode()
	if u.newsTall > view { // a bar shows how much is above and below
		track := kit.Rect{X: p.X + p.W - 12, Y: p.Y + 24, W: 4, H: view}
		k.Box(track, kit.Well, kit.Well, 0)
		thumb := max(view*view/u.newsTall, 24)
		at := (view - thumb) * u.newsScroll / (u.newsTall - view)
		k.Box(kit.Rect{X: track.X, Y: track.Y + min(at, view-thumb), W: 4, H: thumb}, kit.Border, kit.Border, 0)
	}
}

// newsRow draws one version in the list, and chooses it when pressed.
func (u *ui) newsRow(r kit.Rect, i int, s status) {
	k := u.kit
	n := u.notes[i]
	used, over := k.Pressed(r, true)
	ink := kit.TextDim
	switch {
	case i == u.newsAt:
		k.Box(r, kit.PanelActive, kit.Gold, kit.SelectWidth)
		ink = kit.Text
	case over:
		k.Box(r, sideHover, kit.Border, kit.BorderWidth)
	}
	k.Label(r.X+16, r.Y+8, noteName(n, u.build), kit.Heading, kit.Strong, ink)
	k.Label(r.X+16, r.Y+32, noteDate(n, u.build, false), kit.Small, kit.Plain, kit.TextDim)
	if v := noteVersion(n, u.build); v != "" && v == s.version {
		word := "INSTALLED"
		tw := k.Measure(word, kit.Small, kit.Strong) + 16
		tag := kit.Rect{X: r.X + r.W - 16 - tw, Y: r.Y + (r.H-22)/2, W: tw, H: 22}
		k.Box(tag, color.RGBA{}, kit.Good, kit.BorderWidth) // an outline, no fill
		k.LabelIn(tag, word, kit.Small, kit.Strong, kit.Good)
	}
	if used {
		u.chooseNews(i)
	}
}

// noteBody draws a note from a point, in a width, and gives how tall it
// is: the version, the day and the title, then what is new, better and
// fixed, then the line for grown-ups.
func (u *ui) noteBody(x, y, w float32, n note) float32 {
	k := u.kit
	top := y
	k.Label(x, y, noteName(n, u.build), noteHead, kit.Display, kit.Text)
	y += 44
	if day := noteDate(n, u.build, true); day != "" {
		k.Label(x, y, day, kit.Small, kit.Plain, kit.TextDim)
		y += 24
	}
	y += k.Lines(x, y, w, n.Title, kit.Heading, kit.Strong, kit.Text) + 8
	for _, part := range []struct {
		name  string
		items []string
	}{{"NEW", n.New}, {"BETTER", n.Better}, {"FIXED", n.Fixed}} {
		if len(part.items) == 0 {
			continue
		}
		y += 12
		k.Label(x, y, part.name, kit.Small, kit.Strong, kit.Gold)
		y += 24
		for _, item := range part.items {
			k.Box(kit.Rect{X: x, Y: y + 7, W: 6, H: 6}, kit.Gold, kit.Gold, 0)
			y += k.Lines(x+20, y, w-20, item, kit.Body, kit.Plain, kit.Text) + 6
		}
	}
	if n.GrownUps != "" {
		y += 16
		y += k.Lines(x, y, w, n.GrownUps, kit.Small, kit.Plain, kit.TextDim)
	}
	return y - top
}

// newsCard draws the WHAT'S NEW card on Home: the newest note's name and
// title, its first new thing, and a link to What's new.
func (u *ui) newsCard(r kit.Rect) {
	k := u.kit
	name, title, line := cardText(u.notes, u.build)
	k.Box(r, kit.Panel, kit.Border, kit.BorderWidth)
	x, w := r.X+24, r.W-48
	k.Label(x, r.Y+18, "WHAT'S NEW", kit.Small, kit.Strong, kit.Gold)
	k.Label(x, r.Y+36, name, kit.Dialog, kit.Display, kit.Text)
	k.Label(x, r.Y+70, u.clip(title, w, kit.Body, kit.Strong), kit.Body, kit.Strong, kit.Text)
	if line != "" {
		lines := kit.Wrap(line, w-20, func(s string) float32 { return k.Measure(s, kit.Body, kit.Plain) })
		if len(lines) > 2 {
			lines = []string{lines[0], u.clip(strings.Join(lines[1:], " "), w-20, kit.Body, kit.Plain)}
		}
		k.Box(kit.Rect{X: x, Y: r.Y + 103, W: 6, H: 6}, kit.Gold, kit.Gold, 0)
		for i, l := range lines {
			k.Label(x+20, r.Y+96+float32(i)*float32(kit.Body)*1.35, l, kit.Body, kit.Plain, kit.TextDim)
		}
	}
	link := "See all updates ›"
	lr := kit.Rect{X: x - 4, Y: r.Y + 140, W: k.Measure(link, kit.Small, kit.Strong) + 8, H: 28}
	used, over := k.Pressed(lr, true)
	ink := kit.Gold
	if over {
		ink = kit.Text
	}
	k.Label(x, lr.Y+6, link, kit.Small, kit.Strong, ink)
	if used {
		u.openNews()
	}
}

// cardText gives what the WHAT'S NEW card on Home says: the newest note's
// name, its title and its first line.
func cardText(notes []note, build string) (name, title, line string) {
	if len(notes) == 0 {
		return "", "", ""
	}
	n := notes[0]
	return noteName(n, build), n.Title, noteLine(n)
}

// clip cuts text to a width, with "…" at its end if it was cut.
func (u *ui) clip(text string, w float32, size kit.Size, face kit.Face) string {
	k := u.kit
	if k.Measure(text, size, face) <= w {
		return text
	}
	r := []rune(text)
	for len(r) > 1 && k.Measure(strings.TrimSpace(string(r))+"…", size, face) > w {
		r = r[:len(r)-1]
	}
	return strings.TrimSpace(string(r)) + "…"
}
