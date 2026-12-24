package main

import (
	"testing"

	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// Aftershock's second slam throws up the ground when it lands, once, and not
// before; and one that landed before the player came throws nothing.
func TestASecondSlamThrowsTheGroundOnce(t *testing.T) {
	for _, late := range []float64{0, 5} {
		g := fighter()
		setNow(g, 100)
		now := g.sclock.server(g.now())
		at := g.player.Pos
		g.spots = []proto.Spot{{ID: 4, Who: 2, Family: progress.SwordShield, Skill: 1, Twist: spotShown(progress.SwordShield, "aftershock"),
			At: at, Length: 3, Width: 3, Patch: true, From: now - late, Until: now - late + 0.5 + aroundFlash}}
		g.secondSlams(now)
		g.secondSlams(now + 0.45)
		if n := pieces(g); n != 0 {
			t.Fatalf("%d pieces fly before it lands", n)
		}
		g.secondSlams(now + 0.51)
		n := pieces(g)
		if (n > 0) != (late == 0) {
			t.Errorf("%d pieces fly when it lands, told %v s late", n, late)
		}
		g.secondSlams(now + 0.52)
		if m := pieces(g); m != n {
			t.Errorf("it lands twice: %d pieces, then %d", n, m)
		}
	}
}
