package server

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/arenas"
	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/creature"
	"github.com/TysonLabs/emberkeep/internal/dungeon"
	"github.com/TysonLabs/emberkeep/internal/encounter"
	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// become makes a boss of a test's site one of another kind.
func become(foe *thing, kind int) {
	foe.kind, foe.girth, foe.health, foe.most = kind, foes[kind].girth, foes[kind].health, foes[kind].health
}

// untilCombo ticks until a boss is at a later blow of a combo.
func untilCombo(t *testing.T, s *Server, foe *thing) {
	t.Helper()
	for range 600 {
		if s.Tick(0.05); foe.brain.course.move != nil && foe.brain.course.step > 0 && foe.brain.winding() {
			return
		}
	}
	t.Fatal("no combo")
}

// barTold gives the phases a keeper's bar is told, in their order.
func barTold(events []proto.Event) (out []int) {
	for _, e := range eventsOf[proto.Boss](events) {
		out = append(out, e.Phase)
	}
	return out
}

// The bar of everyone in the fight is told of the roar, also of one who walks
// in later; nobody outside is.
func TestTheBarIsToldOfTheHalf(t *testing.T) {
	t.Parallel()
	s, a, boss, cs := arenaFight(t, "Ann", "Bob", "Cat")
	pass(s, 0.05)
	for _, c := range cs {
		s.Events(c.who)
	}
	boss.health = boss.most / 2
	for i := 0; i < 200 && !boss.brain.course.half; i++ {
		s.Tick(0.05)
	}
	pass(s, 0.05)
	if got := barTold(s.Events(cs[0].who)); a.phase != proto.PhaseHalf || len(got) != 1 || got[0] != proto.PhaseHalf {
		t.Errorf("phase %d, Ann's bar is told %v", a.phase, got)
	}
	walkTo(s, cs[1], offEdge(s, a.pocket, -2))
	pass(s, 0.1)
	if got := barTold(s.Events(cs[1].who)); len(got) != 1 || got[0] != proto.PhaseHalf {
		t.Errorf("Bob walks in and is told %v", got)
	}
	if got := barTold(s.Events(cs[2].who)); len(got) != 0 {
		t.Errorf("Cat outside is told %v", got)
	}
}

// A fight that ends in the middle of a combo leaves nothing of it: no blow
// comes any more, and the boss is whole, before his roar and at his first
// move. So too in a court, which never shuts.
func TestAResetEndsACombo(t *testing.T) {
	t.Parallel()
	for _, court := range []bool{false, true} {
		for name, end := range map[string]func(s *Server, a *arena, c *client){
			"knocked out": func(s *Server, _ *arena, c *client) { s.knockDown(s.at(c.who), s.now) },
			"quits":       func(s *Server, _ *arena, c *client) { s.Leave(c.who) },
			"warps":       func(s *Server, a *arena, c *client) { stepTo(s, c, offEdge(s, a.pocket, 60)) },
			"idle":        func(_ *Server, a *arena, _ *client) { a.last = math.Inf(-1) },
		} {
			t.Run(name, func(t *testing.T) {
				t.Parallel()
				s, a, boss, cs := arenaFight(t, "Ann", "Bob")
				a.sealed = !court
				stepTo(s, cs[1], offEdge(s, a.pocket, 40)) // out of a court's fight too
				boss.brain.course.half, a.phase = true, proto.PhaseHalf
				untilCombo(t, s, boss)
				s.Events(cs[1].who)
				end(s, a, cs[0])
				for i := 0; i < 400 && a.on; i++ {
					s.Tick(0.05)
				}
				if a.on {
					t.Fatal("the fight goes on")
				}
				if boss.brain.course != (course{}) || a.phase != proto.PhaseWhole || boss.brain.attack != nil || boss.health != boss.most {
					t.Errorf("court %v: course %+v, phase %d, attack %v, health %d of %d", court, boss.brain.course, a.phase, boss.brain.attack, boss.health, boss.most)
				}
				s.Events(cs[1].who)
				pass(s, arenas.Built().Calm-0.1)
				for _, e := range s.Events(cs[1].who) {
					switch e := e.(type) {
					case proto.WindUp, proto.Landed:
						t.Errorf("court %v: after the reset comes %+v", court, e)
					}
				}
			})
		}
	}
}

// A keeper who is down keeps the bar at the gate, and is told that the boss is
// whole.
func TestTheBarIsToldOfTheReset(t *testing.T) {
	t.Parallel()
	s, a, boss, cs := arenaFight(t, "Ann")
	boss.brain.course.half, a.phase = true, proto.PhaseHalf
	pass(s, 0.05)
	s.Events(cs[0].who)
	s.knockDown(s.at(cs[0].who), s.now)
	pass(s, 0.05)
	if e, ok := last[proto.Boss](s.Events(cs[0].who)); !ok || e.Phase != proto.PhaseWhole || e.Health != boss.most {
		t.Errorf("Ann is told %+v", e)
	}
}

// A mini-boss's room has a new boss after a reset, with a new course.
func TestAMiniBossIsNewAfterAReset(t *testing.T) {
	t.Parallel()
	s, _, r := gardenerRoom(t)
	a := r.delve.arena
	a.boss.brain.course.half = true
	untilCombo(t, s, a.boss)
	a.last = math.Inf(-1)
	s.Tick(0.05)
	if b := r.delve.arena; b == a || b.phase != proto.PhaseWhole || b.boss.brain.course != (course{}) || b.boss.health != b.boss.most {
		t.Errorf("the arena is new: %v, phase %d, course %+v", b != a, b.phase, b.boss.brain.course)
	}
}

// A boss with no arena goes home from the middle of a combo, and one with a
// court's record too: whole, with nothing of the fight left.
func TestABossThatGoesHomeEndsItsCombo(t *testing.T) {
	t.Parallel()
	for _, court := range []bool{false, true} {
		s := bogServer(t, 1, encounter.Roam)
		ann, pk := join(t, s, "Ann"), s.packs.pockets[0]
		s.at(ann.who).safeUntil = math.Inf(1)
		approach(t, s, ann, pk)
		bear := first(pk)
		stepTo(s, ann, offEdge(s, pk, 0))
		bear.brain.course.half = true
		for i := 0; i < 600 && !(bear.brain.course.step > 0 && bear.brain.winding()); i++ {
			putWarp(s, ann, [3]float64{bear.pos[0] + 2, bear.pos[1], bear.pos[2]})
			s.Tick(0.05)
		}
		if bear.brain.course.step == 0 {
			t.Fatal("no combo")
		}
		a := &arena{pocket: pk, boss: bear, phase: proto.PhaseHalf}
		if court {
			pk.arena = a
		}
		s.Events(ann.who)
		s.evade(bear)
		if bear.brain.course != (course{}) || bear.brain.attack != nil || court && a.phase != proto.PhaseWhole {
			t.Errorf("court %v: course %+v, attack %v, phase %d", court, bear.brain.course, bear.brain.attack, a.phase)
		}
		pk.arena = nil
		if e, ok := last[proto.Cancelled](s.Events(ann.who)); !ok || e.ID != bear.id {
			t.Error("the end of its blow is not told")
		}
	}
}

// One who is put out of the arena between two blows of a combo gets no more
// of it, though they stand in its reach.
func TestAComboDoesNotGoOnAcrossTheEdge(t *testing.T) {
	t.Parallel()
	s, a, boss, cs := arenaFight(t, "Ann", "Bob")
	bob := s.at(cs[1].who)
	bob.safeUntil = math.Inf(1)
	walkTo(s, cs[1], offEdge(s, a.pocket, -10)) // the fight goes on with him
	b := boss.brain
	for i := 0; i < 600 && !(b.course.move != nil && len(b.course.move.Steps) > 1 && b.course.step == 0 && b.landed); i++ {
		boss.pos = a.pocket.slots[0].at
		boss.pos[0] = a.pocket.X + a.pocket.Radius - boss.girth
		b.target = s.at(cs[0].who)
		stepTo(s, cs[0], offEdge(s, a.pocket, -0.5))
		s.Tick(0.05)
	}
	if !b.landed || b.course.step != 0 || b.course.move == nil {
		t.Fatal("no first blow of a combo")
	}
	stepTo(s, cs[0], offEdge(s, a.pocket, 0.5))
	for range 40 {
		if s.Tick(0.05); b.course.step > 0 && b.target == s.at(cs[0].who) {
			t.Fatal("the combo goes on at one outside")
		}
	}
	if !a.shut() {
		t.Error("the fight is over for Bob too")
	}
}

// Nothing of a boss passes a shut edge, however its keeper goes along it: he
// stands inside with all his body, his blow's own way takes his middle nowhere
// outside, and no leap and no lob comes down there.
func TestNoComboLeavesAShutArena(t *testing.T) {
	t.Parallel()
	for _, kind := range []int{proto.BarfHound, proto.MossyRuinGolem, proto.CrystalTrollBoss, proto.ElderOwlbear} {
		for _, half := range []bool{false, true} {
			s, a, boss, cs := arenaFight(t, "Ann")
			become(boss, kind)
			boss.brain.course.half = half
			pk, ann := a.pocket, s.at(cs[0].who)
			made := map[int]bool{}
			for i := range 2400 {
				a.last = s.now
				// Round the edge slowly, at it for a while and then off it.
				round, in := float64(i)*0.004, 0.0
				if i/100%2 == 1 {
					in = boss.girth + 0.2
				}
				far := pk.Radius - 0.3 - in
				walkTo(s, cs[0], [3]float64{pk.X + math.Cos(round)*far, ann.pos[1], pk.Z + math.Sin(round)*far})
				s.Tick(0.05)
				if out := pk.edges(boss.pos, boss.girth); out > 1e-6 {
					t.Fatalf("%s stands %.2f outside", movesOf[kind].Creature, out)
				}
				b := boss.brain
				if b.attack == nil || b.start != s.now {
					continue
				}
				made[b.attack.ID] = true
				landsInside(t, a, boss)
			}
			for _, m := range movesOf[kind].Moves(half) {
				for _, step := range m.Steps {
					if !made[step.Attack] {
						t.Errorf("%s never made its %s at the edge (half %v)", movesOf[kind].Creature, step.Blow().Name, half)
					}
				}
			}
		}
	}
}

// landsInside checks where a blow that begins now takes its boss and its
// circles.
func landsInside(t *testing.T, a *arena, boss *thing) {
	t.Helper()
	b := boss.brain
	for at := 0.0; at < 3; at += 0.05 {
		f := b.attack.Forward(at, b.toArea)
		x, z := b.from[0]+b.way[0]*f, b.from[2]+b.way[1]*f
		if !a.edge.Holds(x, z, 0) {
			t.Fatalf("%s takes him out to %v, %v", b.attack.Name, x, z)
		}
	}
	for _, area := range append([]combat.Area{b.area}, b.more...) {
		if b.attack.Leap && !a.edge.Holds(area.At[0], area.At[2], boss.girth-physics.HalfWidth) {
			t.Fatalf("%s sets his body down over the edge, at %v", b.attack.Name, area.At)
		}
		if area.Form == combat.Circle && !a.edge.Holds(area.At[0], area.At[2], 0) {
			t.Fatalf("%s comes down outside, at %v", b.attack.Name, area.At)
		}
	}
}

// gardenerRoom is the shut room of a dungeon's mini-boss who is the Drowned
// Gardener, with Ann in it.
func gardenerRoom(t *testing.T) (*Server, *client, *run) {
	t.Helper()
	s, err := New(Config{Seed: 7, Capacity: 1, Armed: true, SkipTo: 99})
	if err != nil {
		t.Fatal(err)
	}
	ann := join(t, s, "Ann")
	p := s.at(ann.who)
	s.startDungeon(dungeon.Built().Any("root_cellar"), []*player{p}, nil)
	r := s.runOf(p)
	p.safeUntil = math.Inf(1)
	room := r.delve.lay.Rooms[r.delve.room]
	p.pos = [3]float64{(room.Lo[0] + room.Hi[0]) / 2, p.pos[1], room.Lo[1] + 3}
	pass(s, dungeonBanner+sparCue+0.1)
	if !r.delve.arena.shut() {
		t.Fatal("the room is not shut")
	}
	become(r.delve.arena.boss, proto.DrownedGardener)
	return s, ann, r
}

// The Gardener's splashes beside a keeper at a wall come down in the room.
func TestTheGardenersSplashesStayInHisRoom(t *testing.T) {
	t.Parallel()
	s, ann, r := gardenerRoom(t)
	a, p := r.delve.arena, s.at(ann.who)
	boss, thrown := a.boss, 0
	room := r.delve.lay.Rooms[r.delve.room]
	for i := range 2400 {
		a.last = s.now
		x := room.Lo[0] + 0.3
		if i/200%2 == 1 {
			x = room.Hi[0] - 0.3
		}
		z := boss.pos[2] + 4 // or on his other side, by the end wall
		if z > room.Hi[1]-0.3 {
			z = boss.pos[2] - 4
		}
		p.pos = [3]float64{x, boss.pos[1], z}
		p.prev = p.pos
		boss.brain.course.half = i > 1200
		if s.Tick(0.05); boss.brain.attack == creature.Splash && boss.brain.start == s.now {
			thrown++
			landsInside(t, a, boss)
		}
	}
	if thrown < 10 || !a.shut() {
		t.Errorf("only %d splashes, shut %v", thrown, a.shut())
	}
}
