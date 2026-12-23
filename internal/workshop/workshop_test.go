package workshop

import (
	"testing"

	"github.com/TysonLabs/emberkeep/internal/world"
)

func TestTheRoomIsEmptyAboveAFloor(t *testing.T) {
	w := Build()
	for x := Min; x < Min+Size; x++ {
		for z := Min; z < Min+Size; z++ {
			if !w.At(x, Floor-1, z).Solid() {
				t.Fatalf("no floor under (%d, %d)", x, z)
			}
			for y := Floor; y < Floor+Height; y++ {
				if w.At(x, y, z) != world.Air {
					t.Fatalf("the room is not empty at (%d, %d, %d)", x, y, z)
				}
			}
		}
	}
	sx, sz := int(Start[0]), int(Start[2])
	if !w.At(sx, Floor-1, sz).Solid() || Inside(sx, Floor, sz) {
		t.Error("the start is not on the rim outside the room")
	}
}

func TestInsideIsTheRoomAlone(t *testing.T) {
	for _, c := range []struct {
		x, y, z int
		want    bool
	}{
		{Min, Floor, Min, true},
		{Min + Size - 1, Floor + Height - 1, Min + Size - 1, true},
		{Min - 1, Floor, Min, false},
		{Min, Floor - 1, Min, false}, // the floor itself
		{Min, Floor + Height, Min, false},
		{Min + Size, Floor, Min, false},
		{Min, Floor, Min + Size, false},
	} {
		if got := Inside(c.x, c.y, c.z); got != c.want {
			t.Errorf("Inside(%d, %d, %d) = %v", c.x, c.y, c.z, got)
		}
	}
}

func TestTheRoomIsOneChunk(t *testing.T) {
	for y := Floor - 1; y <= Floor+Height; y++ {
		for z := Min - 1; z <= Min+Size; z++ {
			for x := Min - 1; x <= Min+Size; x++ {
				c := [3]int{x / world.ChunkSize, y / world.ChunkSize, z / world.ChunkSize}
				if Inside(x, y, z) != (c == Chunk) {
					t.Fatalf("(%d, %d, %d): inside %v, in the chunk %v", x, y, z, Inside(x, y, z), c == Chunk)
				}
			}
		}
	}
}

// Layers that are hidden take their small things with them, one alone in
// the air too (#459).
func TestSlicedHidesFittings(t *testing.T) {
	w := Build()
	f := world.Fitting{ID: 7}
	for _, y := range []int{Floor, Floor + 5} {
		if !w.AddFitting(Min+3, y, Min+3, f) {
			t.Fatal("not added")
		}
	}
	s := Sliced(w, 5)
	if len(s.Fittings(Min+3, Floor, Min+3)) != 1 || len(s.Fittings(Min+3, Floor+5, Min+3)) != 0 {
		t.Error("the slicer hides the wrong small things")
	}
}
