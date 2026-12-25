package quest

import (
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// gonePlaces are the places a Home world does not have (#549): those of the
// old Keep, in every way the quests speak of them. "Keep" is one with a
// capital inside a sentence, and the Library with one is the builder's.
var gonePlaces = regexp.MustCompile(`[a-z,] Keep\b|\bThe Keep\b|\bKeep's\b|\blibrary\b|\bHall\b|` +
	`(?i:\b(great stairs?|stairs|stair|upstairs|downstairs|floor up|two floors|this floor|the steps|gate|bridge|the (east |square |big )*well|fountain|` +
	`soup kitchen|toy room|tower|tower's|turret|vault|strongroom|spire|causeway|chasm|crag|caverns?|cracked|cracks|lime tree|herb house|` +
	`the garden|the yard|ward|forge|stores|barracks|the bars|iron bars|misty wall|boxes in rows|his boxes|under the arch|top of the arch|` +
	`up on the wall|onto the wall|brazier on the wall|top of the wall|hole in the wall|long road|end of the path|outside wall)\b)`)

// goneButTrue are the texts that name one and may, each with why. A step in a
// set piece needs no reason: those look the same in every world.
var goneButTrue = map[string]string{
	"better_together talk who":  inTheHall,
	"better_together talk food": inTheHall,

	"large_chair talk off_duty_end": inTheHall,

	"hats_off talk giant":                   longAgo,
	"burn_the_soup memory missing_saucepan": longAgo,
	"poorly_dummy talk thanks":              longAgo,
	"poorly_dummy talk gentle":              longAgo,
	"poorly_dummy talk well":                longAgo,
	"poorly_dummy memory forty_empty_hooks": longAgo,
	"polite_weeds talk said_please":         longAgo,
	"slightly_overdue talk fine_after":      longAgo,
	"slightly_overdue talk key_before":      longAgo,
	"hide_and_seek talk worst_player_talk":  longAgo,
	"forgotten_song talk spire_before":      longAgo,
	"one_boot talk two_this_morning":        longAgo,
	"one_boot talk two_one_boot":            longAgo,
	"one_boot memory forty_then_none":       longAgo,
	"large_chair talk beside_nice":          longAgo,
	"the_lullaby talk line_captain":         longAgo,

	"polite_weeds talk stairs":          "of giants' stairs in general",
	"forgotten_song talk song_before":   "a picture in words: upstairs to bed",
	"house_went_boo talk upside_down":   "in the ghost's house, a set piece",
	"house_went_boo talk ghost_a_ghost": "in the ghost's house, a set piece",
	"last_brick talk fountain":          "the picture beside it shows a fountain, far off",
	"statue_blinked talk joke_knock":    "the two statues are the gate",
	"the_warm_thing talk tap":           "said under the ground, in a set piece",
}

const (
	inTheHall = "the Hall at supper is a set piece in every world"
	longAgo   = "a tale of the giants and their Keep: nobody is sent there"
)

// everyHomeText gives each text of a book by the quest and where it stands,
// but not those of the steps in a set piece.
func everyHomeText(b *Book, each func(at, text string)) {
	for _, q := range b.Quests {
		for _, p := range q.Props {
			each(q.ID+" prop "+p.ID, p.Name)
		}
		for _, t := range q.Talks {
			for _, l := range t.Lines {
				each(q.ID+" talk "+t.ID, l.Text)
			}
			for _, a := range t.Choices {
				each(q.ID+" talk "+t.ID+" answer "+a.ID, a.Text)
			}
		}
		for i, s := range q.Steps {
			if q.SceneOf(i) != "" {
				continue
			}
			each(q.ID+" "+s.ID+" objective", s.Objective)
			each(q.ID+" "+s.ID+" nudge", s.Hints.Nudge)
			each(q.ID+" "+s.ID+" show", s.Hints.Show)
		}
		for _, m := range q.Memories {
			each(q.ID+" memory "+m.ID, m.Name+". "+m.Text)
		}
	}
}

// No quest sends a keeper of a Home world to a place that is not there. A new
// line that names one gets words of its own ("home"), or a reason here.
func TestAHomeWorldNamesNoGonePlace(t *testing.T) {
	named := map[string]bool{}
	everyHomeText(Built().Home(), func(at, text string) {
		word := gonePlaces.FindString(text)
		if word == "" {
			return
		}
		named[at] = true
		if goneButTrue[at] == "" {
			t.Errorf("%s: %q names %q, which a Home world has not", at, text, word)
		}
	})
	for at := range goneButTrue {
		if !named[at] {
			t.Errorf("%s names no gone place: take it out of goneButTrue", at)
		}
	}
}

func TestHomeWordsStandBesideTheOldOnes(t *testing.T) {
	b := Built()
	h := b.Home()
	if b.Home() != h {
		t.Error("the Home book is made again each time")
	}
	other := 0
	for i, q := range b.Quests {
		g := h.Quests[i]
		if q.ID != g.ID || len(q.Steps) != len(g.Steps) {
			t.Fatalf("quest %d is %s, and %s at Home", i, q.ID, g.ID)
		}
		for j := range q.Steps {
			s, k := &q.Steps[j], &g.Steps[j]
			w := HomeWords{}
			if s.Home != nil {
				w = *s.Home
			}
			for _, x := range [][3]string{{s.Objective, w.Objective, k.Objective}, {s.Hints.Nudge, w.Nudge, k.Hints.Nudge}, {s.Hints.Show, w.Show, k.Hints.Show}} {
				want := x[0]
				if x[1] != "" {
					want = x[1]
					other++
				}
				if x[2] != want {
					t.Errorf("%s %s says %q at Home, want %q", q.ID, s.ID, x[2], want)
				}
			}
			for _, x := range []struct{ kind, was, is string }{{"nudge", s.Hints.Nudge, k.Hints.Nudge}, {"show", s.Hints.Show, k.Hints.Show}} {
				was, is := q.HintID(s.ID, x.kind == "show"), g.HintID(k.ID, x.kind == "show")
				if strings.HasSuffix(was, "-home") {
					t.Errorf("an old world plays %s", was)
				}
				if (x.was != x.is) != (is == HomeID(was)) {
					t.Errorf("%s %s: %q plays %s at Home", q.ID, s.ID, x.is, is)
				}
			}
		}
		for j, a := range q.Talks {
			for n, l := range a.Lines {
				m := g.Talks[j].Lines[n]
				was, is := q.LineID(a.ID, l), g.LineID(a.ID, m)
				if strings.HasSuffix(was, "-home") || (l.Text != m.Text) != (is == HomeID(was)) || (l.Text == m.Text && is != was) {
					t.Errorf("%s %s: %q plays %s, and %q plays %s at Home", q.ID, a.ID, l.Text, was, m.Text, is)
				}
			}
		}
	}
	if other == 0 {
		t.Error("no step has words of its own at Home")
	}
}

func TestHomeWordsAreChecked(t *testing.T) {
	quest := func() *Quest {
		i := slices.IndexFunc(Built().Quests, func(q *Quest) bool { return q.ID == "last_brick" })
		return Built().Quests[i].InHome()
	}
	for _, c := range []struct {
		what, want string
		spoil      func(q *Quest)
	}{
		{"the same words", "leave it out", func(q *Quest) { q.Steps[0].Home = &HomeWords{Nudge: q.Steps[0].Hints.Nudge} }},
		{"no words", "no words", func(q *Quest) { q.Steps[0].Home = &HomeWords{} }},
		{"a long objective", "the most is", func(q *Quest) {
			q.Steps[0].Home = &HomeWords{Objective: "One two three four five six seven eight nine."}
		}},
		{"a long nudge", "nudge", func(q *Quest) { q.Steps[0].Home = &HomeWords{Nudge: strings.Repeat("x", MaxText+1)} }},
		{"the same mark", "home.marker", func(q *Quest) {
			q.Steps[0].Marker, q.Steps[0].Home = &Place{In: InHearth}, &HomeWords{Marker: &Place{In: InHearth}}
		}},
		{"a mark nowhere", "home.marker", func(q *Quest) { q.Steps[0].Home = &HomeWords{Marker: &Place{In: "attic"}} }},
		{"a prop's own name", "leave it out", func(q *Quest) { q.Props[0].Home = q.Props[0].Name }},
		{"a line's own words", "leave it out", func(q *Quest) { q.Talks[0].Lines[0].Home = q.Talks[0].Lines[0].Text }},
	} {
		q := quest()
		q.Steps[0].Home = nil
		c.spoil(q)
		err := q.check()
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v, want one that says %q", c.what, err, c.want)
		}
	}
}

// The table people read (docs/quests/home-words.md) has every Home text beside
// its old one, and nothing else.
func TestTheHomeWordsAreInTheirTable(t *testing.T) {
	t.Parallel()
	b, err := os.ReadFile("../../docs/quests/home-words.md")
	if err != nil {
		t.Fatal(err)
	}
	table, _, _ := strings.Cut(string(b), "\nThe cards at a quest's end")
	want := map[string]bool{}
	row := func(q, old, home string) {
		if home == "" {
			return
		}
		want[q+old+home] = true
		if !strings.Contains(table, " | "+old+" | "+home+" |\n") {
			t.Errorf("%s: the table does not have %q beside %q", q, home, old)
		}
	}
	for _, q := range Built().Quests {
		for _, p := range q.Props {
			row(q.ID, p.Name, p.Home)
		}
		for _, k := range q.Talks {
			for _, l := range k.Lines {
				row(q.ID+k.ID, l.Text, l.Home)
			}
		}
		for _, s := range q.Steps {
			if s.Home != nil {
				row(q.ID, s.Objective, s.Home.Objective)
				row(q.ID, s.Hints.Nudge, s.Home.Nudge)
				row(q.ID, s.Hints.Show, s.Home.Show)
			}
		}
	}
	if n := strings.Count(table, "\n| ") - 1; n != len(want) {
		t.Errorf("the table has %d rows and the quests %d Home texts", n, len(want))
	}
}

// A step's gold mark may be elsewhere in a Home world, and stays where it was
// in the others.
func TestAHomeWorldHasItsOwnMark(t *testing.T) {
	old, home := Place{In: InHearth}, Place{In: InKeep, ID: "reading_nook"}
	b := &Book{Quests: []*Quest{{ID: "q", Steps: []Step{
		{ID: "a", Marker: &old, Home: &HomeWords{Marker: &home}},
		{ID: "b", Marker: &old},
	}}}}
	h := b.Home().Quests[0].Steps
	if *h[0].Marker != home || *h[1].Marker != old {
		t.Errorf("the marks of a Home world are %+v and %+v", h[0].Marker, h[1].Marker)
	}
	if was := b.Quests[0].Steps[0].Marker; *was != old {
		t.Errorf("the mark of the other worlds is now %+v", was)
	}
}
