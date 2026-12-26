package server

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/creature"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// friendStage gives Ann and Bo in one party and Cy in none. Ann is at home,
// and Bo in the middle of a level floor of stone high over the ground.
func friendStage(t *testing.T) (s *Server, ann, bo, cy *client, floor [3]float64) {
	t.Helper()
	s = homeZonesServer(t, 7, 3)
	ann, bo, cy = join(t, s, "Ann"), join(t, s, "Bo"), join(t, s, "Cy")
	home := homeStand(s)
	floor = [3]float64{home[0] + 24, home[1] + 30, home[2]}
	level(s, floor, 14, world.Stone)
	s.Handle(ann.who, proto.PartyAct{Act: proto.PartyInvite, Who: bo.who})
	s.Handle(bo.who, proto.PartyAct{Act: proto.PartyJoin, Who: ann.who})
	putWarp(s, ann, home)
	putWarp(s, bo, floor)
	return s, ann, bo, cy, floor
}

// level lays a floor whose top is at a place, so far out to each side, with
// air over it.
func level(s *Server, at [3]float64, out int, of world.BlockID) {
	x0, y0, z0 := int(math.Floor(at[0])), int(at[1]), int(math.Floor(at[2]))
	for x := x0 - out; x <= x0+out; x++ {
		for z := z0 - out; z <= z0+out; z++ {
			s.world.Set(x, y0-1, z, of)
			for y := y0; y < y0+16; y++ {
				s.world.Set(x, y, z, world.Air)
			}
		}
	}
}

// block fills the cells from one offset of a place to another.
func block(s *Server, at [3]float64, from, to [3]int, of world.BlockID) {
	x0, y0, z0 := int(math.Floor(at[0])), int(at[1]), int(math.Floor(at[2]))
	for x := from[0]; x <= to[0]; x++ {
		for y := from[1]; y <= to[1]; y++ {
			for z := from[2]; z <= to[2]; z++ {
				s.world.Set(x0+x, y0+y, z0+z, of)
			}
		}
	}
}

func TestWarpToAFriend(t *testing.T) {
	t.Parallel()
	s, ann, bo, _, floor := friendStage(t)
	p, f := s.at(ann.who), s.at(bo.who)
	s.Events(bo.who)
	s.dirty = false
	if n := warpAnswer(s, ann, proto.Warp{Who: bo.who}); n >= 0 {
		t.Fatalf("answered %d", n)
	}
	d := flat(p.pos, floor)
	if d < 1.5 || d > 3 || p.pos[1] != floor[1] || !s.freeAt(p, p.pos) || !p.settling || p.safeUntil <= s.now || !s.Changed() {
		t.Errorf("Ann is at %v, %.1f from Bo at %v; changed %v", p.pos, d, floor, s.Changed())
	}
	if want := math.Atan2(floor[2]-p.pos[2], floor[0]-p.pos[0]); p.yaw != want {
		t.Errorf("Ann faces %v, Bo is at %v", p.yaw, want)
	}
	if u := events[proto.Up](s, bo.who); len(u) != 1 || u[0].Who != ann.who || u[0].Pos != p.pos {
		t.Errorf("Bo was told %+v", u)
	}
	// Each to the other, in one moment: they stay apart, on the same floor.
	putWarp(s, ann, homeStand(s))
	s.Handle(ann.who, proto.Warp{Who: bo.who})
	s.Handle(bo.who, proto.Warp{Who: ann.who})
	if d := flat(p.pos, f.pos); d < 1.5 || d > 6 || !s.freeAt(p, p.pos) || !s.freeAt(f, f.pos) {
		t.Errorf("they are at %v and %v", p.pos, f.pos)
	}
}

func TestWarpToAFriendIsRefused(t *testing.T) {
	t.Parallel()
	s, ann, bo, cy, _ := friendStage(t)
	p, f := s.at(ann.who), s.at(bo.who)
	was := p.pos
	in := func(q *player, at int) (func(), func()) {
		return func() { q.in = at }, func() { q.in = proto.Land }
	}
	none := func() {}
	type ask struct {
		set, undo func()
		who, note int
	}
	cases := map[string]ask{
		"herself":     {none, none, ann.who, proto.WarpNobody},
		"a stranger":  {none, none, cy.who, proto.WarpNobody},
		"nobody":      {none, none, 99, proto.WarpNobody},
		"below zero":  {none, none, math.MinInt, proto.WarpNobody},
		"a huge one":  {none, none, math.MaxInt, proto.WarpNobody},
		"she is down": {func() { p.down = true }, func() { p.down = false }, bo.who, proto.WarpDanger},
		"she fights":  {func() { p.blows = make([]blow, 1) }, func() { p.blows = nil }, bo.who, proto.WarpDanger},
		"friend left": {func() { f.here = false }, func() { f.here = true }, bo.who, proto.WarpNobody},
		"no floor":    {func() { f.pos[1] += 60 }, func() { f.pos[1] -= 60 }, bo.who, proto.WarpNoPlace},
		"creature far": {func() {
			s.things = append(s.things, &thing{in: proto.Land, pos: [3]float64{was[0] + 3, was[1], was[2]}, brain: &brain{target: p}})
		}, func() { s.things = s.things[:len(s.things)-1] }, bo.who, proto.WarpDanger},
	}
	for name, at := range map[string]int{"dungeon": dungeonIn(1), "workshop": workshopIn(2), "grounds": proto.Grounds} {
		set, undo := in(f, at)
		cases["friend in the "+name] = ask{set, undo, bo.who, proto.WarpNoPlace}
		set, undo = in(p, at)
		cases["she is in the "+name] = ask{set, undo, bo.who, proto.WarpNoPlace}
	}
	for name, c := range cases {
		c.set()
		s.dirty = false
		if n := warpAnswer(s, ann, proto.Warp{Who: c.who}); n != c.note || p.pos != was || s.Changed() {
			t.Errorf("%s: answered %d, not %d, at %v", name, n, c.note, p.pos)
		}
		c.undo()
	}
	if n := warpAnswer(s, ann, proto.Warp{Who: bo.who}); n >= 0 {
		t.Errorf("with nothing in the way it answers %d", n)
	}
}

// Wherever a friend is, one arrives on firm, dry, free ground in sight of
// them, or not at all.
func TestWarpToAFriendInAnyPlace(t *testing.T) {
	t.Parallel()
	s, ann, bo, _, floor := friendStage(t)
	p, f := s.at(ann.who), s.at(bo.who)
	up := func(d float64) [3]float64 { return [3]float64{floor[0], floor[1] + d, floor[2]} }
	for _, c := range []struct {
		name  string
		build func()
		at    [3]float64
		ok    func(at [3]float64) bool // nil when there is no place
	}{
		{"in the air", func() {}, up(6), func(at [3]float64) bool { return at[1] == floor[1] }},
		{"on a pole", func() { block(s, floor, [3]int{0, 0, 0}, [3]int{0, 3, 0}, world.Stone) }, up(4),
			func(at [3]float64) bool { return at[1] == floor[1] }},
		{"in a pool", func() { block(s, floor, [3]int{-2, -1, -2}, [3]int{2, -1, 2}, world.Water) }, up(-0.5),
			func(at [3]float64) bool { return flat(at, floor) >= 2.5 && at[1] == floor[1] }},
		{"in a small room", func() {
			block(s, floor, [3]int{-3, 0, -3}, [3]int{3, 3, 3}, world.Stone)
			block(s, floor, [3]int{-2, 0, -2}, [3]int{2, 2, 2}, world.Air)
		}, floor, func(at [3]float64) bool {
			return math.Abs(at[0]-floor[0]) < 3 && math.Abs(at[2]-floor[2]) < 3 && at[1] == floor[1]
		}},
		{"in a closet", func() {
			block(s, floor, [3]int{-1, 0, -1}, [3]int{1, 2, 1}, world.Stone)
			block(s, floor, [3]int{0, 0, 0}, [3]int{0, 1, 0}, world.Air)
		}, floor, nil},
		{"by a wall", func() { block(s, floor, [3]int{-1, 0, -14}, [3]int{-1, 9, 14}, world.Stone) }, floor,
			func(at [3]float64) bool { return at[0] > floor[0]-1 }},
	} {
		level(s, floor, 14, world.Stone)
		c.build()
		f.safeSpot = nil
		putWarp(s, bo, c.at)
		was := putWarp(s, ann, homeStand(s)).pos
		n := warpAnswer(s, ann, proto.Warp{Who: bo.who})
		switch {
		case c.ok == nil:
			if n != proto.WarpNoPlace || p.pos != was {
				t.Errorf("%s: answered %d, Ann is at %v", c.name, n, p.pos)
			}
		case n >= 0 || !c.ok(p.pos) || !s.firm(p.pos) || !s.freeAt(p, p.pos):
			t.Errorf("%s: answered %d, Ann is at %v, Bo at %v", c.name, n, p.pos, c.at)
		}
	}
	// Far out over nothing she comes to the last safe ground they stood on.
	level(s, floor, 14, world.Stone)
	safe := floor
	f.safeSpot = &safe
	putWarp(s, bo, [3]float64{floor[0], floor[1] + 12, floor[2] + 10})
	putWarp(s, ann, homeStand(s))
	if n := warpAnswer(s, ann, proto.Warp{Who: bo.who}); n >= 0 || flat(p.pos, safe) > 8 || p.pos[1] != safe[1] {
		t.Errorf("by the last safe ground: answered %d, Ann is at %v", n, p.pos)
	}
}

// A friend who is down amid a fight can be reached, but nobody arrives in a
// creature or on ground that is about to be hit.
func TestWarpToAFriendInAFight(t *testing.T) {
	t.Parallel()
	s, ann, bo, _, floor := friendStage(t)
	p, f := s.at(ann.who), s.at(bo.who)
	f.down = true
	foe := &thing{in: proto.Land, pos: [3]float64{floor[0] + 2, floor[1], floor[2]}, girth: 1}
	foe.brain = &brain{land: s.world, target: f, attack: &creature.Attack{}, area: combat.Area{Form: combat.Strip, At: [3]float64{floor[0] - 1, floor[1], floor[2]}, Length: 30, Width: 40}}
	s.things = append(s.things, foe)
	if n := warpAnswer(s, ann, proto.Warp{Who: bo.who}); n >= 0 {
		t.Fatalf("answered %d", n)
	}
	if foe.brain.inside(p.pos, 0) || p.pos[0] > floor[0]-2 || !s.freeAt(p, p.pos) {
		t.Errorf("Ann is at %v by the mark from %v", p.pos, foe.brain.area.At)
	}
	// With the mark all round there is no place.
	foe.brain.area = combat.Area{Form: combat.Circle, At: floor, Radius: 12}
	was := putWarp(s, ann, homeStand(s)).pos
	if n := warpAnswer(s, ann, proto.Warp{Who: bo.who}); n != proto.WarpNoPlace || p.pos != was {
		t.Errorf("amid the mark: answered %d, Ann is at %v", n, p.pos)
	}
}
