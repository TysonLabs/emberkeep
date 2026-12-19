package workshop

import (
	"testing"

	"github.com/TysonLabs/emberkeep/internal/world"
)

func TestSlicedKeepsTheLowestLayers(t *testing.T) {
	w := new(world.World)
	w.Set(Min+3, Floor, Min+3, world.Brick)
	w.Set(Min+3, Floor+2, Min+3, world.Planks)
	c := Sliced(w, 2)
	if c.At(Min+3, Floor, Min+3) != world.Brick || c.At(Min+3, Floor+2, Min+3) != world.Air {
		t.Error("the slice kept a hidden layer or lost a shown one")
	}
	if w.At(Min+3, Floor+2, Min+3) != world.Planks {
		t.Error("slicing changed the world")
	}
}
