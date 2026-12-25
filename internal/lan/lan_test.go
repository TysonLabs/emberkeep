package lan

import (
	"fmt"
	"net"
	"net/netip"
	"strings"
	"testing"
	"time"
)

var pine = Game{ID: "a1", Host: "Ann", World: "Pine Hollow", Version: "2.7.0", Port: 27400}

func wait(t *testing.T, what string, ok func() bool) {
	t.Helper()
	for end := time.Now().Add(5 * time.Second); !ok(); time.Sleep(5 * time.Millisecond) {
		if time.Now().After(end) {
			t.Fatalf("waited too long for %s", what)
		}
	}
}

func TestAGameIsFoundAndStopsBeingFound(t *testing.T) {
	h, err := Answer("127.0.0.1:0", pine)
	if err != nil {
		t.Fatal(err)
	}
	s, err := Seek(func() []netip.AddrPort { return []netip.AddrPort{h.Addr()} })
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	wait(t, "the game", func() bool { return len(s.Games()) == 1 })
	if f := s.Games()[0]; f.Game != pine || f.Addr != "127.0.0.1:27400" {
		t.Errorf("found %+v", f)
	}
	h.Close()
	if got := s.at(time.Now().Add(forget + time.Second)); len(got) != 0 {
		t.Errorf("a game that stopped is still there: %v", got)
	}
}

func TestOnlyAQuestionIsAnsweredAndNeverWithMore(t *testing.T) {
	h, err := Answer("127.0.0.1:0", pine)
	if err != nil {
		t.Fatal(err)
	}
	defer h.Close()
	conn, err := net.DialUDP("udp4", nil, net.UDPAddrFromAddrPort(h.Addr()))
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	nonce := []byte("0123456789abcdef")
	q := ask(nonce)
	for _, bad := range [][]byte{{}, []byte("hello"), q[:len(q)-1], append(q[:len(q):len(q)], 0), make([]byte, size)} {
		conn.Write(bad)
	}
	conn.Write(q)
	// The first thing that comes back is the answer to the one question.
	b := make([]byte, 2*size)
	conn.SetReadDeadline(time.Now().Add(5 * time.Second))
	n, err := conn.Read(b)
	if err != nil || n > len(q) {
		t.Fatalf("an answer of %d bytes to %d, %v", n, len(q), err)
	}
	if g, ok := answered(b[:n], nonce); !ok || g != pine {
		t.Errorf("answered %+v, %v", g, ok)
	}
	conn.SetReadDeadline(time.Now().Add(100 * time.Millisecond))
	if n, err := conn.Read(b); err == nil {
		t.Errorf("something that is no question was answered: %q", b[:n])
	}
}

func TestNamesTooLongForAnAnswerAreRefused(t *testing.T) {
	g := pine
	g.World = strings.Repeat("W", size)
	if h, err := Answer("127.0.0.1:0", g); err == nil {
		h.Close()
		t.Error("an answer longer than a question")
	}
}

func TestAnAnswerIsNotTrusted(t *testing.T) {
	s := &Seeker{nonce: []byte("0123456789abcdef")}
	from, now := netip.MustParseAddrPort("192.168.1.20:27400"), time.Now()
	good, _ := answer(s.nonce, pine)
	other, _ := answer([]byte("fedcba9876543210"), pine)
	with := func(change func(*Game)) []byte {
		g := pine
		change(&g)
		b, _ := answer(s.nonce, g)
		return b
	}
	for what, b := range map[string][]byte{
		"nothing":            {},
		"another's question": other,
		"cut short":          good[:len(good)-3],
		"too long":           append(good[:len(good):len(good)], []byte(strings.Repeat(" ", size))...),
		"no name":            with(func(g *Game) { g.Host = "" }),
		"a long name":        with(func(g *Game) { g.Host = strings.Repeat("A", wordsMax+1) }),
		"no port":            with(func(g *Game) { g.Port = 0 }),
		"a port too high":    with(func(g *Game) { g.Port = 70000 }),
	} {
		if s.hear(b, from, now); len(s.at(now)) != 0 {
			t.Fatalf("%s was taken for a game", what)
		}
	}
	// Two addresses of one computer are one game, and a flood is cut.
	s.hear(good, from, now)
	s.hear(good, netip.MustParseAddrPort("192.168.1.21:27400"), now)
	if got := s.at(now); len(got) != 1 || got[0].Addr != "192.168.1.20:27400" {
		t.Fatalf("one game twice: %v", got)
	}
	for i := range 40 { // one computer with many games has one place
		s.hear(with(func(g *Game) { g.ID, g.Port = fmt.Sprint("one", i), 1000+i }), netip.MustParseAddrPort("192.168.1.66:27400"), now)
	}
	if got := s.at(now); len(got) != 2 {
		t.Fatalf("one computer has %d places", len(got)-1)
	}
	for i := range 40 {
		s.hear(with(func(g *Game) { g.ID = fmt.Sprint(i) }), netip.MustParseAddrPort(fmt.Sprintf("192.168.2.%d:27400", i+1)), now)
	}
	if got := s.at(now); len(got) != MaxGames || got[0].Addr != "192.168.1.20:27400" {
		t.Errorf("after a flood: %v", got)
	}
}

func TestWhoIsNearAndWhoIsAsked(t *testing.T) {
	for a, want := range map[string]bool{"192.168.1.5": true, "10.1.2.3": true, "172.20.0.1": true, "169.254.1.1": false, "127.0.0.1": true, "::ffff:10.0.0.1": true, "8.8.8.8": false, "100.64.0.1": false, "fe80::1": false} {
		if near(netip.MustParseAddr(a)) != want {
			t.Errorf("%s near: %v", a, !want)
		}
	}
	for n, want := range map[string]string{"192.168.1.20/24": "192.168.1.255", "10.4.5.6/22": "10.4.7.255", "8.8.8.8/24": "", "127.0.0.1/8": "", "10.0.0.1/32": "", "fe80::1/64": "", "169.254.1.1/16": ""} {
		ip, ipn, _ := net.ParseCIDR(n)
		got := ""
		if b, ok := broadcast(&net.IPNet{IP: ip, Mask: ipn.Mask}); ok {
			got = b.String()
		}
		if got != want {
			t.Errorf("%s asks %q, want %q", n, got, want)
		}
	}
}
