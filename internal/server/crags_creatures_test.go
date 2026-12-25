package server

import (
	"math"
	"slices"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/creature"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The Goblin Crags' creatures (#575).
var cragKinds = []int{proto.GoblinScavenger, proto.GoblinSapper, proto.GoblinShaman, proto.CragTroll, proto.CrystalTrollBoss}

// Each walks up to a player who stands still, winds up, and hits them at
// the moment its WindUp told of, for its attack's harm.
func TestTheCragsCreaturesFight(t *testing.T) {
	t.Parallel()
	for _, kind := range cragKinds {
		a := manners[kind].attack
		if a == nil {
			t.Fatalf("kind %d has no attack", kind)
		}
		s, who, foe := bogFoe(t, kind, 8)
		w := untilWindUp(t, s, who, foe.id)
		if w.Attack != a.ID || w.WindUp != a.WindUp || w.Form != a.Form || w.Length != a.Length || w.Width != a.Width {
			t.Errorf("%s was told as %+v", a.Name, w)
		}
		harm := 0
		for s.now < w.Start+a.WindUp+0.1 {
			s.Tick(0.05)
			for _, e := range fightHeard(s, who) {
				if h, ok := e.(proto.PlayerHurt); ok && math.Abs(h.At-(w.Start+a.WindUp)) < 1e-9 {
					harm += h.Harm
				}
			}
		}
		if harm != a.Harm {
			t.Errorf("%s did %d harm at its hit, want %d", a.Name, harm, a.Harm)
		}
	}
}

// Each fights with both its attack and its special, and never makes its
// special first or twice in a row.
func TestEveryCragsCreatureUsesBothItsAttacks(t *testing.T) {
	t.Parallel()
	for _, kind := range cragKinds {
		m := manners[kind]
		s, who, foe := bogFoe(t, kind, 2.5)
		foe.since = s.now - sparCue
		got := numbers(starts(s, who, foe, 40))
		if !slices.Contains(got, m.attack.ID) || !slices.Contains(got, m.special.ID) || got[0] != m.attack.ID {
			t.Fatalf("kind %d made the attacks %v; want %d first, and %d", kind, got, m.attack.ID, m.special.ID)
		}
		for i := 1; i < len(got); i++ {
			if got[i] == m.special.ID && got[i-1] == m.special.ID {
				t.Errorf("kind %d made its special twice in a row: %v", kind, got)
			}
		}
	}
}

// While its attack waits, the throwers keep back, and the trolls stop with
// their heads out of their target.
func TestTheCragsCreaturesKeepTheirDistance(t *testing.T) {
	t.Parallel()
	for kind, want := range map[int]float64{proto.GoblinScavenger: closeIn, proto.GoblinSapper: 4.5, proto.GoblinShaman: 4.5,
		proto.CragTroll: 2.7, proto.CrystalTrollBoss: 3.3} {
		s, who, foe := bogFoe(t, kind, 8)
		foe.brain.ready = s.now + 100
		pass(s, 6)
		if d := flat(foe.pos, s.players[who-1].pos); math.Abs(d-want) > 0.01 {
			t.Errorf("kind %d waits %v from its target, want %v", kind, d, want)
		}
	}
}

// Every distance an attack or a special may start from is one it hits a
// keeper who stands still from.
func TestTheCragsAttacksHitFromWhereTheyStart(t *testing.T) {
	t.Parallel()
	for _, kind := range cragKinds {
		m := manners[kind]
		for _, a := range []*creature.Attack{m.attack, m.special} {
			for _, d := range []float64{1.6, (1.6 + a.Range) / 2, a.Range} {
				s, who, _, w := bogStart(t, kind, a, d)
				if !bogHit(s, who, w) {
					t.Errorf("%s misses a keeper who stands %v away", a.Name, d)
				}
			}
		}
	}
}

// The trolls' slams are round the troll, and the goblins' bursts where the
// target stood: they hit no one who has left the circle.
func TestTheCragsCirclesAreWhereTheyAreTold(t *testing.T) {
	t.Parallel()
	for _, kind := range cragKinds {
		a := manners[kind].special
		round := kind == proto.CragTroll || kind == proto.CrystalTrollBoss
		s, who, foe, w := bogStart(t, kind, a, 3)
		at := s.players[who-1].pos
		if round {
			at = foe.pos
		}
		if flat(w.At, at) > 1e-9 {
			t.Errorf("%s is at %v, want %v", a.Name, w.At, at)
		}
		if round { // it hits behind the troll too
			s.players[who-1].pos[0] = foe.pos[0] - 2.5
			if !bogHit(s, who, w) {
				t.Errorf("%s misses a keeper behind the troll", a.Name)
			}
			s, who, _, w = bogStart(t, kind, a, 3)
		}
		s.players[who-1].pos[0] = w.At[0] + a.Radius + 1
		if bogHit(s, who, w) {
			t.Errorf("%s hits a keeper past its circle", a.Name)
		}
	}
}

// How far the foremost part of the weapon is ahead of the creature's middle
// at most in its attack, in blocks: measured on the model over the clip.
var cragsWeapon = map[int]float64{proto.GoblinScavenger: 0.66, proto.CragTroll: 2.13, proto.CrystalTrollBoss: 2.80}

// A melee attack travels no nearer than 0.8 to 1 block between the weapon
// and where its target stood, from the farthest it starts from, and from
// nearer it does not travel into its target.
func TestTheCragsMeleeStopsInFrontOfItsTarget(t *testing.T) {
	t.Parallel()
	for kind, front := range cragsWeapon {
		a := manners[kind].attack
		for d := a.Short - 0.3; d <= a.Range+1e-9; d += 0.05 {
			most := 0.0
			for at := 0.0; at <= a.RecoverEnd; at += 0.01 {
				most = max(most, a.Forward(at, d))
			}
			if gap := d - most - front; most > 0 && gap < 0.8 {
				t.Errorf("%s from %v away ends %v from its target", a.Name, d, gap)
			}
		}
		// The server moves it as far as a game told the WindUp draws it.
		s, _, foe, w := bogStart(t, kind, a, a.Range)
		from := foe.pos
		passTo(s, w.Start+a.WindUp)
		if got, want := flat(foe.pos, from), a.Forward(a.WindUp, w.Radius); math.Abs(got-want) > 0.01 || want == 0 {
			t.Errorf("%s: the server has it %v along at the hit, a game %v", a.Name, got, want)
		}
	}
}

// The Spin Leap comes down in the middle of its circle from any distance it
// starts from.
func TestTheSpinLeapLandsOnItsCircle(t *testing.T) {
	t.Parallel()
	for _, d := range []float64{1.6, 2.5, creature.SpinLeap.Range} {
		s, _, foe, w := bogStart(t, proto.GoblinScavenger, creature.SpinLeap, d)
		passTo(s, w.Start+1.45)
		if off := flat(foe.pos, w.At); off > 0.01 {
			t.Errorf("from %v away it lands %v from the middle of its circle", d, off)
		}
	}
}

// The trolls keep their whole width from the others.
func TestTheTrollsKeepTheirWidthApart(t *testing.T) {
	t.Parallel()
	for kind, want := range map[int]float64{proto.CragTroll: 1.7, proto.CrystalTrollBoss: 2.0, proto.GoblinSapper: apart} {
		s, _, foe := bogFoe(t, kind, 9)
		o := *foe
		o.id, o.kind, o.girth = foe.id+1, proto.GoblinScavenger, foes[proto.GoblinScavenger].girth
		o.pos[0] += 0.5
		s.spar.foes = append(s.spar.foes, &o)
		if got := flat(s.room(foe, foe.pos), o.pos); math.Abs(got-want) > 1e-9 {
			t.Errorf("kind %d keeps %v from a goblin, want %v", kind, got, want)
		}
	}
}
