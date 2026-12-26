package server

import (
	"math"
	"slices"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/arenas"
	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/creature"
	"github.com/TysonLabs/emberkeep/internal/dungeon"
	"github.com/TysonLabs/emberkeep/internal/encounter"
	"github.com/TysonLabs/emberkeep/internal/fluidity"
	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The arenas of bosses (arena.go, #670).

// arenaFight is a bog's boss with its fight begun by the first keeper, and
// nobody ever hurt by him. The others stand outside its edge.
func arenaFight(t *testing.T, names ...string) (*Server, *arena, *thing, []*client) {
	t.Helper()
	s, pk, boss, cs := scaleFight(t, names...)
	for i, c := range cs[1:] {
		stepTo(s, c, offEdge(s, pk, 4+2*float64(i)))
	}
	pass(s, 0.1)
	if !pk.arena.shut() || !slices.Equal(pk.arena.inside, []*player{s.at(cs[0].who)}) {
		t.Fatalf("the arena: shut %v with %d inside", pk.arena.shut(), len(pk.arena.inside))
	}
	return s, pk.arena, boss, cs
}

// walkTo is a keeper's game saying they moved: the edge holds what it says.
func walkTo(s *Server, c *client, to [3]float64) [3]float64 {
	s.Handle(c.who, proto.Moved{Pos: to})
	return s.at(c.who).pos
}

func last[T proto.Event](events []proto.Event) (e T, ok bool) {
	all := eventsOf[T](events)
	if len(all) == 0 {
		return e, false
	}
	return all[len(all)-1], true
}

// Nobody in the fight walks out, a friend walks in, and both games are told.
func TestAShutArenaLetsKeepersInAndNotOut(t *testing.T) {
	t.Parallel()
	s, a, boss, cs := arenaFight(t, "Ann", "Bob")
	ann, bob := cs[0], cs[1]
	pk := a.pocket
	if at := walkTo(s, ann, offEdge(s, pk, 3)); !a.edge.Holds(at[0], at[2], 0) {
		t.Errorf("Ann walked out to %v", at)
	}
	e, ok := last[proto.Arena](s.Events(bob.who))
	if !ok || e.Boss != boss.id || e.Radius != pk.Radius || e.Until != 0 || !slices.Equal(e.Inside, []int{ann.who}) {
		t.Errorf("Bob outside is told %+v", e)
	}
	in := offEdge(s, pk, -2)
	if at := walkTo(s, bob, in); at != in {
		t.Fatalf("Bob is kept out at %v", at)
	}
	pass(s, 0.05)
	if e, _ := last[proto.Arena](s.Events(ann.who)); !slices.Equal(e.Inside, []int{ann.who, bob.who}) {
		t.Errorf("with Bob in, Ann is told of %v", e.Inside)
	}
	bar, ok := last[proto.Boss](s.Events(bob.who))
	if !ok || bar.ID != boss.id || bar.Health != boss.health || bar.Phase != proto.PhaseWhole {
		t.Errorf("Bob's bar: %+v", bar)
	}
	if at := walkTo(s, bob, offEdge(s, pk, 3)); !a.edge.Holds(at[0], at[2], 0) {
		t.Errorf("Bob walked out again, to %v", at)
	}
}

// Someone who comes into the world is told of a shut arena.
func TestALatecomerIsToldOfAShutArena(t *testing.T) {
	t.Parallel()
	s, _, boss, cs := scaleFight(t, "Ann", "Bob")
	s.Leave(cs[1].who)
	if e, ok := last[proto.Arena](joinEvents(t, s, "Cat")); !ok || e.Boss != boss.id || len(e.Inside) != 1 {
		t.Errorf("Cat is told %+v", e)
	}
}

// Across the edge neither side does any harm, and a keeper's blow is seen to
// do nothing.
func TestNoHarmCrossesAnArenasEdge(t *testing.T) {
	t.Parallel()
	s, a, boss, cs := arenaFight(t, "Ann", "Bob")
	ann, bob := s.at(cs[0].who), s.at(cs[1].who)
	pass(s, sparCue)
	bob.safeUntil, bob.loadsUntil = 0, 0
	if s.mayHurt(bob, boss, s.now) || s.harm(bob, boss, 5, s.now) {
		t.Error("harm crosses the edge")
	}
	if !s.mayHurt(ann, boss, s.now) || !boss.minds(ann) || boss.minds(bob) {
		t.Error("he and Ann do not fight, or he minds Bob")
	}
	s.Events(cs[1].who)
	s.bounces(bob, boss, s.now)
	if h, ok := last[proto.Hurt](s.Events(cs[1].who)); !ok || h.Harm != 0 || h.Health != boss.health {
		t.Errorf("Bob's blow is shown as %+v", h)
	}
	// Before a fight as well: he looks up, and is whole.
	stepTo(s, cs[0], offEdge(s, a.pocket, 40))
	pass(s, arenas.Built().Calm+0.1)
	if s.mayHurt(bob, boss, s.now) {
		t.Error("with no fight Bob harms him from outside")
	}
	s.bounces(bob, boss, s.now)
	if a.on || boss.health != boss.most || boss.brain.alert < s.now {
		t.Errorf("hit from outside: a fight %v, health %d of %d, alert until %v", a.on, boss.health, boss.most, boss.brain.alert)
	}
}

// Every way a fight ends without the boss beaten leaves him whole, at his
// place, with nothing of the fight left, and the arena open.
func TestABossIsWholeWithNobodyLeftToFight(t *testing.T) {
	t.Parallel()
	for name, end := range map[string]func(s *Server, a *arena, c *client){
		"knocked out": func(s *Server, _ *arena, c *client) { s.knockDown(s.at(c.who), s.now) },
		"quits":       func(s *Server, _ *arena, c *client) { s.Leave(c.who) },
		"warps":       func(s *Server, a *arena, c *client) { stepTo(s, c, offEdge(s, a.pocket, 60)) },
		"idle":        func(s *Server, _ *arena, _ *client) { pass(s, arenas.Built().Idle) },
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			s, a, boss, cs := arenaFight(t, "Ann", "Bob")
			home := a.pocket.slots[0].at
			boss.health /= 3
			boss.pos[0] += 2
			boss.poise.from, boss.poise.until = s.now, s.now+60
			boss.parts.sleepFrom, boss.parts.sleepUntil = s.now, s.now+60
			s.burns = append(s.burns, &burn{t: boss})
			a.phase, boss.notches = proto.PhaseHalf, 2
			boss.poise.drained, boss.poise.last, boss.poise.immune = 50, s.now, s.now+60
			ann := s.at(cs[0].who)
			ann.block.counter = s.now + 60
			s.Events(cs[1].who)
			end(s, a, cs[0])
			pass(s, 0.05)
			if a.on || len(a.inside) != 0 || a.pocket.fought {
				t.Fatalf("it is still shut: %v, %d inside", a.on, len(a.inside))
			}
			if boss.poise != (poise{}) || ann.block.counter != 0 || boss.notches != 0 || boss.health != boss.most || a.phase != proto.PhaseWhole || flat(boss.pos, home) > 0.01 || boss.staggered(s.now) || boss.parts.sleepUntil > s.now || len(s.burns) != 0 {
				t.Errorf("%d of %d health, phase %d, %v from home, %d burns", boss.health, boss.most, a.phase, flat(boss.pos, home), len(s.burns))
			}
			if e, ok := last[proto.Arena](s.Events(cs[1].who)); !ok || e.Until == 0 {
				t.Errorf("Bob is told %+v", e)
			}
			if name == "idle" { // and she walks out
				out := offEdge(s, a.pocket, 3)
				if at := walkTo(s, cs[0], out); at != out {
					t.Errorf("Ann is held at %v", at)
				}
			}
		})
	}
}

// A keeper alone gets up at the gate after the short wait, on the side they
// came in from, whole; with a friend up they wait the usual time.
func TestAKeeperGetsUpAtTheGate(t *testing.T) {
	t.Parallel()
	retry := arenas.Built().Retry
	s, a, boss, cs := arenaFight(t, "Ann", "Bob")
	ann, bob := s.at(cs[0].who), s.at(cs[1].who)
	stepTo(s, cs[1], offEdge(s, a.pocket, -10)) // too far to help her up
	pass(s, 0.1)
	s.knockDown(ann, s.now)
	pass(s, retry+0.2)
	if !ann.down || !a.on || ann.arena != a {
		t.Fatal("with Bob up, Ann is up or out of the fight")
	}
	ann.flask.charges, bob.flask.charges = 0, 0
	s.knockDown(bob, s.now)
	pass(s, 0.05)
	if a.on || boss.health != boss.most {
		t.Fatal("with both down the fight goes on")
	}
	pass(s, retry-0.2)
	if !ann.down || !bob.down {
		t.Error("someone is up too soon after the last fall")
	}
	pass(s, 0.3)
	for _, p := range []*player{ann, bob} {
		away := a.pocket.away(p.pos)
		if p.down || p.health != p.most() || p.flask.charges != s.mostCharges(p) || away <= 0 || away > arenas.Built().GateNear || !s.safeGround(p.pos) || p.pos[0] < a.pocket.X {
			t.Errorf("%s: down %v, %v outside the edge at %v", p.name, p.down, away, p.pos)
		}
	}
	if b, ok := last[proto.Boss](s.Events(cs[0].who)); !ok || b.Health != 0 {
		t.Errorf("at the gate Ann's bar shows %+v", b)
	}
	// And in again.
	pass(s, arenas.Built().Calm)
	stepTo(s, cs[0], offEdge(s, a.pocket, -2))
	pass(s, 0.05)
	if !a.on {
		t.Error("no new fight begins")
	}
}

// Beaten, the boss leaves the arena open and gives XP to those who were in it.
func TestABeatenBossOpensHisArena(t *testing.T) {
	t.Parallel()
	s, a, boss, cs := arenaFight(t, "Ann")
	s.Events(cs[0].who)
	s.hurt(s.at(cs[0].who), boss, 1<<20, s.now)
	s.defeat(boss, s.now)
	pass(s, 0.05)
	events := s.Events(cs[0].who)
	if e, ok := last[proto.Arena](events); !ok || e.Until == 0 || a.on {
		t.Errorf("shut %v, told %+v", a.on, e)
	}
	if b, ok := last[proto.Boss](events); !ok || b.Health != 0 {
		t.Errorf("the bar shows %+v", b)
	}
}

// The knight's court never shuts, and he is whole again all the same.
func TestACourtIsNotShut(t *testing.T) {
	t.Parallel()
	s := bogServer(t, 1, encounter.Arena)
	pk := s.packs.pockets[0]
	pk.arena = siteArena(&pocket{Site: encounter.Site{Role: encounter.Court, X: pk.X, Z: pk.Z, Radius: pk.Radius}})
	pk.arena.pocket = pk
	ann := join(t, s, "Ann")
	s.at(ann.who).safeUntil = math.Inf(1)
	approach(t, s, ann, pk)
	stepTo(s, ann, offEdge(s, pk, -2))
	pass(s, 0.1)
	if !pk.arena.on || pk.arena.shut() {
		t.Fatalf("a fight %v, shut %v", pk.arena.on, pk.arena.shut())
	}
	boss := first(pk)
	boss.health /= 2
	out := offEdge(s, pk, pk.leash()+4)
	if at := walkTo(s, ann, out); at != out {
		t.Fatalf("she is held at %v", at)
	}
	pass(s, pk.zone.tune.GiveUp+0.2)
	if pk.arena.on || boss.health != boss.most {
		t.Errorf("left alone: a fight %v, %d of %d", pk.arena.on, boss.health, boss.most)
	}
}

// The end boss's room holds the party, with a bar and an edge that is its
// walls, and is new with a new try.
func TestTheEndBossesRoomIsShut(t *testing.T) {
	t.Parallel()
	s, ann, r := arenaServer(t)
	a, p := r.delve.arena, s.at(ann.who)
	if !a.shut() || p.arena != a || a.boss != r.delve.boss.t {
		t.Fatalf("shut %v with %d inside", a.shut(), len(a.inside))
	}
	lo := r.delve.lay.Rooms[r.delve.room].Lo
	if at := walkTo(s, ann, [3]float64{p.pos[0], p.pos[1], lo[1] - 3}); at[2] < lo[1] {
		t.Errorf("Ann is out of the door at %v", at)
	}
	p.safeUntil = 0
	r.delve.winds = 0
	s.knockDown(p, s.now)
	pass(s, 0.05)
	if a.on || p.arena != nil {
		t.Error("with the party fallen its room is shut")
	}
	s.tryAgain(r)
	pass(s, 0.05)
	if b := r.delve.arena; b == a || !b.shut() || b.boss.health != b.boss.most {
		t.Error("the new try has no new fight")
	}
	s.closeDungeon(r)
	if p.arena != nil {
		t.Error("the closed dungeon still holds her")
	}
}

// A dungeon's mini-boss shuts its room too, also on a keeper who stands
// against its wall. A friend in the room before walks in. With the one inside
// gone home the boss is whole and new for the friend.
func TestAMiniBossesRoomIsShut(t *testing.T) {
	t.Parallel()
	s, err := New(Config{Seed: 7, Capacity: 2, Armed: true, SkipTo: 99})
	if err != nil {
		t.Fatal(err)
	}
	ann, bob := join(t, s, "Ann"), join(t, s, "Bob")
	p, q := s.at(ann.who), s.at(bob.who)
	s.startDungeon(dungeon.Built().Any("root_cellar"), []*player{p, q}, nil)
	r := s.runOf(p)
	p.safeUntil, q.safeUntil = math.Inf(1), math.Inf(1)
	room := r.delve.lay.Rooms[r.delve.room]
	p.pos = [3]float64{room.Hi[0] - physics.HalfWidth, p.pos[1], room.Lo[1] + 2}
	q.pos[2] = room.Lo[1] - 3
	pass(s, dungeonBanner+sparCue+0.1)
	a := r.delve.arena
	if !a.shut() || p.arena != a || q.arena != nil {
		t.Fatalf("shut %v, Ann in it %v, Bob %v", a.shut(), p.arena == a, q.arena == a)
	}
	boss := a.boss
	p.safeUntil, q.safeUntil = 0, 0
	if s.harm(q, boss, 5, 0) || !s.harm(p, boss, 5, 0) {
		t.Error("harm goes in over the edge, or not inside it")
	}
	hurtTo(s, p, boss, 0.7) // past a notch
	if len(p.orbs) == 0 || len(q.orbs) != 0 {
		t.Errorf("%d orbs for Ann in the fight, %d for Bob outside", len(p.orbs), len(q.orbs))
	}
	p.safeUntil, q.safeUntil = math.Inf(1), math.Inf(1)
	if at := walkTo(s, ann, [3]float64{p.pos[0], p.pos[1], room.Lo[1] - 3}); at[2] < room.Lo[1] {
		t.Errorf("Ann is out of the door at %v", at)
	}
	s.travel(p, proto.Land)
	pass(s, 0.05)
	if b := r.delve.arena; a.on || b.on || b.boss == boss || b.boss.health != b.boss.most || slices.Contains(s.things, boss) {
		t.Errorf("with nobody left inside: shut %v, health %v of %v", b.on, b.boss.health, b.boss.most)
	}
	pass(s, arenas.Built().Calm)
	walkTo(s, bob, room.Entry)
	pass(s, 0.05)
	if b := r.delve.arena; !b.shut() || q.arena != b {
		t.Error("Bob has no fight")
	}
}

func TestArenaHoldsAboveSiteHeight(t *testing.T) {
	t.Parallel()
	s, a, _, cs := arenaFight(t, "Ann")
	high := s.at(cs[0].who).pos
	high[1] = a.pocket.y + pocketTall + 1
	walkTo(s, cs[0], high)
	s.Tick(.05)
	if at := walkTo(s, cs[0], offEdge(s, a.pocket, 5)); !a.shut() || !a.edge.Holds(at[0], at[2], 0) {
		t.Fatalf("climbed out at %v", at)
	}
}

func TestArenaRetryAfterLateLastFall(t *testing.T) {
	t.Parallel()
	s, a, _, cs := arenaFight(t, "Ann", "Bob")
	stepTo(s, cs[1], offEdge(s, a.pocket, -10))
	pass(s, .1)
	ann, bob := s.at(cs[0].who), s.at(cs[1].who)
	s.knockDown(ann, s.now)
	pass(s, 10)
	s.knockDown(bob, s.now)
	pass(s, 2.2)
	if !ann.down || !bob.down {
		t.Fatal("up before three seconds after the last fall")
	}
	pass(s, 1)
	if ann.down || bob.down {
		t.Fatal("still waiting after three seconds")
	}
}

func TestArenaStopsOutgoingArrow(t *testing.T) {
	t.Parallel()
	s, a, _, cs := arenaFight(t, "Ann")
	p := s.at(cs[0].who)
	s.fireWay(p, blow{skill: &combat.Of(progress.Bow).Basic, family: progress.Bow, lands: s.now}, [3]float64{1, 0, 0})
	pass(s, .2)
	e, ok := last[proto.ShotEnded](s.Events(p.number))
	if !ok || a.pocket.away(e.Pos) > 0 {
		t.Fatalf("arrow still flying or outside %v %+v", ok, e)
	}
}

func TestArenaLetsAnArrowOutsideFlyOn(t *testing.T) {
	t.Parallel()
	s, a, _, cs := arenaFight(t, "Ann", "Bob")
	p := s.at(cs[1].who)
	stepTo(s, cs[1], offEdge(s, a.pocket, 3))
	pass(s, .05)
	s.fireWay(p, blow{skill: &combat.Of(progress.Bow).Basic, family: progress.Bow, lands: s.now}, [3]float64{0, 1, 0})
	stepTo(s, cs[1], offEdge(s, a.pocket, -2))
	pass(s, .1)
	if p.arena != a || len(s.shots) != 1 {
		t.Fatalf("in the fight %v, %d arrows fly", p.arena == a, len(s.shots))
	}
}

func TestArenaShotAtARestingBossBounces(t *testing.T) {
	t.Parallel()
	s, a, boss, cs := arenaFight(t, "Ann")
	pass(s, sparCue)
	p := s.at(cs[0].who)
	s.bossReset(a)
	from := chest(boss.pos)
	from[0] += boss.girth + 1
	f := &shot{in: p.in, by: p, skill: &combat.Of(progress.Bow).Basic, family: progress.Bow, from: from, dir: [3]float64{-1, 0, 0}, pos: from, at: s.now, last: s.now}
	s.Events(p.number)
	s.now += .1
	s.flyShot(f)
	if e, ok := last[proto.Hurt](s.Events(p.number)); !ok || e.ID != boss.id || e.Harm != 0 {
		t.Fatalf("the arrow shows %+v, %v", e, ok)
	}
}

// Good timing outside the edge is worth nothing: no parry, and no poise.
func TestNoParryOverAnArenasEdge(t *testing.T) {
	t.Parallel()
	for name, do := range map[string]func(s *Server, p *player, at float64){
		"a parry": func(_ *Server, p *player, at float64) { p.block = holding{up: true, timed: true, from: at - 0.05} },
		"a roll": func(_ *Server, p *player, at float64) {
			p.hasRolled, p.rolled = true, at-fluidity.Tuned().Roll.UntouchableStartMS/1000
		},
	} {
		s, a, boss, cs := arenaFight(t, "Ann", "Bob")
		p := s.at(cs[1].who)
		for _, in := range []bool{false, true} {
			away := map[bool]float64{false: 1, true: -1}[in]
			stepTo(s, cs[1], offEdge(s, a.pocket, away))
			pass(s, 0.05)
			p.safeUntil, p.yaw = 0, math.Pi
			boss.poise, boss.pos = poise{}, offEdge(s, a.pocket, away-2)
			s.startAttack(boss, creature.StoneSweep, 0, []combat.Area{{Form: combat.Circle, At: p.pos, Radius: 3}}, 0, 20)
			at := boss.brain.hitAt()
			do(s, p, at)
			s.landAttack(boss, at)
			if worn := boss.poise.drained > 0; worn != in {
				t.Errorf("%s with Bob inside %v: poise worn %v", name, in, worn)
			}
		}
	}
}

func TestArenaResetUnmarksBoss(t *testing.T) {
	t.Parallel()
	s, _, boss, cs := arenaFight(t, "Ann")
	p := s.at(cs[0].who)
	f := &shot{id: 1234, by: p, in: p.in, skill: &combat.Of(progress.ThrowingAxes).Basic, on: boss, pos: chest(boss.pos), at: s.now}
	s.endShot(f)
	if len(s.parts.marks) != 1 {
		t.Fatal("no axe stuck")
	}
	s.knockDown(p, s.now)
	s.Tick(.05)
	if e, ok := last[proto.ShotEnded](s.Events(p.number)); !ok || e.ID != f.id || len(s.parts.marks) != 0 {
		t.Fatalf("axe left on reset boss, ended %+v", e)
	}
}

func TestArenaCalmBlocksAnotherOpener(t *testing.T) {
	t.Parallel()
	s, a, boss, cs := arenaFight(t, "Ann")
	pass(s, sparCue)
	p := s.at(cs[0].who)
	s.bossReset(a)
	if s.mayHurt(p, boss, s.now) {
		t.Fatal("another blow can start a fight during calm")
	}
	s.Events(p.number)
	s.bounces(p, boss, s.now)
	if e, ok := last[proto.Hurt](s.Events(p.number)); !ok || e.Harm != 0 || a.on {
		t.Errorf("a blow at a resting boss shows %+v, %v", e, ok)
	}
}

func TestArenaWardAbsorbsWithoutExtendingFight(t *testing.T) {
	t.Parallel()
	s, a, boss, cs := arenaFight(t, "Ann")
	p := s.at(cs[0].who)
	p.safeUntil, p.loadsUntil, p.ward, p.wardUntil = 0, 0, 20, s.now+2
	before := a.last
	pass(s, .1)
	if !s.harm(p, boss, 5, s.now) || p.ward == 20 || a.last != before {
		t.Fatal("fully absorbed hit advanced idle clock")
	}
}

func TestArenaBarOnImmediateReconnect(t *testing.T) {
	t.Parallel()
	s, _, boss, cs := arenaFight(t, "Ann")
	s.Leave(cs[0].who)
	events := joinEvents(t, s, "Ann")
	s.Tick(.05)
	events = append(events, s.Events(cs[0].who)...)
	if b, ok := last[proto.Boss](events); !ok || b.ID != boss.id || b.Health == 0 {
		t.Fatalf("missing boss bar %+v", b)
	}
}

func TestArenaGateCannotBeCancelledByOutsideRevive(t *testing.T) {
	t.Parallel()
	s, a, _, cs := arenaFight(t, "Ann", "Bob")
	p := s.at(cs[0].who)
	walkTo(s, cs[0], offEdge(s, a.pocket, 1))
	walkTo(s, cs[1], offEdge(s, a.pocket, .2))
	s.knockDown(p, s.now)
	pass(s, arenas.Built().Retry+.1)
	if p.down || p.health != p.most() || a.pocket.away(p.pos) == 0 {
		t.Fatalf("outside friend interrupted retry, down %v, health %d at %v", p.down, p.health, p.pos)
	}
}

// arenaRoom is a dungeon at its last room, with Ann in it and Bob in the room
// before, both safe.
func arenaRoom(t *testing.T, id string) (s *Server, r *run, ann, bob *player) {
	t.Helper()
	s, err := New(Config{Seed: 7, Capacity: 2, Armed: true, SkipTo: 99})
	if err != nil {
		t.Fatal(err)
	}
	ann, bob = s.at(join(t, s, "Ann").who), s.at(join(t, s, "Bob").who)
	s.startDungeon(dungeon.Built().Any(id), []*player{ann, bob}, nil)
	r = s.runOf(ann)
	ann.safeUntil, bob.safeUntil = math.Inf(1), math.Inf(1)
	bob.pos[2] = r.delve.lay.Rooms[r.delve.room].Lo[1] - 3
	pass(s, dungeonBanner+sparCue+0.1)
	if a := r.delve.arena; !a.shut() || ann.arena != a || bob.arena != nil {
		t.Fatalf("shut %v, Ann in it %v, Bob %v", a.shut(), ann.arena == a, bob.arena == a)
	}
	return s, r, ann, bob
}

// A mini-boss that is beaten before the others of its room stays beaten when
// the fighter inside is gone, and is paid for once.
func TestABeatenMiniBossDoesNotComeBack(t *testing.T) {
	t.Parallel()
	s, r, ann, _ := arenaRoom(t, "root_cellar")
	boss, others := r.delve.arena.boss, len(r.foes)-1
	if others < 1 {
		t.Fatal("the boss is alone in its room")
	}
	s.hurt(ann, boss, boss.health, s.now)
	s.defeat(boss, s.now)
	pass(s, 0.05)
	if slices.Contains(r.foes, boss) || len(r.foes) != others {
		t.Fatalf("%d foes are left, want %d", len(r.foes), others)
	}
	s.travel(ann, proto.Land)
	pass(s, arenas.Built().Calm+arenas.Built().Idle+1)
	for _, f := range r.foes {
		if f.kind == boss.kind {
			t.Error("the beaten boss is back")
		}
	}
	if len(r.foes) != others {
		t.Errorf("%d foes, want the %d that were left", len(r.foes), others)
	}
}

// While a room just reset cannot be hurt, nothing in it attacks.
func TestAResetRoomWaitsBeforeItAttacks(t *testing.T) {
	t.Parallel()
	s, r, ann, bob := arenaRoom(t, "root_cellar")
	s.travel(ann, proto.Land)
	pass(s, 0.05)
	a := r.delve.arena
	if a.on || s.now >= a.calm {
		t.Fatal("the room was not reset")
	}
	bob.pos = a.boss.pos
	bob.pos[0] += 3
	for s.now < a.calm-0.1 {
		pass(s, 0.05)
		for _, f := range r.foes {
			if f.brain.attack != nil {
				t.Fatalf("a creature of kind %d attacks %.2f s before it can be hurt", f.kind, a.calm-s.now)
			}
		}
	}
	for end := s.now + 10; s.now < end; {
		pass(s, 0.05)
		if a.boss.brain.attack != nil {
			return
		}
	}
	t.Error("the boss never fights again")
}

// The end boss aims at nobody who stands outside his shut room.
func TestTheEndBossAimsInsideHisRoom(t *testing.T) {
	t.Parallel()
	s, r, ann, _ := arenaRoom(t, "elementals_garden")
	boss := r.delve.boss.t
	for range 4 {
		if p := s.bossAim(boss); p != ann {
			t.Fatal("he aims at Bob, outside")
		}
	}
	boss.brain.attack = nil
	s.rootSlam(boss, r.delve.boss.t.brain.boss.e.Boss.Attacks[dungeon.PatternSlam])
	if n := 1 + len(boss.brain.more); n != 1 {
		t.Errorf("%d circles of the slam, want Ann's alone", n)
	}
}
