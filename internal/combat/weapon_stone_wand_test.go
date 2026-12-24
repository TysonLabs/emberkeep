package combat

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/progress"
)

// The wand's own parts refuse numbers that would break a fight.
func TestStoneWandPartsAreChecked(t *testing.T) {
	stairs := WandSteps{Count: 6, Length: 8, Width: 1.5, High: 3, Seconds: 6}
	steep, forever, dropsUnder := stairs, stairs, WandSteps{Width: 1.5, Seconds: 6, Follow: true, Lasts: 3, Drop: 10}
	steep.High = 9
	forever.Seconds = 60
	tower := WandTower{Ahead: 2, Length: 8, Width: 3, Builds: 0.6, Stands: 4, Falls: 0.5, Towers: 1}
	row, long := tower, tower
	row.Towers = 3
	long.Length = 40
	for name, p := range map[string]Part{
		"a throw too far":             WandCatapult{Blocks: 99, Up: 2, Seconds: 0.7, After: 0.3},
		"shots across the world":      WandLookout{Further: 9},
		"a flop with no harm":         WandFlop{Length: 2},
		"steps too steep":             steep,
		"steps for ever":              forever,
		"stones that drop underfoot":  dropsUnder,
		"a stone that lasts too long": WandSteps{Width: 1.5, Seconds: 6, Follow: true, Lasts: 30},
		"no teeth":                    WandTeeth{Stands: 1},
		"a row that falls at once":    row,
		"a tower too long":            long,
		"not a number":                WandTeeth{Count: 5, Stands: math.NaN()},
	} {
		if p.(interface{ Check(string) error }).Check("x") == nil {
			t.Errorf("%s: %+v is let through", name, p)
		}
	}
}

// The ground a tower and the steps show is where they come: no other skill
// has any, and neither has the second press.
func TestWandGroundIsWhereItFalls(t *testing.T) {
	w := Of(progress.StoneWand)
	at := [3]float64{10, 4, 20}
	tower := w.Pick(5)
	a, ok := WandGround(tower, at, math.Pi/2)
	if want := [3]float64{10, 4, 22}; !ok || math.Abs(a.At[0]-want[0]) > 1e-9 || a.At[1] != 4 || math.Abs(a.At[2]-want[2]) > 1e-9 || a.Length != 8 || a.Width != 4 {
		t.Errorf("the tower falls on %+v, %v", a, ok)
	}
	if tower.Again == nil {
		t.Fatal("nothing pulls the brick")
	}
	if _, ok := WandGround(tower.Again.Skill, at, 0); ok {
		t.Error("the pull shows ground of its own")
	}
	if a, ok := WandGround(w.Pick(3), at, 0); !ok || a.At != at || a.Length != 8 {
		t.Errorf("the steps are on %+v, %v", a, ok)
	}
	if _, ok := WandGround(w.Pick(1), at, 0); ok {
		t.Error("a pillar has ground of its own already")
	}
}
