package keep

import (
	"bytes"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/data"
	"github.com/TysonLabs/emberkeep/internal/dungeon"
)

func TestTheShippedWardsRead(t *testing.T) {
	w, err := ShippedWards()
	if err != nil {
		t.Fatal(err)
	}
	if len(w.Wards) < 4 || w.MostAwake != 40 || w.MostInWard != 10 {
		t.Errorf("the shipped wards.json has %d wards, caps %d and %d", len(w.Wards), w.MostAwake, w.MostInWard)
	}
	// docs/keep.md: the higher a keeper goes the harder; the Hearthyard
	// has no creatures.
	lowest, highest := 99, 0
	for _, wd := range w.Wards {
		lowest, highest = min(lowest, wd.Levels[0]), max(highest, wd.Levels[1])
	}
	if lowest != 1 || highest != dungeon.MaxLevel {
		t.Errorf("the wards' levels go from %d to %d, want 1 to %d", lowest, highest, dungeon.MaxLevel)
	}
}

// A ward's creatures without levels of their own are spread over its
// levels, lowest first, and each has its own spawn point.
func TestAWardsSlotsSpreadItsLevels(t *testing.T) {
	w := Ward{
		Levels:    [2]int{1, 3},
		Creatures: []Creature{{Kind: dungeon.Sproutling, Count: 4}, {Kind: dungeon.Bloomwarden, Count: 2, Level: 3, Loot: dungeon.LootStrong}},
		Spawns:    [][2]float64{{0, 0}, {1, 0}, {2, 0}, {3, 0}, {4, 0}, {5, 0}},
	}
	var levels []int
	for i, s := range w.Slots() {
		levels = append(levels, s.Level)
		if s.At != w.Spawns[i] {
			t.Errorf("slot %d comes out at %v, its spawn point is %v", i, s.At, w.Spawns[i])
		}
		if want := map[bool]string{true: dungeon.LootEnemy, false: dungeon.LootStrong}[i < 4]; s.Loot != want {
			t.Errorf("slot %d drops %q, want %q", i, s.Loot, want)
		}
	}
	if want := []int{1, 1, 2, 2, 3, 3}; !slicesEqual(levels, want) {
		t.Errorf("levels %v, want %v", levels, want)
	}
}

func slicesEqual(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// The reader refuses what would put a creature somewhere wrong: a kind no
// dungeon has, a spawn point out of its ward or by the Hearthyard, too
// many creatures, wards that overlap each other or the Hearthyard.
func TestWardsRefuseBadPlaces(t *testing.T) {
	good, err := data.Keep.ReadFile(WardsFile)
	if err != nil {
		t.Fatal(err)
	}
	p, tier := MustShipped(), dungeon.Built()
	if _, err := ReadWards(WardsFile, good, p, tier); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ old, new, want string }{
		{`{"kind": "sproutling", "count": 4}`, `{"kind": "dragon", "count": 4}`, `"dragon" is no enemy`},
		{`{"kind": "sproutling", "count": 4}`, `{"kind": "sproutling", "count": 14}`, `creatures, from 1 to most_in_ward`},
		{`"spawns": [[-168, -42]`, `"spawns": [[-168, 42]`, `outside the ward`},
		{`"most_awake": 40`, `"most_awake": 80`, `most_awake`},
		{`"levels": [1, 3]`, `"levels": [3, 1]`, `levels`},
		{`"points": [[-206, -6], [-130, -2]`, `"points": [[-206, 30], [-130, 30]`, `overlaps the hearthyard`},
		{`"name": "Barracks Ward",
      "points": [[206, -6]`, `"name": "Barracks Ward",
      "points": [[-206, -6]`, `overlaps wards[0]`},
	} {
		bad := bytes.Replace(good, []byte(c.old), []byte(c.new), 1)
		if bytes.Equal(bad, good) {
			t.Fatalf("%q is not in the shipped file", c.old)
		}
		_, err := ReadWards(WardsFile, bad, p, tier)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("with %s: %v, want an error with %q", c.new, err, c.want)
		}
	}
}

// Spawn coordinates name columns, and the creature stands in the
// column's middle. A column whose named corner is barely inside is not a
// valid spawn when its middle is outside the ward.
func TestWardsRefuseASpawnWhoseColumnCentreIsOutside(t *testing.T) {
	good, err := data.Keep.ReadFile(WardsFile)
	if err != nil {
		t.Fatal(err)
	}
	bad := bytes.Replace(good, []byte(`"spawns": [[-168, -42]`), []byte(`"spawns": [[-148, -65]`), 1)
	_, err = ReadWards(WardsFile, bad, MustShipped(), dungeon.Built())
	if err == nil || !strings.Contains(err.Error(), "outside the ward") {
		t.Errorf("spawn column centred outside the ward: %v, want an outside-the-ward error", err)
	}
}

func TestInsideAndReach(t *testing.T) {
	sq := [][2]float64{{0, 0}, {10, 0}, {10, 10}, {0, 10}}
	if !Inside(sq, 5, 5) || Inside(sq, 11, 5) || Inside(sq, -1, -1) {
		t.Error("Inside is wrong for a square")
	}
	if Reach(sq, 5, 5) != 0 || Reach(sq, 13, 5) != 3 || Reach(sq, 13, 14) != 5 {
		t.Errorf("Reach: %v %v %v", Reach(sq, 5, 5), Reach(sq, 13, 5), Reach(sq, 13, 14))
	}
	a := Area{Points: sq, Y: [2]int{0, 4}}
	b := Area{Points: [][2]float64{{9, 9}, {20, 9}, {20, 20}}, Y: [2]int{4, 8}}
	if !Overlap(a, b) {
		t.Error("two areas sharing a corner and a floor do not overlap")
	}
	b.Y = [2]int{5, 8}
	if Overlap(a, b) {
		t.Error("two areas at different floors overlap")
	}
}

// Outlines are data coordinates, not a block occupancy grid: even a
// narrow overlap or a shared edge makes two wards touch and is refused.
func TestOverlapFindsNarrowAndTouchingAreas(t *testing.T) {
	area := func(points ...[2]float64) Area { return Area{Points: points, Y: [2]int{0, 1}} }
	a := area([2]float64{0.1, 0.1}, [2]float64{0.4, 0.1}, [2]float64{0.4, 0.4}, [2]float64{0.1, 0.4})
	b := area([2]float64{0.2, 0.2}, [2]float64{0.5, 0.2}, [2]float64{0.5, 0.5}, [2]float64{0.2, 0.5})
	if !Overlap(a, b) {
		t.Error("two narrow overlapping outlines do not overlap")
	}
	c := area([2]float64{0.4, 0.1}, [2]float64{0.7, 0.1}, [2]float64{0.7, 0.4}, [2]float64{0.4, 0.4})
	if !Overlap(a, c) {
		t.Error("two outlines sharing an edge do not overlap")
	}
}
