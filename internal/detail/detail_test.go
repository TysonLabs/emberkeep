package detail

import (
	"reflect"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/world"
)

// Test materials and recipes.
var testRed = Define(MaterialDef{Name: "test.red", RGB: [3]uint8{200, 0, 0}})

// full dresses a block as a full grid of one material.
type full struct {
	name string
	m    Material
}

func (f full) Name() string                 { return f.name }
func (f full) Claims(*Context) bool         { return true }
func (f full) Dress(_ *Context, out *Block) { out.Grid.Fill(f.m) }

// sunk is full with the top layer of cubes taken where the block over it
// is open, and a piece placed on it.
type sunk struct{ full }

func (s sunk) Dress(c *Context, out *Block) {
	out.Grid.Fill(s.m)
	if c.Open(0, 1, 0) {
		out.Grid.Box([3]int{0, Cubes - 1, 0}, [3]int{Cubes, Cubes, Cubes}, Empty)
		out.Place("dot", 4, Voxels-2, 4, 0, false)
	}
}

// only is a place that claims one block type in a box.
type only struct {
	full
	lo, hi [3]int
	b      world.BlockID
}

func (o only) Bounds() (lo, hi [3]int) { return o.lo, o.hi }
func (o only) Claims(c *Context) bool  { return c.Block == o.b }

// The floor is a 16 x 16 floor of one block thick, filling the cell at
// floorCell on its lowest layer.
var floorCell = Cell{56, 4, 56}

func floor(b world.BlockID) *world.World {
	w := new(world.World)
	o := floorCell.Origin()
	for z := 0; z < CellSize; z++ {
		for x := 0; x < CellSize; x++ {
			w.Set(o[0]+x, o[1], o[2]+z, b)
		}
	}
	return w
}

func TestOnlyBlocksThatCanBeDressedAre(t *testing.T) {
	w := floor(world.Stone)
	o := floorCell.Origin()
	s := NewSetOf(map[world.BlockID]Recipe{world.Stone: full{"stone", testRed}})
	at := func(dx, dy, dz int) bool { return s.Dresses(w, o[0]+dx, o[1]+dy, o[2]+dz) }
	if !at(3, 0, 3) {
		t.Fatal("a whole stone block in the open is not dressed")
	}
	if at(3, 1, 3) {
		t.Error("air is dressed")
	}
	// A chip or a carve: back to today's drawing at once.
	w.Carve(o[0]+3, o[1], o[2]+3, func(sx, sy, sz int) bool { return sy == world.Parts-1 })
	if at(3, 0, 3) {
		t.Error("a block that has lost pieces is still dressed")
	}
	// Water against a side.
	w.Set(o[0]+8, o[1]+1, o[2]+8, world.Water)
	if at(8, 0, 8) {
		t.Error("a block under water is dressed")
	}
	// A block no side of which can be seen.
	for _, d := range [][3]int{{0, 1, 0}, {0, -1, 0}} {
		w.Set(o[0]+12+d[0], o[1]+d[1], o[2]+12+d[2], world.Stone)
	}
	if at(12, 0, 12) {
		t.Error("a block with every side covered is dressed")
	}
	// Another type has no recipe.
	w.Set(o[0]+1, o[1], o[2]+1, world.Dirt)
	if at(1, 0, 1) {
		t.Error("a block type without a recipe is dressed")
	}
	if (*Set)(nil).Dresses(w, o[0], o[1], o[2]) {
		t.Error("a nil Set dresses a block")
	}
}

// A place's recipe comes before the block type's, and a block the place
// does not claim (an edited one) falls to its type's recipe.
func TestAPlaceComesFirstAndAnEditFallsBack(t *testing.T) {
	w := floor(world.Stone)
	o := floorCell.Origin()
	place := only{full{"place", testRed}, o, [3]int{o[0] + 4, o[1] + 1, o[2] + 4}, world.Stone}
	block := full{"planks", Plank}
	s := NewSetOf(map[world.BlockID]Recipe{world.Planks: block, world.Stone: full{"stone", Stone}}, place)
	name := func(x, z int) string {
		r, _ := s.For(w, o[0]+x, o[1], o[2]+z)
		if r == nil {
			return ""
		}
		return r.Name()
	}
	if got := name(2, 2); got != "place" {
		t.Errorf("in the place's box: recipe %q, want place", got)
	}
	if got := name(6, 6); got != "stone" {
		t.Errorf("outside the place's box: recipe %q, want stone", got)
	}
	w.Set(o[0]+2, o[1], o[2]+2, world.Planks)
	if got := name(2, 2); got != "planks" {
		t.Errorf("an edited block in the place's box: recipe %q, want planks", got)
	}
}

// The same world gives the same detail, quad for quad, at every level.
func TestBuildIsTheSameEveryTime(t *testing.T) {
	w := floor(world.Stone)
	dot, err := ReadPiece("dot.json", []byte(`{"$schema_version": 1, "name": "dot", "size": [2, 2, 2], "anchor": [0, 0, 0],
		"palette": [{"key": "a", "material": "iron"}], "layers": [["aa", "aa"], ["aa", "aa"]]}`))
	if err != nil {
		t.Fatal(err)
	}
	lib, _ := NewLibrary(dot)
	in := Inputs{Set: NewSetOf(map[world.BlockID]Recipe{world.Stone: sunk{full{"stone", testRed}}}), Pieces: lib}
	for l := Coarse; l <= Full; l++ {
		a, b := Build(w, in, floorCell, l), Build(w, in, floorCell, l)
		if !reflect.DeepEqual(a, b) {
			t.Errorf("%v: two builds differ", l)
		}
		if a.Blocks != CellSize*CellSize || a.Missing != 0 {
			t.Errorf("%v: %d blocks dressed and %d pieces missing, want %d and 0", l, a.Blocks, a.Missing, CellSize*CellSize)
		}
	}
	if m := Build(w, in, floorCell, Plain); m.Quads() != 0 {
		t.Errorf("plain: %d quads, want none", m.Quads())
	}
	if m := Build(w, in, Cell{1, 1, 1}, Full); m.Quads() != 0 || m.Blocks != 0 {
		t.Errorf("an empty cell: %d quads of %d blocks, want none", m.Quads(), m.Blocks)
	}
}

// The first mesher's face budget for a flat floor: what it draws is
// counted exactly, so a change that draws hidden faces fails here.
func TestTheShellOfAFloorHasOnlyTheFacesThatShow(t *testing.T) {
	w := floor(world.Stone)
	in := Inputs{Set: NewSetOf(map[world.BlockID]Recipe{world.Stone: full{"stone", testRed}})}
	// Top and bottom, and the four edges: the floor is one block thick
	// and stands alone.
	const across = CellSize * Cubes
	want := 2*across*across + 4*across*Cubes
	if got := len(Build(w, in, floorCell, Fine).Shell); got != want {
		t.Errorf("fine: %d quads, want %d", got, want)
	}
	if got := len(Build(w, in, floorCell, Coarse).Shell); got != want/4 {
		t.Errorf("coarse: %d quads, want %d", got, want/4)
	}
	// A quad is inside its cell, and its corners run round its side.
	for _, q := range Build(w, in, floorCell, Fine).Shell {
		c := q.Corners()
		n := cross(sub(c[1], c[0]), sub(c[3], c[0]))
		s := Sides[q.Side].Normal
		if n[0]*float32(s[0])+n[1]*float32(s[1])+n[2]*float32(s[2]) <= 0 {
			t.Fatalf("quad %+v: its corners do not run counter-clockwise seen from outside", q)
		}
		for _, p := range c {
			if p[0] < 0 || p[0] > CellSize || p[1] < 0 || p[1] > 1 || p[2] < 0 || p[2] > CellSize {
				t.Fatalf("quad %+v: corner %v is outside the floor", q, p)
			}
		}
	}
}

func sub(a, b [3]float32) [3]float32 { return [3]float32{a[0] - b[0], a[1] - b[1], a[2] - b[2]} }
func cross(a, b [3]float32) [3]float32 {
	return [3]float32{a[1]*b[2] - a[2]*b[1], a[2]*b[0] - a[0]*b[2], a[0]*b[1] - a[1]*b[0]}
}

// Where a dressed block has a gap against a block without detail, that
// block's face is drawn through the gap, in its base material: the chunk
// mesher hides it, so nobody else draws it.
func TestABlockWithoutDetailShowsThroughAGap(t *testing.T) {
	w := floor(world.Stone)
	o := floorCell.Origin()
	// A dirt block stands on the floor, and one stone block beside it is
	// dressed with its top layer gone: its top row of cubes on that side
	// is a gap against the dirt... the stone block is one up, beside it.
	w.Set(o[0]+5, o[1]+1, o[2]+5, world.Dirt)
	w.Set(o[0]+6, o[1]+1, o[2]+5, world.Stone)
	in := Inputs{Set: NewSetOf(map[world.BlockID]Recipe{world.Stone: sunk{full{"stone", testRed}}})}
	backing := 0
	for _, q := range Build(w, in, floorCell, Fine).Shell {
		if q.Mat == BaseOf(world.Dirt) {
			backing++
			if q.Side != 0 { // it looks east, at the gap
				t.Errorf("backing quad %+v looks along side %d, want 0 (+X)", q, q.Side)
			}
		}
	}
	// The raised stone block's top layer is gone: Cubes cubes of it lie
	// against the dirt block.
	if backing != Cubes {
		t.Errorf("%d backing quads, want %d", backing, Cubes)
	}
}

func TestLevelsByDistance(t *testing.T) {
	p := PolicyFor(High)
	for _, c := range []struct {
		dist float64
		now  Level
		want Level
	}{
		{10, Plain, Full}, {48, Plain, Full}, {49, Plain, Fine}, {96, Plain, Fine}, {97, Plain, Coarse}, {192, Plain, Coarse}, {193, Plain, Plain},
		// Coarser only past the margin.
		{50, Full, Full}, {56, Full, Full}, {57, Full, Fine}, {120, Full, Coarse}, {199, Coarse, Coarse}, {201, Coarse, Plain},
		// Finer at once.
		{40, Coarse, Full},
	} {
		if got := p.LevelAt(c.dist, c.now); got != c.want {
			t.Errorf("at %v from %v: %v, want %v", c.dist, c.now, got, c.want)
		}
	}
	if got := PolicyFor(Off).LevelAt(0, Full); got != Plain {
		t.Errorf("detail off: %v, want plain", got)
	}
	if got := PolicyFor(Low).LevelAt(0, Plain); got != Fine {
		t.Errorf("low, at the eye: %v, want fine (no 3 cm pieces)", got)
	}
	for q := Off; q <= High; q++ {
		if back, err := ParseQuality(q.String()); err != nil || back != q {
			t.Errorf("quality %v reads back as %v, %v", q, back, err)
		}
	}
}

func TestCells(t *testing.T) {
	c := CellOf(900, 70, 915)
	if c != (Cell{56, 4, 57}) || c.Chunk() != [3]int{28, 2, 28} {
		t.Errorf("cell %v in chunk %v", c, c.Chunk())
	}
	seen := map[Cell]bool{}
	for _, k := range CellsOf(c.Chunk()) {
		if k.Chunk() != c.Chunk() {
			t.Errorf("cell %v is not in chunk %v", k, c.Chunk())
		}
		seen[k] = true
	}
	if len(seen) != 8 || !seen[c] {
		t.Errorf("the chunk's cells: %v", seen)
	}
	if d := c.Distance([3]float64{900, 70, 915}); d != 0 {
		t.Errorf("distance from inside: %v", d)
	}
	if d := c.Distance([3]float64{896 - 3, 70, 912 - 4}); d != 5 {
		t.Errorf("distance from a corner: %v, want 5", d)
	}
}

func TestGrid(t *testing.T) {
	var g Grid
	g.Fill(Plank)
	for s := range Sides {
		if !g.Sealed(s) {
			t.Errorf("a full grid is not sealed on side %d", s)
		}
	}
	g.Set(3, Cubes-1, 3, Empty)
	if g.Sealed(2) || !g.Sealed(3) || !g.Sealed(0) {
		t.Error("a gap in the top layer: only the top is not sealed")
	}
	g.Set(-1, 0, 0, Stone) // outside: nothing happens
	if g.Count() != Cubes*Cubes*Cubes-1 {
		t.Errorf("%d cubes", g.Count())
	}
	// Half fineness: most of each 2 x 2 x 2 wins, and under half is a gap.
	var h Grid
	h.Box([3]int{0, 0, 0}, [3]int{2, 2, 2}, Plank)
	h.Set(0, 0, 0, Stone)
	h.Set(4, 4, 4, Stone)
	c := h.coarse()
	if c.At(0, 0, 0) != Plank || c.At(1, 1, 1) != Plank || c.At(4, 4, 4) != Empty || c.Count() != 8 {
		t.Errorf("coarse grid: %v at 0, %v at 4, %d cubes", c.At(0, 0, 0), c.At(4, 4, 4), c.Count())
	}
}

func TestMaterials(t *testing.T) {
	if m, ok := Named("plaster"); !ok || m != Plaster {
		t.Errorf("plaster by name: %v, %v", m, ok)
	}
	if again := Define(Plaster.Def()); again != Plaster {
		t.Errorf("the same definition again gives %v, want %v", again, Plaster)
	}
	if _, err := define(MaterialDef{Name: "plaster", RGB: [3]uint8{1, 2, 3}}); err == nil {
		t.Error("a name defined twice, differently, is taken")
	}
	if _, err := define(MaterialDef{Name: "Bad Name"}); err == nil {
		t.Error("a bad name is taken")
	}
	if BaseOf(world.Dirt) == Empty || BaseOf(world.Air) != Empty || BaseOf(world.CustomBase) != BaseOf(world.Stone) {
		t.Error("base materials of dirt, air and a custom block")
	}
	if !BaseOf(world.LitWindow).Def().Glow {
		t.Error("a lit window's base material does not glow")
	}
}
