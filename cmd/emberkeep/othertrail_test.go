package main

import (
	"testing"

	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// Another keeper's swing lays its blade trail by the family in their hand,
// not the player's (#356): Bob swings the Sword & Shield while the player
// holds the Bow, and the other way round.
func TestOthersSwingByTheirOwnWeapon(t *testing.T) {
	for _, tc := range []struct {
		name       string
		mine, bobs progress.Family
		trail      bool
	}{
		{"sword keeper, player with a bow", progress.Bow, progress.SwordShield, true},
		{"bow keeper, player with a sword", progress.SwordShield, progress.Bow, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g, _ := comboGame(t)
			old := me
			me = 1
			defer func() { me = old }()
			g.wield(tc.mine)
			at := [3]float64{ownX + 3, 11, ownZ}
			g.hear([]proto.Event{proto.Player{Who: 2, Name: "Bob", Pos: at}})
			g.hear([]proto.Event{proto.Wielded{Who: 2, Family: tc.bobs}, proto.Stanced{Who: 2, Fighting: true},
				proto.Blow{Who: 2, Family: tc.bobs}})
			bob := g.others[2]
			if bob == nil {
				t.Fatal("no Bob")
			}
			most := 0
			for range 40 {
				g.crowd(1.0 / 60)
				most = max(most, bob.trail.Pieces())
			}
			if got := most > 0; got != tc.trail {
				t.Errorf("Bob's trail: %d pieces at most, want a trail %v", most, tc.trail)
			}
		})
	}
}
