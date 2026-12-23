package detail

import (
	"context"
	"math"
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

// The cube faces a flat floor shows are counted exactly, whatever quads
// the mesher joins them into, so a change that draws hidden faces fails
// here.
func TestTheShellOfAFloorHasOnlyTheFacesThatShow(t *testing.T) {
	w := floor(world.Stone)
	in := Inputs{Set: NewSetOf(map[world.BlockID]Recipe{world.Stone: full{"stone", testRed}})}
	// Top and bottom, and the four edges: the floor is one block thick
	// and stands alone.
	const across = CellSize * Cubes
	want := 2*across*across + 4*across*Cubes
	if got := CubeFaces(Build(w, in, floorCell, Fine).Shell, Fine); got != want {
		t.Errorf("fine: %d cube faces, want %d", got, want)
	}
	if got := CubeFaces(Build(w, in, floorCell, Coarse).Shell, Coarse); got != want/4 {
		t.Errorf("coarse: %d cube faces, want %d", got, want/4)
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
			backing += CubeFaces([]Quad{q}, Fine)
			if q.Side != 0 { // it looks east, at the gap
				t.Errorf("backing quad %+v looks along side %d, want 0 (+X)", q, q.Side)
			}
		}
	}
	// The raised stone block's top layer is gone: Cubes cubes of it lie
	// against the dirt block.
	if backing != Cubes {
		t.Errorf("%d cube faces of backing, want %d", backing, Cubes)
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
	// Ultra draws nothing at 12 cm, coming or going.
	u := PolicyFor(Ultra)
	for d := 0.0; d < 250; d++ {
		in, out := u.LevelAt(d, Plain), u.LevelAt(d, Full)
		if want := map[bool]Level{true: Full, false: Plain}[d <= 192]; in != want {
			t.Errorf("Ultra at %v blocks: %v, want %v", d, in, want)
		}
		if want := map[bool]Level{true: Full, false: Plain}[d <= 200]; out != want {
			t.Errorf("Ultra at %v blocks, coming from Full: %v, want %v", d, out, want)
		}
	}
	if got := PolicyFor(Off).LevelAt(0, Full); got != Plain {
		t.Errorf("detail off: %v, want plain", got)
	}
	if got := PolicyFor(Low).LevelAt(0, Plain); got != Fine {
		t.Errorf("low, at the eye: %v, want fine (no 3 cm pieces)", got)
	}
	for q := Off; q <= Ultra; q++ {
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
	// The grain: its strength in the low six bits, the axis of streaks
	// over them, and in the palette's alpha as 255 less it, so a flat
	// material is opaque.
	if Speckle(12) != 12 || Speckle(99) != MaxGrain || Speckle(-1) != 0 || Streaks(0, 5) != 1<<6|5 || Streaks(2, 99) != 3<<6|MaxGrain {
		t.Error("Speckle and Streaks do not pack a grain as the shader reads it")
	}
	if Timber.Def().Grain>>6 != 2 || TimberEast.Def().Grain>>6 != 1 || TimberSouth.Def().Grain>>6 != 3 || TimberEast.Def().RGB != Timber.Def().RGB {
		t.Error("timber's grain runs up, timber_east's east and timber_south's south, on one colour")
	}
	table.Lock()
	pix, wide, _ := palette() // Palette, without ending the defining of materials for the other tests
	table.Unlock()
	for _, m := range []Material{Plaster, Timber, GlassLit, Empty} {
		if got, want := pix[(int(m)/wide*wide+int(m)%wide)*4+3], 255-uint8(m.Def().Grain); got != want {
			t.Errorf("%s: the palette's alpha is %d, want %d", m.Def().Name, got, want)
		}
	}
	if GlassLit.Def().Grain != 0 || Plaster.Def().Grain == 0 {
		t.Error("lit glass is flat, and plaster has a grain")
	}
}

// grooved is full with the outermost layers of cubes taken from every
// side that is open: deep layers, from every block or (every false) from
// every other one, so that across a border a gap meets a gap, a gap a
// cube, and a cube a gap. It reads all 26 blocks round its own, as a
// recipe may: where one of them is dirt it uses another material.
type grooved struct {
	full
	deep  int
	every bool
}

func (g grooved) Dress(c *Context, out *Block) {
	m := g.m
	for dy := -1; dy <= 1; dy++ {
		for dz := -1; dz <= 1; dz++ {
			for dx := -1; dx <= 1; dx++ {
				if c.At(dx, dy, dz) == world.Dirt {
					m = Iron
				}
			}
		}
	}
	out.Grid.Fill(m)
	if !g.every && (c.X+c.Y+c.Z)%2 != 0 {
		return
	}
	for i := range Sides {
		s := &Sides[i]
		if !c.Open(s.Normal[0], s.Normal[1], s.Normal[2]) {
			continue
		}
		lo, hi := [3]int{}, [3]int{Cubes, Cubes, Cubes}
		if s.Normal[s.Axis] > 0 {
			lo[s.Axis] = Cubes - g.deep
		} else {
			hi[s.Axis] = g.deep
		}
		out.Grid.Box(lo, hi, Empty)
	}
}

// wall is a wall of stone, 2 thick and 5 high, that runs through three
// cells from west to east, with dirt behind a part of it and a second
// wall that meets it at a corner on the border of two cells.
func wall() *world.World {
	w := new(world.World)
	o := floorCell.Origin()
	for x := -6; x < CellSize+6; x++ {
		for y := 2; y < 7; y++ {
			w.Set(o[0]+x, o[1]+y, o[2]+5, world.Stone)
			w.Set(o[0]+x, o[1]+y, o[2]+6, world.Stone)
			if x%5 == 0 {
				w.Set(o[0]+x, o[1]+y, o[2]+4, world.Dirt)
			}
		}
	}
	for z := 7; z < CellSize+4; z++ {
		for y := 2; y < 7; y++ {
			w.Set(o[0]+CellSize-1, o[1]+y, o[2]+z, world.Stone)
			w.Set(o[0]+CellSize, o[1]+y, o[2]+z, world.Stone)
		}
	}
	return w
}

// Every cell is closed by itself: with only this cell drawn in detail,
// and every cell round it drawn as plain whole blocks (or at another
// level, or not at all), no gap of its detail opens on the inside of a
// block. Wherever a gap of the cell meets something solid there is
// exactly one face, and wherever a cube of the cell meets the open air.
// It must hold for any mesher.
func TestEveryCellIsClosedByItself(t *testing.T) {
	w := wall()
	for _, g := range []grooved{{full{"stone", testRed}, 1, true}, {full{"stone", testRed}, 1, false}, {full{"stone", testRed}, 2, true}, {full{"stone", testRed}, 2, false}} {
		set := NewSetOf(map[world.BlockID]Recipe{world.Stone: g})
		for _, cell := range []Cell{floorCell, {floorCell[0] + 1, floorCell[1], floorCell[2]}, {floorCell[0] - 1, floorCell[1], floorCell[2]}, {floorCell[0], floorCell[1], floorCell[2] + 1}} {
			for _, level := range []Level{Coarse, Fine} {
				d := Dress(w, set, cell)
				if d.Count == 0 {
					t.Fatalf("cell %v has no dressed block", cell)
				}
				checkClosed(t, w, d, level, meshShell(d, FlatLight{}, level))
			}
		}
	}
}

// checkClosed checks the quads of a cell's shell against its cubes.
func checkClosed(t *testing.T, w *world.World, d *Dressed, level Level, quads []Quad) {
	t.Helper()
	step := 1
	if level == Coarse {
		step = 2
	}
	unit := 2 * step // a cube's side in voxels
	drawn := map[[4]int]int{}
	for i := range quads {
		q, s := &quads[i], &Sides[quads[i].Side]
		if int(q.W)%unit != 0 || int(q.H)%unit != 0 {
			t.Fatalf("quad %+v is not whole cubes", *q)
		}
		for u := 0; u < int(q.W); u += unit {
			for v := 0; v < int(q.H); v += unit {
				at := [3]int{int(q.At[0]), int(q.At[1]), int(q.At[2])}
				at[s.RightAxis] += u
				at[s.UpAxis] += v
				drawn[[4]int{at[0], at[1], at[2], int(q.Side)}]++
			}
		}
	}
	grid := func(b *Block) *Grid {
		if level != Coarse {
			return &b.Grid
		}
		g := b.Grid.coarse()
		return &g
	}
	o := d.Cell.Origin()
	// solid says whether the cube c of block l is solid, with every block
	// outside the cell taken as the plain whole block it is drawn as when
	// its own cell has no detail.
	solid := func(l, c [3]int) bool {
		for a := 0; a < 3; a++ {
			if c[a] < 0 {
				c[a] += Cubes
				l[a]--
			} else if c[a] >= Cubes {
				c[a] -= Cubes
				l[a]++
			}
		}
		if b := d.Block(l[0], l[1], l[2]); b != nil && inCell(l[0], l[1], l[2]) {
			return grid(b).At(c[0], c[1], c[2]) != Empty
		}
		return covers(w, o[0]+l[0], o[1]+l[1], o[2]+l[2])
	}
	wanted := map[[4]int]bool{}
	for y := 0; y < CellSize; y++ {
		for z := 0; z < CellSize; z++ {
			for x := 0; x < CellSize; x++ {
				b := d.Block(x, y, z)
				if b == nil {
					continue
				}
				g, l := grid(b), [3]int{x, y, z}
				for cy := 0; cy < Cubes; cy += step {
					for cz := 0; cz < Cubes; cz += step {
						for cx := 0; cx < Cubes; cx += step {
							c := [3]int{cx, cy, cz}
							filled := g.At(cx, cy, cz) != Empty
							for side := range Sides {
								s := &Sides[side]
								next := c
								next[s.Axis] += s.Normal[s.Axis] * step
								if filled == solid(l, next) {
									continue
								}
								// A face is wanted between the two: the
								// cube's own, or what is behind the gap,
								// looking back.
								key := [4]int{(l[0]*Cubes + c[0]) * 2, (l[1]*Cubes + c[1]) * 2, (l[2]*Cubes + c[2]) * 2, side}
								if s.Normal[s.Axis] > 0 {
									key[s.Axis] += unit
								}
								if !filled {
									key[3] = Opposite(side)
								}
								wanted[key] = true
								if n := drawn[key]; n != 1 {
									t.Fatalf("cell %v at %v: block %v cube %v side %d (cube filled: %v): %d faces drawn, want 1", d.Cell, level, l, c, side, filled, n)
								}
							}
						}
					}
				}
			}
		}
	}
	if total := 0; true {
		for _, n := range drawn {
			total += n
		}
		if total != len(wanted) {
			t.Errorf("cell %v at %v: %d faces drawn, %d wanted: some are hidden, or drawn twice", d.Cell, level, total, len(wanted))
		}
	}
}

// A face on the border of two cells is drawn by the cell that has the
// gap, in the material of the other cell's cube: so two cells that are
// both drawn in detail never draw the same face twice, and the colour is
// the right one.
func TestTheFaceOnABorderIsDrawnByTheCellWithTheGap(t *testing.T) {
	w := new(world.World)
	o := floorCell.Origin()
	// Two stone blocks side by side across the border of two cells, on
	// their own. The first (odd) keeps its cubes; the second is grooved.
	w.Set(o[0]+CellSize-1, o[1]+3, o[2]+3, world.Stone)
	w.Set(o[0]+CellSize, o[1]+3, o[2]+3, world.Stone)
	g := grooved{full{"stone", testRed}, 1, false}
	if (o[0]+CellSize-1+o[1]+3+o[2]+3)%2 == 0 {
		t.Fatal("the test's first block is the grooved one")
	}
	in := Inputs{Set: NewSetOf(map[world.BlockID]Recipe{world.Stone: g})}
	whole, gap := Build(w, in, floorCell, Fine), Build(w, in, Cell{floorCell[0] + 1, floorCell[1], floorCell[2]}, Fine)
	count := func(m *CellMesh, side int, plane int16) (n int) {
		for _, q := range m.Shell {
			if int(q.Side) == side && q.At[0] == plane {
				if q.Mat != testRed {
					t.Errorf("a face on the border has material %v, want the cube's own", q.Mat.Def().Name)
				}
				n += CubeFaces([]Quad{q}, Fine)
			}
		}
		return n
	}
	// The whole block's east face is at its cell's far side: its cell
	// draws none of it. The grooved block's cell draws what shows of it:
	// the ring of gaps round the block's west side, looking east.
	if n := count(whole, 0, CellSize*Voxels); n != 0 {
		t.Errorf("the cell of the whole block draws %d faces on the border, want 0", n)
	}
	if n, want := count(gap, 0, 0), Cubes*Cubes-(Cubes-2)*(Cubes-2); n != want {
		t.Errorf("the cell with the gaps draws %d faces of the next cell's block, want %d", n, want)
	}
	if n := count(gap, 1, 0); n != 0 {
		t.Errorf("the cell with the gaps draws %d of its own faces against the next cell's block, want 0", n)
	}
}

// A recess that runs on over a cell's border (a panel set back, a joint)
// is closed, in each of the two cells, by a sheet across it: the face of
// the next cell's block. The sheets are not in the Shell. They are kept
// by the side they are on, so that the client can leave them out where
// the next cell is drawn in detail too, and the recess runs on with no
// mark across it every 16 blocks.
func TestARecessOverABorderIsClosedByASheetKeptApart(t *testing.T) {
	// A wall of stone, one thick and three high, runs east through the
	// border of two cells.
	w := new(world.World)
	o := floorCell.Origin()
	for x := 4; x < CellSize+12; x++ {
		for y := 2; y < 5; y++ {
			w.Set(o[0]+x, o[1]+y, o[2]+5, world.Stone)
		}
	}
	east := Cell{floorCell[0] + 1, floorCell[1], floorCell[2]}
	base := BaseOf(world.Stone)
	// At 12 cm a recess of one small cube is gone: there it is two deep.
	for level, deep := range map[Level]int{Fine: 1, Coarse: 2} {
		in := Inputs{Set: NewSetOf(map[world.BlockID]Recipe{world.Stone: grooved{full{"stone", testRed}, deep, true}}), PaletteRows: 1}
		a, b := Build(w, in, floorCell, level), Build(w, in, east, level)
		// The wall runs east through the border of the two cells, and
		// every block of it is set back on its north and south sides and
		// its top: three strips of recess, each one cube deep, cross the
		// border. Each cell has their sheets on the side of the other.
		for _, c := range []struct {
			m     *CellMesh
			side  int
			plane int16
		}{{a, 0, CellSize * Voxels}, {b, 1, 0}} {
			sheets := c.m.Sheets[c.side]
			if len(sheets) == 0 {
				t.Fatalf("%v: cell %v has no sheet on side %d, where its recess runs on into the next cell", level, c.m.Cell, c.side)
			}
			for _, q := range sheets {
				if int(q.Side) != Opposite(c.side) || q.At[0] != c.plane || q.Mat != base {
					t.Errorf("%v: sheet %+v of cell %v: want it on the border (x = %d), looking back into the cell, in the next block's base material", level, q, c.m.Cell, c.plane)
				}
			}
			for _, q := range c.m.Shell {
				if q.At[0] == c.plane && int(q.Side) == Opposite(c.side) && q.Mat == base {
					t.Errorf("%v: the shell of cell %v holds a sheet: %+v", level, c.m.Cell, q)
				}
			}
			n := 0
			for _, arr := range c.m.SheetArrays[c.side] {
				n += arr.Quads()
			}
			if n != len(sheets) {
				t.Errorf("%v: the vertex arrays of the sheets hold %d quads of %d", level, n, len(sheets))
			}
		}
		// Both cells have the gap at the same cubes: the same sheets.
		if x, y := CubeFaces(a.Sheets[0], level), CubeFaces(b.Sheets[1], level); x != y || x == 0 {
			t.Errorf("%v: %d cube faces of sheet on one side of the border and %d on the other", level, x, y)
		}
		if a.Quads() != len(a.Shell)+len(a.Pieces)+a.SheetQuads() || a.SheetQuads() < len(a.Sheets[0]) {
			t.Errorf("%v: Quads does not count the sheets", level)
		}
		// With the sheets the cell is closed by itself, as before.
		d := DressAt(w, in.Set, floorCell, level)
		all := append([]Quad(nil), a.Shell...)
		for i := range a.Sheets {
			all = append(all, a.Sheets[i]...)
		}
		checkClosed(t, w, d, level, all)
	}
	if !SameShell(Full, Fine) || !SameShell(Coarse, Coarse) || SameShell(Fine, Coarse) || SameShell(Plain, Plain) || SameShell(Fine, Plain) {
		t.Error("SameShell: Full and Fine draw one shell, Coarse its own, Plain none")
	}
}

// farPlain is full, and plain at Coarse.
type farPlain struct{ full }

func (farPlain) PlainWhenCoarse() bool { return true }

// A recipe that is PlainWhenCoarse dresses its blocks at 6 cm only: at
// Coarse they are the whole plain blocks the client draws for them, so
// they give no quads, and a dressed block beside one shows its side
// through a gap as backing.
func TestABlockThatIsPlainWhenCoarseIsNotDressedAtCoarse(t *testing.T) {
	w := floor(world.Stone)
	o := floorCell.Origin()
	// A row of dirt lies along the floor's middle, dressed at every
	// level with its outer layers gone.
	for x := 0; x < CellSize; x++ {
		w.Set(o[0]+x, o[1], o[2]+8, world.Dirt)
	}
	set := NewSetOf(map[world.BlockID]Recipe{
		world.Stone: farPlain{full{"stone", testRed}},
		world.Dirt:  grooved{full{"dirt", Iron}, 2, true},
	})
	if got := set.Dressing(w, o[0], o[1], o[2]); got != DressedNear {
		t.Errorf("a block of a recipe that is plain at Coarse is %v, want DressedNear", got)
	}
	if got := set.Dressing(w, o[0], o[1], o[2]+8); got != DressedAll {
		t.Errorf("a block of any other recipe is %v, want DressedAll", got)
	}
	if got := set.Dressing(w, o[0], o[1]+3, o[2]); got != NotDressed {
		t.Errorf("air is %v, want NotDressed", got)
	}
	in := Inputs{Set: set}
	fine, coarse := Build(w, in, floorCell, Fine), Build(w, in, floorCell, Coarse)
	if fine.Blocks != CellSize*CellSize {
		t.Errorf("at Fine %d blocks are dressed, want all %d", fine.Blocks, CellSize*CellSize)
	}
	if coarse.Blocks != CellSize {
		t.Errorf("at Coarse %d blocks are dressed, want the %d of dirt", coarse.Blocks, CellSize)
	}
	for _, q := range coarse.Shell {
		if q.Mat == testRed {
			t.Fatalf("at Coarse there is a quad of the stone's detail: %+v", q)
		}
	}
	// The dirt's north and south sides meet the stone, which hides them
	// in the chunk's mesh; its cubes there are whole (the sides are not
	// open), so nothing shows of the stone. The cell is closed.
	checkClosed(t, w, DressAt(w, set, floorCell, Coarse), Coarse, coarse.Shell)
	checkClosed(t, w, DressAt(w, set, floorCell, Fine), Fine, fine.Shell)
}

// After an edit the client forgets the cells of CellsNear, and keeps the
// others. A kept cell must be what a fresh Build gives: also for an edit
// two blocks from the cell, across a border, on a diagonal.
func TestAnEditChangesOnlyTheCellsNearIt(t *testing.T) {
	set := NewSetOf(map[world.BlockID]Recipe{world.Stone: grooved{full{"stone", testRed}, 1, false}})
	in := Inputs{Set: set}
	o := floorCell.Origin()
	var cells []Cell
	for dy := -1; dy <= 1; dy++ {
		for dz := -1; dz <= 1; dz++ {
			for dx := -1; dx <= 1; dx++ {
				cells = append(cells, Cell{floorCell[0] + dx, floorCell[1] + dy, floorCell[2] + dz})
			}
		}
	}
	changed, far := 0, 0
	for _, b := range []world.BlockID{world.Dirt, world.Air, world.Water} {
		// Edits at and near the corner where eight cells meet, and along
		// the wall.
		for _, e := range [][3]int{{0, 2, 5}, {1, 2, 5}, {2, 3, 6}, {-1, 2, 5}, {-2, 4, 6}, {-3, 2, 5}, {1, 1, 4}, {2, 1, 7}, {-2, 7, 7}, {CellSize + 1, 1, 4}, {CellSize + 2, 7, 4}, {5, 0, 3}, {5, 1, 3}, {5, 2, 3}, {15, 2, 7}, {17, 3, 8}} {
			w := wall()
			at := [3]int{o[0] + e[0], o[1] + e[1], o[2] + e[2]}
			before := map[Cell]*CellMesh{}
			for _, c := range cells {
				before[c] = Build(w, in, c, Fine)
			}
			w.Set(at[0], at[1], at[2], b)
			near := map[Cell]bool{}
			for _, c := range CellsNear([][3]int{at}) {
				near[c] = true
			}
			for _, c := range cells {
				same := reflect.DeepEqual(before[c], Build(w, in, c, Fine))
				if !same {
					changed++
					if c.Distance([3]float64{float64(at[0]) + 0.5, float64(at[1]) + 0.5, float64(at[2]) + 0.5}) >= 1 {
						far++
					}
				}
				if !same && !near[c] {
					t.Errorf("%v put at %v changes cell %v, which CellsNear does not name", b, e, c)
				}
			}
		}
	}
	if changed == 0 || far == 0 {
		t.Errorf("%d cells changed, %d of them more than a block from the edit: the test tests nothing", changed, far)
	}
	// The list itself: sorted, each once, EditReach on every axis.
	got := CellsNear([][3]int{{o[0] + 1, o[1] + 20, o[2] + 14}, {o[0] + 1, o[1] + 20, o[2] + 14}})
	want := []Cell{{55, 5, 56}, {56, 5, 56}, {55, 5, 57}, {56, 5, 57}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("CellsNear: %v, want %v", got, want)
	}
	if len(CellsNear([][3]int{{o[0] + 2, o[1] + 20, o[2] + 13}})) != 1 || CellsNear(nil) != nil {
		t.Error("CellsNear names cells further than EditReach, or some for no edit")
	}
}

// nosy claims a block by a block that only touches its corner.
type nosy struct{ full }

func (nosy) Claims(c *Context) bool { return c.At(1, 1, 0) == world.Air }

// Claims may read only the block and the six that touch its sides: the
// chunk mesher splits a chunk's faces by it, and an edit meshes again no
// chunk on a diagonal.
func TestClaimsReadsOnlyTheBlocksThatTouchItsSides(t *testing.T) {
	w := floor(world.Stone)
	o := floorCell.Origin()
	ok := NewSetOf(map[world.BlockID]Recipe{world.Stone: grooved{full{"stone", testRed}, 1, true}})
	if r, c := ok.For(w, o[0]+3, o[1], o[2]+3); r == nil || c.At(1, 1, 1) != world.Air {
		t.Error("Dress may read a block on a diagonal")
	}
	defer func() {
		if recover() == nil {
			t.Error("a Claims that reads a block on a diagonal does not panic")
		}
	}()
	NewSetOf(map[world.BlockID]Recipe{world.Stone: nosy{full{"stone", testRed}}}).For(w, o[0]+3, o[1], o[2]+3)
}

// counted is a Light that counts how often it is asked.
type counted struct{ n *int }

func (c counted) At([3]float32, int) [3]uint8 { *c.n++; return [3]uint8{232, 0, 0} }

// One job is one chunk's cells with one Light; it gives only the parts
// asked for, and stops within a cell when it is called off.
func TestBuildChunk(t *testing.T) {
	w := floor(world.Stone)
	o := floorCell.Origin()
	for z := 0; z < CellSize; z++ { // a second cell of the chunk
		for x := 0; x < CellSize; x++ {
			w.Set(o[0]+CellSize+x, o[1], o[2]+z, world.Stone)
		}
	}
	dot, err := ReadPiece("dot.json", []byte(`{"$schema_version": 1, "name": "dot", "size": [2, 2, 2], "anchor": [0, 0, 0],
		"palette": [{"key": "a", "material": "iron"}], "layers": [["aa", "aa"], ["aa", "aa"]]}`))
	if err != nil {
		t.Fatal(err)
	}
	lib, _ := NewLibrary(dot)
	lights, asked := 0, 0
	in := Inputs{Set: NewSetOf(map[world.BlockID]Recipe{world.Stone: sunk{full{"stone", testRed}}}), Pieces: lib, PaletteRows: 1,
		Light: func(cx, cy, cz int) Light {
			if [3]int{cx, cy, cz} != floorCell.Chunk() {
				t.Errorf("the light of chunk %d, %d, %d was asked for", cx, cy, cz)
			}
			lights++
			return counted{&asked}
		}}
	next := Cell{floorCell[0] + 1, floorCell[1], floorCell[2]}
	jobs := []Job{{floorCell, Full, PartsAll}, {next, Full, PartPieces}, {next, Coarse, PartShell}}
	got := BuildChunk(context.Background(), w, in, floorCell.Chunk(), jobs)
	if len(got) != 3 || lights != 1 || asked == 0 {
		t.Fatalf("%d meshes from %d Lights asked %d times, want 3 from 1", len(got), lights, asked)
	}
	whole := Build(w, in, next, Full)
	if got[1].Shell != nil || got[1].ShellArrays != nil || !reflect.DeepEqual(got[1].Pieces, whole.Pieces) || len(got[1].Pieces) == 0 || got[1].Parts != PartPieces {
		t.Errorf("a job for the pieces alone: %d shell quads and %d of pieces, want 0 and %d", len(got[1].Shell), len(got[1].Pieces), len(whole.Pieces))
	}
	if got[2].Pieces != nil || len(got[2].Shell) == 0 || got[2].Blocks != CellSize*CellSize || got[2].Faces == 0 {
		t.Errorf("a job for the shell alone: %+v", got[2])
	}
	// The floor's top and bottom, and the two ends the next cell's floor
	// does not hide.
	if want := 2*CellSize*CellSize + 3*CellSize; got[0].Faces != want {
		t.Errorf("%d sides of the floor's blocks can be seen, want %d", got[0].Faces, want)
	}
	if n := 0; true {
		for _, a := range got[0].ShellArrays {
			n += a.Quads()
		}
		if n != len(got[0].Shell) || len(got[0].PieceArrays) == 0 {
			t.Errorf("the vertex arrays hold %d of %d shell quads, and the pieces %d arrays", n, len(got[0].Shell), len(got[0].PieceArrays))
		}
	}
	// Called off before it starts, and in the middle of the second cell.
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if got := BuildChunk(ctx, w, in, floorCell.Chunk(), jobs); len(got) != 0 {
		t.Errorf("called off before the start: %d meshes", len(got))
	}
	ctx, cancel = context.WithCancel(context.Background())
	first := true
	in.Light = func(int, int, int) Light { return FlatLight{} }
	in.Set = NewSetOf(map[world.BlockID]Recipe{world.Stone: stopper{sunk{full{"stone", testRed}}, func(c *Context) {
		if c.X > next.Origin()[0] && first { // past the first cell's rim
			first = false
			cancel()
		}
	}}})
	got = BuildChunk(ctx, w, in, floorCell.Chunk(), []Job{{floorCell, Fine, PartsAll}, {next, Fine, PartsAll}, {floorCell, Coarse, PartsAll}})
	if len(got) != 1 || got[0].Cell != floorCell || len(got[0].Shell) == 0 {
		t.Errorf("called off in the second cell: %d meshes, want the first cell's alone", len(got))
	}
	cancel()
	defer func() {
		if recover() == nil {
			t.Error("a cell of another chunk does not panic")
		}
	}()
	BuildChunk(context.Background(), w, in, floorCell.Chunk(), []Job{{Cell{1, 1, 1}, Fine, PartsAll}})
}

// stopper runs a function before it dresses a block of the cell proper.
type stopper struct {
	sunk
	before func(*Context)
}

func (s stopper) Dress(c *Context, out *Block) {
	if c.Y == floorCell.Origin()[1] {
		s.before(c)
	}
	s.sunk.Dress(c, out)
}

// Between Full and Fine only the pieces are made again.
func TestRemake(t *testing.T) {
	for _, c := range []struct {
		from, to Level
		want     Parts
	}{
		{Plain, Full, PartsAll}, {Plain, Fine, PartsAll}, {Plain, Coarse, PartShell},
		{Fine, Full, PartPieces}, {Full, Fine, PartPieces},
		{Coarse, Fine, PartsAll}, {Full, Coarse, PartsAll}, {Fine, Coarse, PartsAll},
		{Fine, Fine, 0}, {Coarse, Coarse, 0}, {Coarse, Plain, PartShell}, {Full, Plain, PartsAll},
	} {
		if got := Remake(c.from, c.to); got != c.want {
			t.Errorf("from %v to %v: parts %b, want %b", c.from, c.to, got, c.want)
		}
	}
}

// The vertex arrays are two triangles a quad with no index array, and a
// large mesh is cut into arrays one upload can take.
func TestVertices(t *testing.T) {
	w := floor(world.Stone)
	m := Build(w, Inputs{Set: NewSetOf(map[world.BlockID]Recipe{world.Stone: full{"stone", testRed}})}, floorCell, Fine)
	if m.ShellArrays != nil {
		t.Error("vertex arrays were made without a palette")
	}
	const rows = 4
	arrays := vertices(m.Shell, rows, 1000)
	if want := (len(m.Shell) + 999) / 1000; len(arrays) != want {
		t.Fatalf("%d arrays for %d quads, want %d", len(arrays), len(m.Shell), want)
	}
	i := 0
	for _, a := range arrays {
		if a.Quads() > 1000 || len(a.UVs) != a.Quads()*12 || len(a.Colours) != a.Quads()*24 || a.Bytes() != a.Quads()*144 {
			t.Fatalf("an array of %d quads, %d texture coordinates, %d colour bytes, %d bytes", a.Quads(), len(a.UVs), len(a.Colours), a.Bytes())
		}
		for k := 0; k < a.Quads(); k, i = k+1, i+1 {
			q := &m.Shell[i]
			c := q.Corners()
			for v, corner := range [6]int{0, 1, 2, 0, 2, 3} {
				if got := [3]float32(a.Positions[k*18+v*3:]); got != c[corner] {
					t.Fatalf("quad %d vertex %d is at %v, want corner %d at %v", i, v, got, corner, c[corner])
				}
				if got := [3]uint8(a.Colours[k*24+v*4:]); got != q.Light[corner] || a.Colours[k*24+v*4+3] != 255 {
					t.Fatalf("quad %d vertex %d has light %v, want %v", i, v, got, q.Light[corner])
				}
			}
			if u, v := PaletteUV(q.Mat, rows); a.UVs[k*12] != u || a.UVs[k*12+11] != v {
				t.Fatalf("quad %d has the wrong palette coordinate", i)
			}
		}
	}
	if i != len(m.Shell) {
		t.Errorf("the arrays hold %d quads of %d", i, len(m.Shell))
	}
	if Vertices(nil, rows) != nil {
		t.Error("no quads give arrays")
	}
	// raylib's index arrays are 16 bits: this is why there is none.
	if ArrayQuads*6 > math.MaxInt32 || QuadBytes != 144 {
		t.Error("QuadBytes is not 6 vertices of 24 bytes")
	}
}

// The budget's edge: a cell is not made and freed again and again, and
// every frame can upload something.
func TestTheBudgetOfAPolicy(t *testing.T) {
	for q := Low; q <= Ultra; q++ {
		p := PolicyFor(q)
		if p.UploadBytes < ArrayQuads*QuadBytes {
			t.Errorf("%v: a frame's upload budget of %d bytes is under one array (%d)", q, p.UploadBytes, ArrayQuads*QuadBytes)
		}
		if p.Jobs < 1 || p.Refill <= 0 || p.Refill >= 100 || p.MaxQuads <= 0 {
			t.Errorf("%v: policy %+v", q, p)
		}
		inf := math.Inf(1)
		if !p.Fits(190, inf) {
			t.Errorf("%v: with nothing dropped a cell is not made", q)
		}
		if p.Fits(120, 120) || p.Fits(150, 120) || !p.Fits(100, 120) {
			t.Errorf("%v: only a cell nearer than the frontier is made", q)
		}
		if p.Refilled(p.MaxQuads) || p.Refilled(p.MaxQuads*p.Refill/100) || !p.Refilled(p.MaxQuads*p.Refill/100-1) {
			t.Errorf("%v: the refill mark is not at %d hundredths", q, p.Refill)
		}
	}
	if PolicyFor(Off).Fits(0, math.Inf(1)) {
		t.Error("detail off: a cell is made")
	}
}
