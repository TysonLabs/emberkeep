package host

import (
	"fmt"
	"net"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/build"
	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/server"
	"github.com/TysonLabs/emberkeep/internal/wire"
	"github.com/TysonLabs/emberkeep/internal/world"
)

func TestReportCountsChangedBlocks(t *testing.T) {
	s, err := server.New(server.Config{Seed: 7, Capacity: 1})
	if err != nil {
		t.Fatal(err)
	}
	who, err := s.Join(proto.Hello{Version: proto.Version, Name: "Ann", Key: [32]byte{1}})
	if err != nil {
		t.Fatal(err)
	}
	p := &peer{who: who}
	h := &hosting{s: s, peers: map[int]*peer{who: p}}
	x, z := s.Land().Grid().Centre(hexgrid.Old.Place(who))
	cell := [3]int{int(x) + 40, s.Land().Ground(int(x)+40, int(z)+40), int(z) + 40}
	low := build.Group(cell, 2)
	before := make(map[[3]int]world.BlockID)
	for dx := 0; dx < 2; dx++ {
		for dy := 0; dy < 2; dy++ {
			for dz := 0; dz < 2; dz++ {
				at := [3]int{low[0] + dx, low[1] + dy, low[2] + dz}
				before[at] = s.World().At(at[0], at[1], at[2])
			}
		}
	}
	h.answer(requestAsk{p: p, r: proto.Place{Cell: cell, Size: 2, Block: world.Brick}})
	changed := 0
	for at, was := range before {
		if s.World().At(at[0], at[1], at[2]) != was {
			changed++
		}
	}
	if changed < 2 {
		t.Fatalf("test setup changed only %d blocks", changed)
	}
	if h.requests != 1 || h.changed != changed {
		t.Fatalf("one 2x2x2 edit changed %d blocks but was reported as %d requests and %d changed blocks", changed, h.requests, h.changed)
	}
}

func TestReportCountsEachRefusedConnectionOnce(t *testing.T) {
	var lines []string
	h := &hosting{
		o: Options{Log: func(format string, args ...any) {
			lines = append(lines, fmt.Sprintf(format, args...))
		}},
		asks: make(chan any, 64),
		done: make(chan struct{}),
	}
	// A version mismatch has an explanatory line and a refusal line, but
	// both belong to the same connection.
	serverConn, clientConn := net.Pipe()
	defer clientConn.Close()
	ended := make(chan struct{})
	go func() {
		h.connection(serverConn)
		close(ended)
	}()
	m, err := wire.Read(clientConn, wire.MaxJoin)
	if _, ok := m.(wire.Challenge); err != nil || !ok {
		t.Fatalf("the challenge is %#v, %v", m, err)
	}
	if err := wire.Write(clientConn, wire.Join{Version: proto.Version + 1, Name: "Ann"}); err != nil {
		t.Fatal(err)
	}
	if m, err = wire.Read(clientConn, wire.MaxEvent); err != nil || m != (wire.Refused{Reason: wire.Version}) {
		t.Fatalf("the refusal is %#v, %v", m, err)
	}
	<-ended
	for len(h.asks) > 0 {
		h.answer(<-h.asks)
	}
	h.report()
	if len(lines) != 3 || !strings.Contains(lines[2], "1 connections turned away") {
		t.Fatalf("the refusal report is %q", lines)
	}
}
