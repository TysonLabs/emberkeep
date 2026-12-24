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
	c, w := shippedT(t), new(world.World)
	faces := [][3]int{{1, 0, 0}, {-1, 0, 0}, {0, 1, 0}, {0, -1, 0}, {0, 0, 1}, {0, 0, -1}}
	aim := [3]int{1003, 517, 640}
	for i := range c.All() {
		s := &c.All()[i]
		for _, face := range faces {
			for turn := range uint8(4) {
				home, f, ok := s.Seat(w, aim, face, turn, turn == 1)
				want := (s.Mount == Floor || s.Mount == Doorway) && face[1] == 1 || s.Mount == Ceiling && face[1] == -1 || s.Mount == Wall && face[1] == 0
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
					case face[a] == 0 && (2*aim[a]+1 < lo[a]+hi[a]-Snap-2 || 2*aim[a]+1 > lo[a]+hi[a]+Snap+2):
						t.Errorf("%s on %v: %v to %v is not about %v", s.Piece, face, lo, hi, aim)
					}
				}
			}
		}
	}
}

// blocked says whether a seated fitting is partly in small cubes, and
// whether its anchor is.
func blocked(w *world.World, s *Spec, home [3]int, f world.Fitting) (in, stuck bool) {
	lo, hi := s.Box(home, f)
	return !isClear(w, lo, [3]int{hi[0] - lo[0], hi[1] - lo[1], hi[2] - lo[2]}),
		w.HasPiece(home[0], home[1], home[2], int(f.At[0])/2, int(f.At[1])/2, int(f.At[2])/2)
}

// room is a stone room from block 40 up to 50 on x and z and 40 to 46 up,
// with walls a block thick.
func room() *world.World {
	w := new(world.World)
	for y := 39; y <= 46; y++ {
		for z := 39; z <= 50; z++ {
			for x := 39; x <= 50; x++ {
				if y == 39 || y == 46 || x == 39 || x == 50 || z == 39 || z == 50 {
					w.Set(x, y, z, world.Stone)
				}
			}
		}
	}
	return w
}

// Wherever a player points at the floor of a doorway 2 blocks wide, a door
// is one and the same door between the posts, clear of the wall.
func TestADoorGoesInTheMiddleOfItsDoorway(t *testing.T) {
	c, w := shippedT(t), room()
	for y := 40; y < 44; y++ {
		w.Set(44, y, 50, world.Air)
		w.Set(45, y, 50, world.Air)
	}
	doors := 0
	for i := range c.All() {
		s := &c.All()[i]
		if s.Mount != Doorway {
			continue
		}
		doors++
		for _, turn := range []uint8{0, 2} {
			for dz := range world.Voxels {
				at := map[int]bool{}
				for dx := range 2 * world.Voxels {
					home, f, ok := s.Seat(w, [3]int{44*16 + dx, 40 * 16, 50*16 + dz}, [3]int{0, 1, 0}, turn, false)
					if in, stuck := blocked(w, s, home, f); !ok || in || stuck {
						t.Fatalf("%s, turn %d, aimed at %d, %d: it is in the wall, its anchor too: %v", s.Name, turn, dx, dz, stuck)
					}
					lo, _ := s.Box(home, f)
					at[lo[0]] = true
				}
				if len(at) != 1 {
					t.Errorf("%s, turn %d, %d deep: it stands in %d places across the opening, want one", s.Name, turn, dz, len(at))
				}
			}
		}
	}
	if doors == 0 {
		t.Error("the catalogue has no door")
	}
}

// Pointed at any place of the floor, a wall or the ceiling near a corner of a
// room, no fitting goes into a wall. A wall just above the floor is such a
// place.
func TestAFittingSlidesClearOfACorner(t *testing.T) {
	c, w := shippedT(t), room()
	const lo, top = 40 * world.Voxels, 46*world.Voxels - 1
	for i := range c.All() {
		s := &c.All()[i]
		for a := 0; a < 3*world.Voxels; a += 5 {
			for b := 0; b < 3*world.Voxels; b += 5 {
				aim, face := [3]int{lo + a, lo, lo + b}, [3]int{0, 1, 0}
				switch s.Mount {
				case Wall:
					aim, face = [3]int{lo + a, lo + b, lo}, [3]int{0, 0, 1}
				case Ceiling:
					aim[1], face[1] = top, -1
				}
				for turn := range uint8(4) {
					home, f, ok := s.Seat(w, aim, face, turn, false)
					if in, stuck := blocked(w, s, home, f); !ok || in || stuck {
						t.Fatalf("%s, turn %d, aimed at %v: it is in a wall, its anchor too: %v", s.Name, turn, aim, stuck)
					}
					if s.Mount == Wall {
						break // its turn is the wall's
					}
				}
			}
		}
	}
}

// Where it fits nowhere, it goes where the least of it is in the wall, with its
// anchor free, so it is not refused; and with no free place at all it stays
// where it was aimed.
func TestAFittingInATightPlaceKeepsItsAnchorFree(t *testing.T) {
	c, w := shippedT(t), room()
	for x := 40; x < 50; x++ {
		for y := 40; y < 46; y++ {
			for z := 40; z < 50; z++ {
				if x != 44 || z != 44 {
					w.Set(x, y, z, world.Stone)
				}
			}
		}
	}
	for i := range c.All() {
		s := &c.All()[i]
		if s.Mount != Floor && s.Mount != Doorway {
			continue
		}
		for d := range world.Voxels {
			home, f, ok := s.Seat(w, [3]int{44*16 + d, 40 * 16, 44*16 + 15 - d}, [3]int{0, 1, 0}, uint8(d&3), false)
			if _, stuck := blocked(w, s, home, f); !ok || stuck {
				t.Errorf("%s in a shaft one block wide, aim %d: its anchor is in the wall", s.Name, d)
			}
		}
	}
	w.Set(44, 40, 44, world.Stone)
	if home, _, ok := c.Spec(7).Seat(w, [3]int{44*16 + 8, 40 * 16, 44*16 + 8}, [3]int{0, 1, 0}, 0, false); !ok || home != [3]int{44, 40, 44} {
		t.Errorf("with no free place it went to %v", home)
	}
}

// The preview seats a fitting in every frame.
func BenchmarkSeatInACorner(b *testing.B) {
	c, err := Shipped()
	if err != nil {
		b.Fatal(err)
	}
	w := room()
	for b.Loop() {
		c.Spec(8).Seat(w, [3]int{640, 640, 640}, [3]int{0, 1, 0}, 0, false)
	}
}

func TestPickFindsTheNearestFitting(t *testing.T) {
	c := shippedT(t)
	w := new(world.World)
	barrel := c.Spec(7)
	var homes [][3]int
	for _, z := range []int{10, 14} {
		home, f, _ := barrel.Seat(w, [3]int{160, 160, z * 16}, [3]int{0, 1, 0}, 0, false)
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
