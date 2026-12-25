package questbot_test

import (
	"fmt"
	"os"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/quest"
	"github.com/TysonLabs/emberkeep/internal/questbot"
	"github.com/TysonLabs/emberkeep/internal/server"
)

// Robots play the two sample quests on the server's own rules (#462): the
// small one of docs/quests.md, and one with every kind of step, its fights
// and its set pieces. One plays alone and four as a party, and one of them
// leaves the game in every step.
func TestRobotsPlayEveryKindOfStep(t *testing.T) {
	t.Parallel()
	book := &quest.Book{Cast: quest.Built().Cast, Stages: quest.Built().Stages}
	for _, name := range []string{"../quest/testdata/quests/late_book.json", "../server/testdata/quests/grand_tour.json", "../server/testdata/quests/people_day.json", "../server/testdata/quests/scene_tour.json"} {
		raw, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		q, err := quest.Read(name, raw)
		if err != nil {
			t.Fatal(err)
		}
		for i := range q.Steps {
			if u := q.Steps[i].Use; u != nil {
				u.Hit = nil // the robot uses things and does not strike them
			}
		}
		book.Quests = append(book.Quests, q)
	}
	for _, q := range book.Quests {
		for _, n := range []int{1, 4} {
			t.Run(fmt.Sprintf("%s/%d", q.ID, n), func(t *testing.T) {
				t.Parallel()
				s, err := server.New(server.Config{Generate: questbot.MadeLand, Seed: 3, Capacity: n, Armed: true, Quests: book, OldLayout: true})
				if err != nil {
					t.Fatal(err)
				}
				r, err := questbot.Play(s, questbot.Config{Book: book, Quest: q.ID, Keepers: n, Answer: n})
				if err != nil {
					t.Error(err)
				}
				t.Logf("%s", r)
				if r.Left < len(q.Steps) {
					t.Errorf("they left %d times in %d steps", r.Left, len(q.Steps))
				}
			})
		}
	}
}
