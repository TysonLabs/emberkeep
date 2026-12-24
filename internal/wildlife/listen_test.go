package wildlife

import (
	"math"
	"testing"
)

// An animal within reach of a hum stops, turns to it and sits, though a
// keeper stands over it; one further off runs. When the hum ends it is
// frightened again.
func TestAnimalsSitDownToListen(t *testing.T) {
	var hopper *Kind
	for i := range Built().Kinds {
		if k := &Built().Kinds[i]; k.Move == Hop && k.ShyBlocks > 0 {
			hopper = k
			break
		}
	}
	if hopper == nil {
		t.Fatal("no animal hops")
	}
	near := &Animal{Kind: hopper, Pos: [3]float64{10, 5, 10}, ground: 5, rng: rnd{1}, timer: 9}
	far := &Animal{Kind: hopper, Pos: [3]float64{60, 5, 10}, ground: 5, rng: rnd{2}, timer: 9}
	h := &Herd{t: Built(), flocks: []*group{{animals: []*Animal{near, far}}}}
	h.Hear([]Listen{{At: [3]float64{10, 5, 18}, Blocks: 16}})
	if !near.hears || far.hears {
		t.Fatalf("near hears %v, far %v", near.hears, far.hears)
	}
	k := Keeper{Pos: [3]float64{10.5, 5, 10}}
	for range 60 {
		near.update(Terrain{}, k, false, 0.05)
	}
	if near.Pos != [3]float64{10, 5, 10} || near.Pitch < 0.3 || math.Abs(math.Remainder(near.Yaw-math.Pi/2, 2*math.Pi)) > 0.05 {
		t.Errorf("it is at %v, pitch %v, yaw %v", near.Pos, near.Pitch, near.Yaw)
	}
	h.Hear(nil)
	if near.hears || near.listen(0.05) || !near.frightened(k, false) {
		t.Error("it still listens")
	}
}
