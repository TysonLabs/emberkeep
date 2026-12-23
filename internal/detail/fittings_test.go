package detail

import (
	"testing"

	"github.com/TysonLabs/emberkeep/internal/fitting"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// Every fitting's piece is one the game has, no larger than its faces'
// limit, and fills exactly the box the catalogue says, however it is turned
// and mirrored: the ghost, the pick and the picture agree. Turning and
// mirroring the block it is in moves every voxel as it moves a small cube.
func TestAFittingIsDrawnWhereTheCatalogueSaysItIs(t *testing.T) {
	c, err := fitting.Shipped()
	if err != nil {
		t.Fatal(err)
	}
	lib, err := ShippedPieces()
	if err != nil {
		t.Fatal(err)
	}
	home := [3]int{50, 60, 70}
	for i := range c.All() {
		s := &c.All()[i]
		p := lib.Piece(s.Piece)
		if p == nil {
			t.Errorf("there is no piece %s", s.Piece)
			continue
		}
		if p.Size != s.Size || p.Anchor != s.Anchor || p.Glows != (s.ID.Light() > 0) {
			t.Errorf("%s: %v about %v, the catalogue says %v about %v", s.Piece, p.Size, p.Anchor, s.Size, s.Anchor)
		}
		for turn := range uint8(4) {
			for _, mirror := range []bool{false, true} {
				f := world.Fitting{ID: s.ID, At: [3]uint8{3, 14, 9}, Turn: turn, Mirror: mirror}
				lo, hi := s.Box(home, f)
				at := FittingPlacement(s, home, f)
				corner := func(g world.Fitting, x, y, z int) [3]int {
					q := FittingPlacement(s, home, g)
					return q.Voxel(p.Anchor, x*(p.Size[0]-1), y*(p.Size[1]-1), z*(p.Size[2]-1))
				}
				gotLo, gotHi := at.Voxel(p.Anchor, 0, 0, 0), at.Voxel(p.Anchor, 0, 0, 0)
				for k := range 8 {
					x, y, z := k&1, k>>1&1, k>>2
					v := corner(f, x, y, z)
					in := func(v [3]int) (r [3]int) {
						for a := range v {
							r[a] = v[a] - home[a]*Voxels
						}
						return r
					}
					for a := range v {
						gotLo[a], gotHi[a] = min(gotLo[a], v[a]), max(gotHi[a], v[a])
					}
					v = in(v)
					if got, want := in(corner(f.Turned(1), x, y, z)), [3]int{Voxels - 1 - v[2], v[1], v[0]}; got != want {
						t.Fatalf("%s %+v turned: corner %d at %v, want %v", s.Piece, f, k, got, want)
					}
					if got, want := in(corner(f.Mirrored(0), x, y, z)), [3]int{Voxels - 1 - v[0], v[1], v[2]}; got != want {
						t.Fatalf("%s %+v mirrored on x: corner %d at %v, want %v", s.Piece, f, k, got, want)
					}
					if got, want := in(corner(f.Mirrored(2), x, y, z)), [3]int{v[0], v[1], Voxels - 1 - v[2]}; got != want {
						t.Fatalf("%s %+v mirrored on z: corner %d at %v, want %v", s.Piece, f, k, got, want)
					}
				}
				for a := range gotHi {
					gotHi[a]++
				}
				if gotLo != lo || gotHi != hi {
					t.Errorf("%s %+v fills %v to %v, the catalogue says %v to %v", s.Piece, f, gotLo, gotHi, lo, hi)
				}
			}
		}
	}
}
