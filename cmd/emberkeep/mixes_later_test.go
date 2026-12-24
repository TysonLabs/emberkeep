package main

import (
	"testing"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// A bell's ring is still seen as long as a spark may run round it, and goes
// when one does. A friend's ring stays.
func TestABellsRingIsSeenWhileItCounts(t *testing.T) {
	g, _ := partGame()
	bell := func(id, who int) proto.Spot {
		return proto.Spot{ID: id, Who: who, Family: progress.WardingBell, Skill: 1, At: g.player.Pos, Radius: 5, From: 100, Until: 100.3, Heal: true}
	}
	echo := bell(9, me)
	echo.Patch = true
	g.hear([]proto.Event{bell(7, me), bell(8, me+1), echo})
	rings := func(at float64) (n int) {
		for _, s := range g.volleyAt(at).spots {
			if s.mix == ringsOn {
				n++
			}
		}
		return n
	}
	still := combat.BuiltMixes().Of("ding_a_zap").Still
	if a, b := rings(100.1), rings(100.4); a != 0 || b != 2 {
		t.Errorf("%d rings while they ring and %d after, want 0 and 2", a, b)
	}
	g.hear([]proto.Event{proto.Mixed{Mix: "ding_a_zap", Who: me + 1, With: me, Pos: g.player.Pos, At: 101}})
	if n := rings(101); n != 1 {
		t.Errorf("%d rings after a spark ran round one, want 1", n)
	}
	if n := rings(100.4 + still); n != 0 {
		t.Errorf("%d rings when they no longer count", n)
	}
}

// The ghosts of a parade turn with the drummer they follow, and are no parry.
func TestAParadeFollowsItsDrummer(t *testing.T) {
	g, _ := partGame()
	g.turned = 1.2
	g.hear([]proto.Event{proto.Spot{ID: 7, Who: me, Family: progress.TwinDaggers, Skill: 3, Mix: "the_ghost_parade", At: [3]float64{1, 2, 3}, Radius: 0.8, Patch: true, Follow: me, From: 99, Until: 105}})
	v := g.volleyAt(100)
	if len(v.spots) != 1 || v.spots[0].at != g.player.Pos || v.spots[0].yaw != 1.2 || v.spots[0].parry {
		t.Errorf("%+v", v.spots)
	}
}

// Every mix of the game has a picture for -skill-fx, and one of those told as
// a Spot shows one.
func TestEveryLaterMixHasAPicture(t *testing.T) {
	for _, id := range []string{"bowling", "the-giant-snowball", "the-ghost-parade", "ding-a-zap", "little-thundercloud", "the-garden-fence", "tucked-in", "room-service"} {
		g, _ := partGame()
		at := func(d, right float64) [3]float64 {
			return [3]float64{g.player.Pos[0] + d, g.player.Pos[1], g.player.Pos[2] + right}
		}
		if !showMix(g, "mix-"+id, 100, at, at) {
			t.Fatalf("no picture of %s", id)
		}
		n, want, v := 0, 1, g.volleyAt(100)
		for _, s := range v.spots {
			if s.mix != "" {
				n++
			}
		}
		if id == "room-service" {
			want = 4 // lids
			for _, s := range v.shots {
				if s.mix != "" && s.mends {
					n++
				}
			}
		}
		if n != want {
			t.Errorf("%s: %d shapes", id, n)
		}
	}
}
