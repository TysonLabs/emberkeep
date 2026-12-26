package server

import (
	"maps"
	"math"
	"reflect"
	"slices"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/gear"
	"github.com/TysonLabs/emberkeep/internal/knockback"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// poiseOn gives a server its own numbers, with poise on. One server's do not
// change another's.
func poiseOn(s *Server) *knockback.Tuning {
	n := *knockback.Built()
	n.Poise.On = true
	n.Weapons, n.Creatures = maps.Clone(n.Weapons), maps.Clone(n.Creatures)
	s.knockTuning = &n
	return &n
}

// pushAlone is one light creature of a site, 2 blocks from Ann, along -x.
func pushAlone(t *testing.T) (*Server, *player, *thing) {
	t.Helper()
	s, ps, _, foes := perkFight(t, "Ann")
	for _, o := range foes[0].run.foes {
		if o != foes[0] {
			o.pos[2] += 12
		}
	}
	return s, ps[0], foes[0]
}

// across changes the column at each place of a line that crosses the way of a
// push, so many blocks from the creature.
func across(s *Server, f *thing, away int, set func(x, y, z int)) {
	x, y, z := int(math.Floor(f.pos[0]))-away, int(f.pos[1]), int(math.Floor(f.pos[2]))
	for dz := -4; dz <= 4; dz++ {
		set(x, y, z+dz)
	}
}

func TestAPushGoesThroughNoWall(t *testing.T) {
	t.Parallel()
	for name, push := range map[string]func(*Server, *player, *thing){
		"a skill's": func(s *Server, p *player, f *thing) { s.knock(p, f, 4) },
		"a place's": func(s *Server, p *player, f *thing) { s.shove(f, p.pos, 4) },
		"a wall's":  func(s *Server, p *player, f *thing) { s.putOut(f, p.pos, 4) },
	} {
		s, p, f := pushAlone(t)
		was := f.pos
		push(s, p, f)
		if d := flat(was, f.pos); d < 3.9 {
			t.Fatalf("%s push went %v blocks with nothing in the way: the test is no test", name, d)
		}
		f.pos = was
		across(s, f, 2, func(x, y, z int) {
			for up := range 4 {
				s.world.Set(x, y+up, z, world.Stone)
			}
		})
		push(s, p, f)
		if d := flat(was, f.pos); d >= 2 || d == 0 {
			t.Errorf("%s push went %v blocks, with a wall 1 to 2 away", name, d)
		}
	}
}

// A push that would end in the wall goes up to it.
func TestAPushThatEndsInAWallGoesUpToIt(t *testing.T) {
	t.Parallel()
	s, p, f := pushAlone(t)
	was := f.pos
	across(s, f, 2, func(x, y, z int) {
		for up := range 4 {
			s.world.Set(x, y+up, z, world.Stone)
		}
	})
	s.knock(p, f, 2)
	if d := flat(was, f.pos); d < 0.4 || d >= 2 {
		t.Errorf("it went %v blocks, with a wall 1 to 2 away", d)
	}
}

func TestAPushGoesOverNoPit(t *testing.T) {
	t.Parallel()
	s, p, f := pushAlone(t)
	was := f.pos
	across(s, f, 2, func(x, y, z int) {
		for down := range 6 {
			s.world.Set(x, y-1-down, z, world.Air)
		}
	})
	s.knock(p, f, 4)
	if d := flat(was, f.pos); d >= 2 || d == 0 || f.pos[1] != was[1] {
		t.Errorf("it went %v blocks to %v, with a pit 1 to 2 away", d, f.pos)
	}
}

func TestAPushStopsAtABodyAndKeepsTheAttack(t *testing.T) {
	t.Parallel()
	s, p, f := pushAlone(t)
	var other *thing
	for _, o := range f.run.foes {
		if o != f {
			other = o
		}
	}
	bites(f)
	b := f.brain
	b.start, b.from, b.attack.WindUp = s.now, f.pos, 1
	other.pos = [3]float64{f.pos[0] - 2.5, f.pos[1], f.pos[2]}
	was, turn := f.pos, b.turn
	s.pushOff(p, f, 4, false)
	if f.pos[0] <= other.pos[0] || flat(f.pos, was) == 0 {
		t.Errorf("it went from %v to %v, with a body at %v", was, f.pos, other.pos)
	}
	if b.from != f.pos || b.attack == nil || b.turn != turn {
		t.Errorf("its attack goes on from %v, and it stands at %v", b.from, f.pos)
	}
	// A skill's push moves a crowd: it goes past.
	s.placeMoved(f, was, f.yaw)
	s.knock(p, f, 4)
	if d := flat(f.pos, was); !near(d, 4) {
		t.Errorf("a skill's push went %v blocks past a body, want 4", d)
	}
}

func TestResistance(t *testing.T) {
	t.Parallel()
	far := func(kind int, from gear.Source, resists float64) float64 {
		s, p, f := pushAlone(t)
		if kind > 0 {
			f.kind = kind
		}
		f.loot = from
		if resists > 0 {
			n := poiseOn(s)
			n.Ranks.Common.Resists = resists
		}
		was := f.pos
		s.knock(p, f, 2)
		return flat(was, f.pos)
	}
	if d := far(0, gear.FromEnemy, 0); !near(d, 2) {
		t.Errorf("a common creature went %v of 2 blocks", d)
	}
	if d := far(0, gear.FromEnemy, 0.5); !near(d, 1) {
		t.Errorf("one that resists half went %v of 2 blocks", d)
	}
	if d := far(proto.CragTroll, gear.FromEnemy, 0); d <= 0 || d > 1 {
		t.Errorf("a Crag Troll went %v of 2 blocks", d)
	}
	for _, kind := range []int{proto.CrystalTrollBoss, proto.ElderOwlbear, proto.MossyRuinGolem, proto.BarfHound, proto.AshenDreadKnight} {
		if d := far(kind, gear.FromStrongEnemy, 0); d != 0 {
			t.Errorf("the boss %s went %v blocks", kindNames[kind], d)
		}
	}
	if d := far(0, gear.FromBoss, 0); d != 0 {
		t.Errorf("a dungeon's boss went %v blocks", d)
	}
	for name := range knockback.Built().Creatures {
		if _, ok := kindNumbers[name]; !ok {
			t.Errorf("%s has a line and is no creature of a fight", name)
		}
	}
	for kind, m := range manners {
		if m.big && knockback.Built().Creatures[kindNames[kind]].Resists < 0.5 {
			t.Errorf("the big %q hardly resists a push", kindNames[kind])
		}
	}
}

func TestABasicAttackPushesByItsWeight(t *testing.T) {
	t.Parallel()
	s, p, f := pushAlone(t)
	n := poiseOn(s)
	n.Weapons[progress.GreatAxe.ID()] = knockback.Weapon{Push: .75}
	was := f.pos
	s.basicPush(f, progress.SwordShield, 0, p.pos, s.now)
	s.basicPush(f, progress.GreatAxe, 1, p.pos, s.now) // a skill has its own
	if f.pos != was {
		t.Fatal("the Sword & Shield or a skill pushed as a basic attack")
	}
	axe := n.Weapons[progress.GreatAxe.ID()].Push
	s.basicPush(f, progress.GreatAxe, 0, p.pos, s.now)
	s.basicPush(f, progress.GreatAxe, 0, p.pos, s.now+n.BasicRest/2) // it rests
	if d := flat(was, f.pos); !near(d, axe) || axe == 0 {
		t.Errorf("two swings of the axe pushed %v, want %v once", d, axe)
	}
	s.basicPush(f, progress.GreatAxe, 0, p.pos, s.now+n.BasicRest)
	if d := flat(was, f.pos); !near(d, 2*axe) {
		t.Errorf("after its rest it is %v away, want %v", d, 2*axe)
	}
}

// The real blow and the real shot push, by numbers of the test's own: in the
// game every one is 0, to keep the balance of the weapons.
func TestABasicAttackInAFightPushes(t *testing.T) {
	t.Parallel()
	for _, w := range []progress.Type{progress.GreatAxe, progress.Crossbow, progress.SwordShield} {
		r := playWeapon(t, w)
		n := poiseOn(r.Server)
		n.Weapons[progress.GreatAxe.ID()] = knockback.Weapon{Push: .75}
		n.Weapons[progress.Crossbow.ID()] = knockback.Weapon{Push: .5}
		r.foe.pos = r.by(2, 0)
		was := r.foe.pos
		r.Handle(r.ann.number, proto.Strike{Skill: 0, Yaw: 0})
		pass(r.Server, 1)
		if hurtBy(r.foe) == 0 {
			t.Fatalf("the %s's basic attack hit nothing", w.ID())
		}
		want := r.knocks().Weapons[w.ID()].Push
		if d := flat(was, r.foe.pos); math.Abs(d-want) > 0.02 {
			t.Errorf("the %s's basic attack pushed %v, want %v", w.ID(), d, want)
		}
	}
}

// The combo and the slam of the Sword & Shield are locked (#606): they do not
// push. They drain poise as every weapon does.
func TestTheSwordAndShieldPushesNothing(t *testing.T) {
	t.Parallel()
	if w := knockback.Built().Weapons[progress.SwordShield.ID()]; w.Push != 0 || w.Poise == 0 {
		t.Errorf("it pushes %v and drains %v", w.Push, w.Poise)
	}
}

// Each skill with a drain of its own takes it in a real fight, once, on top of
// what its weapon's hit drains.
func TestAHeavySkillDrainsMore(t *testing.T) {
	t.Parallel()
	for _, f := range combatTypes() {
		w := knockback.Built().Weapons[f.ID()]
		for name, more := range w.Heavy {
			if name == knockback.Finisher {
				continue
			}
			n := 1 + slices.IndexFunc(combat.Of(f).Skills, func(k combat.Skill) bool { return k.ID == name })
			r := playWeapon(t, f)
			r.foe.loot = gear.FromStrongEnemy
			tune := poiseOn(r.Server)
			tune.Ranks.Strong.Poise = 1e6
			plain := w
			plain.Poise = 0
			tune.Weapons[f.ID()] = plain
			r.foe.pos = r.by(2, 0)
			r.use(n, r.foe.pos)
			pass(r.Server, 3)
			if hits := r.foe.poise.drained / more; hits < 1 || hits != math.Trunc(hits) {
				t.Errorf("%s's %s drained %v more, want a whole number of times %v", f.ID(), name, r.foe.poise.drained, more)
			}
		}
	}
}

// The last blow of a combo drains more than the ones before it.
func TestTheFinisherDrainsMore(t *testing.T) {
	t.Parallel()
	r := playWeapon(t, progress.SwordShield)
	r.foe.loot = gear.FromStrongEnemy
	n := poiseOn(r.Server)
	n.Ranks.Strong.Poise = 1e6
	n.Weapons[progress.SwordShield.ID()] = knockback.Weapon{Heavy: map[string]float64{knockback.Finisher: 7}}
	for step, want := range []float64{0, 0, 7} {
		r.foe.pos = r.by(1.5, 0)
		r.Handle(r.ann.number, proto.Strike{Combo: step, Yaw: 0})
		was := hurtBy(r.foe)
		pass(r.Server, 1.5)
		if hurtBy(r.foe) == was {
			t.Fatalf("blow %d hit nothing", step+1)
		}
		if got := r.foe.poise.drained; got != want {
			t.Errorf("after blow %d %v is drained, want %v", step+1, got, want)
		}
	}
}

// combatTypes gives the weapon types there are.
func combatTypes() (out []progress.Type) {
	for f := range progress.Types {
		if progress.Type(f).Built() {
			out = append(out, progress.Type(f))
		}
	}
	return
}

// As shipped, a boss breaks under blows, and a common creature never does.
func TestPoiseIsOnAsShipped(t *testing.T) {
	t.Parallel()
	for kind, breaks := range map[int]bool{proto.CrystalTrollBoss: true, proto.AcornSlinger: false} {
		s, who, foe := lone(t, 1, [3]float64{proto.SparX, groundsFloor, proto.SparZ})
		foe.kind, foe.loot, foe.health, foe.most = kind, gear.FromEnemy, 100000, 100000
		p := s.at(who[0])
		p.char.Hand = progress.GreatAxe
		for range 50 {
			s.hurtBy(p, foe, 10, s.now, proto.CauseBlow)
		}
		if foe.staggered(s.now) != breaks {
			t.Errorf("%s: staggered %v, want %v", kindNames[kind], !breaks, breaks)
		}
	}
}

// A ward that heals ends a stagger that is on, for the games too. A longer hold from something else stands.
func TestAResetEndsAStagger(t *testing.T) {
	t.Parallel()
	for _, held := range []float64{0, 1, 60} {
		s, who, foe := lone(t, 1, [3]float64{proto.SparX, groundsFloor, proto.SparZ})
		foe.kind = proto.CrystalTrollBoss
		if held > 0 {
			foe.parts.stopUntil = s.now + held
		}
		if !s.drainPoise(foe, 1e6, s.now) {
			t.Fatal("no stagger")
		}
		s.Events(who[0])
		s.now += .1
		s.healWard(&keepWard{run: &run{foes: []*thing{foe}}})
		if foe.poise != (poise{}) {
			t.Errorf("its poise is %+v", foe.poise)
		}
		until := map[int]float64{}
		for _, e := range s.Events(who[0]) {
			if e, ok := e.(proto.Status); ok {
				until[e.What] = e.Until
			}
		}
		want := map[int]float64{proto.StatusStaggered: s.now, proto.StatusOpen: s.now, proto.StatusHeld: max(s.now, foe.parts.stopUntil)}
		if held == 60 {
			delete(want, proto.StatusHeld)
		}
		if !maps.Equal(until, want) {
			t.Errorf("held %v: told %v, want %v", held, until, want)
		}
	}
}

func TestABreakAndTheReset(t *testing.T) {
	t.Parallel()
	s, who, foe := lone(t, 1, [3]float64{proto.SparX, groundsFloor, proto.SparZ})
	n := poiseOn(s)
	foe.kind, foe.health, foe.most = proto.CrystalTrollBoss, 100000, 100000
	full := s.stands(foe).Poise
	n.Weapons[progress.SwordShield.ID()] = knockback.Weapon{}
	untilWindUp(t, s, who[0], foe.id)
	p := s.at(who[0])
	hit := func() int {
		was := foe.health
		s.hurtBy(p, foe, 100, s.now, proto.CauseBlow)
		return was - foe.health
	}
	if s.drainPoise(foe, full-1, s.now) || !foe.brain.winding() || hit() != 100 {
		t.Fatal("it lost its attack, or took more harm, before its poise broke")
	}
	s.Events(who[0])
	broke := s.now
	if !s.drainPoise(foe, 1, s.now) || foe.brain.attack != nil {
		t.Fatal("its poise did not break, or its attack goes on")
	}
	var cancelled, held, open, staggered bool
	for _, e := range s.Events(who[0]) {
		switch e := e.(type) {
		case proto.Cancelled:
			cancelled = e.ID == foe.id
		case proto.Status:
			staggered = staggered || e.What == proto.StatusStaggered && e.Until == broke+n.Poise.Window
			held = held || e.What == proto.StatusHeld && e.Until == broke+n.Poise.Window
			open = open || e.What == proto.StatusOpen && e.Until == broke+n.Poise.Window && e.Amount == n.Poise.Harm
		}
	}
	if !cancelled || !held || !open || !staggered {
		t.Errorf("told: cancelled %v, held %v, open %v, staggered %v", cancelled, held, open, staggered)
	}
	if got := hit(); got != int(math.Round(100*n.Poise.Harm)) {
		t.Errorf("a hit of 100 in the window took %d", got)
	}
	was := foe.pos
	for s.now < broke+n.Poise.Window-0.06 {
		s.Tick(0.05)
		if foe.pos != was || foe.brain.attack != nil {
			t.Fatal("it moved or attacked while staggered")
		}
		if s.drainPoise(foe, full, s.now) {
			t.Fatal("it was staggered while staggered")
		}
	}
	for s.now < broke+n.Poise.Window+n.Poise.Immune-0.06 {
		s.Tick(0.05)
		if s.now > broke+n.Poise.Window && (s.drainPoise(foe, full, s.now) || hit() != 100) {
			t.Fatal("it was staggered, or took more harm, right after its stagger")
		}
	}
	s.now = broke + n.Poise.Window + n.Poise.Immune
	if s.drainPoise(foe, full-1, s.now) {
		t.Error("its poise did not come back full")
	}
	if s.drainPoise(foe, full-1, s.now+n.Poise.Refills) {
		t.Error("its poise did not fill up while nobody drained it")
	}
	if !s.drainPoise(foe, 1, s.now+n.Poise.Refills) {
		t.Error("it did not break again")
	}
}

// fourOnOne is four keepers who hit a boss as often as they can for a minute.
func fourOnOne(t *testing.T) (staggered, longest float64, landed int, all []proto.Event) {
	t.Helper()
	s, who, foe := lone(t, 4, [3]float64{proto.SparX, groundsFloor, proto.SparZ})
	n := poiseOn(s)
	foe.kind, foe.girth, foe.most = proto.CrystalTrollBoss, foes[proto.CrystalTrollBoss].girth, 1000000
	n.Weapons[progress.SwordShield.ID()] = knockback.Weapon{Push: 2, Poise: 100}
	run := 0.0
	for range 1200 {
		s.Tick(0.05)
		foe.health = foe.most
		for i, w := range who {
			p := s.at(w)
			p.health, p.down = p.most(), false
			sin, cos := math.Sincos(float64(i) * math.Pi / 2)
			s.Handle(w, proto.Moved{Pos: [3]float64{foe.pos[0] + 2.5*cos, groundsFloor, foe.pos[2] + 2.5*sin}})
			s.hurtBy(p, foe, 1, s.now, proto.CauseBlow)
			s.basicPush(foe, progress.SwordShield, 0, p.pos, s.now)
		}
		if foe.staggered(s.now) {
			staggered, run = staggered+0.05, run+0.05
		} else {
			run = 0
		}
		longest = max(longest, run)
		for _, e := range s.Events(who[0]) {
			switch e.(type) {
			case proto.Landed:
				landed++
			case proto.Clock:
				continue
			}
			all = append(all, e)
		}
	}
	return
}

func TestFourKeepersCannotLockABoss(t *testing.T) {
	t.Parallel()
	staggered, longest, landed, all := fourOnOne(t)
	n := knockback.Built().Poise
	if share, most := staggered/60, n.Window/(n.Window+n.Immune)*1.2; share == 0 || share > most {
		t.Errorf("it was staggered %.2f of the time, want more than 0 and at most %.2f", share, most)
	}
	if longest > n.Window+0.06 {
		t.Errorf("one stagger lasted %v s", longest)
	}
	if landed < 8 {
		t.Errorf("it landed %d attacks in a minute", landed)
	}
	// The same fight again is the same to the last message.
	if _, _, _, again := fourOnOne(t); !reflect.DeepEqual(all, again) {
		t.Error("the same fight went another way")
	}
}

// The end boss can be staggered as every boss can, once he has poise: he has
// none as shipped.
func TestTheEndBossIsStaggered(t *testing.T) {
	t.Parallel()
	s, _, r := arenaServer(t)
	if p := s.stands(r.delve.boss.t).Poise; p != 0 {
		t.Errorf("as shipped he has poise %v", p)
	}
	n := poiseOn(s)
	n.Ranks.EndBoss.Poise = 200
	boss := r.delve.boss.t
	for range 400 {
		if boss.brain.winding() {
			break
		}
		s.Tick(0.05)
	}
	at := boss.pos
	if !boss.brain.winding() || !s.drainPoise(boss, s.stands(boss).Poise, s.now) || boss.brain.attack != nil {
		t.Fatal("its attack was not stopped")
	}
	for end := s.now + n.Poise.Window - 0.06; s.now < end; {
		s.Tick(0.05)
		if boss.brain.attack != nil {
			t.Fatal("it attacked while staggered")
		}
	}
	for end := s.now + 6; s.now < end && boss.brain.attack == nil; {
		s.Tick(0.05)
	}
	if boss.brain.attack == nil || boss.pos != at {
		t.Error("it did not go on after its stagger, or it moved")
	}
}

// One who comes later is told of a stagger that is on.
func TestALateKeeperIsToldOfAStagger(t *testing.T) {
	t.Parallel()
	s, _, foe := lone(t, 1, [3]float64{proto.SparX, groundsFloor, proto.SparZ})
	poiseOn(s)
	foe.kind = proto.CrystalTrollBoss
	s.drainPoise(foe, 1e6, s.now)
	what := map[int]int{}
	for _, e := range s.thingStates(foe) {
		what[e.(proto.Status).What]++
	}
	if !maps.Equal(what, map[int]int{proto.StatusHeld: 1, proto.StatusOpen: 1, proto.StatusStaggered: 1}) {
		t.Errorf("told %v", what)
	}
}

// A creature that Boo scares does not run while it is staggered.
func TestPoiseStopsFlightFromBoo(t *testing.T) {
	t.Parallel()
	s, p, f := pushAlone(t)
	poiseOn(s)
	f.loot = gear.FromStrongEnemy
	if !s.drainPoise(f, 1000, s.now) {
		t.Fatal("no stagger")
	}
	was := f.pos
	f.brain.at = s.now
	s.now += .05
	s.runsFrom(f, flight{from: p.pos, until: s.now + 1})
	if was != f.pos {
		t.Fatal("ran away while staggered")
	}
}

// The Twin Daggers' second cut pushes too, when only it hits.
func TestBasicAttackSecondCutPushes(t *testing.T) {
	t.Parallel()
	r := playWeapon(t, progress.TwinDaggers)
	poiseOn(r.Server).Weapons[progress.TwinDaggers.ID()] = knockback.Weapon{Push: .1} // 0 in the game
	r.foe.pos = r.by(-5, 0)
	r.Handle(r.ann.number, proto.Strike{Skill: 0, Yaw: 0})
	for end := r.now + 1; len(r.parts.dues) == 0 && r.now < end; {
		r.Tick(.02)
	}
	r.foe.pos = r.by(2, 0)
	was := r.foe.pos
	pass(r.Server, .2)
	if hurtBy(r.foe) == 0 {
		t.Fatal("second cut missed")
	}
	if d := flat(was, r.foe.pos); math.Abs(d-.1) > .001 {
		t.Fatalf("second cut pushed %g blocks", d)
	}
}

// Every creature that has poise loses the attack it winds up, with its ground,
// as its poise breaks, and attacks again after. Nothing is left stuck: neither
// its wind-up, nor its special, nor what comes after.
func TestEveryCreatureGoesOnAfterAStagger(t *testing.T) {
	t.Parallel()
	for name := range knockback.Built().Creatures {
		kind := kindNumbers[name]
		for _, after := range []int{1, 3} { // the attack that is broken
			s, who, foe := lone(t, 1, [3]float64{proto.SparX, groundsFloor, proto.SparZ})
			foe.kind, foe.girth, foe.loot = kind, foes[kind].girth, gear.FromStrongEnemy
			foe.health, foe.most = 100000, 100000
			p := s.at(who[0])
			begins := func() bool {
				last := foe.brain.start
				was := foe.brain.attack
				for end := s.now + 30; s.now < end; {
					s.Tick(0.05)
					p.health, p.down = p.most(), false
					if b := foe.brain; b.attack != nil && (was == nil || b.start != last) && b.winding() && !b.thrown(s.now) {
						return true
					} else if b.attack == nil {
						was = nil
					}
				}
				return false
			}
			for range after {
				if !begins() {
					t.Fatalf("%s never attacked", kindNames[kind])
				}
			}
			s.Events(who[0])
			if !s.drainPoise(foe, 1e6, s.now) {
				t.Fatalf("%s has no poise", kindNames[kind])
			}
			until, told := foe.poise.until, false
			for _, e := range s.Events(who[0]) {
				if c, ok := e.(proto.Cancelled); ok && c.ID == foe.id {
					told = true
				}
			}
			if !told || foe.brain.attack != nil {
				t.Errorf("%s, attack %d: told that its ground is gone: %v, and its attack is %v", kindNames[kind], after, told, foe.brain.attack != nil)
			}
			if !begins() || s.now < until || s.now > until+8 {
				t.Errorf("%s, attack %d: it attacked again %.1f s after its stagger", kindNames[kind], after, s.now-until)
			}
		}
	}
}

// A keeper who arrives in a stagger with a shorter hold and a longer glow is
// told of each state once.
func TestLateKeeperStaggerWithHoldAndGlow(t *testing.T) {
	t.Parallel()
	s, who, foe := lone(t, 1, [3]float64{proto.SparX, groundsFloor, proto.SparZ})
	foe.kind = proto.CrystalTrollBoss
	s.stop(foe, s.at(who[0]), 1, s.now)
	s.giantGlows(&giant{glows: foe, glowEnd: s.now + giantGlow})
	s.drainPoise(foe, 1e6, s.now)
	s.now += 0.1
	var states []int
	for _, event := range s.thingStates(foe) {
		e := event.(proto.Status)
		states = append(states, e.What)
		if e.What == proto.StatusHeld && e.Until < foe.poise.until || e.What == proto.StatusOpen && (e.Until != foe.parts.openUntil || e.Amount != openHarm) {
			t.Errorf("wrong replay %+v", e)
		}
	}
	if !slices.Equal(states, []int{proto.StatusStaggered, proto.StatusHeld, proto.StatusOpen}) {
		t.Errorf("replayed %v", states)
	}
}
