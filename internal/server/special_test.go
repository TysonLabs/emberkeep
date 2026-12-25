package server

import (
	"slices"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/creature"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// A creature for these tests alone, with a special beside its attack
// (#567): no creature built in has one yet.
const specialKind = 9001

var (
	plainBite = &creature.Attack{ID: 9001, Name: "Test Bite", Form: combat.Strip, Length: 4, Width: 1.5, Range: 5,
		WindUp: 0.7, OpenEnd: 0.8, RecoverEnd: 1, Harm: 3, Cooldown: 1}
	bigSlam = &creature.Attack{ID: 9002, Name: "Test Slam", Form: combat.Circle, Around: true, Radius: 3, Range: 3.5,
		WindUp: 1, OpenEnd: 1.2, RecoverEnd: 1.5, Harm: 7, Cooldown: 6}
)

func init() {
	manners[specialKind] = manner{attack: plainBite, speed: 3, special: bigSlam}
	foes[specialKind] = foes[proto.Sproutling]
}

// special leaves one of these creatures before a keeper who stands still, d
// blocks away.
func special(t *testing.T, d float64) (*Server, int, *thing) {
	t.Helper()
	s, who, foe := lone(t, 1, [3]float64{proto.SparX, groundsFloor, proto.SparZ})
	foe.kind, foe.girth, foe.since = specialKind, foes[specialKind].girth, s.now-sparCue
	s.Handle(who[0], proto.Moved{Pos: [3]float64{proto.SparX + d, groundsFloor, proto.SparZ}})
	return s, who[0], foe
}

// starts plays on and gives the wind-ups the creature starts.
func starts(s *Server, who int, foe *thing, seconds float64) (out []proto.WindUp) {
	for end := s.now + seconds; s.now < end; {
		s.players[who-1].health, foe.health = 1e6, 1e6
		s.Tick(0.05)
		for _, e := range s.Events(who) {
			if w, ok := e.(proto.WindUp); ok && w.ID == foe.id {
				out = append(out, w)
			}
		}
	}
	return out
}

func numbers(ws []proto.WindUp) (out []int) {
	for _, w := range ws {
		out = append(out, w.Attack)
	}
	return out
}

func TestASpecialComesAfterAnAttackAndWaitsForItsOwnCooldown(t *testing.T) {
	t.Parallel()
	s, who, foe := special(t, 3)
	ws := starts(s, who, foe, 40)
	got := numbers(ws)
	if len(got) < 10 || got[0] != plainBite.ID || got[1] != bigSlam.ID {
		t.Fatalf("it attacked %v; want its attack, then its special", got)
	}
	last := -1
	for i, w := range ws {
		if i > 0 {
			before := plainBite
			if ws[i-1].Attack == bigSlam.ID {
				before = bigSlam
			}
			// The same wait after either: the ordinary attack's.
			if gap := w.Start - ws[i-1].Start - before.RecoverEnd; gap < plainBite.Cooldown-1e-6 || gap > plainBite.Cooldown+0.11 {
				t.Errorf("attack %d started %.2f s after the recovery of %s, want %v", i, gap, before.Name, plainBite.Cooldown)
			}
		}
		if w.Attack != bigSlam.ID {
			continue
		}
		if last >= 0 {
			if i == last+1 {
				t.Errorf("two specials in a row: %v", got)
			}
			if gap := w.Start - ws[last].Start; gap < bigSlam.RecoverEnd+bigSlam.Cooldown-1e-6 {
				t.Errorf("a special %.2f s after the last one", gap)
			}
		}
		last = i
	}
	s2, who2, foe2 := special(t, 3)
	if again := numbers(starts(s2, who2, foe2, 40)); !slices.Equal(got, again) {
		t.Errorf("the same fight went %v and then %v", got, again)
	}
}

func TestASpecialIsNeverTwiceInARowEvenWithNoCooldown(t *testing.T) {
	t.Parallel()
	b := &brain{}
	m := manner{attack: plainBite, special: &creature.Attack{Range: 5}}
	if b.pickSpecial(m, 1, 10) != nil {
		t.Error("it opens with its special")
	}
	b.attacked = true
	if b.pickSpecial(m, 1, 10) != m.special || b.pickSpecial(m, 5.1, 10) != nil {
		t.Error("the special is not started in its own range, or is past it")
	}
	b.specialAt = 10.1
	if b.pickSpecial(m, 1, 10) != nil {
		t.Error("the special does not wait for its cooldown")
	}
}

func TestATargetOutOfTheSpecialsRangeGetsTheAttack(t *testing.T) {
	t.Parallel()
	s, who, foe := special(t, 4.5) // in the bite's range, not in the slam's
	manner := manners[specialKind]
	foe.brain.attacked = true
	p := s.players[who-1]
	d := flat(p.pos, foe.pos)
	if d <= manner.special.Range || foe.brain.pickSpecial(manner, d, s.now+99) != nil || foe.brain.pick(manner, d) != plainBite {
		t.Errorf("%.1f blocks off it does not pick its attack", d)
	}
}

func TestAnInterruptedSpecialIsUsedUpAndTheNextWaitIsTheUsualOne(t *testing.T) {
	t.Parallel()
	s, who, foe := special(t, 3)
	for foe.brain.attack != bigSlam {
		if s.now > 1e4 {
			t.Fatal("no special came")
		}
		starts(s, who, foe, 0.05)
	}
	began := foe.brain.start
	starts(s, who, foe, 0.2)
	at := s.now
	s.interrupt(foe, at)
	if foe.brain.attack != nil || foe.brain.ready != at+plainBite.Cooldown {
		t.Fatalf("the special went on, or the next attack waits %.2f s, want %v", foe.brain.ready-at, plainBite.Cooldown)
	}
	for _, w := range starts(s, who, foe, began+bigSlam.RecoverEnd+bigSlam.Cooldown-s.now-0.1) {
		if w.Attack == bigSlam.ID {
			t.Fatalf("a special again %.2f s after the broken one", w.Start-began)
		}
	}
}

// A special that is a burst round the creature hits round it, and tells its
// number, so an older message is enough.
func TestASpecialRoundTheCreatureIsToldWhereItStands(t *testing.T) {
	t.Parallel()
	s, who, foe := special(t, 3)
	for _, w := range starts(s, who, foe, 10) {
		if w.Attack != bigSlam.ID {
			continue
		}
		if w.At != foe.pos || w.Radius != bigSlam.Radius || w.WindUp != bigSlam.WindUp {
			t.Errorf("the special is told as %+v, with the creature at %v", w, foe.pos)
		}
		return
	}
	t.Fatal("no special came")
}
