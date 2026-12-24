package questbot_test

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/quest"
	"github.com/TysonLabs/emberkeep/internal/questbot"
	"github.com/TysonLabs/emberkeep/internal/server"
)

// The song, the dragon and the feast (#473) are finished by one, by two who
// stay, by four of whom one leaves for good in the middle, and by one and by
// two over a game that is closed and opened again in every step. The book is
// of every written quest: these may still wait for others to be offered.
func TestTheWarmThingWithFriendsAndOverAClosedGame(t *testing.T) {
	t.Parallel()
	book := quest.Written()
	for _, q := range []struct{ id, gone string }{
		{"the_lullaby", "candles"}, {"the_warm_thing", "tiptoe"}, {"seat_at_the_table", "round_table"},
	} {
		if book.Quest(q.id).Step(q.gone) < 0 {
			t.Fatalf("%s has no step %s", q.id, q.gone)
		}
		for _, how := range []struct {
			name          string
			n             int
			gone          string
			stay, restart bool
		}{
			{"alone", 1, "", true, false}, {"two friends", 2, "", true, false}, {"four", 4, "", true, false},
			{"four and one leaves", 4, q.gone, true, false},
			{"closed alone", 1, "", false, true}, {"closed with two", 2, "", false, true},
		} {
			t.Run(q.id+" "+how.name, func(t *testing.T) {
				t.Parallel()
				if testing.Short() {
					t.Skip("-short")
				}
				s, err := server.New(server.Config{Seed: 3, Capacity: 4})
				if err != nil {
					t.Fatal(err)
				}
				s.PlayBook(book)
				hellos := questbot.Hellos(how.n)
				for _, h := range hellos {
					who, err := s.Join(h)
					if err != nil {
						t.Fatal(err)
					}
					s.Leave(who)
					if _, err := s.SkipToStep(who, book, q.id, 0); err != nil {
						t.Fatal(err)
					}
				}
				c := questbot.Config{Book: book, Quest: q.id, Keepers: how.n, Hellos: hellos, Answer: how.n, Stay: how.stay, Gone: how.gone, Each: how.stay && how.gone == ""}
				if how.restart {
					path := filepath.Join(t.TempDir(), "world")
					c.Again = func() (questbot.Server, error) {
						if err := s.Snapshot().SaveFile(path); err != nil {
							return nil, err
						}
						if s, err = server.LoadFile(path, 4); err == nil {
							s.PlayBook(book)
						}
						return s, err
					}
				}
				r, err := questbot.Play(s, c)
				if err != nil {
					t.Fatalf("%v\n%s", err, strings.TrimSpace(r.String()))
				}
				if how.n == 1 && how.stay {
					t.Logf("%s: about %.0f s for a new reader", q.id, childTime(book.Quest(q.id), r.Seconds))
				}
				// Steps in any order are one place in the journal until all
				// of them are done.
				places, group := 0, ""
				for _, s := range book.Quest(q.id).Steps {
					if s.AnyOrder == "" || s.AnyOrder != group {
						places++
					}
					group = s.AnyOrder
				}
				if how.restart && r.Left < places {
					t.Errorf("the game was closed %d times in %d places", r.Left, places)
				}
			})
		}
	}
}
