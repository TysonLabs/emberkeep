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

// The Sling's skills by their place in the weapon.
const (
	slingPot = iota + 1
	slingSmoke
	slingBall
	slingJam
	slingMarble
)

// A pot goes up and comes down: it harms nobody until it lands, then all it
// lands on once, and not what stepped out of its circle.
func TestSlingSplatPotLandsWhenItComesDown(t *testing.T) {
	t.Parallel()
	r := playWeapon(t, progress.Sling)
	r.foe.pos = r.by(10, 0)
	near, gone := r.other(0, 11.5, 0), r.other(1, 10, 1.5)
	r.use(slingPot, r.by(10, 0))
	pass(r.Server, 0.3)
	if got := hurtBy(r.foe) + hurtBy(near); got != 0 {
		t.Fatalf("it harmed %d before it came down", got)
	}
	gone.pos = r.by(10, 9)
	pass(r.Server, 3)
	want := r.skills[slingPot-1].Spot.FirstHarm
	if a, b := hurtBy(r.foe), hurtBy(near); a != want || b != want {
		t.Errorf("they took %d and %d, want %d each", a, b, want)
	}
	if got := hurtBy(gone); got != 0 {
		t.Errorf("one that stepped out took %d", got)
	}
}

// Three little pots land round the middle, one after another.
func TestSlingPotInAPot(t *testing.T) {
	t.Parallel()
	r := playWeapon(t, progress.Sling, 1)
	r.foe.pos = r.by(10, 0)
	r.use(slingPot, r.by(10, 0))
	pass(r.Server, 0.5)
	if got := hurtBy(r.foe); got != 0 {
		t.Errorf("the big pot did %d itself", got)
	}
	pass(r.Server, 3)
	if got := hurtBy(r.foe); got <= 0 {
		t.Error("no little pot hit the middle")
	}
}

func TestSlingWhoopsADaisyThrowsThemUp(t *testing.T) {
	t.Parallel()
	r := playWeapon(t, progress.Sling, 2)
	r.foe.pos = r.by(8, 0)
	r.use(slingPot, r.by(8, 0))
	pass(r.Server, 0.6)
	if hurtBy(r.foe) == 0 || !(r.lift(r.foe) > 0) {
		t.Errorf("it took %d and is %.1f blocks up", hurtBy(r.foe), r.lift(r.foe))
	}
}

// Smoke hides the keeper and a friend in it, and a friend outside not.
func TestSlingSmokePotHides(t *testing.T) {
	t.Parallel()
	r := playWeapon(t, progress.Sling)
	run := r.runOf(r.ann)
	r.stand(r.bob, -2, 0)
	r.use(slingSmoke, r.ann.pos)
	pass(r.Server, 0.3)
	if r.sees(run, r.ann) || r.sees(run, r.bob) {
		t.Fatal("somebody in the smoke is seen")
	}
	pass(r.Server, 4.2)
	if !r.sees(run, r.ann) {
		t.Error("still hidden long after the smoke is gone")
	}
}

func TestSlingSneakyCloudWalksAlong(t *testing.T) {
	t.Parallel()
	r := playWeapon(t, progress.Sling, 0, 1)
	run := r.runOf(r.ann)
	r.use(slingSmoke, r.ann.pos)
	for range 8 {
		r.stand(r.ann, -1, 0)
		pass(r.Server, 0.4)
	}
	if r.sees(run, r.ann) {
		t.Error("seen 8 blocks on: the cloud stayed behind")
	}
}

// Cloud Hop leaves the smoke behind for the friends, and nobody sees its keeper
// come down.
func TestSlingCloudHopLeavesItsSmoke(t *testing.T) {
	t.Parallel()
	r := playWeapon(t, progress.Sling, 0, 2)
	run := r.runOf(r.ann)
	r.stand(r.bob, -2, 0)
	from := r.ann.pos
	r.use(slingSmoke, r.by(5, 0))
	r.stand(r.ann, 5, 0)
	pass(r.Server, 0.4)
	if r.sees(run, r.bob) {
		t.Error("a friend in the smoke is seen")
	}
	if r.sees(run, r.ann) {
		t.Error("the keeper is seen as they land")
	}
	if len(r.spots) != 1 || r.spots[0].area().At != from {
		t.Errorf("the smoke is not where they stood: %d spots", len(r.spots))
	}
}

// The ball bounces three times, 3 blocks apart: each bounce harms what is
// under it.
func TestSlingBouncyBallBounces(t *testing.T) {
	t.Parallel()
	r := playWeapon(t, progress.Sling)
	r.foe.pos = r.by(3, 0)
	mid, far := r.other(0, 6, 0), r.other(1, 9, 0)
	r.use(slingBall, r.by(9, 0))
	want := r.skills[slingBall-1].Harm
	if hurtBy(r.foe) != want || hurtBy(far) != 0 {
		t.Errorf("at the first bounce they took %d and %d", hurtBy(r.foe), hurtBy(far))
	}
	pass(r.Server, 1)
	for name, o := range map[string]*thing{"near": r.foe, "middle": mid, "far": far} {
		if got := hurtBy(o); got != want {
			t.Errorf("the %s one took %d, want %d", name, got, want)
		}
	}
}

// Each bounce drops a little ball, and no two chase the same enemy.
func TestSlingPuppiesEachChaseTheirOwn(t *testing.T) {
	t.Parallel()
	r := playWeapon(t, progress.Sling, 0, 0, 2)
	r.foe.pos = r.by(3, 4)
	b, c := r.other(0, 6, 4), r.other(1, 9, 4)
	r.use(slingBall, r.by(9, 0))
	pass(r.Server, 3)
	own, _ := combat.Own[combat.SlingPuppies](&r.skills[slingBall-1])
	for _, o := range []*thing{r.foe, b, c} {
		if got := hurtBy(o); got != own.Harm {
			t.Errorf("one took %d, want %d from its own puppy", got, own.Harm)
		}
	}
	if len(r.shots) > 0 || len(r.parts.flights) > 0 {
		t.Error("puppies are left over")
	}
}

// Jam slows them a lot, and does not slow a friend.
func TestSlingStickyJamSlows(t *testing.T) {
	t.Parallel()
	r := playWeapon(t, progress.Sling)
	r.foe.pos = r.by(8, 0)
	r.use(slingJam, r.by(8, 0))
	pass(r.Server, 1)
	if got := hurtBy(r.foe); got != 14 {
		t.Errorf("it took %d, want 14 once", got)
	}
	if got := r.slowAt(r.foe); math.Abs(got-0.2) > 1e-9 {
		t.Errorf("it walks at %v of its pace, want 0.2", got)
	}
}

func TestSlingJamSandwichEndsTheJam(t *testing.T) {
	t.Parallel()
	r := playWeapon(t, progress.Sling, 0, 0, 0, 1)
	r.foe.pos = r.by(8, 0)
	r.use(slingJam, r.by(8, 0))
	pass(r.Server, 2.5)
	k := r.skills[slingJam-1].Spot
	if got := hurtBy(r.foe); got != k.FirstHarm+k.End.Harm {
		t.Errorf("it took %d, want %d and the bread's %d", got, k.FirstHarm, k.End.Harm)
	}
	if len(r.spots) != 0 {
		t.Error("the jam is still there under the bread")
	}
}

// The ants carry one enemy 6 blocks off, once, and only tickle a boss.
func TestSlingAntsCarryOne(t *testing.T) {
	t.Parallel()
	r := playWeapon(t, progress.Sling, 0, 0, 0, 2)
	r.foe.pos = r.by(6, 0)
	next := r.other(0, 7.5, 0)
	from, stays := r.foe.pos, next.pos
	r.use(slingJam, r.by(6, 0))
	pass(r.Server, 4)
	a, b := flat(r.foe.pos, from), flat(next.pos, stays)
	if math.Abs(max(a, b)-6) > 0.1 || min(a, b) > 0.1 {
		t.Errorf("they were moved %.2f and %.2f blocks, want one of them 6", a, b)
	}
	k := r.skills[slingJam-1]
	own, _ := combat.Own[combat.SlingAnts](&k)
	if got := hurtBy(r.foe) + hurtBy(next); got != 2*k.Spot.FirstHarm+own.Harm {
		t.Errorf("they took %d, want %d each and %d more for one", got, k.Spot.FirstHarm, own.Harm)
	}
	if len(keeps[slingAnts](r.Server).lines) != 0 {
		t.Error("the ants never went home")
	}

	r = playWeapon(t, progress.Sling, 0, 0, 0, 2)
	r.foe.pos = r.by(6, 0)
	r.foe.brain.rooted = true
	if !r.foe.steady() {
		t.Fatal("it is not steady")
	}
	from = r.foe.pos
	r.use(slingJam, r.by(6, 0))
	pass(r.Server, 4)
	if d := flat(r.foe.pos, from); d > 1e-6 {
		t.Errorf("a rooted one was carried %.2f blocks", d)
	}
}

// The marble goes over everything in its path once, and pushes it aside.
func TestSlingGiantMarbleRollsOverThem(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		picks []uint8
		z     float64
		harm  int
	}{"marble": {nil, 1, 44}, "from a friend": {[]uint8{0, 0, 0, 0, 1}, 3, 52}} {
		r := playWeapon(t, progress.Sling, c.picks...)
		r.foe.pos = r.by(4, c.z)
		far := r.other(0, 14, -c.z)
		out := r.other(1, 8, 6)
		r.use(slingMarble, r.by(14, 0))
		pass(r.Server, 3)
		if a, b := hurtBy(r.foe), hurtBy(far); a != c.harm || b != c.harm {
			t.Errorf("%s: they took %d and %d, want %d once each", name, a, b, c.harm)
		}
		if hurtBy(out) != 0 {
			t.Errorf("%s: it hit one beside its path", name)
		}
		if got := r.foe.pos[2] - r.ann.pos[2]; got < c.z+1 {
			t.Errorf("%s: it stands %.1f to the side, from %.1f: not pushed aside", name, got, c.z)
		}
	}
}

// slingFight is one keeper with a weapon against the end boss (fightBoss's
// fight), who also throws what harms only where it lands: simStrike leaves
// those out. It is the mean of a few places to stand.
func slingFight(t *testing.T, f progress.Type, l loadout) fightResult {
	t.Helper()
	all := fightResult{won: true}
	for _, turn := range bossPlaces {
		got := slingFightFrom(t, turn, f, l)
		all.won = all.won && got.won
		all.seconds += got.seconds / float64(len(bossPlaces))
		all.left = max(all.left, got.left)
	}
	return all
}

func slingFightFrom(t *testing.T, turn float64, f progress.Type, l loadout) fightResult {
	t.Helper()
	s, who := partyOfN(t, 1, Config{OpenEnd: true, SkipTo: 99})
	p := s.at(who[0])
	p.char.Hand, p.char.Level, p.char.Weapons[f].Level = f, l.keeper, l.weapon
	p.char.Weapons[f].Unlocked = true
	s.levelHealth(p)
	if d := l.damage; d > 0 {
		p.kit.Pieces = append(p.kit.Pieces, gear.Piece{ID: 9000, Slot: loot.MainHand, Rarity: loot.Uncommon, Line: gear.LineOf(f), Numbers: loot.Numbers{Attack: d}})
		p.kit.Worn[loot.MainHand] = 9000
	}
	p.char.Loadout[f] = slingBars[f]
	k := &simKeeper{who: who[0], p: p, f: f, angle: -math.Pi/2 + turn, from: -1}
	r := goDungeon(t, s, who[0], garden)
	pass(s, dungeonBanner+sparCue+0.1)
	bf := r.delve.boss
	s.Handle(k.who, proto.Stance{Fighting: true})
	start := s.now
	const limit = 30 * 60
	for s.now-start < limit {
		if bf.t.health <= 0 || r.delve.boss == nil {
			return fightResult{won: true, seconds: s.now - start}
		}
		simLand(s, k, bf.t)
		simAct(s, k, r, bf, false)
		s.Events(k.who)
		s.Tick(simStep)
	}
	return fightResult{seconds: s.now - start, left: float64(bf.t.health) / float64(bf.t.most)}
}

// slingBars are the levels of the four skills that harm the most, of those that
// are open: what a child who wants to beat a boss puts on the bar.
var slingBars = map[progress.Type][progress.BarSlots]uint8{progress.Bow: {1, 4, 6, 8}, progress.Sling: {1, 4, 6, 8}}

// slingDrill gives the harm a keeper at a level does in two minutes to three
// creatures that stand together and do nothing, one behind another and one
// beside.
func slingDrill(t *testing.T, f progress.Type, level int) int {
	t.Helper()
	ring := newTwistRing(t)
	p, r := ring.ks[0], ring.spar
	p.char.Hand, p.char.Weapons[f].Level, p.char.Weapons[f].Unlocked = f, level, true
	const lots = 1 << 20
	for i, o := range r.foes {
		o.health, o.most = lots, lots
		o.brain.rooted, o.brain.ready = true, math.Inf(1)
		o.pos = [3]float64{proto.SparX + 5 + 1.5*float64(i%2), groundsFloor, proto.SparZ + 1.5*float64(i/2)} // one behind it, and one beside
		if i > 2 {
			o.pos[0], o.pos[2] = proto.SparX-9, proto.SparZ+3*float64(i-3)
		}
	}
	k := &simKeeper{who: p.number, p: p, f: f, from: -1}
	at := [3]float64{proto.SparX - 4, groundsFloor, proto.SparZ}
	target := nearestThing(r.foes, [3]float64{proto.SparX + 5, groundsFloor, proto.SparZ})
	for end := ring.now + 120; ring.now < end; {
		ring.Handle(p.number, proto.Moved{Pos: at})
		simLand(ring.Server, k, target)
		if ring.now >= k.busy {
			simStrike(ring.Server, k, target)
		}
		ring.Tick(simStep)
		p.health = p.most()
		p.out = nil
	}
	harm := 0
	for _, o := range r.foes {
		harm += lots - o.health
	}
	return harm
}

// simLand throws a skill that harms where it lands, when one is ready and the
// boss is not about to hit.
func simLand(s *Server, k *simKeeper, target *thing) {
	p, w := k.p, combat.Of(k.f)
	if p.down || s.now < k.busy || target.brain.attack != nil {
		return
	}
	for n := 1; n <= len(w.Skills); n++ {
		sk := w.Pick(n)
		if sk.Harm > 0 || sk.Spot == nil || sk.Spot.FirstHarm <= 0 || !s.onBar(p, n) || s.now < k.ready[n] || flat(target.pos, p.pos) > sk.Spot.Range {
			continue
		}
		s.Handle(k.who, proto.Strike{Skill: n, Yaw: math.Atan2(target.pos[2]-p.pos[2], target.pos[0]-p.pos[0]), Point: target.pos})
		k.ready[n] = s.now + sk.Wait
		k.busy = s.now + sk.Act.Length()/kidPace
		return
	}
}

// slingBand is how far the Sling may be from the Bow, its family's first
// weapon (#469).
const slingBand = 0.15

// The Sling is as good as the Bow at harm from far off, at the same level: at
// every level a skill opens, and against the end boss at the levels that can
// beat it alone.
func TestSlingIsAsStrongAsTheBow(t *testing.T) {
	t.Parallel()
	for _, level := range []int{1, 2, 4, 6, 8, 10} {
		t.Run(fmt.Sprint("drill-", level), func(t *testing.T) {
			t.Parallel()
			bow, sling := slingDrill(t, progress.Bow, level), slingDrill(t, progress.Sling, level)
			t.Logf("level %d: Bow %d, Sling %d: %+.0f%%", level, bow, sling, 100*(float64(sling)/float64(bow)-1))
			if math.Abs(float64(sling)/float64(bow)-1) > slingBand {
				t.Errorf("level %d: the Bow does %d and the Sling %d: more than %.0f%% apart", level, bow, sling, 100*slingBand)
			}
		})
	}
	for _, l := range []loadout{{8, 8, 0}, expected, {10, 10, 12}} {
		t.Run(fmt.Sprint("boss-", l.weapon), func(t *testing.T) {
			t.Parallel()
			bow, sling := slingFight(t, progress.Bow, l), slingFight(t, progress.Sling, l)
			t.Logf("level %d: Bow %v, Sling %v: %+.0f%%", l.weapon, bow, sling, 100*(sling.seconds/bow.seconds-1))
			if !bow.won || !sling.won || math.Abs(sling.seconds/bow.seconds-1) > slingBand {
				t.Errorf("level %d: Bow %v and Sling %v: more than %.0f%% apart", l.weapon, bow, sling, 100*slingBand)
			}
		})
	}
}

// slingRing is the ring of the Twists' balance, whose keeper may hold a Sling.
func slingRing(t *testing.T) *twistRing {
	r := newTwistRing(t)
	r.ks[0].char.Weapons[progress.Sling].Unlocked = true
	return r
}

// The two Twists of each pair are worth as much as each other
// (TestTwistPairsAreBalanced's fights).
func TestSlingTwistPairsAreBalanced(t *testing.T) {
	t.Parallel()
	const seeds = 6
	bare := make([][]float64, len(twistFights))
	ring := slingRing(t)
	for i, how := range twistFights {
		for seed := range seeds {
			_, health := ring.score(progress.Sling, progress.Twists{}, 0, how, seed)
			bare[i] = append(bare[i], health)
		}
	}
	w := combat.Of(progress.Sling)
	for at := range progress.Perks {
		if w.Twists[at][0].Skill == slingSmoke {
			continue // it does no harm: TestSlingSmokeTwistsAreBalanced
		}
		t.Run(w.Twists[at][0].ID, func(t *testing.T) {
			t.Parallel()
			ring := slingRing(t)
			place := w.Twists[at][0].Skill
			one, a := ring.worth(progress.Sling, picked(at, 1), place, bare)
			two, b := ring.worth(progress.Sling, picked(at, 2), place, bare)
			if os.Getenv("EMBERKEEP_TWIST_TABLE") != "" {
				base, c := ring.worth(progress.Sling, progress.Twists{}, place, bare)
				t.Logf("%s %.0f %.0f", w.Pick(place).ID, c, base)
				t.Logf("%s %.0f %.0f", w.Twists[at][0].ID, a, one)
				t.Logf("%s %.0f %.0f", w.Twists[at][1].ID, b, two)
			}
			if a <= 0 || b <= 0 || max(a, b) > min(a, b)*(1+twistBand) {
				t.Errorf("%s is worth %.0f and %s %.0f: more than %.0f%% apart", w.Twists[at][0].ID, a, w.Twists[at][1].ID, b, 100*twistBand)
			}
		})
	}
}

// Smoke saves no health in those fights: what does not see one keeper goes for
// another. Its job is that nobody is seen, so its Twists are weighed by how
// long two keepers are not, standing and on the walk: the one with the pot and
// a friend, close by or 2.5 blocks off.
func TestSlingSmokeTwistsAreBalanced(t *testing.T) {
	t.Parallel()
	unseen := func(choice uint8, off, walk float64) (secs float64) {
		r := playWeapon(t, progress.Sling, 0, choice)
		run := r.runOf(r.ann)
		r.stand(r.bob, 0, off)
		r.foe.pos = r.by(-12, 0)
		r.use(slingSmoke, r.by(5, 0))
		for range 160 {
			r.ann.pos[0] += walk * simStep
			r.bob.pos[0] += walk * simStep
			pass(r.Server, simStep)
			for _, p := range []*player{r.ann, r.bob} {
				if !r.sees(run, p) {
					secs += simStep
				}
			}
		}
		return secs
	}
	var worth [2]float64
	for i := range worth {
		still, walking := 0.0, 0.0
		for _, off := range []float64{1.5, 2.5} {
			still += unseen(uint8(i+1), off, 0)
			walking += unseen(uint8(i+1), off, 2)
		}
		t.Logf("%s: %.1f s unseen standing, %.1f walking", combat.Of(progress.Sling).Twists[1][i].ID, still, walking)
		worth[i] = still + walking
	}
	if a, b := worth[0], worth[1]; min(a, b) <= 0 || max(a, b) > min(a, b)*(1+twistBand) {
		t.Errorf("Sneaky Cloud hides them for %.1f s and Cloud Hop for %.1f: more than %.0f%% apart", a, b, 100*twistBand)
	}
}
