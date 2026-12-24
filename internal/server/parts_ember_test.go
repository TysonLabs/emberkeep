package server

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// The Twists and masteries of the Fire Staff and the Ember Censer (#482),
// each played as data/weapons has it.

// twistRun is a Sparring fight (partRun) with a weapon of the game's own
// file and some picks.
func twistRun(t *testing.T, f progress.Type, tw progress.Twists) *partRun {
	t.Helper()
	s, ann, bob, foe := pairInRun(t, f)
	tune := *s.tuning()
	tune.Power.WeaponHarm = 0
	s.progress = &tune
	ann.char.Weapons[f].Twists = tw
	r := &partRun{Server: s, t: t, ann: ann, bob: bob, foe: foe, skills: combat.Of(f).Twisted(tw).Skills}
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

// cast uses the skill with an id at a point.
func (r *partRun) cast(id string, point [3]float64) {
	r.t.Helper()
	f := r.ann.char.Hand
	for i, k := range r.skills {
		if k.ID == id {
			r.ann.char.Loadout[f] = [progress.BarSlots]uint8{uint8(k.Level)}
			r.use(i+1, point)
			return
		}
	}
	r.t.Fatalf("no skill %s", id)
}

// about says whether two amounts are within a small one of each other.
func about(a, b, by float64) bool { return math.Abs(a-b) <= by }

// Fuse harms nobody on the strip; its spark bursts at the far end, or at
// the wall it meets.
func TestFuseBurstsAtTheFarEnd(t *testing.T) {
	t.Parallel()
	for _, wall := range []bool{false, true} {
		r := twistRun(t, progress.FireStaff, picked(2, 2))
		r.stand(r.ann, -5, 0)
		far := r.other(0, 6, 1)
		r.foe.pos = r.by(1, 0.3) // on the line, near its start
		if wall {
			for y := range 3 {
				r.grounds.Set(int(math.Floor(r.ann.pos[0]))+3, int(math.Floor(r.ann.pos[1]))+y, int(math.Floor(r.ann.pos[2])), world.Stone)
			}
			r.foe.pos, far.pos = r.by(7, 0), r.by(2, 1)
		}
		r.cast("flame_line", [3]float64{})
		pass(r.Server, 0.75)
		if hurtBy(r.foe) != 0 || hurtBy(far) != 0 {
			t.Fatalf("wall %v: the line harmed %d and %d before its end", wall, hurtBy(r.foe), hurtBy(far))
		}
		pass(r.Server, 0.15)
		want := combat.Of(progress.FireStaff).Twisted(picked(2, 2)).Pick(3).Spot.End.Harm
		if got := hurtBy(far); got != want {
			t.Errorf("wall %v: at its end it took %d, want %d", wall, got, want)
		}
		if hurtBy(r.foe) != 0 {
			t.Errorf("wall %v: it reached who is not at its end", wall)
		}
		seen := events[proto.Spot](r.Server, r.bob.number)
		if len(seen) != 2 || seen[0].Length <= 0 || (seen[0].Length < 5.9) != wall || seen[1].Radius != 3 || seen[1].Twist != proto.TwistLook(2, 2) {
			t.Errorf("wall %v: Bob was told %+v", wall, seen)
		}
	}
}

// Three Little Fires sends each little ball to an enemy of its own, and the
// one the big ball hit comes last. It passes who it is not meant for.
func TestThreeLittleFiresEachFindTheirOwn(t *testing.T) {
	t.Parallel()
	k := combat.Of(progress.FireStaff).Twisted(picked(3, 1)).Pick(4)
	big, burn, little := k.Harm, k.Shot.Burn.Harm*k.Shot.Burn.Ticks, k.Shot.Split.Harm
	r := twistRun(t, progress.FireStaff, picked(3, 1))
	r.stand(r.ann, -4, 0) // foe is 6 off
	a, c := r.other(0, 10.5, 0), r.other(1, 6, -13)
	r.cast("fireball", [3]float64{})
	pass(r.Server, 3)
	for _, o := range []struct {
		say  string
		t    *thing
		want int
	}{{"the one it hit", r.foe, big + burn + little}, {"behind it", a, little}, {"too far", c, 0}} {
		if got := hurtBy(o.t); got != o.want {
			t.Errorf("%s took %d, want %d", o.say, got, o.want)
		}
	}
	shots := events[proto.Shot](r.Server, r.bob.number)
	if len(shots) != 4 || shots[1].Twist != proto.TwistLook(3, 1) || shots[1].Width >= shots[0].Width {
		t.Errorf("Bob was told of %+v", shots)
	}
	if len(r.shots) != 0 {
		t.Errorf("%d shots left", len(r.shots))
	}
}

// The Snowball Effect hits each enemy once, takes it along, and bursts at
// its end for the others there. A creature that rides does nothing.
func TestTheSnowballCarriesEnemies(t *testing.T) {
	t.Parallel()
	k := combat.Of(progress.FireStaff).Twisted(picked(3, 2)).Pick(4)
	harm := k.Harm + k.Shot.Burn.Harm*k.Shot.Burn.Ticks
	r := twistRun(t, progress.FireStaff, picked(3, 2))
	r.stand(r.ann, -10, 0) // foe is 12 off
	was := r.foe.pos
	end := r.other(0, 12+k.Shot.Rolls.Blocks, 2.6) // beside the end of its way
	r.windUpSoon(r.foe)
	r.cast("fireball", [3]float64{})
	pass(r.Server, 0.5+0.5)
	if !r.foe.parts.rides || r.foe.brain.attack != nil {
		t.Errorf("the foe rides %v, and attacks %v", r.foe.parts.rides, r.foe.brain.attack != nil)
	}
	pass(r.Server, 3)
	if got := r.foe.pos[0] - was[0]; !about(got, k.Shot.Rolls.Blocks-1, 1) {
		t.Errorf("it was taken %.1f blocks along", got)
	}
	if r.foe.parts.rides {
		t.Error("it still rides")
	}
	if a, b := hurtBy(r.foe), hurtBy(end); a != harm || b != harm {
		t.Errorf("the one it carried took %d and the one at its end %d, want %d each", a, b, harm)
	}
	if len(r.parts.ember.balls) != 0 {
		t.Error("a ball is left")
	}
}

// windUpSoon lets a creature attack at once.
func (r *partRun) windUpSoon(t *thing) { t.brain.ready = 0 }

// A keeper who leaves takes their ball away, and lets go who rides on it.
func TestALeaverLetsTheSnowballGo(t *testing.T) {
	t.Parallel()
	r := twistRun(t, progress.FireStaff, picked(3, 2))
	r.stand(r.ann, -4, 0)
	r.cast("fireball", [3]float64{})
	pass(r.Server, 0.6)
	if !r.foe.parts.rides {
		t.Fatal("the foe does not ride")
	}
	r.Leave(r.ann.number)
	if r.foe.parts.rides || len(r.parts.ember.balls) != 0 {
		t.Error("it rides on without its ball")
	}
}

// Star Family lands five small stars round Meteor, one after the other.
func TestStarFamilyFollowsTheMeteor(t *testing.T) {
	t.Parallel()
	tw := progress.Twists{Mastery: 1}
	a := combat.Of(progress.FireStaff).Twisted(tw).Pick(5).Spot.After
	r := twistRun(t, progress.FireStaff, tw)
	at := r.by(2, 0)
	last, _ := a.Place(a.Count-1, at, 0)
	r.foe.pos, r.other(0, 0, 0).pos = last, [3]float64{at[0] + a.Out, at[1], at[2]}
	first := r.spar.foes[0]
	if first == r.foe {
		first = r.spar.foes[1]
	}
	r.cast("meteor", at)
	from := r.now
	pass(r.Server, a.Delay-0.05)
	if hurtBy(first) != 0 {
		t.Fatalf("the first star landed early: %d", hurtBy(first))
	}
	pass(r.Server, 0.1)
	if hurtBy(first) != a.Harm || hurtBy(r.foe) != 0 {
		t.Errorf("after the first star: %d and %d", hurtBy(first), hurtBy(r.foe))
	}
	passTo(r.Server, from+a.Delay+a.Every*float64(a.Count))
	if hurtBy(r.foe) != a.Harm {
		t.Errorf("the last star took %d, want %d", hurtBy(r.foe), a.Harm)
	}
}

// Pass It On: the glow hops to the most hurt friend in reach and goes with
// them; with no friend hurt it stays with its user.
func TestPassItOnFindsTheMostHurt(t *testing.T) {
	t.Parallel()
	k := combat.Of(progress.EmberCenser).Twisted(picked(1, 1)).Pick(2)
	glow := k.Spot.Glow
	heals := glow.Heal * int(glow.Seconds/glow.Every+1e-9)
	for _, alone := range []bool{false, true} {
		r := twistRun(t, progress.EmberCenser, picked(1, 1))
		r.ann.health = 10
		if !alone {
			r.bob.health = 10
		}
		r.stand(r.bob, -6, 0)
		r.cast("warm_glow", [3]float64{})
		pass(r.Server, k.Spot.Seconds+0.01)
		ann, bob := r.ann.health, r.bob.health
		r.stand(r.bob, -9, 0) // it goes along
		r.Events(r.bob.number)
		pass(r.Server, glow.Seconds+0.1)
		wantA, wantB := 0, heals
		if alone {
			wantA, wantB = heals, 0
		}
		if a, b := r.ann.health-ann, r.bob.health-bob; a != wantA || b != wantB {
			t.Errorf("alone %v: the glow healed Ann %d and Bob %d, want %d and %d", alone, a, b, wantA, wantB)
		}
		if len(r.spots) != 0 {
			t.Errorf("%d spots left", len(r.spots))
		}
	}
}

// Pocket Ember: a hurt friend takes it, a whole one lets it lie, and its
// own user only when they come back to it. A second takes the first's place.
func TestAPocketEmberIsPickedUp(t *testing.T) {
	t.Parallel()
	k := combat.Of(progress.EmberCenser).Twisted(picked(1, 2)).Pick(2)
	heal := k.Spot.Leaves.Heal
	r := twistRun(t, progress.EmberCenser, picked(1, 2))
	r.cast("warm_glow", [3]float64{})
	pass(r.Server, k.Spot.Seconds+0.1)
	laid := events[proto.Laid](r.Server, r.bob.number)
	if len(laid) != 1 || laid[0].What != proto.LaidPickup || laid[0].Twist != proto.TwistLook(1, 2) {
		t.Fatalf("Bob was told %+v", laid)
	}
	r.ann.health = 20
	pass(r.Server, 0.5)
	if r.ann.health != 20 {
		t.Error("she took it without stepping away")
	}
	at := r.ann.pos
	r.stand(r.bob, 0.8, 0)
	pass(r.Server, 0.1)
	if len(r.parts.ember.embers) != 1 {
		t.Fatal("a whole friend took it")
	}
	r.bob.health = 30
	pass(r.Server, 0.1)
	if r.bob.health != 30+heal || len(r.parts.ember.embers) != 0 {
		t.Errorf("Bob has %d, want %d", r.bob.health, 30+heal)
	}
	if gone := events[proto.LaidGone](r.Server, r.bob.number); len(gone) != 1 || gone[0].By != r.bob.number || gone[0].ID != laid[0].ID {
		t.Errorf("Bob was told %+v", gone)
	}

	r.stand(r.bob, -6, 0)
	r.ann.health = r.ann.most()
	for range 2 {
		r.cast("warm_glow", [3]float64{})
		pass(r.Server, k.Spot.Seconds+0.1)
	}
	if n := len(r.parts.ember.embers); n != 1 {
		t.Fatalf("%d embers lie, want 1", n)
	}
	r.stand(r.ann, -3, 0)
	pass(r.Server, 0.1)
	r.ann.health = 20
	r.stand(r.ann, at[0]-r.ann.pos[0], at[2]-r.ann.pos[2])
	pass(r.Server, 0.1)
	if r.ann.health != 20+heal {
		t.Errorf("back at it she has %d, want %d", r.ann.health, 20+heal)
	}
	r.cast("warm_glow", [3]float64{})
	pass(r.Server, k.Spot.Seconds+0.1)
	r.Leave(r.ann.number)
	if len(r.parts.ember.embers) != 0 {
		t.Error("her ember stays when she leaves")
	}
}

// Pop pushes the enemies near its wearer as the ward is used up, and not
// before; Keep Warm heals its wearer by what is left at its end.
func TestAWardPopsOrKeepsWarm(t *testing.T) {
	t.Parallel()
	for choice := 1; choice <= 2; choice++ {
		r := twistRun(t, progress.EmberCenser, picked(2, choice))
		w := r.skills[2].Spot.Ward
		r.bob.health = 40
		r.cast("ember_shield", r.bob.pos)
		pass(r.Server, 0.6)
		if r.bob.ward != w.Absorb {
			t.Fatalf("Bob's ward is %d", r.bob.ward)
		}
		r.foe.pos = [3]float64{r.bob.pos[0] - 1.5, r.bob.pos[1], r.bob.pos[2]}
		was := r.foe.pos
		r.harm(r.bob, r.foe, 10, r.now)
		if r.foe.pos != was {
			t.Fatal("it was pushed while the ward holds")
		}
		if choice == 1 {
			r.harm(r.bob, r.foe, w.Absorb, r.now)
			if got := was[0] - r.foe.pos[0]; !about(got, w.Pop.Knock, 0.01) {
				t.Errorf("Pop pushed it %.2f blocks, want %v", got, w.Pop.Knock)
			}
			if r.bob.health != 30 {
				t.Errorf("Bob has %d", r.bob.health)
			}
			continue
		}
		pass(r.Server, w.Seconds)
		if want := 40 + int(math.Round(w.Mends*float64(w.Absorb-10))); r.bob.health != want || r.bob.ward != 0 {
			t.Errorf("Keep Warm left Bob with %d, want %d", r.bob.health, want)
		}
		pass(r.Server, 1)
		if flat(r.foe.pos, was) > 0.01 {
			t.Error("Keep Warm pushed")
		}
	}
}

// Good Morning reaches 7 blocks, and gives each friend a sun that goes with
// them; a second one does not add to the first.
func TestGoodMorningGivesEachFriendASun(t *testing.T) {
	t.Parallel()
	tw := progress.Twists{Mastery: 1}
	sp := combat.Of(progress.EmberCenser).Twisted(tw).Pick(5).Spot
	r := twistRun(t, progress.EmberCenser, tw)
	r.ann.health, r.bob.health = 10, 10
	r.stand(r.bob, -6.5, 0)
	r.cast("rekindle", r.ann.pos)
	pass(r.Server, sp.Every+0.01)
	if r.bob.health != 10+sp.Heal || len(r.spots) != 2 {
		t.Fatalf("Bob has %d, and there are %d suns", r.bob.health, len(r.spots))
	}
	suns := 0
	for _, e := range events[proto.Spot](r.Server, r.bob.number) {
		if e.Follow > 0 && e.Heal && e.Twist == proto.TwistLook(progress.TwistMastery, 1) {
			suns++
		}
	}
	if suns != 2 {
		t.Errorf("Bob was told of %d suns", suns)
	}
	r.stand(r.bob, -12, 0)
	pass(r.Server, sp.Glow.Seconds+0.1)
	if want := 10 + sp.Heal + sp.Glow.Heal*int(sp.Glow.Seconds/sp.Glow.Every); r.bob.health != want || r.ann.health != want {
		t.Errorf("Bob has %d and Ann %d, want %d", r.bob.health, r.ann.health, want)
	}
	if len(r.spots) != 0 {
		t.Errorf("%d spots left", len(r.spots))
	}
}

// The levels and the worn weapon change the new parts as they do the
// others.
func TestLevelsChangeTheEmberParts(t *testing.T) {
	t.Parallel()
	staff, censer := combat.Of(progress.FireStaff), combat.Of(progress.EmberCenser)
	k := combat.Levelled(staff.Twisted(picked(3, 1)).Pick(4), 2, 3)
	if base := staff.Twisted(picked(3, 1)).Pick(4).Shot.Split.Harm; k.Shot.Split.Harm != 2*base {
		t.Errorf("a split's harm is %d, want %d", k.Shot.Split.Harm, 2*base)
	}
	m := progress.Twists{Mastery: 1}
	if a, b := staff.Twisted(m).Pick(5).Spot.After.Harm, combat.Levelled(staff.Twisted(m).Pick(5), 2, 3).Spot.After.Harm; b != 2*a {
		t.Errorf("a star's harm is %d, want %d", b, 2*a)
	}
	if a, b := censer.Twisted(m).Pick(5).Spot.Glow.Heal, combat.Levelled(censer.Twisted(m).Pick(5), 2, 3).Spot.Glow.Heal; b != 3*a {
		t.Errorf("a sun's heal is %d, want %d", b, 3*a)
	}
	if a, b := censer.Twisted(picked(1, 2)).Pick(2).Spot.Leaves.Heal, combat.Levelled(censer.Twisted(picked(1, 2)).Pick(2), 2, 3).Spot.Leaves.Heal; b != 3*a {
		t.Errorf("an ember's heal is %d, want %d", b, 3*a)
	}
}
