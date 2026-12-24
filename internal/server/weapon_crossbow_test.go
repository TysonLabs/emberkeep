package server

import (
	"math"
	"slices"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The Crossbow (#469): what each skill, each Twist and the mastery does, in a
// real fight, and what it does not.

// xbowOf gives a skill of the Crossbow with some picks, at level 1's numbers.
func xbowOf(place int, picks ...uint8) *combat.Skill {
	var tw progress.Twists
	for i, c := range picks {
		if i < len(tw.Picks) {
			tw.Picks[i] = c
		} else {
			tw.Mastery = c
		}
	}
	return combat.Of(progress.Crossbow).Twisted(tw).Pick(place)
}

// chased gives the Spots that went with a creature, of what a player heard.
func chased(all []proto.Event, t *thing) (out []proto.Spot) {
	for _, e := range of[proto.Spot](all) {
		if e.Chase == t.id {
			out = append(out, e)
		}
	}
	return out
}

func TestCrossbowSkewer(t *testing.T) {
	t.Parallel()
	r := playWeapon(t, progress.Crossbow)
	r.foe.pos = r.by(3, 0)
	behind, beside := r.other(0, 7, 0.5), r.other(1, 5, 4)
	r.use(1, [3]float64{})
	pass(r.Server, 1)
	if a, b := hurtBy(r.foe), hurtBy(behind); a != 30 || b != 30 {
		t.Errorf("the line took %d and %d, want 30 each", a, b)
	}
	if got := hurtBy(beside); got != 0 {
		t.Errorf("one beside the line took %d", got)
	}
}

func TestCrossbowPinDown(t *testing.T) {
	t.Parallel()
	r := playWeapon(t, progress.Crossbow)
	r.foe.pos = r.by(4, 0)
	near := r.other(0, 4, 2.5)
	r.Events(r.bob.number)
	r.use(2, [3]float64{})
	pass(r.Server, 0.5)
	if got := hurtBy(r.foe); got != 8 {
		t.Errorf("it took %d, want 8", got)
	}
	if left := r.foe.pinUntil - r.now; left < 2.2 || left > 3 {
		t.Errorf("it is pinned for %.1f s more, want most of 3", left)
	}
	if r.slowAt(r.foe) != 0 {
		t.Error("it walks")
	}
	if near.pinUntil != 0 {
		t.Error("another is pinned too")
	}
	if pegs := chased(r.Events(r.bob.number), r.foe); len(pegs) != 1 || !pegs[0].Patch {
		t.Errorf("the lace is told as %+v", pegs)
	}
}

func TestCrossbowOtherBoot(t *testing.T) {
	t.Parallel()
	r := playWeapon(t, progress.Crossbow)
	r.foe.pos = r.by(3, 0)
	r.use(3, [3]float64{})
	pass(r.Server, 0.5)
	if got := hurtBy(r.foe); got != 22 {
		t.Errorf("it took %d, want 22", got)
	}
	if d := flat(r.foe.pos, r.ann.pos); math.Abs(d-7) > 0.3 {
		t.Errorf("it was kicked to %.1f blocks off, want 7", d)
	}
}

// The three clicks, by how long the button is held.
func TestCrossbowBigWindUp(t *testing.T) {
	t.Parallel()
	k := xbowOf(4)
	w, _ := combat.Own[combat.WindUp](k)
	for clicks, held := range []float64{0.1, 0.9, 1.5, 3} { // the last is never let go
		r := playWeapon(t, progress.Crossbow)
		r.foe.pos = r.by(6, 0)
		r.Handle(r.ann.number, proto.Strike{Skill: 4})
		pass(r.Server, held)
		if clicks < 2 && len(r.shots) > 0 {
			t.Errorf("held %.1f s: it is fired before it is let go", held)
		}
		r.Handle(r.ann.number, proto.Hold{Skill: 4})
		if clicks == 2 {
			pass(r.Server, 0) // two clicks at 1.2 s, a third would come at 1.8
		}
		pass(r.Server, 1.5)
		want := w.Harms[[]int{0, 0, 1, 2}[clicks]]
		if got := hurtBy(r.foe); got != want {
			t.Errorf("held %.1f s: it took %d, want %d", held, got, want)
		}
	}
	// It goes the way its keeper faces as they let go.
	r := playWeapon(t, progress.Crossbow)
	r.foe.pos = r.by(0, 6)
	r.Handle(r.ann.number, proto.Strike{Skill: 4})
	pass(r.Server, 1.3)
	r.Handle(r.ann.number, proto.Moved{Pos: r.ann.pos, Yaw: math.Pi / 2, Aim: math.Pi / 2})
	r.Handle(r.ann.number, proto.Hold{Skill: 4})
	pass(r.Server, 1)
	if got := hurtBy(r.foe); got != w.Harms[1] {
		t.Errorf("turned to it: it took %d, want %d", got, w.Harms[1])
	}
	// A dodge roll lets go of it too; a weapon put away fires nothing.
	for want, stop := range map[int]proto.Request{w.Harms[1]: proto.Roll{}, 0: proto.Stance{}} {
		r := playWeapon(t, progress.Crossbow)
		r.foe.pos = r.by(6, 0)
		r.Handle(r.ann.number, proto.Strike{Skill: 4})
		pass(r.Server, 1.3)
		r.Handle(r.ann.number, stop)
		pass(r.Server, 1.5)
		if got := hurtBy(r.foe); got != want {
			t.Errorf("%T: it took %d, want %d", stop, got, want)
		}
	}
}

func TestCrossbowEverythingAtOnce(t *testing.T) {
	t.Parallel()
	r := playWeapon(t, progress.Crossbow)
	r.foe.pos = r.by(7, 1)
	beside, behind := r.other(0, 3, 5), r.other(1, -4, 0)
	r.use(5, [3]float64{})
	pass(r.Server, 3)
	if got := hurtBy(r.foe); got != 11*5 {
		t.Errorf("it took %d, want eleven things of 5", got)
	}
	if a, b := hurtBy(beside), hurtBy(behind); a+b != 0 {
		t.Errorf("those outside took %d and %d", a, b)
	}
}

func TestCrossbowWashingLine(t *testing.T) {
	t.Parallel()
	r := playWeapon(t, progress.Crossbow, 1)
	k := xbowOf(1, 1)
	l, _ := combat.Own[combat.WashingLine](k)
	r.foe.pos = r.by(4, 0)
	second, beside := r.other(0, 8, 0), r.other(1, 6, 4)
	r.Events(r.bob.number)
	r.use(1, [3]float64{})
	pass(r.Server, 0.1)
	if r.foe.parts.stopUntil > r.now {
		t.Error("it hangs before the lace snaps")
	}
	pass(r.Server, 1.1)
	for i, o := range []*thing{r.foe, second} {
		if got := hurtBy(o); got != k.Harm+l.Harm {
			t.Errorf("%d took %d, want %d and %d", i, got, k.Harm, l.Harm)
		}
		if left := o.parts.stopUntil - r.now; left < 0.8 || left > l.Seconds {
			t.Errorf("%d hangs for %.1f s more, want most of %v", i, left, l.Seconds)
		}
	}
	if beside.parts.stopUntil != 0 || hurtBy(beside) != 0 {
		t.Error("one beside the line hangs on it")
	}
	lines := 0
	for _, e := range of[proto.Spot](r.Events(r.bob.number)) {
		if e.Length > 0 && e.Patch {
			lines++
		}
	}
	if lines != 1 {
		t.Errorf("%d lines are told, want 1", lines)
	}
}

func TestCrossbowBackInStock(t *testing.T) {
	t.Parallel()
	r := playWeapon(t, progress.Crossbow, 2)
	r.foe.pos = r.by(4, 0)
	r.use(1, [3]float64{})
	pass(r.Server, 1.2)
	if len(r.parts.pickups) != 1 {
		t.Fatalf("%d bolts lie there, want 1", len(r.parts.pickups))
	}
	at := r.parts.pickups[0].said.Pos
	if d := flat(at, r.foe.pos); d > 3.1 {
		t.Errorf("it stands %.1f blocks behind the last enemy: too far to go", d)
	}
	r.Events(r.ann.number)
	r.stand(r.bob, at[0]-r.ann.pos[0], at[2]-r.ann.pos[2])
	pass(r.Server, 0.2)
	if len(r.parts.pickups) != 1 {
		t.Fatal("a friend took it: it is of no use to them")
	}
	r.stand(r.ann, at[0]-r.ann.pos[0], at[2]-r.ann.pos[2])
	pass(r.Server, 0.2)
	gone := of[proto.LaidGone](r.Events(r.ann.number))
	if len(r.parts.pickups) != 0 || len(gone) != 1 || gone[0].By == 0 {
		t.Errorf("picked up: %d left, told %+v", len(r.parts.pickups), gone)
	}
}

func TestCrossbowPickupIsToldToALateArrival(t *testing.T) {
	t.Parallel()
	r := playWeapon(t, progress.Crossbow, 2)
	r.foe.pos = r.by(4, 0)
	r.use(1, [3]float64{})
	pass(r.Server, 1.2)
	if len(r.parts.pickups) != 1 {
		t.Fatalf("%d bolts lie there, want 1", len(r.parts.pickups))
	}
	id := r.parts.pickups[0].said.ID
	if laid := of[proto.Laid](r.arrives()); !slices.ContainsFunc(laid, func(e proto.Laid) bool { return e.ID == id }) {
		t.Errorf("a late arrival was not told of pickup %d: %+v", id, laid)
	}
}

func TestCrossbowPickupEndsWhenItsKeeperTravels(t *testing.T) {
	t.Parallel()
	r := playWeapon(t, progress.Crossbow, 2)
	r.foe.pos = r.by(4, 0)
	r.use(1, [3]float64{})
	pass(r.Server, 1.2)
	if len(r.parts.pickups) != 1 {
		t.Fatalf("%d bolts lie there, want 1", len(r.parts.pickups))
	}
	id := r.parts.pickups[0].said.ID
	r.Events(r.bob.number)
	r.Handle(r.ann.number, proto.Travel{To: proto.Land})
	if len(r.parts.pickups) != 0 {
		t.Fatalf("%d pickups remain after their keeper travelled", len(r.parts.pickups))
	}
	if gone := of[proto.LaidGone](r.Events(r.bob.number)); !slices.ContainsFunc(gone, func(e proto.LaidGone) bool { return e.ID == id }) {
		t.Errorf("the old world was not told pickup %d ended: %+v", id, gone)
	}
}

func TestCrossbowTentPegs(t *testing.T) {
	t.Parallel()
	r := playWeapon(t, progress.Crossbow, 0, 1)
	k := xbowOf(2, 0, 1)
	r.foe.pos = r.by(4, 0)
	a, b := r.other(0, 5, 2), r.other(1, 5, -3)
	fourth := new(thing)
	*fourth = *a
	fourth.brain = &brain{at: r.now, ready: r.now + 600, speed: 1e-9}
	fourth.id, fourth.pos = 1<<20, r.by(6, 4)
	r.things = append(r.things, fourth)
	r.use(2, [3]float64{})
	pass(r.Server, 0.5)
	for i, o := range []*thing{r.foe, a, b} {
		if hurtBy(o) != k.Harm || o.pinUntil <= r.now || o.pinUntil > r.now+k.Shot.Pin {
			t.Errorf("%d took %d and is pinned for %.1f s", i, hurtBy(o), o.pinUntil-r.now)
		}
	}
	if hurtBy(fourth) != 0 || fourth.pinUntil != 0 {
		t.Error("one bolt has three pegs, and a fourth got one too")
	}
	r = playWeapon(t, progress.Crossbow, 0, 1)
	r.foe.pos = r.by(4, 0)
	far := r.other(0, 4, 8)
	r.use(2, [3]float64{})
	pass(r.Server, 0.5)
	if hurtBy(r.foe) == 0 || far.pinUntil != 0 {
		t.Error("a peg flew 8 blocks")
	}
}

func TestCrossbowLostProperty(t *testing.T) {
	t.Parallel()
	r := playWeapon(t, progress.Crossbow, 0, 2)
	k := xbowOf(2, 0, 2)
	l, _ := combat.Own[combat.LostProperty](k)
	r.foe.pos = r.by(4, 0)
	r.Events(r.bob.number)
	r.use(2, [3]float64{})
	pass(r.Server, 0.25)
	if got := hurtBy(r.foe); got != k.Harm {
		t.Errorf("before the crate it took %d, want %d", got, k.Harm)
	}
	pass(r.Server, 0.5)
	if got := hurtBy(r.foe); got != k.Harm+l.Harm {
		t.Errorf("with the crate it took %d, want %d and %d", got, k.Harm, l.Harm)
	}
	r.foe.brain.ready = 0
	r.lob(r.foe, r.ann)
	pass(r.Server, 0.1)
	if r.foe.brain.attack != nil {
		t.Error("it throws from inside the crate")
	}
	if crates := chased(r.Events(r.bob.number), r.foe); len(crates) != 1 {
		t.Errorf("the crate is told as %+v", crates)
	}
}

func TestCrossbowHopHopHop(t *testing.T) {
	t.Parallel()
	r := playWeapon(t, progress.Crossbow, 0, 0, 1)
	k := xbowOf(3, 0, 0, 1)
	r.foe.pos = r.by(4, 0)
	second, third := r.other(0, 6, 4), r.other(1, 3, 8)
	was := r.foe.pos
	r.use(3, [3]float64{})
	if hurtBy(second) != 0 {
		t.Error("it is on two at once")
	}
	pass(r.Server, 1.2)
	for i, o := range []*thing{r.foe, second, third} {
		if got := hurtBy(o); got != k.Harm {
			t.Errorf("%d took %d, want %d", i, got, k.Harm)
		}
	}
	if flat(r.foe.pos, was) > 0.1 {
		t.Error("the boot pushes")
	}
}

func TestCrossbowHitchARide(t *testing.T) {
	t.Parallel()
	r := playWeapon(t, progress.Crossbow, 0, 0, 2)
	k := xbowOf(3, 0, 0, 2)
	r.foe.pos = r.by(5, 0)
	beside := r.other(0, 5, 4)
	r.use(3, [3]float64{})
	if got := hurtBy(r.foe); got != k.Harm {
		t.Errorf("it took %d, want %d", got, k.Harm)
	}
	if hurtBy(beside) != 0 || len(r.shots) != 0 {
		t.Error("the ride hits one beside it, or a boot flies on alone")
	}
	if k.Move == nil || k.Move.Blocks != 8 || k.Move.Back {
		t.Errorf("it goes %+v, want 8 blocks on", k.Move)
	}
}

func TestCrossbowJackInTheBox(t *testing.T) {
	t.Parallel()
	r := playWeapon(t, progress.Crossbow, 0, 0, 0, 1)
	trap := xbowOf(4, 0, 0, 0, 1).Shot.Trap
	r.foe.pos = r.by(0, 9)
	r.use(4, [3]float64{})
	pass(r.Server, 2)
	if len(r.parts.traps) != 1 || hurtBy(r.foe) != 0 {
		t.Fatalf("%d crates wait, and it took %d", len(r.parts.traps), hurtBy(r.foe))
	}
	at := r.parts.traps[0].said.Pos
	r.foe.pos = [3]float64{at[0] + trap.Radius - 0.2, at[1], at[2]}
	pass(r.Server, 0.2)
	if got := hurtBy(r.foe); got != trap.Harm {
		t.Errorf("BOING! took %d, want %d", got, trap.Harm)
	}
	if len(r.parts.traps) != 0 {
		t.Error("the crate still waits")
	}
	r.use(4, [3]float64{})
	r.foe.pos = r.by(-9, 9)
	pass(r.Server, 12)
	if len(r.parts.traps) != 0 {
		t.Error("a crate nobody came to is still there after 12 seconds")
	}
}

func TestCrossbowAllHands(t *testing.T) {
	t.Parallel()
	w, _ := combat.Own[combat.WindUp](xbowOf(4, 0, 0, 0, 2))
	for _, c := range []struct {
		say    string
		friend float64 // how far off the friend stands
		held   float64
		clicks int
	}{{"alone", 9, 3, 3}, {"a friend at the crank", 2, 3, 4}, {"a friend, and a tap", 2, 0.1, 2}} {
		r := playWeapon(t, progress.Crossbow, 0, 0, 0, 2)
		r.stand(r.bob, -c.friend, 0)
		r.foe.pos = r.by(6, 0)
		r.Handle(r.ann.number, proto.Strike{Skill: 4})
		pass(r.Server, c.held)
		r.Handle(r.ann.number, proto.Hold{Skill: 4})
		pass(r.Server, 1.5)
		if got := hurtBy(r.foe); got != w.Harms[c.clicks-1] {
			t.Errorf("%s: it took %d, want %d", c.say, got, w.Harms[c.clicks-1])
		}
	}
}

func TestCrossbowLostBoot(t *testing.T) {
	t.Parallel()
	r := playWeapon(t, progress.Crossbow, 0, 0, 0, 0, 1)
	k := xbowOf(5, 0, 0, 0, 0, 1)
	l, _ := combat.Own[combat.LostBoots](k)
	r.foe.pos = r.by(6, 0)
	edge := r.other(0, 6, 3.6) // under a boot
	behind := r.other(1, -3, 0)
	r.use(5, [3]float64{})
	pass(r.Server, 2.1)
	if got := hurtBy(r.foe); got >= 11*k.Harm+l.Harm {
		t.Errorf("the boots are down already: %d", got)
	}
	pass(r.Server, 0.6)
	if got := hurtBy(r.foe); got != 11*k.Harm+l.Harm {
		t.Errorf("it took %d, want %d and both boots, %d", got, 11*k.Harm, l.Harm)
	}
	if hurtBy(edge) < l.Harm || hurtBy(behind) != 0 {
		t.Errorf("under a boot %d, behind the keeper %d", hurtBy(edge), hurtBy(behind))
	}
}

func TestCrossbowLostBootsEndWhenKeeperFalls(t *testing.T) {
	t.Parallel()
	r := playWeapon(t, progress.Crossbow, 0, 0, 0, 0, 1)
	r.foe.pos = r.by(6, 0)
	r.use(5, [3]float64{})
	pass(r.Server, 2.1)
	was := hurtBy(r.foe)
	ids := keeps[boltsKept](r.Server).boots[r.ann]
	if len(ids) != 1 {
		t.Fatal("the boots were not shown falling")
	}
	id := ids[0]
	r.Events(r.bob.number)
	r.knockDown(r.ann, r.now)
	ended := false
	for _, e := range events[proto.SpotEnded](r.Server, r.bob.number) {
		ended = ended || e.ID == id
	}
	if !ended {
		t.Fatal("the fallen keeper's boots are still shown")
	}
	pass(r.Server, 0.7)
	if got := hurtBy(r.foe); got-was > r.skills[4].Harm {
		t.Fatalf("the fallen keeper's boots took %d more harm", got-was)
	}
}

// Rocket Boot: through the fire the boot flies twice as far and kicks up, not
// back.
func TestCrossbowRocketBoot(t *testing.T) {
	t.Parallel()
	r := playMix(t)
	who := r.keeperOf(progress.Crossbow)
	r.put(who, -10, 0)
	r.foe.pos = r.at(9, 0) // farther than the boot flies by itself
	r.lay(r.cat, "burning_ground", r.at(-5, 0))
	r.hit(who, r.blow(who, "the_other_boot", [3]float64{}, 0, r.now))
	pass(r.Server, 0.95)
	r.wantMix("rocket_boot", who, r.cat)
	if got := hurtBy(r.foe); got != 22 {
		t.Errorf("it took %d, want 22", got)
	}
	if r.foe.parts.airUntil <= r.now || math.Abs(r.foe.pos[0]-r.at(9, 0)[0]) > 0.1 {
		t.Errorf("it is not kicked up: in the air until %.1f at %.1f, at %v", r.foe.parts.airUntil, r.now, r.foe.pos)
	}
	if len(r.spots) != 1 {
		t.Errorf("%d fires are left, want 1", len(r.spots))
	}
}
