package main

import (
	"strings"
	"testing"
)

func TestTheNotesInTheLauncherAreRight(t *testing.T) {
	list, err := parseNotes(notesJSON)
	if err != nil {
		t.Fatalf("notes.json: %v", err)
	}
	if got := loadNotes(); len(got) != len(list) {
		t.Fatalf("loadNotes gave %d notes, want %d", len(got), len(list))
	}
	// Newest first: a released note's day is never later than the one
	// above it.
	for i := 1; i < len(list); i++ {
		if list[i-1].Date != "" && list[i].Date > list[i-1].Date {
			t.Errorf("note %d (%s) is newer than the one above it (%s)", i+1, list[i].Version, list[i-1].Version)
		}
	}
}

func TestNotesThatAreWrongAreRefused(t *testing.T) {
	good := `{"version":"0.2.0","date":"2026-12-15","title":"T","new":["a"]}`
	if _, err := parseNotes([]byte("[" + good + "]")); err != nil {
		t.Fatalf("a right note was refused: %v", err)
	}
	if _, err := parseNotes([]byte(`[{"version":"next","title":"T","fixed":["a"]},` + good + `]`)); err != nil {
		t.Fatalf("a first note of next with no day was refused: %v", err)
	}
	for name, bad := range map[string]string{
		"no notes":           `[]`,
		"not a list":         `{}`,
		"no version":         `[{"date":"2026-12-15","title":"T","new":["a"]}]`,
		"no title":           `[{"version":"0.2.0","date":"2026-12-15","new":["a"]}]`,
		"no item":            `[{"version":"0.2.0","date":"2026-12-15","title":"T","grown_ups":"g"}]`,
		"an empty item":      `[{"version":"0.2.0","date":"2026-12-15","title":"T","new":["a",""]}]`,
		"no day":             `[{"version":"0.2.0","title":"T","new":["a"]}]`,
		"a day that is not":  `[{"version":"0.2.0","date":"15 Dec","title":"T","new":["a"]}]`,
		"a field misspelled": `[{"version":"0.2.0","date":"2026-12-15","title":"T","new":["a"],"grownups":"g"}]`,
		"next not first":     `[` + good + `,{"version":"next","title":"T","new":["a"]}]`,
		"next twice":         `[{"version":"next","title":"T","new":["a"]},{"version":"next","title":"T","new":["a"]}]`,
		"a version twice":    `[` + good + `,` + good + `]`,
		"two lists":          `[` + good + `][` + good + `]`,
	} {
		if _, err := parseNotes([]byte(bad)); err == nil {
			t.Errorf("%s: taken", name)
		}
	}
}

func TestNextIsThisBuildsVersion(t *testing.T) {
	next := note{Version: nextVersion, Title: "T", New: []string{"a"}}
	for _, c := range []struct{ build, name, day string }{
		{"0.0.0", "Coming next", "Not released yet"},
		{"", "Coming next", "Not released yet"},
		{"0.3.0", "Version 0.3.0", ""},
	} {
		if got := noteName(next, c.build); got != c.name {
			t.Errorf("next in build %q is named %q, want %q", c.build, got, c.name)
		}
		if got := noteDate(next, c.build, false); got != c.day {
			t.Errorf("next in build %q has the day %q, want %q", c.build, got, c.day)
		}
	}
	old := note{Version: "0.2.0", Date: "2026-12-15"}
	if noteName(old, "0.3.0") != "Version 0.2.0" || noteDate(old, "0.3.0", false) != "15 Dec" || noteDate(old, "0.0.0", true) != "Released 15 December 2026" {
		t.Errorf("a released note: %q, %q, %q", noteName(old, "0.3.0"), noteDate(old, "0.3.0", false), noteDate(old, "0.0.0", true))
	}
}

func threeNotes() []note {
	return []note{
		{Version: nextVersion, Title: "Soon", Better: []string{"Faster"}},
		{Version: "0.2.0", Date: "2026-12-15", Title: "A new look", New: []string{"A menu", "A Codex"}},
		{Version: "0.1.0", Date: "2026-12-08", Title: "First", Fixed: []string{"All"}},
	}
}

func TestWhatsNewOpensAtTheNewestAndKeysMove(t *testing.T) {
	u := readyUI(t, false)
	u.notes = threeNotes()
	u.newsAt, u.newsScroll = 2, 90
	u.say("something", true)
	u.goTo(spotNews)
	if u.at != atNews || spotOf(u.at) != spotNews || u.newsAt != 0 || u.newsScroll != 0 || u.msg != "" {
		t.Fatalf("What's new opened at screen %d, note %d, scrolled %v, msg %q", u.at, u.newsAt, u.newsScroll, u.msg)
	}
	// Down and Right move one note down; Up and Left one up. The ends hold.
	u.newsScroll = 40
	u.moveNews(1)
	if u.newsAt != 1 || u.newsScroll != 0 {
		t.Fatalf("Down: note %d, scrolled %v", u.newsAt, u.newsScroll)
	}
	u.moveNews(1)
	u.moveNews(1)
	if u.newsAt != 2 {
		t.Fatalf("Down past the last: note %d", u.newsAt)
	}
	u.moveNews(-1)
	u.moveNews(-1)
	u.moveNews(-1)
	if u.newsAt != 0 {
		t.Fatalf("Up past the first: note %d", u.newsAt)
	}
	u.chooseNews(2) // a click
	if u.newsAt != 2 {
		t.Fatalf("a click chose note %d", u.newsAt)
	}
	u.escape()
	if u.at != atHome {
		t.Fatalf("Esc on What's new went to screen %d, not Home", u.at)
	}
}

func TestTheHomeCardIsTheNewestNote(t *testing.T) {
	notes := threeNotes()
	if name, title, line := cardText(notes, "0.0.0"); name != "Coming next" || title != "Soon" || line != "Faster" {
		t.Errorf("a dev build's card: %q, %q, %q", name, title, line)
	}
	if name, title, line := cardText(notes[1:], "0.3.0"); name != "Version 0.2.0" || title != "A new look" || line != "A menu" {
		t.Errorf("a release's card: %q, %q, %q", name, title, line)
	}
	list := loadNotes()
	name, title, line := cardText(list, "0.0.0")
	if name != noteName(list[0], "0.0.0") || title != list[0].Title || line == "" || !strings.HasPrefix(name, "Version ") && name != "Coming next" {
		t.Errorf("the card of notes.json: %q, %q, %q", name, title, line)
	}
}

func TestTheHomeCardFitsBesideTheFriendsCard(t *testing.T) {
	for _, c := range []struct {
		ch            float32
		compact, news bool
		friends, card float32
	}{
		{384, false, true, friendsTall, 204},  // 1280x720: as in the design
		{312, true, true, friendsShort, 196},  // 1024x600
		{344, false, true, friendsShort, 228}, // 680 tall: the friends card is short so the card fits
		{384, false, false, friendsTall, 0},   // no notes
		{240, true, true, friendsShort, 0},    // too low: the card is hidden
	} {
		friends, card := homeRight(c.ch, c.compact, c.news)
		if friends != c.friends || card != c.card {
			t.Errorf("%+v: friends %v, card %v", c, friends, card)
		}
		if card > 0 && card < newsCardNeed {
			t.Errorf("%+v: the card is %v tall, less than the %v it needs", c, card, newsCardNeed)
		}
	}
}
