package view

import (
	"math"
	"math/rand/v2"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/world"
)

// clear reports whether a box half a width each way round a point meets no
// whole block.
func clear(w *world.World, p [3]float64, half float64) bool {
	for i := range 8 {
		c := p
		for a := range c {
			c[a] += half * float64(i>>a&1*2-1)
		}
		if at := cellOf(c); w.Firm(at[0], at[1], at[2]) {
			return false
		}
	}
	return true
}

// among is a place with blocks here and there, and a point in the open there.
func among(r *rand.Rand) (*world.World, [3]float64) {
	w := new(world.World)
	for range 60 {
		w.Set(92+r.IntN(17), 12+r.IntN(17), 92+r.IntN(17), world.Stone)
	}
	from := [3]float64{100.5, 20.5, 100.5}
	for x := 99; x <= 101; x++ {
		for y := 19; y <= 21; y++ {
			for z := 99; z <= 101; z++ {
				w.Set(x, y, z, world.Air)
			}
		}
	}
	return w, from
}

func way(r *rand.Rand) [3]float64 {
	yaw, pitch := r.Float64()*2*math.Pi, (r.Float64()-0.5)*2.8
	return [3]float64{math.Cos(yaw) * math.Cos(pitch), math.Sin(pitch), math.Sin(yaw) * math.Cos(pitch)}
}

// A wall the line only grazes is as close to the picture as the wall is: the
// camera stops where there is room round it (#641).
func TestBoomKeepsRoomRoundTheCamera(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	cut := 0
	for range 4000 {
		w, from := among(r)
		dir := way(r)
		reach := Boom(w, from, dir, 8)
		at := func(d float64) [3]float64 {
			return [3]float64{from[0] + dir[0]*d, from[1] + dir[1]*d, from[2] + dir[2]*d}
		}
		if !clear(w, at(reach), bodyRoom-0.005) {
			t.Fatalf("toward %.3f the camera at %.3f, %.2f away, cuts into a block", dir, at(reach), reach)
		}
		if far := Reach(w, from, dir, 8); !clear(w, at(far), 0.06) {
			cut++ // the line alone puts the near plane in a block
		}
	}
	if cut == 0 {
		t.Error("the line alone never cuts into a block here, so this test proves nothing")
	}
}

// A wall thinner than half a block stops the camera, and a post does not.
func TestBoomStopsAtAThinWall(t *testing.T) {
	from, dir := [3]float64{100.5, 20.5, 100.5}, [3]float64{1, 0, 0}
	w := new(world.World)
	w.PutPieces(104, 20, 100, world.Stone, func(sx, _, _ int) bool { return sx == 4 })
	if got := Boom(w, from, dir, 8); math.Abs(got-3.5) > 1e-9 {
		t.Errorf("before a wall of one layer 4 blocks away it goes %v, want 3.5", got)
	}
	w = new(world.World)
	w.PutPieces(104, 20, 100, world.Stone, func(sx, _, sz int) bool { return sx/2 == 2 && sz/2 == 2 })
	if got := Boom(w, from, dir, 8); got != 8 {
		t.Errorf("a post stops it at %v", got)
	}
}

// Turned past a column, SoftBoom never passes Boom, and it comes in over many
// steps where Boom jumps in one.
func TestSoftBoomComesInBeforeAWall(t *testing.T) {
	w := new(world.World)
	for y := range 40 {
		w.Set(104, y, 100, world.Stone)
	}
	from := [3]float64{100.5, 20.5, 100.5}
	var most, hard, was, wasHard float64
	for i := range 361 {
		sin, cos := math.Sincos(float64(i-180) * math.Pi / 720)
		dir := [3]float64{cos, 0, sin}
		soft, boom := SoftBoom(w, from, dir, 8), Boom(w, from, dir, 8)
		if soft > boom {
			t.Fatalf("SoftBoom %v is past Boom %v", soft, boom)
		}
		if i > 0 {
			most, hard = max(most, math.Abs(soft-was)), max(hard, math.Abs(boom-wasHard))
		}
		was, wasHard = soft, boom
	}
	if was != 8 {
		t.Errorf("clear of the column it is %v", was)
	}
	if most > 0.6*hard {
		t.Errorf("it moves %.2f in one step, and Boom %.2f", most, hard)
	}
}

// A camera with no room, or with numbers that are not finite, stays.
func TestBoomWithNoRoom(t *testing.T) {
	w := new(world.World)
	w.Set(100, 20, 100, world.Stone)
	for _, from := range [][3]float64{{100.5, 20.5, 100.5}, {math.NaN(), 0, 0}, {math.Inf(1), 0, 0}} {
		if got := SoftBoom(w, from, [3]float64{1, 0, 0}, 8); got != 0 {
			t.Errorf("from %v it goes %v", from, got)
		}
	}
}

func BenchmarkSoftBoom(b *testing.B) {
	w, from := among(rand.New(rand.NewPCG(1, 2)))
	for b.Loop() {
		SoftBoom(w, from, [3]float64{-0.8, 0.6, 0}, 8)
	}
}
