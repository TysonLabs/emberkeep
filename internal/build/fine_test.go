package build

import (
	"testing"

	"github.com/TysonLabs/emberkeep/internal/fitting"
	"github.com/TysonLabs/emberkeep/internal/world"
)

func catalogue(t *testing.T) *fitting.Catalogue {
	t.Helper()
	c, err := fitting.Shipped()
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestAFittingIsPlacedAndTaken(t *testing.T) {
	c, w := catalogue(t), new(world.World)
	home := [3]int{40, 40, 40}
	mine := func(x, y, z int) bool { return x >= 40 }
	lamp := world.Fitting{ID: world.LitFitting, At: [3]uint8{4, 4, 4}}
	e := PlaceFittingIf(w, c, home, lamp, 0, mine)
	if e.Changed != 1 || !e.GlowChanged || len(e.Chunks) == 0 || len(w.Fittings(40, 40, 40)) != 1 {
		t.Fatalf("placing a lamp: %+v", e)
	}
	w.Set(41, 40, 40, world.Stone)
	w.Set(42, 40, 40, world.Stone)
	w.Carve(42, 40, 40, func(_, y, _ int) bool { return y > 3 })
	for _, r := range []struct {
		home   [3]int
		f      world.Fitting
		inPlot int
		want   Refusal
	}{
		{home, lamp, 0, AlreadyIn},
		{[3]int{39, 40, 40}, lamp, 0, NotYours},
		{[3]int{50, -1, 40}, lamp, 0, NotYours},
		{[3]int{50, 40, 40}, world.Fitting{ID: world.FittingEnd - 1}, 0, NoSuch},
		{[3]int{50, 40, 40}, world.Fitting{ID: 7, Turn: 9}, 0, NoSuch},
		{[3]int{41, 40, 40}, lamp, 0, InTheWay},
		{[3]int{42, 40, 40}, lamp, 0, InTheWay},
		{[3]int{42, 40, 40}, world.Fitting{ID: 7, At: [3]uint8{8, 8, 8}}, 0, Allowed},
		{[3]int{50, 40, 40}, lamp, MaxPlotFittings, PlotFull},
	} {
		if got := CanPlaceFitting(w, c, r.home, r.f, r.inPlot, mine); got != r.want {
			t.Errorf("%+v at %v: %d, want %d", r.f, r.home, got, r.want)
		}
	}
	if TakeFittingIf(w, home, lamp, func(int, int, int) bool { return false }).Changed != 0 {
		t.Error("a fitting on another's land was taken")
	}
	if e := TakeFittingIf(w, home, lamp, mine); e.Changed != 1 || !e.GlowChanged || len(w.Fittings(40, 40, 40)) != 0 {
		t.Errorf("taking the lamp: %+v", e)
	}
}

func TestABlockTakesSmallCubesOfSeveralTypes(t *testing.T) {
	w := new(world.World)
	p := Piece{Cell: [3]int{9, 9, 9}}
	PlacePiecesIf(w, p, 4, world.Stone, nil)
	p.Sub[0] = 4
	if e := PlacePiecesIf(w, p, 4, world.Planks, nil); e.Changed != 64 {
		t.Fatalf("a brush of planks beside stone added %d cubes", e.Changed)
	}
	if w.CubeAt(9, 9, 9, 0, 0, 0) != world.Stone || w.CubeAt(9, 9, 9, 4, 0, 0) != world.Planks {
		t.Error("the cubes are of other types")
	}
}
