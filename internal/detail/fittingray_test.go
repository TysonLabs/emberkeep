package detail

import (
	"math"
	"math/rand"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/fitting"
	"github.com/TysonLabs/emberkeep/internal/world"
)

func chairShape(t *testing.T, id, turn int, mirror bool) (FittingShape, *Piece) {
	t.Helper()
	kinds, err := fitting.Shipped()
	if err != nil {
		t.Fatal(err)
	}
	lib, err := ShippedPieces()
	if err != nil {
		t.Fatal(err)
	}
	s := kinds.Spec(world.FittingID(id))
	f := world.Fitting{ID: s.ID, At: [3]uint8{3, 5, 9}, Turn: uint8(turn), Mirror: mirror}
	return ShapeOf(lib, s, [3]int{20, 30, 40}, f), lib.Piece(s.Piece)
}

// A fitting's shape has the voxels its placement draws, turned and flipped.
func TestTheShapeOfAFittingIsWhatIsDrawn(t *testing.T) {
	for turn := range 4 {
		for _, mirror := range []bool{false, true} {
			s, p := chairShape(t, 61, turn, mirror)
			n := 0
			for x := range p.Size[0] {
				for y := range p.Size[1] {
					for z := range p.Size[2] {
						v := s.place.Voxel(p.Anchor, x, y, z)
						if got := s.place.Local(p.Anchor, v); got != [3]int{x, y, z} {
							t.Fatalf("turn %d mirror %v: %v there and back is %v", turn, mirror, [3]int{x, y, z}, got)
						}
						if s.Solid(v) != (p.At(x, y, z) != Empty) {
							t.Fatalf("turn %d mirror %v: voxel %v is not the piece's", turn, mirror, v)
						}
						for a := range v {
							if v[a] < s.Lo[a] || v[a] >= s.Hi[a] {
								t.Fatalf("voxel %v is out of the box %v to %v", v, s.Lo, s.Hi)
							}
						}
						n++
					}
				}
			}
			if n == 0 {
				t.Fatal("no voxels")
			}
		}
	}
}

// Meet gives the voxel that small steps along the line come to first, and a
// side that the line can see.
func TestALineMeetsTheFirstVoxel(t *testing.T) {
	r := rand.New(rand.NewSource(1))
	hits, through := 0, 0
	for i := range 400 {
		s, _ := chairShape(t, 60, i%4, i%8 > 3)
		var from, dir [3]float64
		n := 0.0
		for a := range from {
			mid := float64(s.Lo[a]+s.Hi[a]) / 2 / Voxels
			from[a] = mid + r.Float64()*4 - 2
			dir[a] = float64(s.Lo[a])/Voxels + r.Float64()*float64(s.Hi[a]-s.Lo[a])/Voxels - from[a]
			n += dir[a] * dir[a]
		}
		for a := range dir {
			dir[a] /= math.Sqrt(n)
		}
		at := func(d float64) (v [3]int) {
			for a := range v {
				v[a] = int(math.Floor((from[a] + dir[a]*d) * Voxels))
			}
			return v
		}
		if s.Solid(at(0)) {
			continue
		}
		voxel, face, far, ok := s.Meet(from, dir, 8)
		const step = 1.0 / 2048
		slow := math.Inf(1)
		for d := 0.0; d < 8; d += step {
			if s.Solid(at(d)) {
				slow = d
				break
			}
		}
		if !ok {
			through++
			if !math.IsInf(slow, 1) {
				t.Fatalf("line %d meets nothing, and by steps %v at %v", i, at(slow), slow)
			}
			continue
		}
		hits++
		// Steps may jump over a corner, so they never come to one earlier.
		if slow < far-step || !s.Solid(voxel) || s.Solid([3]int{voxel[0] + face[0], voxel[1] + face[1], voxel[2] + face[2]}) {
			t.Fatalf("line %d meets %v by %v at %v; by steps at %v", i, voxel, face, far, slow)
		}
		if at(far+1e-9) != voxel {
			t.Fatalf("line %d: at %v it is in %v, not %v", i, far, at(far+1e-9), voxel)
		}
		if float64(face[0])*dir[0]+float64(face[1])*dir[1]+float64(face[2])*dir[2] >= 0 {
			t.Fatalf("line %d along %v meets a side that looks along %v", i, dir, face)
		}
	}
	if hits < 50 || through < 20 {
		t.Errorf("%d lines met the chair and %d went by: the test shows little", hits, through)
	}
}
