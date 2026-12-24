package questbot_test

import (
	"path/filepath"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/quest"
	"github.com/TysonLabs/emberkeep/internal/questbot"
	"github.com/TysonLabs/emberkeep/internal/server"
)

// The trail of the wool and the way over the roofs (#473) are finished by two
// who stay and each take the quest themselves, by four of whom one leaves for
// good in the middle, and by one, two and four over a game that is closed and
// opened again in every step. TestRobotsFinishEveryQuest plays them alone and
// as four.
func TestTheTrailWithFriendsAndOverAClosedGame(t *testing.T) {
	t.Parallel()
	book := quest.Built()
	for _, q := range []struct{ id, gone string }{{"who_took_blankets", "wind_up"}, {"careful_scratches", "roofs"}} {
		if book.Quest(q.id) == nil || book.Quest(q.id).Step(q.gone) < 0 {
			t.Fatalf("%s is not offered, or has no step %s", q.id, q.gone)
		}
		for _, how := range []struct {
			name          string
			n             int
			gone          string
			stay, restart bool
		}{
			{"two friends", 2, "", true, false}, {"four and one leaves", 4, q.gone, true, false},
			{"closed alone", 1, "", false, true}, {"closed with two", 2, "", false, true}, {"closed with four", 4, "", false, true},
		} {
			t.Run(q.id+" "+how.name, func(t *testing.T) {
				t.Parallel()
				if testing.Short() {
					t.Skip("-short")
				}
				hellos := questbot.Hellos(how.n)
				s := ready(t, book, q.id, hellos)
				c := questbot.Config{Book: book, Quest: q.id, Keepers: how.n, Hellos: hellos, Stay: how.stay, Gone: how.gone, Each: how.stay && how.gone == ""}
				if how.restart {
					path := filepath.Join(t.TempDir(), "world")
					c.Again = func() (questbot.Server, error) {
						if err := s.Snapshot().SaveFile(path); err != nil {
							return nil, err
						}
						var err error
						s, err = server.LoadFile(path, 4)
						return s, err
					}
				}
				r, err := questbot.Play(s, c)
				if err != nil {
					t.Errorf("%v\n%s", err, r)
				}
				// Of steps in any order, one may be done on the way to another.
				least := 0
				for _, st := range book.Quest(q.id).Steps {
					if st.AnyOrder == "" {
						least++
					}
				}
				if how.restart && r.Left < least {
					t.Errorf("the game was closed %d times in %d steps", r.Left, least)
				}
			})
		}
	}
}
