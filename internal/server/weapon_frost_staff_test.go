package server

import (
	"math"
	"slices"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/creature"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The Frost Staff in a real fight (docs/storyboards/frost-staff.md): its
// skills, its Twists, its mastery and the parts only it has.

// The places of its skills.
const (
	frostPath = iota + 1
	coldSnap
	shush
	snowGlobe
	overdueAt
)

func TestFrostStaffIceShard(t *testing.T) {
	t.Parallel()
	r := playWeapon(t, progress.FrostStaff)
	r.Handle(r.ann.number, proto.Strike{Point: r.foe.pos})
	pass(r.Server, 0.6)
	if got := hurtBy(r.foe); got != 11 {
		t.Errorf("it took %d, want 11", got)
	}
}

// Frost Path: 28 harm once, each enemy slips once and sits for a second,
// and friends run faster on it.
func TestFrostStaffFrostPath(t *testing.T) {
	t.Parallel()
	r := playWeapon(t, progress.FrostStaff)
	r.foe.pos = r.by(6, 0)
	late := r.other(0, 8, 9)
	r.stand(r.bob, 4, 0)
	r.use(frostPath, [3]float64{})
	if got := hurtBy(r.foe); got != 28 || r.stopped(r.foe) != 0 {
		t.Errorf("it took %d (want 28), and walks at %v of its speed", got, r.stopped(r.foe))
	}
	pass(r.Server, 0.3)
	if h := r.bob.hasteOf(r.now); h != 1.4 {
		t.Errorf("a friend on the ice runs at %v, want 1.4", h)
	}
	pass(r.Server, 0.9)
	if r.stopped(r.foe) != 1 {
		t.Error("it still sits after a second")
	}
	late.pos = r.by(8, 0) // it walks onto the ice
	pass(r.Server, 0.3)
	if r.stopped(late) != 0 || hurtBy(late) != 0 {
		t.Errorf("who comes later walks at %v and took %d; want it to slip, for no harm", r.stopped(late), hurtBy(late))
	}
	pass(r.Server, 1.2)
	if r.stopped(r.foe) != 1 || r.stopped(late) != 1 || hurtBy(r.foe) != 28 {
		t.Errorf("they slip twice, or it harms on: %d", hurtBy(r.foe))
	}
	pass(r.Server, 3)
	if r.bob.hasteOf(r.now) != 1 {
		t.Error("the friend is fast with the ice gone")
	}
}

// Cold Snap: who is near stands still and loses the attack it winds up; who
// is farther off does not.
func TestFrostStaffColdSnap(t *testing.T) {
	t.Parallel()
	r := playWeapon(t, progress.FrostStaff)
	r.foe.pos = r.by(0, 3)
	far := r.other(0, 0, 5)
	r.windUp(r.foe, creature.MudLob, r.bob)
	r.use(coldSnap, [3]float64{})
	if hurtBy(r.foe) != 8 || r.foe.brain.attack != nil || r.stopped(r.foe) != 0 {
		t.Errorf("near: took %d, attacks %v, walks at %v", hurtBy(r.foe), r.foe.brain.attack != nil, r.stopped(r.foe))
	}
	if hurtBy(far) != 0 || r.stopped(far) != 1 {
		t.Error("it reached 5 blocks")
	}
	pass(r.Server, 2.1)
	if r.stopped(r.foe) != 1 {
		t.Error("it is frozen for more than 2 s")
	}
}

// A boss is only slowed, by the snap and by the ice.
func TestFrostStaffNeverStopsABoss(t *testing.T) {
	t.Parallel()
	for _, n := range []int{frostPath, coldSnap} {
		r := playWeapon(t, progress.FrostStaff)
		r.foe.brain.rooted = true
		r.windUp(r.foe, creature.MudLob, r.bob)
		r.use(n, [3]float64{})
		if r.stopped(r.foe) != combat.PinBoss || r.foe.brain.attack == nil {
			t.Errorf("skill %d: a steady one walks at %v and attacks %v", n, r.stopped(r.foe), r.foe.brain.attack != nil)
		}
	}
}

// Shush!: a thrown shot in the cone stops, and enemies in it are slow.
func TestFrostStaffShush(t *testing.T) {
	t.Parallel()
	r := playWeapon(t, progress.FrostStaff)
	r.foe.pos = r.by(5, 0)
	side := r.other(0, 0, 4)
	r.use(shush, [3]float64{})
	if hurtBy(r.foe) != 18 || r.slowAt(r.foe) != 0.5 {
		t.Errorf("it took %d (want 18) and walks at %v (want 0.5)", hurtBy(r.foe), r.slowAt(r.foe))
	}
	if hurtBy(side) != 0 {
		t.Error("it reached to the side")
	}
	pass(r.Server, 1.7)
	if r.slowAt(r.foe) != 1 {
		t.Error("it is slow for more than 1.5 s")
	}
}

func TestFrostStaffShushStopsAThrownShot(t *testing.T) {
	t.Parallel()
	for _, quiet := range []bool{false, true} {
		r := playWeapon(t, progress.FrostStaff)
		r.foe.pos = r.by(9, 0)
		r.lob(r.foe, r.ann)
		if quiet {
			r.Handle(r.ann.number, proto.Strike{Skill: shush})
			if len(r.ann.blows) == 0 {
				r.ann.char.Loadout[r.ann.char.Hand] = [progress.BarSlots]uint8{4}
				r.Handle(r.ann.number, proto.Strike{Skill: shush})
			}
		}
		before := r.ann.health
		pass(r.Server, 2.2)
		if hit := r.ann.health < before; hit == quiet {
			t.Errorf("shushed %v: the seed hit %v", quiet, hit)
		}
	}
}

func TestFrostStaffSnowGlobe(t *testing.T) {
	t.Parallel()
	r := playWeapon(t, progress.FrostStaff)
	r.foe.pos = r.by(12, 0)
	r.use(snowGlobe, r.by(12, 0))
	if r.slowAt(r.foe) != 0.5 {
		t.Errorf("it walks at %v, want 0.5", r.slowAt(r.foe))
	}
	pass(r.Server, 6)
	if got := hurtBy(r.foe); got != 30 {
		t.Errorf("it took %d in 5 s, want 30", got)
	}
}

// Overdue goes with its enemy, and shatters round it after 3 s.
func TestFrostStaffOverdue(t *testing.T) {
	t.Parallel()
	r := playWeapon(t, progress.FrostStaff)
	r.foe.pos = r.by(8, 0)
	near := r.other(0, 10, 0)
	r.use(overdueAt, r.by(8.5, 0))
	pass(r.Server, 1)
	r.foe.pos, near.pos = r.by(8, 9), r.by(8, 12) // it walks off, to a friend
	left := r.other(1, 8, 0)
	pass(r.Server, 1.9)
	if hurtBy(r.foe) != 0 {
		t.Error("it went off early")
	}
	pass(r.Server, 0.2)
	if hurtBy(r.foe) != 55 || hurtBy(near) != 55 || hurtBy(left) != 0 {
		t.Errorf("it took %d, its friend %d (want 55 each), and who is where it was %d", hurtBy(r.foe), hurtBy(near), hurtBy(left))
	}
}

// A stamped enemy that is beaten shatters at once; and a stamp on nobody
// stamps the ground.
func TestFrostStaffOverdueIsNeverLost(t *testing.T) {
	t.Parallel()
	r := playWeapon(t, progress.FrostStaff)
	r.foe.pos = r.by(8, 0)
	near := r.other(0, 10, 0)
	r.use(overdueAt, r.by(8, 0))
	r.foe.health = 0
	r.defeat(r.foe, r.now)
	pass(r.Server, 0.1)
	if hurtBy(near) != 55 {
		t.Errorf("beaten early: its friend took %d, want 55 at once", hurtBy(near))
	}
	r = playWeapon(t, progress.FrostStaff)
	r.foe.pos = r.by(0, 9)
	r.use(overdueAt, r.by(10, 0))
	r.foe.pos = r.by(10, 1)
	pass(r.Server, 3.1)
	if hurtBy(r.foe) != 55 {
		t.Errorf("a stamp on the ground did %d, want 55", hurtBy(r.foe))
	}
}

// Ski Jump throws who runs to the end, once; not who stands there.
func TestFrostStaffSkiJump(t *testing.T) {
	t.Parallel()
	r := playWeapon(t, progress.FrostStaff, 1)
	r.foe.pos = r.by(4, 0)
	from := r.ann.pos
	r.stand(r.bob, 6.5, 0)
	r.Events(r.bob.number)
	r.use(frostPath, [3]float64{})
	if hurtBy(r.foe) != r.skills[0].Spot.FirstHarm {
		t.Errorf("it took %d", hurtBy(r.foe))
	}
	for x := 0.5; x < 8; x += 0.5 {
		at := [3]float64{from[0] + x, from[1], from[2]}
		r.Handle(r.ann.number, proto.Moved{Pos: at, Yaw: r.ann.yaw})
		pass(r.Server, 0.06)
	}
	thrown := map[int]int{}
	for _, e := range events[proto.Spot](r.Server, r.bob.number) {
		if e.Follow > 0 {
			thrown[e.Follow]++
		}
	}
	if thrown[r.ann.number] != 1 || thrown[r.bob.number] != 0 {
		t.Errorf("who ran was thrown %d times (want 1), who stood %d (want 0)", thrown[r.ann.number], thrown[r.bob.number])
	}
}

func TestFrostStaffThinIce(t *testing.T) {
	t.Parallel()
	r := playWeapon(t, progress.FrostStaff, 2)
	r.foe.pos = r.by(9, 0)
	r.use(frostPath, [3]float64{})
	pass(r.Server, 1.8)
	if r.stopped(r.foe) != 0 {
		t.Error("it is not stuck for 2 s")
	}
	pass(r.Server, 0.4)
	if r.stopped(r.foe) != 1 {
		t.Error("it is stuck for longer")
	}
}

// Snowman: enemies do not see its user until they move, or it is over.
func TestFrostStaffSnowman(t *testing.T) {
	t.Parallel()
	hidden := func(r *partRun) bool { return !r.sees(r.spar, r.ann) }
	r := playWeapon(t, progress.FrostStaff, 0, 1)
	r.use(coldSnap, [3]float64{})
	pass(r.Server, 1)
	if hurtBy(r.foe) != 8 || !hidden(r) || !r.sees(r.spar, r.bob) {
		t.Errorf("it took %d, hidden %v", hurtBy(r.foe), hidden(r))
	}
	r.stand(r.ann, 1, 0)
	pass(r.Server, 0.1)
	if hidden(r) {
		t.Error("a snowman that walks is still not seen")
	}
	r = playWeapon(t, progress.FrostStaff, 0, 1)
	r.use(coldSnap, [3]float64{})
	pass(r.Server, combatOwn[combat.Snowman](r, coldSnap).Hide+0.1)
	if hidden(r) || len(keeps[frostKept](r.Server).snowmen) != 0 {
		t.Error("it lasts too long")
	}
}

func combatOwn[T combat.Part](r *partRun, n int) T {
	v, ok := combat.Own[T](&r.skills[n-1])
	if !ok {
		r.t.Fatal("the skill has no such part")
	}
	return v
}

// Catching Cold: who bumps a frozen one freezes, three times and no more.
func TestFrostStaffCatchingCold(t *testing.T) {
	t.Parallel()
	r := playWeapon(t, progress.FrostStaff, 0, 2)
	r.foe.pos = r.by(3, 0)
	var line []*thing
	for i := range len(r.spar.foes) - 1 {
		line = append(line, r.other(i, 3+1.2*float64(i+1), 0))
	}
	apart := line[len(line)-1]
	apart.pos = r.by(3, 12)
	line = line[:len(line)-1]
	line[0].pos = r.by(4.2, 0)
	r.use(coldSnap, [3]float64{})
	if hurtBy(line[len(line)-1]) != 0 {
		t.Skip("the line is too short")
	}
	pass(r.Server, 0.1)
	froze := 0
	for _, o := range line {
		if r.stopped(o) == 0 && hurtBy(o) == 0 {
			froze++
		}
	}
	if froze == 0 || froze > 3 || r.stopped(apart) != 1 {
		t.Errorf("%d caught it (want 1 to 3), and one far off walks at %v", froze, r.stopped(apart))
	}
	pass(r.Server, 5)
	if len(keeps[frostKept](r.Server).colds) != 0 {
		t.Error("the cold is never over")
	}
}

// Bookshelf: a shelf stands there that no seed gets through, and the
// Shush! under it hits a little softer.
func TestFrostStaffBookshelf(t *testing.T) {
	t.Parallel()
	r := playWeapon(t, progress.FrostStaff, 0, 0, 1)
	r.foe.pos = r.by(6.5, 0)
	r.use(shush, [3]float64{})
	if len(r.parts.solids) != 1 || r.parts.solids[0].shots != combat.StopFoes || hurtBy(r.foe) != 16 {
		t.Fatalf("%d shelves, and it took %d", len(r.parts.solids), hurtBy(r.foe))
	}
	r.foe.pos = r.by(10, 0)
	pass(r.Server, 1.6) // the shush is over
	r.lob(r.foe, r.ann)
	before := r.ann.health
	pass(r.Server, 1.3)
	if r.ann.health != before {
		t.Error("a seed came through the shelf")
	}
	pass(r.Server, 1)
	if len(r.parts.solids) != 0 {
		t.Error("the shelf still stands")
	}
}

// Indoor Voices: none starts an attack for 3 s, and none is slowed.
func TestFrostStaffIndoorVoices(t *testing.T) {
	t.Parallel()
	for _, voices := range []uint8{0, 2} {
		r := playWeapon(t, progress.FrostStaff, 0, 0, voices)
		r.stand(r.bob, -20, 0)
		r.foe.pos = r.by(1.2, 0)
		r.foe.brain.ready = 0
		r.use(shush, [3]float64{})
		slow := r.slowAt(r.foe)
		attacked := false
		for range 26 {
			pass(r.Server, 0.1)
			attacked = attacked || r.foe.brain.attack != nil
		}
		if voices == 0 && (!attacked || slow != 0.5) || voices != 0 && (attacked || slow != 1) {
			t.Errorf("pick %d: it attacked %v, and walked at %v", voices, attacked, slow)
		}
		pass(r.Server, 4)
		if voices != 0 && hurtAnyone(r) == false {
			t.Error("it never attacks again")
		}
	}
}

func hurtAnyone(r *partRun) bool { return r.ann.health < r.ann.most() || r.foe.brain.attack != nil }

// Shake It: a second press tosses who is in the globe, wherever it is.
func TestFrostStaffShakeIt(t *testing.T) {
	t.Parallel()
	r := playWeapon(t, progress.FrostStaff, 0, 0, 0, 1)
	r.foe.pos = r.by(10, 0)
	out := r.other(0, 3, 0)
	r.use(snowGlobe, r.by(10, 0))
	pass(r.Server, 0.6)
	r.windUp(r.foe, creature.MudLob, r.bob)
	r.press(snowGlobe)
	pass(r.Server, r.skills[snowGlobe-1].Act.HitTime()+0.05)
	if r.foe.parts.airUntil <= r.now || r.foe.brain.attack != nil {
		t.Error("it was not tossed, or kept its wind-up")
	}
	if out.parts.airUntil > r.now {
		t.Error("one outside was tossed")
	}
	if len(r.spots) != 1 {
		t.Errorf("there are %d globes, want the one", len(r.spots))
	}
	pass(r.Server, 6)
	if got := hurtBy(r.foe); got != 10*r.skills[snowGlobe-1].Harm {
		t.Errorf("it took %d in all", got)
	}
}

// Roll Away: it goes 10 blocks, and takes who is inside along.
func TestFrostStaffRollAway(t *testing.T) {
	t.Parallel()
	r := playWeapon(t, progress.FrostStaff, 0, 0, 0, 2)
	for _, o := range r.spar.foes {
		o.brain.ready = 1e9 // it only rides
	}
	r.foe.pos = r.by(3, 0)
	big := r.other(0, 3, 1.5)
	big.brain.rooted = true
	was, stood := r.foe.pos, big.pos
	r.use(snowGlobe, r.by(3, 0))
	pass(r.Server, 5.2)
	if went := r.foe.pos[0] - was[0]; math.Abs(went-10) > 1.5 {
		t.Errorf("it was carried %.1f blocks, want about 10", went)
	}
	if d := flat(big.pos, stood); d > 0.5 {
		t.Errorf("it carried a steady one %.2f blocks", d)
	}
}

// Final Notice: everyone near gets a stamp, and each takes the burst once.
func TestFrostStaffFinalNotice(t *testing.T) {
	t.Parallel()
	r := playWeapon(t, progress.FrostStaff, 0, 0, 0, 0, 1)
	r.foe.pos = r.by(9, 0)
	a, b := r.other(0, 11, 0), r.other(1, 9, 4)
	r.use(overdueAt, r.by(9, 0))
	if u := keeps[frostKept](r.Server).stamps; len(u) != 1 || len(u[0].on) != 3 {
		t.Fatalf("%d uses, want one with 3 stamps", len(u))
	}
	pass(r.Server, 3.1)
	for i, o := range []*thing{r.foe, a, b} {
		if got := hurtBy(o); got != r.skills[overdueAt-1].Harm {
			t.Errorf("creature %d took %d, want one burst", i, got)
		}
	}
}

// A keeper who leaves takes all of it along.
func TestFrostStaffForgetsWhoLeft(t *testing.T) {
	t.Parallel()
	r := playWeapon(t, progress.FrostStaff, 1, 1, 2, 2, 1)
	r.use(overdueAt, r.foe.pos)
	r.dropFrost(r.ann)
	k := keeps[frostKept](r.Server)
	pass(r.Server, 4)
	if len(k.stamps)+len(k.snowmen)+len(k.colds) != 0 || hurtBy(r.foe) != 0 {
		t.Errorf("something is left: %+v", k)
	}
}

// The Long Slide: a Shield Charge on a friend's ice goes 16 blocks and hits
// all the way; one beside it goes 8.
func TestFrostStaffLongSlide(t *testing.T) {
	t.Parallel()
	for _, on := range []bool{true, false} {
		r := playMix(t)
		r.cat.char.Hand = progress.FrostStaff
		r.cat.char.Weapons[progress.FrostStaff].Level = progress.MaxLevel
		z := 0.0
		if !on {
			z = 6
		}
		r.put(r.cat, -7, z)
		r.put(r.ann, -9, 0)
		r.foe.pos = r.at(5, 0) // 14 from Ann
		near := r.spar.foes[1]
		near.pos = r.at(-3, -9)
		r.lay(r.cat, "frost_path", [3]float64{})
		for range 2 { // the ice stays for the next one
			r.strikeWith(r.ann, "shield_charge", [3]float64{})
			pass(r.Server, 0.5)
		}
		ids, _ := r.told(r.dan)
		if hit := hurtBy(r.foe) > 0; hit != on || slices.Contains(ids, "the_long_slide") != on {
			t.Errorf("on the ice %v: it hit at 14 blocks %v, and mixed %v", on, hit, ids)
		}
	}
}
