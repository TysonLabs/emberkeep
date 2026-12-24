package quest

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/fitting"
)

// finale are quests 18 to 25 (#472, #473), in the order they are told, with
// their scripts.
var finale = []struct{ id, script string }{
	{"playhouse_please", "18"}, {"window_box_wars", "19"}, {"large_chair", "20"},
	{"who_took_blankets", "21"}, {"careful_scratches", "22"}, {"the_lullaby", "23"}, {"the_warm_thing", "24"}, {"seat_at_the_table", "25"},
}

func TestTheFinaleIsInItsOrder(t *testing.T) {
	var got, want []string
	for _, q := range Written().Quests {
		if q.Chapter == "room" || q.Chapter == "warm_thing" {
			got = append(got, q.ID)
		}
	}
	for _, f := range finale {
		want = append(want, f.id)
	}
	if !slices.Equal(got, want) {
		t.Errorf("the last two chapters are %v, want %v", got, want)
	}
}

// scriptTable is a line of what each quest puts on the table (quest 25).
var scriptTable = regexp.MustCompile(`(?m)^\| \d+ \| [^|]+ \| \*\*([^*:]+):\*\* (.+) \|$`)

// The words of the finale are the scripts': every step but those of a group,
// which its script tells as one, every bubble and answer, and every Memory.
func TestTheFinaleSaysWhatItsScriptsSay(t *testing.T) {
	for _, f := range finale {
		q := Written().Quest(f.id)
		b, err := os.ReadFile(filepath.Join("..", "..", "docs", "quests", "scripts", f.script+"-"+f.id+".md"))
		if err != nil {
			t.Fatal(err)
		}
		script := strings.ReplaceAll(string(b), "\r\n", "\n")

		var steps, scripted []string
		for _, s := range q.Steps {
			if s.AnyOrder == "" {
				steps = append(steps, s.Kind+", "+s.Icon+": "+s.Objective)
			}
			for _, hint := range []string{s.Hints.Nudge, s.Hints.Show} {
				if !strings.Contains(script, hint) {
					t.Errorf("%s: step %s: the script has no hint %q", f.id, s.ID, hint)
				}
			}
		}
		kinds, aims := scriptKind.FindAllStringSubmatch(script, -1), scriptAim.FindAllStringSubmatch(script, -1)
		if len(kinds) != len(aims) {
			t.Fatalf("%s: the script has %d kinds and %d objectives", f.id, len(kinds), len(aims))
		}
		for i, k := range kinds {
			scripted = append(scripted, k[1]+", "+k[2]+": "+aims[i][1])
		}
		if !slices.Equal(steps, scripted) {
			t.Errorf("%s: the steps are\n%s\nand the script's\n%s", f.id, strings.Join(steps, "\n"), strings.Join(scripted, "\n"))
		}

		var got, want []string
		for _, m := range scriptBubble.FindAllStringSubmatch(script, -1) {
			if m[1] != "You" {
				want = append(want, m[1]+": "+strings.ReplaceAll(m[2], "**", ""))
				continue
			}
			for _, a := range scriptAnswer.FindAllStringSubmatch(m[2], -1) {
				want = append(want, "You: "+a[1])
			}
		}
		for _, m := range scriptTable.FindAllStringSubmatch(script, -1) {
			want = append(want, strings.Replace(m[1], "The Ghost", "The Nervous Ghost", 1)+": "+m[2])
		}
		for _, talk := range q.Talks {
			all := ""
			for _, l := range talk.Lines {
				who, _ := Written().Cast.Member(l.Who)
				if strings.HasPrefix(talk.ID, "table_") {
					all = strings.TrimPrefix(all+" "+l.Text, " ")
					if all != l.Text {
						got = got[:len(got)-1] // one line of the table, in two bubbles
					}
					got = append(got, who.Name+": "+all)
					continue
				}
				got = append(got, who.Name+": "+l.Text)
			}
			for _, c := range talk.Choices {
				got = append(got, "You: "+c.Text)
			}
		}
		slices.Sort(got)
		slices.Sort(want)
		for _, l := range got {
			if !slices.Contains(want, l) {
				t.Errorf("%s: the script does not have: %s", f.id, l)
			}
		}
		for _, l := range want {
			if !slices.Contains(got, l) {
				t.Errorf("%s: only the script has: %s", f.id, l)
			}
		}

		memories := scriptMemory.FindAllStringSubmatch(script, -1)
		if len(memories) != len(q.Memories) {
			t.Fatalf("%s: %d Memories, and the script has %d", f.id, len(q.Memories), len(memories))
		}
		for i, m := range q.Memories {
			if m.Name != memories[i][1] || m.Text != memories[i][2] {
				t.Errorf("%s: the Memory %s is %q, %q; the script has %q", f.id, m.ID, m.Name, m.Text, memories[i][1:])
			}
		}
	}
}

// What a build asks for by name is in the Library.
func TestABuildAsksForThingsThatAreThere(t *testing.T) {
	pieces := map[string]bool{}
	library, err := fitting.Shipped()
	if err != nil {
		t.Fatal(err)
	}
	for _, k := range library.All() {
		pieces[k.Piece] = true
	}
	for _, q := range Written().Quests {
		for i, s := range q.Steps {
			if s.Build == nil {
				continue
			}
			for _, c := range s.Build.Checks {
				for _, of := range c.Of {
					if c.What == "fittings" && !pieces[of] {
						t.Errorf("%s: steps[%d]: there is no fitting %q", q.ID, i+1, of)
					}
				}
			}
		}
	}
}

// The feast has a thing for each quest before it, there for who did that
// quest, and what is said at it is that quest's. Nothing at the table tells of
// the egg.
func TestTheFeastRemembersEveryQuest(t *testing.T) {
	q := Written().Quest("seat_at_the_table")
	p, _ := q.Prop("friend_glow")
	s := q.Steps[q.Step("round_table")]
	n := 0
	for i, o := range Written().Quests {
		if o.ID == q.ID || o.ID == "the_warm_thing" {
			continue
		}
		n++
		if i >= len(p.Spots) || p.Spots[i].When == nil || p.Spots[i].When.Done != o.ID {
			t.Errorf("place %d of the feast is not that of %s", i+1, o.ID)
			continue
		}
		if got := s.SaysAt(Did{What: DidUse, Prop: p.ID, Spot: i + 1}, 0, 1, Counted); got != "table_"+o.ID {
			t.Errorf("at the thing of %s it says %q", o.ID, got)
		}
	}
	if n != len(p.Spots) {
		t.Errorf("%d things at the feast, for %d quests", len(p.Spots), n)
	}
}
