package questbot_test

import (
	"fmt"
	"os"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/quest"
	"github.com/TysonLabs/emberkeep/internal/questbot"
	"github.com/TysonLabs/emberkeep/internal/server"
)

// stepsDay is a quest of every step that came with 2.4 (#462): the Keep's own
// key, lock and lever, keys in time and held, mirrors, runaways, bricks to
// turn, and going past, to any of, jumping and standing still.
func stepsDay(t *testing.T) *quest.Book {
	t.Helper()
	const name = "../server/testdata/quests/steps_day.json"
	raw, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	q, err := quest.Read(name, raw)
	if err != nil {
		t.Fatal(err)
	}
	return &quest.Book{Quests: []*quest.Quest{q}, Cast: quest.Built().Cast, Stages: quest.Built().Stages}
}

// One robot plays them alone and four as a party, and one of them leaves the
// game and comes back in the middle of each.
func TestRobotsPlayTheStepsOfTheHousehold(t *testing.T) {
	t.Parallel()
	book := stepsDay(t)
	for _, n := range []int{1, 4} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			t.Parallel()
			s, err := server.New(server.Config{Generate: questbot.MadeLand, Seed: 3, Capacity: n, Armed: true, Quests: book, OldLayout: true})
			if err != nil {
				t.Fatal(err)
			}
			r, err := questbot.Play(s, questbot.Config{Book: book, Quest: "steps_day", Keepers: n})
			t.Logf("%d robots:\n%s", n, r)
			if err != nil {
				t.Error(err)
			}
			for _, st := range r.Steps {
				if st.Seconds > 80 {
					t.Errorf("%s took %.0f s: a robot does not wait for a hint", st.ID, st.Seconds)
				}
			}
		})
	}
}
