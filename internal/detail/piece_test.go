package detail

import (
	"strings"
	"testing"
)

const ell = `{"$schema_version": 1, "name": "ell", "size": [3, 2, 2], "anchor": [0, 0, 0], "passable": true,
	"palette": [{"key": "a", "material": "timber"}, {"key": "B", "colour": "#102030", "glow": true}],
	"layers": [["aaa", "a.."], ["B..", "..."]]}`

func TestAPieceIsRead(t *testing.T) {
	p, err := ReadPiece("pieces/ell.json", []byte(ell))
	if err != nil {
		t.Fatal(err)
	}
	if p.Name != "ell" || p.Size != [3]int{3, 2, 2} || !p.Passable {
		t.Errorf("read %+v", p)
	}
	if p.At(0, 0, 0) != Timber || p.At(0, 0, 1) != Timber || p.At(1, 0, 1) != Empty || p.At(9, 9, 9) != Empty {
		t.Error("the bottom layer's voxels")
	}
	own := p.At(0, 1, 0)
	if d := own.Def(); d.Name != "piece.g_102030" || d.RGB != [3]uint8{0x10, 0x20, 0x30} || !d.Glow {
		t.Errorf("the piece's own colour: %+v", d)
	}
	// 5 voxels: 30 faces, less 2 for each of the 4 pairs that touch.
	if got := len(p.Quads(false)); got != 30-8 {
		t.Errorf("%d faces, want 22", got)
	}
	// Half fineness, counted from the anchor: the first 2 x 2 x 2 has 4
	// of 8 filled and is a cube of timber; the second has 1 and is gone.
	half := p.Quads(true)
	if len(half) != 6 {
		t.Fatalf("%d faces at half fineness, want 6", len(half))
	}
	for _, q := range half {
		if q.W != 2 || q.H != 2 || q.Mat != Timber {
			t.Errorf("half face %+v", q)
		}
	}
}

func TestAMistakeInAPieceIsRefused(t *testing.T) {
	for want, change := range map[string][2]string{
		"this game reads":      {`"$schema_version": 1`, `"$schema_version": 7`},
		"the file is named":    {`"name": "ell"`, `"name": "other"`},
		"not in the palette":   {`"a.."`, `"az."`},
		"letters":              {`"aaa"`, `"aa"`},
		"rows":                 {`["B..", "..."]`, `["B.."]`},
		"layers: there are":    {`, ["B..", "..."]]`, `]`},
		"anchor":               {`"anchor": [0, 0, 0]`, `"anchor": [3, 0, 0]`},
		"no material is named": {`"material": "timber"`, `"material": "nothing"`},
		"want #rrggbb":         {`#102030`, `102030`},
		"one of them":          {`"material": "timber"`, `"material": "timber", "colour": "#000000"`},
		"each side is":         {`"size": [3, 2, 2]`, `"size": [300, 2, 2]`},
	} {
		doc := strings.Replace(ell, change[0], change[1], 1)
		if doc == ell {
			t.Fatalf("%q: the change did nothing", want)
		}
		if _, err := ReadPiece("ell.json", []byte(doc)); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("want an error with %q, got %v", want, err)
		}
	}
}

// The game's own pieces read, and each is named as its file.
func TestTheShippedPiecesRead(t *testing.T) {
	lib, err := ShippedPieces()
	if err != nil {
		t.Fatal(err)
	}
	if lib.Piece("shutter") == nil {
		t.Errorf("no shutter among %v", lib.Names())
	}
	for _, n := range lib.Names() {
		p := lib.Piece(n)
		if len(p.Quads(false)) == 0 {
			t.Errorf("%s has no face", n)
		}
	}
}

// Turning and mirroring move whole voxels: the faces of a placed piece
// are exactly the faces of its placed voxels.
func TestAPlacedPiecesFacesAreItsPlacedVoxels(t *testing.T) {
	p, err := ReadPiece("ell.json", []byte(ell))
	if err != nil {
		t.Fatal(err)
	}
	for turn := 0; turn < 4; turn++ {
		for _, mirror := range []bool{false, true} {
			pl := Placement{Piece: "ell", At: [3]int32{100, 50, 200}, Turn: uint8(turn), Mirror: mirror}
			filled := map[[3]int]bool{}
			for y := 0; y < p.Size[1]; y++ {
				for z := 0; z < p.Size[2]; z++ {
					for x := 0; x < p.Size[0]; x++ {
						if p.At(x, y, z) != Empty {
							filled[pl.Voxel(p.Anchor, x, y, z)] = true
						}
					}
				}
			}
			if !filled[[3]int{100, 50, 200}] {
				t.Errorf("turn %d mirror %v: the anchor voxel moved", turn, mirror)
			}
			// Each open face of each voxel, as (the voxel, the side).
			want := map[[4]int]bool{}
			for v := range filled {
				for s := range Sides {
					n := Sides[s].Normal
					if !filled[[3]int{v[0] + n[0], v[1] + n[1], v[2] + n[2]}] {
						want[[4]int{v[0], v[1], v[2], s}] = true
					}
				}
			}
			got := map[[4]int]bool{}
			for _, pq := range p.Quads(false) {
				q := pl.quad(p.Anchor, pq, [3]int{0, 0, 0})
				if q.W != 1 || q.H != 1 {
					t.Fatalf("quad %+v is not one voxel", q)
				}
				v := [3]int{int(q.At[0]), int(q.At[1]), int(q.At[2])}
				if s := &Sides[q.Side]; s.Normal[s.Axis] > 0 {
					v[s.Axis]--
				}
				got[[4]int{v[0], v[1], v[2], int(q.Side)}] = true
			}
			if len(got) != len(want) {
				t.Errorf("turn %d mirror %v: %d faces, want %d", turn, mirror, len(got), len(want))
			}
			for k := range want {
				if !got[k] {
					t.Errorf("turn %d mirror %v: no face %v", turn, mirror, k)
				}
			}
		}
	}
	// The piece faces south; one turn clockwise faces it west, and the
	// mirror flips west and east.
	pl := Placement{Turn: 1}
	if got := pl.vector([3]int{0, 0, 1}); got != [3]int{-1, 0, 0} {
		t.Errorf("one turn takes south to %v, want west", got)
	}
	pl = Placement{Mirror: true}
	if got := pl.vector([3]int{1, 0, 0}); got != [3]int{-1, 0, 0} {
		t.Errorf("the mirror takes east to %v, want west", got)
	}
}
