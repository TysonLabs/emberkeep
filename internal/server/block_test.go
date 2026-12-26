package server

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/creature"
	"github.com/TysonLabs/emberkeep/internal/fluidity"
	"github.com/TysonLabs/emberkeep/internal/gear"
	"github.com/TysonLabs/emberkeep/internal/knockback"
	"github.com/TysonLabs/emberkeep/internal/loot"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// aimed starts an attack of a creature whose ground is under a keeper, who
// stands two blocks from it and looks a way off it, in radians. It gives when
// it lands.
func aimed(s *Server, foe *thing, p *player, a *creature.Attack, off float64) float64 {
	at := [3]float64{foe.pos[0] + 2, foe.pos[1], foe.pos[2]}
	for range 2 {
		s.Handle(p.number, proto.Moved{Pos: at, Yaw: math.Pi + off})
	}
	p.health = p.most()
	foe.brain.attack = nil
	s.startAttack(foe, a, 0, []combat.Area{{Form: combat.Circle, At: at, Radius: 3}}, 0, 20)
	s.Events(p.number)
	return foe.brain.hitAt()
}

// felt is what a keeper lost to a landing, whether it was a parry, and what
// else they were told.
func felt(s *Server, p *player, at float64) (lost int, parried bool, all []proto.Event) {
	passTo(s, at)
	all = s.Events(p.number)
	return p.most() - p.health, len(eventsOf[proto.Parried](all)) > 0, all
}

func blockRoom(t *testing.T) (*Server, *player, *thing) {
	s, who, foe := lone(t, 1, [3]float64{proto.SparX, groundsFloor, proto.SparZ})
	return s, s.at(who[0]), foe
}

func TestABlockHalvesAndAParryTurnsAway(t *testing.T) {
	t.Parallel()
	b := fluidity.Tuned().Block
	in := b.ParryMS/1000 - 0.02
	for _, c := range []struct {
		name   string
		attack *creature.Attack
		before float64 // how long before the landing the button goes down
		off    float64
		do     func(s *Server, p *player)
		share  float64
		parry  bool
	}{
		{"no block", creature.StoneSweep, -1, 0, nil, 1, false},
		{"held", creature.StoneSweep, 1, 0, nil, 0.5, false},
		{"just too soon", creature.StoneSweep, b.ParryMS/1000 + 0.06, 0, nil, 0.5, false},
		{"in time", creature.StoneSweep, in, 0, nil, 0, true},
		{"at the last moment", creature.StoneSweep, 0.01, 0, nil, 0, true},
		{"at the edge of the front", creature.StoneSweep, in, 59 * math.Pi / 180, nil, 0, true},
		{"from the side", creature.StoneSweep, in, 62 * math.Pi / 180, nil, 1, false},
		{"from behind", creature.StoneSweep, 1, math.Pi, nil, 1, false},
		{"a slam", creature.RuinStomp, in, 0, nil, 0.5, false},
		{"a shot", creature.StaffBolt, in, 0, nil, 0.5, false},
		{"let go", creature.StoneSweep, 1, 0, func(s *Server, p *player) { s.Handle(p.number, proto.Block{}) }, 1, false},
		{"a strike", creature.StoneSweep, 1, 0, func(s *Server, p *player) { s.Handle(p.number, proto.Strike{}) }, 1, false},
		{"a roll that was", creature.StoneSweep, 1.2, 0, func(s *Server, p *player) { s.Handle(p.number, proto.Motion{What: proto.MotionRoll}) }, 1, false},
		{"weapon away", creature.StoneSweep, 1, 0, func(s *Server, p *player) { s.Handle(p.number, proto.Stance{}) }, 1, false},
		{"up again without letting go", creature.StoneSweep, 0.5, 0, func(s *Server, p *player) {
			s.Handle(p.number, proto.Strike{})
			pass(s, 0.4)
			s.Handle(p.number, proto.Block{On: true})
		}, 0.5, false},
		{"tapping", creature.StoneSweep, 0.5, 0, func(s *Server, p *player) {
			for range 4 {
				pass(s, 0.1)
				s.Handle(p.number, proto.Block{})
				s.Handle(p.number, proto.Block{On: true})
			}
		}, 0.5, false},
		{"another weapon", creature.StoneSweep, 1, 0, func(s *Server, p *player) {
			s.Handle(p.number, proto.Block{})
			p.char.Hand = progress.Bow
			s.Handle(p.number, proto.Block{On: true})
		}, 1, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			s, p, foe := blockRoom(t)
			at := aimed(s, foe, p, c.attack, c.off)
			if c.before > 0 {
				pass(s, at-c.before-s.now)
				s.Handle(p.number, proto.Block{On: true})
			}
			if c.do != nil {
				c.do(s, p)
			}
			lost, parried, _ := felt(s, p, at)
			want := int(math.Round(20 * c.share))
			if lost != want || parried != c.parry {
				t.Errorf("lost %d, parried %v; want %d, %v", lost, parried, want, c.parry)
			}
		})
	}
}

// Raise Shield and a held block: the better of the two and not both, and one
// that ends leaves the other.
func TestABlockAndARaiseShieldDoNotAdd(t *testing.T) {
	t.Parallel()
	s, p, foe := blockRoom(t)
	raise, _ := skillOf(t, progress.SwordShield, "raise_shield")
	at := aimed(s, foe, p, creature.StoneSweep, 0)
	s.raise(p, blow{skill: raise, lands: s.now})
	s.Handle(p.number, proto.Block{On: true})
	best := int(math.Round(20 * min(raise.Guard.Share, fluidity.Tuned().Block.HarmShare)))
	if lost, _, _ := felt(s, p, at); lost != best {
		t.Errorf("both took off all but %d, want %d", lost, best)
	}
	s.raise(p, blow{skill: raise, lands: s.now})
	s.Events(p.number)
	s.Handle(p.number, proto.Block{})
	if g := events[proto.Guarded](s, p.number); len(g) != 1 || g[0].Until != p.guardUntil || p.guard == nil {
		t.Errorf("letting go told %+v, and the raised shield is %v", g, p.guard)
	}
}

// Others see a block with a far end, and again as it goes down, whatever
// lowers it. One who comes later is told too.
func TestOthersAreToldOfABlock(t *testing.T) {
	t.Parallel()
	s, ann, bob, _ := fight(t)
	p := s.at(ann.who)
	down := map[string]func(){
		"let go":     func() { s.Handle(ann.who, proto.Block{}) },
		"strike":     func() { s.Handle(ann.who, proto.Strike{}) },
		"cancel":     func() { s.Handle(ann.who, proto.Roll{}) },
		"put away":   func() { s.Handle(ann.who, proto.Stance{}) },
		"warp":       func() { s.Handle(ann.who, proto.Travel{To: proto.Workshop}) },
		"knock down": func() { p.down = true; s.dropBlows(p); p.down = false },
	}
	for _, how := range []string{"let go", "strike", "cancel", "put away", "knock down", "warp"} {
		s.Handle(ann.who, proto.Stance{Fighting: true})
		s.Handle(ann.who, proto.Block{})
		s.Events(bob.who)
		s.Handle(ann.who, proto.Block{On: true})
		s.Handle(ann.who, proto.Block{On: true}) // said twice, told once
		if g := events[proto.Guarded](s, bob.who); len(g) != 1 || g[0].Who != ann.who || g[0].Until < s.now+3600 {
			t.Fatalf("%s: raised, bob is told %+v", how, g)
		}
		late := &player{}
		s.tellStates(late, p)
		if g := eventsOf[proto.Guarded](late.out); len(g) != 1 || g[0].Until < s.now+3600 {
			t.Errorf("%s: one who comes later is told %+v", how, g)
		}
		down[how]()
		if p.block.up {
			t.Errorf("%s: the shield is still up", how)
		}
		if g := events[proto.Guarded](s, bob.who); len(g) != 1 || g[0].Until > s.now {
			t.Errorf("%s: lowered, bob is told %+v", how, g)
		}
		pass(s, 1)
	}
}

// A parry makes a common creature reel, and one of a rank lose a third of its
// poise. The keeper's next blow is a counter, once.
func TestWhatAParryDoes(t *testing.T) {
	t.Parallel()
	parry := func(t *testing.T, s *Server, p *player, foe *thing) []proto.Event {
		t.Helper()
		s.Handle(p.number, proto.Block{})
		pass(s, 1)
		at := aimed(s, foe, p, creature.StoneSweep, 0)
		pass(s, at-0.1-s.now)
		s.Handle(p.number, proto.Block{On: true})
		lost, parried, all := felt(s, p, at)
		if !parried || lost != 0 {
			t.Fatalf("no parry: lost %d", lost)
		}
		return all
	}
	t.Run("common", func(t *testing.T) {
		s, p, foe := blockRoom(t)
		parry(t, s, p, foe)
		if !foe.staggered(s.now+0.9) || foe.staggered(s.now+1.05) {
			t.Errorf("it reels from %v to %v at %v", foe.poise.from, foe.poise.until, s.now)
		}
	})
	t.Run("strong", func(t *testing.T) {
		s, p, foe := blockRoom(t)
		foe.loot, foe.health, foe.most = gear.FromBoss, 1e6, 1e6
		full := s.stands(foe).Poise
		for i := 1; i <= 3; i++ {
			parry(t, s, p, foe)
			if i < 3 && (foe.staggered(s.now) || math.Abs(foe.poise.drained-0.34*full*float64(i)) > 1e-6) {
				t.Errorf("after %d parries it lost %v of %v", i, foe.poise.drained, full)
			}
		}
		if !foe.staggered(s.now) {
			t.Error("three parries do not break it")
		}
	})
	t.Run("the counter", func(t *testing.T) {
		s, p, foe := blockRoom(t)
		foe.health, foe.most = 1000, 1000
		all := parry(t, s, p, foe)
		told := 0.0
		for _, e := range eventsOf[proto.Status](all) {
			if e.What == proto.StatusCounter && e.Who == p.number {
				told = e.Until
			}
		}
		if told != p.block.counter || told < s.now+3 {
			t.Errorf("told of a counter until %v", told)
		}
		foe.brain.attack, foe.poise = nil, poise{}
		plain := combat.SwordAndShield.Blow(0, 0, fluidity.Tuned()).Harm
		for i, want := range []int{proto.CritCounter, proto.CritNone} {
			foe.brain.ready = s.now + 10
			s.Events(p.number)
			s.Handle(p.number, proto.Strike{Yaw: math.Pi})
			pass(s, 0.6)
			hurts := events[proto.Hurt](s, p.number)
			if len(hurts) != 1 || hurts[0].Crit != want {
				t.Fatalf("blow %d: %+v", i+1, hurts)
			}
			if i == 0 && hurts[0].Harm < plain*3/2 {
				t.Errorf("the counter took %d, a blow %d", hurts[0].Harm, plain)
			}
		}
	})
	t.Run("too late", func(t *testing.T) {
		s, p, foe := blockRoom(t)
		parry(t, s, p, foe)
		if _, crit := s.critical(p, 10, p.block.counter); crit != proto.CritNone {
			t.Error("a counter never ends")
		}
	})
}

// Every hit leaves the end boss's poise alone. Parries and rolls through his
// attacks break it, and it does not refill between them.
func TestGoodTimingBreaksTheEndBoss(t *testing.T) {
	t.Parallel()
	s, ann, r := arenaServer(t)
	p, boss := s.at(ann.who), r.delve.boss.t
	s.hitPoise(p, boss, s.now, proto.CauseBlow)
	s.heavyPoise(boss, progress.SwordShield, 1, false, s.now)
	s.drainPoise(boss, 1e6, s.now)
	if boss.poise.drained != 0 || boss.staggered(s.now) {
		t.Fatal("a hit drains him")
	}
	roll := s.knocks().Poise.Roll
	through := func(off float64) {
		s.now += 30 // far more than refills_after_s
		p.safeUntil = 0
		boss.brain.attack = nil
		at := [3]float64{boss.pos[0], boss.pos[1], boss.pos[2] + 5}
		s.startAttack(boss, creature.ElementalSlam, 0, []combat.Area{{Form: combat.Circle, At: at, Radius: 2}}, 0, 1)
		s.Handle(p.number, proto.Moved{Pos: at})
		at[0] += off
		s.Handle(p.number, proto.Moved{Pos: at})
		lands := s.now
		p.rolled, p.hasRolled = lands-0.2, true
		s.landAttack(boss, lands)
	}
	through(6)
	if boss.poise.drained != 0 {
		t.Error("stepping out drained him")
	}
	n := int(math.Ceil(1/roll - 1e-9))
	for i := 1; i <= n; i++ {
		if boss.staggered(s.now) {
			t.Fatalf("%d rolls broke him, want %d", i-1, n)
		}
		through(0)
	}
	if !boss.staggered(s.now) {
		t.Errorf("%d rolls through his attacks do not break him: %+v", n, boss.poise)
	}
}

// Two keepers who roll through one blow drain it once.
func TestABlowIsRolledThroughOnce(t *testing.T) {
	t.Parallel()
	s, who, foe := lone(t, 2, [3]float64{proto.SparX, groundsFloor, proto.SparZ})
	foe.loot = gear.FromStrongEnemy
	at := 0.0
	for _, w := range who {
		at = aimed(s, foe, s.at(w), creature.StoneSweep, 0)
	}
	for _, w := range who {
		p := s.at(w)
		p.rolled, p.hasRolled = at-0.2, true
	}
	passTo(s, at)
	if want := s.stands(foe).Poise * s.knocks().Poise.Roll; math.Abs(foe.poise.drained-want) > 1e-9 {
		t.Errorf("drained %v, want %v", foe.poise.drained, want)
	}
}

// In a duel a block and a parry both let half through. A parry slows the
// rival a moment and never twice in a row.
func TestAParryInADuelLocksNobody(t *testing.T) {
	t.Parallel()
	s, all := duelists(t, 2)
	a, b := all[0], all[1]
	begin(t, s, 1, true, true, a, b)
	body := s.duel.bodies[b]
	face := func(p, o *player) {
		p.yaw = math.Atan2(o.pos[2]-p.pos[2], o.pos[0]-p.pos[0])
	}
	face(a, b)
	face(b, a)
	hit := func() int {
		was := b.health
		s.duelStruck(a, body, 20, s.now, true)
		return was - b.health
	}
	whole := hit()
	s.Handle(b.number, proto.Block{On: true})
	pass(s, 0.05)
	half := hit()
	if half != int(math.Round(float64(whole)/2)) {
		t.Errorf("a parry let %d of %d through", half, whole)
	}
	until := a.parts.slowUntil
	if until <= s.now || until > s.now+1 {
		t.Errorf("the rival is slow until %v at %v", until, s.now)
	}
	if hit(); a.parts.slowUntil != until {
		t.Error("a second parry slowed him again")
	}
	pass(s, 0.5)
	if got := hit(); got != half {
		t.Errorf("a block let %d through, want %d", got, half)
	}
}

// Each boss has something to parry, and what is only blocked stays so.
func TestWhatCanBeParried(t *testing.T) {
	t.Parallel()
	for kind, m := range manners {
		if s := (&thing{kind: kind}); knockback.Built().Creatures[kindNames[s.kind]].Resists == 1 && !m.attack.Parry && (m.special == nil || !m.special.Parry) {
			t.Errorf("nothing of %s can be parried", kindNames[kind])
		}
	}
	for _, a := range creature.Attacks {
		if a.Parry && (a.Speed > 0 || a.Throw > 0 || a.Around && a.Form == combat.Circle) {
			t.Errorf("%s is a shot or a burst and can be parried", a.Name)
		}
	}
}

func TestABlockEndsOnWeaponChange(t *testing.T) {
	t.Parallel()
	for _, equip := range []bool{false, true} {
		s, ann, bob, _ := fight(t)
		p := s.at(ann.who)
		s.Handle(p.number, proto.Block{On: true})
		s.Events(bob.who)
		if equip {
			id := give(s, p.number, gear.Piece{Slot: loot.MainHand, Rarity: loot.Uncommon, Line: gear.Ranged})
			s.Handle(p.number, proto.Equip{Piece: id})
		} else {
			s.Handle(p.number, proto.SetWeapon{Family: progress.Bow})
		}
		if p.char.Hand != progress.Bow {
			t.Fatalf("equip %v: weapon did not change", equip)
		}
		if g := events[proto.Guarded](s, bob.who); p.block.up || len(g) != 1 || g[0].Until > s.now {
			t.Errorf("equip %v: blocking %v, observer heard %+v", equip, p.block.up, g)
		}
	}
}

func TestOthersAreToldOfABlockEndingOnDisconnect(t *testing.T) {
	t.Parallel()
	s, ann, bob, _ := fight(t)
	s.Handle(ann.who, proto.Block{On: true})
	s.Events(bob.who)
	s.Leave(ann.who)
	if g := events[proto.Guarded](s, bob.who); len(g) != 1 || g[0].Until > s.now {
		t.Errorf("observer keeps the block across a reconnect: %+v", g)
	}
}

func TestWhatAParryDoesToCircleSkills(t *testing.T) {
	t.Parallel()
	for _, id := range []string{"shield_bang", "spin_slash"} {
		s, p, foe := blockRoom(t)
		at := aimed(s, foe, p, creature.StoneSweep, 0)
		passTo(s, at)
		s.parried(p, foe, s.now)
		skill, n := skillOf(t, progress.SwordShield, id)
		s.Events(p.number)
		s.hit(p, blow{family: progress.SwordShield, skill: skill, n: n, lands: s.now})
		if hits := events[proto.Hurt](s, p.number); len(hits) != 1 || hits[0].Crit != proto.CritNone || p.block.counter <= s.now {
			t.Errorf("%s: hits %+v, counter until %v", id, hits, p.block.counter)
		}
	}
}

func TestWhatAParryDoesAfterLeavingSparring(t *testing.T) {
	t.Parallel()
	s, p, foe := blockRoom(t)
	s.parried(p, foe, s.now)
	s.Events(p.number)
	s.Handle(p.number, proto.Spar{Act: proto.SparLeave})
	for _, e := range events[proto.Status](s, p.number) {
		if e.What == proto.StatusCounter && e.Until <= s.now && p.block.counter == 0 {
			return
		}
	}
	t.Fatalf("counter did not end on leaving: until %v", p.block.counter)
}

// A blow that a shield halves and one that is parried are both a fight, so
// nobody rests in the middle of one (#670). Drinking leaves the shield up.
func TestABlockAndARestAndADrink(t *testing.T) {
	t.Parallel()
	for name, before := range map[string]float64{"block": 0.5, "parry": 0.1} {
		s, p, foe := blockRoom(t)
		at := aimed(s, foe, p, creature.StoneSweep, 0)
		pass(s, at-before-s.now)
		p.foughtAt = s.now - 100
		s.Handle(p.number, proto.Block{On: true})
		_, parried, _ := felt(s, p, at)
		if parried != (name == "parry") {
			t.Fatalf("%s: parried %v", name, parried)
		}
		if p.foughtAt < at-0.1 {
			t.Errorf("%s: it is no fight: last fought at %v, the blow was at %v", name, p.foughtAt, at)
		}
		p.health = p.most() / 2
		was := p.health
		s.Handle(p.number, proto.Drink{})
		if p.health <= was || !p.block.up || !p.block.button {
			t.Errorf("%s: a drink behind the shield: health %d from %d, block %+v", name, p.health, was, p.block)
		}
	}
}

// A counter that takes a boss past a notch gives its orbs, and once.
func TestABlockAndTheOrbsOfANotch(t *testing.T) {
	t.Parallel()
	s, pk, _, cs := trollServer(t, "Ann")
	boss := meetBoss(t, s, cs[0], pk)
	s.scene.NoHarm = true
	pass(s, sparCue)
	p := s.at(cs[0].who)
	p.flask.charges, p.orbs = 4, nil
	s.rolls = sameRoll(0.5) // 3 a notch
	p.char.Hand, p.fighting = progress.SwordShield, true
	boss.health = boss.most*3/4 + 2
	for i, want := range []int{proto.CritCounter, proto.CritNone} {
		p.pos = [3]float64{boss.pos[0] - boss.girth - 1, boss.pos[1], boss.pos[2]}
		p.prev, p.yaw = p.pos, 0
		if i == 0 {
			s.parried(p, boss, s.now)
		}
		sk := combat.SwordAndShield.Blow(0, 0, fluidity.Tuned())
		swing := blow{family: progress.SwordShield, skill: sk, reach: 6, from: p.pos, lands: s.now}
		s.Events(p.number)
		s.hit(p, swing)
		if hurts := events[proto.Hurt](s, p.number); len(hurts) != 1 || hurts[0].Crit != want {
			t.Fatalf("blow %d: %+v", i+1, hurts)
		}
		if len(p.orbs) != 3 {
			t.Errorf("%d orbs after blow %d, want 3", len(p.orbs), i+1)
		}
	}
}
