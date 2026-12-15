// Package client is a game's line to a server. The game sends requests and
// takes events, and does not know whether the server is in the same
// program or across a network.
//
// It does not use the graphics library.
package client

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"net"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/TysonLabs/emberkeep/internal/host"
	"github.com/TysonLabs/emberkeep/internal/identity"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/server"
	"github.com/TysonLabs/emberkeep/internal/wire"
)

// Link is a line to a server.
type Link interface {
	// Send asks the server for something. It never waits.
	Send(proto.Request)
	// Events gives what the server has said since the last call. It never
	// waits. The first event of a link is the Welcome.
	Events() []proto.Event
	// Err reports why the link has ended, and nil while it has not.
	Err() error
	// Close ends the link.
	Close()
}

// local is a link to a server in the same program.
type local struct {
	s      *server.Server
	who    int
	closed bool
	ticked time.Time // when the server's time was last moved on
}

// Local joins a server in the same program. Nothing else may use the
// server, except through other Local links on the same goroutine.
func Local(s *server.Server, h proto.Hello) (Link, error) {
	who, err := s.Join(h)
	if err != nil {
		return nil, err
	}
	return &local{s: s, who: who, ticked: time.Now()}, nil
}

func (l *local) Send(r proto.Request) {
	if !l.closed {
		l.s.Handle(l.who, r)
	}
}

// Events moves the server's time on as well: a server in the same program
// has no loop of its own.
func (l *local) Events() []proto.Event {
	if now := time.Now(); !l.closed {
		l.s.Tick(now.Sub(l.ticked).Seconds())
		l.ticked = now
	}
	return l.s.Events(l.who)
}
func (l *local) Err() error { return nil }
func (l *local) Close() {
	if !l.closed {
		l.closed = true
		l.s.Leave(l.who)
	}
}

// Refused is the error of a server that did not let the player in.
type Refused struct {
	Reason wire.Reason
	// Server is the server's protocol number, when the reason is Version
	// and the server said it. 0 means it is not known.
	Server int
}

// What a game says when it and the server are different versions. The
// launcher looks for olderGame in what a game said, to look for an update.
const (
	olderGame   = "this game is older than the server"
	olderServer = "the server is older than this game"
)

func (r Refused) Error() string {
	switch {
	case r.Reason == wire.Version && r.Server > proto.Version:
		return olderGame + ": close it and start it from the launcher, which gets the newest version"
	case r.Reason == wire.Version && r.Server > 0 && r.Server < proto.Version:
		return olderServer + ": whoever hosts it must update the server and start it again"
	}
	return "the server said: " + r.Reason.String()
}

// SaysOlderGame says whether a line a game printed says that the game is
// older than the server it tried to join.
func SaysOlderGame(line string) bool { return strings.Contains(line, olderGame) }

// ExitOutside is the exit code of a game that worked, and stopped because
// of something outside it: a server that could not be joined, or was
// lost. A launcher does not take it for a game that cannot start.
const ExitOutside = 3

const (
	dialTime = 10 * time.Second
	// sendQueue is how many requests may wait to be sent. A game that is
	// further behind than this has lost its server.
	sendQueue = 512
)

// remote is a link to a server across a network.
type remote struct {
	conn net.Conn
	out  chan []byte
	done chan struct{} // closed when the link has ended

	mu     sync.Mutex
	events []proto.Event
	err    error
}

// Address gives the address to connect to for what a player typed: a host,
// or a host and a port. With no port it is the default one.
func Address(typed string) (string, error) {
	if typed == "" {
		return "", errors.New("no server address was given")
	}
	if _, _, err := net.SplitHostPort(typed); err == nil {
		return typed, nil
	}
	// No port: an IPv6 address in brackets, or a bare host.
	hostname := typed
	if len(typed) > 1 && typed[0] == '[' && typed[len(typed)-1] == ']' {
		hostname = typed[1 : len(typed)-1]
	}
	addr := net.JoinHostPort(hostname, strconv.Itoa(host.DefaultPort))
	if _, _, err := net.SplitHostPort(addr); err != nil || hostname == "" {
		return "", fmt.Errorf("%q is not a server address", typed)
	}
	return addr, nil
}

// joined is how the line a game prints starts when a server has let it in.
const joined = "emberkeep: joined "

// JoinedLine gives the line a game prints when the server at an address
// has let it in. The launcher reads it: see SaysJoined.
func JoinedLine(addr string) string { return joined + addr + "; the world is coming" }

// SaysJoined reports whether a line a game printed says that a server let
// it in.
func SaysJoined(line string) bool { return strings.HasPrefix(line, joined) }

// Dial joins a server across a network as the player of an identity. It
// returns when the server has let the player in or refused: a refusal is
// an error of type Refused.
func Dial(ctx context.Context, addr string, id *identity.Identity, name, password string) (Link, error) {
	ctx, cancel := context.WithTimeout(ctx, dialTime)
	defer cancel()
	conn, err := (&net.Dialer{}).DialContext(ctx, "tcp", addr)
	if err != nil {
		return nil, fmt.Errorf("could not reach the server at %s: %w", addr, err)
	}
	deadline, _ := ctx.Deadline()
	conn.SetDeadline(deadline)
	fail := func(err error) (Link, error) {
		conn.Close()
		return nil, err
	}
	m, err := wire.Read(conn, wire.MaxJoin)
	if err != nil {
		return fail(fmt.Errorf("%s did not answer as an Emberkeep server: %w", addr, err))
	}
	if r, ok := m.(wire.Refused); ok {
		return fail(Refused{Reason: r.Reason})
	}
	c, ok := m.(wire.Challenge)
	if !ok {
		return fail(fmt.Errorf("%s did not answer as an Emberkeep server", addr))
	}
	if c.Version != proto.Version {
		return fail(Refused{Reason: wire.Version, Server: c.Version})
	}
	j := wire.Join{Version: proto.Version, Name: name, Key: id.Key(), Sig: id.Sign(c.Nonce)}
	if c.Password {
		exchange, err := identity.NewExchange()
		if err != nil {
			return fail(err)
		}
		secret, err := exchange.Shared(c.Exchange)
		if err != nil {
			return fail(fmt.Errorf("%s gave an invalid password challenge: %w", addr, err))
		}
		j.Exchange = exchange.Public()
		j.Proof = identity.Proof(password, c.Nonce, secret)
	}
	if err := wire.Write(conn, j); err != nil {
		return fail(err)
	}
	m, err = wire.Read(conn, wire.MaxEvent)
	if err != nil {
		return fail(fmt.Errorf("the server at %s hung up: %w", addr, err))
	}
	if r, ok := m.(wire.Refused); ok {
		return fail(Refused{Reason: r.Reason})
	}
	w, ok := m.(proto.Welcome)
	if !ok {
		return fail(fmt.Errorf("%s did not answer as an Emberkeep server", addr))
	}
	conn.SetDeadline(time.Time{})
	r := &remote{conn: conn, out: make(chan []byte, sendQueue), done: make(chan struct{}), events: []proto.Event{w}}
	go r.read()
	go r.write()
	return r, nil
}

func (r *remote) fail(err error) {
	r.mu.Lock()
	first := r.err == nil
	if first {
		r.err = err
	}
	r.mu.Unlock()
	if first {
		close(r.done)
		r.conn.Close()
	}
}

func (r *remote) read() {
	for {
		m, err := wire.Read(r.conn, wire.MaxEvent)
		if err != nil {
			r.fail(fmt.Errorf("the server is gone: %w", err))
			return
		}
		e, ok := m.(proto.Event)
		if !ok {
			r.fail(errors.New("the server sent something that is not an event"))
			return
		}
		r.mu.Lock()
		r.events = append(r.events, e)
		r.mu.Unlock()
	}
}

func (r *remote) write() {
	for {
		select {
		case <-r.done:
			return
		case f := <-r.out:
			r.conn.SetWriteDeadline(time.Now().Add(dialTime))
			if _, err := r.conn.Write(f); err != nil {
				r.fail(fmt.Errorf("the server is gone: %w", err))
				return
			}
		}
	}
}

func (r *remote) Send(q proto.Request) {
	if r.Err() != nil {
		return
	}
	f, err := wire.Append(make([]byte, 4, 80), q)
	if err != nil {
		return
	}
	binary.LittleEndian.PutUint32(f, uint32(len(f)-4))
	select {
	case r.out <- f:
	default:
		r.fail(errors.New("the server is not answering"))
	}
}

func (r *remote) Events() []proto.Event {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := r.events
	r.events = nil
	return out
}

func (r *remote) Err() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.err
}

func (r *remote) Close() { r.fail(errors.New("the link was closed")) }
