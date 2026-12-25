// Package lan finds games on the home network (issue #540).
//
// A launcher that looks for games sends a question to every computer on its
// own network. A launcher that hosts one answers it, to the one that asked
// and nobody else. Nothing is ever announced, no question from outside a
// home network is answered, and an answer is never longer than its
// question, so that nobody can use a host to flood another computer.
//
// Anyone on the network can answer, with anything: who reads a Game checks
// its words before showing them.
package lan

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net"
	"net/netip"
	"slices"
	"sync"
	"time"
	"unicode/utf8"
)

// Port is the UDP port questions are answered on: the number of the TCP
// port a server listens on.
const Port = 27400

const (
	size     = 512 // of a question, and the most an answer takes
	nonceLen = 16
	wordsMax = 96 // bytes of a name in an answer
	// MaxGames is how many games a Seeker holds.
	MaxGames = 8

	askEvery = 2 * time.Second
	// forget is how long a game that no longer answers is still given: a
	// question or an answer can be lost.
	forget = 3*askEvery + time.Second
)

// The first bytes of a question and of an answer. The number changes when
// the form does.
var (
	question = []byte("emberkeep? 1\n")
	reply    = []byte("emberkeep! 1\n")
)

// Game is what a host says of its game.
type Game struct {
	ID       string `json:"id"` // one hosting, told by any of the host's addresses
	Host     string `json:"host"`
	World    string `json:"world"`
	Version  string `json:"version"`
	Port     int    `json:"port"` // the TCP port it is joined at
	Password bool   `json:"password,omitempty"`
}

// Found is a game that answered, and where it is joined.
type Found struct {
	Game
	Addr string // the address the answer came from, with the game's port
}

// NewID gives an id for a game that starts being hosted.
func NewID() string {
	b := make([]byte, 8)
	rand.Read(b)
	return hex.EncodeToString(b)
}

// near says whether an address is on a home network, or this computer.
func near(a netip.Addr) bool {
	a = a.Unmap()
	return a.Is4() && (a.IsPrivate() || a.IsLoopback())
}

func ask(nonce []byte) []byte {
	b := make([]byte, size)
	copy(b[copy(b, question):], nonce)
	return b
}

// asked gives the nonce of a question.
func asked(b []byte) ([]byte, bool) {
	if len(b) != size || !bytes.HasPrefix(b, question) {
		return nil, false
	}
	return b[len(question):][:nonceLen], true
}

func answer(nonce []byte, g Game) ([]byte, error) {
	data, err := json.Marshal(g)
	if err != nil {
		return nil, err
	}
	b := slices.Concat(reply, nonce, data)
	if len(b) > size {
		return nil, errors.New("lan: the game's names are too long")
	}
	return b, nil
}

// answered reads an answer to the question with this nonce.
func answered(b, nonce []byte) (Game, bool) {
	var g Game
	head := slices.Concat(reply, nonce)
	if len(b) > size || !bytes.HasPrefix(b, head) || json.Unmarshal(b[len(head):], &g) != nil {
		return Game{}, false
	}
	for _, s := range []string{g.ID, g.Host, g.World, g.Version} {
		if s == "" || len(s) > wordsMax || !utf8.ValidString(s) {
			return Game{}, false
		}
	}
	return g, g.Port > 0 && g.Port < 1<<16
}

// read gives each message that comes to conn to take, until conn is closed.
func read(conn *net.UDPConn, take func(b []byte, from netip.AddrPort)) {
	b := make([]byte, size+1) // one more, so that a longer message is seen to be one
	for {
		n, from, err := conn.ReadFromUDPAddrPort(b)
		switch {
		case errors.Is(err, net.ErrClosed):
			return
		case err != nil:
			// Windows reports here that an answer reached nobody, or that a
			// message was too long. Neither ends the reading.
			time.Sleep(10 * time.Millisecond)
		case near(from.Addr()):
			take(b[:n], from)
		}
	}
}

// Host answers for a game while it is hosted.
type Host struct {
	conn *net.UDPConn
	done sync.WaitGroup
	mu   sync.Mutex
	game Game
}

// Answer begins to answer questions about a game. addr is where it
// listens, such as ":27400".
func Answer(addr string, g Game) (*Host, error) {
	if _, err := answer(make([]byte, nonceLen), g); err != nil {
		return nil, err
	}
	at, err := net.ResolveUDPAddr("udp4", addr)
	if err != nil {
		return nil, err
	}
	conn, err := net.ListenUDP("udp4", at)
	if err != nil {
		return nil, err
	}
	h := &Host{conn: conn, game: g}
	h.done.Go(func() {
		read(conn, func(b []byte, from netip.AddrPort) {
			nonce, ok := asked(b)
			if !ok {
				return
			}
			h.mu.Lock()
			g := h.game
			h.mu.Unlock()
			if a, err := answer(nonce, g); err == nil {
				conn.WriteToUDPAddrPort(a, from)
			}
		})
	})
	return h, nil
}

// Addr gives where it listens.
func (h *Host) Addr() netip.AddrPort { return h.conn.LocalAddr().(*net.UDPAddr).AddrPort() }

// Set changes what is answered, such as the name of the player.
func (h *Host) Set(g Game) {
	h.mu.Lock()
	h.game = g
	h.mu.Unlock()
}

// Close stops answering.
func (h *Host) Close() {
	h.conn.Close()
	h.done.Wait()
}

// Seeker looks for games until it is closed.
type Seeker struct {
	conn  *net.UDPConn
	nonce []byte
	stop  chan struct{}
	done  sync.WaitGroup
	mu    sync.Mutex
	games []heard // in the order they were found, so that a list of them holds still
}

type heard struct {
	Found
	from netip.Addr // the computer that answered
	at   time.Time
}

// Seek begins to look for games. to gives where a question is sent, and is
// asked each time: a computer can join a network while it looks.
func Seek(to func() []netip.AddrPort) (*Seeker, error) {
	conn, err := net.ListenUDP("udp4", nil)
	if err != nil {
		return nil, err
	}
	s := &Seeker{conn: conn, nonce: make([]byte, nonceLen), stop: make(chan struct{})}
	rand.Read(s.nonce)
	s.done.Go(func() { read(conn, func(b []byte, from netip.AddrPort) { s.hear(b, from, time.Now()) }) })
	s.done.Go(func() {
		q, tick := ask(s.nonce), time.NewTicker(askEvery)
		defer tick.Stop()
		for {
			for _, a := range to() {
				conn.WriteToUDPAddrPort(q, a) // one network that cannot be asked does not stop the others
			}
			select {
			case <-s.stop:
				return
			case <-tick.C:
			}
		}
	})
	return s, nil
}

func (s *Seeker) hear(b []byte, from netip.AddrPort, now time.Time) {
	g, ok := answered(b, s.nonce)
	if !ok {
		return
	}
	f := Found{Game: g, Addr: netip.AddrPortFrom(from.Addr().Unmap(), uint16(g.Port)).String()}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.drop(now)
	for i, h := range s.games {
		switch {
		case h.from == from.Addr():
			// One computer hosts one game: what it says now counts. So one
			// that answers with many cannot fill the list.
			s.games[i] = heard{f, from.Addr(), now}
			return
		case h.ID == f.ID:
			return // another address of a computer that is in the list
		}
	}
	if len(s.games) < MaxGames {
		s.games = append(s.games, heard{f, from.Addr(), now})
	}
}

// drop forgets the games that no longer answer. It is called with mu held.
func (s *Seeker) drop(now time.Time) {
	s.games = slices.DeleteFunc(s.games, func(h heard) bool { return now.Sub(h.at) > forget })
}

// Games gives the games that answer now, the first found first.
func (s *Seeker) Games() []Found { return s.at(time.Now()) }

func (s *Seeker) at(now time.Time) []Found {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.drop(now)
	var out []Found
	for _, h := range s.games {
		out = append(out, h.Found)
	}
	return out
}

// Close stops looking.
func (s *Seeker) Close() {
	close(s.stop)
	s.conn.Close()
	s.done.Wait()
}

// Everyone gives where a question reaches every computer on each home
// network this one is on.
func Everyone() []netip.AddrPort {
	ifs, _ := net.Interfaces()
	var out []netip.AddrPort
	for _, i := range ifs {
		if i.Flags&net.FlagUp == 0 || i.Flags&net.FlagBroadcast == 0 {
			continue
		}
		addrs, _ := i.Addrs()
		for _, a := range addrs {
			n, ok := a.(*net.IPNet)
			if !ok {
				continue
			}
			if b, ok := broadcast(n); ok {
				if at := netip.AddrPortFrom(b, Port); !slices.Contains(out, at) {
					out = append(out, at)
				}
			}
		}
	}
	return out
}

// broadcast gives the address of everyone on a home network.
func broadcast(n *net.IPNet) (netip.Addr, bool) {
	ip, mask := n.IP.To4(), n.Mask
	if len(mask) == net.IPv6len {
		mask = mask[12:]
	}
	ones, bits := mask.Size()
	if ip == nil || bits != 32 || ones > 30 {
		return netip.Addr{}, false
	}
	a := netip.AddrFrom4([4]byte(ip))
	if !near(a) || a.IsLoopback() {
		return netip.Addr{}, false
	}
	var all [4]byte
	for i := range all {
		all[i] = ip[i] | ^mask[i]
	}
	return netip.AddrFrom4(all), true
}
