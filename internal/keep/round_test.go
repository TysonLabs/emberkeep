package keep

import (
	"testing"

	"github.com/TysonLabs/emberkeep/internal/world"
)

// The far view's rounds stand for every block of the towers with cones
// that Stamp lays (docs/keep.md "The far view", K4): each block of a
// cone, a spike, a turret or a tower's stone over the tower's column is
// within a Round (InRound), and each round is in the plan's air or stone,
// not past it. Panels are on their towers' faces.
func TestTheRoundsStandForTheTowersWithCones(t *testing.T) {
	p := MustShipped()
	w := stamped(t, p)
	rounds := p.Rounds()
	in := InRound(rounds)
	base := p.Base()
	cones, missed, roofs := 0, 0, 0
	for _, tw := range p.Towers {
		if tw.Roof != RoofCone {
			continue
		}
		cones++
		reach := tw.Radius + 3
		for x := tw.At[0] - reach; x < tw.At[0]+reach; x++ {
			for z := tw.At[1] - reach; z < tw.At[1]+reach; z++ {
				for y := tw.Base + tw.Height; y < tw.Base+tw.Height+tw.RoofHeight+finial+1; y++ {
					b := w.At(middle+x, base+y, middle+z)
					if b != world.Slate && b != world.RoofTile && b != world.Iron {
						continue
					}
					roofs++
					if !in(x, y, z) {
						missed++
						if missed <= 5 {
							t.Errorf("the %s's %v at %d, %d, %d is in no round", tw.Name, b, x, y, z)
						}
					}
				}
			}
		}
	}
	if missed > 0 || roofs == 0 {
		t.Errorf("%d of %d roof blocks of %d towers with cones are in no round", missed, roofs, cones)
	}
	if got, want := len(rounds), 0; got == want {
		t.Fatal("the plan gives no rounds")
	}
	for _, q := range p.Panels() {
		if q.High <= q.Low || q.Wide <= 0 || q.Out[0]*q.Out[0]+q.Out[1]*q.Out[1] < 0.99 {
			t.Errorf("a panel %+v is not a face", q)
		}
	}
}
