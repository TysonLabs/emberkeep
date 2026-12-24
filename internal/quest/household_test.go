package quest

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// household are the quests of #470, 7 to 11, and the script of each.
var household = []struct{ id, script string }{
	{"slightly_overdue", "07"},
	{"until_a_spoon", "08"},
	{"nobody_said_stop", "09"},
	{"hide_and_seek", "10"},
	{"forgotten_song", "11"},
}

var (
	scriptKind   = regexp.MustCompile(`(?m)^- \*\*Kind:\*\* ` + "`(\\w+)`" + ` · \*\*Icon:\*\* ` + "`(\\w+)`")
	scriptAim    = regexp.MustCompile(`(?m)^- \*\*Objective:\*\* (.+)$`)
	scriptBubble = regexp.MustCompile(`(?m)^> \*\*([^*:]+):?\*\*(?: \*\([^)]*\)\*)?:? (.+)$`)
	scriptAnswer = regexp.MustCompile(`"([^"]*)"`)
	scriptMemory = regexp.MustCompile(`(?m)^- \*\*Memory, "(.+)":\*\* \*(.+)\*$`)
)

// Each quest of the household says what its script says: the same steps in
// the same order, every bubble by the same speaker, every answer and every
// Memory. When the two differ, one of them was changed alone.
func TestTheHouseholdQuestsSayWhatTheirScriptsSay(t *testing.T) {
	for _, h := range household {
		q := Written().Quest(h.id)
		if q == nil {
			t.Fatalf("there is no quest %s", h.id)
		}
		b, err := os.ReadFile(filepath.Join("..", "..", "docs", "quests", "scripts", h.script+"-"+h.id+".md"))
		if err != nil {
			t.Fatal(err)
		}
		script := strings.ReplaceAll(string(b), "\r\n", "\n")

		kinds, aims := scriptKind.FindAllStringSubmatch(script, -1), scriptAim.FindAllStringSubmatch(script, -1)
		if len(kinds) != len(q.Steps) || len(aims) != len(q.Steps) {
			t.Fatalf("%s: %d steps, and the script has %d", h.id, len(q.Steps), len(kinds))
		}
		for i, s := range q.Steps {
			if s.Kind != kinds[i][1] || s.Icon != kinds[i][2] || s.Objective != aims[i][1] {
				t.Errorf("%s: step %s is %s, %s, %q; the script has %s, %s, %q", h.id, s.ID, s.Kind, s.Icon, s.Objective, kinds[i][1], kinds[i][2], aims[i][1])
			}
			for _, hint := range []string{s.Hints.Nudge, s.Hints.Show} {
				if !strings.Contains(script, hint) {
					t.Errorf("%s: step %s: the script has no hint %q", h.id, s.ID, hint)
				}
			}
		}

		var want, got []string
		for _, m := range scriptBubble.FindAllStringSubmatch(script, -1) {
			if m[1] == "You" {
				for _, a := range scriptAnswer.FindAllStringSubmatch(m[2], -1) {
					want = append(want, "You: "+a[1])
				}
				continue
			}
			want = append(want, m[1]+": "+m[2])
		}
		for _, talk := range q.Talks {
			for _, l := range talk.Lines {
				who, _ := Written().Cast.Member(l.Who)
				got = append(got, who.Name+": "+l.Text)
			}
			for _, c := range talk.Choices {
				got = append(got, "You: "+c.Text)
			}
		}
		slices.Sort(want)
		slices.Sort(got)
		if !slices.Equal(got, want) {
			for _, l := range got {
				if !slices.Contains(want, l) {
					t.Errorf("%s: the script does not have: %s", h.id, l)
				}
			}
			for _, l := range want {
				if !slices.Contains(got, l) {
					t.Errorf("%s: only the script has: %s", h.id, l)
				}
			}
			t.Errorf("%s: %d bubbles and answers, and the script has %d", h.id, len(got), len(want))
		}

		memories := scriptMemory.FindAllStringSubmatch(script, -1)
		if len(memories) != len(q.Memories) {
			t.Fatalf("%s: %d Memories, and the script has %d", h.id, len(q.Memories), len(memories))
		}
		for i, m := range q.Memories {
			if m.Name != memories[i][1] || m.Text != memories[i][2] {
				t.Errorf("%s: the Memory %s is %q, %q; the script has %q", h.id, m.ID, m.Name, m.Text, memories[i][1:])
			}
		}
	}
}

// Every talk is heard: a step names it, or an answer leads to it, or it is
// said in the middle of one. Talk has no digits, so that it can be spoken as it is.
func TestEveryTalkOfTheHouseholdIsHeard(t *testing.T) {
	for _, h := range household {
		q := Written().Quest(h.id)
		heard := map[string]bool{}
		for _, s := range q.Steps {
			heard[s.Before], heard[s.After] = true, true
			for _, y := range s.Says {
				heard[y.Talk] = true
			}
			if s.Talk != nil {
				heard[s.Talk.Talk] = true
			}
			if s.Choose != nil {
				heard[s.Choose.Talk] = true
			}
		}
		var silent []string
		for _, talk := range q.Talks {
			for _, c := range talk.Choices {
				heard[c.Then] = true
			}
		}
		for _, talk := range q.Talks {
			if !heard[talk.ID] {
				silent = append(silent, talk.ID)
			}
			for _, l := range talk.Lines {
				if strings.ContainsAny(l.Text, "0123456789") {
					t.Errorf("%s: talk %s has a digit: %q", h.id, talk.ID, l.Text)
				}
			}
		}
		if len(silent) > 0 {
			t.Errorf("%s: no step names the talks %v", h.id, silent)
		}
	}
}

// The household comes after the Gardener's quest (#468), and the Captain's note
// goes round when the Librarian is awake too.
func TestTheHouseholdComesAfterTheGardener(t *testing.T) {
	needs := func(id, first string) {
		b := Written()
		if !slices.ContainsFunc(b.Before(b.Quest(id)), func(q *Quest) bool { return q.ID == first }) {
			t.Errorf("%s: it does not need %s", id, first)
		}
	}
	for _, id := range []string{"slightly_overdue", "nobody_said_stop", "hide_and_seek"} {
		needs(id, "polite_weeds")
	}
	needs("nobody_said_stop", "slightly_overdue")
}
