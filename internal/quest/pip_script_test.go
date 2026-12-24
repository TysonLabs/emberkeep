package quest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The script of a quest is what people read, and the JSON what they hear:
// each line of Pip's talks is in both, word for word.
func TestPipsLinesAreInTheScripts(t *testing.T) {
	n := 0
	for _, q := range Written().Quests {
		names, err := filepath.Glob(filepath.Join("..", "..", "docs", "quests", "scripts", "*-"+q.ID+".md"))
		if err != nil || len(names) != 1 {
			t.Errorf("%s: %d scripts (%v)", q.ID, len(names), err)
			continue
		}
		b, err := os.ReadFile(names[0])
		if err != nil {
			t.Fatal(err)
		}
		script := strings.Join(strings.Fields(string(b)), " ")
		for _, talk := range q.Talks {
			for i, l := range talk.Lines {
				if l.Who != "pip" {
					continue
				}
				if n++; !strings.Contains(script, l.Text) {
					t.Errorf("%s: talks %s, line %d: %q is not in %s", q.ID, talk.ID, i+1, l.Text, filepath.Base(names[0]))
				}
			}
		}
	}
	if n < 250 {
		t.Errorf("only %d lines of Pip's were read", n)
	}
}
