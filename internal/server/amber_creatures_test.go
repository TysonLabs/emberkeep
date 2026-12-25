package server

import (
	"math"
	"slices"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/creature"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The Whispering Amberwood's creatures (#576).
var amberKinds = []int{proto.LanternMyconid, proto.HollowScarecrow, proto.ShrineWisp, proto.AmberTreant, proto.ElderOwlbear}

// Each walks up to a player who stands still, winds up, and hits them at
// the moment its WindUp told of, for its attack's harm.
func TestTheAmberCreaturesFight(t *testing.T) {
	t.Parallel()
	for _, kind := range amberKinds {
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
func TestEveryAmberCreatureUsesBothItsAttacks(t *testing.T) {
	t.Parallel()
	for _, kind := range amberKinds {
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

// While its attack waits, each stops where its attack reaches its target, and
// where its special does.
func TestTheAmberCreaturesKeepTheirDistance(t *testing.T) {
	t.Parallel()
	for kind, want := range map[int]float64{proto.LanternMyconid: 1.9, proto.HollowScarecrow: 2.05, proto.ShrineWisp: 3.1,
		proto.AmberTreant: 2.6, proto.ElderOwlbear: 2.55} {
		if m := manners[kind]; want > m.attack.Range || want > m.special.Range {
			t.Errorf("kind %d waits at %v, out of reach of its own attacks", kind, want)
		}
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
func TestTheAmberAttacksHitFromWhereTheyStart(t *testing.T) {
	t.Parallel()
	for _, kind := range amberKinds {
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

// Four of the specials are round their creature, and the Wing Gust is where
// the target stood: they hit no one who has left the circle.
func TestTheAmberCirclesAreWhereTheyAreTold(t *testing.T) {
	t.Parallel()
	for _, kind := range amberKinds {
		a := manners[kind].special
		round := kind != proto.ElderOwlbear
		s, who, foe, w := bogStart(t, kind, a, 2.6)
		at := s.players[who-1].pos
		if round {
			at = foe.pos
		}
		if flat(w.At, at) > 1e-9 {
			t.Errorf("%s is at %v, want %v", a.Name, w.At, at)
		}
		if round { // it hits behind the creature too
			s.players[who-1].pos[0] = foe.pos[0] - 2
			if !bogHit(s, who, w) {
				t.Errorf("%s misses a keeper behind its creature", a.Name)
			}
			s, who, _, w = bogStart(t, kind, a, 2.6)
		}
		s.players[who-1].pos[0] = w.At[0] + a.Radius + 1
		if bogHit(s, who, w) {
			t.Errorf("%s hits a keeper past its circle", a.Name)
		}
	}
}

// How far the foremost part of the body or the weapon is ahead of the
// creature's middle at most as it strikes, in blocks: measured on the model
// over the clip.
var amberFront = map[int]float64{proto.LanternMyconid: 0.70, proto.HollowScarecrow: 0.97, proto.AmberTreant: 1.52, proto.ElderOwlbear: 1.40}

// An attack that travels leaves 0.8 to 1 block between the foremost part and
// where its target stood, from the farthest it starts from, and from nearer
// it does not travel into its target.
func TestTheAmberMeleeStopsInFrontOfItsTarget(t *testing.T) {
	t.Parallel()
	for kind, front := range amberFront {
		a := manners[kind].attack
		for d := a.Short - 0.3; d <= a.Range+1e-9; d += 0.05 {
			most := 0.0
			for at := 0.0; at <= a.RecoverEnd; at += 0.01 {
				most = max(most, a.Forward(at, d))
			}
			if gap := d - most - front; most > 0 && (gap < 0.8 || d > a.Range-0.01 && gap > 1) {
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

// Each melee strip ends half a block past what is seen to reach at the hit
// (Design, #576): it hits a keeper who stands still at any distance it starts
// from, and no one a step farther out.
func TestTheAmberStripsHitAsFarAsTheyAreSeenTo(t *testing.T) {
	t.Parallel()
	// How far the body or the weapon is ahead of where the creature started,
	// at the hit: measured on the model.
	for kind, seen := range map[int]float64{proto.LanternMyconid: 1.15, proto.HollowScarecrow: 1.22,
		proto.AmberTreant: 1.82, proto.ElderOwlbear: 1.79} {
		m := manners[kind]
		a := m.attack
		if math.Abs(a.Length-seen-0.5) > 0.05 {
			t.Errorf("%s: the strip is %v long and it is seen to reach %v", a.Name, a.Length, seen)
		}
		for _, d := range []float64{1.6, a.Short, (1.6 + a.Range) / 2, m.stand, a.Range} {
			s, who, _, w := bogStart(t, kind, a, d)
			if !bogHit(s, who, w) {
				t.Errorf("%s misses a keeper who stands %v away", a.Name, d)
			}
		}
		s, who, foe, w := bogStart(t, kind, a, a.Range)
		s.players[who-1].pos[0] = foe.pos[0] + seen + 1.1
		if bogHit(s, who, w) {
			t.Errorf("%s hits a keeper %v away with empty air", a.Name, seen+1.1)
		}
		// It walks up and does the same, and again from where that
		// leaves it.
		s, who, foe = bogFoe(t, kind, 8)
		if w := untilWindUp(t, s, who, foe.id); w.Attack != a.ID || !bogHit(s, who, w) {
			t.Errorf("%s: it walked up, and attack %d missed", a.Name, w.Attack)
		}
		foe.brain.ready, foe.brain.specialAt = s.now+3, s.now+100
		pass(s, 2.5)
		if w := untilWindUp(t, s, who, foe.id); w.Attack != a.ID || !bogHit(s, who, w) {
			t.Errorf("%s: its next, attack %d, missed", a.Name, w.Attack)
		}
	}
}

// The wisp sends its spark from where it floats, as far as 6 blocks, and a
// keeper who steps aside is not hit. It drifts back as it winds up.
func TestTheWispsSparkCanBeSteppedOutOf(t *testing.T) {
	t.Parallel()
	a := creature.EmberSpark
	for _, aside := range []float64{0, a.Width/2 + 0.6} {
		s, who, foe := bogFoe(t, proto.ShrineWisp, a.Range)
		w := untilWindUp(t, s, who, foe.id)
		from := foe.brain.from
		if d := flat(from, s.players[who-1].pos); w.Attack != a.ID || math.Abs(d-a.Range) > 0.01 {
			t.Errorf("attack %d started from %v away", w.Attack, d)
		}
		s.players[who-1].pos[2] += aside
		passTo(s, w.Start+0.5)
		if back := foe.pos[0] - from[0]; back > -0.2 || back < -0.3 {
			t.Errorf("half a second in, it has moved %v", back)
		}
		if hit := bogHit(s, who, w); hit != (aside == 0) {
			t.Errorf("a keeper %v aside: hit %v", aside, hit)
		}
	}
}

// The Elder Owlbear comes down in the middle of the Wing Gust's circle, as it
// hits, from any distance it starts from.
func TestTheWingGustLandsOnItsCircle(t *testing.T) {
	t.Parallel()
	for _, d := range []float64{1.6, 2.5, creature.WingGust.Range} {
		s, _, foe, w := bogStart(t, proto.ElderOwlbear, creature.WingGust, d)
		passTo(s, w.Start+w.WindUp)
		if off := flat(foe.pos, w.At); off > 0.01 {
			t.Errorf("from %v away it lands %v from the middle of its circle", d, off)
		}
	}
}

// The treant and the owlbear keep their whole width from the others.
func TestTheTreantAndTheOwlbearKeepTheirWidthApart(t *testing.T) {
	t.Parallel()
	for kind, want := range map[int]float64{proto.AmberTreant: 1.8, proto.ElderOwlbear: 1.9, proto.HollowScarecrow: apart} {
		s, _, foe := bogFoe(t, kind, 9)
		o := *foe
		o.id, o.kind, o.girth = foe.id+1, proto.LanternMyconid, foes[proto.LanternMyconid].girth
		o.pos[0] += 0.5
		s.spar.foes = append(s.spar.foes, &o)
		if got := flat(s.room(foe, foe.pos), o.pos); math.Abs(got-want) > 1e-9 {
			t.Errorf("kind %d keeps %v from a myconid, want %v", kind, got, want)
		}
	}
}
