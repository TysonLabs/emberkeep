package worldgen

import (
	"fmt"
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/keep"
	"github.com/TysonLabs/emberkeep/internal/quest"
)

// A keeper walks from the Hearthyard to every place in the Keep that an Odd
// Job (#471) sends them to: they stand within 2 blocks of it to each side,
// at about its height, with no jump. The hook on the kitchen's wall is only
// looked at.
func TestTheOddJobsPlacesAreWalkedTo(t *testing.T) {
	w := land()
	p := keep.MustShipped()
	s := three.keepSite()
	base, r := p.Base(), p.Crag.Radius
	x, z, ok := three.KeepLanding()
	if !ok {
		t.Fatal("the Keep has no landing")
	}
	stood := map[[3]int]bool{}
	walkable(w, standOn(w, int(x), int(z)), func(x, y, z int) bool {
		stood[[3]int{x - s.X, y - base, z - s.Z}] = true
		return false
	}, [3]int{s.X - r, base - 120, s.Z - r}, [3]int{s.X + r, base + 100, s.Z + 340})
	near := func(at [3]float64) bool {
		x, y, z := int(math.Floor(at[0])), int(math.Floor(at[1])), int(math.Floor(at[2]))
		for dx := -2; dx <= 2; dx++ {
			for dz := -2; dz <= 2; dz++ {
				for dy := -2; dy <= 1; dy++ {
					if stood[[3]int{x + dx, y + dy, z + dz}] {
						return true
					}
				}
			}
		}
		return false
	}
	places := 0
	for _, q := range quest.Written().Quests {
		if q.Chapter != "odd_jobs" {
			continue
		}
		check := func(what string, pl *quest.Place) {
			if pl == nil || pl.In != quest.InKeep || pl.At == nil {
				return
			}
			places++
			if !near(*pl.At) {
				t.Errorf("%s: %s: no keeper stands near %v", q.ID, what, *pl.At)
			}
		}
		for _, prop := range q.Props {
			for i := range prop.Spots {
				if prop.ID != "spoon_hook" {
					check(prop.Mark(i+1), &prop.Spots[i].Place)
				}
			}
		}
		for i := range q.Steps {
			st := &q.Steps[i]
			check(st.ID+"'s mark", st.Marker)
			var path []quest.Place
			switch {
			case st.Go != nil:
				path = []quest.Place{st.Go.To}
			case st.Carry != nil:
				path = []quest.Place{st.Carry.To}
			case st.Match != nil:
				for _, m := range st.Match.Pairs {
					path = append(path, m.To)
				}
			case st.Follow != nil:
				path = st.Follow.Path
			case st.Chase != nil:
				path = st.Chase.Path
			}
			for j := range path {
				check(fmt.Sprintf("%s, place %d", st.ID, j+1), &path[j])
			}
		}
	}
	if places < 40 {
		t.Errorf("only %d places were checked", places)
	}
}
