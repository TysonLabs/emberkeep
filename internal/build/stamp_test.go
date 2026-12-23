package build

import (
	"testing"

	"github.com/TysonLabs/emberkeep/internal/world"
)

// mixedRoom is a room of the workshop as a family may leave it: a whole
// chunk's floor, walls and shelves of blocks, each of four types, and
// small things in it. full makes every block of the chunk one.
func mixedRoom(tb testing.TB, full bool) *Shape {
	tb.Helper()
	w := new(world.World)
	const n = world.ChunkSize
	mix := [4]world.BlockID{world.Brick, world.Planks, world.Stone, world.LitWindow}
	for y := range n {
		for z := range n {
			for x := range n {
				if !full && y > 0 && x > 0 && z > 0 && x < n-1 && z < n-1 && y%4 != 0 {
					continue
				}
				var c world.Cubes
				for i := range c {
					c[i] = mix[(i+i/world.Parts+i/(world.Parts*world.Parts)+x)%4]
				}
				if !w.PutCubes(x, y, z, &c) {
					tb.Fatal("a mix was refused")
				}
			}
		}
	}
	if !full {
		for i := range 512 {
			// On the shelves, two blocks apart.
			w.AddFitting(1+i%15*2, 1+i/225*4, 1+i/15%15*2, world.Fitting{ID: 10, At: [3]uint8{8, 0, 8}})
		}
	}
	s, err := ReadBlueprint(TakeBlueprint(w, [3]int{}))
	if err != nil || s == nil {
		tb.Fatalf("the room does not read back: %v", err)
	}
	return s
}

// A room of mixes is stamped whole, and one press of undo takes it all
// back.
func TestAMixedRoomIsStampedAndTakenBack(t *testing.T) {
	s := mixedRoom(t, false)
	w := new(world.World)
	at := [3]int{500, 100, 500}
	e, step := StampPlaced(w, s, Copy{At: at, Turn: 1, Mirror: true}, Rules{})
	if e.Changed < s.Blocks || w.CountFittings([3]int{480, 100, 480}, [3]int{520, 132, 520}) != s.Fittings || s.Fittings != 512 {
		t.Fatalf("stamped %d cells of %d blocks, and %d of %d small things", e.Changed, s.Blocks, w.CountFittings([3]int{480, 100, 480}, [3]int{520, 132, 520}), s.Fittings)
	}
	if p := w.PartAt(500, 100, 500); !p.Mixed() || len(p.Kinds()) != 4 {
		t.Error("a mixed block of the room was not stamped as it was")
	}
	step.Back(w, Rules{})
	if w.CountFittings([3]int{480, 100, 480}, [3]int{520, 132, 520}) != 0 || w.At(500, 100, 500) != world.Air || w.At(490, 104, 490) != world.Air {
		t.Error("undo left some of the room")
	}
}

// BenchmarkStamp is one click of a blueprint: the plan, which the preview
// also makes in each frame it moves, and the stamp with its undo step. Each
// block is of four types in noise, turned: the worst there is, 5
// microseconds a block. On 23 December 2026 (M3 Max, loaded, twice) the room
// of 11,168 blocks and 512 small things took 1.0 ms to plan and 55 to 58 ms
// to stamp, and the full chunk of 32,768 blocks 1.6 and 159 to 163 ms.
func BenchmarkStamp(b *testing.B) {
	for _, r := range []struct {
		name string
		full bool
	}{{"room", false}, {"full", true}} {
		s := mixedRoom(b, r.full)
		b.Run(r.name+"/plan", func(b *testing.B) {
			w := new(world.World)
			for b.Loop() {
				StampPlan(w, s, Copy{At: [3]int{500, 100, 500}, Turn: 1}, Rules{})
			}
		})
		b.Run(r.name+"/stamp", func(b *testing.B) {
			w := new(world.World)
			for b.Loop() {
				_, step := StampPlaced(w, s, Copy{At: [3]int{500, 100, 500}, Turn: 1}, Rules{})
				b.StopTimer()
				step.Back(w, Rules{})
				b.StartTimer()
			}
		})
	}
}
