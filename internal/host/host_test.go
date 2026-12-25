package host_test

import (
	"context"
	"errors"
	"fmt"
	"net"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/TysonLabs/emberkeep/internal/client"
	"github.com/TysonLabs/emberkeep/internal/host"
	"github.com/TysonLabs/emberkeep/internal/identity"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/server"
	"github.com/TysonLabs/emberkeep/internal/wire"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// hosted is a server on a port of this computer, for a test.
type hosted struct {
	t    *testing.T
	s    *server.Server
	addr string
	path string
	stop func() error // ends the server and waits for it

	mu   sync.Mutex
	logs []string
}

func (h *hosted) said(part string) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	for _, l := range h.logs {
		if strings.Contains(l, part) {
			return true
		}
	}
	return false
}

func start(t *testing.T, s *server.Server, o host.Options) *hosted {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	h := &hosted{t: t, s: s, addr: ln.Addr().String(), path: o.SavePath}
	o.Log = func(f string, a ...any) {
		h.mu.Lock()
		h.logs = append(h.logs, fmt.Sprintf(f, a...))
		h.mu.Unlock()
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- host.Serve(ctx, ln, s, o) }()
	var once sync.Once
	var result error
	h.stop = func() error {
		once.Do(func() {
			cancel()
			select {
			case result = <-done:
			case <-time.After(20 * time.Second):
				result = errors.New("the server did not stop")
			}
		})
		return result
	}
	t.Cleanup(func() { h.stop() })
	return h
}

// player is a game for a test: a link, and a copy of the world made only
// from what the server says.
type player struct {
	t       *testing.T
	link    client.Link
	welcome proto.Welcome
	world   *world.World
	others  map[int]proto.Player
	chunks  int // how many chunks have come
	cells   int // how many single blocks have come
}

func (h *hosted) join(id *identity.Identity, name, password string) (*player, error) {
	link, err := client.Dial(context.Background(), h.addr, id, name, password)
	if err != nil {
		return nil, err
	}
	p := &player{t: h.t, link: link, world: new(world.World), others: map[int]proto.Player{}}
	h.t.Cleanup(link.Close)
	// A player has joined when the whole world has come: until then the
	// copy is not the server's, however soon it is looked at.
	p.until("the welcome and the world", func() bool { return p.welcome.You != 0 && p.chunks >= p.welcome.Chunks })
	return p, nil
}

func (p *player) hear() {
	p.t.Helper()
	for _, e := range p.link.Events() {
		switch e := e.(type) {
		case proto.Welcome:
			p.welcome = e
		case proto.Chunk:
			p.chunks++
			if err := p.world.LoadChunk(e.At[0], e.At[1], e.At[2], e.Data); err != nil {
				p.t.Fatalf("a chunk from the server does not load: %v", err)
			}
		case proto.Cell:
			p.cells++
			if err := p.world.LoadCell(e.At[0], e.At[1], e.At[2], e.Data); err != nil {
				p.t.Fatalf("a block from the server does not load: %v", err)
			}
		case proto.Player:
			p.others[e.Who] = e
		case proto.Gone:
			delete(p.others, e.Who)
		}
	}
}

// until hears the server until something is true.
func (p *player) until(what string, ok func() bool) {
	p.t.Helper()
	for end := time.Now().Add(20 * time.Second); ; {
		p.hear()
		if ok() {
			return
		}
		if err := p.link.Err(); err != nil {
			p.t.Fatalf("waiting for %s: %v", what, err)
		}
		if time.Now().After(end) {
			p.t.Fatalf("waited 20 s for %s", what)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func newID(t *testing.T) *identity.Identity {
	t.Helper()
	id, err := identity.New()
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func newServer(t *testing.T, capacity int) *server.Server {
	t.Helper()
	s, err := server.New(server.Config{Seed: 7, Capacity: capacity})
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// own gives a cell in the air just above the ground of a player's land.
func own(s *server.Server, who int) [3]int {
	l := s.Land()
	x, z := l.Grid().Centre(l.Layout.Place(who))
	bx, bz := int(x)+40, int(z)+40
	return [3]int{bx, l.Ground(bx, bz), bz}
}

func TestTwoPlayersOnOneServer(t *testing.T) {
	s := newServer(t, 2)
	hers, his := own(s, 1), own(s, 2) // read before the server is hosted
	path := filepath.Join(t.TempDir(), "world.emberkeep")
	h := start(t, s, host.Options{SavePath: path, SaveEvery: time.Hour})
	annID, bobID := newID(t), newID(t)

	ann, err := h.join(annID, "Ann", "")
	if err != nil {
		t.Fatal(err)
	}
	bob, err := h.join(bobID, "Bob", "")
	if err != nil {
		t.Fatal(err)
	}
	if ann.welcome.You != 1 || bob.welcome.You != 2 || ann.welcome.Players != 2 {
		t.Fatalf("welcomes: %+v and %+v", ann.welcome, bob.welcome)
	}
	ann.until("Bob", func() bool { return ann.others[2].Name == "Bob" })
	bob.until("Ann", func() bool { return bob.others[1].Name == "Ann" })

	// Each builds on their own land, and sees what the other built.
	ann.link.Send(proto.Place{Cell: hers, Size: 2, Block: world.Brick})
	bob.link.Send(proto.Place{Cell: his, Size: 1, Block: world.Planks})
	ann.link.Send(proto.Place{Cell: his, Size: 1, Block: world.Brick}) // not her land: nothing
	built := func(p *player) func() bool {
		return func() bool {
			return p.world.At(hers[0], hers[1], hers[2]) == world.Brick && p.world.At(his[0], his[1], his[2]) == world.Planks
		}
	}
	ann.until("both buildings", built(ann))
	bob.until("both buildings", built(bob))

	// Ann walks; Bob sees where she is.
	at := [3]float64{ann.welcome.At[0] + 5, ann.welcome.At[1], ann.welcome.At[2]}
	ann.link.Send(proto.Moved{Pos: at, Yaw: 2})
	bob.until("Ann to walk", func() bool { return bob.others[1].Pos == at && bob.others[1].Yaw == 2 })

	// Ann leaves; Bob is told. She comes back under another name and is
	// the same player, in the same place.
	ann.link.Close()
	bob.until("Ann to go", func() bool { _, there := bob.others[1]; return !there })
	back, err := h.join(annID, "Annabel", "")
	if err != nil {
		t.Fatal(err)
	}
	if back.welcome.You != 1 || back.welcome.At != at {
		t.Errorf("she came back as player %d at %v", back.welcome.You, back.welcome.At)
	}
	bob.until("Annabel", func() bool { return bob.others[1].Name == "Annabel" })
	back.until("her copy of the world", built(back))

	// A third player has no place; a second game with Bob's key is refused.
	var refused client.Refused
	if _, err := h.join(newID(t), "Cy", ""); !errors.As(err, &refused) || refused.Reason != wire.Full {
		t.Errorf("a third player: %v", err)
	}
	if _, err := h.join(bobID, "Bob", ""); !errors.As(err, &refused) || refused.Reason != wire.Here {
		t.Errorf("Bob twice: %v", err)
	}
	if _, err := h.join(newID(t), "bob", ""); !errors.As(err, &refused) || (refused.Reason != wire.Taken && refused.Reason != wire.Full) {
		t.Errorf("another player as bob: %v", err)
	}

	// Stopped, the server has saved the world; and every copy is the
	// server's world.
	back.hear()
	bob.hear()
	if err := h.stop(); err != nil {
		t.Fatal(err)
	}
	if !bob.world.Same(s.World()) || !back.world.Same(s.World()) {
		t.Error("a player's copy of the world is not the server's")
	}
	bob.until("the link to end", func() bool { return bob.link.Err() != nil })
	loaded, err := server.LoadFile(path, 0)
	if err != nil {
		t.Fatal(err)
	}
	if !loaded.World().Same(s.World()) || !h.said("saved the world") {
		t.Error("the saved world is not the server's world")
	}
	// On the loaded world she is still player 1, where she stood.
	link, err := client.Local(loaded, proto.Hello{Version: proto.Version, Name: "Ann again", Key: annID.Key()})
	if err != nil {
		t.Fatal(err)
	}
	if w := link.Events()[0].(proto.Welcome); w.You != 1 || w.At != at {
		t.Errorf("after a load she is player %d at %v", w.You, w.At)
	}
}

func TestAPassword(t *testing.T) {
	h := start(t, newServer(t, 1), host.Options{Password: "hearth"})
	var refused client.Refused
	for _, wrong := range []string{"", "Hearth", "hearth "} {
		if _, err := h.join(newID(t), "Ann", wrong); !errors.As(err, &refused) || refused.Reason != wire.Password {
			t.Errorf("password %q: %v", wrong, err)
		}
	}
	if _, err := h.join(newID(t), "Ann", "hearth"); err != nil {
		t.Errorf("the right password: %v", err)
	}
}

// raw opens a connection and reads the challenge, to say things a game
// never would.
func raw(t *testing.T, addr string) (net.Conn, wire.Challenge) {
	t.Helper()
	conn, err := net.Dial("tcp", addr)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	conn.SetDeadline(time.Now().Add(15 * time.Second))
	m, err := wire.Read(conn, wire.MaxJoin)
	c, ok := m.(wire.Challenge)
	if err != nil || !ok {
		t.Fatalf("the server opened with %#v, %v", m, err)
	}
	return conn, c
}

// closed reports what a server said last before it hung up.
func closed(t *testing.T, conn net.Conn) any {
	t.Helper()
	var last any
	for {
		// The whole world may come first: each frame has its own time.
		conn.SetDeadline(time.Now().Add(15 * time.Second))
		m, err := wire.Read(conn, wire.MaxEvent)
		if err != nil {
			if ne, ok := err.(net.Error); ok && ne.Timeout() {
				t.Fatal("the server did not hang up")
			}
			return last
		}
		last = m
	}
}

// A game of protocol 35 and a server of 36 say so in plain words, whichever of
// the two is older, before anything else is sent.
func TestAGameOfProtocolThirtyFiveIsRefused(t *testing.T) {
	s := newServer(t, 2)
	h := start(t, s, host.Options{})
	id := newID(t)
	conn, c := raw(t, h.addr)
	if c.Version != 36 {
		t.Errorf("the server says protocol %d", c.Version)
	}
	wire.Write(conn, wire.Join{Version: 35, Name: "Ann", Key: id.Key(), Sig: id.Sign(c.Nonce)})
	got := closed(t, conn)
	if got != (wire.Refused{Reason: wire.Version}) || !strings.Contains(wire.Version.String(), "different versions: update both") {
		t.Errorf("a game of protocol 35 was told %#v", got)
	}

	// A server of protocol 35.
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	go func() {
		if conn, err := l.Accept(); err == nil {
			wire.Write(conn, wire.Challenge{Version: 35})
			conn.Close()
		}
	}()
	if _, err := client.Dial(context.Background(), l.Addr().String(), id, "Ann", ""); err == nil || !strings.Contains(err.Error(), "the server is older than this game") {
		t.Errorf("a server of protocol 35: %v", err)
	}
}

func TestWhatAGameWouldNeverSay(t *testing.T) {
	s := newServer(t, 2)
	cell := own(s, 1)
	h := start(t, s, host.Options{})
	id := newID(t)
	join := func(c wire.Challenge) wire.Join {
		return wire.Join{Version: proto.Version, Name: "Mallory", Key: id.Key(), Sig: id.Sign(c.Nonce)}
	}
	other := newID(t)

	for name, say := range map[string]func(conn net.Conn, c wire.Challenge) wire.Reason{
		"another version": func(conn net.Conn, c wire.Challenge) wire.Reason {
			j := join(c)
			j.Version++
			wire.Write(conn, j)
			return wire.Version
		},
		"a signature for another number": func(conn net.Conn, c wire.Challenge) wire.Reason {
			j := join(c)
			j.Sig = id.Sign([32]byte{1})
			wire.Write(conn, j)
			return wire.Identity
		},
		"another player's key": func(conn net.Conn, c wire.Challenge) wire.Reason {
			j := join(c)
			j.Key = other.Key()
			wire.Write(conn, j)
			return wire.Identity
		},
		"a name that is not one": func(conn net.Conn, c wire.Challenge) wire.Reason {
			j := join(c)
			j.Name = "a/b"
			wire.Write(conn, j)
			return wire.Name
		},
	} {
		conn, c := raw(t, h.addr)
		want := say(conn, c)
		if got, ok := closed(t, conn).(wire.Refused); !ok || got.Reason != want {
			t.Errorf("%s: the server said %#v", name, got)
		}
	}
	// Things that are not a join at all: the server hangs up and says nothing.
	for name, bytes := range map[string][]byte{
		"a request before joining": {2, 0, 0, 0, 19, 2},
		"rubbish":                  []byte("GET / HTTP/1.1\r\n\r\n"),
		"a frame of 4 GB":          {0xff, 0xff, 0xff, 0xff, 1, 2, 3},
		"a frame over the limit":   append([]byte{0, 16, 0, 0}, make([]byte, 4096)...),
	} {
		conn, _ := raw(t, h.addr)
		conn.Write(bytes)
		if got := closed(t, conn); got != nil {
			t.Errorf("%s: the server said %#v", name, got)
		}
	}

	// A player who has joined and then sends what is not a request is
	// dropped, and the others are told.
	ann, err := h.join(newID(t), "Ann", "")
	if err != nil {
		t.Fatal(err)
	}
	for name, bytes := range map[string][]byte{
		"an event":             {2, 0, 0, 0, 19, 2},
		"a request too long":   append([]byte{200, 0, 0, 0}, make([]byte, 200)...),
		"a message of rubbish": {3, 0, 0, 0, 99, 1, 2},
	} {
		conn, c := raw(t, h.addr)
		wire.Write(conn, join(c))
		if m, err := wire.Read(conn, wire.MaxEvent); err != nil {
			t.Fatalf("%s: Mallory could not join: %v", name, err)
		} else if _, ok := m.(proto.Welcome); !ok {
			t.Fatalf("%s: Mallory was answered with %#v", name, m)
		}
		ann.until("Mallory", func() bool { return ann.others[2].Name == "Mallory" })
		// A good request first: it is on her own land, so it is not done.
		wire.Write(conn, proto.Place{Cell: cell, Size: 1, Block: world.Brick})
		conn.Write(bytes)
		// What shows that the server dropped her is that Ann is told. Her
		// own connection may not see the hang-up: the server closes with
		// the world half sent and her bytes unread, which resets the
		// connection, and a reset is not always taken by a side that has
		// stopped reading.
		ann.until("Mallory to be dropped after "+name, func() bool { _, there := ann.others[2]; return !there })
		conn.Close()
	}
	if ann.world.At(cell[0], cell[1], cell[2]) == world.Brick {
		t.Error("Mallory built on Ann's land")
	}
	// The server is still well: Ann builds.
	ann.link.Send(proto.Place{Cell: cell, Size: 1, Block: world.Brick})
	ann.until("her own block", func() bool { return ann.world.At(cell[0], cell[1], cell[2]) == world.Brick })
}

func TestTooManyConnections(t *testing.T) {
	h := start(t, newServer(t, 1), host.Options{})
	// A server for one lets five connections be open; the sixth is told
	// the server is busy.
	for i := 0; i < 5; i++ {
		raw(t, h.addr)
	}
	conn, err := net.Dial("tcp", h.addr)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	conn.SetDeadline(time.Now().Add(15 * time.Second))
	if m, err := wire.Read(conn, wire.MaxJoin); err != nil || m != (wire.Refused{Reason: wire.Busy}) {
		t.Errorf("the sixth connection was answered with %#v, %v", m, err)
	}
	var refused client.Refused
	if _, err := h.join(newID(t), "Ann", ""); !errors.As(err, &refused) || refused.Reason != wire.Busy {
		t.Errorf("a game at a busy server: %v", err)
	}
}

func TestAddresses(t *testing.T) {
	for typed, want := range map[string]string{
		"192.168.1.20":      "192.168.1.20:27400",
		"192.168.1.20:5000": "192.168.1.20:5000",
		"macmini.local":     "macmini.local:27400",
		"[::1]":             "[::1]:27400",
		"[fe80::1]:9":       "[fe80::1]:9",
	} {
		if got, err := client.Address(typed); err != nil || got != want {
			t.Errorf("%q: %q, %v", typed, got, err)
		}
	}
	for _, bad := range []string{"", "[]"} {
		if got, err := client.Address(bad); err == nil {
			t.Errorf("%q was taken as %q", bad, got)
		}
	}
	if _, err := client.Dial(context.Background(), "127.0.0.1:1", newID(t), "Ann", ""); err == nil {
		t.Error("a server that is not there was joined")
	}
}

func TestWhatTheLogSays(t *testing.T) {
	h := start(t, newServer(t, 1), host.Options{Password: "hearth"})
	waitFor := func(part string) {
		t.Helper()
		for began := time.Now(); !h.said(part); time.Sleep(5 * time.Millisecond) {
			if time.Since(began) > 10*time.Second {
				h.mu.Lock()
				defer h.mu.Unlock()
				t.Fatalf("the log does not say %q:\n%s", part, strings.Join(h.logs, "\n"))
			}
		}
	}
	// Why a player was turned away, and from where.
	if _, err := h.join(newID(t), "Ann", "wrong"); err == nil {
		t.Fatal("a wrong password was let in")
	}
	waitFor(`turned away 127.0.0.1:`)
	waitFor(`who gave the name "Ann": the password is wrong`)
	// A name is what a stranger typed: it cannot make a line of its own.
	// The server does not read a join with such a name at all.
	if _, err := h.join(newID(t), "x\n2026/12/15 10:00:00 Ann joined as player 1", "wrong"); err == nil {
		t.Fatal("a name of two lines was let in")
	}
	waitFor("ended before it joined: it sent a message that cannot be read")
	// A player who is let in: where from, how much was sent, how it ended.
	p, err := h.join(newID(t), "Ann", "hearth")
	if err != nil {
		t.Fatal(err)
	}
	waitFor("Ann joined as player 1 from 127.0.0.1:")
	waitFor("sending the world to Ann: ")
	p.link.Close()
	waitFor("the connection of Ann ended: ")
	waitFor("Ann left (0 here)")
	// The full server, to a second player.
	if _, err := h.join(newID(t), "Bo", "hearth"); err == nil {
		t.Fatal("a second player was let in to a server of one")
	}
	waitFor(`who gave the name "Bo": every place on this server is taken`)
	h.mu.Lock()
	defer h.mu.Unlock()
	for _, l := range h.logs {
		if strings.Contains(l, "hearth") || strings.Contains(l, "wrong") && !strings.Contains(l, "is wrong") {
			t.Errorf("a password is in the log: %q", l)
		}
		if strings.ContainsAny(l, "\r\n") {
			t.Errorf("a line of the log is more than one line: %q", l)
		}
	}
}
