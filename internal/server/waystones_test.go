package server

import (
	"bytes"
	"math"
	"slices"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/meadow"
	"github.com/TysonLabs/emberkeep/internal/mountain"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// putWarp stands a keeper at a place and forgets what they heard.
func putWarp(s *Server, c *client, at [3]float64) *player {
	p := s.at(c.who)
	p.pos, p.prev, p.settling, p.loadsUntil = at, at, false, 0
	s.Events(c.who)
	return p
}

// warpAnswer asks for a Warp and gives the note, or -1 for none.
func warpAnswer(s *Server, c *client, r proto.Warp) int {
	s.Events(c.who)
	s.Handle(c.who, r)
	for _, e := range s.Events(c.who) {
		if n, ok := e.(proto.WarpNote); ok {
			return n.Note
		}
	}
	return -1
}

// Coming near lights a waystone for everyone, once, and it is saved.
func TestAWaystoneIsLitForAll(t *testing.T) {
	t.Parallel()
	s := homeZonesServer(t, 7, 2)
	ann, bob := join(t, s, "Ann"), join(t, s, "Bob")
	w, ok := s.waystone(meadow.ZoneID)
	if !ok {
		t.Fatal("the meadow has no waystone")
	}
	if n := warpAnswer(s, ann, proto.Warp{Waystone: meadow.ZoneID}); n != proto.WarpUnlit {
		t.Errorf("an unlit one answers %d", n)
	}
	putWarp(s, ann, w.Pos)
	s.Events(bob.who)
	s.dirty = false
	s.Tick(0.05)
	if !s.Changed() {
		t.Error("nothing to save")
	}
	heard := 0
	for _, e := range s.Events(bob.who) {
		if e, ok := e.(proto.Waystones); ok {
			heard++
			if e.New != meadow.ZoneID || e.Who != ann.who || !slices.Contains(e.Lit, meadow.ZoneID) {
				t.Errorf("Bob heard %+v", e)
			}
		}
	}
	if heard != 1 {
		t.Errorf("Bob heard of it %d times", heard)
	}
	s.dirty = false
	s.Tick(0.05)
	if slices.ContainsFunc(s.Events(bob.who), func(e proto.Event) bool { _, ok := e.(proto.Waystones); return ok }) {
		t.Error("it was lit twice")
	}
	var file bytes.Buffer
	if _, err := s.Snapshot().WriteTo(&file); err != nil {
		t.Fatal(err)
	}
	back, err := Load(&file, 0)
	if err != nil {
		t.Fatal(err)
	}
	if !back.lit(meadow.ZoneID) || back.lit(mountain.ZoneID) {
		t.Errorf("loaded with %v lit", back.waystones)
	}
}

// Travel puts each keeper on free ground by the waystone, and two never in
// one place.
func TestWarpingToEachWaystone(t *testing.T) {
	t.Parallel()
	s := homeZonesServer(t, 7, 2)
	ann, bob := join(t, s, "Ann"), join(t, s, "Bob")
	for _, w := range s.land.Waystones() {
		if w.Zone != "" {
			s.waystones = append(slices.Clone(s.waystones), w.Zone)
		}
	}
	for _, w := range s.land.Waystones() {
		for _, c := range []*client{ann, bob} {
			if n := warpAnswer(s, c, proto.Warp{Waystone: w.Zone}); n >= 0 {
				t.Fatalf("%q answers %d", w.Zone, n)
			}
			p := s.at(c.who)
			if flat(p.pos, w.Arrive) > 3 || !s.freeAt(p, p.pos) || !p.settling || p.safeUntil <= s.now {
				t.Errorf("%q: arrived at %v, not by %v", w.Zone, p.pos, w.Arrive)
			}
		}
		for _, of := range homeZones(s) {
			for _, pk := range of {
				if pk.fights(w.Arrive) {
					t.Errorf("%q: the creatures of %s reach one who arrives", w.Zone, pk.ID)
				}
			}
		}
	}
	// What was heard on the way there is not heeded after.
	s.Handle(ann.who, proto.Moved{Pos: s.land.Waystones()[0].Pos})
	if flat(s.at(ann.who).pos, s.land.Waystones()[0].Pos) < 20 {
		t.Error("an old place took Ann back")
	}
}

// A keeper whose first word after a warp comes from too far off, after a slow
// frame and a roll, is heeded again once their safe time is over.
func TestAKeeperIsHeededAgainAfterAWarp(t *testing.T) {
	t.Parallel()
	s := homeZonesServer(t, 7, 1)
	ann := join(t, s, "Ann")
	if n := warpAnswer(s, ann, proto.Warp{}); n >= 0 {
		t.Fatalf("the warp answers %d", n)
	}
	p := s.at(ann.who)
	away := p.pos
	away[0] += settleReach + 1
	s.Handle(ann.who, proto.Moved{Pos: away})
	if p.pos == away {
		t.Fatal("a far Moved was heeded at once")
	}
	for end := p.safeUntil + 0.2; s.now < end; {
		s.Tick(0.05)
	}
	s.Handle(ann.who, proto.Moved{Pos: away})
	if p.pos != away {
		t.Errorf("the server still has them at %v, not %v", p.pos, away)
	}
}

func TestWarpIsRefused(t *testing.T) {
	t.Parallel()
	s := homeZonesServer(t, 7, 2)
	ann, bob := join(t, s, "Ann"), join(t, s, "Bob")
	home := s.land.Waystones()[0]
	p := putWarp(s, ann, s.at(ann.who).pos)
	was := p.pos
	foe := &thing{in: proto.Land, pos: [3]float64{was[0] + 3, was[1], was[2]}, brain: &brain{target: p}}
	for name, c := range map[string]struct {
		set, undo func()
		ask       proto.Warp
		note      int
	}{
		"a friend":            {func() {}, func() {}, proto.Warp{Who: bob.who}, proto.WarpNobody},
		"nobody":              {func() {}, func() {}, proto.Warp{Who: -1 << 40}, proto.WarpNobody},
		"no such zone":        {func() {}, func() {}, proto.Warp{Waystone: "nowhere"}, proto.WarpUnlit},
		"a zone not here":     {func() { s.waystones = []string{"nowhere"} }, func() { s.waystones = nil }, proto.Warp{Waystone: "nowhere"}, proto.WarpNoPlace},
		"a creature after":    {func() { s.things = append(s.things, foe) }, func() { s.things = s.things[:len(s.things)-1] }, proto.Warp{}, proto.WarpDanger},
		"down":                {func() { p.down = true }, func() { p.down = false }, proto.Warp{}, proto.WarpDanger},
		"the grounds":         {func() { p.in = proto.Grounds }, func() { p.in = proto.Land }, proto.Warp{}, proto.WarpNoPlace},
		"a workshop":          {func() { p.in = workshopIn(p.number) }, func() { p.in = proto.Land }, proto.Warp{}, proto.WarpNoPlace},
		"a dungeon":           {func() { p.in = dungeonIn(1) }, func() { p.in = proto.Land }, proto.Warp{}, proto.WarpNoPlace},
		"a blow of their own": {func() { p.blows = make([]blow, 1) }, func() { p.blows = nil }, proto.Warp{}, proto.WarpDanger},
	} {
		c.set()
		s.dirty = false
		if n := warpAnswer(s, ann, c.ask); n != c.note || p.pos != was || s.Changed() {
			t.Errorf("%s: answered %d, not %d, at %v", name, n, c.note, p.pos)
		}
		c.undo()
	}
	// A creature where one would arrive: beside it, not in it.
	s.things = append(s.things, &thing{in: proto.Land, pos: home.Arrive, girth: 1})
	if n := warpAnswer(s, ann, proto.Warp{}); n >= 0 || flat(p.pos, home.Arrive) < 3 {
		t.Errorf("answered %d, at %v", n, p.pos)
	}
}

func TestWarpDuringQuestFight(t *testing.T) {
	t.Parallel()
	s, all := fightOnStep(t, "until_a_spoon", "warm_beds", "Ann", "Bob")
	ann, bob := all[0], all[1]
	ann.read()
	bob.read()
	pass(s, 0.2) // both join before Ann steps back
	away := ann.p().pos
	away[0] += 15
	ann.walk(away)
	p := ann.p()
	for range 600 {
		s.Tick(0.05)
		if r := s.questFightOf(p); r != nil && len(r.foes) > 0 && !slices.ContainsFunc(r.foes, func(f *thing) bool { return f.brain.target == p }) {
			was := p.pos
			if n := warpAnswer(s, &client{who: ann.who}, proto.Warp{}); n != proto.WarpDanger || p.pos != was {
				t.Fatalf("active quest fight answered %d, moved from %v to %v", n, was, p.pos)
			}
			return
		}
	}
	t.Fatal("no active quest fight without a foe targeting Ann")
}

func TestWarpAvoidsRaisedPillar(t *testing.T) {
	t.Parallel()
	s := homeZonesServer(t, 7, 2)
	ann, bob := join(t, s, "Ann"), join(t, s, "Bob")
	at := s.land.Waystones()[0].Arrive
	k := combat.Of(progress.StoneWand).Pick(upYouGo)
	s.raiseSolid(s.at(bob.who), blow{skill: k, n: upYouGo, family: progress.StoneWand, point: at, lands: s.now})
	if n := warpAnswer(s, ann, proto.Warp{}); n >= 0 || flat(s.at(ann.who).pos, at) < k.Raise.Radius+0.5 {
		t.Fatalf("warp answered %d, arrived at %v by pillar at %v", n, s.at(ann.who).pos, at)
	}
}

// No pack fights at a waystone within its leash, and it does one step off the
// quiet ground there.
func TestAWaystoneIsQuietGround(t *testing.T) {
	t.Parallel()
	s := homeZonesServer(t, 7, 2)
	near := 0
	for _, w := range s.land.Waystones() {
		for _, pk := range s.packs.pockets {
			if !pk.holds(w.Arrive, pk.zone.tune.Leash) {
				continue
			}
			near++
			if pk.fights(w.Arrive) || pk.fights(w.Pos) {
				t.Errorf("%s fights by the waystone of %q", pk.ID, w.Zone)
			}
			way := [2]float64{pk.X - w.Arrive[0], pk.Z - w.Arrive[2]}
			far := math.Hypot(way[0], way[1])
			at := func(d float64) [3]float64 {
				p := w.Arrive
				p[0] += way[0] / far * d
				p[2] += way[1] / far * d
				p[1] = float64(s.land.Ground(int(math.Floor(p[0])), int(math.Floor(p[2]))))
				return p
			}
			if off := at(waystoneQuiet + 0.5); s.wild(int(math.Floor(off[0])), int(math.Floor(off[2]))) && pk.holds(off, pk.zone.tune.Leash) && !pk.fights(off) {
				t.Errorf("%s does not fight off the quiet ground of %q", pk.ID, w.Zone)
			}
		}
	}
	if near == 0 {
		t.Fatal("no pack is near a waystone")
	}
}
