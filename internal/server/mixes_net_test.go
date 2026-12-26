package server_test

import (
	"context"
	"net"
	"path/filepath"
	"testing"
	"time"

	"github.com/TysonLabs/emberkeep/internal/client"
	"github.com/TysonLabs/emberkeep/internal/host"
	"github.com/TysonLabs/emberkeep/internal/identity"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/server"
)

// netKeeper is a real client of a hosted server, and all it was told.
type netKeeper struct {
	t     *testing.T
	link  client.Link
	heard []proto.Event
}

// until hears the server until one of the events told since the last
// forget will do.
func (k *netKeeper) until(what string, ok func(proto.Event) bool) {
	k.t.Helper()
	for end := time.Now().Add(30 * time.Second); time.Now().Before(end); time.Sleep(5 * time.Millisecond) {
		k.heard = append(k.heard, k.link.Events()...)
		for _, e := range k.heard {
			if ok(e) {
				return
			}
		}
		if err := k.link.Err(); err != nil {
			k.t.Fatalf("waiting for %s: %v", what, err)
		}
	}
	k.t.Fatalf("waited 30 s for %s", what)
}

func (k *netKeeper) send(rs ...proto.Request) {
	for _, r := range rs {
		k.link.Send(r)
	}
}

// The first three mixes, with two real clients on a hosted server: each is
// told of the mix, by whom and with whom, and that it is new to them, once.
func TestTwoClientsMix(t *testing.T) {
	t.Parallel()
	s, err := server.New(server.Config{Seed: 7, Capacity: 2, Armed: true})
	if err != nil {
		t.Fatal(err)
	}
	var ids [2]*identity.Identity
	var hearth [2][3]float64
	for i := range ids {
		if ids[i], err = identity.New(); err != nil {
			t.Fatal(err)
		}
		who, err := s.Join(proto.Hello{Version: proto.Version, Name: []string{"Ann", "Bob"}[i], Key: ids[i].Key()})
		if err != nil || who != i+1 {
			t.Fatal(who, err)
		}
		s.LevelWeapons(who, 6)
		s.Leave(who)
		x, z := s.Land().Grid().Centre(s.Land().Layout.Place(who))
		hearth[i] = [3]float64{x + 6, 0, z}
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		done <- host.Serve(ctx, ln, s, host.Options{SavePath: filepath.Join(t.TempDir(), "world.emberkeep"), SaveEvery: time.Hour, Log: func(string, ...any) {}})
	}()
	t.Cleanup(func() { cancel(); <-done })
	var ks [2]*netKeeper
	middle := [3]float64{proto.SparX, 8, proto.SparZ}
	at := func(dx, dz float64) [3]float64 { return [3]float64{middle[0] + dx, middle[1], middle[2] + dz} }
	for i := range ks {
		link, err := client.Dial(ctx, ln.Addr().String(), ids[i], []string{"Ann", "Bob"}[i], "")
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(link.Close)
		k := &netKeeper{t: t, link: link}
		ks[i] = k
		k.until("the welcome", func(e proto.Event) bool {
			w, ok := e.(proto.Welcome)
			if ok {
				hearth[i][1] = w.At[1]
			}
			return ok
		})
		k.send(proto.Moved{Pos: hearth[i]}, proto.Travel{To: proto.Grounds})
		k.until("the training grounds", func(e proto.Event) bool { w, ok := e.(proto.Entered); return ok && w.World == proto.Grounds })
	}
	ann, bob := ks[0], ks[1]
	mix := func(id string, who, with int) {
		t.Helper()
		for _, k := range ks {
			k.until(id, func(e proto.Event) bool {
				m, ok := e.(proto.Mixed)
				return ok && m.Mix == id && m.Who == who && m.With == with
			})
		}
		for _, k := range []*netKeeper{ks[who-1], ks[with-1]} {
			k.until("the find of "+id, func(e proto.Event) bool {
				n, ok := e.(proto.CodexNote)
				return ok && n.Entry == id && n.What == proto.CodexFound
			})
		}
	}
	placed := func(k *netKeeper, n int) {
		t.Helper()
		k.until("the circle", func(e proto.Event) bool { g, ok := e.(proto.Spot); return ok && g.Who == n && g.Mix == "" && !g.Patch })
		ks[0].heard, ks[1].heard = nil, nil
	}
	// Golden Arrow: Bob shoots through Ann's fire.
	// Fireball is not among her bar's first four (#606): she puts it there.
	ann.send(proto.PickLoadout{Family: progress.FireStaff, Slots: [progress.BarSlots]uint8{1, 2, 6}})
	ann.send(proto.Moved{Pos: at(-6, -4)}, proto.SetWeapon{Family: progress.FireStaff}, proto.Stance{Fighting: true}, proto.Strike{Skill: 1, Point: at(-4, -8)})
	bob.send(proto.Moved{Pos: at(-8, -8)}, proto.SetWeapon{Family: progress.Bow}, proto.Stance{Fighting: true})
	placed(bob, 1)
	bob.send(proto.Strike{})
	mix("golden_arrow", 2, 1)
	// Puddle Jump: Ann jumps in it herself.
	ann.send(proto.Moved{Pos: at(-4, -8)}, proto.Strike{Skill: 2})
	mix("puddle_jump", 1, 1)
	// Pop Goes the Cloud: Ann's fireball in Bob's smoke.
	bob.send(proto.SetWeapon{Family: progress.EmberCenser}, proto.Strike{Skill: 4, Point: at(-4, -8)})
	placed(ann, 2)
	ann.send(proto.Moved{Pos: at(-9, -8)}, proto.Strike{Skill: 4, Yaw: 0})
	mix("pop_goes_the_cloud", 1, 2)
	found := map[string]int{}
	for _, e := range ann.heard {
		if n, ok := e.(proto.CodexNote); ok {
			found[n.Entry]++
		}
	}
	if found["pop_goes_the_cloud"] != 1 {
		t.Errorf("finds since the smoke: %v", found)
	}
}
