package main

import (
	"testing"

	"github.com/TysonLabs/emberkeep/internal/combat"
)

func TestAPressOfAWaitingSkillIsRefused(t *testing.T) {
	g := &game{}
	g.fight.Hold(combat.SwordAndShield)
	// A ready skill is aimed, and nothing is refused.
	g.tryAim(1)
	if _, aimed := g.fight.Aimed(); aimed != 1 || g.refused.slot != 0 {
		t.Fatalf("a ready slam: aimed %d, refused %d", aimed, g.refused.slot)
	}
	// Pressing it again puts it away, as before.
	g.tryAim(1)
	if _, aimed := g.fight.Aimed(); aimed != 0 {
		t.Fatalf("a second press left %d aimed", aimed)
	}
	// Used, it waits: a press now is refused and aims nothing.
	g.tryAim(1)
	if !g.attack() {
		t.Fatal("the slam could not be used")
	}
	if left, _ := g.fight.Waiting(1); left <= 0 {
		t.Fatal("the slam does not wait after use")
	}
	g.tryAim(1)
	if _, aimed := g.fight.Aimed(); aimed != 0 {
		t.Errorf("a waiting slam was aimed")
	}
	if g.refused.slot != 1 {
		t.Fatalf("the press was not refused")
	}
	// A slot with no skill refuses nothing.
	g.refused = refusal{}
	g.tryAim(len(combat.SwordAndShield.Skills) + 1)
	if g.refused.slot != 0 {
		t.Error("an empty slot was refused")
	}
}

func TestARefusalShakesTwiceAndFlashes(t *testing.T) {
	r := refusal{slot: 1}
	if !r.flashing(1) || r.flashing(2) {
		t.Error("the flash is on the wrong slot")
	}
	if r.shake(2) != 0 {
		t.Error("another slot shakes")
	}
	// Two times left and right in 200 ms: at a quarter of each it is 3 to
	// one side, at three quarters 3 to the other.
	for _, c := range []struct {
		at   float64
		want float32
	}{{0.025, 3}, {0.075, -3}, {0.125, 3}, {0.175, -3}} {
		r.age = c.at
		if got := r.shake(1); got < c.want-0.01 || got > c.want+0.01 {
			t.Errorf("at %v s the shake is %v, want %v", c.at, got, c.want)
		}
	}
	r.age = 0.16
	if r.flashing(1) {
		t.Error("still white after 150 ms")
	}
	r.pass(0.05)
	if r.slot != 0 || r.shake(1) != 0 {
		t.Error("the refusal did not end at 200 ms")
	}
}

func TestARefusalEndsWhileFlying(t *testing.T) {
	g := &game{flying: true, refused: refusal{slot: 1}}
	g.update(false, false, refuseShake)
	if g.refused.slot != 0 {
		t.Error("the refusal did not end while flying")
	}
}
