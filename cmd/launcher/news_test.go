package main

import (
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

func TestTheHomePillSaysTheNewestVersion(t *testing.T) {
	notes := threeNotes()
	if got := pillText(notes, "0.0.0", "Soon"); got != "Coming next • Soon" {
		t.Errorf("a dev build: %q", got)
	}
	if got := pillText(notes[1:], "0.3.0", "A new look"); got != "New in 0.2 • A new look" {
		t.Errorf("a release: %q", got)
	}
	if got := pillText(nil, "", ""); got != "" {
		t.Errorf("no notes: %q", got)
	}
	for v, want := range map[string]string{"2.6.0": "2.6", "2.6.1": "2.6.1", "1.0.0": "1.0"} {
		if got := shortVersion(v); got != want {
			t.Errorf("%s is said %q, want %q", v, got, want)
		}
	}
}

func TestTheOlderVersionsAreAskedFor(t *testing.T) {
	u := readyUI(t, false)
	if len(u.notes) <= newsNewest {
		t.Skip("no older versions")
	}
	u.openNews()
	if u.newsTab != newsKids || u.newsShown() != newsNewest {
		t.Fatalf("What's New opens at tab %d with %d versions", u.newsTab, u.newsShown())
	}
	for range u.notes {
		u.moveNews(1)
	}
	if u.newsAt != newsNewest-1 {
		t.Errorf("the keys reached version %d of a closed list", u.newsAt)
	}
	u.newsOlder = true
	for range u.notes {
		u.moveNews(1)
	}
	if u.newsAt != len(u.notes)-1 {
		t.Errorf("the keys stopped at version %d of %d", u.newsAt, len(u.notes))
	}
}

func TestTheNewsDotGoesAwayAndStaysAway(t *testing.T) {
	u := readyUI(t, false)
	if !u.newsUnseen() {
		t.Fatal("news nobody opened is not marked")
	}
	u.openNews()
	if u.newsUnseen() {
		t.Fatal("the mark is still there after the news was opened")
	}
	if again := newUI(u.f, u.dir); again.newsUnseen() {
		t.Error("the mark came back with the next start")
	}
}
