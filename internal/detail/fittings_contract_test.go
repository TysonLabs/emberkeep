//go:build w3

package detail

// What the drawing builder must make true (docs/fine-building.md). Run with
// go test -tags w3 ./internal/detail. When it passes, take the tag off.

import (
	"testing"

	"github.com/TysonLabs/emberkeep/internal/world"
)

// A cell's fittings are among its places, after its own blocks' pieces, in
// a cell where nothing else is dressed too; one in the next cell is not.
func TestFittingsAreDrawnAsPieces(t *testing.T) {
	w := new(world.World)
	lamp := world.Fitting{ID: world.LitFitting, At: [3]uint8{4, 0, 4}, Turn: 2}
	w.AddFitting(40, 40, 40, lamp)
	w.AddFitting(50, 40, 40, world.Fitting{ID: 7})
	d := DressAt(w, NewSetOf(nil), CellOf(40, 40, 40), Full)
	if len(d.Places) != 1 || d.Places[0].Piece != "house_lantern" || d.Places[0].Turn != 2 || d.Places[0].At != [3]int32{644, 640, 644} {
		t.Fatalf("placed %+v", d.Places)
	}
	lib, err := ShippedPieces()
	if err != nil {
		t.Fatal(err)
	}
	m := buildCell(w, Inputs{Set: NewSetOf(nil), Pieces: lib}, Job{Cell: CellOf(40, 40, 40), Level: Full, Parts: PartPieces}, nil, func() Light { return FlatLight{} })
	if m == nil || len(m.Pieces) == 0 {
		t.Error("a lamp alone in the air has no faces")
	}
}
