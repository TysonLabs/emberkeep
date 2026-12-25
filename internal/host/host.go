// Package host puts a server on a network. It listens, lets players join
// over connections, carries their requests to the server and the server's
// events back, and saves the world as it goes.
//
// One goroutine, the loop, owns the server: a Server is not safe for use
// from more than one. Each connection has a goroutine that reads and one
// that writes; they talk to the loop through channels.
//
// It does not use the graphics library.
package host

import (
	"context"
	"crypto/rand"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"sync"
	"time"

	"github.com/TysonLabs/emberkeep/internal/identity"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/server"
	"github.com/TysonLabs/emberkeep/internal/wire"
)

// PasswordEnv is the environment variable a server's password may be given
// in, to the server program and to a game, so that it is not in a command
// line.
const PasswordEnv = "EMBERKEEP_PASSWORD"

// What the server program says when players can join. A program that
// starts the server reads these lines, so they do not change.
const (
	SaysListening = "listening on "
	SaysJoinAt    = "players on this network join at "
)

// DefaultPort is the port a server listens on unless its host says.
const DefaultPort = 27400

const (
	joinTime  = 10 * time.Second // a connection has this long to join
	writeTime = 30 * time.Second // a player who takes nothing for this long is dropped
	// maxWaiting is the most bytes that may wait to be sent to one player.
	// The whole world waits when a player joins.
	maxWaiting = 512 << 20
	// spare is how many connections may be joining beyond the server's
	// capacity before more are turned away.
	spare = 4
	// reportEvery is how often the log says how the server is doing.
	reportEvery = time.Minute
)

// Options are how a server is hosted.
type Options struct {
	// Password is asked of every player who joins. Empty means none.
	Password string
	// SavePath is the file the world is saved to. Empty means never.
	SavePath string
	// SaveEvery is how often the world is saved if it has changed. Zero
	// means every minute.
	SaveEvery time.Duration
	// Log is told what happens: who joins, who leaves, each save. Nil
	// means nothing is told.
	Log func(format string, args ...any)
}

// peer is one connection.
type peer struct {
	conn net.Conn
	who  int    // the player's number once they have joined
	name string // for the log
	// fresh says that the world has not yet been sent to this player. It
	// is used by the loop only.
	fresh bool

	mu      sync.Mutex
	wake    chan struct{} // told when there is something to send
	waiting [][]byte      // frames not yet sent
	bytes   int
	closed  bool
}

// queue adds frames to send. It reports false if too much is waiting: the
// player is not taking what is sent.
func (p *peer) queue(frames [][]byte, size int) (ok bool, held int) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.closed || p.bytes+size > maxWaiting {
		return false, p.bytes
	}
	p.waiting = append(p.waiting, frames...)
	p.bytes += size
	select {
	case p.wake <- struct{}{}:
	default:
	}
	return true, p.bytes
}

// from gives the address a connection comes from.
func (p *peer) from() string {
	if a := p.conn.RemoteAddr(); a != nil {
		return a.String()
	}
	return "an unknown address"
}

// close ends the connection. It may be called more than once.
func (p *peer) close() {
	p.mu.Lock()
	already := p.closed
	p.closed, p.waiting, p.bytes = true, nil, 0
	p.mu.Unlock()
	if !already {
		p.conn.Close()
		close(p.wake)
	}
}

// write sends what is queued until the connection is closed.
func (p *peer) write() {
	for range p.wake {
		for {
			p.mu.Lock()
			frames := p.waiting
			p.waiting, p.bytes = nil, 0
			p.mu.Unlock()
			if len(frames) == 0 {
				break
			}
			for _, f := range frames {
				p.conn.SetWriteDeadline(time.Now().Add(writeTime))
				if _, err := p.conn.Write(f); err != nil {
					p.close()
					return
				}
			}
		}
	}
}

// What the connections ask of the loop.
type (
	joinAsk struct {
		p     *peer
		hello proto.Hello
		reply chan error
	}
	requestAsk struct {
		p *peer
		r proto.Request
	}
	leaveAsk struct {
		p   *peer
		why string // how the connection ended
	}
	// noteAsk is a line for the log from a connection, so that everything
	// is logged from the one loop. refused is true once per connection that
	// was turned away; a connection may have another explanatory note too.
	noteAsk struct {
		line    string
		refused bool
	}
	savedAsk struct {
		err  error
		took time.Duration
	}
)

type hosting struct {
	s      *server.Server
	o      Options
	asks   chan any
	done   chan struct{} // closed when the loop has ended
	peers  map[int]*peer // by player number
	open   chan struct{} // one token for each connection that may be open
	saving bool
	// saveFailed says that the last save could not be written. The server
	// no longer counts what was in it as changed, so it is tried again.
	saveFailed bool
	// What has happened since the log last said how the server is doing.
	requests, changed int // requests taken, and blocks changed
	refused           int // connections turned away
	waiting           int // the most bytes any player had waiting to be sent
}

func (h *hosting) log(format string, args ...any) {
	if h.o.Log != nil {
		h.o.Log(format, args...)
	}
}

// Serve hosts a server on a listener until ctx is done. Then it saves the
// world, closes every connection and the listener, and returns. The
// caller must not use the server while Serve runs.
func Serve(ctx context.Context, ln net.Listener, s *server.Server, o Options) error {
	if o.SaveEvery <= 0 {
		o.SaveEvery = time.Minute
	}
	h := &hosting{
		s: s, o: o,
		asks:  make(chan any, 64),
		done:  make(chan struct{}),
		peers: map[int]*peer{},
		open:  make(chan struct{}, s.Capacity()+spare),
	}
	var conns sync.WaitGroup
	accepted := make(chan error, 1)
	// The accepting goroutine is one of the group, so that a connection
	// taken as the server stops is counted before the group is waited for.
	conns.Add(1)
	go func() {
		defer conns.Done()
		for {
			conn, err := ln.Accept()
			if err != nil {
				accepted <- err
				return
			}
			select {
			case h.open <- struct{}{}:
				conns.Add(1)
				go func() {
					defer conns.Done()
					defer func() { <-h.open }()
					h.connection(conn)
				}()
			default:
				// Too many connections: say so and hang up.
				conn.SetWriteDeadline(time.Now().Add(time.Second))
				wire.Write(conn, wire.Refused{Reason: wire.Busy})
				conn.Close()
			}
		}
	}()

	err := h.loop(ctx, accepted)
	ln.Close()
	close(h.done)
	for _, p := range h.peers {
		p.close()
	}
	conns.Wait()
	// Time of day deliberately does not make the server dirty: otherwise a
	// quiet world would be written at every save interval just because its
	// clock moved. It still has to be captured when the host is stopping,
	// though, so a configured server always takes one final snapshot.
	if h.o.SavePath != "" {
		// A save that was being written when the loop ended may be older
		// than the world: write the world as it is now.
		for h.saving {
			if a, ok := (<-h.asks).(savedAsk); ok {
				h.saved(a)
			}
		}
		began := time.Now()
		h.s.Settle() // those still connected did not leave the game
		if serr := h.s.Snapshot().SaveFile(h.o.SavePath); serr != nil {
			h.log("the world could not be saved: %v", serr)
			err = errors.Join(err, serr)
		} else {
			h.log("saved the world in %v", time.Since(began).Round(time.Millisecond))
		}
	}
	return err
}

func (h *hosting) saved(a savedAsk) {
	h.saving = false
	if a.err != nil {
		h.saveFailed = true
		h.log("the world could not be saved: %v", a.err)
		return
	}
	h.saveFailed = false
	h.log("saved the world in %v", a.took.Round(time.Millisecond))
}

// tickEvery is how often the server's own time moves on.
const tickEvery = 50 * time.Millisecond

// loop is the one goroutine that uses the server.
func (h *hosting) loop(ctx context.Context, accepted <-chan error) error {
	save := time.NewTicker(h.o.SaveEvery)
	defer save.Stop()
	report := time.NewTicker(reportEvery)
	defer report.Stop()
	// The server's own time: blows land when their moment comes, whether
	// or not a game says anything.
	tick := time.NewTicker(tickEvery)
	defer tick.Stop()
	ticked := time.Now()
	for {
		select {
		case <-ctx.Done():
			return nil
		case now := <-tick.C:
			h.s.Tick(now.Sub(ticked).Seconds())
			ticked = now
			h.send()
		case <-report.C:
			h.report()
		case err := <-accepted:
			if ctx.Err() != nil {
				return nil
			}
			return fmt.Errorf("host: the listener failed: %w", err)
		case <-save.C:
			if h.o.SavePath != "" && (h.s.Changed() || h.saveFailed) && !h.saving {
				h.saving = true
				snap, began := h.s.Snapshot(), time.Now()
				go func() {
					err := snap.SaveFile(h.o.SavePath)
					h.asks <- savedAsk{err, time.Since(began)}
				}()
			}
		case a := <-h.asks:
			h.answer(a)
			// Take whatever else has come before sending, so that many
			// requests make one round of sending.
			for more := true; more; {
				select {
				case a := <-h.asks:
					h.answer(a)
				default:
					more = false
				}
			}
			h.send()
		}
	}
}

// report says in the log how the server has been doing, if anything
// happened: a quiet server says nothing.
func (h *hosting) report() {
	if h.requests > 0 || h.refused > 0 {
		h.log("since the last report: %d here, %d requests (%d changed blocks), %d connections turned away, at most %d KB waiting to be sent to one player",
			len(h.peers), h.requests, h.changed, h.refused, h.waiting>>10)
	}
	h.requests, h.changed, h.refused, h.waiting = 0, 0, 0, 0
}

func (h *hosting) answer(a any) {
	switch a := a.(type) {
	case joinAsk:
		who, err := h.s.Join(a.hello)
		if err == nil {
			a.p.who = who
			h.peers[who] = a.p
			a.p.fresh = true
			h.log("%s joined as player %d from %s (%d here)", a.p.name, who, a.p.from(), len(h.peers))
		}
		a.reply <- err
	case requestAsk:
		if h.peers[a.p.who] == a.p {
			h.requests++
			h.changed += h.s.Handle(a.p.who, a.r)
		}
	case noteAsk:
		if a.refused {
			h.refused++
		}
		h.log("%s", a.line)
	case leaveAsk:
		if a.why != "" && a.p.who != 0 && h.peers[a.p.who] == a.p {
			h.log("the connection of %s ended: %s", a.p.name, a.why)
		}
		h.drop(a.p)
	case savedAsk:
		h.saved(a)
	}
}

// drop takes a player off the server and closes their connection.
func (h *hosting) drop(p *peer) {
	if p.who != 0 && h.peers[p.who] == p {
		delete(h.peers, p.who)
		h.s.Leave(p.who)
		h.log("%s left (%d here)", p.name, len(h.peers))
	}
	p.close()
}

// send gives every player the events the server has for them.
func (h *hosting) send() {
	for who, p := range h.peers {
		events := h.s.Events(who)
		if len(events) == 0 {
			continue
		}
		frames, size := make([][]byte, 0, len(events)), 0
		for i, e := range events {
			f, err := wire.Append(make([]byte, 4, 64), e)
			if err != nil || len(f)-4 > wire.MaxEvent {
				continue // no event the server makes is one of these
			}
			binary.LittleEndian.PutUint32(f, uint32(len(f)-4))
			frames, size = append(frames, f), size+len(f)
			events[i] = nil // a chunk's bytes are in the frame now
		}
		if p.fresh {
			p.fresh = false
			h.log("sending the world to %s: %d events, %.1f MB", p.name, len(frames), float64(size)/(1<<20))
		}
		ok, held := p.queue(frames, size)
		h.waiting = max(h.waiting, held)
		if !ok {
			h.log("%s is not taking what is sent, and was dropped", p.name)
			h.drop(p)
		}
	}
}

// ask passes something to the loop. It reports false if the loop has ended.
func (h *hosting) ask(a any) bool {
	select {
	case h.asks <- a:
		return true
	case <-h.done:
		return false
	}
}

func reason(err error) wire.Reason {
	switch {
	case errors.Is(err, server.ErrVersion):
		return wire.Version
	case errors.Is(err, server.ErrName):
		return wire.Name
	case errors.Is(err, server.ErrTaken):
		return wire.Taken
	case errors.Is(err, server.ErrHere):
		return wire.Here
	case errors.Is(err, server.ErrFull):
		return wire.Full
	case errors.Is(err, server.ErrKey):
		return wire.Identity
	}
	return wire.Other
}

// ended says, for the log, how a connection came to its end.
func ended(err error) string {
	switch {
	case err == nil:
		return "it sent what a game does not send"
	case errors.Is(err, io.EOF):
		return "the game closed it"
	case errors.Is(err, wire.ErrMessage):
		return "it sent a message that cannot be read"
	case errors.Is(err, os.ErrDeadlineExceeded):
		return "it did not answer in time"
	}
	return err.Error()
}

// connection is the life of one connection: the challenge, the join, then
// requests until it ends.
func (h *hosting) connection(conn net.Conn) {
	p := &peer{conn: conn, wake: make(chan struct{}, 1)}
	why := ""
	defer func() {
		if p.who != 0 {
			h.ask(leaveAsk{p, why})
		}
		p.close()
	}()
	// What a connection says of itself is not to be believed: a name is
	// logged in quotes and cut short.
	named := func(name string) string {
		if len(name) > 2*proto.MaxNameBytes {
			name = name[:2*proto.MaxNameBytes]
		}
		return fmt.Sprintf("%q", name)
	}
	refuse := func(r wire.Reason, name string) {
		h.ask(noteAsk{fmt.Sprintf("turned away %s, who gave the name %s: %s", p.from(), named(name), r), true})
		conn.SetWriteDeadline(time.Now().Add(time.Second))
		wire.Write(conn, wire.Refused{Reason: r})
	}
	conn.SetDeadline(time.Now().Add(joinTime))
	c := wire.Challenge{Version: proto.Version, Password: h.o.Password != ""}
	if _, err := rand.Read(c.Nonce[:]); err != nil {
		return
	}
	var exchange *identity.Exchange
	if c.Password {
		var err error
		exchange, err = identity.NewExchange()
		if err != nil {
			return
		}
		c.Exchange = exchange.Public()
	}
	if wire.Write(conn, c) != nil {
		return
	}
	m, err := wire.Read(conn, wire.MaxJoin)
	j, ok := m.(wire.Join)
	if err != nil || !ok {
		h.ask(noteAsk{fmt.Sprintf("a connection from %s ended before it joined: %s", p.from(), ended(err)), true})
		return
	}
	switch {
	case j.Version != proto.Version:
		h.ask(noteAsk{line: fmt.Sprintf("%s has version %d of the messages, and this server has %d", p.from(), j.Version, proto.Version)})
		refuse(wire.Version, j.Name)
		return
	case !identity.Verify(j.Key, c.Nonce, j.Sig):
		refuse(wire.Identity, j.Name)
		return
	}
	if h.o.Password != "" {
		secret, err := exchange.Shared(j.Exchange)
		if err != nil || !identity.SameProof(j.Proof, identity.Proof(h.o.Password, c.Nonce, secret)) {
			refuse(wire.Password, j.Name)
			return
		}
	}
	if name, ok := server.CleanName(j.Name); ok {
		p.name = name
	}
	reply := make(chan error, 1)
	if !h.ask(joinAsk{p, proto.Hello{Version: j.Version, Name: j.Name, Key: j.Key}, reply}) {
		return
	}
	select {
	case err = <-reply:
	case <-h.done:
		return
	}
	if err != nil {
		refuse(reason(err), j.Name)
		return
	}
	conn.SetDeadline(time.Time{})
	go p.write()
	for {
		m, err := wire.Read(conn, wire.MaxRequest)
		if err != nil {
			why = ended(err)
			return
		}
		r, ok := m.(proto.Request)
		if !ok {
			why = "it sent what a game does not send"
			return // a client sends requests and nothing else
		}
		if !h.ask(requestAsk{p, r}) {
			return
		}
	}
}
