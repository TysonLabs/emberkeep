package worldgen

import (
	"fmt"
	"hash/fnv"
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/hexgrid"
)

// planCorners gives the corners and the middle of each part of the plan at
// its own height.
func planCorners() (out [][3]float64) {
	for _, s := range planSites {
		for _, x := range [3]float64{s.lo[0], (s.lo[0] + s.hi[0]) / 2, s.hi[0]} {
			for _, z := range [3]float64{s.lo[2], (s.lo[2] + s.hi[2]) / 2, s.hi[2]} {
				out = append(out, [3]float64{x, (s.lo[1] + s.hi[1]) / 2, z})
			}
		}
	}
	return out
}

// In the Old layout a place of the Keep's plan is where the Keep is, to the
// bit, and a hidden room is that room.
func TestTheKeepsPlacesInTheOldLayout(t *testing.T) {
	t.Parallel()
	l := New(5, 8)
	x, y, z := l.KeepOrigin()
	for _, at := range append(planCorners(), [3]float64{-7.3, 1.7, 251.9}, [3]float64{900, 0, 0}) {
		want := [3]float64{float64(x) + at[0], float64(y) + at[1], float64(z) + at[2]}
		if got, ok := l.KeepPlace(at); !ok || got != want {
			t.Errorf("%v is at %v, %v, not %v", at, got, ok, want)
		}
	}
	for id := range planRooms {
		r, ok := l.KeepSecrets().Room(id)
		if !ok {
			t.Fatalf("the Keep has no room %q", id)
		}
		want := [3]float64{float64(r.X0+r.X1) / 2, float64(r.Y0), float64(r.Z0+r.Z1) / 2}
		if got, ok := l.KeepRoomPlace(id); !ok || got != want {
			t.Errorf("room %q is at %v, %v, not %v", id, got, ok, want)
		}
	}
	if l.KeepPlan() != l {
		t.Error("an Old land's Keep is not its own")
	}
}

// In the Home layout no two parts of the plan hold the same place, what the
// quests do not use is nowhere, and the numbers are the same on every
// computer and at every stage of the Home Keep.
func TestTheKeepsPlacesInTheHomeLayout(t *testing.T) {
	t.Parallel()
	for i, a := range planSites {
		for _, b := range planSites[i+1:] {
			if a.lo[0] <= b.hi[0] && b.lo[0] <= a.hi[0] && a.lo[1] <= b.hi[1] && b.lo[1] <= a.hi[1] && a.lo[2] <= b.hi[2] && b.lo[2] <= a.hi[2] {
				t.Errorf("the parts from %v and from %v overlap in the plan", a.lo, b.lo)
			}
		}
	}
	l := FreshHome(5, 8)
	if _, ok := l.KeepPlace([3]float64{0, 0, 0}); ok {
		t.Error("the middle of the Keep has a place, and no quest goes there")
	}
	if _, ok := l.KeepRoomPlace("nowhere"); ok {
		t.Error("a room that is none has a place")
	}
	h := fnv.New64a()
	for _, at := range planCorners() {
		first, ok := l.KeepPlace(at)
		if !ok {
			t.Fatalf("%v is nowhere", at)
		}
		fmt.Fprintf(h, "%016x %016x %016x\n", math.Float64bits(first[0]), math.Float64bits(first[1]), math.Float64bits(first[2]))
		for stage := uint8(1); stage <= MaxKeepStage; stage++ {
			l := l
			l.KeepStage = stage
			if got, _ := l.KeepPlace(at); got[0] != first[0] || got[2] != first[2] {
				t.Errorf("%v moves at stage %d", at, stage)
			}
		}
	}
	const want = "a8f37205e5d48c3e"
	if got := fmt.Sprintf("%x", h.Sum64()); got != want {
		t.Errorf("the places are %s, not %s: the same land on every computer", got, want)
	}
	if p := l.KeepPlan(); p.Layout != hexgrid.Old || p.Seed != l.Seed || p != freshOld(5, 8) {
		t.Errorf("the plan of a Home land is %+v", p)
	}
}

// The blocks the set pieces copy are those of an Old world of the same seed.
func TestTheKeepsCopyIsAnOldWorldsKeep(t *testing.T) {
	t.Parallel()
	home := FreshHome(5, 2)
	got, want := home.KeepCopy(), freshOld(5, 2).Generate()
	x, y, z := home.KeepOrigin()
	for dx := -205; dx < 210; dx++ {
		for dz := -205; dz < 335; dz++ {
			for dy := -115; dy < 220; dy++ {
				if a, b := got.At(x+dx, y+dy, z+dz), want.At(x+dx, y+dy, z+dz); a != b {
					t.Fatalf("%d, %d, %d from the Keep's middle is %s, not %s", dx, dy, dz, a, b)
				}
			}
		}
	}
}
