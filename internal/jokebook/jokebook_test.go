package jokebook

import (
	"slices"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/data"
	"github.com/TysonLabs/emberkeep/internal/keep"
	"github.com/TysonLabs/emberkeep/internal/quest"
	"github.com/TysonLabs/emberkeep/internal/wildlife"
)

func wards(t *testing.T) []keep.Ward {
	t.Helper()
	w, err := keep.ShippedWards()
	if err != nil {
		t.Fatal(err)
	}
	return w.Wards
}

func TestThereAreEnoughForEachTime(t *testing.T) {
	b, all := Built(), 0
	for _, g := range b.Groups {
		all += len(g.Jokes)
	}
	if all < 150 {
		t.Errorf("there are %d jokes, want 150 or more", all)
	}
	for _, w := range Whens {
		if w != Animal && w != Ward && b.Group(w, "") == nil {
			t.Errorf("there is nothing for %q", w)
		}
	}
	for _, k := range wildlife.Built().Kinds {
		if b.Group(Animal, k.ID) == nil {
			t.Errorf("Pip has nothing to say of the %s", k.ID)
		}
	}
	for _, m := range quest.Written().Cast.Members {
		if m.Seat > 0 && b.Group(Giant, m.ID) == nil {
			t.Errorf("Pip has nothing to say of %s", m.ID)
		}
	}
	for _, w := range wards(t) {
		if b.Group(Ward, w.Name) == nil {
			t.Errorf("Pip has nothing to say in the %s", w.Name)
		}
	}
}

// What a group is of is there: a wrong name would never be told, and nobody
// would know.
func TestEveryGroupIsOfSomething(t *testing.T) {
	known := map[string][]string{Animal: {"hedgehog", "fox"}} // they come with #506
	for _, k := range wildlife.Built().Kinds {
		known[Animal] = append(known[Animal], k.ID)
	}
	for _, m := range quest.Written().Cast.Members {
		if m.Seat > 0 {
			known[Giant] = append(known[Giant], m.ID)
		}
	}
	for _, w := range wards(t) {
		known[Ward] = append(known[Ward], w.Name)
	}
	for _, g := range Built().Groups {
		if g.Of != "" && !slices.Contains(known[g.When], g.Of) {
			t.Errorf("there is no %s %q", g.When, g.Of)
		}
	}
}

func TestARiddleWaitsForItsAnswer(t *testing.T) {
	j, ok := Built().Joke("riddle_stick")
	l := j.Lines()
	if !ok || len(l) != 2 || l[0].Wait != 0 || l[1].Wait != Pause || l[0].Who != "pip" {
		t.Fatalf("it is told as %+v", l)
	}
	if l[0].Speech != "joke-riddle_stick-1" || l[1].Speech != "joke-riddle_stick-2" || !IsLine(l[1]) || IsLine(quest.Line{Speech: "wake_hello"}) {
		t.Errorf("the lines' ids are %q and %q", l[0].Speech, l[1].Speech)
	}
}

// All are told before one is told again, and the round that starts then does
// not start with the last one.
func TestNoneIsToldAgainBeforeAllWere(t *testing.T) {
	g := &Group{Jokes: []Joke{{ID: "a"}, {ID: "b"}, {ID: "c"}}}
	other := &Group{Jokes: []Joke{{ID: "z"}, {ID: "y"}}}
	told, last := Told{"z": true}, ""
	for turn := range 40 {
		seen := map[string]bool{}
		for range 3 {
			j, ok := Pick(told, last, func(n int) int { return turn % n }, nil, g)
			if !ok || seen[j.ID] || j.ID == last {
				t.Fatalf("round %d tells %q again, after %q", turn, j.ID, last)
			}
			seen[j.ID], told[j.ID], last = true, true, j.ID
		}
	}
	if !told["z"] {
		t.Error("another group was forgotten too")
	}
	if j, _ := Pick(told, "", func(n int) int { return n - 1 }, g, other); j.ID != "y" {
		t.Errorf("of two groups %q was picked, and only y is left", j.ID)
	}
	if _, ok := Pick(told, "", func(int) int { return 0 }, nil); ok {
		t.Error("no group has a joke")
	}
}

func TestAWrongFileIsRefused(t *testing.T) {
	b, err := data.Jokes.ReadFile(File)
	if err != nil {
		t.Fatal(err)
	}
	good := string(b)
	const text = `"text": "What is brown and sticky?"`
	for _, c := range []struct{ name, was, is, says string }{
		{"an unknown field", text, text + `, "loud": true`, "loud"},
		{"an unknown time", `"when": "night"`, `"when": "rain"`, "when"},
		{"a group twice", `"when": "night"`, `"when": "walk"`, "twice"},
		{"an animal of no kind", `"when": "animal", "of": "rabbit"`, `"when": "animal"`, "which one"},
		{"a night of somebody", `"when": "night"`, `"when": "night", "of": "cook"`, "of nobody"},
		{"an id twice", `"riddle_towel"`, `"riddle_stick"`, "jokes[1].id"},
		{"no id", `"riddle_towel"`, `"Towel!"`, "jokes[1].id"},
		{"a riddle with no answer", text + `, "answer": "A stick. I ate it before I could finish the joke."`, text, "answer"},
		{"an empty line", text, `"text": ""`, "letters"},
		{"a long line", text, `"text": "` + strings.Repeat("a", 160) + `."`, "161 letters"},
		{"three sentences", text, `"text": "One. Two! Three?"`, "3 sentences"},
		{"a digit", text, `"text": "I am 300."`, "numbers as words"},
		{"no end", text, `"text": "I am"`, "end"},
		{"a space too many", text, `"text": "I  am."`, "space"},
	} {
		file := strings.Replace(good, c.was, c.is, 1)
		if file == good {
			t.Fatalf("%s: nothing was changed", c.name)
		}
		if _, err := Read(File, []byte(file)); err == nil || !strings.Contains(err.Error(), c.says) {
			t.Errorf("%s: got %v, want an error about %q", c.name, err, c.says)
		}
	}
}
