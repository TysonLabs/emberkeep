package creature_test

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/combos"
	"github.com/TysonLabs/emberkeep/internal/creature"
	"github.com/TysonLabs/emberkeep/internal/rig"
)

// kindOf gives a boss's kind.
func kindOf(t *testing.T, id string) *creature.Kind {
	t.Helper()
	for _, k := range creature.Kinds {
		if k.Folder == id {
			return k
		}
	}
	t.Fatalf("there is no creature %s", id)
	return nil
}

// Every blow of every boss's moves: its clip never runs back, is at its hit as
// the server hits, holds a delayed blow raised for all its delay and a spent
// one for all its rest, and SinceAt undoes ClipAt while it moves.
func TestAMovesClipKeepsItsBlowsTimes(t *testing.T) {
	t.Parallel()
	for _, b := range combos.Built().Bosses {
		k := kindOf(t, b.Creature)
		for _, m := range append(append([]combos.Move{}, b.Whole...), b.Half...) {
			for i, s := range m.Steps {
				a := s.Blow()
				w := creature.Timing{Attack: a, Shift: s.Delay}
				if i == len(m.Steps)-1 {
					w.Rest = m.Rest - (a.RecoverEnd - a.WindUp)
				}
				ka, _ := k.Played(a)
				hit := ka.WindUp
				if a.ClipHit > 0 {
					hit = a.ClipHit
				}
				if got := k.ClipAt(w, a.WindUp+w.Shift); math.Abs(got-hit) > 1e-9 {
					t.Errorf("%s: %s is at %v of its clip as it hits, want %v", k.Name, a.Name, got, hit)
				}
				was, still := math.Inf(-1), 0.0
				const dt = 1.0 / 240
				for at := 0.0; at < w.End(); at += dt {
					now := k.ClipAt(w, at)
					if now < was-1e-9 {
						t.Fatalf("%s: %s runs back at %v s", k.Name, a.Name, at)
					}
					if now-was < 1e-9 {
						still += dt
					} else if back := k.SinceAt(w, now); a.Lob == 0 && math.Abs(back-at) > dt+w.Rest*1e-9 && at > dt {
						t.Fatalf("%s: %s at %v s is told as %v", k.Name, a.Name, at, back)
					}
					was = now
				}
				if want := s.Delay + w.Rest; a.Lob == 0 && math.Abs(still-want) > 3*dt {
					t.Errorf("%s: %s stands still for %v s, want %v", k.Name, a.Name, still, want)
				}
			}
		}
	}
}

// A boss goes from each blow of a combo into the next without a jump: in one
// frame no bone turns or moves further than it does within its own clips.
func TestABossDoesNotSnapBetweenBlows(t *testing.T) {
	t.Parallel()
	const dt = 1.0 / 60
	for _, b := range combos.Built().Bosses {
		k := kindOf(t, b.Creature)
		a := creature.Animator{Kind: k, Eases: true}
		var was, now [][3]float64
		within, joint := 0.0, 0.0
		for _, m := range append(append([]combos.Move{}, b.Whole...), b.Half...) {
			for i, s := range m.Steps {
				w := creature.Timing{Attack: s.Blow(), Shift: s.Delay}
				end := s.Blow().WindUp + s.Delay
				if i < len(m.Steps)-1 {
					end += m.Steps[i+1].After
				} else {
					end += m.Rest
				}
				for at := 0.0; at < end; at += dt {
					a.Advance(creature.Input{}, dt)
					a.PlayAttackAt(w.Attack, k.ClipAt(w, at), 3)
					st, lift := a.Stance(nil)
					now = now[:0]
					for _, bone := range k.Rig.Place(st, rig.Shift(0, lift, 0), nil) {
						now = append(now, bone.Origin(), bone.Apply([3]float64{1, 0, 0}))
					}
					for j := range was {
						far := math.Hypot(math.Hypot(now[j][0]-was[j][0], now[j][1]-was[j][1]), now[j][2]-was[j][2])
						if at < 0.13 { // the fade
							joint = max(joint, far)
						} else {
							within = max(within, far)
						}
					}
					was = append(was[:0], now...)
				}
			}
		}
		if joint > within {
			t.Errorf("%s: a bone jumps %.2f blocks between two blows, and %.2f within them", k.Name, joint, within)
		}
	}
}
