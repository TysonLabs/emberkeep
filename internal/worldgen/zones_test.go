package worldgen

import (
	"slices"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/hexgrid"
)

// A world with the land of all five zones says so, and the same land is made
// from what it says. No zone may lie on another's hexagons.
func TestAWorldKeepsTheLandOfEveryZone(t *testing.T) {
	want := FreshOld(7, 1).
		WithMeadow(hexgrid.Hex{Q: 1, R: 3}, hexgrid.Hex{Q: 2, R: 2}).
		WithCrags(hexgrid.Hex{Q: 4, R: -2}, hexgrid.Hex{Q: 4, R: -3}, hexgrid.Hex{Q: 5, R: -3}).
		WithAmberwood(hexgrid.Hex{Q: -5, R: 0}, hexgrid.Hex{Q: -5, R: 1}).
		WithMountain(hexgrid.Hex{Q: 0, R: -5})
	all := want.Zones()
	var ids []string
	for _, z := range all {
		ids = append(ids, z.ID)
	}
	if !slices.Equal(ids, []string{"bubbling_bog", "mossy_meadowlands", "goblin_crags", "whispering_amberwood", "dragons_mountain_keep"}) {
		t.Fatalf("the land says it has %v", ids)
	}
	got, err := New(7, 1).WithZones(all)
	if err != nil || got != want {
		t.Errorf("the land made from its zones is %+v, %v", got, err)
	}
	for i := range all {
		for j := range all {
			if i == j {
				continue
			}
			clash := slices.Clone(all)
			clash[j].Hexes = all[i].Hexes
			if _, err := New(7, 1).WithZones(clash); err == nil {
				t.Errorf("%s may lie on %s", ids[j], ids[i])
			}
		}
	}
}
