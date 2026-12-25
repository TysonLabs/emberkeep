package questcheck

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

// The rules of the text (docs/quests.md, "Writing for two readers").
const (
	maxSentences = 2  // of a bubble, a hint or a Memory
	longWord     = 8  // an objective's word with more letters is flagged
	longSentence = 14 // a sentence with more words is flagged
	manyFoes     = 10 // so many of one kind is a bounty, not a quest
)

// hard are short words that a child of six may not know, with a plainer one.
var hard = map[string]string{
	"acquire": "get", "activate": "light, pull or press", "assist": "help", "collect": "find", "deliver": "bring", "descend": "go down",
	"eliminate": "calm", "ensure": "make sure", "escort": "walk with", "gather": "find", "interact": "touch", "locate": "find",
	"obtain": "get", "proceed": "go", "repair": "mend", "retrieve": "bring", "return": "go back", "slay": "calm", "vanquish": "calm",
}

// dark are words that frighten or blame: nobody dies in this story.
var dark = map[string]bool{
	"blood": true, "bloody": true, "corpse": true, "dead": true, "death": true, "die": true, "died": true, "dies": true, "dying": true,
	"fail": true, "failed": true, "kill": true, "killed": true, "kills": true, "murder": true, "murdered": true, "stupid": true,
	"idiot": true, "hate": true, "slay": true,
}

// sentences gives the sentences of a text: each ends in . ! ? or ... before
// a space, a closing quote or the end.
func sentences(s string) []string {
	var out []string
	start := 0
	runes := []rune(s)
	for i := 0; i < len(runes); i++ {
		if !strings.ContainsRune(".!?…", runes[i]) {
			continue
		}
		for i+1 < len(runes) && strings.ContainsRune(".!?…\"'”’)", runes[i+1]) {
			i++
		}
		if i+1 == len(runes) || unicode.IsSpace(runes[i+1]) {
			if t := strings.TrimSpace(string(runes[start : i+1])); t != "" {
				out = append(out, t)
			}
			start = i + 1
		}
	}
	if t := strings.TrimSpace(string(runes[start:])); t != "" {
		out = append(out, t)
	}
	return out
}

// words gives the words of a text in small letters, without what is round
// them.
func words(s string) []string {
	var out []string
	for _, w := range strings.FieldsFunc(s, func(r rune) bool { return unicode.IsSpace(r) || r == '-' || r == '–' || r == '—' }) {
		if w = strings.TrimFunc(w, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsNumber(r) }); w != "" {
			out = append(out, strings.ToLower(w))
		}
	}
	return out
}

// text checks what the quest says.
func (c *checker) text() {
	q := c.q
	// A name is learnt as a name, however long it is.
	names := map[string]bool{}
	name := func(s string) {
		for _, w := range words(s) {
			names[w], names[w+"s"] = true, true
		}
	}
	for _, m := range c.book.Cast.Members {
		name(m.Name)
	}
	for _, k := range c.known.Creatures {
		name(strings.ReplaceAll(k, "_", " "))
	}
	kind := func(at, s string) {
		for _, w := range words(s) {
			if dark[w] {
				c.advise(at, "%q: nothing frightening, and nobody is blamed", w)
			}
		}
	}
	// said checks a bubble, a hint or a Memory; "" is no words for a Home
	// world (quest.HomeWords).
	said := func(at, s string) {
		l := sentences(s)
		if len(l) > maxSentences {
			c.bad(at, "%d sentences, and the most is %d", len(l), maxSentences)
		}
		for _, x := range l {
			if n := len(words(x)); n > longSentence {
				c.advise(at, "a sentence of %d words: it reads best with %d or fewer", n, longSentence)
			}
		}
		kind(at, s)
	}
	objective := func(at, s string) {
		kind(at, s)
		if n := len(sentences(s)); n > 1 {
			c.bad(at, "%d sentences, and an objective is one thing to do", n)
		}
		if strings.ContainsAny(s, "?") {
			c.advise(at, "it asks something: an objective says what to do")
		}
		for _, w := range words(s) {
			switch plainer, is := hard[w]; {
			case is:
				c.advise(at, "%q is a hard word: %s", w, plainer)
			case utf8.RuneCountInString(w) > longWord && !names[w]:
				c.advise(at, "%q is a long word: is there a shorter one?", w)
			}
		}
	}
	homeSteps := q.InHome().Steps
	kind("name", q.Name)
	for i, t := range q.Talks {
		at := fmt.Sprintf("talks[%d]", i+1)
		plain := 0
		for j, l := range t.Lines {
			said(fmt.Sprintf("%s.lines[%d].text", at, j+1), l.Text)
			said(fmt.Sprintf("%s.lines[%d].home", at, j+1), l.Home)
			if !l.More {
				plain++
			}
		}
		if plain == 0 {
			c.bad(at+".lines", "every line is only for \"Tell me more\": the talk %q shows nothing", t.ID)
		}
		for j, ch := range t.Choices {
			kind(fmt.Sprintf("%s.choices[%d].text", at, j+1), ch.Text)
		}
	}
	for i, m := range q.Memories {
		said(fmt.Sprintf("memories[%d].text", i+1), m.Text)
	}
	for i, s := range q.Steps {
		at := fmt.Sprintf("steps[%d]", i+1)
		said(at+".hints.nudge", s.Hints.Nudge)
		said(at+".hints.show", s.Hints.Show)
		if s.Hints.Nudge == s.Hints.Show {
			c.advise(at+".hints", "show says no more than nudge: it is the answer")
		}
		objective(at+".objective", s.Objective)
		if h := s.Home; h != nil {
			said(at+".home.nudge", h.Nudge)
			said(at+".home.show", h.Show)
			objective(at+".home.objective", h.Objective)
			if in := homeSteps[i].Hints; in.Nudge == in.Show {
				c.advise(at+".home", "show says no more than nudge: it is the answer")
			}
		}
		if s.Defeat != nil {
			for j, f := range s.Defeat.Foes {
				if f.Count >= manyFoes {
					c.advise(fmt.Sprintf("%s.defeat.foes[%d].count", at, j+1), "%d of one kind is work for the quest board", f.Count)
				}
			}
		}
	}
}
