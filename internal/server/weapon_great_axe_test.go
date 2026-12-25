package server

import (
	"fmt"
	"math"
	"os"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/gear"
	"github.com/TysonLabs/emberkeep/internal/loot"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The Great Axe as it is in the game (docs/storyboards/great-axe.md).

// The places of its skills.
const (
	axeChop = 1 + iota
	axeScoop
	axeHaul
	axeSpin
	axeBreaker
)

// axeRun is a fight with the axe, its spots heard by Bob.
func axeRun(t *testing.T, twists ...uint8) *partRun {
	t.Helper()
	return playWeapon(t, progress.GreatAxe, twists...)
}

// axeSpots gives the spots Bob was told of since he last listened.
func (r *partRun) axeSpots() (out []proto.Spot) {
	for _, e := range r.Events(r.bob.number) {
		if s, ok := e.(proto.Spot); ok {
			out = append(out, s)
		}
	}
	return out
}

// axeHurt takes health from the two keepers, so that there is some to mend.
func (r *partRun) axeHurt(harm int) {
	r.ann.health = r.ann.most() - harm
	r.bob.health = r.bob.most() - harm
}

func (r *partRun) axeLacks(p *player) int { return p.most() - p.health }

// let lets go of the spin.
func (r *partRun) axeLet() { r.Handle(r.ann.number, proto.Hold{Skill: axeSpin}) }

func axeNear(a, b float64) bool { return math.Abs(a-b) < 0.05 }

func TestGreatAxeSweep(t *testing.T) {
	t.Parallel()
	r := axeRun(t)
	wide := r.other(0, 1.2, 3) // 68 degrees off, 3.2 away
	far := r.other(1, 5.5, 0)
	r.Handle(r.ann.number, proto.Strike{Skill: 0})
	pass(r.Server, 0.34)
	if a, b, c := hurtBy(r.foe), hurtBy(wide), hurtBy(far); a != 17 || b != 17 || c != 0 {
		t.Errorf("the sweep took %d, %d at the side and %d too far off, want 17, 17 and 0", a, b, c)
	}
	r.Handle(r.ann.number, proto.Strike{Skill: 0, Combo: 1})
	pass(r.Server, 0.34)
	if got := hurtBy(r.foe); got != 34 {
		t.Errorf("there and back took %d, want 34", got)
	}
}

func TestGreatAxeBigChop(t *testing.T) {
	t.Parallel()
	r := axeRun(t)
	end, side := r.other(0, 4.9, 0), r.other(1, 3, 2.5)
	r.use(axeChop, [3]float64{})
	if a, b, c := hurtBy(r.foe), hurtBy(end), hurtBy(side); a != 30 || b != 30 || c != 0 {
		t.Errorf("the chop took %d, %d at its end and %d beside it, want 30, 30 and 0", a, b, c)
	}
	if got := r.axeSpots(); len(got) != 1 || got[0].Form != proto.Strip || got[0].Length != 5 || !got[0].Patch {
		t.Errorf("Bob is told %+v, want one wave of ground 5 long", got)
	}
}

func TestGreatAxeFork(t *testing.T) {
	t.Parallel()
	r := axeRun(t, 1)
	side := r.other(0, 4*math.Cos(28*math.Pi/180), 4*math.Sin(28*math.Pi/180))
	gap := r.other(1, 0.5, 4)
	r.use(axeChop, [3]float64{})
	if a, b, c := hurtBy(r.foe), hurtBy(side), hurtBy(gap); a != 30 || b != 30 || c != 0 {
		t.Errorf("the fork took %d from the one ahead, %d at a prong and %d outside, want 30 once, 30 and 0", a, b, c)
	}
	if got := r.axeSpots(); len(got) != 3 {
		t.Errorf("Bob sees %d waves, want 3", len(got))
	}
	// One that an outer prong beats is gone.
	r = axeRun(t, 1)
	side = r.other(0, 4*math.Cos(28*math.Pi/180), -4*math.Sin(28*math.Pi/180))
	side.health = 5
	r.use(axeChop, [3]float64{})
	if r.has(side) {
		t.Error("an enemy with no health left still stands after the fork")
	}
}

func TestGreatAxeSlosh(t *testing.T) {
	t.Parallel()
	r := axeRun(t, 2)
	end := r.other(0, 4.9, 0)
	r.use(axeChop, [3]float64{})
	if got := hurtBy(end); got != 30 || !axeNear(flat(end.pos, r.ann.pos), 4.9) {
		t.Fatalf("as the wave runs out it took %d and stands at %.1f, want 30 at 4.9", got, flat(end.pos, r.ann.pos))
	}
	r.axeSpots()
	pass(r.Server, 0.61)
	if got := hurtBy(end); got != 35 || flat(end.pos, r.ann.pos) > 3.6 {
		t.Errorf("once the wave is home it took %d and stands at %.1f, want 35 and near", got, flat(end.pos, r.ann.pos))
	}
	if got := r.axeSpots(); len(got) != 1 || !axeNear(got[0].At[0], r.ann.pos[0]+5) || !axeNear(math.Abs(got[0].Yaw), math.Pi) {
		t.Errorf("Bob is told %+v, want a wave from the far end home", got)
	}
}

func TestGreatAxeBiggestSpoon(t *testing.T) {
	t.Parallel()
	for name, picks := range map[string][]uint8{"alone": {0, 0, 0, 0, 1}, "fork": {1, 0, 0, 0, 1}, "slosh": {2, 0, 0, 0, 1}} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := axeRun(t, picks...)
			end := r.other(0, 9.5, 0)
			r.use(axeChop, [3]float64{})
			if a, b := hurtBy(r.foe), hurtBy(end); a != 30 || b != 30 {
				t.Errorf("the spoon took %d and %d at its far end, want 30 and 30", a, b)
			}
			if r.now >= r.foe.parts.airUntil || r.foe.parts.airHigh != 3 {
				t.Error("the spoon does not toss them 3 up")
			}
		})
	}
}

func TestGreatAxeSecondHelping(t *testing.T) {
	t.Parallel()
	r := axeRun(t)
	r.axeHurt(60)
	r.other(0, 2, 2).health = 5 // the scoop beats this one: it counts too
	r.other(1, -3, 0)           // behind her
	r.use(axeScoop, [3]float64{})
	if got := hurtBy(r.foe); got != 10 {
		t.Errorf("the scoop took %d, want 10", got)
	}
	if a, b := r.axeLacks(r.ann), r.axeLacks(r.bob); a != 60-16 || b != 60 {
		t.Errorf("Ann still lacks %d and Bob %d, want 44 and 60: 8 for each of two", a, b)
	}
	// Nobody to eat, nothing to eat.
	r = axeRun(t)
	r.axeHurt(60)
	r.foe.pos = r.by(9, 0)
	r.use(axeScoop, [3]float64{})
	if got := r.axeLacks(r.ann); got != 60 {
		t.Errorf("an empty scoop mended %d", 60-got)
	}
}

func TestGreatAxeThirdHelping(t *testing.T) {
	t.Parallel()
	r := axeRun(t, 0, 1)
	r.axeHurt(90)
	a := r.other(0, 2, 2)
	r.use(axeScoop, [3]float64{})
	pass(r.Server, 1)
	if got := hurtBy(a); got != 10 {
		t.Errorf("a scoop of two took %d, want 10: no second one", got)
	}
	r = axeRun(t, 0, 1)
	r.axeHurt(90)
	r.other(0, 2, 2)
	b := r.other(1, 2, -2)
	r.use(axeScoop, [3]float64{})
	if got := hurtBy(b); got != 10 {
		t.Errorf("the first scoop took %d, want 10", got)
	}
	pass(r.Server, 0.46)
	if a, b := hurtBy(b), r.axeLacks(r.ann); a != 20 || b != 90-72 {
		t.Errorf("both scoops took %d and Ann still lacks %d, want 20 and 18", a, b)
	}
	pass(r.Server, 2)
	if got := hurtBy(b); got != 20 {
		t.Errorf("it took %d in the end, want 20: a third helping has no fourth", got)
	}
}

func TestGreatAxePassTheBowl(t *testing.T) {
	t.Parallel()
	r := axeRun(t, 0, 2)
	r.axeHurt(60)
	r.other(0, 2, 2)
	r.use(axeScoop, [3]float64{})
	if a, b := r.axeLacks(r.ann), r.axeLacks(r.bob); a != 60-16 || b != 60-8 {
		t.Errorf("Ann still lacks %d and Bob %d, want 44 and 52", a, b)
	}
	// Too far for soup: she has it all.
	r = axeRun(t, 0, 2)
	r.stand(r.bob, -13, 0)
	r.axeHurt(60)
	r.use(axeScoop, [3]float64{})
	if a, b := r.axeLacks(r.ann), r.axeLacks(r.bob); a != 60-12 || b != 60 {
		t.Errorf("alone Ann still lacks %d and Bob %d, want 48 and 60", a, b)
	}
}

func TestGreatAxeHookAndHaul(t *testing.T) {
	t.Parallel()
	r := axeRun(t)
	r.foe.pos = r.by(6.5, 0)
	r.use(axeHaul, [3]float64{})
	if got, d := hurtBy(r.foe), flat(r.foe.pos, r.ann.pos); got != 12 || !axeNear(d, 2) {
		t.Errorf("the hook took %d and it stands at %.2f, want 12 at 2", got, d)
	}
	// What stands fast stays, and nobody goes to it.
	r = axeRun(t)
	r.foe.pos, r.foe.brain.rooted = r.by(6.5, 0), true
	r.axeSpots()
	r.use(axeHaul, [3]float64{})
	if d := flat(r.foe.pos, r.ann.pos); !axeNear(d, 6.5) {
		t.Errorf("a rooted one came to %.2f", d)
	}
	if got := r.axeSpots(); len(got) != 1 || got[0].Inner != 0 {
		t.Errorf("Bob is told %+v, want one rope and nobody going along it", got)
	}
}

func TestGreatAxeOverTheShoulder(t *testing.T) {
	t.Parallel()
	r := axeRun(t, 0, 0, 1)
	r.stand(r.bob, -10, 0)
	r.foe.pos = r.by(6, 0)
	second := r.other(0, 4, 0)
	under := r.other(1, -3.5, 0.5)
	r.use(axeHaul, [3]float64{})
	if hurtBy(r.foe) != 12 || r.now >= r.foe.parts.airUntil {
		t.Fatal("the hooked one is not in the air")
	}
	r.axeSpots()
	pass(r.Server, 0.5)
	if d := r.foe.pos[0] - r.ann.pos[0]; d < 0 || d > 3 {
		t.Errorf("half way it is at %.1f, want over or before her", d)
	}
	pass(r.Server, 0.55)
	if d := r.foe.pos[0] - r.ann.pos[0]; d > -1.5 {
		t.Errorf("it came down at %.1f, want behind her", d)
	}
	if a, b := hurtBy(r.foe), hurtBy(under); a != 16 || b != 4 {
		t.Errorf("the bump took %d from it in all and %d from the one below, want 16 and 4", a, b)
	}
	if got := hurtBy(second); got != 16 {
		t.Errorf("the second one took %d, want 16: one bump for all of them", got)
	}
	if got := r.axeSpots(); len(got) != 1 {
		t.Errorf("Bob sees %d bumps, want 1", len(got))
	}
	// What stands fast is not thrown.
	r = axeRun(t, 0, 0, 1)
	r.foe.brain.rooted = true
	r.use(axeHaul, [3]float64{})
	pass(r.Server, 1.1)
	if got := hurtBy(r.foe); got != 12 || !axeNear(flat(r.foe.pos, r.ann.pos), 2) {
		t.Errorf("a rooted one took %d and is at %.1f, want 12 where it stood", got, flat(r.foe.pos, r.ann.pos))
	}
}

func TestGreatAxeReelMeIn(t *testing.T) {
	t.Parallel()
	r := axeRun(t, 0, 0, 2)
	r.foe.pos = r.by(6, 0)
	r.axeSpots()
	r.use(axeHaul, [3]float64{})
	if d := flat(r.foe.pos, r.ann.pos); !axeNear(d, 2) || r.stopped(r.foe) != 0 {
		t.Errorf("a small one is at %.1f and walks at %.1f, want 2 and standing still", d, r.stopped(r.foe))
	}
	if got := r.axeSpots(); len(got) != 1 || got[0].Inner != 0 {
		t.Errorf("Bob is told %+v: Ann goes nowhere for a small one", got)
	}
	r = axeRun(t, 0, 0, 2)
	r.foe.pos, r.foe.brain.rooted = r.by(6, 0), true
	r.axeSpots()
	r.use(axeHaul, [3]float64{})
	want := combat.AxeReel(6 - r.foe.girth)
	if got := r.axeSpots(); len(got) != 1 || !axeNear(got[0].Inner, want) || want < 3 {
		t.Errorf("Bob is told %+v, want Ann to go %.1f to what stands fast", got, want)
	}
	if !axeNear(flat(r.foe.pos, r.ann.pos), 6) {
		t.Error("the rooted one moved")
	}
}

func TestGreatAxeRoundAndRound(t *testing.T) {
	t.Parallel()
	r := axeRun(t)
	out := r.other(0, 0, 4.6)
	r.use(axeSpin, [3]float64{})
	if a, b := hurtBy(r.foe), hurtBy(out); a != 7 || b != 0 {
		t.Errorf("the first turn took %d and %d from the one further out, want 7 and 0", a, b)
	}
	pass(r.Server, 3.2)
	if got := hurtBy(r.foe); got != 49 {
		t.Errorf("a whole spin took %d, want 49: seven turns", got)
	}
	if got := hurtBy(out); got <= 0 || got >= 49 {
		t.Errorf("the one further out took %d, want some turns of a wider spin", got)
	}
	// Let go after the second turn.
	r = axeRun(t)
	r.use(axeSpin, [3]float64{})
	pass(r.Server, 0.55)
	r.axeLet()
	pass(r.Server, 2)
	if got := hurtBy(r.foe); got != 14 {
		t.Errorf("let go it took %d, want 14", got)
	}
}

func TestGreatAxeStirThePot(t *testing.T) {
	t.Parallel()
	r := axeRun(t, 0, 0, 0, 1)
	out := r.other(0, 0, 3.2)
	r.use(axeSpin, [3]float64{})
	if d := flat(out.pos, r.ann.pos); d > 2.3 {
		t.Errorf("it stands at %.1f, want pulled in to about 2", d)
	}
}

func TestGreatAxeLetGo(t *testing.T) {
	t.Parallel()
	r := axeRun(t, 0, 0, 0, 2)
	r.foe.pos = r.by(7, 0) // the spin does not reach it
	r.use(axeSpin, [3]float64{})
	pass(r.Server, 0.55)
	r.axeLet()
	pass(r.Server, 0.6)
	if got := hurtBy(r.foe); got != 0 {
		t.Fatalf("it took %d before the axe was let go of", got)
	}
	pass(r.Server, 2)
	if got := hurtBy(r.foe); got != 14 {
		t.Errorf("the axe took %d, want 14: once out and once home", got)
	}
	if len(r.shots) != 0 {
		t.Error("the axe is still out")
	}
	// Held to the end it goes by itself.
	r = axeRun(t, 0, 0, 0, 2)
	r.foe.pos = r.by(7, 0)
	r.use(axeSpin, [3]float64{})
	pass(r.Server, 5.5)
	if got := hurtBy(r.foe); got != 14 {
		t.Errorf("after a whole spin the axe took %d, want 14", got)
	}
	// A roll keeps it in hand, in the spin and just after it.
	for _, late := range []bool{false, true} {
		r = axeRun(t, 0, 0, 0, 2)
		r.foe.pos = r.by(7, 0)
		r.use(axeSpin, [3]float64{})
		pass(r.Server, 0.55)
		if late {
			r.axeLet()
			pass(r.Server, 0.1)
		}
		r.roll(r.ann)
		pass(r.Server, 2)
		if got := hurtBy(r.foe); got != 0 {
			t.Errorf("a roll (let go first: %v) still threw it: %d", late, got)
		}
	}
}

func TestGreatAxeGroundBreaker(t *testing.T) {
	t.Parallel()
	r := axeRun(t)
	r.foe.pos = r.by(8, 0)
	r.axeSpots()
	r.Handle(r.ann.number, proto.Strike{Skill: axeBreaker, Point: r.by(6, 0)})
	if len(r.ann.blows) == 0 {
		r.ann.char.Loadout[progress.GreatAxe] = [progress.BarSlots]uint8{8}
		r.Handle(r.ann.number, proto.Strike{Skill: axeBreaker, Point: r.by(6, 0)})
	}
	pass(r.Server, 0.7)
	r.stand(r.ann, 6, 0) // her own game takes her there
	pass(r.Server, 0.15)
	if got := hurtBy(r.foe); got != 34 {
		t.Errorf("the landing took %d, want 34", got)
	}
	if d := flat(r.foe.pos, r.ann.pos); d < 3.5 {
		t.Errorf("it stands at %.1f, want pushed 2 blocks from 2", d)
	}
	if got := r.axeSpots(); len(got) != 1 || got[0].Radius != 4 || !axeNear(got[0].At[0], r.ann.pos[0]) {
		t.Errorf("Bob is told %+v, want the ground to jump where she landed", got)
	}
}

// axeBoss is fightBoss for one keeper with the Great Axe, who stands as close
// as one with the sword: the same dodges and the same pace, with the two
// sweeps in turn, a spin held as long as it is safe, and a Ground Breaker on
// the spot.
func axeBoss(t *testing.T, kit loadout, picks progress.Twists) fightResult {
	t.Helper()
	s, who := partyOfN(t, 1, Config{OpenEnd: true, SkipTo: 99})
	p, f := s.at(who[0]), progress.GreatAxe
	p.char.Hand, p.char.Level = f, kit.keeper
	p.char.Weapons[f].Unlocked, p.char.Weapons[f].Level, p.char.Weapons[f].Twists = true, kit.weapon, picks
	p.kit.Pieces = append(p.kit.Pieces, gear.Piece{ID: 9000, Slot: loot.MainHand, Rarity: loot.Uncommon, Line: gear.LineOf(f), Numbers: loot.Numbers{Attack: kit.damage}})
	p.kit.Worn[loot.MainHand] = 9000
	s.levelHealth(p)
	// Its feet are a sword keeper's.
	k := &simKeeper{who: who[0], p: p, f: progress.SwordShield, angle: -math.Pi / 2, from: -1}
	r := goDungeon(t, s, who[0], garden)
	pass(s, dungeonBanner+sparCue+0.1)
	bf := r.delve.boss
	if bf == nil {
		t.Fatal("no boss")
	}
	s.Handle(k.who, proto.Stance{Fighting: true})
	w := s.held(p)
	busy, step, start := 0.0, 0, s.now
	for s.now-start < freshLimit {
		if bf.t.health <= 0 || r.delve.boss == nil {
			return fightResult{won: true, seconds: s.now - start}
		}
		was := p.pos
		k.busy = math.Inf(1)
		simAct(s, k, r, bf, false) // where it stands
		if p.pos != was {
			s.Handle(k.who, proto.Hold{Skill: axeSpin})
			step, busy = 0, min(busy, s.now)
		} else if s.now >= busy && !p.down {
			yaw := math.Atan2(bf.t.pos[2]-p.pos[2], bf.t.pos[0]-p.pos[0])
			n := 0
			for i := 1; i <= len(w.Skills); i++ {
				if s.onBar(p, i) && s.now >= k.ready[i] {
					n = i
					break
				}
			}
			long := 0.0
			if n > 0 {
				k.ready[n], step = s.now+w.Pick(n).Wait, 0
				s.Handle(k.who, proto.Strike{Skill: n, Yaw: yaw, Point: p.pos})
				long = w.Pick(n).Act.Length()
				if w.Pick(n).Held != nil {
					long += w.Pick(n).Held.Most
				}
			} else {
				s.Handle(k.who, proto.Strike{Skill: 0, Combo: step, Yaw: yaw})
				step = 1 - step
				long = w.Basic.Act.Length()
			}
			busy = s.now + long/kidPace
		}
		s.Events(k.who)
		s.Tick(simStep)
	}
	return fightResult{seconds: s.now - start, left: float64(bf.t.health) / float64(bf.t.most)}
}

// At the same level the axe is as good against the end boss as the first
// weapon of its family, within 15%.
func TestGreatAxeIsAsGoodAsTheSword(t *testing.T) {
	t.Parallel()
	sword := fightBoss(t, crew(1, expected), []progress.Type{progress.SwordShield}, false, freshLimit)
	axe := axeBoss(t, expected, progress.Twists{})
	t.Logf("the end boss at the level band: sword %v, axe %v", sword, axe)
	if !sword.won || !axe.won || axe.seconds > sword.seconds*1.15 || axe.seconds < sword.seconds*0.85 {
		t.Errorf("the axe takes %v and the sword %v: more than 15%% apart", axe, sword)
	}
}

// axeFights are the kinds of fight the Twists of a melee weapon are measured
// in: twistFights, but with nobody who throws from out of its reach alone,
// and with some that stand fast.
var axeFights = []twistFight{
	{"one", []int{proto.Sproutling}, false},
	{"one, walking", []int{proto.Cinderhound}, true},
	{"a crowd", crowdOf, false},
	{"a crowd, walking", crowdOf, true},
	{"mixed", mixed, false},
	{"mixed, walking", mixed, true},
}

// The two Twists of a pair are worth the same, within twistBand, as those of
// the first weapons (TestTwistPairsAreBalanced).
func TestGreatAxeTwistsAreBalanced(t *testing.T) {
	t.Parallel()
	const seeds = 6
	f := progress.GreatAxe
	w := combat.Of(f)
	for at := range progress.Perks {
		place := w.Twists[at][0].Skill // the skill's place
		t.Run(w.Skills[place-1].ID, func(t *testing.T) {
			t.Parallel()
			ring := newTwistRing(t)
			ring.close = 2.5
			ring.ks[0].char.Weapons[f].Unlocked = true // or its picks are shut
			var sums [3]float64
			for pick := range sums {
				line := ""
				for _, how := range axeFights {
					sum := 0.0
					for seed := range seeds {
						_, bare := ring.score(f, progress.Twists{}, 0, how, seed)
						harm, with := ring.score(f, picked(at, pick), place, how, seed)
						sum += (harm + with - bare) / seeds
					}
					sums[pick] += sum / float64(len(axeFights))
					line += fmt.Sprintf(" %6.0f", sum)
				}
				if os.Getenv("EMBERKEEP_TWIST_TABLE") != "" {
					t.Logf("%-16s pick %d %6.0f |%s", w.Pick(place).ID, pick, sums[pick], line)
				}
			}
			if a, b := sums[1], sums[2]; a <= 0 || b <= 0 || max(a, b) > min(a, b)*(1+twistBand) {
				t.Errorf("%s is worth %.0f and %s %.0f: more than %.0f%% apart", w.Twists[at][0].ID, a, w.Twists[at][1].ID, b, 100*twistBand)
			}
		})
	}
}
