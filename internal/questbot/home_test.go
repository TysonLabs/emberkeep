package questbot_test

import (
	"slices"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	"github.com/TysonLabs/emberkeep/internal/quest"
	"github.com/TysonLabs/emberkeep/internal/questbot"
	"github.com/TysonLabs/emberkeep/internal/server"
)

// Robots finish every quest of the game in a Home land too, where no Keep is
// (#549), alone and as four. On the way every trail ends at what its step
// wants (reach_test.go), and every thing stands on the ground (stand_test.go).
func TestRobotsFinishEveryQuestAtHome(t *testing.T) {
	t.Parallel()
	book := quest.Built()
	for i, q := range book.Quests {
		t.Run(q.ID, func(t *testing.T) {
			t.Parallel()
			if testing.Short() && i > 0 {
				t.Skip("-short plays the first quest only")
			}
			_, reached := playIt(t, book, q.ID, hexgrid.Home, stands(t, q))
			marked(t, q, reached)
		})
	}
}

// One robot plays the whole Spring story in one world, from the first quest
// to the last, as a keeper does: with what each quest leaves them, and with
// no step skipped. Only the levels some quests ask for are left out: they are
// for the dungeons between them.
func TestARobotPlaysTheWholeStory(t *testing.T) {
	t.Parallel()
	for name, layout := range map[string]hexgrid.Layout{"old": hexgrid.Old, "home": hexgrid.Home} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if testing.Short() {
				t.Skip("-short plays the first quest only")
			}
			book := *quest.Built()
			book.Quests = slices.Clone(book.Quests)
			for i, q := range book.Quests {
				free := *q
				free.Needs.Level = 0
				book.Quests[i] = &free
			}
			s, err := server.New(server.Config{Generate: questbot.MadeLand, Seed: 3, Capacity: 1, OldLayout: layout == hexgrid.Old, Quests: &book})
			if err != nil {
				t.Fatal(err)
			}
			hello := questbot.Hellos(1)
			for _, q := range book.Quests {
				if r, err := questbot.Play(s, questbot.Config{Book: &book, Quest: q.ID, Keepers: 1, Hellos: hello, Answer: 1}); err != nil {
					t.Fatalf("%s: %v\n%s", q.ID, err, r)
				}
			}
		})
	}
}
