package server

import (
	"testing"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The Fire Staff's moves (#606).

// Arcane Nova is on key 1 of a new keeper's bar. It hurts all round the keeper
// and pushes a small creature 3 blocks, a big one a quarter of that and a boss
// not at all.
func TestArcaneNovaPushesTheSmallOnesAway(t *testing.T) {
	t.Parallel()
	w := combat.Of(progress.FireStaff)
	nova := w.Pick(w.Signature)
	for name, c := range map[string]struct {
		kind int // 0 for the ring's own creature
		away float64
		far  float64
		hurt bool
	}{
		"a small one":  {0, 2, 3, true},
		"at the edge":  {0, 4.4, 3, true},
		"out of reach": {0, 6, 0, false},
		"a big one":    {proto.SwampBear, 3, 0.75, true},
		"a boss":       {proto.MossyRuinGolem, 3, 0, true},
	} {
		r := playWeapon(t, progress.FireStaff)
		r.ann.char.Weapons[progress.FireStaff].Level = 1
		if bar := w.Bar(1, r.ann.char.Loadout[progress.FireStaff]); bar[0] != w.Signature || bar[1] != 1 {
			t.Fatalf("a new keeper's bar is %v", bar)
		}
		if c.kind != 0 {
			r.foe.kind = c.kind
		}
		r.stand(r.bob, 0, 8)         // out of the way: a creature makes room for him
		r.foe.pos = r.by(-c.away, 0) // behind: the ring goes all round
		was := r.foe.pos
		r.Handle(r.ann.number, proto.Strike{Skill: w.Signature})
		pass(r.Server, 0.25)
		if hurtBy(r.foe) != 0 {
			t.Errorf("%s: hurt before the ring", name)
		}
		pass(r.Server, 0.1)
		if got := hurtBy(r.foe) == nova.Harm; got != c.hurt {
			t.Errorf("%s lost %d", name, hurtBy(r.foe))
		}
		if d := flat(was, r.foe.pos); d < c.far-0.05 || d > c.far+0.05 {
			t.Errorf("%s went %v blocks, want %v", name, d, c.far)
		}
	}
}

// A roll before the ring stops it, and one after it takes nothing back. The
// player's own game gives the wait back (TestARolledNovaCostsNoWait).
func TestARollBeforeANovaStopsIt(t *testing.T) {
	t.Parallel()
	for after, hit := range map[float64]bool{0.2: false, 0.35: true} {
		r := playWeapon(t, progress.FireStaff)
		was := r.foe.pos
		r.ann.char.Weapons[progress.FireStaff].Level = 1
		r.Handle(r.ann.number, proto.Strike{Skill: combat.Of(progress.FireStaff).Signature})
		pass(r.Server, after)
		r.Handle(r.ann.number, proto.Roll{})
		pass(r.Server, 1)
		if (hurtBy(r.foe) > 0) != hit || (flat(was, r.foe.pos) > 0.5) != hit {
			t.Errorf("a roll after %v s: it lost %d and went %v blocks", after, hurtBy(r.foe), flat(was, r.foe.pos))
		}
	}
}

// Pip's "Put fire under the giant bucket" asks for Burning Ground: it may be
// used then, whatever bar the keeper chose, and only then.
func TestPipsBigFireIsOnTheBarWhileItAsks(t *testing.T) {
	t.Parallel()
	w := combat.Of(progress.FireStaff)
	full := w.Loadout([progress.BarSlots]int{w.Signature, 2, 3, 4})
	for step, want := range map[string]bool{"big_fire": true, "pots": false} {
		s, r := atStep(t, "burn_the_soup", step)
		p := r.p()
		p.char.Hand = progress.FireStaff
		p.char.Weapons[progress.FireStaff].Level, p.char.Loadout[progress.FireStaff] = progress.MaxLevel, full
		if got := s.onBar(p, 1); got != want {
			t.Errorf("step %s: Burning Ground can be used: %v, want %v", step, got, want)
		}
		if p.char.Loadout[progress.FireStaff] != full {
			t.Errorf("step %s changed the keeper's own bar", step)
		}
	}
}
