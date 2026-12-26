package server

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/dungeon"
	"github.com/TysonLabs/emberkeep/internal/encounter"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/survival"
)

// sameRoll gives one share always.
type sameRoll float64

func (r sameRoll) Float64() float64 { return float64(r) }
func (r sameRoll) IntN(n int) int   { return int(float64(r) * float64(n)) }

// checkOrbs proves that the orbs of a keeper lie apart on dry ground they can
// walk to.
func checkOrbs(t *testing.T, s *Server, p *player) {
	t.Helper()
	w := s.worldOf(p)
	for i, o := range p.orbs {
		x, y, z := int(math.Floor(o.at[0])), int(o.at[1]), int(math.Floor(o.at[2]))
		if !w.At(x, y-1, z).Solid() || w.At(x, y, z) != 0 && (w.At(x, y, z).Solid() || w.At(x, y, z).Liquid()) || w.At(x, y+1, z).Solid() {
			t.Errorf("an orb lies at %v: in a wall, over a hole or in water", o.at)
		}
		for _, other := range p.orbs[:i] {
			if flat(o.at, other.at) < orbGap {
				t.Errorf("orbs at %v and %v", o.at, other.at)
			}
		}
	}
}

func TestOneRollGivesEachKeeperTheirOwnOrb(t *testing.T) {
	t.Parallel()
	s := newServer(t, 2)
	ann, bob := join(t, s, "Ann"), join(t, s, "Bob")
	r := goDungeon(t, s, ann.who, "root_cellar")
	p, o := s.at(ann.who), s.at(bob.who)
	pass(s, dungeonBanner+sparCue+0.1)
	s.scene.NoHarm = true
	// The friend is in the run too, as the tests of parties have it.
	r.players = append(r.players, o)
	s.move(o, proto.Dungeon, r.in, r.delve.w, p.pos, 0)
	r.delve.hauls[o] = &haul{}
	o.settling = false
	p.flask.charges, o.flask.charges = 4, 4
	p.health, o.health = p.most(), o.most()
	p.out, o.out = nil, nil

	s.rolls = sameRoll(0.2) // over 15 %, under 30 %
	t1 := r.foes[0]
	s.orbFrom(t1, r.players)
	if len(p.orbs)+len(o.orbs) != 0 {
		t.Fatal("an orb at 20 % with everybody well")
	}
	o.health = o.most() / 2
	s.orbFrom(t1, r.players)
	if len(p.orbs) != 1 || len(o.orbs) != 1 || p.orbs[0].id == o.orbs[0].id {
		t.Fatalf("orbs %d and %d, want each their own", len(p.orbs), len(o.orbs))
	}
	checkOrbs(t, s, p)
	if e := events[proto.Orb](s, ann.who); len(e) != 1 || e[0].ID != p.orbs[0].id || e[0].Until != s.now+30 || e[0].Source != proto.OrbCreature {
		t.Fatalf("Ann heard %+v", e)
	}
	// Both stand on theirs. Ann needs nothing, and hers stays.
	p.pos, o.pos = p.orbs[0].at, o.orbs[0].at
	was := o.health
	s.survivalTick()
	if len(p.orbs) != 1 || len(o.orbs) != 0 || o.health != was+int(math.Round(0.15*float64(o.most()))) || o.flask.charges != 4 {
		t.Errorf("Ann has %d orbs, Bob %d and health %d (was %d)", len(p.orbs), len(o.orbs), o.health, was)
	}
	p.flask.charges = 2
	s.survivalTick()
	if gone := events[proto.OrbGone](s, ann.who); len(p.orbs) != 0 || p.flask.charges != 3 || len(gone) != 1 || gone[0].Why != proto.OrbCharge {
		t.Errorf("Ann's orb: %d charges, %+v", p.flask.charges, gone)
	}
}

func TestAnOrbWaitsAndGoes(t *testing.T) {
	t.Parallel()
	s, r, p := wounded(t, 10)
	s.rolls = sameRoll(0)
	p.flask.charges = 1
	s.orbFrom(r.foes[0], r.players)
	at := p.orbs[0].at
	p.pos = [3]float64{at[0] + 2.6, at[1], at[2]}
	s.orbTick(p)
	if len(p.orbs) != 1 {
		t.Error("an orb came from 2.6 blocks")
	}
	p.down = true
	p.pos = at
	s.orbTick(p)
	if len(p.orbs) != 1 {
		t.Error("a keeper who is down took an orb")
	}
	s.now += 30
	s.orbTick(p)
	if gone := events[proto.OrbGone](s, p.number); len(p.orbs) != 0 || len(gone) != 1 || gone[0].Why != proto.OrbOver {
		t.Errorf("after 30 s: %+v", gone)
	}
	p.down = false
	for range 20 {
		s.orbFrom(r.foes[0], r.players)
	}
	if most := survival.Built().Orb.MostLive; len(p.orbs) != most {
		t.Errorf("%d orbs live, want at most %d", len(p.orbs), most)
	}
	// They do not come along to another place.
	s.quitDungeon(p)
	s.move(p, proto.Land, proto.Land, s.world, p.left, 0)
	s.orbTick(p)
	if len(p.orbs) != 0 {
		t.Error("orbs came along out of the dungeon")
	}
}

// Every way of being beaten rolls for an orb: a dungeon's foe and a pack's.
func TestABeatenCreatureLeavesAnOrb(t *testing.T) {
	t.Parallel()
	s, r, p := wounded(t, 10)
	s.rolls = sameRoll(0)
	s.defeat(r.foes[0], s.now)
	if len(p.orbs) != 1 {
		t.Errorf("a dungeon's foe left %d orbs", len(p.orbs))
	}

	s = bogServer(t, 2, encounter.Pocket)
	ann, bob := join(t, s, "Ann"), join(t, s, "Bob")
	pk := s.packs.pockets[0]
	approach(t, s, ann, pk)
	stepTo(s, ann, offEdge(s, pk, 0))
	pass(s, 0.1) // she is one of its keepers now
	s.rolls = sameRoll(0)
	s.defeat(first(pk), s.now)
	if n, far := len(s.at(ann.who).orbs), len(s.at(bob.who).orbs); n != 1 || far != 0 {
		t.Errorf("a pack's creature left %d orbs for the keeper there and %d for one far away", n, far)
	}
	checkOrbs(t, s, s.at(ann.who))
}

// Seedlings come without end, and Sparring's creatures are for training.
func TestNoOrbsToFarm(t *testing.T) {
	t.Parallel()
	s, r, p := wounded(t, 10)
	s.rolls = sameRoll(0)
	seed := &thing{in: r.in, id: 9999, kind: proto.Seedling, pos: p.pos, run: r, health: 1, most: 1}
	s.things = append(s.things, seed)
	s.delveDefeat(r, seed, s.now)
	if len(p.orbs) != 0 {
		t.Error("a seedling gave an orb")
	}

	s, all := duelists(t, 1)
	s.rolls = sameRoll(0)
	s.startRun(all)
	pass(s, sparBanner+sparCue+0.2)
	if len(s.spar.foes) == 0 {
		t.Fatal("no creatures")
	}
	s.defeat(s.spar.foes[0], s.now)
	if len(all[0].orbs) != 0 {
		t.Error("a creature of Sparring gave an orb")
	}
}

// hurtTo brings a creature to a share of its health in one blow.
func hurtTo(s *Server, p *player, t *thing, share float64) {
	for left := int(share * float64(t.most)); t.health > left; {
		t.health = left + 1
		s.hurt(p, t, 1, s.now)
	}
}

func TestABossGivesOrbsAtEachNotchOnce(t *testing.T) {
	t.Parallel()
	s, pk, _, cs := trollServer(t, "Ann")
	boss := meetBoss(t, s, cs[0], pk)
	s.scene.NoHarm = true
	p := s.at(cs[0].who)
	p.flask.charges, p.orbs = 4, nil
	s.rolls = sameRoll(0.5) // 3 a notch
	hurtTo(s, p, boss, 0.8)
	if len(p.orbs) != 0 {
		t.Fatal("orbs over the first notch")
	}
	// One blow past two notches gives both.
	hurtTo(s, p, boss, 0.45)
	if len(p.orbs) != 6 {
		t.Fatalf("%d orbs of two notches, want 6", len(p.orbs))
	}
	checkOrbs(t, s, p)
	for _, o := range p.orbs {
		if d := flat(o.at, boss.pos); d > boss.girth+8 {
			t.Errorf("an orb lies %v from the boss", d)
		}
	}
	// Health it gets back does not bring them again.
	boss.health = boss.most
	hurtTo(s, p, boss, 0.45)
	if len(p.orbs) != 6 {
		t.Errorf("%d orbs after it healed", len(p.orbs))
	}
	hurtTo(s, p, boss, 0.2)
	if len(p.orbs) != 9 {
		t.Errorf("%d orbs after the last notch, want 9", len(p.orbs))
	}
	// A whole reset does.
	p.orbs = nil
	s.pocketWhole(pk, 1, true)
	hurtTo(s, p, boss, 0.7)
	if len(p.orbs) != 3 {
		t.Errorf("%d orbs in its next fight, want 3", len(p.orbs))
	}
}

// The Swamp Bear walks the bog, and runs home from a keeper who leaves. It is
// whole there, and so are its notches.
func TestABossThatRanHomeGivesItsOrbsAgain(t *testing.T) {
	t.Parallel()
	s := bogServer(t, 1, encounter.Roam)
	ann, pk := join(t, s, "Ann"), s.packs.pockets[0]
	approach(t, s, ann, pk)
	bear := first(pk)
	if !bear.bossy() || bear.brain.wits == nil {
		t.Fatal("no boss that runs home")
	}
	stepTo(s, ann, offEdge(s, pk, 0))
	pass(s, 0.1)
	s.scene.NoHarm = true
	p := s.at(ann.who)
	p.orbs = nil
	hurtTo(s, p, bear, 0.7)
	n := len(p.orbs)
	s.evade(bear)
	pass(s, 6+bear.brain.wits.tune.Heal)
	if n == 0 || bear.evading() || bear.health != bear.most {
		t.Fatalf("%d orbs, evading %v, health %d of %d", n, bear.evading(), bear.health, bear.most)
	}
	p.orbs = nil
	hurtTo(s, p, bear, 0.7)
	if len(p.orbs) == 0 {
		t.Error("no orbs in its next fight")
	}
}

func TestNotchOrbsKeepClearOfAMark(t *testing.T) {
	t.Parallel()
	s, pk, _, cs := trollServer(t, "Ann")
	boss := meetBoss(t, s, cs[0], pk)
	s.scene.NoHarm = true
	p := s.at(cs[0].who)
	for i := 0; i < 600 && !(boss.brain.winding() && boss.brain.inside(p.pos, 0)); i++ {
		p.pos = [3]float64{boss.pos[0] + 2, boss.pos[1], boss.pos[2]}
		p.prev = p.pos
		s.Tick(0.05)
	}
	if !boss.brain.winding() {
		t.Fatal("it never attacked")
	}
	p.orbs = nil
	hurtTo(s, p, boss, 0.2)
	if len(p.orbs) < 6 {
		t.Fatalf("%d orbs", len(p.orbs))
	}
	for _, o := range p.orbs {
		if boss.brain.inside(o.at, 0.4) {
			t.Errorf("an orb lies at %v, in its mark", o.at)
		}
	}
}

func TestWhichBarsHaveNotches(t *testing.T) {
	t.Parallel()
	s := newServer(t, 1)
	ann := join(t, s, "Ann")
	r := goDungeon(t, s, ann.who, "root_cellar")
	pass(s, dungeonBanner+sparCue+0.1)
	if r.foes[0].bossy() {
		t.Error("a creature of the first room has notches")
	}
	for k := 1; k < len(r.delve.lay.Rooms); k++ {
		beatRoom(s, r, s.at(ann.who))
		intoRoom(s, r, ann.who, k)
	}
	found := false
	for _, f := range r.foes {
		found = found || f.bossy() && f.kind == kindNumbers[dungeon.DrownedGardener]
	}
	if !found {
		t.Error("the Drowned Gardener has no notches")
	}
}

func TestOrbReleasesDungeonOnDisconnect(t *testing.T) {
	t.Parallel()
	s, r, p := wounded(t, 10)
	s.rolls = sameRoll(0)
	s.orbFrom(r.foes[0], r.players)
	if len(p.orbs) == 0 {
		t.Fatal("missing drop")
	}
	s.Leave(p.number)
	if len(p.orbs) != 0 {
		t.Fatal("offline keeper still retains the closed dungeon through an orb")
	}
}
