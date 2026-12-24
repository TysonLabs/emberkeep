package questbot_test

import (
	"path/filepath"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
	"github.com/TysonLabs/emberkeep/internal/questbot"
	"github.com/TysonLabs/emberkeep/internal/server"
)

// oddJobs are the six quests of #471.
var oddJobs = []string{"house_went_boo", "soup_of_the_century", "one_boot", "last_brick", "moved_the_moon", "statue_blinked"}

// closing is a server that is saved and closed as its last keeper leaves,
// and opened again for the next who joins.
type closing struct {
	*server.Server
	t    *testing.T
	path string
	in   int
	shut int
}

func (c *closing) Join(h proto.Hello) (int, error) {
	who, err := c.Server.Join(h)
	if err == nil {
		c.in++
	}
	return who, err
}

func (c *closing) Leave(who int) {
	c.Server.Leave(who)
	if c.in--; c.in > 0 {
		return
	}
	if err := c.Snapshot().SaveFile(c.path); err != nil {
		c.t.Fatal(err)
	}
	s, err := server.LoadFile(c.path, 4)
	if err != nil {
		c.t.Fatal(err)
	}
	c.Server = s
	c.shut++
}

// ready makes a server where each keeper may take the quest.
func ready(t *testing.T, book *quest.Book, id string, hellos []proto.Hello) *server.Server {
	t.Helper()
	s, err := server.New(server.Config{Generate: questbot.MadeLand, Seed: 3, Capacity: 4})
	if err != nil {
		t.Fatal(err)
	}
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
	return s
}

// The game may be closed in the middle of every step of an Odd Job: it goes
// on where it was, to its end, and its weapon can be held at once.
func TestTheOddJobsOverAClosedGame(t *testing.T) {
	t.Parallel()
	book := quest.Built()
	for _, id := range oddJobs {
		t.Run(id, func(t *testing.T) {
			t.Parallel()
			hellos := questbot.Hellos(1)
			c := &closing{Server: ready(t, book, id, hellos), t: t, path: filepath.Join(t.TempDir(), "world")}
			if _, err := questbot.Play(c, questbot.Config{Book: book, Quest: id, Keepers: 1, Hellos: hellos}); err != nil {
				t.Fatal(err)
			}
			if n := len(book.Quest(id).Steps); c.shut < n {
				t.Errorf("the game was closed %d times in %d steps", c.shut, n)
			}
			holdsTheWeapon(t, c.Server, book.Quest(id), hellos[0])
		})
	}
}

// holdsTheWeapon has a keeper take the quest's weapon in hand.
func holdsTheWeapon(t *testing.T, s *server.Server, q *quest.Quest, h proto.Hello) {
	t.Helper()
	f, ok := progress.TypeByID(q.Rewards.Weapon)
	if !ok {
		t.Fatalf("%s gives no weapon", q.ID)
	}
	who, err := s.Join(h)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Leave(who)
	s.Tick(0.1)
	s.Events(who)
	s.Handle(who, proto.SetWeapon{Family: f})
	s.Tick(0.1)
	held := false
	for _, e := range s.Events(who) {
		if p, ok := e.(proto.Progress); ok {
			held = p.Character.Hand == f
		}
	}
	if !held {
		t.Errorf("%s: the %s cannot be held", q.ID, f.ID())
	}
}

// Two friends do an Odd Job, and one who came with them and left for good
// holds up nobody.
func TestTheOddJobsWithOneWhoGoesHome(t *testing.T) {
	t.Parallel()
	book := quest.Built()
	for _, id := range oddJobs {
		t.Run(id, func(t *testing.T) {
			t.Parallel()
			hellos := questbot.Hellos(3)
			s := ready(t, book, id, hellos)
			c := &leaver{Server: s, after: 20}
			if _, err := questbot.Play(c, questbot.Config{Book: book, Quest: id, Keepers: 2, Hellos: hellos[:2]}); err != nil {
				t.Fatal(err)
			}
			if !c.gone {
				t.Error("nobody went home")
			}
		})
	}
}

// leaver is a server where a third keeper comes along with the first two
// and, after so many seconds, goes home for good.
type leaver struct {
	*server.Server
	after, age float64
	who        int
	gone       bool
}

func (l *leaver) Handle(who int, r proto.Request) int {
	out := l.Server.Handle(who, r)
	if a, ok := r.(proto.QuestAct); ok && a.Act == proto.QuestJoin && l.who == 0 {
		h := questbot.Hellos(3)[2]
		third, err := l.Server.Join(h)
		if err != nil {
			panic(err)
		}
		l.who = third
		l.Server.Handle(a.Who, proto.PartyAct{Act: proto.PartyInvite, Who: third})
		l.Server.Handle(third, proto.PartyAct{Act: proto.PartyJoin, Who: a.Who})
		l.Server.Handle(third, proto.QuestAct{Act: proto.QuestJoin, Quest: a.Quest, Who: a.Who})
	}
	return out
}

func (l *leaver) Tick(dt float64) {
	l.Server.Tick(dt)
	if l.who == 0 || l.gone {
		return
	}
	l.Server.Events(l.who)
	if l.age += dt; l.age >= l.after {
		l.Server.Leave(l.who)
		l.gone = true
	}
}
