package server

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/creature"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The Throwing Axes as they are in the game
// (docs/storyboards/throwing-axes.md).

// The places of their skills.
const (
	cleaverBack = 1 + iota
	cleaverSide
	cleaverThree
	cleaverBounce
	cleaverStorm
)

func cleaverRun(t *testing.T, twists ...uint8) *partRun {
	t.Helper()
	return playWeapon(t, progress.ThrowingAxes, twists...)
}

// toss throws one cleaver the way Ann faces, and waits until it has landed.
func (r *partRun) tossCleaver() {
	r.t.Helper()
	r.Handle(r.ann.number, proto.Strike{Skill: 0})
	pass(r.Server, 1.2)
}

// clear puts foe so far from Ann, whole again.
func (r *partRun) putFoe(forward, right float64) {
	r.foe.pos, r.foe.health = r.by(forward, right), 1000
}

func TestATossedCleaverSticksWhereItLands(t *testing.T) {
	t.Parallel()
	r := cleaverRun(t)
	r.tossCleaver()
	if got := hurtBy(r.foe); got != 10 {
		t.Errorf("it took %d, want 10", got)
	}
	if ms := r.parts.marks; len(ms) != 1 || ms[0].on != r.foe {
		t.Fatalf("%d cleavers stick, want one in it", len(ms))
	}
	r.putFoe(-3, -8)
	for range 5 {
		r.tossCleaver()
	}
	if n := len(r.parts.marks); n != 4 {
		t.Fatalf("%d cleavers out after six, want the newest 4", n)
	}
	for _, m := range r.parts.marks {
		if want := groundsFloor + cleaverLies; m.on != nil || math.Abs(m.at[1]-want) > 0.05 || math.Abs(m.at[0]-r.ann.pos[0]-14) > 0.3 {
			t.Errorf("one lies at %v, want 14 blocks ahead on the ground (%.2f)", m.at, want)
		}
	}
	pass(r.Server, 8.5)
	if n := len(r.parts.marks); n != 0 {
		t.Errorf("%d are left after 8 s", n)
	}
}

// Four cleavers fly home through an enemy, which counts three of them.
func TestComeBackHitsWhatStandsBetween(t *testing.T) {
	t.Parallel()
	r := cleaverRun(t)
	r.putFoe(-3, -8)
	for range 4 {
		r.tossCleaver()
	}
	r.putFoe(6, 0)
	r.use(cleaverBack, [3]float64{})
	pass(r.Server, 1)
	if got := hurtBy(r.foe); got != 30 {
		t.Errorf("it took %d from four cleavers, want 3 x 10", got)
	}
	if len(r.parts.marks)+len(r.shots) != 0 {
		t.Errorf("%d marks and %d shots are left", len(r.parts.marks), len(r.shots))
	}
}

// layCleavers puts cleavers on the ground at places from Ann.
func (r *partRun) layCleavers(at ...[2]float64) {
	k := &r.held(r.ann).Basic
	for _, a := range at {
		f := r.startShot(r.ann, r.ann.in, k, progress.ThrowingAxes, 0, chest(r.by(a[0], a[1])), [3]float64{0, -1, 0}, 1, r.now)
		r.afterShot(f)
	}
}

// Long Way Home swings wide of what stands in the middle, and carries what
// stands out at the side in.
func TestLongWayHomeCarriesToTheMiddle(t *testing.T) {
	t.Parallel()
	r := cleaverRun(t, 1)
	r.layCleavers([2]float64{12, -1}, [2]float64{12, 1})
	r.putFoe(6, 4.5)
	left := r.other(0, 6, -4.5)
	r.use(cleaverBack, [3]float64{})
	pass(r.Server, 2)
	if a, b := hurtBy(r.foe), hurtBy(left); a != 13 || b != 13 {
		t.Errorf("they took %d and %d, want 13 each", a, b)
	}
	for _, o := range []*thing{r.foe, left} {
		if off := math.Abs(o.pos[2] - r.ann.pos[2]); math.Abs(off-2.5) > 0.1 {
			t.Errorf("one stands %.2f to the side, want 2 nearer than 4.5", off)
		}
	}
	if n := len(keeps[cleaversKept](r.Server).ways) + len(r.shots); n != 0 {
		t.Errorf("%d are still on their way", n)
	}
}

// Out Again: home through an enemy, round the back, and out through it again
// for half, to stick beyond it.
func TestOutAgainGoesOutASecondTime(t *testing.T) {
	t.Parallel()
	r := cleaverRun(t, 2)
	r.layCleavers([2]float64{8, 0})
	r.putFoe(5, 0)
	r.use(cleaverBack, [3]float64{})
	pass(r.Server, 2)
	if got := hurtBy(r.foe); got != 13 {
		t.Errorf("it took %d, want 10 and 3", got)
	}
	if ms := r.parts.marks; len(ms) != 1 || math.Abs(ms[0].at[0]-r.ann.pos[0]-12) > 1 {
		t.Errorf("%d stick, want one about 12 blocks ahead", len(ms))
	}
}

// With nothing out a whistle does nothing, and nothing is left over.
func TestAWhistleForNothing(t *testing.T) {
	t.Parallel()
	for pick := range 3 {
		r := cleaverRun(t, uint8(pick))
		r.use(cleaverBack, [3]float64{})
		pass(r.Server, 1)
		if got := hurtBy(r.foe); got != 0 || len(r.shots) != 0 {
			t.Errorf("pick %d: it took %d, %d shots", pick, got, len(r.shots))
		}
	}
}

// slide strikes with Sidestep Toss while Ann's game slides her to the right.
func (r *partRun) slide(blocks float64) {
	r.t.Helper()
	at := r.by(0, blocks)
	r.Handle(r.ann.number, proto.Strike{Skill: cleaverSide})
	pass(r.Server, 0.1)
	r.Handle(r.ann.number, proto.Moved{Pos: at})
	r.Handle(r.ann.number, proto.Moved{Pos: at})
	pass(r.Server, r.skills[cleaverSide-1].Act.HitTime()-0.1+0.001)
}

// The throw goes to what she aimed at as the slide began, though she is
// five blocks to the side of it by then.
func TestSidestepTossThrowsAndSticks(t *testing.T) {
	t.Parallel()
	r := cleaverRun(t)
	r.putFoe(6, 0)
	r.slide(5)
	pass(r.Server, 1)
	if got := hurtBy(r.foe); got != 10 || len(r.parts.marks) != 1 {
		t.Errorf("it took %d with %d cleavers in it, want 10 and 1", got, len(r.parts.marks))
	}
}

func TestATeaTraySendsShotsBack(t *testing.T) {
	t.Parallel()
	r := cleaverRun(t, 0, 1)
	k, _ := combat.Own[combat.CleaverSlide](&r.skills[cleaverSide-1])
	if k.Blocks != 10 {
		t.Errorf("it slides %v, want 10", k.Blocks)
	}
	thrower := r.other(0, -6, 0)
	r.putFoe(5, 0)
	r.Events(r.ann.number)
	r.use(cleaverSide, [3]float64{})
	if len(r.parts.parries) != 0 {
		t.Error("the tray is up while the slide goes on")
	}
	var under []proto.Spot
	for _, e := range r.Events(r.ann.number) {
		if s, ok := e.(proto.Spot); ok && s.Follow > 0 && s.Patch {
			under = append(under, s)
		}
	}
	if len(under) != 1 || under[0].Radius >= combat.TrayReach || !(under[0].Until > under[0].From) {
		t.Errorf("under the feet the games are told of %+v, want one small tray", under)
	}
	pass(r.Server, 0.25)
	if len(r.parts.parries) != 1 {
		t.Fatalf("%d trays are up after the slide, want 1", len(r.parts.parries))
	}
	y := r.parts.parries[0]
	if y.def.Shots.Does != combat.ShotTurn || math.Abs(y.until-y.from-1) > 0.01 {
		t.Errorf("the tray %s for %.2f s, want turn for 1", y.def.Shots.Does, y.until-y.from)
	}
	y.until += 5 // hold it for a slow seed
	was := r.ann.health
	r.windUp(thrower, creature.MudLob, r.ann)
	pass(r.Server, 4)
	if r.ann.health != was || hurtBy(thrower) != 10 {
		t.Errorf("Ann lost %d and the thrower %d, want 0 and 10", was-r.ann.health, hurtBy(thrower))
	}
}

func TestButterfingersDropsThreeOnTheWay(t *testing.T) {
	t.Parallel()
	r := cleaverRun(t, 0, 2)
	r.putFoe(0, -1.5)
	from := r.ann.pos
	r.slide(5)
	if got, want := hurtBy(r.foe), r.skills[cleaverSide-1].Harm; got != want {
		t.Errorf("it took %d from the one dropped by it, want %d", got, want)
	}
	pass(r.Server, 0.1)
	if n := len(r.parts.marks); n != 3 || len(r.shots) != 0 {
		t.Fatalf("%d lie there and %d fly, want 3 and none", n, len(r.shots))
	}
	for i, m := range r.parts.marks {
		if want := from[2] + 2.5*float64(i); math.Abs(m.at[2]-want) > 0.05 {
			t.Errorf("number %d lies %.2f along the slide, want %.2f", i+1, m.at[2]-from[2], want-from[2])
		}
	}
}

func TestChopChopThrowsThree(t *testing.T) {
	t.Parallel()
	r := cleaverRun(t)
	r.putFoe(6, 0)
	a := 15 * math.Pi / 180
	left, right := r.other(0, 6*math.Cos(a), -6*math.Sin(a)), r.other(1, 6*math.Cos(a), 6*math.Sin(a))
	r.use(cleaverThree, [3]float64{})
	if n := len(r.shots); n != 1 {
		t.Errorf("%d fly at once, want them one, two, three", n)
	}
	pass(r.Server, 1)
	if a, b, c := hurtBy(left), hurtBy(right), hurtBy(r.foe); a != 5 || b != 5 || c != 5 || len(r.parts.marks) != 3 {
		t.Errorf("they took %d, %d and %d with %d stuck, want 5 each and 3", a, b, c, len(r.parts.marks))
	}
}

func TestTossTheSaladThrowsTheMiddleOneUp(t *testing.T) {
	t.Parallel()
	r := cleaverRun(t, 0, 0, 1)
	r.putFoe(4, 0)
	a := 15 * math.Pi / 180
	side := r.other(0, 4*math.Cos(a), -4*math.Sin(a))
	r.use(cleaverThree, [3]float64{})
	pass(r.Server, 0.5)
	if r.foe.parts.airHigh != 2 || side.parts.airHigh != 0 {
		t.Errorf("they went %v and %v up, want 2 and 0", r.foe.parts.airHigh, side.parts.airHigh)
	}
}

func TestCoatHooksHangsOneUp(t *testing.T) {
	t.Parallel()
	r := cleaverRun(t, 0, 0, 2)
	r.putFoe(6, 0.5)
	r.use(cleaverThree, [3]float64{})
	pass(r.Server, 1)
	if got, want := hurtBy(r.foe), 3*r.skills[cleaverThree-1].Harm; got != want || len(r.parts.marks) != 3 {
		t.Errorf("it took %d with %d in it, want %d and 3", got, len(r.parts.marks), want)
	}
	if left := r.foe.pinUntil - r.now; left < 0.8 || left > 2 {
		t.Errorf("it hangs for %.2f s more, want what is left of 2", left)
	}
}

func TestABouncerGoesFromHeadToHead(t *testing.T) {
	t.Parallel()
	r := cleaverRun(t)
	r.putFoe(5, 0)
	all := []*thing{r.foe, r.other(0, 9, 2), r.other(1, 13, 0)}
	r.use(cleaverBounce, [3]float64{})
	pass(r.Server, 2)
	for i, o := range all {
		if got := hurtBy(o); got != 6 {
			t.Errorf("head %d took %d, want 6", i+1, got)
		}
	}
	if len(r.parts.marks) != 0 {
		t.Error("a pan sticks nowhere")
	}
}

func TestSunnySideUpMakesThemWander(t *testing.T) {
	t.Parallel()
	r := cleaverRun(t, 0, 0, 0, 1)
	r.putFoe(5, 0)
	r.Events(r.bob.number)
	r.use(cleaverBounce, [3]float64{})
	pass(r.Server, 0.6)
	if r.foe.parts.wanderUntil <= r.now {
		t.Error("it does not wander")
	}
	eggs := 0
	for _, s := range r.axeSpots() {
		if s.Chase == r.foe.id && math.Abs(s.Until-s.From-2) < 0.01 {
			eggs++
		}
	}
	if eggs != 1 {
		t.Errorf("%d eggs are told of, want 1", eggs)
	}
}

// The gong rings once, where the pan's last bounce was: by the last head.
func TestADinnerGongRingsAtTheLastBounce(t *testing.T) {
	t.Parallel()
	r := cleaverRun(t, 0, 0, 0, 2)
	r.putFoe(3, 0)
	near, last := r.other(0, 6, 2), r.other(1, 8, 2)
	r.use(cleaverBounce, [3]float64{})
	pass(r.Server, 0.2)
	r.windUp(near, creature.SeedlingHop, r.ann)
	pass(r.Server, 0.6)
	if near.brain.winding() {
		t.Error("the gong did not stop a wind-up")
	}
	if a, b := flat(near.pos, r.by(6, 2)), flat(last.pos, r.by(8, 2)); math.Abs(a-2) > 0.1 || math.Abs(b-2) > 0.1 {
		t.Errorf("they were pushed %.2f and %.2f blocks, want 2", a, b)
	}
	k, _ := combat.Own[combat.CleaverPan](&r.skills[cleaverBounce-1])
	if got := hurtBy(near); got != k.Harm+6 {
		t.Errorf("it took %d", got)
	}
	if n := len(keeps[cleaversKept](r.Server).pans); n != 0 {
		t.Errorf("%d pans are kept", n)
	}
}

func TestAKitchenStormGoesAlongAndThenOut(t *testing.T) {
	t.Parallel()
	r := cleaverRun(t)
	r.putFoe(3, 0)
	out := r.other(0, 0, 6.5)
	r.use(cleaverStorm, [3]float64{})
	pass(r.Server, 3.6)
	if a, b := hurtBy(r.foe), hurtBy(out); a != 18 || b != 8 {
		t.Errorf("they took %d and %d, want 6 x 3, and 8", a, b)
	}
}

func TestTheKitchenSinkLandsAhead(t *testing.T) {
	t.Parallel()
	r := cleaverRun(t, 0, 0, 0, 0, 1)
	r.putFoe(5, -8)
	behind := r.other(0, -7.5, 0)
	r.use(cleaverStorm, [3]float64{})
	pass(r.Server, 2.9)
	if hurtBy(r.foe) != 0 {
		t.Fatal("it was hit already")
	}
	r.foe.pos = r.by(8.8, 0) // in the sink's ground, and where the ring ends
	pass(r.Server, 1)
	if a, b := hurtBy(r.foe), hurtBy(behind); a != 32 || b != 8 {
		t.Errorf("they took %d and %d, want 24 of the sink and the ring's 8", a, b)
	}
}

// A keeper who falls has no cleavers on their way.
func TestCleaversOfOneWhoFell(t *testing.T) {
	t.Parallel()
	r := cleaverRun(t, 1)
	r.layCleavers([2]float64{12, -1}, [2]float64{12, 1})
	r.use(cleaverBack, [3]float64{})
	if n := len(keeps[cleaversKept](r.Server).ways); n != 2 {
		t.Fatalf("%d fly, want 2", n)
	}
	r.fallen(r.ann)
	if n := len(keeps[cleaversKept](r.Server).ways); n != 0 {
		t.Errorf("%d fly for one who fell", n)
	}
}
