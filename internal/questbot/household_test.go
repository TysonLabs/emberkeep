package questbot_test

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/quest"
	"github.com/TysonLabs/emberkeep/internal/questbot"
	"github.com/TysonLabs/emberkeep/internal/server"
)

// The five quests of the household (#470) are finished by two friends who
// stay and each take it themselves, by four of whom one leaves for good in the middle, and by one and by
// two over a game that is closed and opened again in every step.
func TestTheHouseholdWithFriendsAndOverAClosedGame(t *testing.T) {
	t.Parallel()
	book := quest.Built()
	for _, q := range []struct{ id, gone string }{
		{"slightly_overdue", "shelves"}, {"until_a_spoon", "more_spoons"}, {"nobody_said_stop", "drum"},
		{"hide_and_seek", "splat"}, {"forgotten_song", "spire"},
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
			{"two friends", 2, "", true, false}, {"four and one leaves", 4, q.gone, true, false},
			{"closed alone", 1, "", false, true}, {"closed with two", 2, "", false, true},
		} {
			t.Run(q.id+" "+how.name, func(t *testing.T) {
				t.Parallel()
				if testing.Short() {
					t.Skip("-short")
				}
				s, err := server.New(server.Config{Generate: questbot.MadeLand, Seed: 3, Capacity: 4})
				if err != nil {
					t.Fatal(err)
				}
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
				c := questbot.Config{Book: book, Quest: q.id, Keepers: how.n, Hellos: hellos, Stay: how.stay, Gone: how.gone, Each: how.stay && how.gone == ""}
				if how.restart {
					path := filepath.Join(t.TempDir(), "world")
					c.Again = func() (questbot.Server, error) {
						if err := s.Snapshot().SaveFile(path); err != nil {
							return nil, err
						}
						s, err = server.LoadFile(path, 4)
						return s, err
					}
				}
				r, err := questbot.Play(s, c)
				if err != nil {
					t.Errorf("%v\n%s", err, strings.TrimSpace(r.String()))
				}
				// Of steps in any order, one may be done on the way to another.
				if how.restart && r.Left < len(book.Quest(q.id).Steps)-1 {
					t.Errorf("the game was closed %d times in %d steps", r.Left, len(book.Quest(q.id).Steps))
				}
			})
		}
	}
}
