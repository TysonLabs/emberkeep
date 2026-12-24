package server

import (
	"testing"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/creature"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The Twin Daggers in a real fight (docs/storyboards/twin-daggers.md): their
// skills, their Twists, their mastery and the parts only they have. slipAway
// is with the parts.
const (
	behindYou    = 1
	littleBoo    = 3
	buttonToss   = 4
	burglarDance = 5
)

func daggers(t *testing.T, twists ...uint8) *partRun {
	t.Helper()
	return playWeapon(t, progress.TwinDaggers, twists...)
}

// follows gives the Patches of the daggers' skill n that Bob was told, by
// whom they go with.
func (r *partRun) follows(n int) map[int]int {
	out := map[int]int{}
	for _, e := range events[proto.Spot](r.Server, r.bob.number) {
		if e.Skill == n {
			out[e.Follow]++
		}
	}
	return out
}

// Quick Cuts are two cuts, one a moment after the other.
func TestTwinDaggersQuickCuts(t *testing.T) {
	t.Parallel()
	r := daggers(t)
	w := r.held(r.ann)
	r.Handle(r.ann.number, proto.Strike{})
	pass(r.Server, w.Basic.Act.HitTime()+0.01)
	if got := hurtBy(r.foe); got != w.Basic.Harm {
		t.Errorf("the first cut did %d, want %d", got, w.Basic.Harm)
	}
	pass(r.Server, 0.2)
	if got := hurtBy(r.foe); got != 2*w.Basic.Harm {
		t.Errorf("both cuts did %d, want %d", got, 2*w.Basic.Harm)
	}
	pass(r.Server, 1)
	if got := hurtBy(r.foe); got != 2*w.Basic.Harm {
		t.Errorf("there is a third cut: %d", got)
	}
}

// Behind You hits who stands on its way once, and its copies show at once,
// before it hits.
func TestTwinDaggersBehindYou(t *testing.T) {
	t.Parallel()
	r := daggers(t)
	side := r.other(0, 3, 3)
	r.Events(r.bob.number)
	r.Handle(r.ann.number, proto.Strike{Skill: behindYou})
	pass(r.Server, 0.06)
	strips := 0
	for _, e := range events[proto.Spot](r.Server, r.bob.number) {
		if e.Length > 0 && e.Skill == behindYou {
			strips++
		}
	}
	if strips != 1 || hurtBy(r.foe) != 0 {
		t.Errorf("%d runs shown at its start (want 1), harm %d", strips, hurtBy(r.foe))
	}
	pass(r.Server, 1)
	if got := hurtBy(r.foe); got != r.skills[0].Harm || hurtBy(side) != 0 {
		t.Errorf("it took %d (want %d), who stands aside %d", got, r.skills[0].Harm, hurtBy(side))
	}
}

// Calling Card: a friend's hit makes the card pop, the keeper's own does not.
func TestTwinDaggersCallingCard(t *testing.T) {
	t.Parallel()
	r := daggers(t, 1)
	r.use(behindYou, [3]float64{})
	base := hurtBy(r.foe)
	r.hurtBy(r.ann, r.foe, 1, r.now, proto.CauseBlow)
	pass(r.Server, 0.1)
	if hurtBy(r.foe) != base+1 {
		t.Errorf("their own hit made it pop: %d", hurtBy(r.foe))
	}
	r.hurtBy(r.bob, r.foe, 1, r.now, proto.CauseBlow)
	pass(r.Server, 0.1)
	if got, want := hurtBy(r.foe), base+2+r.skills[0].Mark.Harm; got != want {
		t.Errorf("with a friend's hit it took %d, want %d", got, want)
	}
}

// One More Thing: the second press runs back to the start and hits again.
func TestTwinDaggersOneMoreThing(t *testing.T) {
	t.Parallel()
	r := daggers(t, 2)
	r.use(behindYou, [3]float64{})
	first := hurtBy(r.foe)
	r.stand(r.ann, 6, 0)
	pass(r.Server, 0.5)
	r.press(behindYou)
	if got, want := hurtBy(r.foe), first+r.skills[0].Again.Skill.Harm; got != want {
		t.Errorf("after the run back it took %d, want %d", got, want)
	}
}

// Slip Away: a blow on the coat's ground lands on the coat; it takes so many
// and no more, and only while it stands.
func TestTwinDaggersSlipAway(t *testing.T) {
	t.Parallel()
	r := daggers(t)
	r.foe.pos = r.by(1.2, 0)
	r.Handle(r.ann.number, proto.Strike{Skill: slipAway})
	pass(r.Server, 0.05)
	full := r.ann.health
	r.landAttackOn(r.foe, r.ann)
	if r.ann.health != full {
		t.Error("a blow on the coat hit its keeper as they slipped out")
	}
	pass(r.Server, 1)
	if k := keeps[daggersKept](r.Server); len(k.coats) != 1 {
		t.Fatalf("%d coats stand, want 1", len(k.coats))
	}
	r.landAttackOn(r.foe, r.bob)
	pass(r.Server, 4)
	if k := keeps[daggersKept](r.Server); len(k.coats) != 0 {
		t.Error("the coat stands on after its time")
	}
	before := r.ann.health
	r.foe.pos = r.by(1.2, 0)
	r.landAttackOn(r.foe, r.ann)
	if r.ann.health == before {
		t.Error("they are still safe with the coat gone")
	}
}

// A coat takes no blow that lands away from it: whoever left it and is hit
// elsewhere is hit.
func TestTwinDaggersTheCoatOnlyTakesWhatLandsOnIt(t *testing.T) {
	t.Parallel()
	r := daggers(t)
	r.use(slipAway, [3]float64{})
	r.stand(r.ann, 9, 0)
	r.foe.pos = r.by(1.2, 0)
	before := r.ann.health
	r.landAttackOn(r.foe, r.ann)
	if r.ann.health == before {
		t.Error("a coat 9 blocks away took the blow")
	}
}

// Moth Coat: the first blow on it bursts it, and who is near forgets whom
// they were after.
func TestTwinDaggersMothCoat(t *testing.T) {
	t.Parallel()
	r := daggers(t, 0, 1)
	r.foe.pos = r.by(1.5, 0)
	near, far := r.other(0, -1.5, 0), r.other(1, 9, 0)
	r.use(slipAway, [3]float64{})
	r.windUp(r.foe, creature.SeedlingHop, r.ann) // at the coat: they have not told a new place yet
	r.stand(r.ann, 0, -6)
	pass(r.Server, creature.SeedlingHop.WindUp+0.1)
	if near.parts.wanderUntil <= r.now || r.foe.parts.wanderUntil <= r.now || far.parts.wanderUntil > r.now {
		t.Errorf("the moths muddle: near %v, who hit it %v, far %v; want true, true, false",
			near.parts.wanderUntil > r.now, r.foe.parts.wanderUntil > r.now, far.parts.wanderUntil > r.now)
	}
	if len(keeps[daggersKept](r.Server).coats) != 0 {
		t.Error("the coat stands on after it burst")
	}
}

// Forgot My Hat: back in the coat, which takes the next blow and no more.
func TestTwinDaggersForgotMyHat(t *testing.T) {
	t.Parallel()
	r := daggers(t, 0, 2)
	r.use(slipAway, [3]float64{})
	r.stand(r.ann, -4, 0)
	pass(r.Server, 0.6)
	r.press(slipAway)
	r.stand(r.ann, 4, 0)
	k := keeps[daggersKept](r.Server)
	pass(r.Server, 0.05)
	if len(k.coats) != 0 || k.worn[r.ann] == nil {
		t.Fatalf("%d coats stand and worn is %v", len(k.coats), k.worn[r.ann] != nil)
	}
	r.foe.pos = r.by(1.2, 0)
	on, _ := combat.Own[combat.CoatOn](r.skills[slipAway-1].Again.Skill)
	before := r.ann.health
	for range on.Blows {
		r.landAttackOn(r.foe, r.ann)
	}
	if r.ann.health != before {
		t.Error("the coat did not take the blow")
	}
	r.landAttackOn(r.foe, r.ann)
	if r.ann.health == before {
		t.Error("the coat takes every blow")
	}
}

// Little Boo copies every cut a moment later for half its harm, and never a
// copy; and nothing once he is gone.
func TestTwinDaggersLittleBoo(t *testing.T) {
	t.Parallel()
	r := daggers(t)
	r.Events(r.bob.number)
	r.use(littleBoo, [3]float64{})
	if r.follows(littleBoo)[r.ann.number] != 1 {
		t.Error("Boo is not shown beside his keeper")
	}
	pass(r.Server, 0.6)
	d := combatOwn[combat.LittleBoo](r, littleBoo)
	basic := r.held(r.ann).Basic
	r.Handle(r.ann.number, proto.Strike{})
	pass(r.Server, basic.Act.HitTime()+0.2)
	if got := hurtBy(r.foe); got != 2*basic.Harm {
		t.Errorf("before his turn it took %d, want %d", got, 2*basic.Harm)
	}
	pass(r.Server, 1.2)
	want := 2*basic.Harm + 2*int(float64(basic.Harm)*d.Share+0.5)
	if got := hurtBy(r.foe); got != want {
		t.Errorf("with his copies it took %d, want %d", got, want)
	}
	pass(r.Server, d.Seconds)
	r.Handle(r.ann.number, proto.Strike{})
	pass(r.Server, 2)
	if got := hurtBy(r.foe); got != want+2*basic.Harm {
		t.Errorf("he copies on after his time: %d", got)
	}
}

// Boo!: as he goes, who is near runs away, and who is far does not. A boss
// is only slowed.
func TestTwinDaggersBooStartles(t *testing.T) {
	t.Parallel()
	r := daggers(t, 0, 0, 1)
	r.foe.brain.speed = 0 // its own
	far, steady := r.other(0, 9, 0), r.other(1, 0, 2)
	steady.brain.rooted = true
	d := combatOwn[combat.LittleBoo](r, littleBoo)
	r.use(littleBoo, [3]float64{})
	pass(r.Server, d.Seconds)
	was, wasFar, stood := flat(r.foe.pos, r.ann.pos), flat(far.pos, r.ann.pos), steady.pos
	pass(r.Server, 1)
	if now := flat(r.foe.pos, r.ann.pos); now < was+1 {
		t.Errorf("it was %.1f blocks off and is %.1f: it does not run", was, now)
	}
	if now := flat(far.pos, r.ann.pos); now > wasFar+0.5 {
		t.Error("one far off runs too")
	}
	if steady.pos != stood || r.stopped(steady) != combat.PinBoss {
		t.Errorf("a steady one was moved, or walks at %v", r.stopped(steady))
	}
}

// Hold My Hand: he goes to the friend faced and copies any hit of theirs;
// with nobody there he stays.
func TestTwinDaggersHoldMyHand(t *testing.T) {
	t.Parallel()
	r := daggers(t, 0, 0, 2)
	r.stand(r.bob, 6, 1)
	r.Events(r.bob.number)
	r.use(littleBoo, [3]float64{})
	if got := r.follows(littleBoo); got[r.bob.number] != 1 {
		t.Fatalf("he goes with %v, want Bob (%d)", got, r.bob.number)
	}
	r.hurtBy(r.bob, r.foe, 20, r.now, proto.CauseShot)
	pass(r.Server, 0.6)
	d := combatOwn[combat.LittleBoo](r, littleBoo)
	if got, want := hurtBy(r.foe), 20+int(20*d.Share+0.5); got != want {
		t.Errorf("a friend's shot and his copy did %d, want %d", got, want)
	}
	r = daggers(t, 0, 0, 2)
	r.stand(r.bob, -6, 0)
	r.Events(r.bob.number)
	r.use(littleBoo, [3]float64{})
	if got := r.follows(littleBoo); got[r.ann.number] != 1 {
		t.Errorf("with nobody faced he goes with %v", got)
	}
}

// Button Toss: who is there slips at once, who steps on later slips too, and
// each only once.
func TestTwinDaggersButtonToss(t *testing.T) {
	t.Parallel()
	r := daggers(t)
	r.foe.pos = r.by(6, 0)
	late := r.other(0, 6, 9)
	first := r.skills[buttonToss-1].Spot.FirstHarm
	r.use(buttonToss, r.by(6, 0))
	if hurtBy(r.foe) != first || r.stopped(r.foe) != 0 {
		t.Errorf("it took %d (want %d) and walks at %v", hurtBy(r.foe), first, r.stopped(r.foe))
	}
	pass(r.Server, 1.5)
	late.pos = r.by(7, 0)
	pass(r.Server, 0.4)
	if hurtBy(late) != first || r.stopped(late) != 0 {
		t.Errorf("who steps on later took %d (want %d) and walks at %v", hurtBy(late), first, r.stopped(late))
	}
	pass(r.Server, 4)
	if hurtBy(late) != first || hurtBy(r.foe) != first {
		t.Errorf("they slip again: %d and %d", hurtBy(late), hurtBy(r.foe))
	}
}

// Needle and Thread: the enemies on the buttons are pulled together and held.
func TestTwinDaggersNeedleAndThread(t *testing.T) {
	t.Parallel()
	r := daggers(t, 0, 0, 0, 1)
	at := r.by(6, 0)
	r.foe.pos = r.by(4, 0)
	other, out := r.other(0, 8, 0), r.other(1, 6, 7)
	r.use(buttonToss, at)
	d := combatOwn[combat.Needle](r, buttonToss)
	pass(r.Server, d.After+0.1)
	if a, b := flat(r.foe.pos, at), flat(other.pos, at); a > 1.2 || b > 1.2 {
		t.Errorf("they are %.1f and %.1f blocks from the middle", a, b)
	}
	pass(r.Server, d.Hold-0.3)
	if r.stopped(r.foe) != 0 || r.stopped(other) != 0 || r.stopped(out) != 1 {
		t.Errorf("sewn up they walk at %v and %v, one outside at %v", r.stopped(r.foe), r.stopped(other), r.stopped(out))
	}
	pass(r.Server, 0.4)
	if r.stopped(r.foe) != 1 {
		t.Error("it is held for longer")
	}
}

// Lucky Button: four gold ones lie there; who picks one up runs fast, a
// friend and the keeper alike, and then it is gone.
func TestTwinDaggersLuckyButton(t *testing.T) {
	t.Parallel()
	r := daggers(t, 0, 0, 0, 2)
	r.foe.pos = r.by(-9, 0)
	d := combatOwn[combat.GoldButtons](r, buttonToss)
	r.use(buttonToss, r.by(5, 0))
	pass(r.Server, 0.1)
	if n := len(r.parts.pickups); n != d.Count {
		t.Fatalf("%d gold buttons lie there, want %d", n, d.Count)
	}
	from := r.ann.pos
	for i, p := range []*player{r.bob, r.ann} {
		at := r.parts.pickups[0].said.Pos
		r.Handle(p.number, proto.Moved{Pos: [3]float64{at[0], from[1], at[2]}})
		r.Handle(p.number, proto.Moved{Pos: [3]float64{at[0], from[1], at[2]}})
		pass(r.Server, 0.1)
		if p.hasteOf(r.now) != d.Haste.Share || len(r.parts.pickups) != d.Count-1-i {
			t.Errorf("keeper %d runs at %v with %d left", i, p.hasteOf(r.now), len(r.parts.pickups))
		}
	}
}

// Burglar's Dance: four taps, one for each enemy before any gets a second;
// one alone gets them all; and each hop is told.
func TestTwinDaggersBurglarsDance(t *testing.T) {
	t.Parallel()
	r := daggers(t)
	k := r.skills[burglarDance-1]
	on := []*thing{r.foe}
	for i := range len(r.spar.foes) - 1 {
		on = append(on, r.other(i, -1, 4*float64(1-2*i)))
	}
	if len(on) != 3 {
		t.Fatalf("%d enemies, want 3", len(on))
	}
	r.Events(r.bob.number)
	r.use(burglarDance, [3]float64{})
	taps := 0
	for i, o := range on {
		if n := hurtBy(o) / k.Harm; n < 1 || n > 2 {
			t.Errorf("enemy %d was tapped %d times: want once, and one of them twice", i, n)
		} else {
			taps += n
		}
	}
	if taps != 4 {
		t.Errorf("%d taps, want 4", taps)
	}
	if got := r.follows(burglarDance)[0]; got != 4 {
		t.Errorf("%d hops are told, want 4", got)
	}
	r = daggers(t)
	for _, o := range r.spar.foes {
		if o != r.foe {
			o.pos = r.by(14, 9)
		}
	}
	r.use(burglarDance, [3]float64{})
	if got := hurtBy(r.foe); got != 4*k.Harm {
		t.Errorf("one alone took %d, want %d", got, 4*k.Harm)
	}
}

// With nobody near they dance on the spot, and hurt nobody; and a roll ends
// the dance.
func TestTwinDaggersTheDanceEnds(t *testing.T) {
	t.Parallel()
	r := daggers(t)
	for _, o := range r.spar.foes {
		o.pos = r.by(14, 9)
	}
	r.use(burglarDance, [3]float64{})
	if got := hurtBy(r.foe); got != 0 {
		t.Errorf("one 16 blocks off took %d", got)
	}
	r = daggers(t)
	r.ann.char.Loadout[progress.TwinDaggers] = [progress.BarSlots]uint8{uint8(r.skills[burglarDance-1].Level)}
	r.Handle(r.ann.number, proto.Strike{Skill: burglarDance})
	pass(r.Server, 0.45)
	tapped := hurtBy(r.foe)
	r.ann.blows = nil // as a roll does
	pass(r.Server, 1.5)
	if tapped != r.skills[burglarDance-1].Harm || hurtBy(r.foe) != tapped {
		t.Errorf("it took %d by then and %d in the end, want one tap", tapped, hurtBy(r.foe))
	}
}

// The Whole Gang: every tap lands once more, all together.
func TestTwinDaggersTheWholeGang(t *testing.T) {
	t.Parallel()
	r := daggers(t, 0, 0, 0, 0, 1)
	near := r.other(0, 0, 4)
	for _, o := range r.spar.foes {
		if o != r.foe && o != near {
			o.pos = r.by(14, 9)
		}
	}
	harm := r.skills[burglarDance-1].Harm
	r.use(burglarDance, [3]float64{})
	if a, b := hurtBy(r.foe), hurtBy(near); a != 2*harm || b != 2*harm {
		t.Errorf("before the bow they took %d and %d, want %d", a, b, 2*harm)
	}
	pass(r.Server, 0.5)
	if a, b := hurtBy(r.foe), hurtBy(near); a != 4*harm || b != 4*harm {
		t.Errorf("after the bow they took %d and %d, want %d", a, b, 4*harm)
	}
}

// Boo does not copy the dance: he is shy.
func TestTwinDaggersBooDoesNotDance(t *testing.T) {
	t.Parallel()
	r := daggers(t)
	r.use(littleBoo, [3]float64{})
	pass(r.Server, 0.6)
	r.use(burglarDance, [3]float64{})
	pass(r.Server, 1)
	if got, want := hurtBy(r.foe)%r.skills[burglarDance-1].Harm, 0; got != want {
		t.Errorf("he copied a tap: it took %d", hurtBy(r.foe))
	}
}

// Who leaves takes everything of theirs along.
func TestTwinDaggersLeaveNothingBehind(t *testing.T) {
	t.Parallel()
	r := daggers(t, 0, 2)
	r.use(littleBoo, [3]float64{})
	pass(r.Server, 0.6)
	r.use(slipAway, [3]float64{})
	r.Leave(r.ann.number)
	pass(r.Server, 0.1)
	if k := keeps[daggersKept](r.Server); len(k.coats)+len(k.boos)+len(k.tricks)+len(k.copies)+len(k.worn) != 0 {
		t.Errorf("left behind: %+v", *k)
	}
}
