package questbot_test

import (
	"strings"
	"sync"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
	"github.com/TysonLabs/emberkeep/internal/questbot"
	"github.com/TysonLabs/emberkeep/internal/server"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
)

// Robots finish every quest of the game on a real server, one alone and a
// party of four, and leave and come back in the middle of each step.
func TestRobotsFinishEveryQuest(t *testing.T) {
	t.Parallel()
	book := quest.Built()
	if len(book.Quests) == 0 {
		t.Skip("the game has no quests yet")
	}
	var mu sync.Mutex
	weapons := 0.0
	t.Cleanup(func() { // after every quest has been played
		if weapons > weaponsTime {
			t.Errorf("the lessons of the basic weapons take a new reader about %.0f s, over %.0f", weapons, weaponsTime)
		}
		t.Logf("the lessons of the basic weapons: about %.0f s for a new reader", weapons)
	})
	for i, q := range book.Quests {
		t.Run(q.ID, func(t *testing.T) {
			t.Parallel()
			if testing.Short() && i > 0 {
				t.Skip("-short plays the first quest only")
			}
			alone, _ := playIt(t, book, q.ID, hexgrid.Old, 3, nil)
			if q.Chapter == quest.Chapters[0].ID && q.Rewards.Weapon != "" {
				mu.Lock()
				weapons += alone
				mu.Unlock()
			}
		})
	}
}

// playIt plays a quest alone and as four, on one server: one keeper has the
// first piece of land, and the four the next ones. It gives childTime of the
// one alone.
func playIt(t *testing.T, book *quest.Book, id string, layout hexgrid.Layout, seed uint32, watch func(worldgen.Land, int, []proto.QuestProp)) (alone float64, reached []questbot.Reach) {
	s, err := server.New(server.Config{Generate: questbot.MadeLand, Seed: seed, Capacity: 5, OldLayout: layout == hexgrid.Old})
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
		r, err := questbot.Play(s, questbot.Config{Book: book, Quest: id, Keepers: len(hellos), Hellos: hellos, Answer: len(hellos), Watch: watch})
		t.Logf("%s, %d robots:\n%s", id, len(hellos), r)
		if err != nil {
			t.Errorf("%d robots: %v", len(hellos), err)
		}
		if len(hellos) == 1 {
			reached = r.Reached
			alone = childTime(book.Quest(id), r.Seconds)
			t.Logf("%s, alone: about %.0f s for a new reader", id, alone)
		}
	}
	return alone, reached
}

// weaponsTime is how long the lessons that give the four basic weapons may
// take a keeper alone (#467), in seconds.
const weaponsTime = 15 * 60.0

// childTime guesses how long a new reader takes for a quest that a robot
// plays in so many seconds: three times as long for the doing, and the words
// that come by themselves read one after another at 90 words a minute, with
// the longest answer to each question. "Tell me more" is not counted. It is a
// guess, to see a quest grow too long. Only play tells the time.
func childTime(q *quest.Quest, robot float64) float64 {
	words := 0
	var read func(id string) int
	read = func(id string) int {
		t, ok := q.Talk(id)
		if !ok {
			return 0
		}
		n, most := 0, 0
		for _, l := range t.Lines {
			if !l.More {
				n += len(strings.Fields(l.Text))
			}
		}
		for _, c := range t.Choices {
			n += len(strings.Fields(c.Text))
			most = max(most, read(c.Then))
		}
		return n + most
	}
	for _, s := range q.Steps {
		words += len(strings.Fields(s.Objective)) + read(s.Before) + read(s.After)
		switch {
		case s.Talk != nil:
			words += read(s.Talk.Talk)
		case s.Choose != nil:
			words += read(s.Choose.Talk)
		}
	}
	return 3*robot + float64(words)/1.5
}
