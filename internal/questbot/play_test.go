package questbot_test

import (
	"testing"

	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
	"github.com/TysonLabs/emberkeep/internal/questbot"
	"github.com/TysonLabs/emberkeep/internal/server"
)

// Robots finish every quest of the game on a real server, one alone and a
// party of four, and leave and come back in the middle of each step.
func TestRobotsFinishEveryQuest(t *testing.T) {
	t.Parallel()
	book := quest.Built()
	if len(book.Quests) == 0 {
		t.Skip("the game has no quests yet")
	}
	for i, q := range book.Quests {
		t.Run(q.ID, func(t *testing.T) {
			t.Parallel()
			if testing.Short() && i > 0 {
				t.Skip("-short plays the first quest only")
			}
			playIt(t, book, q.ID)
		})
	}
}

// playIt plays a quest alone and as four, on one server: one keeper has the
// first piece of land, and the four the next ones.
func playIt(t *testing.T, book *quest.Book, id string) {
	s, err := server.New(server.Config{Seed: 3, Capacity: 5})
	if err != nil {
		t.Fatal(err)
	}
	all := questbot.Hellos(5)
	for _, hellos := range [][]proto.Hello{all[:1], all[1:]} {
		for _, h := range hellos {
			who, err := s.Join(h)
			if err != nil {
				t.Fatal(err)
			}
			s.Leave(who)
			if _, err := s.SkipToStep(who, book, id, 0); err != nil {
				t.Fatal(err)
			}
		}
		r, err := questbot.Play(s, questbot.Config{Book: book, Quest: id, Keepers: len(hellos), Hellos: hellos, Answer: len(hellos)})
		t.Logf("%s, %d robots:\n%s", id, len(hellos), r)
		if err != nil {
			t.Errorf("%d robots: %v", len(hellos), err)
		}
	}
}
