package server

import (
	"errors"
	"math"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/world"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
)

// client is what a client keeps: its own copy of the world, made only from
// what the server tells it.
type client struct {
	t       *testing.T
	s       *Server
	who     int
	world   *world.World
	welcome proto.Welcome
	land    int
	others  map[int]proto.Player
	chunks  int // Chunk events since the last call of hear
}

func join(t *testing.T, s *Server, name string) *client {
	t.Helper()
	who, err := s.Join(name, proto.Version)
	if err != nil {
		t.Fatalf("%s could not join: %v", name, err)
	}
	c := &client{t: t, s: s, who: who, world: new(world.World), others: map[int]proto.Player{}}
	events := s.Events(who)
	w, ok := events[0].(proto.Welcome)
	if !ok || w.You != who {
		t.Fatalf("the first event for %s is %#v", name, events[0])
	}
	c.welcome, c.land = w, w.Players
	c.take(events[1:])
	return c
}

func (c *client) take(events []proto.Event) {
	c.t.Helper()
	c.chunks = 0
	for _, e := range events {
		switch e := e.(type) {
		case proto.Chunk:
			c.chunks++
			if err := c.world.LoadChunk(e.At[0], e.At[1], e.At[2], e.Data); err != nil {
				c.t.Fatalf("a chunk from the server does not load: %v", err)
			}
		case proto.Land:
			c.land = e.Players
		case proto.Player:
			c.others[e.Who] = e
		case proto.Gone:
			delete(c.others, e.Who)
		case proto.Welcome:
			c.t.Fatal("a second welcome")
		}
	}
}

// hear takes what the server has said, and checks the copy of the world
// against the server's.
func (c *client) hear() {
	c.t.Helper()
	c.take(c.s.Events(c.who))
	if !c.world.Same(c.s.World()) {
		c.t.Fatalf("player %d's copy of the world is not the server's", c.who)
	}
	if c.land != c.s.Land().Players {
		c.t.Fatalf("player %d thinks %d players have land", c.who, c.land)
	}
}

// own gives a place on a player's own land where they may build: a cell in
// the air just above the ground.
func own(s *Server, who int) [3]int {
	l := s.Land()
	x, z := l.Grid().Centre(hexgrid.Place(who))
	bx, bz := int(x)+40, int(z)+40
	return [3]int{bx, l.Ground(bx, bz), bz}
}

func newServer(t *testing.T, capacity int) *Server {
	t.Helper()
	s, err := New(Config{Seed: 7, Capacity: capacity})
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestANewServer(t *testing.T) {
	for _, c := range []int{-1, worldgen.MaxPlayers + 1} {
		if _, err := New(Config{Capacity: c}); err == nil {
			t.Errorf("a capacity of %d was allowed", c)
		}
	}
	s, err := New(Config{Seed: 7})
	if err != nil || s.Capacity() != DefaultCapacity || DefaultCapacity != 12 {
		t.Fatalf("a server with no capacity said: %v, %d", err, s.Capacity())
	}
	if s.Land().Players != 0 || s.Land().Seed != 7 || !s.World().Same(worldgen.New(7, 0).Generate()) {
		t.Error("a new server is not the heart alone")
	}
	if s.Events(1) != nil || s.Handle(1, proto.Break{Size: 1}) != 0 {
		t.Error("a player who is not here was served")
	}
	s.Leave(1) // nobody: nothing happens
}

func TestNames(t *testing.T) {
	for in, want := range map[string]string{
		"Tyson": "Tyson", "  Sir   Bob ": "Sir Bob", "a": "a", "x_y-9": "x_y-9", "Zoë": "Zoë",
		"123456789012345678901234": "123456789012345678901234",
	} {
		if got, ok := CleanName(in); !ok || got != want {
			t.Errorf("%q became %q, %v", in, got, ok)
		}
	}
	for _, in := range []string{"", "   ", "1234567890123456789012345", strings.Repeat(" ", proto.MaxName) + "a", "a\nb", "a/b", "<b>", "a\x00", "\xff\xfe", "tab\there!"} {
		if got, ok := CleanName(in); ok {
			t.Errorf("%q was allowed, as %q", in, got)
		}
	}
}

func TestJoining(t *testing.T) {
	s := newServer(t, 2)
	if _, err := s.Join("Ann", proto.Version+1); !errors.Is(err, ErrVersion) {
		t.Errorf("another version: %v", err)
	}
	if _, err := s.Join("a/b", proto.Version); !errors.Is(err, ErrName) {
		t.Errorf("a bad name: %v", err)
	}
	if s.Land().Players != 0 {
		t.Fatal("a refused player was given land")
	}

	ann := join(t, s, " Ann ")
	if ann.who != 1 || ann.welcome.Capacity != 2 || ann.welcome.Seed != 7 || ann.welcome.Players != 1 {
		t.Fatalf("the first player was welcomed with %+v", ann.welcome)
	}
	if ann.chunks != s.World().Chunks() || !ann.world.Same(s.World()) {
		t.Fatalf("she was sent %d chunks of %d, or they are not the world", ann.chunks, s.World().Chunks())
	}
	// She stands on her own land, on the ground.
	l := s.Land()
	at := ann.welcome.At
	if l.Owner(l.Grid().At(at[0], at[2])) != 1 || math.Abs(at[1]-float64(l.Ground(int(at[0]), int(at[2])))) > 3 {
		t.Errorf("she stands at %v", at)
	}
	if _, err := s.Join("ANN", proto.Version); !errors.Is(err, ErrHere) {
		t.Errorf("a second Ann: %v", err)
	}

	// A second player: land comes into being, and the first is told.
	bob := join(t, s, "Bob")
	if bob.who != 2 || bob.welcome.Players != 2 || !bob.world.Same(s.World()) {
		t.Fatalf("the second player was welcomed with %+v", bob.welcome)
	}
	ann.hear()
	if ann.chunks == 0 || ann.chunks >= s.World().Chunks() {
		t.Errorf("when Bob's land came, Ann was sent %d chunks of %d", ann.chunks, s.World().Chunks())
	}
	if ann.others[2].Name != "Bob" || bob.others[1].Name != "Ann" || bob.others[1].Pos != ann.welcome.At {
		t.Errorf("they do not know of each other: %+v, %+v", ann.others, bob.others)
	}

	// The server is full for a new name, and not for one who has land.
	if _, err := s.Join("Cy", proto.Version); !errors.Is(err, ErrFull) {
		t.Errorf("a third player on a server for two: %v", err)
	}
	s.Leave(1)
	bob.hear()
	if _, there := bob.others[1]; there || s.Events(1) != nil {
		t.Error("Bob was not told Ann left, or she is still served")
	}
	if _, err := s.Join("Cy", proto.Version); !errors.Is(err, ErrFull) {
		t.Errorf("Cy took the place of a player who is away: %v", err)
	}
	// What is built while she is away is there when she comes back.
	cell := own(s, 2)
	if s.Handle(2, proto.Place{Cell: cell, Size: 1, Block: world.Brick}) != 1 {
		t.Fatal("Bob could not build on his own land")
	}
	back := join(t, s, "ann")
	if back.who != 1 || s.Land().Players != 2 || back.world.At(cell[0], cell[1], cell[2]) != world.Brick {
		t.Errorf("Ann came back as player %d of %d", back.who, s.Land().Players)
	}
	bob.hear()
	if bob.others[1].Name != "Ann" {
		t.Error("Bob was not told Ann came back")
	}
}

func TestBuilding(t *testing.T) {
	s := newServer(t, 2)
	ann, bob := join(t, s, "Ann"), join(t, s, "Bob")
	ann.hear()
	bob.hear()
	hers, his := own(s, 1), own(s, 2)

	// She builds on her own land; both see it.
	// A group of 8 lines up with its neighbours, so some of it may be in
	// the ground already.
	if n := s.Handle(1, proto.Place{Cell: hers, Size: 2, Block: world.Brick}); n < 1 || n > 8 {
		t.Fatalf("placing a group of 8 changed %d", n)
	}
	ann.hear()
	bob.hear()
	if ann.chunks == 0 || ann.chunks > 8 || bob.chunks != ann.chunks || bob.world.At(hers[0], hers[1], hers[2]) != world.Brick {
		t.Fatalf("after one group, %d and %d chunks were sent", ann.chunks, bob.chunks)
	}
	// Chipping takes pieces off, and the copies keep the pieces too.
	from := [3]float64{float64(hers[0]) + 0.5, float64(hers[1]) + 6, float64(hers[2]) + 0.5}
	if s.Handle(1, proto.Chip{From: from, Dir: [3]float64{0, -1, 0}, Reach: 10, Radius: 0.4}) == 0 {
		t.Fatal("a chip took nothing")
	}
	ann.hear()
	bob.hear()
	parted := false
	for dx := -1; dx <= 2; dx++ {
		for dz := -1; dz <= 2; dz++ {
			for dy := -2; dy <= 3; dy++ {
				parted = parted || bob.world.PartAt(hers[0]+dx, hers[1]+dy, hers[2]+dz) != nil
			}
		}
	}
	if !parted {
		t.Error("Bob's copy has no block with pieces missing")
	}
	if s.Handle(1, proto.Break{Cell: hers, Size: 2}) == 0 {
		t.Fatal("she could not break what she built")
	}
	ann.hear()
	bob.hear()

	// Nobody builds on another's land, or on the heart.
	hx, hz := s.Land().Grid().Centre(hexgrid.Hex{})
	heart := [3]int{int(hx) + 30, s.Land().Ground(int(hx)+30, int(hz)+30), int(hz) + 30}
	for _, r := range []proto.Request{
		proto.Place{Cell: his, Size: 1, Block: world.Brick},
		proto.Break{Cell: [3]int{his[0], his[1] - 1, his[2]}, Size: 1},
		proto.Chip{From: [3]float64{float64(his[0]) + 0.5, float64(his[1]) + 4, float64(his[2]) + 0.5}, Dir: [3]float64{0, -1, 0}, Reach: 10, Radius: 0.4},
		proto.Place{Cell: heart, Size: 1, Block: world.Brick},
	} {
		if n := s.Handle(1, r); n != 0 {
			t.Errorf("%#v on land that is not hers changed %d blocks", r, n)
		}
	}
	// Nor into a player: Bob stands on Ann's land, where she tries to build.
	stand := [3]float64{float64(hers[0]) + 0.5, float64(hers[1]), float64(hers[2]) + 0.5}
	s.Handle(2, proto.Moved{Pos: stand, Yaw: 1})
	if n := s.Handle(1, proto.Place{Cell: hers, Size: 1, Block: world.Brick}); n != 0 {
		t.Errorf("she built %d blocks into Bob", n)
	}
	ann.hear()
	if ann.chunks != 0 || ann.others[2].Pos != stand || ann.others[2].Yaw != 1 {
		t.Errorf("refused requests sent %d chunks; Bob is at %v", ann.chunks, ann.others[2].Pos)
	}
	// Requests that make no sense change nothing.
	nan := math.NaN()
	for _, r := range []proto.Request{
		proto.Place{Cell: hers, Size: 0, Block: world.Brick},
		proto.Place{Cell: hers, Size: 99, Block: world.Brick},
		proto.Place{Cell: hers, Size: 1, Block: world.Water},
		proto.Place{Cell: hers, Size: 1, Block: world.BlockID(250)},
		proto.Place{Cell: [3]int{-5, 1 << 40, 9}, Size: 1, Block: world.Brick},
		proto.Break{Cell: hers, Size: -1},
		proto.Chip{From: [3]float64{nan, 0, 0}, Dir: [3]float64{0, -1, 0}, Reach: 10, Radius: 0.4},
		proto.Chip{From: from, Dir: [3]float64{0, 0, 0}, Reach: 10, Radius: 0.4},
		proto.Chip{From: from, Dir: [3]float64{0, -1, 0}, Reach: 1e9, Radius: 0.4},
		proto.Chip{From: from, Dir: [3]float64{0, -1, 0}, Reach: 10, Radius: math.Inf(1)},
		proto.Moved{Pos: [3]float64{nan, 0, 0}},
		proto.Moved{Pos: stand, Yaw: math.Inf(-1)},
		nil,
	} {
		if n := s.Handle(1, r); n != 0 {
			t.Errorf("%#v changed %d blocks", r, n)
		}
	}
	ann.hear()
	bob.hear()
	if ann.chunks != 0 || bob.chunks != 0 || bob.others[1].Pos != ann.welcome.At {
		t.Error("requests that make no sense were passed on")
	}
}
