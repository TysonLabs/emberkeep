package detail

import (
	"fmt"
	"math"
	"os"
	"reflect"
	"sync"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/world"
)

// TestMain turns the shell's joins OFF for this package's tests, and each
// test of the joins turns them on for itself (JoinShell).
//
// Why: three tests of the contract in detail_test.go, which is not the
// mesher's file to change, count the quads of the first, plain mesher:
// one for every cube face (TestTheShellOfAFloorHasOnlyTheFacesThatShow,
// TestABlockWithoutDetailShowsThroughAGap,
// TestTheFaceOnABorderIsDrawnByTheCellWithTheGap). With joins a floor is
// 6 quads, not 36,864. Until those three count cube faces and not quads,
// they hold for the shell with each face on its own, and the tests here
// hold the same things, and the others of detail_test.go, with joins on
// (TestTheContractHoldsWithJoins). The game always joins.
func TestMain(m *testing.M) {
	joinShell = false
	os.Exit(m.Run())
}

// JoinShell turns the shell's joins on or off until the test ends. It is
// exported for the tests with the game's own light in meshbench_test.go.
func JoinShell(tb testing.TB, on bool) {
	tb.Helper()
	old := joinShell
	joinShell = on
	tb.Cleanup(func() { joinShell = old })
}

// MeshShell is meshShell, for meshbench_test.go.
func MeshShell(d *Dressed, light Light, level Level) []Quad { return meshShell(d, light, level) }

// CubeFaces is how many cube faces at a level the quads cover.
func CubeFaces(quads []Quad, level Level) int {
	unit := 2
	if level == Coarse {
		unit = 4
	}
	n := 0
	for i := range quads {
		n += int(quads[i].W) / unit * int(quads[i].H) / unit
	}
	return n
}

// SameLook compares a shell with joins to the shell of the same cell
// with each cube face on its own: every cube face must be covered once,
// by a quad of its material, and at each of its four corners the light
// the joined quad shows there (two triangles, corners 0 1 2 and 0 2 3,
// in a straight line between their corners) must be the face's own. It
// gives the largest difference, in steps of 255.
func SameLook(joined, each []Quad, level Level) (worst float64, err error) {
	unit := 2
	if level == Coarse {
		unit = 4
	}
	type face struct {
		at   [3]int16
		side uint8
	}
	own := map[face]*Quad{}
	for i := range each {
		q := &each[i]
		if int(q.W) != unit || int(q.H) != unit {
			return 0, fmt.Errorf("the shell without joins has a quad of %d by %d voxels", q.W, q.H)
		}
		if own[face{q.At, q.Side}] != nil {
			return 0, fmt.Errorf("the shell without joins has two faces at %v side %d", q.At, q.Side)
		}
		own[face{q.At, q.Side}] = q
	}
	covered := 0
	for i := range joined {
		q := &joined[i]
		s := &Sides[q.Side]
		wide, high := int(q.W)/unit, int(q.H)/unit
		if int(q.W)%unit != 0 || int(q.H)%unit != 0 {
			return 0, fmt.Errorf("quad %+v is not whole cubes", *q)
		}
		for j := 0; j < high; j++ {
			for i := 0; i < wide; i++ {
				at := q.At
				at[s.RightAxis] += int16(i * unit)
				at[s.UpAxis] += int16(j * unit)
				f := own[face{at, q.Side}]
				if f == nil {
					return 0, fmt.Errorf("quad %+v covers a face at %v that the shell without joins does not have, or covers it twice", *q, at)
				}
				delete(own, face{at, q.Side})
				covered++
				if f.Mat != q.Mat {
					return 0, fmt.Errorf("quad %+v of %s covers a face of %s", *q, q.Mat.Def().Name, f.Mat.Def().Name)
				}
				for k, c := range [4][2]int{{0, 0}, {1, 0}, {1, 1}, {0, 1}} {
					// Where the face's corner is in the quad, along its
					// right and up.
					r, t := i+c[0], j+c[1]
					if s.Right[s.RightAxis] < 0 {
						r = wide - (i + 1 - c[0])
					}
					if s.Up[s.UpAxis] < 0 {
						t = high - (j + 1 - c[1])
					}
					fr, ft := float64(r)/float64(wide), float64(t)/float64(high)
					for ch := 0; ch < 3; ch++ {
						l := func(n int) float64 { return float64(q.Light[n][ch]) }
						shown := l(0) + (l(1)-l(0))*fr + (l(2)-l(1))*ft
						if fr < ft {
							shown = l(0) + (l(2)-l(3))*fr + (l(3)-l(0))*ft
						}
						worst = max(worst, math.Abs(shown-float64(f.Light[k][ch])))
					}
				}
			}
		}
	}
	if len(own) != 0 {
		return 0, fmt.Errorf("the joined shell leaves %d of %d faces out", len(own), len(each))
	}
	return worst, nil
}

// Slack is the most SameLook may give: shadeSlack, and the half step by
// which the corner of a face on its own is rounded.
const Slack = shadeSlack/4.0 + 0.5

// Test recipes, as the Keep's might be: pattern counted on the world's
// grid of cubes, variety by material, little taken out.

// Courses is stone in courses four cubes high, of stones sixteen long in
// three greys, with flush lines of mortar between them. An upright line
// stops one cube short of the line under it: where two lines one cube
// wide cross, Grid.coarse would leave a dot of mortar at 12 cm.
type Courses struct{}

func (Courses) Name() string         { return "test.courses" }
func (Courses) Claims(*Context) bool { return true }
func (Courses) Dress(c *Context, out *Block) {
	for y := 0; y < Cubes; y++ {
		wy := c.Y*Cubes + y
		course := floorDiv(wy, 4)
		for z := 0; z < Cubes; z++ {
			for x := 0; x < Cubes; x++ {
				along := c.X*Cubes + x + c.Z*Cubes + z + course&1*8
				m := [4]Material{Stone, StoneLight, Stone, StoneDark}[Hash(floorDiv(along, 16), course, 0, 0x57)&3]
				if wy&3 == 0 || along&15 == 0 && wy&3 != 1 {
					m = Mortar
				}
				out.Grid.Set(x, y, z, m)
			}
		}
	}
}

// Panels is plaster set back one cube on every open side, with a rail of
// dark timber that stands proud along the foot of every third layer of
// blocks, and here and there a lit pane.
type Panels struct{}

func (Panels) Name() string         { return "test.panels" }
func (Panels) Claims(*Context) bool { return true }
func (Panels) Dress(c *Context, out *Block) {
	out.Grid.Fill(Plaster)
	rail := c.Y%3 == 0
	if rail {
		out.Grid.Box([3]int{0, 0, 0}, [3]int{Cubes, 2, Cubes}, TimberDark)
	}
	pane := c.Hash(0x9a)%7 == 0
	for i := range Sides {
		s := &Sides[i]
		if s.Axis == 1 || !c.Open(s.Normal[0], s.Normal[1], s.Normal[2]) {
			continue
		}
		// The outermost layer of cubes on this side, and the one behind.
		lo, hi := [3]int{}, [3]int{Cubes, Cubes, Cubes}
		back := lo
		if rail {
			lo[1] = 2
		}
		if s.Normal[s.Axis] > 0 {
			lo[s.Axis], back[s.Axis] = Cubes-1, Cubes-2
		} else {
			hi[s.Axis], back[s.Axis] = 1, 1
		}
		out.Grid.Box(lo, hi, Empty)
		if pane {
			back[s.RightAxis], back[1] = 2, 3
			far := [3]int{back[0] + 1, 7, back[2] + 1}
			far[s.RightAxis] = 6
			out.Grid.Box(back, far, GlassLit)
		}
	}
}

// Tiles is roof tiles four cubes square in three reds.
type Tiles struct{}

func (Tiles) Name() string         { return "test.tiles" }
func (Tiles) Claims(*Context) bool { return true }
func (Tiles) Dress(c *Context, out *Block) {
	for y := 0; y < Cubes; y++ {
		for z := 0; z < Cubes; z++ {
			for x := 0; x < Cubes; x++ {
				row := floorDiv(c.Y*Cubes+y, 4)
				along := floorDiv(c.X*Cubes+x+c.Z*Cubes+z+row&1*2, 4)
				out.Grid.Set(x, y, z, [4]Material{RoofTile, RoofTileLit, RoofTile, RoofTileDim}[Hash(along, row, 0, 0x71)&3])
			}
		}
	}
}

// SampleSet dresses stone as Courses, planks as Panels and brick as Tiles.
func SampleSet() *Set {
	return NewSetOf(map[world.BlockID]Recipe{world.Stone: Courses{}, world.Planks: Panels{}, world.Brick: Tiles{}})
}

// CornerWall is a wall as the Keep has them, in the cell SampleCell: 16
// blocks long, 7 high and 2 thick, of stone with three layers of planks
// in it, on a ground of dirt, with a second wall that meets it at a
// corner. It runs on into the cells beside it.
func CornerWall() *world.World {
	w := new(world.World)
	o := SampleCell.Origin()
	for x := -8; x < CellSize+8; x++ {
		for z := -8; z < CellSize+8; z++ {
			w.Set(o[0]+x, o[1], o[2]+z, world.Dirt)
		}
	}
	put := func(x, y, z int) {
		b := world.Stone
		if y >= 4 && y < 7 {
			b = world.Planks
		}
		w.Set(o[0]+x, o[1]+y, o[2]+z, b)
	}
	for y := 1; y < 8; y++ {
		for x := -4; x < CellSize+4; x++ {
			put(x, y, 5)
			put(x, y, 6)
		}
		for z := 7; z < CellSize+4; z++ {
			put(9, y, z)
			put(10, y, z)
		}
	}
	return w
}

// SampleCell is the cell the test worlds are built in.
var SampleCell = floorCell

// House is a small house that fills most of SampleCell: a footing of
// stone, walls of planks with a doorway and windows, a floor, a stepped
// roof of brick with a chimney, and a torch by the door, on a ground of
// dirt with a stone path.
func House() *world.World {
	w := new(world.World)
	o := SampleCell.Origin()
	set := func(x, y, z int, b world.BlockID) { w.Set(o[0]+x, o[1]+y, o[2]+z, b) }
	for x := -8; x < CellSize+8; x++ {
		for z := -8; z < CellSize+8; z++ {
			b := world.Dirt
			if x >= 6 && x < 9 && z > 12 {
				b = world.Stone
			}
			set(x, 0, z, b)
		}
	}
	const x0, x1, z0, z1 = 2, 14, 2, 12 // the house's walls, x1 and z1 not included
	for y := 1; y < 9; y++ {
		for x := x0; x < x1; x++ {
			for z := z0; z < z1; z++ {
				edge := x == x0 || x == x1-1 || z == z0 || z == z1-1
				switch {
				case !edge && y == 1:
					set(x, y, z, world.Planks) // the floor
				case !edge:
				case y < 3:
					set(x, y, z, world.Stone)
				case y < 5 && z == z1-1 && (x == 7 || x == 8):
					// the doorway
				case y == 5 && (x+z)%4 == 1:
					// a window
				default:
					set(x, y, z, world.Planks)
				}
			}
		}
	}
	for step := 0; step < 6; step++ { // the roof, a step a layer
		for x := x0 - 1; x <= x1; x++ {
			set(x, 9+step, z0-1+step, world.Brick)
			set(x, 9+step, z1-step, world.Brick)
			if step > 0 && (x == x0 || x == x1-1) { // the gable
				for z := z0 + step; z < z1-step; z++ {
					set(x, 8+step, z, world.Planks)
				}
			}
		}
	}
	for y := 9; y < 16; y++ {
		set(4, y, 6, world.Stone) // the chimney
	}
	set(9, 3, z1, world.Torch)
	return w
}

// stage lights points as the game's Lighter does, in its three ways at
// once: broad, slow patches in the sky's light, a shadow with a sharp
// edge that runs askew over everything, and the pool of a lamp, which is
// one brightness a block.
type stage struct{ lamp [3]float32 }

func (s stage) At(p [3]float32, _ int) [3]uint8 {
	x, y, z := float64(p[0]), float64(p[1]), float64(p[2])
	tone := 0.97 + 0.05*math.Sin(x/9+z/14) + 0.03*math.Sin(z/5-x/11)
	var sun float64
	if x+0.6*y-0.3*z > float64(s.lamp[0]+0.6*s.lamp[1]-0.3*s.lamp[2]) {
		sun = 150 * tone
	}
	far := math.Abs(math.Floor(x)-float64(s.lamp[0])) + math.Abs(math.Floor(y)-float64(s.lamp[1])) + math.Abs(math.Floor(z)-float64(s.lamp[2]))
	return [3]uint8{uint8(215*tone + 0.5), uint8(sun + 0.5), uint8(math.Pow(max(9-far, 0)/9, 2) * 254)}
}

// stageAt is a stage with its lamp, and its shadow's edge, at a place in
// SampleCell.
func stageAt(x, y, z int) stage {
	o := SampleCell.Origin()
	return stage{[3]float32{float32(o[0] + x), float32(o[1] + y), float32(o[2] + z)}}
}

// A shell with joins shows the grid's light at every cube corner: under
// a lamp's pool at the middle of a wall, across a shadow's edge and over
// slow patches, at both levels, it is the shell without joins to within
// Slack, face for face, and far fewer quads.
func TestAJoinedShellLooksAsItsCubesDo(t *testing.T) {
	worlds := map[string]*world.World{"wall": CornerWall(), "house": House()}
	for name, w := range worlds {
		for _, light := range []Light{FlatLight{}, stageAt(6, 4, 8)} {
			for _, level := range []Level{Fine, Coarse} {
				d := Dress(w, SampleSet(), SampleCell)
				each := meshShell(d, light, level)
				JoinShell(t, true)
				joined := meshShell(d, light, level)
				JoinShell(t, false)
				worst, err := SameLook(joined, each, level)
				if err != nil {
					t.Fatalf("%s, %T, %v: %v", name, light, level, err)
				}
				if worst > Slack {
					t.Errorf("%s, %T, %v: a joined quad's light is %.2f steps from its cube's, over %.2f", name, light, level, worst, Slack)
				}
				if len(joined)*3 > len(each) {
					t.Errorf("%s, %T, %v: %d quads joined of %d faces: joins do little", name, light, level, len(joined), len(each))
				}
				t.Logf("%s, %T, %v: %d faces, %d quads joined (%.1f a side seen), light within %.2f steps", name, light, level, len(each), len(joined), float64(len(joined))/float64(d.Faces), worst)
			}
		}
	}
}

// The lamp's pool and the shadow's edge are still there after the joins:
// along the wall the light of the quads' corners changes as the grid's
// does, and is not smoothed away.
func TestJoinsKeepTheLampsPoolAndTheShadowsEdge(t *testing.T) {
	JoinShell(t, true)
	light := stageAt(6, 4, 8)
	m := meshShell(Dress(CornerWall(), SampleSet(), SampleCell), light, Fine)
	lamps, suns := map[uint8]bool{}, map[bool]bool{}
	for _, q := range m {
		if q.Side != 4 || q.Mat.Def().Glow { // the wall's south face
			continue
		}
		for _, l := range q.Light {
			lamps[l[2]] = true
			suns[l[1] != 0] = true
		}
	}
	if len(lamps) < 6 {
		t.Errorf("the wall under the lamp has %d brightnesses of lamp light, want its pool, a step a block", len(lamps))
	}
	if !suns[true] || !suns[false] {
		t.Errorf("the wall has no shadow's edge: in the sun %v, in the shadow %v", suns[true], suns[false])
	}
}

// The budget of docs/detail.md in even light: on a wall as the Keep has
// them, with a corner and a second material, a shell has at most
// ShellBudget quads for each side of a block that can be seen. The same
// in the game's own light is TestTheShellHoldsItsBudgetInTheGamesLight.
func TestTheShellHoldsItsBudget(t *testing.T) {
	JoinShell(t, true)
	for _, level := range []Level{Coarse, Fine, Full} {
		m := Build(CornerWall(), Inputs{Set: SampleSet()}, SampleCell, level)
		if m.Faces == 0 {
			t.Fatal("the wall has no side that can be seen")
		}
		if most := ShellBudget[level] * m.Faces; len(m.Shell) > most {
			t.Errorf("%v: %d quads for %d sides, over the budget of %d", level, len(m.Shell), m.Faces, most)
		}
		t.Logf("%v: %d quads for %d sides seen: %.2f a side, budget %d", level, len(m.Shell), m.Faces, float64(len(m.Shell))/float64(m.Faces), ShellBudget[level])
	}
}

// The tests of the contract that must hold for any mesher hold with
// joins on: every cell is closed by itself, the face on a border is
// drawn once, by the cell with the gap, an edit changes only the cells
// near it, and two builds are the same. (detail_test.go runs them with
// each face on its own: TestMain.)
func TestTheContractHoldsWithJoins(t *testing.T) {
	JoinShell(t, true)
	w := wall()
	for _, g := range []grooved{{full{"stone", testRed}, 1, true}, {full{"stone", testRed}, 1, false}, {full{"stone", testRed}, 2, true}, {full{"stone", testRed}, 2, false}} {
		set := NewSetOf(map[world.BlockID]Recipe{world.Stone: g})
		for _, cell := range []Cell{floorCell, {floorCell[0] + 1, floorCell[1], floorCell[2]}, {floorCell[0] - 1, floorCell[1], floorCell[2]}, {floorCell[0], floorCell[1], floorCell[2] + 1}} {
			for _, level := range []Level{Coarse, Fine} {
				for _, light := range []Light{FlatLight{}, stageAt(6, 4, 8)} {
					d := Dress(w, set, cell)
					checkClosed(t, w, d, level, meshShell(d, light, level))
				}
			}
		}
	}
	for _, cell := range []Cell{SampleCell, {SampleCell[0] + 1, SampleCell[1], SampleCell[2]}, {SampleCell[0], SampleCell[1], SampleCell[2] + 1}} {
		for name, w := range map[string]*world.World{"wall": CornerWall(), "house": House()} {
			for _, level := range []Level{Coarse, Fine} {
				d := Dress(w, SampleSet(), cell)
				if d.Count == 0 && cell == SampleCell {
					t.Fatalf("the %s has no dressed block", name)
				}
				checkClosed(t, w, d, level, meshShell(d, stageAt(6, 4, 8), level))
			}
		}
	}

	// The face on a border: TestTheFaceOnABorderIsDrawnByTheCellWithTheGap,
	// counted in cube faces.
	two := new(world.World)
	o := floorCell.Origin()
	two.Set(o[0]+CellSize-1, o[1]+3, o[2]+3, world.Stone)
	two.Set(o[0]+CellSize, o[1]+3, o[2]+3, world.Stone)
	in := Inputs{Set: NewSetOf(map[world.BlockID]Recipe{world.Stone: grooved{full{"stone", testRed}, 1, false}})}
	whole, gap := Build(two, in, floorCell, Fine), Build(two, in, Cell{floorCell[0] + 1, floorCell[1], floorCell[2]}, Fine)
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
	if n := count(whole, 0, CellSize*Voxels); n != 0 {
		t.Errorf("the cell of the whole block draws %d faces on the border, want 0", n)
	}
	if n, want := count(gap, 0, 0), Cubes*Cubes-(Cubes-2)*(Cubes-2); n != want {
		t.Errorf("the cell with the gaps draws %d faces of the next cell's block, want %d", n, want)
	}
	if n := count(gap, 1, 0); n != 0 {
		t.Errorf("the cell with the gaps draws %d of its own faces against the next cell's block, want 0", n)
	}

	// An edit: TestAnEditChangesOnlyTheCellsNearIt. The creases read the
	// cubes of the rim, which is no further than the rim's recipes are.
	var cells []Cell
	for dy := -1; dy <= 1; dy++ {
		for dz := -1; dz <= 1; dz++ {
			for dx := -1; dx <= 1; dx++ {
				cells = append(cells, Cell{floorCell[0] + dx, floorCell[1] + dy, floorCell[2] + dz})
			}
		}
	}
	changed := 0
	for _, b := range []world.BlockID{world.Dirt, world.Air} {
		for _, e := range [][3]int{{0, 2, 5}, {1, 2, 5}, {-2, 4, 6}, {1, 1, 4}, {CellSize + 2, 7, 4}, {5, 1, 3}, {17, 3, 8}} {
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
				if same := reflect.DeepEqual(before[c], Build(w, in, c, Fine)); !same {
					changed++
					if !near[c] {
						t.Errorf("%v put at %v changes cell %v, which CellsNear does not name", b, e, c)
					}
				}
			}
		}
	}
	if changed == 0 {
		t.Error("no cell changed: the test of an edit tests nothing")
	}
}

// The mesher keeps its large tables from one cell to the next. What it
// gives must not depend on what it meshed before, at which level, or on
// which goroutine: run with -race.
func TestTheShellIsTheSameWhateverWasMeshedBefore(t *testing.T) {
	JoinShell(t, true)
	shellers = sync.Pool{New: func() any { return new(sheller) }}
	set := SampleSet()
	house, wall := House(), CornerWall()
	light := stageAt(6, 4, 8)
	first := map[Level][]Quad{}
	for _, level := range []Level{Fine, Coarse} {
		first[level] = meshShell(Dress(house, set, SampleCell), light, level)
		if len(first[level]) == 0 {
			t.Fatalf("%v: the house has no quads", level)
		}
	}
	for i := 0; i < 3; i++ {
		meshShell(Dress(wall, set, SampleCell), FlatLight{}, Fine)
		meshShell(Dress(wall, set, Cell{SampleCell[0] + 1, SampleCell[1], SampleCell[2]}), light, Coarse)
		for _, level := range []Level{Coarse, Fine} {
			if got := meshShell(Dress(house, set, SampleCell), light, level); !reflect.DeepEqual(got, first[level]) {
				t.Fatalf("%v: the house's shell differs after other cells were meshed", level)
			}
		}
	}
	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for _, level := range []Level{Fine, Coarse, Fine} {
				if got := meshShell(Dress(house, set, SampleCell), light, level); !reflect.DeepEqual(got, first[level]) {
					t.Errorf("%v: the house's shell differs when cells are meshed side by side", level)
				}
			}
		}()
	}
	wg.Wait()
}

// asks is a Light that keeps how often each point was asked for.
type asks map[[4]float32]int

func (a asks) At(p [3]float32, side int) [3]uint8 {
	a[[4]float32{p[0], p[1], p[2], float32(side)}]++
	return [3]uint8{232, 0, 40} // with lamp light: the middles of the blocks' faces are asked for too
}

// Light is asked for once for each point of the grid a slice needs, a
// quarter block apart, and no other, with joins or without, and never
// for a material that glows. That is far fewer than the cube faces.
func TestLightIsAskedOnceAPointOfTheGrid(t *testing.T) {
	for _, join := range []bool{false, true} {
		JoinShell(t, join)
		for name, w := range map[string]*world.World{"house": House(), "wall": CornerWall()} {
			for _, level := range []Level{Fine, Coarse} {
				asked := asks{}
				d := Dress(w, SampleSet(), SampleCell)
				quads := meshShell(d, asked, level)
				o := SampleCell.Origin()
				for p, n := range asked {
					if n != 1 {
						t.Fatalf("%s, joins %v, %v: the light at %v was asked for %d times", name, join, level, p, n)
					}
					for a := 0; a < 3; a++ {
						if q := float64(p[a]-float32(o[a])) * lattice; q != math.Round(q) || q < -2 || q > CellSize*lattice+2 {
							t.Fatalf("%s, joins %v, %v: light was asked for at %v, which is not on the cell's grid", name, join, level, p)
						}
					}
				}
				if faces := CubeFaces(quads, level); level == Fine && len(asked)*10 > faces {
					t.Errorf("%s, joins %v, %v: light was asked for at %d points for %d cube faces", name, join, level, len(asked), faces)
				}
			}
		}
		asked := asks{}
		got := meshShell(Dress(floor(world.Stone), NewSetOf(map[world.BlockID]Recipe{world.Stone: full{"stone", GlassLit}}), floorCell), asked, Fine)
		if len(asked) != 0 {
			t.Errorf("joins %v: light was asked for %d times for a floor that glows", join, len(asked))
		}
		for _, q := range got {
			if q.Light != [4]Code{SelfLit, SelfLit, SelfLit, SelfLit} {
				t.Fatalf("joins %v: a quad of a material that glows has light %v", join, q.Light)
			}
		}
	}
}

// A flat floor of one material in even light is one quad a side, at
// both levels.
func TestAFlatFloorIsSixQuads(t *testing.T) {
	JoinShell(t, true)
	w := floor(world.Stone)
	in := Inputs{Set: NewSetOf(map[world.BlockID]Recipe{world.Stone: full{"stone", testRed}})}
	for _, level := range []Level{Fine, Coarse} {
		m := Build(w, in, floorCell, level)
		if len(m.Shell) != 6 {
			t.Errorf("%v: %d quads, want 6", level, len(m.Shell))
		}
		per := Cubes * Cubes
		if level == Coarse {
			per /= 4
		}
		if got, want := CubeFaces(m.Shell, level), (2*CellSize*CellSize+4*CellSize)*per; got != want {
			t.Errorf("%v: the quads cover %d cube faces, want %d", level, got, want)
		}
	}
}

// A cube corner in a nook has less of the sky's light, and nothing else
// changes: 5, 4 and 3 sixths with one, two and three cubes in the way.
// The crease lies along the foot of a block, and is joined along it.
func TestCreases(t *testing.T) {
	JoinShell(t, true)
	w := floor(world.Stone)
	o := floorCell.Origin()
	// Two blocks on the floor that meet at a corner of the floor's top.
	w.Set(o[0]+5, o[1]+1, o[2]+5, world.Stone)
	w.Set(o[0]+6, o[1]+1, o[2]+6, world.Stone)
	w.Set(o[0]+10, o[1]+1, o[2]+10, world.Stone)
	in := Inputs{Set: NewSetOf(map[world.BlockID]Recipe{world.Stone: full{"stone", testRed}})}
	m := Build(w, in, floorCell, Fine)
	flat := FlatLight{}.At([3]float32{}, 0)
	sky := map[uint8]int{}
	for _, q := range m.Shell {
		for _, l := range q.Light {
			if l[1] != flat[1] || l[2] != flat[2] {
				t.Fatalf("quad %+v: a crease changed the sun's or the lamps' light", q)
			}
			sky[l[0]]++
		}
	}
	want := map[uint8]bool{}
	for nooks := 0; nooks <= 3; nooks++ {
		quarters := (int(flat[0])*4*(nookWhole-nooks) + nookWhole/2) / nookWhole
		want[uint8((quarters+2)/4)] = true
	}
	for v := range sky {
		if !want[v] {
			t.Errorf("a corner has %d of the sky's light, want one of %v", v, want)
		}
	}
	if len(sky) != 4 {
		t.Errorf("the floor with blocks on it has %d brightnesses %v, want 4: open, and one, two and three cubes in the way", len(sky), sky)
	}
	// The crease along the foot of the lone block, on the floor's top
	// (y = 1 block): the strip of faces one cube wide beside each of its
	// four sides is one quad, dark on the block's side.
	strips := 0
	for _, q := range m.Shell {
		if q.Side != 2 || q.At[1] != Voxels {
			continue
		}
		lone := q.At[0] >= 9*Voxels && q.At[0] <= 11*Voxels && q.At[2] >= 9*Voxels && q.At[2] <= 11*Voxels
		// Its two ends, where one cube alone is in the way, are faces
		// of their own: the light there does not run straight on.
		if lone && (q.W == Voxels-4 && q.H == 2 || q.W == 2 && q.H == Voxels-4) {
			dark := 0
			for _, l := range q.Light {
				if l[0] < flat[0] {
					dark++
				}
			}
			if dark == 2 {
				strips++
			}
		}
	}
	if strips != 4 {
		t.Errorf("%d strips of crease, a cube wide, round the foot of the lone block, want 4", strips)
	}
	JoinShell(t, false)
	each := Build(w, in, floorCell, Fine)
	if worst, err := SameLook(m.Shell, each.Shell, Fine); err != nil || worst > Slack {
		t.Errorf("the floor with creases, joined: %.2f steps from its cubes' light, %v", worst, err)
	}
	t.Logf("%d quads joined of %d faces", len(m.Shell), len(each.Shell))
}

// lined is a full block of one material with a line of iron one cube
// high and a band of timber two cubes high round it. (Where half of a
// group of cubes is the line, Grid.coarse takes the material with the
// lower number: use it with plaster.)
type lined struct{ full }

func (l lined) Dress(_ *Context, out *Block) {
	out.Grid.Fill(l.m)
	out.Grid.Box([3]int{0, 1, 0}, [3]int{Cubes, 2, Cubes}, Iron)
	out.Grid.Box([3]int{0, 4, 0}, [3]int{Cubes, 6, Cubes}, Timber)
}

// The 12 cm level comes from the 6 cm grid with nothing for a recipe to
// do (Grid.coarse): every quad at Coarse is whole cubes of 12 cm, a line
// one small cube wide is gone and a band two wide is still there, and
// the wall stands where it did.
func TestCoarseIsMadeFromTheFineGrid(t *testing.T) {
	JoinShell(t, true)
	w := CornerWall()
	in := Inputs{Set: NewSetOf(map[world.BlockID]Recipe{world.Stone: lined{full{"stone", Plaster}}, world.Planks: lined{full{"planks", Plaster}}})}
	fine, coarse := Build(w, in, SampleCell, Fine), Build(w, in, SampleCell, Coarse)
	of := func(m *CellMesh, mat Material) (n int) {
		for _, q := range m.Shell {
			if q.Mat == mat {
				n++
			}
		}
		return n
	}
	if of(fine, Iron) == 0 || of(coarse, Iron) != 0 {
		t.Errorf("a line one cube wide: %d quads at 6 cm and %d at 12 cm, want some and none", of(fine, Iron), of(coarse, Iron))
	}
	if of(fine, Timber) == 0 || of(coarse, Timber) == 0 {
		t.Errorf("a band two cubes wide: %d quads at 6 cm and %d at 12 cm, want some at both", of(fine, Timber), of(coarse, Timber))
	}
	bounds := func(m *CellMesh) (lo, hi [3]int16) {
		lo = [3]int16{math.MaxInt16, math.MaxInt16, math.MaxInt16}
		for _, q := range m.Shell {
			for _, c := range q.Corners() {
				for a := 0; a < 3; a++ {
					v := int16(c[a] * Voxels)
					lo[a], hi[a] = min(lo[a], v), max(hi[a], v)
				}
			}
		}
		return lo, hi
	}
	flo, fhi := bounds(fine)
	clo, chi := bounds(coarse)
	if flo != clo || fhi != chi {
		t.Errorf("the wall at 6 cm is from %v to %v, and at 12 cm from %v to %v", flo, fhi, clo, chi)
	}
	for _, q := range coarse.Shell {
		if q.W%4 != 0 || q.H%4 != 0 || q.At[0]%4 != 0 || q.At[1]%4 != 0 || q.At[2]%4 != 0 {
			t.Fatalf("a quad at 12 cm is not whole cubes of 12 cm: %+v", q)
		}
	}
	if len(coarse.Shell) >= len(fine.Shell) {
		t.Errorf("%d quads at 12 cm and %d at 6 cm", len(coarse.Shell), len(fine.Shell))
	}
}

// The mesher asks whether it was called off once for each layer of
// blocks of each side, and stops at once.
func TestTheShellCanBeCalledOff(t *testing.T) {
	JoinShell(t, true)
	d := Dress(House(), SampleSet(), SampleCell)
	asked := 0
	d.stop = func() bool { asked++; return false }
	if got := meshShell(d, FlatLight{}, Fine); len(got) == 0 {
		t.Fatal("the house has no quads")
	}
	if want := len(Sides) * (CellSize + 1); asked != want {
		t.Errorf("the mesher asked %d times whether it was called off, want %d: once a layer of blocks a side", asked, want)
	}
	for _, after := range []int{0, 1, 40, 101} {
		asked = 0
		d.stop = func() bool { asked++; return asked > after }
		if got := meshShell(d, FlatLight{}, Fine); got != nil || asked != after+1 {
			t.Errorf("called off at the %d. question: %d quads, and it asked %d times", after+1, len(got), asked)
		}
	}
}

// most gives the largest number that fits where there is one.
func TestMost(t *testing.T) {
	for limit := 1; limit <= 40; limit++ {
		for edge := 1; edge <= limit; edge++ {
			asked := 0
			if got := most(limit, func(n int) bool { asked++; return n <= edge }); got != edge {
				t.Fatalf("most(%d) with %d the last that fits: %d", limit, edge, got)
			}
			if asked > 14 {
				t.Fatalf("most(%d) asked %d times", limit, asked)
			}
		}
	}
}
