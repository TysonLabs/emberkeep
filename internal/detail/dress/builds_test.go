package dress

import (
	"math"
	"math/rand"
	"reflect"
	"sync"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/build"
	"github.com/TysonLabs/emberkeep/internal/detail"
	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	"github.com/TysonLabs/emberkeep/internal/world"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
)

func TestBrickKeepsARecipesRules(t *testing.T) { checkRecipe(t, world.Brick) }
func TestStoneKeepsARecipesRules(t *testing.T) { checkRecipe(t, world.Stone) }

// buildsInputs is the recipes of brick, stone and planks and the game's pieces, for a
// world without the Keep: the plots' hearths too.
func buildsInputs(t testing.TB) detail.Inputs {
	t.Helper()
	lib, err := detail.ShippedPieces()
	if err != nil {
		t.Fatal(err)
	}
	places := buildsHearths(detail.Site{})
	return detail.Inputs{Set: detail.NewSetOf(map[world.BlockID]detail.Recipe{world.Brick: builds{}, world.Stone: builds{}, world.Planks: planks{}}, places...), Pieces: lib}
}

// buildsAt gives a block of w as its recipe draws it.
func buildsAt(t testing.TB, set *detail.Set, w *world.World, x, y, z int) *detail.Block {
	t.Helper()
	r, c := set.For(w, x, y, z)
	if r == nil {
		t.Fatalf("the %v at %d, %d, %d is not dressed", w.At(x, y, z), x, y, z)
	}
	out := detail.NewBlock(x, y, z)
	r.Dress(c, out)
	return out
}

// buildsHut builds a child's house at (x, y, z), its lowest corner: 8 by 8
// and 6 high with walls 2 thick, a doorway in the north wall and a window
// in the west one, both 2 wide, a torch hung in the air by the door and a
// lantern at the west side.
func buildsHut(w *world.World, x, y, z int, of func(x, y, z int) world.BlockID) {
	for dy := range 6 {
		for dz := range 8 {
			for dx := range 8 {
				inside := dx >= 2 && dx < 6 && dz >= 2 && dz < 6
				door := dz < 2 && dx >= 3 && dx < 5 && dy < 4
				window := dx < 2 && dz >= 3 && dz < 5 && dy >= 2 && dy < 4
				if inside || door || window {
					continue
				}
				w.Set(x+dx, y+dy, z+dz, of(x+dx, y+dy, z+dz))
			}
		}
	}
	w.Set(x+6, y+3, z-1, world.Torch)
	w.Set(x-1, y+3, z+6, world.Lantern)
}

// A hole in a brick wall frames itself: a pale sill under it, stones on
// end over it, and corner stones up both sides, whose long and short
// sides swap from course to course and meet round the corner.
func TestAHoleInABrickWallFramesItself(t *testing.T) {
	for _, thick := range []int{1, 2} {
		w := new(world.World)
		const x, y, z = 900, 72, 900
		for dx := range 10 {
			for dy := range 8 {
				for dz := range thick {
					if dx < 4 || dx > 5 || dy < 3 || dy > 4 {
						w.Set(x+dx, y+dy, z+dz, world.Brick)
					}
				}
			}
		}
		set := buildsInputs(t).Set
		grid := func(dx, dy int) *detail.Grid { return &buildsAt(t, set, w, x+dx, y+dy, z).Grid }
		for a := range detail.Cubes {
			for _, dx := range []int{4, 5} {
				sill, over := grid(dx, 2), grid(dx, 5)
				for _, b := range []int{6, 7} {
					if m := sill.At(a, b, 0); m != buildsCutCap {
						t.Fatalf("%d thick: the sill has %s at %d, %d", thick, m.Def().Name, a, b)
					}
				}
				for b := range 4 {
					want := buildsCutCorner
					if a%4 == 3 {
						want = buildsCutDark
					}
					if m := over.At(a, b, 0); m != want {
						t.Fatalf("%d thick: over the hole is %s at %d, %d, want stones on end", thick, m.Def().Name, a, b)
					}
				}
			}
		}
		// Up the side of the hole (its west jamb): a corner stone in every
		// course, long and short in turn, and the other way round on the
		// face that looks into the hole.
		jamb := grid(3, 3)
		long := func(at func(i int) detail.Material) int {
			n := 0
			for n < detail.Cubes && at(n) == buildsCutCorner {
				n++
			}
			return n
		}
		for _, course := range []int{0, 1} {
			front := long(func(i int) detail.Material { return jamb.At(7-i, course*4, 0) })
			reveal := long(func(i int) detail.Material { return jamb.At(7, course*4, i) })
			if front < 3 || reveal < 3 || (front > 4) == (reveal > 4) {
				t.Errorf("%d thick: in course %d the corner stone shows %d and %d small cubes, want one long side and one short", thick, course, front, reveal)
			}
		}
		if m := grid(1, 1).At(2, 6, 0); m == buildsCutCap || m == buildsCutCorner {
			t.Errorf("the middle of the wall has %s", m.Def().Name)
		}
	}
}

// Chipping a block, or mixing cubes into it, does not dress the blocks
// round it as if it were gone: no coping under it, no corner stones beside
// it.
func TestAChippedBlockIsStillPartOfTheWall(t *testing.T) {
	w := new(world.World)
	const x, y, z = 900, 72, 900
	for dx := range 5 {
		for dy := range 5 {
			w.Set(x+dx, y+dy, z, world.Brick)
		}
	}
	set := buildsInputs(t).Set
	near := [][2]int{{1, 2}, {3, 2}, {2, 1}, {2, 3}}
	before := map[[2]int]detail.Grid{}
	for _, d := range near {
		before[d] = buildsAt(t, set, w, x+d[0], y+d[1], z).Grid
	}
	w.TakePiece(x+2, y+2, z, 0, 7, 0)
	if r, _ := set.For(w, x+2, y+2, z); r != nil {
		t.Error("the chipped block is dressed")
	}
	for _, d := range near {
		now := buildsAt(t, set, w, x+d[0], y+d[1], z).Grid
		for i := range detail.Cubes * detail.Cubes {
			if a, b := before[d], now; a.At(i&7, i>>3, 0) != b.At(i&7, i>>3, 0) {
				t.Fatalf("the front of the block at %v changed when the one beside it was chipped", d)
			}
		}
	}
}

// buildsMean is the mean colour of one side of a block as it is drawn: of
// the first small cube there is, looking in.
func buildsMean(g *detail.Grid, side int) (sum [3]float64) {
	for b := range detail.Cubes {
		for a := range detail.Cubes {
			m := g.At(face(side, a, b, 0))
			if m == detail.Empty {
				m = g.At(face(side, a, b, 1))
			}
			for i, c := range m.Def().RGB {
				sum[i] += float64(c) / (detail.Cubes * detail.Cubes)
			}
		}
	}
	return sum
}

func buildsFar(a, b [3]float64) float64 {
	return max(math.Abs(a[0]-b[0]), math.Abs(a[1]-b[1]), math.Abs(a[2]-b[2]))
}

// The block you placed is the block you see: the mean colour of a wall of
// brick or stone, seen from its front or its top, is within 10 of 255 of
// its tile's.
func TestABuildKeepsTheColourOfItsBlocks(t *testing.T) {
	set := buildsInputs(t).Set
	for _, b := range []world.BlockID{world.Brick, world.Stone} {
		w := new(world.World)
		const n = 24
		for i := range n {
			for j := range n {
				w.Set(900+i, 72+j, 900, b) // a wall
				w.Set(900+i, 40, 900+j, b) // a floor
			}
		}
		tile := [3]float64{}
		for i, c := range detail.BaseOf(b).Def().RGB {
			tile[i] = float64(c)
		}
		for name, at := range map[string]func(i, j int) (*detail.Grid, int){
			"wall":  func(i, j int) (*detail.Grid, int) { return &buildsAt(t, set, w, 900+i, 72+j, 900).Grid, 4 },
			"floor": func(i, j int) (*detail.Grid, int) { return &buildsAt(t, set, w, 900+i, 40, 900+j).Grid, 2 },
		} {
			var mean [3]float64
			for i := range n {
				for j := range n {
					m := buildsMean(at(i, j))
					for k := range mean {
						mean[k] += m[k] / (n * n)
					}
				}
			}
			t.Logf("%v, a %s: mean %.0f, its tile %.0f", b, name, mean, tile)
			if buildsFar(mean, tile) > 10 {
				t.Errorf("%v: a %s has the mean colour %.0f and its tile %.0f", b, name, mean, tile)
			}
		}
	}
}

// What a keeper builds stays theirs, whatever they build it beside: over
// thousands of random neighbourhoods the outline is square (brick is
// whole; of stone at most 16 small cubes of a side are set back), nothing
// is put on it, and a new block on one side changes at most 48 of the 64
// small cubes of another side and its mean colour by at most 16.
func TestABuildIsStillAndSquareWhereverItStands(t *testing.T) {
	set := buildsInputs(t).Set
	rng := rand.New(rand.NewSource(459))
	kinds := []world.BlockID{world.Air, world.Air, world.Air, world.Brick, world.Stone, world.Planks, world.LitWindow}
	for _, b := range []world.BlockID{world.Brick, world.Stone} {
		most, drift := 0, 0.0
		for range 2000 {
			w := new(world.World)
			x, y, z := 900+rng.Intn(16), 72+rng.Intn(8), 900+rng.Intn(16)
			for i := range 27 {
				w.Set(x+i%3-1, y+i/9-1, z+i/3%3-1, kinds[rng.Intn(len(kinds))])
			}
			w.Set(x, y, z, b)
			// Another block goes on one side; the others are compared.
			on := rng.Intn(6)
			n := detail.Sides[on].Normal
			w.Set(x+n[0], y+n[1], z+n[2], world.Air)
			old := buildsAt(t, set, w, x, y, z)
			if len(old.Places()) != 0 {
				t.Fatalf("%v: a build with no torch by it was given %q", b, old.Places()[0].Piece)
			}
			if gone := detail.Cubes*detail.Cubes*detail.Cubes - old.Grid.Count(); b == world.Brick && gone != 0 {
				t.Fatalf("brick has lost %d small cubes", gone)
			}
			w.Set(x+n[0], y+n[1], z+n[2], kinds[3+rng.Intn(2)])
			r, c := set.For(w, x, y, z)
			if r == nil {
				continue // no side is left to see
			}
			now := detail.NewBlock(x, y, z)
			r.Dress(c, now)
			for side := range detail.Sides {
				m := detail.Sides[side].Normal
				if side == on || w.Covers(x+m[0], y+m[1], z+m[2]) {
					continue
				}
				changed, back := 0, 0
				for i := range detail.Cubes * detail.Cubes {
					p, q, r := face(side, i&7, i>>3, 0)
					if old.Grid.At(p, q, r) != now.Grid.At(p, q, r) {
						changed++
					}
					if now.Grid.At(p, q, r) == detail.Empty {
						back++
					}
				}
				if back > 16 {
					t.Fatalf("%v: %d of the 64 small cubes of a side are set back", b, back)
				}
				most = max(most, changed)
				drift = max(drift, buildsFar(buildsMean(&old.Grid, side), buildsMean(&now.Grid, side)))
			}
		}
		t.Logf("%v: a new neighbour changes at most %d small cubes of another side, and its mean colour by %.1f", b, most, drift)
		if most > 48 || drift > 16 {
			t.Errorf("%v: a new neighbour changes %d small cubes of another side and its mean colour by %.1f, want 48 and 16 at most", b, most, drift)
		}
	}
}

// A torch hung in the air by a wall gets one arm, whose ring closes round
// the stick and does not touch it. One on a floor, and a lantern under a
// ceiling, need none.
func TestATorchInTheAirIsHeldByTheWall(t *testing.T) {
	for _, wall := range []world.BlockID{world.Brick, world.Stone, world.Planks} {
		t.Run(wall.String(), func(t *testing.T) { checkArms(t, wall) })
	}
}

// checkArms checks the arms of a wall of one block type.
func checkArms(t *testing.T, wall world.BlockID) {
	in := buildsInputs(t)
	const x, y, z = 900, 72, 900
	// arms builds the walls round a light at (x, y, z) and gives every
	// piece they place.
	arms := func(light world.BlockID, blocks ...[3]int) (out []detail.Placement) {
		w := new(world.World)
		w.Set(x, y, z, light)
		for _, d := range blocks {
			w.Set(x+d[0], y+d[1], z+d[2], wall)
		}
		for _, d := range blocks {
			out = append(out, buildsAt(t, in.Set, w, x+d[0], y+d[1], z+d[2]).Places()...)
		}
		return out
	}
	east, west, south, north := [3]int{1, 0, 0}, [3]int{-1, 0, 0}, [3]int{0, 0, 1}, [3]int{0, 0, -1}
	up, down := [3]int{0, 1, 0}, [3]int{0, -1, 0}
	for _, side := range [][3]int{east, west, south, north} {
		got := arms(world.Torch, side)
		if len(got) != 1 || got[0].Piece != "builds_torch_arm" {
			t.Fatalf("a torch in the air with a wall at %v: %v, want one arm", side, got)
		}
		p := in.Pieces.Piece(got[0].Piece)
		ring := map[[3]int]bool{}
		for i := range p.Size[0] * p.Size[1] * p.Size[2] {
			px, py, pz := i%p.Size[0], i/p.Size[0]%p.Size[1], i/p.Size[0]/p.Size[1]
			if p.At(px, py, pz) != detail.Empty {
				v := got[0].Voxel(p.Anchor, px, py, pz)
				ring[[3]int{v[0] - x*detail.Voxels, v[1] - y*detail.Voxels, v[2] - z*detail.Voxels}] = true
			}
		}
		for vy := range detail.Voxels {
			for i := 6; i < 10; i++ {
				for j := 6; j < 10; j++ {
					if ring[[3]int{i, vy, j}] {
						t.Fatalf("the arm of a wall at %v goes through the torch at %d, %d, %d", side, i, vy, j)
					}
				}
			}
		}
		for i := 5; i < 11; i++ {
			for _, v := range [][3]int{{i, 7, 5}, {i, 7, 10}, {5, 7, i}, {10, 7, i}} {
				if !ring[v] {
					t.Fatalf("the ring of a wall at %v is open at %v", side, v)
				}
			}
		}
		if got := arms(world.Lantern, side); len(got) != 1 || got[0].Piece != "builds_lantern_arm" {
			t.Errorf("a lantern in the air with a wall at %v: %v, want one arm", side, got)
		}
		if got := arms(world.Torch, side, down); len(got) != 0 {
			t.Errorf("a torch on a floor by a wall at %v: %v, want none", side, got)
		}
		if got := arms(world.Lantern, side, up); len(got) != 0 {
			t.Errorf("a lantern under a ceiling by a wall at %v: %v, want none", side, got)
		}
	}
	if got := arms(world.Torch, east, north); len(got) != 1 {
		t.Errorf("a torch in a corner has %d arms, want one", len(got))
	}
	if got := arms(world.Torch, east, west); len(got) != 2 {
		t.Errorf("a torch between two walls has %d arms, want both", len(got))
	}
}

// A torch in a corner where one wall was chipped is still held: the
// chipped block has no arm to give, so the other wall gives its own.
func TestAChippedWallLeavesTheArmToTheOther(t *testing.T) {
	set := buildsInputs(t).Set
	w := new(world.World)
	w.Set(900, 72, 900, world.Torch)
	w.Set(901, 72, 900, world.Brick)
	w.Set(900, 72, 899, world.Brick)
	w.TakePiece(901, 72, 900, 7, 7, 7)
	if got := buildsAt(t, set, w, 900, 72, 899).Places(); len(got) != 1 {
		t.Errorf("the whole wall has %d arms, want one", len(got))
	}
}

// A house, a stair, a pillar, a floating slab: any build holds the budget,
// builds the same twice, and names only pieces there are.
func TestAHouseOfBrickOrStoneIsInBudget(t *testing.T) {
	in := buildsInputs(t)
	for _, b := range []world.BlockID{world.Brick, world.Stone} {
		w := new(world.World)
		cell := detail.CellOf(896, 64, 896)
		o := cell.Origin()
		of := func(int, int, int) world.BlockID { return b }
		buildsHut(w, o[0]+3, o[1]+2, o[2]+3, of)
		for i := range 4 {
			for h := range i + 1 {
				w.Set(o[0]+12, o[1]+2+h, o[2]+4+i, b) // a stair
			}
			w.Set(o[0]+14, o[1]+2+i, o[2]+4, b)        // a pillar
			w.Set(o[0]+13+i/2, o[1]+12, o[2]+9+i%2, b) // a slab in the air
		}
		m, again := detail.Build(w, in, cell, detail.Full), detail.Build(w, in, cell, detail.Full)
		if !reflect.DeepEqual(m, again) {
			t.Errorf("%v: two builds of the same house differ", b)
		}
		n := len(m.Shell)
		t.Logf("%v: a house of %d sides is %d quads (%.2f a side), and %d of its arms", b, m.Faces, n, float64(n)/float64(m.Faces), len(m.Pieces))
		if n > detail.ShellBudget[detail.Full]*m.Faces {
			t.Errorf("%v: a house of %d sides is %d quads, over %d a side", b, m.Faces, n, detail.ShellBudget[detail.Full])
		}
		if m.Missing != 0 || len(m.Pieces) == 0 {
			t.Errorf("%v: %d pieces are missing and %d faces of arms drawn", b, m.Missing, len(m.Pieces))
		}
		checkDepth(t, w, in, cell, nil)
	}
}

// buildsLand is a land with every plot, made once.
var buildsLand = sync.OnceValues(func() (worldgen.Land, *world.World) {
	l := worldgen.New(1, worldgen.MaxPlayers)
	return l, l.Generate()
})

// The hearths the recipe looks for are the ones the land lays: on every
// plot the embers, the four logs, the ring of 12 and all of the floor that
// can be seen are its, nothing else is, and all of it is where nobody may
// build. A keeper's own brick beside the floor stays theirs.
func TestTheHearthsAreWhereTheLandLaysThem(t *testing.T) {
	if testing.Short() {
		t.Skip("makes a whole land")
	}
	l, w := buildsLand()
	in := buildsInputs(t)
	places := buildsHearths(detail.Site{})
	if len(places) != worldgen.MaxPlayers {
		t.Fatalf("%d hearths, want one for each of %d plots", len(places), worldgen.MaxPlayers)
	}
	pairs := map[string]bool{}
	for i, p := range places {
		h := p.(buildsHearth)
		lo, hi := h.Bounds()
		parts := map[buildsPart]int{}
		laid := 0 // the floor's columns
		var foot int
		things := map[string]int{}
		cushions := ""
		for x := lo[0]; x < hi[0]; x++ {
			for z := lo[2]; z < hi[2]; z++ {
				if _, top, _ := l.Top(l.Grid(), x, z); top == world.Flagstone {
					laid++
				}
				for y := lo[1]; y < min(hi[1], w.Ceiling(x, z)); y++ {
					r, c := in.Set.For(w, x, y, z)
					if r == nil || r.Name() != "builds_hearth" {
						continue
					}
					parts[h.part(c)]++
					if h.part(c) == buildsIsFire {
						foot = y
					}
					if l.MayEdit(i+1, x, y, z) {
						t.Fatalf("plot %d: the hearth claims %d, %d, %d, which the player may change", i+1, x, y, z)
					}
					out := detail.NewBlock(x, y, z)
					r.Dress(c, out)
					for _, pl := range out.Places() {
						things[pl.Piece]++
						if len(pl.Piece) > 22 && pl.Piece[:22] == "builds_hearth_cushion_" {
							cushions += pl.Piece[22:] + " "
						}
					}
				}
			}
		}
		// Under the logs, the ring and the embers no side of the floor can
		// be seen: 17 of its blocks.
		if parts[buildsIsFire] != 1 || parts[buildsIsLog] != 4 || parts[buildsIsRing] != 12 || parts[buildsIsFloor] != laid-17 || laid < 60 {
			t.Errorf("plot %d: %d embers, %d logs, %d stones and %d of %d floor blocks are the hearth's", i+1, parts[buildsIsFire], parts[buildsIsLog], parts[buildsIsRing], parts[buildsIsFloor], laid)
		}
		if things["builds_hearth_kettle"] != 1 || things["builds_hearth_mugs"] != 1 || things["builds_hearth_woodpile"] != 1 || len(things) != 5 {
			t.Errorf("plot %d: its things are %v, want a pot, mugs, a wood pile and two cushions of two colours", i+1, things)
		}
		pairs[cushions] = true
		// A keeper's own flagstone, let into the ground beside the floor.
		theirs := 0
		for x := lo[0]; x < hi[0]; x++ {
			for z := lo[2]; z < hi[2]; z++ {
				if !l.MayEdit(i+1, x, foot-1, z) {
					continue
				}
				was := w.At(x, foot-1, z)
				w.Set(x, foot-1, z, world.Flagstone)
				if r, _ := in.Set.For(w, x, foot-1, z); r != nil && r.Name() == "builds_hearth" {
					t.Errorf("plot %d: a keeper's flagstone at %d, %d is taken for the hearth's floor", i+1, x, z)
				}
				w.Set(x, foot-1, z, was)
				theirs++
			}
		}
		if theirs == 0 {
			t.Errorf("plot %d: no block beside the floor is the keeper's", i+1)
		}
	}
	if len(pairs) < 3 {
		t.Errorf("the plots have %d pairs of cushions, want 3 or more: a friend's hearth looks like yours", len(pairs))
	}
}

// buildsHome builds one hearth on its floor in a bare world, with grass
// round it, and gives its place.
func buildsHome(w *world.World, n int) (h buildsHearth, y int) {
	h = buildsHearths(detail.Site{})[n-1].(buildsHearth)
	y = 193
	for x := h.x - 12; x <= h.x+12; x++ {
		for z := h.z - 12; z <= h.z+12; z++ {
			top := world.Grass
			if math.Hypot(float64(x)+0.5-h.cx, float64(z)+0.5-h.cz) <= buildsFloor {
				top = world.Flagstone
			}
			w.Set(x, y-1, z, top)
			w.Set(x, y-2, z, world.Dirt)
			switch d := (x-h.x)*(x-h.x) + (z-h.z)*(z-h.z); {
			case d == 0:
				w.Set(x, y, z, world.Embers)
			case d == 1:
				w.Set(x, y, z, world.Log)
			case d == 4 || d == 5:
				w.Set(x, y, z, world.Stone)
			}
		}
	}
	return h, y
}

// The hearth is a place of its own and may cost more a side than a wall:
// 2,500 quads at Full with all its things, the same every time, nothing at
// Coarse, and close to its blocks' solid shape.
func TestTheHearthIsInBudget(t *testing.T) {
	in := buildsInputs(t)
	for _, n := range []int{1, 2, 7} {
		w := new(world.World)
		h, _ := buildsHome(w, n)
		lo, hi := h.Bounds()
		lo[1], hi[1] = 190, 200
		quads, far, embers := 0, 0, 0
		for _, cell := range cellsOf(lo, hi) {
			m, again := detail.Build(w, in, cell, detail.Full), detail.Build(w, in, cell, detail.Full)
			if !reflect.DeepEqual(m, again) {
				t.Fatalf("plot %d: two builds of the hearth differ", n)
			}
			if m.Missing != 0 {
				t.Errorf("plot %d: %d pieces are not in data/pieces", n, m.Missing)
			}
			quads += len(m.Shell) + len(m.Pieces)
			far += detail.Build(w, in, cell, detail.Coarse).Quads()
			for _, q := range m.Shell {
				if q.Mat == buildsEmber || q.Mat == buildsEmberLow {
					embers++
				}
			}
			checkDepth(t, w, in, cell, nil)
		}
		t.Logf("plot %d: the hearth is %d quads with its things", n, quads)
		if quads > 2500 || far != 0 {
			t.Errorf("plot %d: the hearth is %d quads at Full and %d at Coarse, want 2500 at most and none", n, quads, far)
		}
		if embers == 0 {
			t.Errorf("plot %d: nothing glows in the hearth", n)
		}
	}
}

// Of the 8 hundredths of MaxQuads that life and light and players' builds
// share (docs/detail.md, "The quads, shared"), a keeper who stands on
// their plot spends at most 5 on stone, brick and the hearths near them,
// as the land is made. The rock of the caverns under them is not counted:
// it is a place of the caverns'. What they build comes on top, and the
// budget rule draws the farthest of it plain.
func TestTheStoneRoundAPlotFitsItsShare(t *testing.T) {
	if testing.Short() {
		t.Skip("makes a whole land")
	}
	l, w := buildsLand()
	in := buildsInputs(t)
	for _, n := range []int{1, 5, 12} {
		x, z := l.Grid().Centre(hexgrid.Old.Place(n))
		eye := [3]float64{x, float64(l.Ground(int(x), int(z))) + 2, z - 5}
		for _, q := range []detail.Quality{detail.Low, detail.Medium, detail.High} {
			policy := detail.PolicyFor(q)
			reach := policy.Reach[detail.Fine]
			held := 0
			lo, hi := detail.CellOf(int(x)-reach, worldgen.RockChunks*world.ChunkSize, int(z)-reach), detail.CellOf(int(x)+reach, int(eye[1])+reach, int(z)+reach)
			for cx := lo[0]; cx <= hi[0]; cx++ {
				for cy := lo[1]; cy <= hi[1]; cy++ {
					for cz := lo[2]; cz <= hi[2]; cz++ {
						cell := detail.Cell{cx, cy, cz}
						if level := policy.LevelAt(cell.Distance(eye), detail.Plain); level >= detail.Fine {
							held += detail.Build(w, in, cell, level).Quads()
						}
					}
				}
			}
			t.Logf("plot %d at %v: %d quads of %d (%.1f%%)", n, q, held, policy.MaxQuads, 100*float64(held)/float64(policy.MaxQuads))
			if held*100 > policy.MaxQuads*5 {
				t.Errorf("plot %d at %v: %d quads of stone and hearths are held, over 5%% of %d", n, q, held, policy.MaxQuads)
			}
		}
	}
}

// Every type a player can place has a recipe, a shape of its own, or its
// name in the log: what is still drawn plain.
func TestWhatPlayersBuildWithIsDressed(t *testing.T) {
	owners := detail.BlockOwners()
	for _, b := range build.Palette {
		if owners[b] == "" && b.Opaque() {
			t.Logf("%v has no recipe yet", b)
		}
	}
	for _, b := range []world.BlockID{world.Brick, world.Stone} {
		if owners[b] != "builds" {
			t.Errorf("%v is dressed by %q", b, owners[b])
		}
	}
}

// TestDrawTheBuilds draws huts, bits of building and a hearth from the
// mesher's own quads. It is not a check: look at what it draws.
//
//	EMBERKEEP_HOUSE_SHOTS=/tmp/builds go test ./internal/detail/dress -run TestDrawTheBuilds
func TestDrawTheBuilds(t *testing.T) {
	dir := shotsDir(t)
	in := buildsInputs(t)
	_, _, plan := stampedKeep(t)
	in.Set = detail.NewSet(keepSite(plan))
	faces := func(w *world.World, lo, hi [3]int, level detail.Level) (out []drawn) {
		for _, c := range cellsOf(lo, hi) {
			out = append(out, quadsOf(w, in, c, level)...)
		}
		return out
	}
	const x, y, z = 1000, 100, 1600
	row := new(world.World)
	for dx := -4; dx < 66; dx++ {
		for dz := -6; dz < 14; dz++ {
			row.Set(x+dx, y-1, z+dz, world.Grass)
		}
	}
	one := func(b world.BlockID) func(int, int, int) world.BlockID {
		return func(int, int, int) world.BlockID { return b }
	}
	buildsHut(row, x, y, z, one(world.Brick))
	buildsHut(row, x+12, y, z, one(world.Stone))
	buildsHut(row, x+24, y, z, one(world.Planks))
	buildsHut(row, x+36, y, z, func(px, py, pz int) world.BlockID { return build.Palette[(px+2*py+3*pz)%8] })
	for i := range 5 {
		for h := range i + 1 {
			for a := range 2 {
				row.Set(x+49+a, y+h, z+i, world.Brick)
				row.Set(x+53+a, y+h, z+i, world.Stone)
			}
		}
		row.Set(x+58, y+i, z, world.Brick)
		row.Set(x+61, y+i, z, world.Stone)
		for a := range 4 {
			row.Set(x+57+i, y+8, z+a, world.Brick)
		}
	}
	lo, hi := [3]int{x - 4, y - 1, z - 6}, [3]int{x + 66, y + 12, z + 14}
	all := faces(row, lo, hi, detail.Full)
	savePNG(t, dir, "builds-row", draw(all, shot{middle: [3]float64{x + 31, y + 3, z + 4}, eye: [3]float64{0.25, 0.4, -0.9}, scale: 32, w: 2300, h: 700}))
	savePNG(t, dir, "builds-brick", draw(all, shot{middle: [3]float64{x + 3, y + 3, z + 4}, eye: [3]float64{-0.55, 0.45, -0.8}, scale: 100, w: 1400, h: 1100}))
	savePNG(t, dir, "builds-stone", draw(all, shot{middle: [3]float64{x + 15, y + 3, z + 4}, eye: [3]float64{-0.55, 0.45, -0.8}, scale: 100, w: 1400, h: 1100}))
	savePNG(t, dir, "builds-bits", draw(all, shot{middle: [3]float64{x + 56, y + 4, z + 2}, eye: [3]float64{0.4, 0.4, -0.85}, scale: 85, w: 1500, h: 1100}))

	home := new(world.World)
	h, hy := buildsHome(home, 1)
	hearth := faces(home, [3]int{h.x - 9, hy - 1, h.z - 9}, [3]int{h.x + 10, hy + 4, h.z + 10}, detail.Full)
	mid := [3]float64{float64(h.x) + 0.5, float64(hy) + 0.8, float64(h.z) + 0.5}
	savePNG(t, dir, "builds-hearth-north", draw(hearth, shot{middle: mid, eye: [3]float64{-0.35, 0.6, -0.8}, scale: 115, w: 1400, h: 1100}))
	savePNG(t, dir, "builds-hearth-south", draw(hearth, shot{middle: mid, eye: [3]float64{0.5, 0.5, 0.8}, scale: 115, w: 1400, h: 1100}))
}

// Plot 1's hearth is looked for at the middle of its hexagon (the whole
// land is in TestTheHearthsAreWhereTheLandLaysThem, which -short skips).
func TestPlotOnesHearthIsAtItsMiddle(t *testing.T) {
	l := worldgen.New(1, 1)
	x, z := l.Grid().Centre(hexgrid.Old.Place(1))
	if h := buildsHearths(detail.Site{})[0].(buildsHearth); h.x != int(x) || h.z != int(z) {
		t.Errorf("plot 1's hearth is looked for at %d, %d, and the plot's middle is %.1f, %.1f", h.x, h.z, x, z)
	}
}
