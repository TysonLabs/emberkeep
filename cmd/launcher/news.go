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

// What's new: the notes of each version, and the card on Home (issues #92 and
// #540; see "What's new" in docs/launcher.md and docs/ui.md).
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

// openNews opens What's New at the highlights of the newest version. Its
// dot in the sidebar goes away: it was seen.
func (u *ui) openNews() {
	u.say("", false)
	u.newsAt, u.newsScroll, u.newsTab, u.newsOlder = 0, 0, newsKids, false
	u.show(atNews)
	if u.newsUnseen() {
		u.seenNews = noteVersion(u.notes[0], u.build)
		u.remember()
	}
}

// newsUnseen says whether the newest version's news was not opened yet.
func (u *ui) newsUnseen() bool {
	return len(u.notes) > 0 && noteVersion(u.notes[0], u.build) != "" && noteVersion(u.notes[0], u.build) != u.seenNews
}

// The tabs of What's New.
const (
	newsKids = iota
	newsGrown
)

// newsNewest is how many versions the grown-ups' list shows before the
// older ones are asked for.
const newsNewest = 3

// newsShown gives how many versions the list holds now.
func (u *ui) newsShown() int {
	if u.newsOlder {
		return len(u.notes)
	}
	return min(newsNewest, len(u.notes))
}

// moveNews chooses the note so many above or below the chosen one.
func (u *ui) moveNews(by int) {
	u.chooseNews(u.newsAt + by)
}

// chooseNews chooses a note, and shows its top.
func (u *ui) chooseNews(i int) {
	i = min(max(i, 0), u.newsShown()-1)
	if i != u.newsAt {
		u.newsAt, u.newsScroll = i, 0
	}
}

// The sizes of What's New, in design units.
const (
	newsListW  = 232
	newsGap    = 16
	newsRowH   = 56
	newsRowGap = 6
	newsPad    = 26
	newsStep   = 48 // how far a turn of the wheel scrolls the notes
	noteHead   = kit.Size(28)
)

// drawNews draws What's New: the highlights of the newest version in
// pictures, and on the grown-ups' tab the notes of every version.
func (u *ui) drawNews(s status) {
	k := u.kit
	x, w := u.content()
	names := []string{"Highlights", "Grown-ups"}
	tw := u.tabsWidth(names)
	line := "Coming next!"
	if len(u.notes) > 0 {
		if v := noteVersion(u.notes[0], u.build); v != "" {
			line = "Version " + shortVersion(v) + " is full of surprises."
		}
	}
	if u.newsTab == newsGrown {
		line = "Every change, and what to know before you update."
	}
	u.pageHead(x, w-tw-20, "New in Emberkeep!", line)
	if len(u.notes) == 0 {
		k.Lines(x, bodyTop, w, "This launcher has no notes.", kit.Body, kit.Plain, slate.Dim)
		return
	}
	u.newsTab = u.tabs(x+w-tw, pageTop+2, names, u.newsTab)
	box := kit.Rect{X: x, Y: bodyTop, W: w, H: k.H() - bodyTop - pageFoot}
	if u.newsTab == newsKids {
		u.drawHighlights(box)
		return
	}
	u.drawNotes(box, s)
}

// drawNotes draws the grown-ups' tab: the versions at the left, the chosen
// one's notes at the right.
func (u *ui) drawNotes(box kit.Rect, s status) {
	k := u.kit
	switch {
	case rl.IsKeyPressed(rl.KeyUp) || rl.IsKeyPressed(rl.KeyLeft):
		k.DropFocus()
		u.moveNews(-1)
	case rl.IsKeyPressed(rl.KeyDown) || rl.IsKeyPressed(rl.KeyRight):
		k.DropFocus()
		u.moveNews(1)
	}

	// The versions: the newest, and the older ones when they are asked for.
	list := kit.Rect{X: box.X, Y: box.Y, W: newsListW, H: box.H}
	k.Card(list)
	const foot = 52
	rows := list.H - 14 - foot + newsRowGap
	fits := max(1, int(rows/(newsRowH+newsRowGap)))
	first := listStart(u.newsAt, fits, u.newsShown())
	for i := first; i < u.newsShown() && i < first+fits; i++ {
		r := kit.Rect{X: list.X + 12, Y: list.Y + 14 + float32(i-first)*(newsRowH+newsRowGap), W: list.W - 24, H: newsRowH}
		u.newsRow(r, i, s)
	}
	if len(u.notes) > newsNewest {
		word := "Older versions ›"
		if u.newsOlder {
			word = "Only the newest ›"
		}
		if u.link(list.X+24, list.Y+list.H-foot+18, word) {
			u.newsOlder = !u.newsOlder
			u.newsAt, u.newsScroll = 0, 0
		}
	}

	// The chosen note.
	p := kit.Rect{X: box.X + newsListW + newsGap, Y: box.Y, W: box.W - newsListW - newsGap, H: box.H}
	k.Card(p)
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
	rl.BeginScissorMode(int32(p.X*sc), int32((p.Y+8)*sc), int32(p.W*sc), int32((p.H-16)*sc))
	u.newsTall = u.noteBody(p.X+newsPad, p.Y+24-u.newsScroll, p.W-2*newsPad-8, u.notes[u.newsAt])
	rl.EndScissorMode()
	if u.newsTall > view { // a bar shows how much is above and below
		track := kit.Rect{X: p.X + p.W - 14, Y: p.Y + 24, W: 4, H: view}
		k.Box(track, slate.Well, slate.Well, 0)
		thumb := max(view*view/u.newsTall, 24)
		at := (view - thumb) * u.newsScroll / (u.newsTall - view)
		k.Box(kit.Rect{X: track.X, Y: track.Y + min(at, view-thumb), W: 4, H: thumb}, slate.Edge, slate.Edge, 0)
	}
}

// newsRow draws one version in the list, and chooses it when pressed.
func (u *ui) newsRow(r kit.Rect, i int, s status) {
	k := u.kit
	n := u.notes[i]
	used, over := k.Pressed(r, true)
	ink := slate.Dim
	switch {
	case i == u.newsAt:
		k.Box(r, slate.Active, slate.Gold, kit.SelectWidth)
		ink = slate.Text
	case over:
		k.Box(r, slate.Hover, slate.Edge, kit.BorderWidth)
	}
	k.Label(r.X+16, r.Y+8, noteName(n, u.build), kit.Heading, kit.Strong, ink)
	k.Label(r.X+16, r.Y+32, noteDate(n, u.build, false), kit.Small, kit.Plain, slate.Dim)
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
	k.Label(x, y, noteName(n, u.build), noteHead, kit.Strong, slate.Text)
	y += 44
	if day := noteDate(n, u.build, true); day != "" {
		k.Label(x, y, day, kit.Small, kit.Plain, slate.Dim)
		y += 24
	}
	y += k.Lines(x, y, w, n.Title, kit.Heading, kit.Strong, slate.Text) + 8
	if n.GrownUps != "" { // first: this is the tab for grown-ups
		y += 12
		u.caps(x, y, "FOR GROWN-UPS")
		y += 24
		note := strings.TrimSpace(strings.TrimPrefix(n.GrownUps, "For grown-ups:"))
		if r := []rune(note); len(r) > 0 {
			note = strings.ToUpper(string(r[:1])) + string(r[1:])
		}
		y += k.Lines(x, y, w, note, kit.Body, kit.Plain, slate.Text) + 8
	}
	for _, part := range []struct {
		name  string
		items []string
	}{{"NEW", n.New}, {"BETTER", n.Better}, {"FIXED", n.Fixed}} {
		if len(part.items) == 0 {
			continue
		}
		y += 12
		u.caps(x, y, part.name)
		y += 24
		for _, item := range part.items {
			k.Box(kit.Rect{X: x, Y: y + 7, W: 6, H: 6}, slate.Gold, slate.Gold, 0)
			y += k.Lines(x+20, y, w-20, item, kit.Body, kit.Plain, slate.Text) + 6
		}
	}
	return y - top
}

// newsPill draws the small button on Home that opens What's New, as wide
// as its words: "New in 2.6 • ... →".
func (u *ui) newsPill(r kit.Rect) {
	line := pillText(u.notes, u.build, u.high.Short)
	if line == "" {
		return
	}
	k := u.kit
	const side, arrow = 22, 18
	line = u.clip(line, r.W-2*side-arrow-10, kit.Body, kit.Plain)
	r.W = k.Measure(line, kit.Body, kit.Plain) + 2*side + arrow + 10
	used, over, ringed := k.Part(r, true)
	body, edge := slate.Panel, slate.Edge
	if over {
		body, edge = slate.Hover, slate.Gold
	}
	k.Box(r, body, edge, kit.BorderWidth)
	k.Label(r.X+side, r.Y+(r.H-float32(kit.Body))/2, line, kit.Body, kit.Plain, slate.Text)
	k.Icon(r.X+r.W-side-arrow, r.Y+(r.H-arrow)/2, arrow, kit.IconArrow, slate.Text)
	if ringed {
		k.Ring(r)
	}
	if used {
		u.openNews()
	}
}

// pillText gives the words of Home's news button: the newest version and
// what is new in short. A version such as 2.6.0 is said "2.6".
func pillText(notes []note, build, short string) string {
	if len(notes) == 0 {
		return ""
	}
	if v := noteVersion(notes[0], build); v != "" {
		return "New in " + shortVersion(v) + " • " + short
	}
	return "Coming next • " + short
}

// shortVersion gives a version as a child says it: 2.6.0 is 2.6.
func shortVersion(v string) string {
	if strings.Count(v, ".") == 2 {
		return strings.TrimSuffix(v, ".0")
	}
	return v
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
