package server

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// The Bow's moves (#606).

// arrowHarm is what an arrow drawn for ms does to the enemy it meets first,
// and to those it goes on to.
func arrowHarm(ms int) (first, later int) {
	a := combat.Drawn(&combat.Of(progress.Bow).Basic, float64(ms))
	return a.Harm, max(1, int(math.Round(float64(a.Harm)*a.Shot.ThroughShare)))
}

// lined puts four foes in a row ahead, 2 blocks apart.
func (r *partRun) lined() []*thing {
	row := r.row(4, 2)
	for i, o := range row {
		o.pos = r.by(5+2*float64(i), 0)
	}
	return row
}

// A quick shot stops on the first enemy. A power shot goes on through two at
// the full draw, through one half way, and hurts each once.
func TestAPowerShotGoesThroughTwoMore(t *testing.T) {
	t.Parallel()
	for ms, hits := range map[int]int{0: 1, 199: 1, 300: 1, 500: 2, 800: 3, 60000: 3} {
		r := playWeapon(t, progress.Bow)
		row := r.lined()
		r.Handle(r.ann.number, proto.Strike{Skill: 0, Draw: ms})
		pass(r.Server, 1.5)
		first, later := arrowHarm(ms)
		for i, o := range row {
			want := 0
			if i == 0 {
				want = first
			} else if i < hits {
				want = later
			}
			if got := hurtBy(o); got != want {
				t.Errorf("held %d ms: enemy %d lost %d, want %d", ms, i+1, got, want)
			}
		}
	}
}

// One late tick meets all three enemies in one step of the arrow.
func TestAPowerShotMeetsAllItGoesThroughInOneTick(t *testing.T) {
	t.Parallel()
	r := playWeapon(t, progress.Bow)
	row := r.lined()
	r.Handle(r.ann.number, proto.Strike{Skill: 0, Draw: 800})
	r.Tick(1.5)
	pass(r.Server, 0.1)
	first, later := arrowHarm(800)
	for i, want := range []int{first, later, later, 0} {
		if got := hurtBy(row[i]); got != want {
			t.Errorf("enemy %d lost %d, want %d", i+1, got, want)
		}
	}
}

// Volley is on key 1 of a new keeper's bar, and its three arrows go 15
// degrees apart.
func TestVolleyIsThreeArrowsInAFan(t *testing.T) {
	t.Parallel()
	w := combat.Of(progress.Bow)
	r := playWeapon(t, progress.Bow)
	r.ann.char.Weapons[progress.Bow].Level = 1
	if bar := w.Bar(1, r.ann.char.Loadout[progress.Bow]); bar[0] != w.Signature || bar[1] != 1 {
		t.Fatalf("a new keeper's bar is %v", bar)
	}
	fan := r.row(3, 2)
	for i, o := range fan {
		sin, cos := math.Sincos(float64(i-1) * 15 * math.Pi / 180)
		o.pos = r.by(8*cos, 8*sin)
	}
	r.Handle(r.ann.number, proto.Strike{Skill: w.Signature})
	pass(r.Server, 0.23)
	if got := of[proto.Shot](r.Events(r.ann.number)); len(got) != 3 {
		t.Fatalf("%d arrows after 230 ms, want 3", len(got))
	}
	pass(r.Server, 1)
	for i, o := range fan {
		if got := hurtBy(o); got != w.Pick(w.Signature).Harm {
			t.Errorf("enemy %d lost %d, want %d", i+1, got, w.Pick(w.Signature).Harm)
		}
	}
}

// A roll before the arrows leave shoots none; one after they left takes none
// back. The player's own game gives the wait back (TestARolledVolleyCostsNoWait).
func TestARollBeforeAVolleyLeavesShootsNothing(t *testing.T) {
	t.Parallel()
	for after, shots := range map[float64]int{0.1: 0, 0.25: 3} {
		r := playWeapon(t, progress.Bow)
		r.ann.char.Weapons[progress.Bow].Level = 1
		r.Handle(r.ann.number, proto.Strike{Skill: combat.Of(progress.Bow).Signature})
		pass(r.Server, after)
		r.Handle(r.ann.number, proto.Roll{})
		pass(r.Server, 1.5)
		if got := of[proto.Shot](r.Events(r.ann.number)); len(got) != shots {
			t.Errorf("a roll after %v s: %d arrows, want %d", after, len(got), shots)
		}
	}
}

// A quick shot helps by 6 degrees and no more, never backwards and never
// through a wall. The help is the skill's data, so 0 is none.
func TestTheBowsAimHelpIsSmall(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		deg   float64
		wall  bool
		leans bool
	}{"5 degrees": {5, false, true}, "8 degrees": {8, false, false}, "behind": {180, false, false}, "a wall": {5, true, false}} {
		r := aimRun(t, progress.Bow)
		sin, cos := math.Sincos(c.deg * math.Pi / 180)
		o := r.other(0, 10*cos, 10*sin)
		if c.wall {
			for y := range 4 {
				for z := range 5 {
					r.grounds.Set(int(math.Floor(r.ann.pos[0]))+5, int(math.Floor(r.ann.pos[1]))+y, int(math.Floor(r.ann.pos[2]))+z-2, world.Stone)
				}
			}
		}
		far := [3]float64{r.ann.pos[0] + 20, r.ann.pos[1] + shotRise, r.ann.pos[2]}
		shots := r.aims(0, far)
		if len(shots) != 1 {
			t.Fatalf("%s: %d shots", name, len(shots))
		}
		if leans := math.Abs(shots[0].Dir[2]) > 0.02; leans != c.leans {
			t.Errorf("%s: the arrow flew %v to one at %v, leaned %v, want %v", name, shots[0].Dir, o.pos, leans, c.leans)
		}
	}
}

// "Press one, and make it rain": while a quest asks for Rain of Arrows it may
// be used, whatever is on the bar, and only then.
func TestAQuestsSkillIsOnTheBarWhileItAsks(t *testing.T) {
	t.Parallel()
	w := combat.Of(progress.Bow)
	full := w.Loadout([progress.BarSlots]int{w.Signature, 2, 3, 4})
	for step, want := range map[string]bool{"rain": true, "tap": false} {
		s, r := atStep(t, "hats_off", step)
		p := r.p()
		p.char.Weapons[progress.Bow].Level, p.char.Loadout[progress.Bow] = progress.MaxLevel, full
		p.char.Hand = progress.Bow
		if got := s.onBar(p, 1); got != want {
			t.Errorf("step %s: Rain of Arrows can be used: %v, want %v", step, got, want)
		}
		if s.onBar(p, w.Signature) == want {
			t.Errorf("step %s: Volley should be displaced only while Rain takes its slot", step)
		}
	}
}

// A quest's skill takes the place of the one on key 1: no keeper has five.
func TestBowQuestCannotGrantAFifthSkill(t *testing.T) {
	t.Parallel()
	s, r := atStep(t, "hats_off", "rain")
	p := r.p()
	p.char.Hand = progress.Bow
	p.char.Weapons[progress.Bow].Level = 8
	p.char.Loadout[progress.Bow] = [4]uint8{10, 2, 4, 6}
	if s.onBar(p, combat.Of(progress.Bow).Signature) || !s.onBar(p, 1) {
		t.Fatal("Rain must replace Volley on a full bar")
	}
}
