package server

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// The Storm Rod's skills (docs/storyboards/storm-rod.md), by their place.
const (
	leapfrog = iota + 1
	blinkAway
	staticSocks
	weatherVane
	joinTheStars
)

// row puts n creatures one after another, apart blocks on from foe, and gives
// them all, foe first.
func (r *partRun) row(n int, apart float64) []*thing {
	out := []*thing{r.foe}
	for i := range n - 1 {
		o, mind := *r.foe, *r.foe.brain
		o.id, o.brain, o.pos = 9000+i, &mind, r.by(2+apart*float64(i+1), 0)
		r.things = append(r.things, &o)
		r.spar.foes = append(r.spar.foes, &o)
		out = append(out, &o)
	}
	return out
}

func TestLeapfrogHopsOnceToEach(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		name     string
		mastery  uint8
		reach    int
		pushes   bool
		overWide bool // 7 blocks apart: only over water
		water    bool
	}{
		{"four", 0, 4, false, false, false},
		{"the Frog Star", 1, 6, true, false, false},
		{"too far on land", 0, 1, false, true, false},
		{"far over water", 0, 2, false, true, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			r := playWeapon(t, progress.StormRod, 0, 0, 0, 0, tt.mastery)
			r.stand(r.ann, -6, 0)
			r.foe.pos = r.by(2, 0)
			apart, n := 1.7, 8
			if tt.overWide {
				apart, n = 7, 2
			}
			row := r.row(n, apart)
			if tt.water {
				p := r.foe.pos
				r.blocksOf(r.foe.in).Set(int(math.Floor(p[0])), int(math.Floor(p[1]))-1, int(math.Floor(p[2])), world.Water)
			}
			at := row[1].pos[0]
			r.use(leapfrog, r.foe.pos)
			pass(r.Server, 2)
			hit := 0
			for _, o := range row {
				switch hurtBy(o) {
				case 0:
				case 24:
					hit++
				default:
					t.Errorf("one took %d, want 24 once", hurtBy(o))
				}
			}
			if want := min(tt.reach, n); hit != want {
				t.Errorf("it hit %d of %d, want %d", hit, n, want)
			}
			if pushed := row[1].pos[0] > at+0.3; pushed != tt.pushes {
				t.Errorf("pushed %v, want %v", pushed, tt.pushes)
			}
		})
	}
}

func TestRoundTripComesHome(t *testing.T) {
	t.Parallel()
	r := playWeapon(t, progress.StormRod, 1)
	far := r.other(0, 5, 0)
	r.use(leapfrog, r.foe.pos)
	if r.ann.hasteOf(r.now) != 1 {
		t.Error("she runs faster before it is home")
	}
	pass(r.Server, 1)
	if got := r.ann.hasteOf(r.now); got != 1.5 {
		t.Errorf("she runs at %v, want 1.5", got)
	}
	if hurtBy(r.foe) != 27 || hurtBy(far) != 27 {
		t.Errorf("they took %d and %d: it harms nobody on its way home", hurtBy(r.foe), hurtBy(far))
	}
	pass(r.Server, 3)
	if r.ann.hasteOf(r.now) != 1 {
		t.Error("she still runs faster after 3 s")
	}
}

func TestYoureItPopsOnTheLastOne(t *testing.T) {
	t.Parallel()
	r := playWeapon(t, progress.StormRod, 2)
	last := r.other(0, 5, 0)
	by := r.other(1, 5, 6.5) // too far for a hop, in no star's circle
	r.use(leapfrog, r.foe.pos)
	pass(r.Server, 0.5)
	by.pos = r.by(6, 1.5)
	if hurtBy(last) != 19 {
		t.Fatalf("the last one took %d, want 19", hurtBy(last))
	}
	pass(r.Server, 2)
	if hurtBy(last) != 31 || hurtBy(by) != 12 {
		t.Errorf("they took %d and %d, want 31 and 12", hurtBy(last), hurtBy(by))
	}
}

func TestBlinkLeavesAStar(t *testing.T) {
	t.Parallel()
	r := playWeapon(t, progress.StormRod, 0, 1)
	at := r.ann.pos
	r.use(blinkAway, [3]float64{})
	r.stand(r.ann, 8, 0)
	pass(r.Server, 0.5)
	if hurtBy(r.foe) != 0 {
		t.Fatal("a Blink hurts nobody")
	}
	r.foe.pos = at
	pass(r.Server, 0.2)
	if hurtBy(r.foe) != 15 {
		t.Errorf("the star took %d, want 15", hurtBy(r.foe))
	}
}

// A friend goes along only by saying yes: never by standing near.
func TestTakeMyHandAsksFirst(t *testing.T) {
	t.Parallel()
	r := playWeapon(t, progress.StormRod, 0, 2)
	r.stand(r.bob, -1, 0)
	r.use(blinkAway, [3]float64{})
	r.stand(r.ann, 8, 0)
	pass(r.Server, 0.1)
	var id int
	for _, e := range events[proto.Spot](r.Server, r.bob.number) {
		if e.Follow == r.bob.number {
			t.Fatal("Bob is moved by standing near")
		}
		if e.Family == progress.StormRod {
			id = e.ID
		}
	}
	if id == 0 {
		t.Fatal("no hand was held out")
	}
	moved := func() (out []proto.Spot) {
		for _, e := range events[proto.Spot](r.Server, r.bob.number) {
			if e.Follow == r.bob.number && !e.Patch {
				out = append(out, e)
			}
		}
		return out
	}
	r.Handle(r.ann.number, proto.Touch{ID: id})
	r.Handle(r.bob.number, proto.Touch{ID: id + 100})
	if len(moved()) != 0 {
		t.Fatal("a wrong hand moved somebody")
	}
	r.Handle(r.bob.number, proto.Touch{ID: id})
	r.Handle(r.bob.number, proto.Touch{ID: id})
	if got := moved(); len(got) != 1 || math.Abs(got[0].Inner-9) > 0.1 || math.Abs(got[0].Yaw) > 0.1 {
		t.Fatalf("Bob was told %+v, want one move of 9 blocks along +X", got)
	}
}

func TestTakeMyHandIsForWhoIsNearAndInTime(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct{ far, late float64 }{{4, 0}, {1, 3.1}} {
		r := playWeapon(t, progress.StormRod, 0, 2)
		r.stand(r.bob, -tt.far, 0)
		r.use(blinkAway, [3]float64{})
		id := 0
		for _, e := range events[proto.Spot](r.Server, r.bob.number) {
			id = e.ID
		}
		pass(r.Server, tt.late)
		r.Handle(r.bob.number, proto.Touch{ID: id})
		for _, e := range events[proto.Spot](r.Server, r.bob.number) {
			if e.Follow == r.bob.number {
				t.Errorf("%+v: Bob came along", tt)
			}
		}
	}
}

// shuffle walks Ann up and down for some seconds.
func (r *partRun) shuffle(seconds float64) {
	at := r.ann.pos
	for i := 0; seconds > 1e-9; i++ {
		p := at
		p[2] += 0.25 * math.Abs(float64(i%8)-4)
		r.Handle(r.ann.number, proto.Moved{Pos: p, Yaw: 0})
		pass(r.Server, 0.05)
		seconds -= 0.05
	}
	r.Handle(r.ann.number, proto.Moved{Pos: at, Yaw: 0})
	r.Handle(r.ann.number, proto.Moved{Pos: at, Yaw: 0})
}

func TestStaticSocksAreGatheredByWalking(t *testing.T) {
	t.Parallel()
	for _, walks := range []bool{false, true} {
		r := playWeapon(t, progress.StormRod)
		beside := r.other(0, 3.5, 1.5)
		r.use(staticSocks, [3]float64{})
		want := 10 + 8 // the poke's own star
		if walks {
			r.shuffle(2.6)
			want = 10 + 40
		} else {
			pass(r.Server, 2.6)
		}
		r.Handle(r.ann.number, proto.Strike{Point: r.foe.pos})
		pass(r.Server, 0.6)
		if hurtBy(r.foe) != want || hurtBy(beside) != want-10 {
			t.Errorf("walking %v: they took %d and %d, want %d and %d", walks, hurtBy(r.foe), hurtBy(beside), want, want-10)
		}
		r.Handle(r.ann.number, proto.Strike{Point: r.foe.pos})
		pass(r.Server, 0.6)
		if hurtBy(r.foe) != want+10 {
			t.Errorf("walking %v: the stars went twice", walks)
		}
	}
}

// A dodge roll takes the shuffle back, and stars nobody uses go out.
func TestStaticSocksGoOut(t *testing.T) {
	t.Parallel()
	r := playWeapon(t, progress.StormRod)
	r.Handle(r.ann.number, proto.Strike{Skill: staticSocks})
	r.Handle(r.ann.number, proto.Roll{})
	r.shuffle(2)
	r.Handle(r.ann.number, proto.Strike{Point: r.foe.pos})
	pass(r.Server, 0.6)
	if hurtBy(r.foe) != 10 || len(keeps[stormKept](r.Server).socks) != 0 {
		t.Errorf("cancelled socks hit for %d", hurtBy(r.foe))
	}
	r.use(staticSocks, [3]float64{})
	pass(r.Server, 2.5+6.2)
	if n := len(keeps[stormKept](r.Server).socks); n != 0 {
		t.Errorf("%d socks wait for ever", n)
	}
}

func TestHairRaisingFloats(t *testing.T) {
	t.Parallel()
	r := playWeapon(t, progress.StormRod, 0, 0, 1)
	r.use(staticSocks, [3]float64{})
	r.shuffle(2.6)
	r.Handle(r.ann.number, proto.Strike{Point: r.foe.pos})
	pass(r.Server, 0.5)
	if hurtBy(r.foe) != 45 {
		t.Errorf("it took %d, want 10 and 35", hurtBy(r.foe))
	}
	if r.lift(r.foe) < 1 {
		t.Error("it does not float")
	}
	pass(r.Server, 1.5)
	if r.lift(r.foe) != 0 {
		t.Error("it still floats after 1.5 s")
	}
}

func TestPassTheSpark(t *testing.T) {
	t.Parallel()
	r := playWeapon(t, progress.StormRod, 0, 0, 2)
	r.use(staticSocks, [3]float64{})
	r.shuffle(2.6)
	r.Handle(r.bob.number, proto.Stance{Fighting: true})
	r.stand(r.bob, 1, 0)
	pass(r.Server, 0.05)
	r.Handle(r.ann.number, proto.Strike{Point: r.foe.pos})
	pass(r.Server, 0.6)
	if hurtBy(r.foe) != 10 {
		t.Errorf("Ann's hit let Bob's stars go: %d", hurtBy(r.foe))
	}
	at := r.foe.health
	r.hurtBy(r.bob, r.foe, 1, r.now, proto.CauseBlow)
	pass(r.Server, 0.1)
	if got := at - r.foe.health; got != 36 {
		t.Errorf("Bob's hit took %d, want 1 and 35", got)
	}
}

func TestWeatherVaneStrikesTheNearest(t *testing.T) {
	t.Parallel()
	r := playWeapon(t, progress.StormRod)
	far := r.other(0, 4, 0)
	r.use(weatherVane, [3]float64{})
	pass(r.Server, 6.5)
	if hurtBy(r.foe) != 42 || hurtBy(far) != 0 {
		t.Errorf("they took %d and %d, want 6 strikes of 7 on the nearest", hurtBy(r.foe), hurtBy(far))
	}
}

func TestWindyDayBlowsTheWayTheArrowPoints(t *testing.T) {
	t.Parallel()
	r := playWeapon(t, progress.StormRod, 0, 0, 0, 1)
	x := r.foe.pos[0]
	r.use(weatherVane, [3]float64{})
	pass(r.Server, 0.6)
	if got := r.foe.pos[0] - x; math.Abs(got-2) > 0.05 {
		t.Errorf("it was blown %v blocks, want 2", got)
	}
}

func TestCatchMakesTheNextStrikeBigger(t *testing.T) {
	t.Parallel()
	r := playWeapon(t, progress.StormRod, 0, 0, 0, 2)
	thrower := r.other(0, 9, 0)
	beside := r.other(1, 2.8, 0)
	r.use(weatherVane, [3]float64{})
	pass(r.Server, 0.6) // the first strike is over
	was, health := hurtBy(r.foe), r.ann.health
	r.lob(thrower, r.ann)
	for range 60 {
		pass(r.Server, 0.05)
		if hurtBy(beside) > 0 {
			break
		}
	}
	if hurtBy(beside) != 8 || r.ann.health != health {
		t.Errorf("the big strike took %d of who stood beside, want 8 (Ann lost %d)", hurtBy(beside), health-r.ann.health)
	}
	if hurtBy(r.foe) <= was || r.ann.parts.caught != 0 {
		t.Errorf("the nearest took %d more, and Ann keeps %d shots herself", hurtBy(r.foe)-was, r.ann.parts.caught)
	}
}

// The first two stars are a poke, and only the third press is the long clip.
func TestJoinTheStars(t *testing.T) {
	t.Parallel()
	r := playWeapon(t, progress.StormRod)
	r.ann.char.Loadout[progress.StormRod] = [progress.BarSlots]uint8{8}
	k := &r.skills[joinTheStars-1]
	poke := combat.Of(progress.StormRod).Basic.Act
	out := r.other(0, 6, 3)
	for i, at := range [][3]float64{r.by(0.5, -2), r.by(6, 0), r.by(0.5, 2)} {
		r.Handle(r.ann.number, proto.Strike{Skill: joinTheStars, Point: at})
		want := poke
		if i == 2 {
			want = k.Act
		}
		if b := r.ann.blows; len(b) != 1 || b[0].skill.Act != want {
			t.Fatalf("press %d does not play %s", i+1, want.Name)
		}
		pass(r.Server, want.HitTime()+0.01)
	}
	if hurtBy(r.foe) != 0 {
		t.Error("it is hit before the lines meet")
	}
	pass(r.Server, 0.35)
	if hurtBy(r.foe) != 50 || hurtBy(out) != 0 {
		t.Errorf("they took %d and %d, want 50 inside and 0 outside", hurtBy(r.foe), hurtBy(out))
	}
}
