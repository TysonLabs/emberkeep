package server

import (
	"slices"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/proto"
)

// Each creature of the Bubbling Bog fights with both its attack and its
// special (#567), against a keeper who stands at swinging distance.
func TestEveryBogCreatureUsesBothItsAttacks(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name                  string
		kind, attack, special int
	}{
		{"Barf Blob", proto.BarfBlob, proto.BounceSplat, proto.BlobSpit},
		{"Bog Goblin Mage", proto.BogGoblinMage, proto.StaffBolt, proto.BogHex},
		{"Swamp Bear", proto.SwampBear, proto.ClawSwipe, proto.BogSlam},
		{"Barf Hound", proto.BarfHound, proto.TripleBite, proto.SlimeLob},
	} {
		s, who, foe := lone(t, 1, [3]float64{proto.SparX, groundsFloor, proto.SparZ})
		foe.kind, foe.girth, foe.since = c.kind, foes[c.kind].girth, s.now-sparCue
		s.Handle(who[0], proto.Moved{Pos: [3]float64{proto.SparX + 2.5, groundsFloor, proto.SparZ}})
		got := numbers(starts(s, who[0], foe, 40))
		if !slices.Contains(got, c.attack) || !slices.Contains(got, c.special) {
			t.Errorf("the %s made the attacks %v; want both %d and %d", c.name, got, c.attack, c.special)
		}
		for i := 1; i < len(got); i++ {
			if got[i] == c.special && got[i-1] == c.special {
				t.Errorf("the %s made its special twice in a row: %v", c.name, got)
			}
		}
	}
}
