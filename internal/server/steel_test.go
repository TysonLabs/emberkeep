package server

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/creature"
	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The Twists of the Sword & Shield and the Bow (#481), each as
// data/weapons has it.

// steelRun is partRun with a weapon of the game and picks.
func steelRun(t *testing.T, f progress.Type, tw progress.Twists) *partRun {
	t.Helper()
	s, ann, bob, foe := pairInRun(t, f)
	ann.char.Weapons[f].Twists = tw
	tune := *s.tuning()
	tune.Power.WeaponHarm = 0
	s.progress = &tune
	r := &partRun{Server: s, t: t, ann: ann, bob: bob, foe: foe}
	r.skills = combat.Of(f).Twisted(tw).Skills
	for i, o := range s.spar.foes {
		o.health, o.most = 1000, 1000
		o.brain.speed = 1e-9
		if o != foe {
			o.pos = [3]float64{proto.SparX - 6 + 2*float64(i), foe.pos[1], proto.SparZ + 10}
		}
	}
	r.stand(ann, 0, 0)
	r.stand(bob, -4, 0)
	r.Events(bob.number)
	return r
}

func TestAftershockHitsPastTheSlam(t *testing.T) {
	t.Parallel()
	r := steelRun(t, progress.SwordShield, picked(0, 1))
	after := r.skills[0].After
	near, far := r.foe, r.other(0, 7.5, 0)
	near.pos = r.by(3, 0)
	r.use(1, [3]float64{})
	if taken(near) != r.skills[0].Harm || taken(far) != 0 {
		t.Fatalf("at the slam: near took %d, far %d", taken(near), taken(far))
	}
	r.Handle(r.ann.number, proto.Moved{Pos: r.by(-3, 0), Yaw: 2}) // it stays where it was slammed
	pass(r.Server, after.Delay+0.05)
	if taken(near) != r.skills[0].Harm || taken(far) != after.Harm {
		t.Errorf("after it: near took %d, far %d, want %d", taken(near), taken(far), after.Harm)
	}
	pass(r.Server, 2)
	if taken(far) != after.Harm {
		t.Errorf("it hit again: %d", taken(far))
	}
	seen := 0
	for _, e := range events[proto.Spot](r.Server, r.bob.number) {
		if e.Twist == proto.TwistLook(0, 1) && e.Length == after.Length {
			seen++
		}
	}
	if seen != 1 {
		t.Errorf("Bob was told of %d second slams", seen)
	}
}

func TestLowWallKeepsCreaturesOut(t *testing.T) {
	t.Parallel()
	r := steelRun(t, progress.SwordShield, picked(0, 2))
	r.foe.pos = r.by(4, 0)
	r.use(1, [3]float64{})
	laid := events[proto.Laid](r.Server, r.bob.number)
	if len(laid) != 1 || laid[0].What != proto.LaidWall || laid[0].Twist != proto.TwistLook(0, 2) {
		t.Fatalf("Bob was told of %+v", laid)
	}
	r.foe.brain.speed = 0 // it walks again
	edge := r.skills[0].Edge
	for end := r.now + edge.Seconds - 0.2; r.now < end; {
		pass(r.Server, 0.05)
		dx, dz := r.foe.pos[0]-r.ann.pos[0], math.Abs(r.foe.pos[2]-r.ann.pos[2])
		if dx > 5 && dx < 6 && dz < edge.Width/2 {
			t.Fatalf("it stands in the wall, %.2f ahead", dx)
		}
	}
	// It is knee-high: a thrown thing goes over, and it hides nobody.
	if r.hides(r.foe, r.ann) {
		t.Error("a low wall hid Ann")
	}
	pass(r.Server, 0.5)
	if len(r.parts.solids) != 0 {
		t.Error("the wall did not go")
	}
}

func TestTheWholeKeepIsBiggerAndHasThreeWalls(t *testing.T) {
	t.Parallel()
	for _, choice := range []int{0, 1, 2} { // alone, and over each Twist
		tw := picked(0, choice)
		tw.Mastery = 1
		r := steelRun(t, progress.SwordShield, tw)
		k := r.skills[0]
		if k.Act != pose.Slam {
			t.Fatal("it is no slam: the combo and its sounds would miss it")
		}
		side := r.other(0, 7, 2)
		r.foe.pos = r.by(7.3, 0)
		r.use(1, [3]float64{})
		if taken(r.foe) != k.Harm || taken(side) != k.Harm {
			t.Fatalf("%d: 7 blocks away they took %d and %d, want %d", choice, taken(r.foe), taken(side), k.Harm)
		}
		if n := len(events[proto.Laid](r.Server, r.bob.number)); n != 3 {
			t.Errorf("%d: %d walls", choice, n)
		}
		if !r.hides(r.foe, r.ann) {
			t.Errorf("%d: Ann is not safe in her castle", choice)
		}
		r.stand(r.bob, 3, 0)
		if !r.hides(side, r.bob) {
			t.Errorf("%d: Bob is not safe in it", choice)
		}
	}
}

func TestUmbrellaSharesTheShieldWithTheNearestTwoBehind(t *testing.T) {
	t.Parallel()
	for _, choice := range []int{0, 1} {
		r := steelRun(t, progress.SwordShield, picked(1, choice))
		r.foe.pos = r.by(3, 0)
		r.use(2, [3]float64{})
		share := int(math.Round(10 * r.skills[1].Guard.Share))
		want := share
		if choice == 0 {
			want = 10
		}
		r.stand(r.bob, -2, 0)
		if got := r.guarded(r.ann, r.foe, 10, r.now); got != share {
			t.Errorf("%d: Ann takes %d", choice, got)
		}
		if got := r.guarded(r.bob, r.foe, 10, r.now); got != want {
			t.Errorf("%d: Bob behind her takes %d, want %d", choice, got, want)
		}
		if choice == 0 {
			continue
		}
		r.stand(r.bob, 1, 0)
		if got := r.guarded(r.bob, r.foe, 10, r.now); got != 10 {
			t.Errorf("before her he takes %d", got)
		}
		r.stand(r.bob, -r.skills[1].Guard.Shelter.Radius-1, 0)
		if got := r.guarded(r.bob, r.foe, 10, r.now); got != 10 {
			t.Errorf("far behind he takes %d", got)
		}
		r.stand(r.bob, -2, 0)
		back := r.other(0, -6, 0)
		if got := r.guarded(r.bob, back, 10, r.now); got != 10 {
			t.Errorf("from behind he takes %d", got)
		}
	}
	s, who := sparGrounds(t, 4)
	keeper := s.at(who[0])
	keeper.char.Weapons[progress.SwordShield].Level = progress.MaxLevel
	keeper.char.Weapons[progress.SwordShield].Twists = picked(1, 1)
	for _, w := range who[1:] {
		// Equal distance is deliberately allowed: the number still caps how
		// many friends share the shield.
		s.at(w).pos = [3]float64{keeper.pos[0] - 2, keeper.pos[1], keeper.pos[2]}
	}
	s.Handle(keeper.number, proto.Strike{Skill: 2})
	pass(s, 0.5)
	for i, w := range who[1:] {
		if got := s.shelters(keeper, s.at(w)); got != (i < 2) {
			t.Errorf("friend %d is sheltered: %v", i+1, got)
		}
	}
}

func TestSpinningTopTurnsThreeTimesWhereItsKeeperIs(t *testing.T) {
	t.Parallel()
	const spin = 4
	r := steelRun(t, progress.SwordShield, picked(3, 1))
	k := r.skills[spin-1]
	far := r.other(0, 8, 0)
	r.use(spin, [3]float64{})
	if taken(r.foe) != k.Harm || taken(far) != 0 {
		t.Fatalf("first turn: %d and %d", taken(r.foe), taken(far))
	}
	r.stand(r.ann, 6, 0) // she walks on
	r.foe.pos = r.by(-6, 0)
	far.pos = r.by(2, 0)
	pass(r.Server, 1)
	if taken(r.foe) != k.Harm || taken(far) != 2*k.Harm {
		t.Errorf("after three: %d and %d, want %d and %d", taken(r.foe), taken(far), k.Harm, 2*k.Harm)
	}
	pass(r.Server, 8)
	was := taken(far)
	r.use(spin, [3]float64{})
	r.Handle(r.ann.number, proto.Roll{})
	pass(r.Server, 1)
	if got := taken(far) - was; got != k.Harm {
		t.Errorf("a roll after the first turn: %d, want %d", got, k.Harm)
	}
}

// A delayed host tick spans all three turns; none is postponed to a later
// tick after its planned hit time.
func TestSpinningTopLandsEveryTurnDueInALateTick(t *testing.T) {
	t.Parallel()
	const spin = 4
	r := steelRun(t, progress.SwordShield, picked(3, 1))
	k := r.skills[spin-1]
	r.Handle(r.ann.number, proto.Strike{Skill: spin})
	r.Tick(k.Act.HitTime() + k.TurnEvery()*float64(k.Turns()-1) + 0.01)
	if got := taken(r.foe); got != k.Turns()*k.Harm {
		t.Errorf("a late tick landed %d harm, want %d", got, k.Turns()*k.Harm)
	}
}

func TestPartingGiftHoldsTheFirstWhoTouchesIt(t *testing.T) {
	t.Parallel()
	const leap = 2
	r := steelRun(t, progress.Bow, picked(1, 1))
	trap := r.skills[leap-1].Move.Trap
	r.foe.pos = r.by(4, 0)
	second := r.other(0, 5, 3)
	r.use(leap, [3]float64{})
	laid := events[proto.Laid](r.Server, r.bob.number)
	if len(laid) != 1 || laid[0].What != proto.LaidTrap || flat(laid[0].Pos, r.by(0, 0)) > 0.01 {
		t.Fatalf("Bob was told of %+v", laid)
	}
	pass(r.Server, 1)
	if len(r.parts.traps) != 1 {
		t.Fatal("it went off with nobody near")
	}
	r.foe.pos = laid[0].Pos
	pass(r.Server, 0.05)
	if r.slowAt(r.foe) != 0 || r.slowAt(second) == 0 {
		t.Errorf("held: foe %v, second %v", r.slowAt(r.foe), r.slowAt(second))
	}
	var gone, pinned int
	for _, e := range r.Events(r.bob.number) {
		switch e := e.(type) {
		case proto.LaidGone:
			if e.ID == laid[0].ID && e.By == r.ann.number {
				gone++
			}
		case proto.Pinned:
			pinned++
		}
	}
	if gone != 1 || pinned != 1 {
		t.Errorf("told gone %d, pinned %d", gone, pinned)
	}
	pass(r.Server, trap.Pin+0.1)
	if r.slowAt(r.foe) == 0 {
		t.Error("it is held for good")
	}
	// One that nobody touches goes by itself, and one goes with its keeper.
	pass(r.Server, 8)
	r.foe.pos = r.by(8, 0)
	r.use(leap, [3]float64{})
	pass(r.Server, trap.Seconds+0.1)
	if len(r.parts.traps) != 0 {
		t.Error("it waits for good")
	}
	r.use(leap, [3]float64{})
	r.dropOwn(r.ann)
	if len(r.parts.traps) != 0 {
		t.Error("it stayed when Ann went")
	}
}

func TestEagleHopMakesTheNextArrowAFullDraw(t *testing.T) {
	t.Parallel()
	const leap = 2
	r := steelRun(t, progress.Bow, picked(1, 2))
	basic := combat.Of(progress.Bow).Basic
	loose := func() int {
		was := taken(r.foe)
		r.foe.pos = r.by(4, 0)
		r.Handle(r.ann.number, proto.Strike{Yaw: 0, Draw: 1})
		pass(r.Server, 1.2)
		return taken(r.foe) - was
	}
	weak := loose()
	r.use(leap, [3]float64{})
	pass(r.Server, 0.6)
	full := loose()
	if want := fullDrawn(basic.Harm); full != want || weak >= full {
		t.Errorf("a quick arrow did %d, and %d after the hop, want %d", weak, full, want)
	}
	if again := loose(); again != weak {
		t.Errorf("the one after did %d, want %d", again, weak)
	}
	pass(r.Server, 8)
	r.use(leap, [3]float64{})
	pass(r.Server, r.skills[leap-1].Move.Ready+0.1)
	if late := loose(); late != weak {
		t.Errorf("too late it did %d, want %d", late, weak)
	}
}

func TestBounced(t *testing.T) {
	t.Parallel()
	s := newServer(t, 1)
	join(t, s, "Ann")
	w := s.blocksOf(proto.Grounds)
	// The floor of the grounds is a face that looks up.
	at := [3]float64{proto.SparX + 0.5, groundsFloor, proto.SparZ + 0.5}
	got := bounced(w, at, [3]float64{0.8, -0.6, 0})
	if want := ([3]float64{0.8, 0.6, 0}); dist3(got, want) > 1e-9 {
		t.Errorf("off the ground: %v, want %v", got, want)
	}
	at[1] += 2
	if got := bounced(w, at, [3]float64{1, 0, 0}); got[0] != -1 {
		t.Errorf("off nothing: %v", got)
	}
}

func TestRicochetGoesOnOffWhatItHits(t *testing.T) {
	t.Parallel()
	const pierce = 4
	for _, choice := range []int{0, 1} {
		r := steelRun(t, progress.Bow, picked(3, choice))
		k := r.skills[pierce-1]
		r.foe.pos = r.by(4, 0)
		wall := &solid{in: r.in(), area: strikeOn(r.ann.pos, 0, 7, 1, 6), height: 3, shots: combat.StopAll, from: r.now, until: r.now + 60}
		r.parts.solids = append(r.parts.solids, wall)
		r.use(pierce, [3]float64{})
		pass(r.Server, 2)
		want, turns := k.Harm, 0
		if choice == 1 {
			want, turns = 2*k.Harm, 1
		}
		if got := taken(r.foe); got != want {
			t.Errorf("%d: it took %d, want %d", choice, got, want)
		}
		if got := len(events[proto.ShotTurned](r.Server, r.bob.number)); got != turns {
			t.Errorf("%d: %d bounces told", choice, got)
		}
		if len(r.shots) != 0 {
			t.Errorf("%d: it flies on", choice)
		}
	}
}

func TestLightPathSpeedsFriendsUp(t *testing.T) {
	t.Parallel()
	const pierce = 4
	r := steelRun(t, progress.Bow, picked(3, 2))
	r.foe.pos = r.by(4, 0)
	r.use(pierce, [3]float64{})
	r.stand(r.bob, 5, 0)
	pass(r.Server, 1.2)
	if taken(r.foe) != r.skills[pierce-1].Harm {
		t.Errorf("it took %d", taken(r.foe))
	}
	var road, fast int
	for _, e := range r.Events(r.bob.number) {
		switch e := e.(type) {
		case proto.Spot:
			if e.Twist == proto.TwistLook(3, 2) && e.Length > 4 {
				road++
			}
		case proto.Status:
			fast++
		}
	}
	if road != 1 || fast == 0 || r.bob.parts.hasteUntil <= r.now {
		t.Errorf("road %d, fast %d", road, fast)
	}
	was := taken(r.foe)
	pass(r.Server, 6)
	if len(r.spots) != 0 || taken(r.foe) != was || r.bob.parts.hasteUntil > r.now {
		t.Error("the road stayed, or harmed")
	}
}

// hides says whether something keeps a creature's hit from a player.
func (r *partRun) hides(by *thing, p *player) bool {
	was := by.brain.attack
	defer func() { by.brain.attack = was }()
	by.brain.attack = creature.SeedlingHop
	return r.covered(by, p)
}

func (r *partRun) in() int { return r.ann.in }
