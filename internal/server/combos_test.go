package server

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/aggro"
	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/combos"
	"github.com/TysonLabs/emberkeep/internal/creature"
	"github.com/TysonLabs/emberkeep/internal/heroic"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// bossDid is what a boss was heard to do, each at its own time.
type bossDid struct {
	ups    []proto.WindUp
	landed []float64
	opened []proto.Opened
	broken int
	roars  []proto.Status
}

// bossWatched ticks on, with a keeper no blow brings down, and gives what a boss did.
func bossWatched(s *Server, who int, foe *thing, secs float64) (out bossDid) {
	for range int(math.Round(secs / 0.05)) {
		s.players[who-1].health = 1000
		s.Tick(0.05)
		for _, e := range s.Events(who) {
			switch e := e.(type) {
			case proto.WindUp:
				if n := len(out.ups); e.ID == foe.id && (n == 0 || out.ups[n-1].Start != e.Start) {
					out.ups = append(out.ups, e) // a splash's three circles are one blow
				}
			case proto.Landed:
				out.landed = append(out.landed, e.At)
			case proto.Opened:
				out.opened = append(out.opened, e)
			case proto.Cancelled:
				out.broken++
			case proto.Status:
				if e.Thing == foe.id && e.What == proto.StatusRoar {
					out.roars = append(out.roars, e)
				}
			}
		}
	}
	return out
}

// goes on until a boss's fight comes to a step of its first combo, and gives
// the server as that step's wind-up has just started.
func comboAt(t *testing.T, kind, step int) (*Server, int, *thing) {
	t.Helper()
	s, who, foe := bogFoe(t, kind, manners[kind].attack.Range*0.9)
	for range 400 {
		s.players[who-1].health = 1000
		s.Tick(0.05)
		if c := &foe.brain.course; c.move != nil && len(c.move.Steps) > 1 && c.step == step && foe.brain.attack != nil && foe.brain.start == s.now {
			fightHeard(s, who)
			return s, who, foe
		}
	}
	t.Fatalf("kind %d never came to step %d of a combo", kind, step)
	return nil, 0, nil
}

// Every boss makes its moves in their order. Each blow has its own warning
// that lasts to its hit, longer by its delay; only the last opens it, for at
// least 1.2 s, and no wind-up starts before that is over.
func TestBossesMakeTheirCombos(t *testing.T) {
	t.Parallel()
	for kind, boss := range movesOf {
		for _, half := range []bool{false, true} {
			s, who, foe := bogFoe(t, kind, manners[kind].attack.Range*0.9)
			if half {
				foe.brain.course.half = true
			}
			got := bossWatched(s, who, foe, 40)
			i, opens := 0, 0
			moves := boss.Moves(half)
			for n := 0; n < 2*len(moves) && i < len(got.ups) && opens < len(got.opened); n++ {
				m := moves[n%len(moves)]
				for j, step := range m.Steps {
					if i >= len(got.ups) || i >= len(got.landed) {
						t.Fatalf("%s: only %d blows in 40 s", boss.Creature, i)
					}
					w, a := got.ups[i], step.Blow()
					want := a.WindUp + step.Delay
					if w.Attack != a.ID || a.Lob == 0 && math.Abs(w.WindUp-want) > 1e-9 || w.WindUp < combos.LeastWarn {
						t.Errorf("%s: blow %d is %d after %v s; want %s after %v", boss.Creature, i, w.Attack, w.WindUp, a.Name, want)
					}
					if hit := got.landed[i]; math.Abs(hit-w.Start-w.WindUp) > 1e-9 {
						t.Errorf("%s: %s hits %v s into a warning of %v", boss.Creature, a.Name, hit-w.Start, w.WindUp)
					}
					if j > 0 {
						if gap := w.Start - got.landed[i-1]; gap < step.After-1e-9 || gap > step.After+0.051 {
							t.Errorf("%s: %s follows %v s after the hit before, want %v", boss.Creature, a.Name, gap, step.After)
						}
					}
					i++
				}
				o := got.opened[opens]
				opens++
				if rest := o.Until - got.landed[i-1]; o.At != got.landed[i-1] || rest < combos.LeastRest || math.Abs(rest-m.Rest) > 1e-9 {
					t.Errorf("%s: move %d opens it for %v s from %v; it hit at %v", boss.Creature, n, rest, o.At, got.landed[i-1])
				}
				if i < len(got.ups) && got.ups[i].Start < o.Until-1e-9 {
					t.Errorf("%s: it winds up again %v s before its rest is over", boss.Creature, o.Until-got.ups[i].Start)
				}
			}
			if opens < 2*len(moves) {
				t.Errorf("%s (half %v): %d moves in 40 s, want at least %d", boss.Creature, half, opens, 2*len(moves))
			}
		}
	}
}

// A combo is over at once when the boss's poise breaks, whether in a wind-up
// or between two blows, and when its target is gone.
func TestWhatEndsACombo(t *testing.T) {
	t.Parallel()
	for name, end := range map[string]func(s *Server, who int, foe *thing){
		"a break of its poise": func(s *Server, _ int, foe *thing) { s.wear(foe, 1, s.now) },
		"a target who is down": func(s *Server, who int, _ *thing) { s.players[who-1].down = true },
	} {
		for _, after := range []bool{false, true} {
			s, who, foe := comboAt(t, proto.AshenDreadKnight, 0)
			if after {
				bossWatched(s, who, foe, foe.brain.hitAt()-s.now+0.05)
			}
			end(s, who, foe)
			got := bossWatched(s, who, foe, 1.5)
			if len(got.ups) != 0 {
				t.Errorf("%s (after a hit: %v): the combo goes on with %v", name, after, got.ups)
			}
			if after && len(got.opened) != 1 {
				t.Errorf("%s after a hit: it is opened %d times, want once", name, len(got.opened))
			}
			if foe.brain.course.move != nil {
				t.Errorf("%s (after a hit: %v): the combo is still under way", name, after)
			}
		}
	}
}

// The next blow of a combo starts only where any attack may: its target is
// near enough, seen, on its floor, in its leash and not lost, and a leap has
// room all the way. If not, the blow that hit opens it, and it goes on to its
// next move as after a single one.
func TestAComboGoesOnOnlyWhereAnAttackMayStart(t *testing.T) {
	t.Parallel()
	away := func(s *Server, who int, foe *thing, d float64) {
		p := s.players[who-1]
		p.pos = [3]float64{foe.pos[0] + d, foe.pos[1], foe.pos[2]}
		p.prev = p.pos
	}
	reach := creature.StoneSlam.Range + stepSlack
	for name, c := range map[string]struct {
		change func(s *Server, who int, foe *thing)
		goes   bool
	}{
		"as it is":                {func(*Server, int, *thing) {}, true},
		"just out of reach":       {func(s *Server, who int, foe *thing) { away(s, who, foe, reach-0.1) }, true},
		"far out of reach":        {func(s *Server, who int, foe *thing) { away(s, who, foe, reach+0.1) }, false},
		"a target who is hidden":  {func(s *Server, who int, _ *thing) { s.players[who-1].parts.hiddenUntil = s.now + 9 }, false},
		"a fight that is waiting": {func(s *Server, _ int, foe *thing) { foe.run.calm = s.now + 9 }, false},
		"a wall in the leap's way": {func(s *Server, who int, foe *thing) {
			away(s, who, foe, 4)
			at := [3]float64{foe.pos[0] + 2.5, foe.pos[1], foe.pos[2]}
			s.parts.solids = append(s.parts.solids, &solid{in: foe.in, until: s.now + 9, area: combat.Area{Form: combat.Circle, At: at, Radius: 0.5}})
		}, false},
	} {
		s, who, foe := comboAt(t, proto.ObsidianGargoyle, 0)
		step := foe.brain.course.move.Steps[1]
		bossWatched(s, who, foe, foe.brain.hitAt()+step.After-s.now-0.05)
		c.change(s, who, foe)
		got := bossWatched(s, who, foe, 0.1)
		if goes := len(got.ups) == 1 && got.ups[0].Attack == creature.StoneSlam.ID; goes != c.goes {
			t.Errorf("%s: the combo goes on: %v", name, goes)
		}
		if !c.goes && (foe.brain.course.move != nil || foe.brain.recoverAt(foe) > foe.brain.start+foe.brain.attack.RecoverEnd+1e-9) {
			t.Errorf("%s: it does not recover as after a single blow", name)
		}
	}
	// A keeper past the leash of a boss's site.
	s, who, foe := comboAt(t, proto.ObsidianGargoyle, 0)
	foe.brain.wits = &wits{tune: &aggro.Tuning{Leash: 20}, home: foe.pos, up: true}
	if !s.goesOn(foe, creature.StoneSlam) {
		t.Fatal("within its leash it does not go on")
	}
	foe.brain.wits.home[0] -= foe.brain.wits.tune.Leash + 5
	if s.goesOn(foe, creature.StoneSlam) {
		t.Error("it goes on against a keeper past its leash")
	}
	foe.brain.wits.home = foe.pos
	foe.brain.wits.lost = s.players[who-1]
	if s.goesOn(foe, creature.StoneSlam) {
		t.Error("it goes on against a keeper it lost")
	}
}

// A Heroic boss warns sooner before each blow of a combo, but never under
// what heroic.json allows, holds a delayed one as long, and rests at least
// combos.LeastRest.
func TestAHeroicCombosBlowsKeepTheirFloors(t *testing.T) {
	t.Parallel()
	s, pk, banner, cs := trollServer(t, "Ann")
	turn(s, cs[0], banner, true)
	foe := meetBoss(t, s, cs[0], pk)
	if !foe.isHeroic() {
		t.Fatal("the fight is not Heroic")
	}
	b, h := foe.brain, heroic.Built()
	for _, half := range []bool{false, true} {
		for i := range movesOf[foe.kind].Moves(half) {
			m := &movesOf[foe.kind].Moves(half)[i]
			for j, step := range m.Steps {
				b.course.move, b.course.step = m, j
				s.strikes(foe, s.players[cs[0].who-1].pos)
				a := step.Blow()
				if warn := b.hitAt() - b.start; math.Abs(warn-h.WindUp(a.WindUp)-step.Delay) > 1e-9 || warn < h.Least {
					t.Errorf("half %v, move %d: %s warns for %v s", half, i, a.Name, warn)
				}
			}
			if rest := b.recoverAt(foe) - b.hitAt(); math.Abs(rest-max(combos.LeastRest, m.Rest*h.Wait)) > 1e-9 {
				t.Errorf("half %v, move %d: it rests for %v s", half, i, rest)
			}
		}
	}
}

// A boss's combos hurt about as much as its attacks did one by one over the
// same time: up to a tenth more, and a fifth more after its roar.
func TestCombosHurtAsMuchAsBefore(t *testing.T) {
	t.Parallel()
	flies := func(a *creature.Attack) float64 { // a lob's flight, from where it stands to throw
		if a.Lob == 0 {
			return 0
		}
		return a.Flight(manners[proto.DrownedGardener].stand)
	}
	for kind, boss := range movesOf {
		m := manners[kind]
		// Before: its attack and its special in turn, the special when it is
		// ready, and its cooldown after each.
		var secs, harm, ready float64
		special := false
		for range 200 {
			a := m.attack
			if special && m.special != nil && secs >= ready {
				a = m.special
				ready = secs + a.RecoverEnd + a.Cooldown
				special = false
			} else {
				special = true
			}
			secs, harm = secs+a.RecoverEnd+flies(a)+m.attack.Cooldown, harm+float64(a.Harm)
		}
		before := harm / secs
		for half, most := range map[bool]float64{false: 1.1, true: 1.2} {
			secs, harm = 0, 0
			for _, mv := range boss.Moves(half) {
				for _, step := range mv.Steps {
					secs, harm = secs+step.After+step.Blow().WindUp+flies(step.Blow())+step.Delay, harm+float64(mv.HarmOf(step.Blow()))
				}
				secs += mv.Rest
			}
			if now := harm / secs / before; now > most || now < 0.85 {
				t.Errorf("%s (half %v) hurts %.2f times as much as before", boss.Creature, half, now)
			}
		}
	}
}

// A roar that a reset cuts short is told to be over.
func TestAResetEndsARoar(t *testing.T) {
	t.Parallel()
	s, who, foe := bogFoe(t, proto.CragTroll, manners[proto.CragTroll].attack.Range*0.9)
	foe.health = foe.most / 2
	for range 100 {
		if s.Tick(0.05); s.now < foe.brain.course.roar {
			break
		}
	}
	if s.now >= foe.brain.course.roar {
		t.Fatal("it does not roar")
	}
	s.Events(who)
	s.steadied(foe)
	for _, e := range s.Events(who) {
		if e, ok := e.(proto.Status); ok && e.Thing == foe.id && e.What == proto.StatusRoar && e.Until <= s.now {
			return
		}
	}
	t.Error("the end of the roar is not told")
}

// A boss made whole starts its fight anew.
func TestAResetClearsABossesCourse(t *testing.T) {
	t.Parallel()
	s, _, foe := comboAt(t, proto.SwampBear, 1)
	foe.brain.course.half = true
	s.giveUp(foe, s.now, s.now)
	s.steadied(foe)
	if foe.brain.course != (course{}) {
		t.Errorf("after a reset its course is %+v", foe.brain.course)
	}
}

// At half its health a boss roars once: for as long, it attacks nobody. Then
// it makes its other moves.
func TestABossRoarsAtHalfHealth(t *testing.T) {
	t.Parallel()
	for kind, boss := range movesOf {
		s, who, foe := bogFoe(t, kind, manners[kind].attack.Range*0.9)
		bossWatched(s, who, foe, 1)
		foe.health = foe.most / 2
		got := bossWatched(s, who, foe, 30)
		if len(got.roars) != 1 {
			t.Fatalf("%s roars %d times", boss.Creature, len(got.roars))
		}
		r := got.roars[0]
		if long := r.Until - r.At; math.Abs(long-combos.Built().Roar) > 1e-9 {
			t.Errorf("%s roars for %v s", boss.Creature, long)
		}
		var after []int
		for _, w := range got.ups {
			if hit := w.Start + w.WindUp; w.Start < r.Until-1e-9 && hit > r.At {
				t.Errorf("%s has an attack from %v to %v in its roar from %v to %v", boss.Creature, w.Start, hit, r.At, r.Until)
			}
			if w.Start >= r.Until-1e-9 {
				after = append(after, w.Attack)
			}
		}
		i := 0
		for _, m := range boss.Half {
			for _, step := range m.Steps {
				if i >= len(after) || after[i] != step.Attack {
					t.Fatalf("%s makes %v after its roar, want %v", boss.Creature, after, boss.Half)
				}
				i++
			}
		}
	}
}

// A keeper who comes in the middle of a boss's combo is told the blow it
// winds up.
func TestALateKeeperIsToldTheBlow(t *testing.T) {
	t.Parallel()
	s, _, foe := comboAt(t, proto.CragTroll, 1)
	for _, e := range s.thingStates(foe) {
		if w, ok := e.(proto.WindUp); ok && w.Attack == creature.CragSlam.ID && w.Start == foe.brain.start && w.WindUp == creature.CragSlam.WindUp+0.5 {
			return
		}
	}
	t.Error("a late keeper is not told of the delayed slam")
}

// Cold Snap that breaks a poise itself says nothing of a hold that is over
// before the stagger: a game takes the last it is told.
func TestAColdSnapThatBreaksAPoiseHoldsAsLongAsTheStagger(t *testing.T) {
	t.Parallel()
	r := playWeapon(t, progress.FrostStaff)
	r.foe.kind = proto.AshenDreadKnight
	r.foe.health, r.foe.most = 1000, 1000
	r.foe.pos = r.by(0, 3)
	r.wear(r.foe, 0.99, r.now)
	r.Events(r.bob.number)
	r.use(coldSnap, [3]float64{})
	if !r.foe.staggered(r.now) {
		t.Fatal("the snap did not break its poise")
	}
	held := 0
	for _, e := range r.Events(r.bob.number) {
		if e, ok := e.(proto.Status); ok && e.Thing == r.foe.id && e.What == proto.StatusHeld {
			held++
			if e.Until < r.foe.poise.until {
				t.Errorf("it is told as held until %v, and staggers until %v", e.Until, r.foe.poise.until)
			}
		}
	}
	if held == 0 {
		t.Error("it is not told as held")
	}
}

// The censer's hush keeps the Gardener from throwing, and his place in his
// moves.
func TestHushedGardenerKeepsItsNextCombo(t *testing.T) {
	t.Parallel()
	s, who, foe := bogFoe(t, proto.DrownedGardener, 6)
	p := s.players[who-1]
	foe.brain.course.next = 1
	s.spots = append(s.spots, &spot{by: p, in: foe.in, at: foe.pos, until: s.now + 1,
		skill: &combat.Skill{Spot: &combat.Spot{Radius: 3, NoThrow: true, Every: 1}}})
	moves := movesOf[foe.kind].Whole
	if s.begins(foe, moves, p, 6) {
		t.Fatal("threw while hushed")
	}
	s.now += 2
	if !s.begins(foe, moves, p, 6) || foe.brain.course.move != &moves[1] {
		t.Fatal("skipped the combo after the hush ended")
	}
}

// A combo that ends after the Slime-Lob, whose own opening is over by then,
// opens the boss all the same.
func TestComboOpensWhenTargetEscapesAfterSlimeLob(t *testing.T) {
	t.Parallel()
	s, who, foe := bogFoe(t, proto.BarfHound, 4)
	p := s.players[who-1]
	b := foe.brain
	b.course.half, b.course.next, b.target = true, 1, p
	if !s.begins(foe, movesOf[foe.kind].Half, p, 4) || b.attack != creature.SlimeLob {
		t.Fatal("no slime lob")
	}
	s.now = b.hitAt()
	s.follow(foe)
	p.parts.hiddenUntil = s.now + 2
	s.now += 0.45
	s.follow(foe)
	opened := eventsOf[proto.Opened](s.Events(who))
	if len(opened) != 1 || opened[0].At != s.now || opened[0].Until <= s.now {
		t.Fatalf("lost target after the ordinary open window, got %+v", opened)
	}
	s.now = b.recoverAt(foe)
	s.follow(foe)
	if closed := eventsOf[proto.Closed](s.Events(who)); len(closed) != 1 || closed[0].At != opened[0].Until || b.attack != nil {
		t.Fatalf("expected one close by normal recovery, got %+v", closed)
	}
}
