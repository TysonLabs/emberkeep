package quest

import (
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
	"unicode"
)

// oddJobs are the six quests of #471, in the quest log's order, with their
// scripts, what they give, and the quest that must come before.
var oddJobs = []struct{ id, script, weapon, after string }{
	{"house_went_boo", "12", "twin_daggers", "better_together"},
	{"soup_of_the_century", "13", "throwing_axes", "polite_weeds"},
	{"one_boot", "14", "crossbow", "polite_weeds"},
	{"last_brick", "15", "stone_wand", "polite_weeds"},
	{"moved_the_moon", "16", "storm_rod", "polite_weeds"},
	{"statue_blinked", "17", "spear", "polite_weeds"},
}

func oddJob(t *testing.T, id string) *Quest {
	t.Helper()
	q := Built().Quest(id)
	if q == nil {
		t.Fatalf("there is no quest %q", id)
	}
	return q
}

// The six Odd Jobs are there, in order, each with its weapon. A quest that
// must come first is asked for as soon as it is in the folder too: until
// then the reader would refuse the need.
func TestTheOddJobs(t *testing.T) {
	for i, o := range oddJobs {
		q := oddJob(t, o.id)
		if q.Chapter != "odd_jobs" || q.Order != i+1 || q.Rewards.Weapon != o.weapon {
			t.Errorf("%s: chapter %s, order %d, weapon %q; want odd_jobs, %d, %q", o.id, q.Chapter, q.Order, q.Rewards.Weapon, i+1, o.weapon)
		}
		if Built().Quest(o.after) != nil && !slices.Contains(q.Needs.Quests, o.after) {
			t.Errorf("%s: %s is built now, so add it to needs.quests", o.id, o.after)
		}
	}
}

// Every talk of an Odd Job is reached, from a step, an answer, or a prop's
// thing (a talk named as Prop.Mark names it is said as that thing is used).
// No talk goes round for ever, and none has a digit, so it can be recorded.
func TestTheOddJobsTalksAreReached(t *testing.T) {
	for _, o := range oddJobs {
		q := oddJob(t, o.id)
		reached := map[string]bool{}
		var walk func(id string, on []string)
		walk = func(id string, on []string) {
			if id == "" {
				return
			}
			if slices.Contains(on, id) {
				t.Errorf("%s: talk %s comes back to itself", o.id, id)
				return
			}
			reached[id] = true
			talk, _ := q.Talk(id)
			for _, c := range talk.Choices {
				walk(c.Then, append(slices.Clone(on), id))
			}
		}
		for _, s := range q.Steps {
			walk(s.Before, nil)
			walk(s.After, nil)
			if s.Talk != nil {
				walk(s.Talk.Talk, nil)
			}
			if s.Choose != nil {
				walk(s.Choose.Talk, nil)
			}
		}
		for _, p := range q.Props {
			for i := range p.Spots {
				if _, ok := q.Talk(p.Mark(i + 1)); ok {
					walk(p.Mark(i+1), nil)
				}
			}
		}
		for _, talk := range q.Talks {
			if !reached[talk.ID] {
				t.Errorf("%s: nothing says talk %s", o.id, talk.ID)
			}
			for _, l := range talk.Lines {
				if strings.ContainsFunc(l.Text, unicode.IsDigit) {
					t.Errorf("%s: talk %s has a digit: %q", o.id, talk.ID, l.Text)
				}
			}
		}
	}
}

// passedOn are those in the scripts who are not in the cast, by the id they
// should get: until then Pip says what they say.
var passedOn = []struct{ name, id, says string }{
	{"The Onion", "onion", "The onion says, "},
	{"The Lamplighter", "lamplighter", "The lamplighter says, "},
	{"The Guardian with the Beard", "gate_guardian_beard", "The one with the beard says, "},
}

// Once one of them is in the cast, they say their own lines.
func TestTheOddJobsLinesGoToTheirSpeakers(t *testing.T) {
	for _, p := range passedOn {
		if _, ok := Built().Cast.Member(p.id); !ok {
			continue
		}
		for _, o := range oddJobs {
			for _, talk := range oddJob(t, o.id).Talks {
				for _, l := range talk.Lines {
					if strings.HasPrefix(l.Text, p.says) {
						t.Errorf("%s: %s is in the cast now, so talk %s must have them say %q", o.id, p.id, talk.ID, l.Text)
					}
				}
			}
		}
	}
}

var (
	scriptLine  = regexp.MustCompile(`^> \*\*(.+?)(?::\*\*|\*\* \*\(.*?\)\*:) (.+)$`)
	scriptField = regexp.MustCompile(`(?s)\*\*Objective:\*\* ([^\n]+)`)
	scriptHint  = regexp.MustCompile(`\*\*Hint [12]:\*\* "([^\n]*?)"(?: |\n)`)
	answer      = regexp.MustCompile(`"([^"]+)"`)
)

// The words are the scripts' (docs/quests/scripts): every bubble, answer,
// objective and hint.
func TestTheOddJobsSayWhatTheirScriptsSay(t *testing.T) {
	// Only a keeper who has done the Smith's quest may be offered this
	// answer, and a choice cannot say so.
	const smith = "The Smith left it out for somebody."
	const smithReply = "The SMITH? Well, somebody is getting the small potatoes tonight."
	for _, o := range oddJobs {
		q := oddJob(t, o.id)
		file := "../../docs/quests/scripts/" + o.script + "-" + o.id + ".md"
		b, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		script := strings.ReplaceAll(string(b), "\r\n", "\n")
		said, answers, hints, objectives := map[string]bool{}, map[string]bool{}, map[string]bool{}, []string{}
		for _, talk := range q.Talks {
			for _, l := range talk.Lines {
				said[l.Who+": "+l.Text] = true
			}
			for _, c := range talk.Choices {
				answers[c.Text] = true
			}
		}
		for _, s := range q.Steps {
			objectives = append(objectives, s.Objective)
			hints[s.Hints.Nudge], hints[s.Hints.Show] = true, true
		}
		var want []string
		for _, m := range scriptField.FindAllStringSubmatch(script, -1) {
			want = append(want, m[1])
		}
		if !slices.Equal(objectives, want) {
			t.Errorf("%s: the objectives are %q, and the script's %q", o.id, objectives, want)
		}
		for _, m := range scriptHint.FindAllStringSubmatch(script, -1) {
			if !hints[m[1]] {
				t.Errorf("%s: no hint %q", o.id, m[1])
			}
		}
		lines := 0
		for _, line := range strings.Split(script, "\n") {
			m := scriptLine.FindStringSubmatch(line)
			if m == nil {
				if strings.HasPrefix(line, "> ") {
					t.Errorf("%s: this line of the script is not read: %s", o.id, line)
				}
				continue
			}
			lines++
			name, text := m[1], m[2]
			if name == "You" {
				for _, a := range answer.FindAllStringSubmatch(text, -1) {
					if a[1] != smith && !answers[a[1]] {
						t.Errorf("%s: no answer %q", o.id, a[1])
					}
				}
				continue
			}
			who := ""
			for _, c := range Built().Cast.Members {
				if c.Name == name || c.Name == "The Nervous "+strings.TrimPrefix(name, "The ") || c.ID == "gate_guardian" && name == "The Guardian with the Scarf" {
					who = c.ID
				}
			}
			for _, p := range passedOn {
				if _, ok := Built().Cast.Member(p.id); name == p.name && ok {
					who = p.id
				} else if name == p.name {
					who, text = "pip", p.says+`"`+strings.ReplaceAll(text, `"`, "'")+`"`
				}
			}
			if text != smithReply && !said[who+": "+text] {
				t.Errorf("%s: %s (%s) does not say %q", o.id, name, who, text)
			}
		}
		if lines == 0 {
			t.Errorf("%s: no line was read from %s", o.id, file)
		}
	}
}
