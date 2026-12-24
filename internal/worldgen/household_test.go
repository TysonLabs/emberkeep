package worldgen

import (
	"fmt"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/keep"
	"github.com/TysonLabs/emberkeep/internal/quest"
)

// parade is where the parade ground's lowest corner is in the Barracks Ward
// that the scene is a copy of (docs/quests/household.md).
var parade = [3]float64{130, 0, -78}

// Every place in the Keep that the household's quests (#470) name is
// reached on foot from the Hearthyard, with one-block steps and no jump;
// every hidden room they name is one; and every giant's brazier stands
// outside the wards, as nobody talks where a creature walks.
func TestTheHouseholdsPlacesAreWalkedTo(t *testing.T) {
	w, p, s := land(), keep.MustShipped(), three.keepSite()
	base, r := p.Base(), p.Crag.Radius
	rooms := map[string]bool{}
	for _, room := range three.KeepSecrets().Rooms {
		rooms[room.ID] = true
		for _, c := range room.Door {
			old := w.At(c.X, c.Y, c.Z)
			w.Set(c.X, c.Y, c.Z, 0)
			t.Cleanup(func() { w.Set(c.X, c.Y, c.Z, old) })
		}
	}
	lx, lz, ok := three.KeepLanding()
	if !ok {
		t.Fatal("the Keep has no landing")
	}
	reached := map[[3]int]bool{}
	walkable(w, standOn(w, int(lx), int(lz)), func(x, y, z int) bool {
		reached[[3]int{x - s.X, y - base, z - s.Z}] = true
		return false
	}, [3]int{s.X - r, base - 2, s.Z - r}, [3]int{s.X + r, base + 72, s.Z + r})
	stands := func(at [3]float64, by int) bool {
		for x := -by; x <= by; x++ {
			for z := -by; z <= by; z++ {
				if reached[[3]int{int(at[0]) + x, int(at[1]), int(at[2]) + z}] {
					return true
				}
			}
		}
		return false
	}
	wards, err := keep.ShippedWards()
	if err != nil {
		t.Fatal(err)
	}

	for _, id := range []string{"slightly_overdue", "until_a_spoon", "nobody_said_stop", "hide_and_seek", "forgotten_song"} {
		q := quest.Written().Quest(id)
		if q == nil {
			t.Fatalf("there is no quest %s", id)
		}
		check := func(what string, pl quest.Place, by int) {
			switch {
			case pl.In == quest.InKeep && pl.ID != "":
				if !rooms[pl.ID] {
					t.Errorf("%s: %s: there is no room %q", id, what, pl.ID)
				}
			case pl.In == quest.InKeep:
				if !stands(*pl.At, by) {
					t.Errorf("%s: %s: no way to %v", id, what, *pl.At)
				}
			case pl.In == quest.InScene && id == "nobody_said_stop" && what != "passed_note_1" && what != "ink_pot_1": // those are on the table in the hall
				at := [3]float64{parade[0] + pl.At[0], parade[1] + pl.At[1], parade[2] + pl.At[2]}
				if !stands(at, by) {
					t.Errorf("%s: %s: no way to %v in the Barracks Ward", id, what, at)
				}
			}
		}
		for _, prop := range q.Props {
			by := 0
			if prop.ID == "gold_key" {
				by = 1 // it lies on a stone
			}
			for i, spot := range prop.Spots {
				check(prop.Mark(i+1), spot.Place, by)
			}
			if prop.ID != "cold_brazier" {
				continue
			}
			at := *prop.Spots[0].Place.At
			for _, ward := range wards.Wards {
				if int(at[1]) >= ward.Y[0] && int(at[1]) <= ward.Y[1] && keep.Inside(ward.Points, at[0]+0.5, at[2]+0.5) {
					t.Errorf("%s: the brazier at %v is in the %s", id, at, ward.Name)
				}
			}
		}
		for _, st := range q.Steps {
			var places []quest.Place
			if st.Marker != nil {
				places = append(places, *st.Marker)
			}
			switch {
			case st.Go != nil:
				places = append(places, st.Go.To)
			case st.Carry != nil:
				places = append(places, st.Carry.To)
			case st.Match != nil:
				for _, pair := range st.Match.Pairs {
					places = append(places, pair.To)
				}
			case st.Defeat != nil:
				places = append(places, st.Defeat.At)
			case st.Chase != nil:
				places = append(places, st.Chase.Path...)
			}
			for i, pl := range places {
				check(fmt.Sprintf("step %s, place %d", st.ID, i+1), pl, 0)
			}
		}
	}
}
