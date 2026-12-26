package server

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// Shots go to the place under the reticle, in all three dimensions (#505).

// aimRun is a weapon in Ann's hand with every foe far behind her, so that no
// help leans her shots.
func aimRun(t *testing.T, f progress.Type, twists ...uint8) *partRun {
	t.Helper()
	r := playWeapon(t, f, twists...)
	for i, o := range r.spar.foes {
		o.pos = [3]float64{r.ann.pos[0] - 14 + float64(i), r.ann.pos[1], r.ann.pos[2] - 4}
	}
	r.Events(r.ann.number)
	return r
}

// aims strikes with a skill (0 the basic attack) with the reticle on a place,
// lets its shots leave, and gives them.
func (r *partRun) aims(n int, at [3]float64) []proto.Shot {
	r.t.Helper()
	if f := r.ann.char.Hand; n > 0 && !r.onBar(r.ann, n) {
		r.ann.char.Loadout[f] = r.held(r.ann).Loadout([progress.BarSlots]int{n})
	}
	yaw := math.Atan2(at[2]-r.ann.pos[2], at[0]-r.ann.pos[0])
	r.Handle(r.ann.number, proto.Strike{Skill: n, Yaw: yaw, Target: at, Point: r.ann.pos, Draw: 5000})
	if len(r.ann.blows) == 0 {
		r.t.Fatal("the strike was refused")
	}
	pass(r.Server, r.ann.blows[0].lands-r.now+0.001)
	return of[proto.Shot](r.Events(r.ann.number))
}

// off gives how far a place is from the line a shot flies along, in blocks.
func off(e proto.Shot, at [3]float64) float64 {
	along := 0.0
	for i := range at {
		along += (at[i] - e.From[i]) * e.Dir[i]
	}
	var d [3]float64
	for i := range d {
		d[i] = e.From[i] + e.Dir[i]*along - at[i]
	}
	if along < 0 {
		return math.Inf(1)
	}
	return math.Sqrt(d[0]*d[0] + d[1]*d[1] + d[2]*d[2])
}

// The basic attack of every weapon that shoots goes to the place under the
// reticle: up, down and level.
func TestEveryBasicShotGoesToTheReticle(t *testing.T) {
	t.Parallel()
	for _, f := range progress.AllBuilt() {
		if combat.Of(f).Basic.Shot == nil {
			continue
		}
		for name, up := range map[string]float64{"up": 9, "level": shotRise, "down": -7} {
			t.Run(f.ID()+" "+name, func(t *testing.T) {
				t.Parallel()
				r := aimRun(t, f)
				if up < 0 {
					r.stand(r.ann, 0, 0)
					r.ann.pos[1] += 8 // from a wall
				}
				at := [3]float64{r.ann.pos[0] + 8, r.ann.pos[1] + up, r.ann.pos[2] + 3}
				shots := r.aims(0, at)
				if len(shots) == 0 {
					t.Fatal("no shot")
				}
				if d := off(shots[len(shots)/2], at); d > 1e-6 {
					t.Errorf("it passes %.2f blocks from the place under the reticle: %+v", d, shots[len(shots)/2].Dir)
				}
			})
		}
	}
}

// Every skill that shoots does so too, with each of its Twists and with its
// mastery: the shot in the middle passes through the place under the reticle.
// Chop Chop throws one after another, and Butterfingers drops all three by
// the keeper's feet.
func TestEveryShootingSkillGoesToTheReticle(t *testing.T) {
	t.Parallel()
	for _, f := range progress.AllBuilt() {
		for pick := range uint8(3) {
			t.Run(f.ID()+" "+string(rune('0'+pick)), func(t *testing.T) {
				t.Parallel()
				first := true
				for n := 1; n <= len(combat.Of(f).Skills); n++ {
					k := combat.Of(f).Twisted(progress.Twists{Picks: [progress.Perks]uint8{pick, pick, pick, pick}, Mastery: min(pick, 1)}).Pick(n)
					if c, ok := combat.Own[combat.CleaverSlide](k); k.Shot == nil || ok && c.Drops > 0 {
						continue
					}
					r := aimRun(t, f, pick, pick, pick, pick, min(pick, 1))
					r.ann.pos[1] += 5
					at := [3]float64{r.ann.pos[0] + 7, r.ann.pos[1] + 8, r.ann.pos[2] + 2}
					if first {
						at[1] -= 12
					}
					first = !first
					shots := r.aims(n, at)
					pass(r.Server, 0.13)
					shots = append(shots, of[proto.Shot](r.Events(r.ann.number))...)
					least := math.Inf(1)
					for _, e := range shots {
						least = min(least, off(e, at))
					}
					if least > 1e-6 {
						t.Errorf("%s: the nearest of its %d shots passes %.2f blocks from the place", k.ID, len(shots), least)
					}
				}
			})
		}
	}
}

// A Strike with a place that is no number, or too far off, is refused, and so
// is a Moved with such a rise.
func TestABadAimIsRefused(t *testing.T) {
	t.Parallel()
	r := aimRun(t, progress.Bow)
	for _, at := range [][3]float64{
		{math.NaN(), 1, 1}, {1, math.Inf(1), 1}, {1, 1, math.Inf(-1)},
		{r.ann.pos[0] + proto.MaxTarget + 1, r.ann.pos[1], r.ann.pos[2]}, {0, 1e300, 0},
	} {
		r.Handle(r.ann.number, proto.Strike{Target: at, Draw: 5000})
		if len(r.ann.blows) > 0 {
			t.Fatalf("a shot at %v was taken", at)
		}
	}
	was := r.ann.pos
	to := [3]float64{was[0] + 0.1, was[1], was[2]}
	for _, rise := range []float64{math.NaN(), math.Inf(1), 1.6, -1.6} {
		if r.Handle(r.ann.number, proto.Moved{Pos: to, Rise: rise}); r.ann.pos != was {
			t.Fatalf("a rise of %v was taken", rise)
		}
	}
	if r.Handle(r.ann.number, proto.Moved{Pos: to, Rise: 1.5}); r.ann.pos != to {
		t.Error("a rise of 1.5 was refused")
	}
}

// The aim help leans a shot to the one nearest the reticle's line in height
// too, and not past a wall.
func TestTheAimHelpIsThreeDimensional(t *testing.T) {
	t.Parallel()
	for name, wall := range map[string]bool{"open": false, "a wall between": true} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := aimRun(t, progress.Bow)
			p := r.ann.pos
			foe := r.spar.foes[0]
			foe.pos = [3]float64{p[0] + 10, p[1] + 7, p[2]}
			low := r.spar.foes[1]
			low.pos = [3]float64{p[0] + 10, p[1], p[2] + 1}
			if wall {
				r.parts.solids = append(r.parts.solids, &solid{in: r.ann.in, shots: combat.StopAll, until: r.now + 1e6, height: 7,
					area: combat.Area{Form: combat.Circle, At: [3]float64{p[0] + 6, p[1] + 4, p[2]}, Radius: 2}})
			}
			at := [3]float64{p[0] + 10, p[1] + 7 + shotRise, p[2] + 1.1} // beside the one up high, within the 6° of the bow's help (#606)
			shot := r.aims(0, at)[0]
			middle := [3]float64{foe.pos[0], foe.pos[1] + shotRise, foe.pos[2]}
			if leant := off(shot, middle) < 0.4; leant == wall {
				t.Errorf("it passes %.2f blocks from the one up high, and %.2f from the place aimed at", off(shot, middle), off(shot, at))
			}
			if wall && off(shot, at) > 1e-6 {
				t.Errorf("with no one to lean to it still leaves the place by %.2f blocks", off(shot, at))
			}
		})
	}
}

// A shot whose reticle is on one enemy is not pulled off to another that is
// nearer.
func TestTheAimHelpKeepsWhatTheReticleIsOn(t *testing.T) {
	t.Parallel()
	for _, f := range []progress.Type{progress.Bow, progress.FireStaff, progress.StormRod, progress.Crossbow} {
		r := aimRun(t, f)
		p := r.ann.pos
		on, by := r.spar.foes[0], r.spar.foes[1]
		on.pos = [3]float64{p[0] + 12, p[1] + 6, p[2]}
		by.pos = [3]float64{p[0] + 6, p[1] + 3, p[2] + 2.2}
		shot := r.aims(0, [3]float64{on.pos[0], on.pos[1] + 2, on.pos[2] + 0.2})[0]
		if d := off(shot, [3]float64{on.pos[0], on.pos[1] + 2, on.pos[2]}); d > 0.3 {
			t.Errorf("%s: it passes %.2f blocks from the one the reticle is on", f.ID(), d)
		}
	}
}

// A shot at one on a tower hits it, and one from a tower hits who is below:
// before, both flew level.
func TestAShotHitsUpAndDown(t *testing.T) {
	t.Parallel()
	for _, up := range []float64{8, -8} {
		r := aimRun(t, progress.Bow)
		r.ann.pos[1] += 8
		foe := r.spar.foes[0]
		foe.pos = [3]float64{r.ann.pos[0] + 9, r.ann.pos[1] + up, r.ann.pos[2]}
		r.aims(0, [3]float64{foe.pos[0], foe.pos[1] + 1, foe.pos[2]})
		was := foe.pos
		hit := false
		for range 40 {
			foe.pos = was
			r.Tick(0.05)
			for _, h := range of[proto.Hurt](r.Events(r.ann.number)) {
				hit = hit || h.ID == foe.id
			}
		}
		if !hit {
			t.Errorf("a shot at one %v blocks up does not hit it", up)
		}
	}
}

// A keeper who walks on while the shot is on its way still hits the place, and
// a friend is told the same way as the keeper.
func TestAShotStillGoesToThePlaceAfterAStep(t *testing.T) {
	t.Parallel()
	r := aimRun(t, progress.FireStaff)
	p := r.ann.pos
	at := [3]float64{p[0] + 8, p[1] + 6, p[2]}
	r.Handle(r.ann.number, proto.Strike{Target: at})
	r.ann.pos[2] += 1
	r.Events(r.bob.number)
	pass(r.Server, r.ann.blows[0].lands-r.now+0.001)
	mine, his := of[proto.Shot](r.Events(r.ann.number)), of[proto.Shot](r.Events(r.bob.number))
	if len(mine) != 1 || off(mine[0], at) > 1e-6 {
		t.Fatalf("the shot misses the place: %+v", mine)
	}
	if len(his) != 1 || his[0].Dir != mine[0].Dir || his[0].From != mine[0].From {
		t.Errorf("Bob sees %+v, and Ann %+v", his, mine)
	}
}

// The reach of a shot is measured along its way, up and down too.
func TestAShotKeepsItsReachUpwards(t *testing.T) {
	t.Parallel()
	r := aimRun(t, progress.Bow)
	p := r.ann.pos
	r.aims(0, [3]float64{p[0] + 5, p[1] + 60, p[2]})
	f := r.shots[0]
	most := 0.0
	for len(r.shots) > 0 {
		most = max(most, dist3(f.from, f.pos))
		r.Tick(0.05)
	}
	most = max(most, dist3(f.from, f.pos))
	if want := f.skill.Shot.Range; math.Abs(most-want) > 0.01 {
		t.Errorf("it flew %.2f blocks, want its range of %v", most, want)
	}
}

// A shot that leaves at the end of a held skill goes where the reticle is by
// then, up as well.
func TestAHeldShotGoesWhereTheReticleIsByThen(t *testing.T) {
	t.Parallel()
	r := aimRun(t, progress.Crossbow)
	r.ann.char.Loadout[progress.Crossbow] = [progress.BarSlots]uint8{1, 4, 6, 8}
	p := r.ann.pos
	r.Handle(r.ann.number, proto.Strike{Skill: 4, Target: [3]float64{p[0] + 8, p[1] + shotRise, p[2]}})
	var shots []proto.Shot
	for range 60 {
		r.Handle(r.ann.number, proto.Moved{Pos: p, Rise: 0.7})
		r.Tick(0.05)
		shots = append(shots, of[proto.Shot](r.Events(r.ann.number))...)
	}
	if len(shots) != 1 || math.Abs(math.Asin(shots[0].Dir[1])-0.7) > 1e-6 {
		t.Errorf("shots: %+v, want one that rises by 0.7", shots)
	}
}

// Big Wind-Up let go before its first click goes where the reticle is by then
// too, not where it was at the key.
func TestAWindUpLetGoEarlyGoesWhereTheReticleIsByThen(t *testing.T) {
	t.Parallel()
	r := aimRun(t, progress.Crossbow)
	r.ann.char.Loadout[progress.Crossbow] = [progress.BarSlots]uint8{1, 4, 6, 8}
	p := r.ann.pos
	r.Handle(r.ann.number, proto.Strike{Skill: 4, Target: [3]float64{p[0] + 8, p[1] + shotRise, p[2]}})
	r.Handle(r.ann.number, proto.Moved{Pos: p, Aim: 0.4, Rise: 0.7})
	r.Tick(0.05)
	r.Handle(r.ann.number, proto.Hold{Skill: 4})
	var shots []proto.Shot
	for range 60 {
		r.Tick(0.05)
		shots = append(shots, of[proto.Shot](r.Events(r.ann.number))...)
	}
	if want := combat.WayTo(0.4, 0.7); len(shots) != 1 || dist3(shots[0].Dir, want) > 1e-6 {
		t.Errorf("shots: %+v, want one along %.3f", shots, want)
	}
}

// A throw at the end of a skill goes the way its keeper aims, and not the way
// their body still faces: Let Go!, and Out Again's fan.
func TestALateThrowFollowsTheAimAndNotTheBody(t *testing.T) {
	t.Parallel()
	const aim, rise = 1.2, 0.3
	want := combat.WayTo(aim, rise)

	r := aimRun(t, progress.GreatAxe, 0, 0, 0, 2)
	r.use(axeSpin, [3]float64{})
	pass(r.Server, 0.55)
	r.axeLet()
	r.Handle(r.ann.number, proto.Moved{Pos: r.ann.pos, Aim: aim, Rise: rise})
	r.Events(r.ann.number)
	pass(r.Server, 0.9)
	if shots := of[proto.Shot](r.Events(r.ann.number)); len(shots) != 1 || dist3(shots[0].Dir, want) > 1e-6 {
		t.Errorf("Let Go!: %+v, want one along %.3f", shots, want)
	}

	r = aimRun(t, progress.ThrowingAxes, 2)
	r.layCleavers([2]float64{8, -1}, [2]float64{8, 0}, [2]float64{8, 1})
	r.use(cleaverBack, [3]float64{})
	r.Handle(r.ann.number, proto.Moved{Pos: r.ann.pos, Aim: aim, Rise: rise})
	out := map[int][3]float64{}
	for range 60 {
		r.Tick(0.05)
		for _, f := range r.shots {
			if f.skill.Shot.Sticks != nil {
				out[f.id] = f.dir
			}
		}
	}
	if len(out) != 3 {
		t.Fatalf("%d cleavers went out again, want 3", len(out))
	}
	var mid [3]float64
	for _, d := range out {
		for i := range mid {
			mid[i] += d[i] / 3
		}
	}
	if got := math.Atan2(mid[2], mid[0]); math.Abs(got-aim) > 0.1 || mid[1] < 0.1 {
		t.Errorf("Out Again fans round %.2f, up by %.2f, want round the aim %v and up", got, mid[1], aim)
	}
}

// A Snowball Effect that ends up in the air bursts there: there is no ground
// to roll on.
func TestASnowballDoesNotRollInTheAir(t *testing.T) {
	t.Parallel()
	r := aimRun(t, progress.FireStaff, 0, 0, 0, 2)
	p := r.ann.pos
	if shots := r.aims(4, [3]float64{p[0] + 6, p[1] + 20, p[2]}); len(shots) != 1 {
		t.Fatalf("%d shots, want one", len(shots))
	}
	bursts := 0
	for range 80 {
		r.Tick(0.05)
		if len(r.parts.ember.balls) > 0 {
			t.Fatalf("it rolls at %.1f, over the ground at %.1f", r.parts.ember.balls[0].at, p[1])
		}
		for _, e := range of[proto.Spot](r.Events(r.ann.number)) {
			if e.Patch {
				bursts++
			}
		}
	}
	if bursts != 1 {
		t.Errorf("it burst %d times, want once", bursts)
	}
}
