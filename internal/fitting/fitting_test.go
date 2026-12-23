package fitting

import (
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/world"
)

func shippedT(t *testing.T) *Catalogue {
	t.Helper()
	c, err := Shipped()
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestTheShippedCatalogueReads(t *testing.T) {
	c := shippedT(t)
	mounts := map[Mount]int{}
	for i := range c.All() {
		s := &c.All()[i]
		mounts[s.Mount]++
		if c.Spec(s.ID) != s {
			t.Errorf("%s is not found by its ID", s.Piece)
		}
	}
	if mounts[Floor] == 0 || mounts[Wall] == 0 || mounts[Ceiling] == 0 || c.Spec(world.FittingEnd-1) != nil {
		t.Errorf("mounts %v", mounts)
	}
}

func TestAWrongCatalogueIsRefused(t *testing.T) {
	const good = `{"$schema_version": 1, "fittings": [{"id": 1, "piece": "a", "name": "A", "group": "G", "mount": "wall"}]}`
	piece := func(string) ([]byte, error) { return []byte(`{"size": [4, 4, 4], "anchor": [0, 0, 0]}`), nil }
	if _, err := Read([]byte(good), piece); err != nil {
		t.Fatal(err)
	}
	for _, r := range [][2]string{
		{`"id": 1`, `"id": 0`}, {`"id": 1`, `"id": 4000`}, {`"id": 1`, `"id": 3000`}, {`"wall"`, `"roof"`}, {`"A"`, `""`},
		{`"wall"}`, `"wall"}, {"id": 1, "piece": "b", "name": "B", "group": "G", "mount": "wall"}`},
	} {
		if _, err := Read([]byte(strings.Replace(good, r[0], r[1], 1)), piece); err == nil {
			t.Errorf("with %s it was read", r[1])
		}
	}
	if _, err := Read([]byte(good), func(string) ([]byte, error) { return []byte(`{"size": [65, 4, 4], "anchor": [0, 0, 0]}`), nil }); err == nil {
		t.Error("a piece that is too large was read")
	}
}

// Every kind, seated on every face it goes on, touches the surface and does
// not go into it; its middle is within a step of the aimed place.
func TestAFittingIsSeatedFlush(t *testing.T) {
	c := shippedT(t)
	faces := [][3]int{{1, 0, 0}, {-1, 0, 0}, {0, 1, 0}, {0, -1, 0}, {0, 0, 1}, {0, 0, -1}}
	aim := [3]int{1003, 517, 640}
	for i := range c.All() {
		s := &c.All()[i]
		for _, face := range faces {
			for turn := range uint8(4) {
				for _, step := range []int{Snap, Fine} {
					home, f, ok := s.Seat(aim, face, turn, turn == 1, step)
					want := s.Mount == Floor && face[1] == 1 || s.Mount == Ceiling && face[1] == -1 || s.Mount == Wall && face[1] == 0
					if ok != want {
						t.Fatalf("%s on %v: %v", s.Piece, face, ok)
					}
					if !ok {
						continue
					}
					if !f.OK() {
						t.Fatalf("%s: %+v is not a fitting", s.Piece, f)
					}
					lo, hi := s.Box(home, f)
					for a := range face {
						switch {
						case face[a] > 0 && lo[a] != aim[a], face[a] < 0 && hi[a] != aim[a]+1:
							t.Errorf("%s on %v: not flush: %v to %v, aimed at %v", s.Piece, face, lo, hi, aim)
						case face[a] == 0 && (2*aim[a]+1 < lo[a]+hi[a]-step-2 || 2*aim[a]+1 > lo[a]+hi[a]+step+2):
							t.Errorf("%s on %v: %v to %v is not about %v", s.Piece, face, lo, hi, aim)
						}
					}
				}
			}
		}
	}
}

func TestPickFindsTheNearestFitting(t *testing.T) {
	c := shippedT(t)
	w := new(world.World)
	barrel := c.Spec(7)
	var homes [][3]int
	for _, z := range []int{10, 14} {
		home, f, _ := barrel.Seat([3]int{160, 160, z * 16}, [3]int{0, 1, 0}, 0, false, Snap)
		if !w.AddFitting(home[0], home[1], home[2], f) {
			t.Fatal("not added")
		}
		homes = append(homes, home)
	}
	from := [3]float64{10, 10.5, 6}
	home, _, far, ok := c.Pick(w, from, [3]float64{0, 0, 2}, 12)
	if !ok || home != homes[0] || far < 3 || far > 4 {
		t.Errorf("met %v at %.2f, %v", home, far, ok)
	}
	if home, _, _, ok = c.Pick(w, [3]float64{10, 10.5, 18}, [3]float64{0, 0, -1}, 12); !ok || home != homes[1] {
		t.Error("from the other side it is not the other one")
	}
	if _, _, _, ok = c.Pick(w, from, [3]float64{0, 1, 0}, 12); ok {
		t.Error("a line that misses met one")
	}
	if _, _, _, ok = c.Pick(w, from, [3]float64{0, 0, 1}, 2); ok {
		t.Error("one out of reach was met")
	}
}
