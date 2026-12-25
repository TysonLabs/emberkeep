package quest

import (
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// Every bubble has an id that no other has, and the recordings that are there
// say the words of the line whose id they have.
func TestEverySpokenLineHasAnIDOfItsOwn(t *testing.T) {
	type said struct{ who, text string }
	all := map[string]said{}
	add := func(id string, s said) {
		if was, twice := all[id]; id == "" || twice && was != s {
			t.Errorf("%q is the id of %v and of %v", id, was, s)
		}
		all[id] = s
	}
	// The words for a Home world are lines too, and have ids of their own.
	for _, q := range slices.Concat(Built().Quests, Built().Home().Quests) {
		for _, k := range q.Talks {
			for _, l := range k.Lines {
				if l.Who != You {
					add(q.LineID(k.ID, l), said{l.Who, l.Text})
				}
			}
			for _, c := range k.Choices {
				for _, r := range Readers {
					add(q.AnswerID(r, k.ID, c.ID), said{r, c.Text})
				}
			}
		}
		for _, s := range q.Steps {
			add(q.HintID(s.ID, false), said{"pip", s.Hints.Nudge})
			add(q.HintID(s.ID, true), said{"pip", s.Hints.Show})
		}
	}
	if len(all) < 1000 {
		t.Fatalf("only %d lines", len(all))
	}
	b, err := os.ReadFile(filepath.Join("..", "..", "data", "speech", "manifest.json"))
	if err != nil {
		t.Fatal(err)
	}
	var made map[string]struct {
		Text string `json:"text"`
	}
	if err := json.Unmarshal(b, &made); err != nil {
		t.Fatal(err)
	}
	maps.DeleteFunc(made, func(id string, _ struct {
		Text string `json:"text"`
	}) bool {
		return strings.HasPrefix(id, "joke-") // internal/jokebook checks those
	})
	n := 0
	for id, m := range made {
		if s, ok := all[id]; ok {
			n++
			if s.text != m.Text {
				t.Errorf("%s was recorded as %q, and now says %q", id, m.Text, s.text)
			}
			if _, err := os.Stat(filepath.Join("..", "..", "data", "speech", s.who, id+".mp3")); err != nil {
				t.Error(err)
			}
		}
	}
	if n < len(made)-40 { // the others are tools/speech/lines
		t.Errorf("%d of %d recordings are of no line the game knows", len(made)-n, len(made))
	}
}

// A line keeps its id when the lines before it are not for a keeper.
func TestALineKeepsItsIDWhenOthersAreLeftOut(t *testing.T) {
	q := &Quest{ID: "tea", Talks: []Talk{{ID: "table", Lines: []Line{
		{Who: "pip", Text: "Hello again.", When: &When{Done: "soup"}}, {Who: "smith", Text: "TEA!"}, {Who: "pip", Text: "Loud.", Speech: "own"}}}}}
	k, _ := q.Talk("table")
	heard := k.For(Journal{})
	var ids []string
	for _, l := range heard.Lines {
		ids = append(ids, q.LineID("table", l))
	}
	if want := []string{"tea-table-2", "own"}; !slices.Equal(ids, want) {
		t.Errorf("the ids are %v, want %v", ids, want)
	}
	if id := q.LineID("none", heard.Lines[0]); id != "" {
		t.Errorf("a talk that is not there gives %q", id)
	}
}
