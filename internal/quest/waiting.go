package quest

import (
	"slices"
	"sync"
)

// Waiting are the quests that are written and that the game does not offer
// yet, as the engine lacks something they need: docs/quests/needs-2.5.md says
// what. Whoever builds the last thing a quest needs takes its line out here,
// and nothing else: TestAnOfferedQuestCanBePlayed says when it is too early.
var Waiting = []string{
	"playhouse_please", "window_box_wars", "large_chair", // group A
	"who_took_blankets", "careful_scratches", // group B
	"the_lullaby", "the_warm_thing", "seat_at_the_table", // group C
}

// Waits says whether a quest is one of Waiting.
func Waits(id string) bool { return slices.Contains(Waiting, id) }

// Written gives every quest built into the program, those that wait too: for
// checks, and for "-quest" of one that waits. The game plays Built.
func Written() *Book { return written() }

// Offered gives the book without the quests that wait.
func (b *Book) Offered() *Book {
	o := *b
	o.Quests = slices.DeleteFunc(slices.Clone(b.Quests), func(q *Quest) bool { return Waits(q.ID) })
	return &o
}

var built = sync.OnceValue(func() *Book { return Written().Offered() })

// Built gives the quests the game offers. A built-in file that does not read
// is a mistake in the program: a test reads them.
func Built() *Book { return built() }

// A lack is something a quest file may say that the engine does not do yet.
// Each group of docs/quests/needs-2.5.md has its own list, in its own file,
// and takes a line out as it builds it.
type lack struct {
	name string
	in   func(*Quest) bool
}

// Lacks gives what a quest asks for that the engine does not do yet.
func (q *Quest) Lacks() (out []string) {
	for _, l := range slices.Concat(peopleLacks, thingsLacks, scenesLacks, buildsLacks, trailLacks, feastLacks) {
		if l.in(q) {
			out = append(out, l.name)
		}
	}
	return out
}

// step makes a lack of something a step says.
func step(is func(*Step) bool) func(*Quest) bool {
	return func(q *Quest) bool {
		return slices.ContainsFunc(q.Steps, func(s Step) bool { return is(&s) })
	}
}

// line makes a lack of something a line of a talk says.
func line(is func(Line) bool) func(*Quest) bool {
	return func(q *Quest) bool {
		return slices.ContainsFunc(q.Talks, func(t Talk) bool { return slices.ContainsFunc(t.Lines, is) })
	}
}
