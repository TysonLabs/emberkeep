package detail

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/TysonLabs/emberkeep/data"
)

const ell = `{"$schema_version": 1, "name": "ell", "size": [3, 2, 2], "anchor": [0, 0, 0], "passable": true,
	"palette": [{"key": "a", "material": "timber"}, {"key": "B", "colour": "#102030", "glow": true}],
	"layers": [["aaa", "a.."], ["B..", "..."]]}`

func TestAPieceIsRead(t *testing.T) {
	p, err := ReadPiece("pieces/ell.json", []byte(ell))
	if err != nil {
		t.Fatal(err)
	}
	if p.Name != "ell" || p.Size != [3]int{3, 2, 2} || !p.Passable || !p.Glows || p.Sways {
		t.Errorf("read %+v", p)
	}
	if p.At(0, 0, 0) != Timber || p.At(0, 0, 1) != Timber || p.At(1, 0, 1) != Empty || p.At(9, 9, 9) != Empty {
		t.Error("the bottom layer's voxels")
	}
	own := p.At(0, 1, 0)
	if d := own.Def(); d.Name != "piece.g_102030" || d.RGB != [3]uint8{0x10, 0x20, 0x30} || !d.Glow {
		t.Errorf("the piece's own colour: %+v", d)
	}
	// 5 voxels: 30 faces, less 2 for each of the 4 pairs that touch, are
	// 22 voxel faces. Joined they are 15: 3 look east, 2 west, 3 up, 2
	// down, 3 south and 2 north.
	if got := unitFaces(t, p.Quads(false)); len(got) != 30-8 {
		t.Errorf("%d voxel faces, want 22", len(got))
	}
	if got := len(p.Quads(false)); got != 15 {
		t.Errorf("%d joined faces, want 15", got)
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
	long := strings.Repeat("x", MaxPieceName+1)
	for want, change := range map[string][2]string{
		"this game reads":      {`"$schema_version": 1`, `"$schema_version": 7`},
		"the file is named":    {`"name": "ell"`, `"name": "other"`},
		"want a-z":             {`"name": "ell"`, `"name": "Ell"`},
		"not in the palette":   {`"a.."`, `"az."`},
		"letters":              {`"aaa"`, `"aa"`},
		"rows":                 {`["B..", "..."]`, `["B.."]`},
		"layers: there are":    {`, ["B..", "..."]]`, `]`},
		"anchor":               {`"anchor": [0, 0, 0]`, `"anchor": [3, 0, 0]`},
		"no material is named": {`"material": "timber"`, `"material": "nothing"`},
		"want #rrggbb":         {`#102030`, `102030`},
		"colour \"#+12030\"":   {`#102030`, `#+12030`},
		"one of them":          {`"material": "timber"`, `"material": "timber", "colour": "#000000"`},
		"glow goes with":       {`"material": "timber"`, `"material": "timber", "glow": true`},
		"each side is":         {`"size": [3, 2, 2]`, `"size": [300, 2, 2]`},
		"given twice":          {`"key": "B"`, `"key": "a"`},
		"one letter or digit":  {`"key": "B"`, `"key": "BB"`},
		"no voxel uses it":     {`"B.."`, `"..."`},
		"has no voxel":         {`[["aaa", "a.."], ["B..", "..."]]`, `[["...", "..."], ["...", "..."]]`},
		"not passable":         {`"size": [3, 2, 2], "anchor": [0, 0, 0], "passable": true`, `"size": [4, 4, 4], "anchor": [0, 0, 0]`},
		"unknown":              {`"passable": true`, `"passable": true, "swaying": true`},
		"at most 40 letters":   {`"name": "ell"`, `"name": "` + long + `"`},
		"bytes":                {`"passable": true`, `"passable": true` + strings.Repeat(" ", MaxPieceBytes)},
	} {
		doc := strings.Replace(ell, change[0], change[1], 1)
		if doc == ell {
			t.Fatalf("%q: the change did nothing", want)
		}
		name := "ell.json"
		if strings.Contains(doc, long) {
			name = long + ".json"
		}
		if _, err := ReadPiece(name, []byte(doc)); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("want an error with %q, got %v", want, err)
		}
	}
	// A piece that is not passable may be as thick as one small cube
	// (and a voxel more: SolidPieceDeep).
	if _, err := ReadPiece("ell.json", []byte(strings.Replace(ell, `"passable": true`, `"passable": false`, 1))); err != nil {
		t.Errorf("a piece two voxels thick that is not passable: %v", err)
	}
}

// cube writes a piece file that is n voxels a side: of one letter, or of
// two in a chequer when chequer is set, so that no two faces join.
func cube(name string, n int, chequer bool) string {
	var layers []string
	for y := 0; y < n; y++ {
		var rows []string
		for z := 0; z < n; z++ {
			row := make([]byte, n)
			for x := range row {
				row[x] = 'a'
				if chequer && (x+y+z)&1 == 1 {
					row[x] = 'b'
				}
			}
			rows = append(rows, `"`+string(row)+`"`)
		}
		layers = append(layers, "["+strings.Join(rows, ",")+"]")
	}
	palette := `{"key": "a", "material": "timber"}`
	if chequer {
		palette += `, {"key": "b", "material": "plank"}`
	}
	return fmt.Sprintf(`{"$schema_version": 1, "name": %q, "size": [%d, %d, %d], "anchor": [0, 0, 0], "passable": true, "palette": [%s], "layers": [%s]}`,
		name, n, n, n, palette, strings.Join(layers, ","))
}

// The limits that count what a piece costs: its voxels and its faces.
func TestAPieceThatCostsTooMuchIsRefused(t *testing.T) {
	// 26 a side is 17,576 voxels, over MaxPieceVoxels, with only 6 faces.
	if _, err := ReadPiece("big.json", []byte(cube("big", 26, false))); err == nil || !strings.Contains(err.Error(), "voxels are filled") {
		t.Errorf("a piece of 17,576 voxels: %v", err)
	}
	if p, err := ReadPiece("big.json", []byte(cube("big", 25, false))); err != nil || len(p.Quads(false)) != 6 {
		t.Errorf("a whole cube of 25 a side joins into 6 faces: %v", err)
	}
	// A chequer of 14 a side has 6 x 196 = 1,176 faces that cannot join.
	if _, err := ReadPiece("noisy.json", []byte(cube("noisy", 14, true))); err == nil || !strings.Contains(err.Error(), "faces: at most") {
		t.Errorf("a piece of 1,176 faces: %v", err)
	}
	if p, err := ReadPiece("noisy.json", []byte(cube("noisy", 13, true))); err != nil || len(p.Quads(false)) != 6*13*13 {
		t.Errorf("a chequer of 13 a side has 1,014 faces: %v", err)
	}
}

// A file that is refused leaves no colour of its own in the material
// table: the palette has no texel for a piece the game does not have.
func TestARefusedPieceDefinesNoMaterial(t *testing.T) {
	doc := strings.Replace(ell, `#102030`, `#a1b2c3`, 1)
	for _, bad := range []string{
		strings.Replace(doc, `"B.."`, `"..."`, 1),        // the colour is not used
		strings.Replace(doc, `"a.."`, `"az."`, 1),        // a letter is unknown
		strings.Replace(doc, `"timber"`, `"nothing"`, 1), // a later mistake in the palette
		strings.Replace(doc, `"name": "ell"`, `"name": "elm"`, 1),
	} {
		if _, err := ReadPiece("ell.json", []byte(bad)); err == nil {
			t.Fatal("the file was read")
		}
	}
	if _, ok := Named("piece.g_a1b2c3"); ok {
		t.Error("a refused file's colour was defined")
	}
	if _, err := ReadPiece("ell.json", []byte(doc)); err != nil {
		t.Fatal(err)
	}
	if _, ok := Named("piece.g_a1b2c3"); !ok {
		t.Error("the colour of a file that was read is not defined")
	}
}

const swayer = `{"$schema_version": 1, "name": "swayer", "size": [4, 2, 2], "anchor": [0, 0, 0], "passable": true,
	"palette": [{"key": "s", "colour": "#3d8436", "sway": true}, {"key": "g", "colour": "#3d8436"}, {"key": "t", "material": "timber", "sway": true}],
	"layers": [["ggss", "ggss"], ["ggtt", "ggss"]]}`

// "sway" marks voxels, not a material: the same green sways in one
// letter and stands in another, and a swaying face never joins a
// standing one.
func TestSwayIsReadAndKeptApart(t *testing.T) {
	p, err := ReadPiece("swayer.json", []byte(swayer))
	if err != nil {
		t.Fatal(err)
	}
	if !p.Sways || p.Glows {
		t.Errorf("Sways %v Glows %v, want true and false", p.Sways, p.Glows)
	}
	if p.At(0, 0, 0) != p.At(3, 0, 0) {
		t.Error("the swaying green is another material than the standing one")
	}
	if p.Sway(0, 0, 0) || !p.Sway(2, 0, 0) || !p.Sway(2, 1, 0) || p.Sway(1, 1, 1) || p.Sway(-1, 0, 0) || p.Sway(4, 0, 0) {
		t.Error("which voxels sway")
	}
	var sway, stand int
	for _, q := range p.Quads(false) {
		// The standing half is x 0 and 1, the swaying half x 2 and 3.
		lo, hi := int(q.At[0]), int(q.At[0])
		if s := &Sides[q.Side]; s.RightAxis == 0 {
			hi += int(q.W)
		} else if s.UpAxis == 0 {
			hi += int(q.H)
		}
		if lo < 2 && hi > 2 {
			t.Errorf("face %+v joins swaying and standing voxels", q)
		}
		if q.Sway != (lo >= 2) {
			t.Errorf("face %+v: Sway is %v", q, q.Sway)
		}
		if q.Sway {
			sway++
		} else {
			stand++
		}
	}
	// The standing half is one box: 5 faces that show. The swaying half
	// shows 5 sides too, of two materials: the timber's 4 faces, and the
	// green's 5 with the top and the north side broken by the timber.
	if stand != 5 || sway < 9 {
		t.Errorf("%d standing and %d swaying faces, want 5 and at least 9", stand, sway)
	}
	// At half fineness a cube sways when most of its voxels do.
	for _, q := range p.Quads(true) {
		if q.Sway != (q.At[0] >= 2) {
			t.Errorf("half face %+v: Sway is %v", q, q.Sway)
		}
	}
	// A piece with no "sway" keeps no list of it.
	if e, _ := ReadPiece("ell.json", []byte(ell)); e.sway != nil || e.Sway(0, 0, 0) {
		t.Error("a piece that does not sway")
	}
}

// unitFaces breaks joined faces into the voxel faces they cover, each
// as (the voxel, the side), and fails if two faces cover one.
func unitFaces(t *testing.T, quads []PieceQuad) map[[4]int]Material {
	t.Helper()
	out := map[[4]int]Material{}
	for _, q := range quads {
		s := &Sides[q.Side]
		if q.W == 0 || q.H == 0 {
			t.Fatalf("face %+v has no size", q)
		}
		for j := 0; j < int(q.H); j++ {
			for i := 0; i < int(q.W); i++ {
				v := [3]int{int(q.At[0]), int(q.At[1]), int(q.At[2])}
				v[s.RightAxis] += i
				v[s.UpAxis] += j
				if s.Normal[s.Axis] > 0 {
					v[s.Axis]--
				}
				k := [4]int{v[0], v[1], v[2], int(q.Side)}
				if _, twice := out[k]; twice {
					t.Fatalf("two faces cover %v", k)
				}
				out[k] = q.Mat
			}
		}
	}
	return out
}

// voxelFaces gives every face of a piece's voxels that can be seen, as
// unitFaces does: what the joined faces must cover, no more and no less.
func voxelFaces(p *Piece) map[[4]int]Material {
	out := map[[4]int]Material{}
	for y := 0; y < p.Size[1]; y++ {
		for z := 0; z < p.Size[2]; z++ {
			for x := 0; x < p.Size[0]; x++ {
				m := p.At(x, y, z)
				if m == Empty {
					continue
				}
				for s := range Sides {
					n := Sides[s].Normal
					if p.At(x+n[0], y+n[1], z+n[2]) == Empty {
						out[[4]int{x, y, z, s}] = m
					}
				}
			}
		}
	}
	return out
}

// shippedPieces gives the game's own pieces, in the order of their names.
func shippedPieces(t testing.TB) []*Piece {
	t.Helper()
	lib, err := ShippedPieces()
	if err != nil {
		t.Fatal(err)
	}
	var out []*Piece
	for _, n := range lib.Names() {
		out = append(out, lib.Piece(n))
	}
	return out
}

// The pieces the first houses and their doorsteps are dressed with
// (#459): a recipe may name any of them.
var firstPieces = []string{
	"barrel", "basket", "bench", "bird_house", "broom", "bucket", "cat_sleeping", "crate_loaves",
	"door_leaf", "door_mat", "fern", "flower_box_geranium", "flower_box_meadow", "flower_box_trailing",
	"ivy_climb", "ivy_drape", "ivy_patch", "lantern_bracket", "log_pile", "milk_cans", "mushrooms",
	"shutter", "sign_anvil", "sign_bread", "sign_candle", "sign_honey", "stepping_stone", "weather_vane",
}

// The game's own pieces read, each is named as its file, and none of
// the first ones is gone.
func TestTheShippedPiecesRead(t *testing.T) {
	lib, err := ShippedPieces()
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range firstPieces {
		if lib.Piece(n) == nil {
			t.Errorf("no piece %q among %v", n, lib.Names())
		}
	}
	if lib.Piece("nothing") != nil || (*Library)(nil).Piece("barrel") != nil {
		t.Error("a piece that is not there")
	}
}

// Joining changes nothing that is seen: at every voxel the joined faces
// of each shipped piece are exactly its voxels' faces, each once and of
// the voxel's material.
func TestJoinedFacesAreTheVoxelsFaces(t *testing.T) {
	pieces := shippedPieces(t)
	e, _ := ReadPiece("ell.json", []byte(ell))
	s, _ := ReadPiece("swayer.json", []byte(swayer))
	for _, p := range append(pieces, e, s) {
		want, got := voxelFaces(p), unitFaces(t, p.Quads(false))
		if len(got) != len(want) {
			t.Errorf("%s: the joined faces cover %d voxel faces, want %d", p.Name, len(got), len(want))
		}
		for k, m := range want {
			if got[k] != m {
				t.Errorf("%s: face %v is of %v, want %v", p.Name, k, got[k].Def().Name, m.Def().Name)
				break
			}
		}
		if len(p.Quads(false)) > len(want) {
			t.Errorf("%s: %d joined faces of %d voxel faces", p.Name, len(p.Quads(false)), len(want))
		}
	}
}

// A piece's faces are the same every time it is read, in the same order.
func TestAPiecesFacesAreTheSameEveryTime(t *testing.T) {
	a, errs := LoadPieces(data.Pieces, PiecesDir)
	b, errs2 := LoadPieces(data.Pieces, PiecesDir)
	if len(errs)+len(errs2) != 0 {
		t.Fatal(errs, errs2)
	}
	if !reflect.DeepEqual(a.Names(), b.Names()) || len(a.Names()) == 0 {
		t.Fatal("the names differ")
	}
	for _, n := range a.Names() {
		p, q := a.Piece(n), b.Piece(n)
		if p == q {
			t.Fatal("the piece was not read again")
		}
		if !reflect.DeepEqual(p.Quads(false), q.Quads(false)) || !reflect.DeepEqual(p.Quads(true), q.Quads(true)) {
			t.Errorf("%s: two readings give different faces", n)
		}
	}
}

// The face budget of the shipped pieces. A house's whole budget at Full
// is 25,000 quads, pieces included (docs/detail.md, "Budgets"), so every
// piece is far under MaxPieceQuads, the stand-in at half fineness is
// never more than the piece, and no piece is gone at half fineness (a
// shutter does not vanish at 48 blocks).
func TestTheFaceBudgetOfTheShippedPieces(t *testing.T) {
	const (
		most     = 700 // of one piece at Full
		mostHalf = 350 // of one piece at Fine
	)
	total, totalHalf := 0, 0
	pieces := shippedPieces(t)
	for _, p := range pieces {
		full, half := len(p.Quads(false)), len(p.Quads(true))
		t.Logf("%-22s %2d x %2d x %2d  %4d faces, %4d at half fineness", p.Name, p.Size[0], p.Size[1], p.Size[2], full, half)
		total, totalHalf = total+full, totalHalf+half
		if full > most {
			t.Errorf("%s: %d faces at every voxel, want at most %d", p.Name, full, most)
		}
		// Halving a thin piece of several colours can break a join or
		// two (a door leaf's straps): a few faces more are let by.
		if half > mostHalf || half > full+full/4 {
			t.Errorf("%s: %d faces at half fineness (%d at every voxel), want at most %d", p.Name, half, full, mostHalf)
		}
		if half == 0 {
			t.Errorf("%s is gone at half fineness", p.Name)
		}
	}
	// The limit is each piece's own: no mean over all of them, which one
	// builder's piece could break for another.
	t.Logf("%d pieces: %d faces, %d at half fineness (a mean of %d)", len(pieces), total, totalHalf, total/len(pieces))
}

// A piece a body cannot pass through is thin: at most SolidPieceDeep
// voxels one way, so it stays close to the block a body bumps into. The
// reader holds it, and so this test needs no list of the pieces' names:
// a builder who adds a piece edits no test. A solid piece that is thick
// is refused; the same piece is read when it is passable.
func TestASolidPieceIsThin(t *testing.T) {
	solid := 0
	for _, p := range shippedPieces(t) {
		if p.Passable {
			continue
		}
		solid++
		if thin := min(p.Size[0], p.Size[1], p.Size[2]); thin > SolidPieceDeep {
			t.Errorf("%s cannot be passed through and is %d voxels thick, want at most %d", p.Name, thin, SolidPieceDeep)
		}
	}
	if solid == 0 {
		t.Error("no shipped piece is solid: the shutters and the doorstep are")
	}
	thick := func(passable bool) string {
		n := SolidPieceDeep + 1
		layer := `"` + strings.Repeat("a", n) + `"`
		rows := "[" + strings.TrimSuffix(strings.Repeat(layer+",", n), ",") + "]"
		return fmt.Sprintf(`{"$schema_version": %d, "name": "lump", "size": [%d, %d, %d], "anchor": [0, 0, 0], "passable": %v, "palette": [{"key": "a", "material": "timber"}], "layers": [%s]}`,
			PieceVersion, n, n, n, passable, strings.TrimSuffix(strings.Repeat(rows+",", n), ","))
	}
	if _, err := ReadPiece("lump", []byte(thick(true))); err != nil {
		t.Fatalf("a thick piece that can be passed through is refused: %v", err)
	}
	if _, err := ReadPiece("lump", []byte(thick(false))); err == nil {
		t.Errorf("a solid piece %d voxels thick every way is read", SolidPieceDeep+1)
	}
}

// Each sign's flame, and the lantern, glow; leaves and flowers sway.
func TestTheShippedPiecesThatGlowAndSway(t *testing.T) {
	lib, err := ShippedPieces()
	if err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string][2]bool{
		"lantern_bracket":     {true, false},
		"sign_candle":         {true, true},
		"sign_bread":          {false, true},
		"flower_box_geranium": {false, true},
		"ivy_patch":           {false, true},
		"fern":                {false, true},
		"barrel":              {false, false},
		"bench":               {false, false},
	} {
		p := lib.Piece(name)
		if p == nil {
			t.Errorf("no piece %q", name)
			continue
		}
		if p.Glows != want[0] || p.Sways != want[1] {
			t.Errorf("%s: Glows %v and Sways %v, want %v and %v", name, p.Glows, p.Sways, want[0], want[1])
		}
	}
}

// Turning and mirroring move whole voxels: the faces of a placed piece
// are exactly the faces of its placed voxels.
func TestAPlacedPiecesFacesAreItsPlacedVoxels(t *testing.T) {
	e, err := ReadPiece("ell.json", []byte(ell))
	if err != nil {
		t.Fatal(err)
	}
	lib, err := ShippedPieces()
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range []*Piece{e, lib.Piece("lantern_bracket"), lib.Piece("cat_sleeping")} {
		if p == nil {
			t.Fatal("a piece is missing")
		}
		for turn := 0; turn < 4; turn++ {
			for _, mirror := range []bool{false, true} {
				pl := Placement{Piece: p.Name, At: [3]int32{100, 50, 200}, Turn: uint8(turn), Mirror: mirror}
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
				if v := pl.Voxel(p.Anchor, p.Anchor[0], p.Anchor[1], p.Anchor[2]); v != [3]int{100, 50, 200} {
					t.Errorf("%s turn %d mirror %v: the anchor voxel moved to %v", p.Name, turn, mirror, v)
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
				var placed []PieceQuad
				for _, pq := range p.Quads(false) {
					q := pl.quad(p.Anchor, pq, [3]int{0, 0, 0})
					placed = append(placed, PieceQuad{At: q.At, Side: q.Side, W: q.W, H: q.H, Mat: q.Mat})
				}
				got := unitFaces(t, placed)
				if len(got) != len(want) {
					t.Errorf("%s turn %d mirror %v: %d faces, want %d", p.Name, turn, mirror, len(got), len(want))
				}
				for k := range want {
					if _, ok := got[k]; !ok {
						t.Errorf("%s turn %d mirror %v: no face %v", p.Name, turn, mirror, k)
						break
					}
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

// One bad file does not take the others with it, and is named.
func TestLoadPiecesReadsEachFileOnItsOwn(t *testing.T) {
	files := fstest.MapFS{
		"pieces/ell.json":    {Data: []byte(ell)},
		"pieces/swayer.json": {Data: []byte(swayer)},
		"pieces/broken.json": {Data: []byte(strings.Replace(ell, `"name": "ell"`, `"name": "broken", "extra": 1`, 1))},
		"pieces/notes.txt":   {Data: []byte("not a piece")},
		"other/ell.json":     {Data: []byte("{")},
	}
	lib, errs := LoadPieces(files, "pieces")
	if got := lib.Names(); !reflect.DeepEqual(got, []string{"ell", "swayer"}) {
		t.Errorf("read %v", got)
	}
	if len(errs) != 1 || !strings.Contains(errs[0].Error(), "pieces/broken.json") || !strings.Contains(errs[0].Error(), "extra") {
		t.Errorf("the errors: %v", errs)
	}
	if lib, errs := LoadPieces(files, "nowhere"); len(errs) != 0 || len(lib.Names()) != 0 {
		t.Errorf("a folder that is not there: %v", errs)
	}
	a, _ := ReadPiece("ell.json", []byte(ell))
	if _, err := NewLibrary(a, a); err == nil {
		t.Error("two pieces of one name make a Library")
	}
}

// lightAt is a Light that tells where and which way it was asked.
type lightAt struct{ asked *[][4]float32 }

func (l lightAt) At(p [3]float32, side int) [3]uint8 {
	*l.asked = append(*l.asked, [4]float32{p[0], p[1], p[2], float32(side)})
	return [3]uint8{uint8(len(*l.asked)), uint8(side), 0}
}

const plank = `{"$schema_version": 1, "name": "plank", "size": [12, 2, 2], "anchor": [0, 0, 0],
	"palette": [{"key": "a", "material": "plank"}, {"key": "G", "colour": "#ffd070", "glow": true}],
	"layers": [["aaaaaaaaaaaG", "aaaaaaaaaaaG"], ["aaaaaaaaaaaG", "aaaaaaaaaaaG"]]}`

// meshPieces puts each placement's faces into the cell, in order, with
// the light of their place: one sample for a small face, four for a
// large one (each inside the face), and a glowing face's own light.
func TestPiecesAreMeshedIntoTheirCell(t *testing.T) {
	p, err := ReadPiece("plank.json", []byte(plank))
	if err != nil {
		t.Fatal(err)
	}
	lib, _ := NewLibrary(p)
	cell := Cell{1, 0, 2}
	o := cell.Origin()
	at := [3]int32{int32(o[0]*Voxels + 3), int32(o[1]*Voxels + 20), int32(o[2]*Voxels + 40)}
	d := &Dressed{Cell: cell, Places: []Placement{
		{Piece: "plank", At: at},
		{Piece: "gone", At: at},
		{Piece: "plank", At: at, Turn: 1, Mirror: true},
	}}
	var asked [][4]float32
	quads, missing := meshPieces(d, lib, lightAt{&asked}, false)
	if missing != 1 {
		t.Errorf("%d pieces missing, want 1", missing)
	}
	per := len(p.Quads(false))
	if len(quads) != 2*per {
		t.Fatalf("%d quads, want %d", len(quads), 2*per)
	}
	// The first placement is not turned: its quads are the piece's own,
	// moved to the anchor's place in the cell.
	samples := 0
	for i, pq := range p.Quads(false) {
		q := quads[i]
		if q.Side != pq.Side || q.W != pq.W || q.H != pq.H || q.Mat != pq.Mat || q.At != [3]int16{pq.At[0] + 3, pq.At[1] + 20, pq.At[2] + 40} {
			t.Errorf("quad %d: %+v of the piece's %+v", i, q, pq)
		}
		switch {
		case q.Mat.Def().Glow:
			if q.Light != [4]Code{SelfLit, SelfLit, SelfLit, SelfLit} {
				t.Errorf("a glowing face has the light %v", q.Light)
			}
		case q.W > pieceLitWhole || q.H > pieceLitWhole:
			// Four samples, each its own, each inside the face.
			c := q.Corners()
			for k := 0; k < 4; k++ {
				a := asked[samples+k]
				if q.Light[k] != (Code{uint8(samples + k + 1), q.Side, 0}) {
					t.Errorf("quad %d corner %d: light %v, want sample %d", i, k, q.Light[k], samples+k+1)
				}
				for ax := 0; ax < 3; ax++ {
					lo, hi := c[0][ax], c[0][ax]
					for _, v := range c {
						lo, hi = min(lo, v[ax]), max(hi, v[ax])
					}
					v := a[ax] - float32(o[ax])
					if hi > lo && (v <= lo || v >= hi) || hi == lo && v != lo {
						t.Errorf("quad %d corner %d: sampled at %v on axis %d, the face is %v to %v", i, k, v, ax, lo, hi)
					}
					if d := v - c[k][ax]; d > 1.0/Voxels || d < -1.0/Voxels {
						t.Errorf("quad %d corner %d: sampled %v from the corner on axis %d", i, k, d, ax)
					}
				}
			}
			samples += 4
		default:
			l := Code{uint8(samples + 1), q.Side, 0}
			if q.Light != [4]Code{l, l, l, l} {
				t.Errorf("quad %d: light %v, want one sample", i, q.Light)
			}
			samples++
		}
	}
	if samples == per || samples == 0 {
		t.Errorf("%d samples for %d quads: the piece has large and small faces", samples, per)
	}
	// The plank is 11 voxels of wood and 1 that glows: 4 long sides lit
	// at their corners, 1 end lit at its middle, and 5 glowing faces.
	if per != 10 || samples != 4*4+1 {
		t.Errorf("%d quads and %d samples, want 10 and 17", per, samples)
	}
	// The second is mirrored, then turned to face west: the plank runs
	// north from the anchor (east, mirrored west, turned), and stays one
	// rectangle.
	lo, hi := [3]int{1 << 30, 1 << 30, 1 << 30}, [3]int{-1 << 30, -1 << 30, -1 << 30}
	for _, q := range quads[per:] {
		s := &Sides[q.Side]
		var size [3]int
		size[s.RightAxis], size[s.UpAxis] = int(q.W), int(q.H)
		for a := 0; a < 3; a++ {
			lo[a], hi[a] = min(lo[a], int(q.At[a])), max(hi[a], int(q.At[a])+size[a])
		}
	}
	if lo != [3]int{2, 20, 29} || hi != [3]int{4, 22, 41} {
		t.Errorf("the turned plank is %v to %v, want [2 20 29] to [4 22 41]", lo, hi)
	}
	// The same again.
	asked = nil
	again, _ := meshPieces(d, lib, lightAt{&asked}, false)
	if !reflect.DeepEqual(quads, again) {
		t.Error("two meshes of the same placements differ")
	}
	// At half fineness the plank is 6 cubes long: fewer and larger faces.
	halfQuads, _ := meshPieces(d, lib, FlatLight{}, true)
	if len(halfQuads) != 2*len(p.Quads(true)) || len(halfQuads) == 0 {
		t.Errorf("%d quads at half fineness", len(halfQuads))
	}
	// No library and no placement.
	if q, m := meshPieces(&Dressed{Cell: cell}, lib, FlatLight{}, false); q != nil || m != 0 {
		t.Error("a cell with no piece")
	}
	if q, m := meshPieces(d, nil, FlatLight{}, false); q != nil || m != 3 {
		t.Errorf("no library: %d quads, %d missing", len(q), m)
	}
}

// A build that is called off stops between two placements and keeps
// nothing.
func TestMeshPiecesCanBeCalledOff(t *testing.T) {
	p, err := ReadPiece("plank.json", []byte(plank))
	if err != nil {
		t.Fatal(err)
	}
	lib, _ := NewLibrary(p)
	asks := 0
	d := &Dressed{Cell: Cell{}, stop: func() bool { asks++; return asks > 3 }}
	for i := 0; i < 10; i++ {
		d.Places = append(d.Places, Placement{Piece: "plank", At: [3]int32{int32(i * 16), 0, 0}})
	}
	var asked [][4]float32
	quads, missing := meshPieces(d, lib, lightAt{&asked}, false)
	if quads != nil || missing != 0 {
		t.Errorf("called off: %d quads", len(quads))
	}
	if asks != 4 || len(asked) != 3*17 {
		t.Errorf("it asked %d times and lit %d points, want 4 and 51: it stops before the fourth piece", asks, len(asked))
	}
}
