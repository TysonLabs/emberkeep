package server

import (
	"math"
	"slices"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/encounter"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// The Hearth-Bubble (bubble.go, #609): who is knocked out on the open land
// stays there, is helped up in 2 s or gets up alone after 12, and never gets
// up where the creatures that felled them are.

// safeBy gives safe ground near a site, out of its creatures' reach.
func safeBy(t *testing.T, s *Server, pk *pocket) [3]float64 {
	t.Helper()
	for away := pk.zone.tune.Leash + 1; away < pk.zone.tune.Leash+20; away++ {
		if at := offEdge(s, pk, away); s.safeGround(at) {
			return at
		}
	}
	t.Fatal("no safe ground by the site")
	return [3]float64{}
}

// bubbleSite is a bog with one awake pack and keepers who are never hurt.
func bubbleSite(t *testing.T, names ...string) (*Server, *pocket, []*client) {
	t.Helper()
	s := bogServer(t, max(1, len(names)), encounter.Pocket)
	pk := s.packs.pockets[0]
	var cs []*client
	for _, n := range names {
		c := join(t, s, n)
		s.at(c.who).safeUntil = 1e9
		cs = append(cs, c)
	}
	approach(t, s, cs[0], pk)
	return s, pk, cs
}

func TestTheBubblesTimes(t *testing.T) {
	t.Parallel()
	s := &Server{}
	if r := s.wardRules(); r.Revive != 2 || r.Bubble != 12 {
		t.Errorf("a friend helps for %v s and a bubble opens after %v s, want 2 and 12", r.Revive, r.Bubble)
	}
	if got := s.reviveTime(&run{kw: &keepWard{}}); got != 2 {
		t.Errorf("on the open land a friend helps for %v s, want 2", got)
	}
	// Dungeons keep theirs (#609). Sparring has no help at all.
	if got := s.reviveTime(&run{}); got != 3 {
		t.Errorf("in a dungeon a friend helps for %v s, want 3", got)
	}
}

// With the pack beaten a lone keeper gets up where they fell, whole, after
// 12 s and not before, and their game is told when from the start.
func TestALoneKeeperGetsUpWhereTheyFell(t *testing.T) {
	t.Parallel()
	s, pk, cs := bubbleSite(t, "Ann")
	clearOut(s, pk)
	stepTo(s, cs[0], safeBy(t, s, pk))
	pass(s, 0.1)
	p := s.at(cs[0].who)
	s.Events(p.number)
	s.knockDown(p, s.now)
	fell, at := p.pos, s.now
	if d := events[proto.Downed](s, p.number); len(d) != 1 || d[0] != (proto.Downed{Who: p.number, At: at, UpAt: at + 12}) {
		t.Fatalf("Ann was told %+v, want that her bubble opens at %v", d, at+12)
	}
	pass(s, 11.8)
	if !p.down || p.pos != fell {
		t.Fatalf("before her time Ann is down %v at %v, she fell at %v", p.down, p.pos, fell)
	}
	s.Events(p.number)
	pass(s, 0.4)
	if p.down || p.pos != fell || p.health != p.most() || !(p.safeUntil > s.now) {
		t.Fatalf("after 12 s Ann is down %v at %v (fell at %v) with %d of %d health, safe until %v", p.down, p.pos, fell, p.health, p.most(), p.safeUntil)
	}
	all := s.Events(p.number)
	if u := eventsOf[proto.Up](all); len(u) != 1 || u[0].Pos != fell || u[0].Who != p.number {
		t.Errorf("Ann was told %+v", u)
	}
	for _, w := range eventsOf[proto.WardState](all) {
		if w.Home {
			t.Error("Ann got up where she fell and was told she woke by the hearth")
		}
	}
}

// Where a keeper fell is no place to get up amid a pack, in water or in the
// air: they get up on the last safe ground they stood on, and stay up.
func TestABubbleOpensOnSafeGround(t *testing.T) {
	t.Parallel()
	for _, where := range []string{"pack", "water", "air"} {
		t.Run(where, func(t *testing.T) {
			t.Parallel()
			s, pk, cs := bubbleSite(t, "Ann")
			p, safe := s.at(cs[0].who), safeBy(t, s, pk)
			stepTo(s, cs[0], safe)
			pass(s, 0.1)
			if p.safeSpot == nil || *p.safeSpot != safe {
				t.Fatalf("the last safe ground is %v, Ann stands at %v", p.safeSpot, safe)
			}
			at := offEdge(s, pk, -1)
			if where != "pack" {
				clearOut(s, pk)
			}
			switch where {
			case "water":
				// A tub, or it runs down to the safe ground.
				x, y, z := int(math.Floor(at[0])), int(at[1]), int(math.Floor(at[2]))
				for dx := -1; dx <= 1; dx++ {
					for dz := -1; dz <= 1; dz++ {
						for dy := range 2 {
							s.world.Set(x+dx, y+dy, z+dz, world.Stone)
						}
					}
				}
				s.world.Set(x, y, z, world.Water)
				s.world.Set(x, y+1, z, world.Water)
			case "air":
				at[1] += 6
			}
			stepTo(s, cs[0], at)
			pass(s, 0.05)
			if *p.safeSpot != safe {
				t.Fatalf("%v counts as safe ground", at)
			}
			s.knockDown(p, s.now)
			s.Snapshot() // an autosave while she is down
			pass(s, 12.2)
			if p.down || p.pos != safe {
				t.Fatalf("Ann is down %v at %v, want up at %v", p.down, p.pos, safe)
			}
			if !s.Changed() {
				t.Error("Ann got up elsewhere and the world says nothing changed")
			}
			// A Moved from where she fell, sent before her game heard Up.
			s.Handle(p.number, proto.Moved{Pos: at})
			if p.pos != safe {
				t.Error("a late Moved put Ann back where she fell")
			}
			// She does nothing for a while: nobody comes and fells her again.
			s.Events(p.number)
			for range 20 {
				pass(s, 1)
				s.Events(p.number)
			}
			if p.down || p.health != p.most() {
				t.Errorf("20 s later Ann is down %v with %d of %d health", p.down, p.health, p.most())
			}
		})
	}
}

// Ground that was safe and is not any more is not used: with no other known
// the keeper gets up in the Hearthyard.
func TestABubbleOpensByTheHearthWithNoSafeGround(t *testing.T) {
	t.Parallel()
	s, pk, cs := bubbleSite(t, "Ann")
	p := s.at(cs[0].who)
	at := offEdge(s, pk, -1)
	stepTo(s, cs[0], at)
	pass(s, 0.05)
	p.safeSpot = &at // from before the pack came
	s.knockDown(p, s.now)
	s.Events(p.number)
	pass(s, 12.2)
	x, z, ok := s.land.KeepLanding()
	if !ok {
		t.Fatal("the test's land has no Keep")
	}
	if p.down || p.pos[0] != x || p.pos[2] != z || s.inRun(p) {
		t.Fatalf("Ann is down %v at %v, in the run %v; want up in the Hearthyard", p.down, p.pos, s.inRun(p))
	}
	up, home := false, false
	for _, e := range s.Events(p.number) {
		switch e := e.(type) {
		case proto.Up:
			up = up || e.Pos == p.pos
		case proto.WardState:
			home = home || up && e.Home // after Up: "You woke by the hearth"
		}
	}
	if !up || !home {
		t.Errorf("Ann was told she is up %v, by the hearth %v", up, home)
	}
}

// A friend who stands by for 2 s helps a keeper up amid the pack, where they
// fell, and holds the bubble's own time meanwhile.
func TestAFriendOpensABubble(t *testing.T) {
	t.Parallel()
	s, pk, cs := bubbleSite(t, "Ann", "Bob")
	stepTo(s, cs[0], offEdge(s, pk, -1))
	stepTo(s, cs[1], offEdge(s, pk, 6))
	pass(s, 0.05)
	p := s.at(cs[0].who)
	s.knockDown(p, s.now)
	fell := p.pos
	pass(s, 11)
	stepTo(s, cs[1], offEdge(s, pk, 0))
	pass(s, 1.8) // past the 12 s
	if !p.down || !p.helped {
		t.Fatalf("with Bob beside her for 1.8 s Ann is down %v, helped %v", p.down, p.helped)
	}
	pass(s, 0.4)
	if p.down || p.pos != fell || p.health != min(s.revive().Health, p.most()) || !(p.safeUntil > s.now) {
		t.Errorf("helped for 2 s Ann is down %v at %v (fell at %v) with %d health", p.down, p.pos, fell, p.health)
	}
}

// When everyone at a site is down their bubbles open together, with the
// first; a time that was told is told anew when it changes.
func TestAllDownGetUpTogetherOnTheLand(t *testing.T) {
	t.Parallel()
	s, pk, cs := bubbleSite(t, "Ann", "Bob", "Cat")
	safe := safeBy(t, s, pk)
	ps := []*player{}
	for i, c := range cs {
		stepTo(s, c, safe)
		pass(s, 0.05)
		stepTo(s, c, offEdge(s, pk, -1+4*float64(i)))
		ps = append(ps, s.at(c.who))
	}
	pass(s, 0.05)
	start := s.now
	s.knockDown(ps[0], s.now)
	pass(s, 3)
	s.knockDown(ps[1], s.now)
	if got := ps[1].bubbleUntil - s.now; math.Abs(got-12) > 1e-9 {
		t.Fatalf("with Cat up Bob waits %v s, want 12 of his own", got)
	}
	for _, c := range cs {
		s.Events(c.who)
	}
	pass(s, 3)
	s.knockDown(ps[2], s.now)
	pass(s, 0.05)
	for _, p := range ps {
		if math.Abs(p.bubbleUntil-(start+12)) > 1e-9 {
			t.Errorf("all down, %s's bubble opens %v s after the first fall, want 12", p.name, p.bubbleUntil-start)
		}
	}
	if d := events[proto.Downed](s, cs[1].who); !slices.Contains(d, proto.Downed{Who: cs[1].who, At: ps[1].downAt, UpAt: ps[1].bubbleUntil}) {
		t.Errorf("Bob was told %+v, not his new time", d)
	}
	pass(s, start+12-s.now-0.1)
	if !ps[0].down || !ps[1].down || !ps[2].down {
		t.Fatal("someone is up before the time")
	}
	pass(s, 0.2)
	for _, p := range ps {
		if p.down || p.pos != safe {
			t.Errorf("%s is down %v at %v, want up at %v", p.name, p.down, p.pos, safe)
		}
	}
}

// While the Old Keeper is on his way, a bubble waits for him.
func TestTheOldKeeperHoldsABubble(t *testing.T) {
	t.Parallel()
	s, pk, cs := bubbleSite(t, "Ann")
	stepTo(s, cs[0], offEdge(s, pk, -1))
	pass(s, 0.05)
	p := s.at(cs[0].who)
	s.knockDown(p, s.now)
	p.bubbleHeld = s.now + 14
	pass(s, 13)
	if !p.down {
		t.Fatal("the bubble opened while it was held")
	}
	pass(s, 1.2)
	if p.down {
		t.Error("the bubble did not open once it was let go")
	}
}

func TestAllDownKeepFirstBubbleTimeAfterDisconnect(t *testing.T) {
	t.Parallel()
	s, pk, cs := bubbleSite(t, "Ann", "Bob", "Cat")
	stepTo(s, cs[0], offEdge(s, pk, -1))
	stepTo(s, cs[1], offEdge(s, pk, 5))
	pass(s, 0.1)
	ann, bob, cat := s.at(cs[0].who), s.at(cs[1].who), s.at(cs[2].who)
	s.knockDown(ann, s.now)
	pass(s, 3)
	s.knockDown(bob, s.now)
	want := ann.bubbleUntil
	if bob.bubbleUntil != want {
		t.Fatal("Bob did not share Ann's deadline")
	}
	s.Leave(ann.number)
	stepTo(s, cs[2], offEdge(s, pk, -1))
	pass(s, 1)
	s.Events(cat.number)
	s.knockDown(cat, s.now)
	if d := events[proto.Downed](s, cat.number); len(d) != 1 || d[0].UpAt != want {
		t.Fatalf("Cat heard %+v, want Bob's opening time %v", d, want)
	}
	pass(s, want-s.now+0.1)
	if bob.down || cat.down {
		t.Fatal("Bob and Cat did not get up together")
	}
}

func TestBubbleSkipsGroundBuiltOver(t *testing.T) {
	t.Parallel()
	s, pk, cs := bubbleSite(t, "Ann", "Bob")
	p := s.at(cs[0].who)
	cell := own(s, cs[1].who)
	safe := [3]float64{float64(cell[0]) + 0.5, float64(cell[1]), float64(cell[2]) + 0.5}
	stepTo(s, cs[0], safe)
	pass(s, 0.1)
	stepTo(s, cs[0], offEdge(s, pk, -1))
	pass(s, 0.1)
	if p.safeSpot == nil || *p.safeSpot != safe {
		t.Fatal("Ann did not remember the spot on Bob's plot")
	}
	s.knockDown(p, s.now)
	if s.Handle(cs[1].who, proto.Place{Cell: cell, Size: 1, Block: world.Brick}) != 1 {
		t.Fatal("Bob could not build on his plot")
	}
	pass(s, 12.2)
	if p.down || p.pos == safe {
		t.Fatalf("Ann down %v at %v after a block filled the remembered spot", p.down, p.pos)
	}
}

func TestBubbleEndsAcrossWardWatchBoundary(t *testing.T) {
	t.Parallel()
	for _, helped := range []bool{false, true} {
		s := wardServer(t, 3)
		ann, bob, cat := join(t, s, "Ann"), join(t, s, "Bob"), join(t, s, "Cat")
		garden, middle := wardNamed(t, s, "Garden Ward"), wardNamed(t, s, "Middle Ward")
		stepTo(s, ann, wardSpot(t, s, garden, true, 3, 40, 15))
		stepTo(s, bob, middle.slots[4].at)
		p, q := s.at(ann.who), s.at(bob.who)
		p.safeUntil, q.safeUntil = 1e9, 1e9
		pass(s, 0.1)
		if q.inWard != middle || !slices.Contains(garden.watch, q) {
			t.Fatal("Bob is not watching the Garden from the Middle Ward")
		}
		s.Events(bob.who)
		s.knockDown(p, s.now)
		if len(events[proto.Downed](s, bob.who)) == 0 {
			t.Fatal("Bob missed Ann's fall")
		}
		stepTo(s, bob, middle.slots[0].at)
		pass(s, 0.1) // out of the Garden's reach before she is up
		if helped {
			s.at(cat.who).safeUntil = 1e9
			stepTo(s, cat, p.pos)
			pass(s, 2.2)
		} else {
			pass(s, 12.2)
		}
		if q.inWard != middle || slices.Contains(garden.watch, q) {
			t.Fatal("Bob did not leave watch range within the Middle Ward")
		}
		if len(events[proto.Up](s, bob.who)) == 0 {
			t.Fatalf("helped %v: Bob saw Ann fall but never saw her get up", helped)
		}
	}
}
