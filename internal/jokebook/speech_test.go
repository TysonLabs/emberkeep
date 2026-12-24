package jokebook

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A recording of a joke says the joke's words, and is of a joke that is
// there: tools/speech works out the same ids as Joke.Lines.
func TestTheRecordingsSayTheJokes(t *testing.T) {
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
	says := map[string]string{}
	for _, g := range Built().Groups {
		for _, j := range g.Jokes {
			for _, l := range j.Lines() {
				says[l.Speech] = l.Text
			}
		}
	}
	for id, m := range made {
		if strings.HasPrefix(id, spoken) && says[id] != m.Text {
			t.Errorf("%s was recorded as %q, and says %q", id, m.Text, says[id])
		}
	}
}
