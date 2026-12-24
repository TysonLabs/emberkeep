package server

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The Spear as it is in the game (docs/storyboards/spear.md).

// The places of its skills.
const (
	spearThrough = 1 + iota
	spearVault
	spearLineUp
	spearWheel
	spearSky
)

func spearRun(t *testing.T, twists ...uint8) *partRun {
	t.Helper()
	return playWeapon(t, progress.Spear, twists...)
}

// spearTold gives what Bob was told of since he last listened.
func (r *partRun) spearTold() (spots []proto.Spot, laid []proto.Laid, gone []proto.LaidGone) {
	for _, e := range r.Events(r.bob.number) {
		switch e := e.(type) {
		case proto.Spot:
			spots = append(spots, e)
		case proto.Laid:
			laid = append(laid, e)
		case proto.LaidGone:
			gone = append(gone, e)
		}
	}
	return spots, laid, gone
}

func spearNearly(a, b float64) bool { return math.Abs(a-b) < 0.11 }

func TestSpearJabs(t *testing.T) {
	t.Parallel()
	r := spearRun(t)
	w := combat.Of(progress.Spear)
	r.foe.pos = r.by(4.3, 0)
	far, side := r.other(0, 5.8, 0), r.other(1, 3, 1.4)
	harm := [2]int{}
	for step, k := range append([]combat.Skill{w.Basic}, w.Steps...) {
		harm[0] += k.Harm
		if step == 2 {
			harm[1] = k.Harm
		}
		r.Handle(r.ann.number, proto.Strike{Combo: step})
		pass(r.Server, k.Act.Length()+0.02)
		if a, b, c := hurtBy(r.foe), hurtBy(far), hurtBy(side); a != harm[0] || b != harm[1] || c != 0 {
			t.Errorf("after jab %d they took %d, %d far off and %d beside the line, want %d, %d and 0", step+1, a, b, c, harm[0], harm[1])
		}
	}
}

func TestSpearStraightThrough(t *testing.T) {
	t.Parallel()
	r := spearRun(t)
	end, side := r.other(0, 7.8, 0), r.other(1, 4, 1.8)
	r.use(spearThrough, [3]float64{})
	want := r.skills[0].Harm
	if a, b, c := hurtBy(r.foe), hurtBy(end), hurtBy(side); a != want || b != want || c != 0 {
		t.Errorf("it took %d, %d at the end and %d beside the line, want %d, %d and 0", a, b, c, want, want)
	}
	if r.foe.parts.stopUntil > r.now {
		t.Error("nobody stares, but it stands still")
	}
}

func TestSpearStaringContest(t *testing.T) {
	t.Parallel()
	r := spearRun(t, 1)
	first, second := r.other(0, 1.5, 0), r.other(1, 5, 0)
	r.foe.pos = r.by(6.5, 0)
	r.use(spearThrough, [3]float64{})
	if first.parts.stopUntil < r.now+1.9 || second.parts.stopUntil > r.now || r.foe.parts.stopUntil > r.now {
		t.Error("only the first on the line stands still, for 2 s")
	}
	spots, _, _ := r.spearTold()
	if len(spots) != 2 || spots[0].Inner != 1 || !spearNearly(spots[0].Until-spots[0].From, 2) || spots[1].Inner != 0 || spots[1].Length != 8 {
		t.Errorf("Bob is told %+v, want one stare of 2 s and the line", spots)
	}
	k := r.held(r.ann).Pick(spearThrough)
	v, _ := combat.Own[combat.SpearStare](k)
	if a, b := hurtBy(first), hurtBy(second); a != k.Harm || b != k.Harm {
		t.Errorf("they took %d and %d, want %d", a, b, k.Harm)
	}
	pass(r.Server, 2.1)
	if a, b := hurtBy(first), hurtBy(second); a != k.Harm+v.Falls || b != k.Harm {
		t.Errorf("once it blinked they took %d and %d, want %d more for the first alone", a, b, v.Falls)
	}
}

func TestSpearThereAndBack(t *testing.T) {
	t.Parallel()
	r := spearRun(t, 2)
	r.press(spearThrough)
	if hurtBy(r.foe) != 0 {
		t.Fatal("there is a way back before there was one there")
	}
	r.use(spearThrough, [3]float64{})
	first, again := r.skills[0].Harm, r.skills[0].Again.Skill.Harm
	r.stand(r.ann, 8, 0)
	pass(r.Server, 0.6)
	r.Handle(r.ann.number, proto.Strike{Skill: spearThrough, Press: 1, Yaw: math.Pi})
	pass(r.Server, r.skills[0].Again.Skill.Act.HitTime()+0.01)
	if got := hurtBy(r.foe); got != first+again {
		t.Errorf("there and back took %d, want %d and %d", got, first, again)
	}
}

func TestSpearFirstOneToBlink(t *testing.T) {
	t.Parallel()
	for name, picks := range map[string][]uint8{"alone": {0, 0, 0, 0, 1}, "stare": {1, 0, 0, 0, 1}, "back": {2, 0, 0, 0, 1}} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := spearRun(t, picks...)
			end, side := r.other(0, 13.5, 1), r.other(1, 5, 3)
			r.Handle(r.ann.number, proto.Strike{Skill: spearThrough})
			pass(r.Server, 0.1)
			if r.foe.parts.stopUntil < r.now+0.9 || end.parts.stopUntil < r.now+0.9 || side.parts.stopUntil > r.now {
				t.Error("everyone on the line stands still from the start, and nobody else")
			}
			spots, _, _ := r.spearTold()
			if len(spots) != 1 || spots[0].Inner != 2 || spots[0].Follow != r.ann.number || spots[0].Length != 14 || spots[0].Width != 3 {
				t.Errorf("Bob is told %+v, want one face that goes with Ann", spots)
			}
			if hurtBy(r.foe) != 0 {
				t.Error("it hits before it blinks")
			}
			pass(r.Server, 1)
			if want := r.skills[0].Harm; hurtBy(r.foe) != want || hurtBy(end) != want || hurtBy(side) != 0 {
				t.Errorf("they took %d, %d and %d, want %d, %d and 0", hurtBy(r.foe), hurtBy(end), hurtBy(side), want, want)
			}
		})
	}
}

// The keeper may walk while the face stares: the line starts where they are.
func TestSpearBlinksFromWhereItsKeeperIs(t *testing.T) {
	t.Parallel()
	r := spearRun(t, 0, 0, 0, 0, 1)
	was, now := r.other(0, 5, 0), r.other(1, 5, 4)
	r.foe.pos = r.by(-3, -5)
	r.Handle(r.ann.number, proto.Strike{Skill: spearThrough})
	pass(r.Server, 0.6)
	r.stand(r.ann, 0, 4)
	pass(r.Server, 0.6)
	if a, b := hurtBy(was), hurtBy(now); a != 0 || b == 0 {
		t.Errorf("the old line took %d and the new one %d", a, b)
	}
}

// A roll shuts the eyes.
func TestSpearFaceGoesWithARoll(t *testing.T) {
	t.Parallel()
	r := spearRun(t, 0, 0, 0, 0, 1)
	r.Handle(r.ann.number, proto.Strike{Skill: spearThrough})
	pass(r.Server, 0.3)
	r.Events(r.bob.number)
	r.roll(r.ann)
	pass(r.Server, 0.1)
	ended := false
	for _, e := range r.Events(r.bob.number) {
		if _, ok := e.(proto.SpotEnded); ok {
			ended = true
		}
	}
	pass(r.Server, 1.2)
	if !ended || hurtBy(r.foe) != 0 {
		t.Errorf("after a roll the face ended: %v, and the line took %d", ended, hurtBy(r.foe))
	}
}

func TestSpearVaultBack(t *testing.T) {
	t.Parallel()
	r := spearRun(t)
	r.use(spearVault, [3]float64{})
	if hurtBy(r.foe) != 0 {
		t.Error("a hop away harms")
	}
}

func TestSpearPerch(t *testing.T) {
	t.Parallel()
	r := spearRun(t, 0, 1)
	top := combat.SpearPole
	away := r.other(0, 0, 3.8)
	r.use(spearVault, [3]float64{})
	v, _ := combat.Own[combat.SpearPerch](r.held(r.ann).Pick(spearVault))
	if a, b := hurtBy(r.foe), hurtBy(away); a != v.Harm || b != 0 {
		t.Errorf("the thump took %d and %d further off, want %d and 0", a, b, v.Harm)
	}
	_, laid, _ := r.spearTold()
	if len(laid) != 1 || laid[0].What != proto.LaidPillar || laid[0].Size[0] != 2*top || laid[0].Size[1] <= combat.Tall {
		t.Fatalf("Bob is told %+v, want one pole higher than a blow reaches", laid)
	}
	up := func(h float64) {
		at := r.ann.pos
		at[1] += h
		r.Handle(r.ann.number, proto.Moved{Pos: at})
		r.Handle(r.ann.number, proto.Moved{Pos: at})
	}
	up(laid[0].Size[1])
	r.foe.pos = r.by(1.5, 0)
	r.foe.pos[1] = laid[0].Pos[1]
	health := r.ann.health
	r.landAttackOn(r.foe, r.ann)
	if r.ann.health != health {
		t.Error("a blow from the ground reaches the top of the spear")
	}
	pass(r.Server, 1)
	if _, _, gone := r.spearTold(); len(gone) != 0 {
		t.Error("the spear goes from under its keeper")
	}
	r.stand(r.ann, 2.5, 0)
	up(-laid[0].Size[1])
	pass(r.Server, 0.1)
	if _, _, gone := r.spearTold(); len(gone) != 1 {
		t.Errorf("hopped off, the spear is told gone %d times, want once", len(gone))
	}
}

func TestSpearSlingshot(t *testing.T) {
	t.Parallel()
	r := spearRun(t, 0, 2)
	r.use(spearVault, [3]float64{})
	r.stand(r.ann, -6, 0)
	pass(r.Server, 0.5)
	spots, _, _ := r.spearTold()
	if len(spots) != 1 || spots[0].Inner != 3 || !spearNearly(spots[0].At[0], r.ann.pos[0]) || spots[0].Length != 9 {
		t.Fatalf("Bob is told %+v, want a line of 9 from where she landed", spots)
	}
	v, _ := combat.Own[combat.SpearSlings](r.held(r.ann).Pick(spearVault))
	pass(r.Server, 0.2)
	if got := hurtBy(r.foe); got != v.Harm {
		t.Errorf("the boots took %d, want %d", got, v.Harm)
	}
}

func TestSpearHoldTheLine(t *testing.T) {
	t.Parallel()
	r := spearRun(t)
	r.foe.pos = r.by(2.5, 0)
	r.use(spearLineUp, [3]float64{})
	harm := r.skills[spearLineUp-1].Harm
	if got := hurtBy(r.foe); got != harm || r.foe.pos[0]-r.ann.pos[0] < 3.2 {
		t.Errorf("as it goes up it took %d and is at %.1f, want %d and on the far side", got, r.foe.pos[0]-r.ann.pos[0], harm)
	}
	_, laid, _ := r.spearTold()
	if len(laid) != 1 || laid[0].What != proto.LaidWall || laid[0].Size[0] != 7 || !spearNearly(laid[0].Until-laid[0].From, 5) {
		t.Fatalf("Bob is told %+v, want one fence 7 wide for 5 s", laid)
	}
	// It walks into it a second later, and bounces.
	pass(r.Server, 0.8)
	r.foe.pos = r.by(3.25+r.foe.girth+0.1, 2)
	was := hurtBy(r.foe)
	pass(r.Server, 0.3)
	if got, at := hurtBy(r.foe)-was, r.foe.pos[0]-r.ann.pos[0]; got != harm || at < 4.8 {
		t.Errorf("walking into it took %d and put it at %.1f, want %d and 2 further back", got, at, harm)
	}
}

func TestSpearFenceFallsWithItsKeeper(t *testing.T) {
	t.Parallel()
	r := spearRun(t)
	r.use(spearLineUp, [3]float64{})
	if len(keeps[spearKept](r.Server).fences) != 1 || len(r.parts.solids) != 1 {
		t.Fatal("the fence did not stand")
	}
	r.Events(r.bob.number)
	r.knockDown(r.ann, r.now)
	if len(keeps[spearKept](r.Server).fences) != 0 || len(r.parts.solids) != 0 {
		t.Fatal("the fallen keeper's fence still stands")
	}
	if gone := events[proto.LaidGone](r.Server, r.bob.number); len(gone) != 1 {
		t.Fatalf("the fence was told gone %d times, want once", len(gone))
	}
}

func TestSpearRingFence(t *testing.T) {
	t.Parallel()
	r := spearRun(t, 0, 0, 1)
	in := r.other(0, -1.5, 0)
	r.use(spearLineUp, [3]float64{})
	for _, o := range []*thing{r.foe, in} {
		if d := flat(o.pos, r.ann.pos); d < 4 {
			t.Errorf("one is still inside the ring, at %.1f", d)
		}
	}
	at := in.pos
	in.brain.speed = 6
	r.stand(r.bob, 0, 1)
	pass(r.Server, 3)
	if d := flat(in.pos, r.ann.pos); d < 3.9 {
		t.Errorf("it came in to %.1f from %v", d, at)
	}
}

func TestSpearWalkingFence(t *testing.T) {
	t.Parallel()
	r := spearRun(t, 0, 0, 2)
	r.foe.pos = r.by(6, 0)
	r.use(spearLineUp, [3]float64{})
	pass(r.Server, 4.5)
	if d := r.foe.pos[0] - r.ann.pos[0]; d < 10 || hurtBy(r.foe) == 0 {
		t.Errorf("the fence left it at %.1f with %d taken, want swept away", d, hurtBy(r.foe))
	}
}

func TestSpearPinwheel(t *testing.T) {
	t.Parallel()
	r := spearRun(t)
	behind := r.other(0, -2, 0)
	k := r.skills[spearWheel-1]
	r.use(spearWheel, [3]float64{})
	pass(r.Server, 4)
	if a, b := hurtBy(r.foe), hurtBy(behind); a != k.Harm*k.Held.Turns() || b != 0 {
		t.Errorf("a whole wheel took %d and %d behind, want %d and 0", a, b, k.Harm*k.Held.Turns())
	}
	r = spearRun(t)
	r.foe.pos = r.by(9, 0)
	health := r.ann.health
	r.use(spearWheel, [3]float64{})
	r.lob(r.foe, r.ann)
	pass(r.Server, 2)
	if r.ann.health != health {
		t.Error("a shot comes through the wheel")
	}
}

func TestSpearPropeller(t *testing.T) {
	t.Parallel()
	r := spearRun(t, 0, 0, 0, 1)
	health := r.ann.health
	r.use(spearWheel, [3]float64{})
	if hurtBy(r.foe) == 0 {
		t.Error("the start of the wheel harms nobody")
	}
	at := r.ann.pos
	at[1] += 2.4
	r.Handle(r.ann.number, proto.Moved{Pos: at})
	r.Handle(r.ann.number, proto.Moved{Pos: at})
	r.landAttackOn(r.foe, r.ann)
	if r.ann.health != health {
		t.Error("a blow from the ground reaches a keeper who floats")
	}
	r.Handle(r.ann.number, proto.Hold{Skill: spearWheel})
	pass(r.Server, 0.1)
	r.landAttackOn(r.foe, r.ann)
	if r.ann.health == health {
		t.Error("nothing reaches her after she let go")
	}
}

func TestSpearBigBreeze(t *testing.T) {
	t.Parallel()
	r := spearRun(t, 0, 0, 0, 2)
	r.foe.pos = r.by(5, 0)
	side := r.other(0, 5, 3)
	stone := r.other(1, 6, 0.5)
	stone.brain.rooted = true
	r.use(spearWheel, [3]float64{})
	pass(r.Server, 1)
	if d := r.foe.pos[0] - r.ann.pos[0]; d < 5.9 || hurtBy(r.foe) == 0 || hurtBy(side) != 0 {
		t.Errorf("the wind left it at %.1f with %d taken, and %d beside it", d, hurtBy(r.foe), hurtBy(side))
	}
	if d := stone.pos[0] - r.ann.pos[0]; !spearNearly(d, 6) {
		t.Errorf("what stands fast went to %.1f", d)
	}
}

func TestSpearSkyDrop(t *testing.T) {
	t.Parallel()
	r := spearRun(t)
	r.foe.pos = r.by(10, 0)
	r.ann.char.Loadout[progress.Spear] = [progress.BarSlots]uint8{8}
	r.Handle(r.ann.number, proto.Strike{Skill: spearSky, Point: r.by(8, 0)})
	pass(r.Server, 0.8)
	if hurtBy(r.foe) != 0 {
		t.Error("it hits before it lands")
	}
	r.stand(r.ann, 8, 0)
	pass(r.Server, 0.15)
	if got := hurtBy(r.foe); got != r.skills[spearSky-1].Harm {
		t.Errorf("the landing took %d, want %d", got, r.skills[spearSky-1].Harm)
	}
}
