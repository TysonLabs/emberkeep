package server

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The Warding Bell in a real fight (docs/storyboards/warding-bell.md). Ann
// holds it at its top level, foe is 2 blocks before her and Bob 4 behind.

// bellScaled gives a skill of Ann's as its level makes it.
func bellScaled(r *partRun, n int) *combat.Skill {
	return r.levelled(r.ann, &r.skills[n-1], progress.WardingBell)
}

func bellOwn[T combat.Part](t *testing.T, k *combat.Skill) T {
	t.Helper()
	v, ok := combat.Own[T](k)
	if !ok {
		t.Fatalf("%s has no such part", k.ID)
	}
	return v
}

func wardOf(p *player, now float64) int {
	if now >= p.wardFrom && now < p.wardUntil {
		return p.ward
	}
	return 0
}

// bellSpots gives the bell's Spots Ann's game heard of since it last asked.
func bellSpots(r *partRun, helps bool) (out []proto.Spot) {
	for _, e := range events[proto.Spot](r.Server, r.ann.number) {
		if e.Heal == helps {
			out = append(out, e)
		}
	}
	return out
}

func TestWardingBellDingRingsTwice(t *testing.T) {
	t.Parallel()
	r := playWeapon(t, progress.WardingBell)
	basic := combat.Of(progress.WardingBell).Basic
	e := bellOwn[combat.BellEcho](t, &basic)
	r.foe.pos = r.by(6, 0)
	r.Handle(r.ann.number, proto.Strike{Skill: 0})
	pass(r.Server, basic.Act.HitTime()+6/basic.Shot.Speed)
	if got := hurtBy(r.foe); got != basic.Harm {
		t.Fatalf("the ring took %d, want %d", got, basic.Harm)
	}
	pass(r.Server, e.Delay+6/e.Speed)
	if got := hurtBy(r.foe); got != basic.Harm+e.Harm {
		t.Errorf("with its echo it took %d, want %d", got, basic.Harm+e.Harm)
	}
	shots := events[proto.Shot](r.Server, r.ann.number)
	if len(shots) != 2 || shots[1].Speed >= shots[0].Speed || math.Abs(shots[1].At-shots[0].At-e.Delay) > 1e-6 {
		t.Errorf("told of %+v: want a ring and a slower echo %v s later", shots, e.Delay)
	}
	pass(r.Server, 3)
	if got := hurtBy(r.foe); got != basic.Harm+e.Harm {
		t.Errorf("later it has taken %d", got)
	}
}

// The echo of Big Bell adds to the ward, and fills one that was used, but
// never past the two rings together.
func TestWardingBellBigBellEchoes(t *testing.T) {
	t.Parallel()
	r := playWeapon(t, progress.WardingBell)
	k := bellScaled(r, 1)
	e, first := bellOwn[combat.BellSwell](t, k), k.Spot.Ward.Absorb
	r.use(1, [3]float64{})
	pass(r.Server, k.Spot.Seconds+0.05)
	if a, b := wardOf(r.ann, r.now), wardOf(r.bob, r.now); a != first || b != first {
		t.Fatalf("the ring gave %d and %d, want %d", a, b, first)
	}
	r.warded(r.bob, first, r.now) // Bob's is used up before the echo
	pass(r.Server, e.Delay)
	if a, b := wardOf(r.ann, r.now), wardOf(r.bob, r.now); a != first+e.Absorb || b != e.Absorb {
		t.Errorf("after the echo they have %d and %d, want %d and %d", a, b, first+e.Absorb, e.Absorb)
	}
	pass(r.Server, k.Spot.Ward.Seconds+0.1)
	if a, hurt := wardOf(r.ann, r.now), hurtBy(r.foe); a != 0 || hurt != 0 {
		t.Errorf("at the end a ward of %d is left, and the enemy took %d", a, hurt)
	}
}

// Sing Along rings on from a friend, so it reaches one the ring did not, and
// each friend is helped once however many echoes they hear.
func TestWardingBellSingAlong(t *testing.T) {
	t.Parallel()
	for _, pick := range []uint8{0, 1} {
		r := playWeapon(t, progress.WardingBell, pick)
		k := bellScaled(r, 1)
		e := bellOwn[combat.BellSwell](t, k)
		r.use(1, [3]float64{})
		pass(r.Server, k.Spot.Seconds+0.05)
		r.stand(r.bob, -8, 0) // he walks out of the circle before the echo
		pass(r.Server, e.Delay)
		want := k.Spot.Ward.Absorb
		if pick == 1 {
			want += e.Absorb
		}
		if got := wardOf(r.bob, r.now); got != want {
			t.Errorf("pick %d: Bob, 8 blocks off, has %d, want %d", pick, got, want)
		}
		if got := wardOf(r.ann, r.now); got != k.Spot.Ward.Absorb+e.Absorb {
			t.Errorf("pick %d: Ann has %d, want one echo's more: %d", pick, got, k.Spot.Ward.Absorb+e.Absorb)
		}
	}
}

func TestWardingBellDoorbell(t *testing.T) {
	t.Parallel()
	r := playWeapon(t, progress.WardingBell, 2)
	d := bellOwn[combat.BellDoor](t, &r.skills[0])
	far := r.other(0, 9, 0)
	r.use(1, [3]float64{})
	pass(r.Server, 0.1)
	if got := flat(r.foe.pos, r.ann.pos); got < d.Radius {
		t.Errorf("an enemy inside as it rang is %.1f off, want out of %.1f", got, d.Radius)
	}
	was := r.by(d.Radius-0.5, 0)
	far.pos = was
	pass(r.Server, 0.1)
	if got := flat(far.pos, was); math.Abs(got-d.Knock) > 0.3 {
		t.Errorf("one that walked in was bumped %.1f, want %.1f", got, d.Knock)
	}
	if got := hurtBy(far) + hurtBy(r.foe); got != 0 {
		t.Errorf("the door took %d, want 0", got)
	}
	pass(r.Server, d.Seconds)
	far.pos = was
	pass(r.Server, 0.2)
	if got := flat(far.pos, was); got > 0.1 {
		t.Errorf("after its time it still bumped one %.1f", got)
	}
}

// My Own Bell wards its user at once, and shows a bell of light for as long as
// the ward holds.
func TestWardingBellMyOwnBell(t *testing.T) {
	t.Parallel()
	for pick, beside := range map[uint8]float64{0: -1.5, 1: -4} {
		r := playWeapon(t, progress.WardingBell, 0, pick)
		c := bellOwn[combat.BellCover](t, bellScaled(r, 2))
		r.stand(r.bob, beside, 0)
		r.Events(r.ann.number)
		r.use(2, [3]float64{})
		if a, b := wardOf(r.ann, r.now), wardOf(r.bob, r.now); a != c.Absorb || b != c.Absorb {
			t.Fatalf("pick %d: they have %d and %d, want %d", pick, a, b, c.Absorb)
		}
		var lights []proto.Spot
		for _, e := range bellSpots(r, true) {
			if e.Patch && e.Follow > 0 {
				lights = append(lights, e)
			}
		}
		if len(lights) != 2 {
			t.Fatalf("pick %d: %d bells of light, want 2", pick, len(lights))
		}
		pass(r.Server, 0.5)
		r.Events(r.ann.number)
		r.warded(r.bob, 1000, r.now)
		pass(r.Server, 0.1)
		if over := events[proto.SpotEnded](r.Server, r.ann.number); len(over) != 1 {
			t.Errorf("pick %d: %d bells ended with Bob's ward, want 1", pick, len(over))
		}
	}
	r := playWeapon(t, progress.WardingBell)
	r.use(2, [3]float64{})
	pass(r.Server, 0.2)
	if got := wardOf(r.bob, r.now); got != 0 {
		t.Errorf("with no Twist Bob, 4 blocks off, has %d, want 0", got)
	}
}

func TestWardingBellHopAlong(t *testing.T) {
	t.Parallel()
	r := playWeapon(t, progress.WardingBell, 0, 2)
	k := bellScaled(r, 2)
	c, h := bellOwn[combat.BellCover](t, k), k.Skips
	first, last, wide := r.foe, r.other(0, 3*h.Apart, 0), r.other(1, h.Apart, 5)
	first.pos = r.by(h.Apart, 0)
	r.use(2, [3]float64{})
	if got := wardOf(r.ann, r.now); got != c.Absorb {
		t.Errorf("Ann hops in a ward of %d, want %d", got, c.Absorb)
	}
	pass(r.Server, 0.1)
	if got := hurtBy(first); got != k.Harm || !(first.parts.stopUntil > r.now) {
		t.Errorf("the first hop took %d (want %d), flat until %.2f at %.2f", got, k.Harm, first.parts.stopUntil, r.now)
	}
	pass(r.Server, 2.1*h.Every)
	if a, b := hurtBy(last), hurtBy(wide); a != k.Harm || b != 0 {
		t.Errorf("the third took %d (want %d), and one beside the way %d", a, k.Harm, b)
	}
}

// Ring Back turns a thrown shot round, Finders Keepers keeps it for the next
// Ding, and Gift Wrap makes a ward of it for a friend.
func TestWardingBellRingBack(t *testing.T) {
	t.Parallel()
	for pick, id := range []string{"ring_back", "finders_keepers", "gift_wrap"} {
		r := playWeapon(t, progress.WardingBell, 0, 0, uint8(pick))
		k := bellScaled(r, 3)
		r.foe.pos = r.by(6, 0)
		r.lob(r.foe, r.ann)
		b := r.foe.brain
		pass(r.Server, b.start+b.attack.WindUp-r.now-k.Act.HitTime()-0.05)
		health := r.ann.health
		r.use(3, [3]float64{})
		pass(r.Server, 1.6)
		if r.ann.health != health {
			t.Errorf("%s: the shot hit Ann", id)
		}
		switch id {
		case "ring_back":
			if got := hurtBy(r.foe); got != k.Parry.Harm {
				t.Errorf("%s: the thrower took %d, want %d", id, got, k.Parry.Harm)
			}
		case "finders_keepers":
			if got := hurtBy(r.foe); got != 0 || r.ann.parts.caught != 1 {
				t.Fatalf("%s: it took %d and Ann keeps %d shots, want 0 and 1", id, got, r.ann.parts.caught)
			}
			r.Handle(r.ann.number, proto.Strike{Skill: 0})
			pass(r.Server, 2)
			basic := combat.Of(progress.WardingBell).Basic
			ding := basic.Harm + bellOwn[combat.BellEcho](t, &basic).Harm
			if got := hurtBy(r.foe); got != ding+k.Parry.Harm {
				t.Errorf("%s: the next Ding took %d, want %d", id, got, ding+k.Parry.Harm)
			}
		case "gift_wrap":
			if got := wardOf(r.bob, r.now); got != k.Parry.Ward.Absorb || hurtBy(r.foe) != 0 {
				t.Errorf("%s: Bob has a ward of %d, want %d", id, got, k.Parry.Ward.Absorb)
			}
		}
	}
}

func TestWardingBellLullaby(t *testing.T) {
	t.Parallel()
	r := playWeapon(t, progress.WardingBell)
	sl := r.skills[3].Spot.Sleep
	r.foe.pos = r.by(6, 0)
	out := r.other(0, 6, 6)
	r.use(4, r.by(6, 0))
	pass(r.Server, r.skills[3].Spot.Every+sl.Drowsy+0.1)
	if !r.foe.asleep(r.now) || out.asleep(r.now) || hurtBy(r.foe) != 0 {
		t.Fatalf("asleep %v (want true), beside it %v (want false), harm %d", r.foe.asleep(r.now), out.asleep(r.now), hurtBy(r.foe))
	}
	r.hurt(r.ann, r.foe, 1, r.now)
	if r.foe.asleep(r.now) {
		t.Error("a hit did not wake it")
	}
}

func TestWardingBellOffToBed(t *testing.T) {
	t.Parallel()
	r := playWeapon(t, progress.WardingBell, 0, 0, 0, 1)
	sl, d := r.skills[3].Spot.Sleep, bellOwn[combat.BellBed](t, &r.skills[3])
	r.foe.pos = r.by(4, 0)
	awake := r.other(0, 4, 5)
	stays := awake.pos
	r.use(4, r.by(4, 0))
	pass(r.Server, r.skills[3].Spot.Every+sl.Drowsy+0.05)
	was := r.foe.pos
	r.ann.yaw = math.Pi / 2 // she points to one side
	pass(r.Server, 2)
	if got := flat(r.foe.pos, was); math.Abs(got-2*d.Speed) > 0.3 || r.foe.pos[2] <= was[2] {
		t.Errorf("the sleeper went %.1f blocks (want %.1f) by %.1f to that side", got, 2*d.Speed, r.foe.pos[2]-was[2])
	}
	if !r.foe.asleep(r.now) || flat(awake.pos, stays) > 0.1 {
		t.Errorf("asleep still: %v; one awake went %.1f", r.foe.asleep(r.now), flat(awake.pos, stays))
	}
	pass(r.Server, sl.Seconds)
	if r.foe.asleep(r.now) {
		t.Error("it never wakes")
	}
	// It stays on the sand however long it is pointed away.
	if got := math.Hypot(r.foe.pos[0]-proto.SparX, r.foe.pos[2]-proto.SparZ); got > sparKeep+1e-6 {
		t.Errorf("it is %.1f from the middle, out of its ground", got)
	}
}

// A keeper in the way does not wake a sleeper that shuffles.
func TestWardingBellSleepersGoRoundKeepers(t *testing.T) {
	t.Parallel()
	r := playWeapon(t, progress.WardingBell, 0, 0, 0, 1)
	r.foe.pos = r.by(4, 0)
	r.stand(r.bob, 6.5, 0)
	r.use(4, r.by(4, 0))
	pass(r.Server, r.skills[3].Spot.Every+r.skills[3].Spot.Sleep.Drowsy+3)
	if !r.foe.asleep(r.now) {
		t.Error("it woke against Bob")
	}
}

func TestWardingBellDoorEndsOnTravel(t *testing.T) {
	t.Parallel()
	r := playWeapon(t, progress.WardingBell, 2)
	r.use(1, [3]float64{})
	doors := keeps[bellKept](r.Server).doors
	if len(doors) != 1 {
		t.Fatal("the Doorbell did not stand")
	}
	id := doors[0].shown
	r.Events(r.bob.number)
	r.Handle(r.ann.number, proto.Travel{To: proto.Land})
	if len(keeps[bellKept](r.Server).doors) != 0 {
		t.Fatal("the Doorbell stayed in the world its keeper left")
	}
	ended := 0
	for _, e := range events[proto.SpotEnded](r.Server, r.bob.number) {
		if e.ID == id {
			ended++
		}
	}
	if ended != 1 {
		t.Fatalf("the Doorbell was told ended %d times, want once", ended)
	}
}

func TestWardingBellPassTheYawn(t *testing.T) {
	t.Parallel()
	r := playWeapon(t, progress.WardingBell, 0, 0, 0, 2)
	y, sl := bellOwn[combat.BellYawn](t, &r.skills[3]), r.skills[3].Spot.Sleep
	r.foe.pos = r.by(5, 0)
	near, next := r.other(0, 5, 4), r.other(1, 5, 8)
	r.use(4, r.by(5, 0))
	pass(r.Server, r.skills[3].Spot.Every+sl.Drowsy+0.1)
	if !r.foe.asleep(r.now) || near.asleep(r.now) || !(near.parts.sleepUntil > r.now) || next.parts.sleepUntil > r.now {
		t.Fatalf("one sleeps, the next is drowsy and the third is not yet: %+v, %+v, %+v", r.foe.parts, near.parts, next.parts)
	}
	pass(r.Server, sl.Drowsy+0.1)
	if !near.asleep(r.now) || !(next.parts.sleepUntil > r.now) {
		t.Errorf("the yawn did not go on: %+v, %+v", near.parts, next.parts)
	}
	pass(r.Server, sl.Drowsy+0.1)
	if left := keeps[bellKept](r.Server).yawns; len(left) != 1 || left[0].left != y.Most-2 {
		t.Errorf("after two yawns %+v is left", left)
	}
}

func TestWardingBellEveningSong(t *testing.T) {
	t.Parallel()
	r := playWeapon(t, progress.WardingBell)
	g := bellOwn[combat.BellSong](t, bellScaled(r, 5))
	r.stand(r.bob, -4, 0)
	r.use(5, [3]float64{})
	if a, b := wardOf(r.ann, r.now), wardOf(r.bob, r.now); a != g.Rings[0].Absorb || b != 0 {
		t.Fatalf("the first ring gave %d and %d, want %d and 0", a, b, g.Rings[0].Absorb)
	}
	pass(r.Server, g.Every+0.05)
	if a, b := wardOf(r.ann, r.now), wardOf(r.bob, r.now); a != g.Rings[1].Absorb || b != a {
		t.Errorf("the second gave %d and %d, want %d", a, b, g.Rings[1].Absorb)
	}
	r.bob.down = true // a fallen friend is warded too
	pass(r.Server, g.Every)
	r.bob.down = false
	if a, b := wardOf(r.ann, r.now), wardOf(r.bob, r.now); a != g.Rings[2].Absorb || b != a {
		t.Errorf("the third gave %d and %d, want %d: the largest counts, and no sum", a, b, g.Rings[2].Absorb)
	}
	pass(r.Server, g.Seconds)
	if a, hurt := wardOf(r.ann, r.now), hurtBy(r.foe); a != 0 || hurt != 0 {
		t.Errorf("at the end %d is left, and the enemy took %d", a, hurt)
	}
}

// With the mastery a friend rings the last ring on, once.
func TestWardingBellTheWholeSpireSings(t *testing.T) {
	t.Parallel()
	r := playWeapon(t, progress.WardingBell, 0, 0, 0, 0, 1)
	g := bellOwn[combat.BellSong](t, bellScaled(r, 5))
	n := len(g.Rings)
	r.stand(r.bob, -10, 0)
	r.Events(r.ann.number)
	r.use(5, [3]float64{})
	pass(r.Server, float64(n-1)*g.Every+0.05)
	if got := wardOf(r.bob, r.now); got != g.Rings[n-1].Absorb {
		t.Fatalf("Bob, 10 blocks off, has %d, want %d", got, g.Rings[n-1].Absorb)
	}
	pass(r.Server, 3)
	var from []float64
	for _, e := range bellSpots(r, true) {
		if e.Radius == g.Rings[n-1].Radius {
			from = append(from, e.At[0]-r.ann.pos[0])
		}
	}
	if len(from) != 2 || math.Abs(from[0]) > 0.1 || math.Abs(from[1]+10) > 0.1 {
		t.Errorf("the last ring was rung from %v, want 0 and -10, once each", from)
	}
}

// The bell never sleeps, bumps or moves the end boss: it is only slowed.
func TestWardingBellLeavesABossStanding(t *testing.T) {
	t.Parallel()
	r := playWeapon(t, progress.WardingBell, 2, 0, 0, 2)
	r.foe.brain.rooted = true
	r.foe.pos = r.by(3, 0)
	was := r.foe.pos
	r.use(1, [3]float64{})
	pass(r.Server, 1)
	r.use(4, r.by(3, 0))
	pass(r.Server, 3)
	if d := flat(r.foe.pos, was); d > 0.1 || r.foe.asleep(r.now) {
		t.Errorf("it moved %.2f, asleep %v", d, r.foe.asleep(r.now))
	}
	if got := r.slowAt(r.foe); got >= 1 || got <= 0 {
		t.Errorf("it walks at %.2f of its speed, want slower, not stopped", got)
	}
}
