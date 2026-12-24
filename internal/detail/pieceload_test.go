package detail

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/TysonLabs/emberkeep/data"
)

// BenchmarkLoadPieces is the time the game's pieces take to be read, at
// every start of the game.
func BenchmarkLoadPieces(b *testing.B) {
	for i := 0; i < b.N; i++ {
		if _, errs := LoadPieces(data.Pieces, PiecesDir); len(errs) > 0 {
			b.Fatal(errs)
		}
	}
}

// TestAHalfTieGoesByThePiecesOwnPalette: where two materials fill as many
// voxels of a 6 cm cube, the first in the piece's own palette is drawn,
// whichever of them was defined first in the program.
func TestAHalfTieGoesByThePiecesOwnPalette(t *testing.T) {
	// Defined in this order, so a tie by number is always early's.
	early := Define(MaterialDef{Name: "test.tie_early", RGB: [3]uint8{1, 2, 3}})
	late := Define(MaterialDef{Name: "test.tie_late", RGB: [3]uint8{3, 2, 1}})
	for _, c := range []struct {
		first, second string
		want          Material
	}{{"test.tie_early", "test.tie_late", early}, {"test.tie_late", "test.tie_early", late}} {
		p, err := ReadPiece("tie.json", []byte(fmt.Sprintf(`{"$schema_version": 1, "name": "tie", "size": [2, 2, 2], "anchor": [0, 0, 0],
			"palette": [{"key": "a", "material": %q}, {"key": "b", "material": %q}], "layers": [["ba", "ab"], ["ba", "ab"]]}`, c.first, c.second)))
		if err != nil {
			t.Fatal(err)
		}
		for _, q := range p.Quads(true) {
			if q.Mat != c.want {
				t.Fatalf("with %s first in the palette the half is %s", c.first, q.Mat.Def().Name)
			}
		}
	}
}

// TestLoadPiecesIsAsReadingOneByOne: read on every core, the pieces are
// those that reading each file alone gives, in the same order, with the
// same materials; and each bad file has its error, in the files' order.
func TestLoadPiecesIsAsReadingOneByOne(t *testing.T) {
	lib, errs := LoadPieces(data.Pieces, PiecesDir)
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	for _, n := range lib.Names() {
		b, err := data.Pieces.ReadFile(PiecesDir + "/" + n + ".json")
		if err != nil {
			t.Fatal(err)
		}
		p, err := ReadPiece(n+".json", b)
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(p, lib.Piece(n)) {
			t.Fatalf("%s is not the piece its file gives alone", n)
		}
	}
	good := `{"$schema_version": 1, "name": "%s", "size": [1, 1, 1], "anchor": [0, 0, 0], "palette": [{"key": "a", "material": "iron"}], "layers": [["a"]]}`
	files := fstest.MapFS{}
	for i := 0; i < 40; i++ {
		name := fmt.Sprintf("p%02d", i)
		body := fmt.Sprintf(good, name)
		if i%10 == 3 {
			body = "{"
		}
		files["x/"+name+".json"] = &fstest.MapFile{Data: []byte(body)}
	}
	lib, errs = LoadPieces(files, "x")
	if len(lib.Names()) != 36 || len(errs) != 4 {
		t.Fatalf("%d pieces and %d errors, want 36 and 4", len(lib.Names()), len(errs))
	}
	for i, err := range errs {
		if want := fmt.Sprintf("x/p%d3.json: ", i); !strings.HasPrefix(err.Error(), want) {
			t.Errorf("error %d is %q, want %q first", i, err, want)
		}
	}
}
