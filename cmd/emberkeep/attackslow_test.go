package main

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/fluidity"
	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/progress"
)

// The attack slow (#339), as the game plays it: with each of the four
// weapons, the basic attack and each signature skill slow the walk while
// their clip plays, an aimed skill not yet fired does not, and the full
// speed comes back when the clip ends.
func TestAnAttackSlowsTheWalkWithEveryWeapon(t *testing.T) {
	share := fluidity.Tuned().Attack.MoveShare
	for _, fam := range progress.AllBuilt() {
		w := combat.Of(fam)
		for n := 0; n <= len(w.Skills); n++ {
			g := fighter()
			g.fight.Hold(w)
			g.mode = fighting
			g.tick(physics.Input{}) // on the ground
			g.progress.Character.Weapons[fam].Level = progress.MaxLevel
			self := n > 0 && w.Skills[n-1].Self
			if n > 0 && !self {
				if !g.fight.Aim(n) {
					t.Fatalf("%s skill %d: not aimed", w.Name, n)
				}
				if got := g.attackShare(); got != 0 {
					t.Errorf("%s skill %d aimed, not fired: share %v, want 0 (full speed)", w.Name, n, got)
				}
			}
			if self {
				g.progress.Character.Loadout[fam] = [progress.BarSlots]uint8{uint8(w.Skills[n-1].Level)} // on the bar, for its key: a fifth is not by itself
				g.tryAim(n)                                                                              // a self skill's key uses it at once (#371)
			} else if !g.attack() {
				t.Fatalf("%s skill %d: the attack did not start", w.Name, n)
			}
			if g.blow != n {
				t.Fatalf("%s skill %d: the attack did not start", w.Name, n)
			}
			if g.draw.on {
				g.drawWork(false, 0) // a tap: the Bow's arrow is let go (#341)
			}
			want := share
			if n > 0 && w.Skills[n-1].Held != nil {
				want = w.Skills[n-1].Held.Walk // a held skill has its own (#469)
			}
			if got := g.attackShare(); got != want {
				t.Errorf("%s skill %d attacking: share %v, want %v", w.Name, n, got, want)
			}
			act, _, _, _ := g.anim.Acting()
			g.pass(act.Length() + 0.05)
			if now, _, _, _ := g.anim.Acting(); now != nil {
				t.Fatalf("%s skill %d: the clip %s still plays after its length", w.Name, n, now.Name)
			}
			if got := g.attackShare(); got != 0 {
				t.Errorf("%s skill %d after the clip: share %v, want 0 (full speed)", w.Name, n, got)
			}
		}
	}
}

// Dodge (Shift) during an attack rolls at full speed (#339): the roll
// takes the attack over, and the slow stops at the tick the roll starts.
func TestADodgeDuringAnAttackRollsAtFullSpeed(t *testing.T) {
	g := fighter()
	g.mode = fighting
	g.tick(physics.Input{})
	if !g.attack() {
		t.Fatal("the attack did not start")
	}
	walk := func(roll bool) physics.Input {
		return physics.Input{Forward: 1, Roll: roll, AttackShare: g.attackShare()}
	}
	for i := 0; i < 10; i++ {
		g.tick(walk(false))
	}
	slowed := math.Hypot(g.player.Vel[0], g.player.Vel[2])
	if !(slowed > 0 && slowed < 9*0.6) {
		t.Fatalf("walking while attacking: speed %v, want under 60%% of the walk", slowed)
	}
	g.tick(walk(true))
	if g.player.Rolling() == 0 {
		t.Fatal("the roll did not start")
	}
	if got := g.attackShare(); got != 0 {
		t.Errorf("rolling: share %v, want 0 (full speed)", got)
	}
	fastest := 0.0
	for i := 0; i < 20; i++ {
		g.tick(walk(false))
		fastest = math.Max(fastest, math.Hypot(g.player.Vel[0], g.player.Vel[2]))
	}
	if !(fastest > 16) {
		t.Errorf("the roll's fastest speed %v, want a full-speed roll (19)", fastest)
	}
}
