package server

import (
	"slices"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/world"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
)

// heardSecret takes what the server has said to a client, checks the client's
// copy of the world against the server's, and gives what it heard.
func heardSecret(c *client) []proto.Event {
	c.t.Helper()
	evs := c.s.Events(c.who)
	c.take(evs)
	if !c.world.Same(c.s.World()) {
		c.t.Fatalf("player %d's copy of the world is not the server's", c.who)
	}
	return evs
}

// secretNotes gives the SecretNotes among events.
func secretNotes(evs []proto.Event) (out []proto.SecretNote) {
	for _, e := range evs {
		if n, ok := e.(proto.SecretNote); ok {
			out = append(out, n)
		}
	}
	return out
}

// lastFinds gives the last Secrets among events.
func lastFinds(evs []proto.Event) (proto.Secrets, bool) {
	var f proto.Secrets
	ok := false
	for _, e := range evs {
		if v, is := e.(proto.Secrets); is {
			f, ok = v, true
		}
	}
	return f, ok
}

// standAt moves a keeper to stand in a cell, as their game tells the server.
func standAt(t *testing.T, s *Server, who int, c [3]int) {
	t.Helper()
	s.Handle(who, proto.Moved{Pos: [3]float64{float64(c[0]) + 0.5, float64(c[1]), float64(c[2]) + 0.5}})
}

// beside gives the cell beside a lever or a key's rest where a keeper
// stands: one block out, on the floor under it.
func beside(c [3]int, floor int) [3]int { return [3]int{c[0] + 1, floor, c[2]} }

func keepRoom(t *testing.T, s *Server, id string) worldgen.KeepRoom {
	t.Helper()
	r, ok := s.secretsLaid().Room(id)
	if !ok {
		t.Fatalf("the Keep has no room %q", id)
	}
	return r
}

// doorIs says whether a room's door is open (every block air) or closed
// (every block as the plan lays it) in the server's world; anything else
// fails the test.
func doorIs(t *testing.T, s *Server, r worldgen.KeepRoom) (open bool) {
	t.Helper()
	air, closed := 0, 0
	for _, c := range r.Door {
		switch s.world.At(c.X, c.Y, c.Z) {
		case world.Air:
			air++
		case c.Block:
			closed++
		}
	}
	if air != len(r.Door) && closed != len(r.Door) {
		t.Fatalf("room %q's door is half open: %d of %d blocks air, %d closed", r.ID, air, len(r.Door), closed)
	}
	return air == len(r.Door)
}

func leverOf(t *testing.T, s *Server, room string) worldgen.KeepLever {
	t.Helper()
	for _, l := range s.secretsLaid().Levers {
		if l.Room == room {
			return l
		}
	}
	t.Fatalf("room %q has no lever", room)
	return worldgen.KeepLever{}
}

func restOf(t *testing.T, s *Server, key string) worldgen.KeepRest {
	t.Helper()
	for _, r := range s.secretsLaid().Rests {
		if r.Key == key {
			return r
		}
	}
	t.Fatalf("key %q has no rest", key)
	return worldgen.KeepRest{}
}

// A locked door does not open for a keeper without its key; a keeper takes
// the key from its rest in another ward, and it opens for them, for good,
// for everyone: the friend beside them sees it open and is told who opened
// it. A keeper far from a secret cannot use it.
func TestAKeyOpensItsDoorForEveryone(t *testing.T) {
	t.Parallel()
	s := newServer(t, 2)
	ann, bob := join(t, s, "Ann"), join(t, s, "Bob")
	heardSecret(ann)
	heardSecret(bob)
	r := keepRoom(t, s, "locked_stacks")
	if r.Opens != "key" || r.Key == "" {
		t.Fatalf("locked_stacks opens by %q with %q", r.Opens, r.Key)
	}
	standAt(t, s, ann.who, r.Front)
	standAt(t, s, bob.who, r.Front)
	heardSecret(bob)
	s.Handle(ann.who, proto.UseSecret{ID: r.ID})
	ns := secretNotes(heardSecret(ann))
	if len(ns) != 1 || ns[0].Note != proto.SecretNeedKey || ns[0].ID != r.Key {
		t.Fatalf("without the key Ann is told %+v, want that she needs %q", ns, r.Key)
	}
	if doorIs(t, s, r) {
		t.Fatal("the locked door opened without its key")
	}
	if ns := secretNotes(heardSecret(bob)); len(ns) != 0 {
		t.Fatalf("Bob is told %+v of Ann's locked door", ns)
	}

	// From far away the key is not taken.
	rest := restOf(t, s, r.Key)
	s.Handle(ann.who, proto.UseSecret{ID: r.Key})
	if evs := heardSecret(ann); len(evs) != 0 {
		t.Fatalf("Ann took a key from %v away: %+v", rest.At, evs)
	}
	standAt(t, s, ann.who, beside(rest.At, rest.At[1]-1))
	heardSecret(ann)
	s.Handle(ann.who, proto.UseSecret{ID: r.Key})
	evs := heardSecret(ann)
	f, ok := lastFinds(evs)
	if !ok || !f.Finds.Has(r.Key) {
		t.Fatalf("after taking the key Ann's finds are %+v", f)
	}
	if ns := secretNotes(evs); len(ns) != 1 || ns[0].Note != proto.SecretKey || ns[0].ID != r.Key {
		t.Fatalf("taking the key Ann is told %+v", ns)
	}
	// It stays on its rest for everyone else, and a second take is not a
	// second key.
	if s.world.At(rest.At[0], rest.At[1], rest.At[2]) != world.GoldKey {
		t.Fatal("the key is gone from its rest")
	}
	s.Handle(ann.who, proto.UseSecret{ID: r.Key})
	if ns := secretNotes(heardSecret(ann)); len(ns) != 1 || ns[0].Note != proto.SecretHave {
		t.Fatalf("taking it again Ann is told %+v", ns)
	}

	standAt(t, s, ann.who, r.Front)
	heardSecret(ann)
	s.Handle(ann.who, proto.UseSecret{ID: r.ID})
	if !doorIs(t, s, r) {
		t.Fatal("the key did not open its door")
	}
	for _, c := range []*client{ann, bob} {
		ns := secretNotes(heardSecret(c)) // heard checks each copy of the world has the door open
		if len(ns) != 1 || ns[0].Note != proto.SecretOpened || ns[0].ID != r.ID || ns[0].Name != "Ann" {
			t.Errorf("player %d is told %+v, want Ann opened %q", c.who, ns, r.ID)
		}
	}
}

// A lever opens its room's door for everyone, its handle pulled down, and
// pulled again closes it; it does not close while a keeper is inside, so
// nobody is shut in.
func TestALeverOpensAndClosesItsDoor(t *testing.T) {
	t.Parallel()
	s := newServer(t, 2)
	ann, bob := join(t, s, "Ann"), join(t, s, "Bob")
	heardSecret(ann)
	heardSecret(bob)
	r := keepRoom(t, s, "root_store")
	l := leverOf(t, s, r.ID)
	if s.world.At(l.At[0], l.At[1], l.At[2]) != world.Lever {
		t.Fatal("the lever is not up")
	}
	standAt(t, s, ann.who, l.At)
	standAt(t, s, bob.who, r.Front)
	heardSecret(ann)
	heardSecret(bob)
	pull := func(want int) {
		t.Helper()
		s.Handle(ann.who, proto.UseSecret{ID: l.ID})
		var ns []proto.SecretNote
		for _, n := range secretNotes(heardSecret(ann)) {
			if n.Who == ann.who {
				ns = append(ns, n)
			}
		}
		if len(ns) != 1 || ns[0].Note != want || ns[0].ID != r.ID {
			t.Fatalf("pulling the lever Ann is told %+v, want note %d", ns, want)
		}
	}
	pull(proto.SecretOpened)
	if !doorIs(t, s, r) || s.world.At(l.At[0], l.At[1], l.At[2]) != world.LeverPulled {
		t.Fatal("the lever did not open its door and stay pulled")
	}
	if ns := secretNotes(heardSecret(bob)); len(ns) != 1 || ns[0].Note != proto.SecretOpened {
		t.Fatalf("Bob, at the door, is told %+v", ns)
	}

	// Bob walks in: the lever does not close the door on him.
	standAt(t, s, bob.who, [3]int{(r.X0 + r.X1) / 2, r.Y0, (r.Z0 + r.Z1) / 2})
	heardSecret(bob)
	pull(proto.SecretInside)
	if !doorIs(t, s, r) {
		t.Fatal("the door closed with Bob inside")
	}
	// Nor while he stands in the doorway.
	standAt(t, s, bob.who, [3]int{r.Door[0].X, r.Door[0].Y, r.Door[0].Z})
	heardSecret(bob)
	pull(proto.SecretInside)

	standAt(t, s, bob.who, r.Front)
	standAt(t, s, bob.who, [3]int{r.Front[0] + 6, r.Front[1], r.Front[2]})
	heardSecret(bob)
	pull(proto.SecretClosed)
	if doorIs(t, s, r) || s.world.At(l.At[0], l.At[1], l.At[2]) != world.Lever {
		t.Fatal("pulled again, the lever did not close its door and stand up")
	}
	if ns := secretNotes(heardSecret(bob)); len(ns) != 1 || ns[0].Note != proto.SecretClosed {
		t.Fatalf("Bob is told %+v of the door closing", ns)
	}
	// The door of a lever's room does not open by Tab at the door.
	standAt(t, s, ann.who, r.Front)
	heardSecret(ann)
	s.Handle(ann.who, proto.UseSecret{ID: r.ID})
	if doorIs(t, s, r) {
		t.Fatal("a lever's door opened from its front")
	}
}

// A hidden room is found by each keeper who walks into it: each gets its

// A keeper whose move into a lever's room comes after the lever closed
// its door (their move was on its way when a friend pulled the lever) is
// not shut in: the door opens again for everyone (Codex F1).
func TestALeverDoorOpensForAKeeperInside(t *testing.T) {
	t.Parallel()
	s := newServer(t, 2)
	ann, bob := join(t, s, "Ann"), join(t, s, "Bob")
	r := keepRoom(t, s, "root_store")
	l := leverOf(t, s, r.ID)
	standAt(t, s, ann.who, l.At)
	standAt(t, s, bob.who, r.Front)
	s.Handle(ann.who, proto.UseSecret{ID: l.ID})
	if !doorIs(t, s, r) {
		t.Fatal("the lever did not open its door")
	}
	// Bob is still outside, as far as the server knows, when Ann pulls
	// the lever again; then his move inside arrives.
	s.Handle(ann.who, proto.UseSecret{ID: l.ID})
	if doorIs(t, s, r) {
		t.Fatal("the lever did not close its door")
	}
	heardSecret(bob)
	standAt(t, s, bob.who, [3]int{(r.X0 + r.X1) / 2, r.Y0, (r.Z0 + r.Z1) / 2})
	if !doorIs(t, s, r) || s.world.At(l.At[0], l.At[1], l.At[2]) != world.LeverPulled {
		t.Fatal("Bob is shut in the lever's room")
	}
	if !s.open[r.ID] {
		t.Error("the door opened again is not kept open")
	}
	// Leaning on the closed door from outside does not open it.
	standAt(t, s, bob.who, r.Front)
	standAt(t, s, bob.who, [3]int{r.Front[0] + 6, r.Front[1], r.Front[2]})
	s.Handle(ann.who, proto.UseSecret{ID: l.ID})
	if doorIs(t, s, r) {
		t.Fatal("the lever did not close its door")
	}
	lean := r.Front
	at := [3]float64{float64(lean[0]) + 0.5, float64(lean[1]), float64(lean[2]) + 0.5}
	// The door is west of its front: lean on it, a hair from its face.
	at[0] = float64(r.Door[0].X+1) + physics.HalfWidth - 0.01
	s.Handle(bob.who, proto.Moved{Pos: at})
	if doorIs(t, s, r) {
		t.Error("leaning on the closed door opened it")
	}
}

// A keeper who leaves the land from inside a lever room comes back where
// they stood. If a friend closed the door while they were away or offline,
// coming home opens it again rather than shutting them in.
func TestALeverDoorOpensForAKeeperReturningInside(t *testing.T) {
	t.Parallel()
	for _, away := range []struct {
		name     string
		leave    func(*Server, int)
		returnTo func(*testing.T, *Server, int)
	}{
		{
			name:  "from another world",
			leave: func(s *Server, who int) { s.Handle(who, proto.Travel{To: proto.Workshop}) },
			returnTo: func(t *testing.T, s *Server, who int) {
				t.Helper()
				s.Handle(who, proto.Travel{To: proto.Land})
			},
		},
		{
			name:  "after reconnecting",
			leave: func(s *Server, who int) { s.Leave(who) },
			returnTo: func(t *testing.T, s *Server, _ int) {
				t.Helper()
				if _, err := s.Join(hello("Bob")); err != nil {
					t.Fatalf("Bob cannot return: %v", err)
				}
			},
		},
	} {
		t.Run(away.name, func(t *testing.T) {
			s := newServer(t, 2)
			ann, bob := join(t, s, "Ann"), join(t, s, "Bob")
			r := keepRoom(t, s, "root_store")
			l := leverOf(t, s, r.ID)
			standAt(t, s, ann.who, l.At)
			s.Handle(ann.who, proto.UseSecret{ID: l.ID})
			// Bob leaves while his body overlaps the open doorway, though
			// his middle is just outside it.
			door := r.Door[len(r.Door)/2]
			nx, nz := r.Front[0]-door.X, r.Front[2]-door.Z
			at := [3]float64{
				float64(door.X) + 0.5 + float64(nx)*(0.5+physics.HalfWidth-0.01),
				float64(r.Front[1]),
				float64(door.Z) + 0.5 + float64(nz)*(0.5+physics.HalfWidth-0.01),
			}
			s.Handle(bob.who, proto.Moved{Pos: at})
			away.leave(s, bob.who)
			s.Handle(ann.who, proto.UseSecret{ID: l.ID})
			if doorIs(t, s, r) {
				t.Fatal("the door did not close while Bob was away")
			}

			away.returnTo(t, s, bob.who)
			if !doorIs(t, s, r) {
				t.Fatal("Bob returned inside the closed lever room")
			}
		})
	}
}

// find once, with its XP, and the keepers near are told who found it.
func TestAHiddenRoomIsFoundByTwoKeepers(t *testing.T) {
	t.Parallel()
	s := newServer(t, 2)
	ann, bob := join(t, s, "Ann"), join(t, s, "Bob")
	heardSecret(ann)
	heardSecret(bob)
	r := keepRoom(t, s, "herb_nook")
	if r.Opens != "push" {
		t.Fatalf("herb_nook opens by %q", r.Opens)
	}
	inside := [3]int{(r.X0 + r.X1) / 2, r.Y0, (r.Z0 + r.Z1) / 2}
	standAt(t, s, ann.who, r.Front)
	standAt(t, s, bob.who, r.Front)
	heardSecret(bob)
	s.Handle(ann.who, proto.UseSecret{ID: r.ID})
	if !doorIs(t, s, r) {
		t.Fatal("the cracked wall did not open")
	}
	heardSecret(ann)
	heardSecret(bob)
	for _, c := range []*client{ann, bob} {
		standAt(t, s, c.who, inside)
	}
	annEvs, bobEvs := heardSecret(ann), heardSecret(bob)
	for name, evs := range map[string][]proto.Event{"Ann": annEvs, "Bob": bobEvs} {
		f, ok := lastFinds(evs)
		if !ok || !f.Finds.HasFound(r.ID) {
			t.Errorf("%s's finds are %+v after walking in", name, f)
		}
		var by []string
		for _, n := range secretNotes(evs) {
			if n.Note == proto.SecretFound && n.ID == r.ID {
				by = append(by, n.Name)
			}
		}
		slices.Sort(by)
		if !slices.Equal(by, []string{"Ann", "Bob"}) {
			t.Errorf("%s is told %v found it, want Ann and Bob", name, by)
		}
	}
	gained := 0
	for _, e := range annEvs {
		if g, ok := e.(proto.Progress); ok && g.For == proto.XPSecret {
			gained += g.XP
		}
	}
	if want := s.secretsLaid().XP; want == 0 || gained != want {
		t.Errorf("Ann gained %d XP for the find, want %d", gained, want)
	}
	// A second visit finds nothing new.
	standAt(t, s, ann.who, r.Front)
	standAt(t, s, ann.who, inside)
	if evs := heardSecret(ann); len(secretNotes(evs)) != 0 {
		t.Fatalf("walking in again Ann is told %+v", secretNotes(evs))
	}
}

// What the secrets are survives saving and loading, and the Keep made
// again (a new generator or plan): doors open again by their rooms' ids,
// levers stay pulled, closed doors stay closed, and each keeper keeps
// their keys and finds. A form 15 world loads with every door closed.
func TestSecretsSurviveSaveLoadAndRestamp(t *testing.T) {
	t.Parallel()
	s := newServer(t, 1)
	ann := join(t, s, "Ann")
	heardSecret(ann)
	pushed, levered, closed := keepRoom(t, s, "herb_nook"), keepRoom(t, s, "root_store"), keepRoom(t, s, "reading_nook")
	standAt(t, s, ann.who, pushed.Front)
	s.Handle(ann.who, proto.UseSecret{ID: pushed.ID})
	standAt(t, s, ann.who, [3]int{(pushed.X0 + pushed.X1) / 2, pushed.Y0, (pushed.Z0 + pushed.Z1) / 2})
	l := leverOf(t, s, levered.ID)
	standAt(t, s, ann.who, l.At)
	s.Handle(ann.who, proto.UseSecret{ID: l.ID})
	rest := restOf(t, s, "smiths_key")
	standAt(t, s, ann.who, beside(rest.At, rest.At[1]-1))
	s.Handle(ann.who, proto.UseSecret{ID: rest.Key})
	heardSecret(ann)
	want := s.at(ann.who).finds
	if !want.Has("smiths_key") || !want.HasFound(pushed.ID) {
		t.Fatalf("Ann's finds before saving are %+v", want)
	}

	check := func(name string, l2 *Server) {
		t.Helper()
		if !doorIs(t, l2, keepRoom(t, l2, pushed.ID)) || !doorIs(t, l2, keepRoom(t, l2, levered.ID)) {
			t.Errorf("%s: an open door is closed", name)
		}
		if doorIs(t, l2, keepRoom(t, l2, closed.ID)) {
			t.Errorf("%s: a closed door is open", name)
		}
		if b := l2.world.At(l.At[0], l.At[1], l.At[2]); b != world.LeverPulled {
			t.Errorf("%s: the lever is %v, not pulled", name, b)
		}
		got := l2.byKey(key("ann")).finds
		if !slices.Equal(got.Keys, want.Keys) || !slices.Equal(got.Found, want.Found) {
			t.Errorf("%s: Ann's finds are %+v, want %+v", name, got, want)
		}
		// Ann is told them when she comes back.
		who, err := l2.Join(hello("Ann"))
		if err != nil {
			t.Fatalf("%s: Ann cannot join: %v", name, err)
		}
		f, ok := lastFinds(l2.Events(who))
		if !ok || !slices.Equal(f.Finds.Found, want.Found) {
			t.Errorf("%s: joining, Ann is told %+v", name, f)
		}
	}
	check("saved and loaded", saved(t, s, saveForm, ""))
	restamped := saved(t, s, saveForm, "an older Keep")
	check("made again", restamped)

	// A world of form 15 has no secrets: every door closed, nothing found.
	old := saved(t, s, 15, "")
	if len(old.open) != 0 || doorIs(t, old, keepRoom(t, old, pushed.ID)) {
		t.Errorf("a form 15 world has open doors %v", old.open)
	}
	if f := old.byKey(key("ann")).finds; len(f.Keys)+len(f.Found) != 0 {
		t.Errorf("a form 15 world's Ann has finds %+v", f)
	}
}

// Ids a saved world has that the Keep no longer has are forgotten: a
// room taken out of the plan, a key no longer in it.
func TestSecretsTheKeepNoLongerHasAreForgotten(t *testing.T) {
	t.Parallel()
	s := newServer(t, 1)
	ann := join(t, s, "Ann")
	heardSecret(ann)
	s.open = map[string]bool{"a_room_gone": true, "herb_nook": true}
	p := s.at(ann.who)
	p.finds.Keys = []string{"a_key_gone", "gardeners_key"}
	p.finds.Found = []string{"a_room_gone", "herb_nook"}
	l := saved(t, s, saveForm, "")
	if !slices.Equal(l.openRooms(), []string{"herb_nook"}) {
		t.Errorf("the loaded world's open doors are %v", l.openRooms())
	}
	f := l.byKey(key("ann")).finds
	if !slices.Equal(f.Keys, []string{"gardeners_key"}) || !slices.Equal(f.Found, []string{"herb_nook"}) {
		t.Errorf("the loaded Ann's finds are %+v", f)
	}
	if !doorIs(t, l, keepRoom(t, l, "herb_nook")) {
		t.Error("herb_nook's door is not open after loading")
	}
}
