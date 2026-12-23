package dress

import (
	"reflect"
	"sync"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/detail"
	"github.com/TysonLabs/emberkeep/internal/mesh"
	"github.com/TysonLabs/emberkeep/internal/world"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
)

var groundBlocks = []world.BlockID{world.Grass, world.Dirt, world.Sand}

// groundLand is a real land for one player, made once.
var groundLand = sync.OnceValue(func() *world.World { return worldgen.New(1, 1).Generate() })

func groundSet() *detail.Set {
	by := map[world.BlockID]detail.Recipe{}
	for _, b := range groundBlocks {
		by[b] = ground{}
	}
	return detail.NewSetOf(by)
}

func TestGroundIsTheSameAndWithinItsBudgetOnAWall(t *testing.T) {
	for _, b := range groundBlocks {
		checkRecipe(t, b)
	}
}

// Real land: the steps by the first hearth's pond, a cut of the road and
// the hill, with every rule of depth and of pieces.
func TestGroundKeepsTheRulesOnRealLand(t *testing.T) {
	w := groundLand()
	lib, err := detail.ShippedPieces()
	if err != nil {
		t.Fatal(err)
	}
	in := detail.Inputs{Set: groundSet(), Pieces: lib}
	blocks, gone, pieces := 0, 0, 0
	for _, lo := range [][3]int{{880, 180, 1480}, {832, 180, 1500}, {890, 180, 1540}, {860, 180, 1470}} {
		for _, cell := range cellsOf(lo, [3]int{lo[0] + 24, lo[1] + 24, lo[2] + 24}) {
			a, b := detail.Build(w, in, cell, detail.Full), detail.Build(w, in, cell, detail.Full)
			if !reflect.DeepEqual(a, b) {
				t.Fatalf("two builds of %v differ", cell)
			}
			if a.Missing != 0 {
				t.Errorf("%v: %d pieces are not in data/pieces", cell, a.Missing)
			}
			n, g, v := checkDepth(t, w, in, cell, nil)
			blocks, gone, pieces = blocks+n, gone+g, pieces+v
		}
	}
	t.Logf("%d blocks dressed, %d small cubes taken, %d voxels of pieces", blocks, gone, pieces)
	if blocks < 2000 || gone == 0 || pieces == 0 {
		t.Error("the land by the hearth is hardly dressed")
	}
}

// groundShare is the most quads of shell and pieces ground may hold in
// any view, in hundredths of MaxQuads: with the ground cover's own limit
// (cmd/emberkeep/cover.go) it is half of the 26 that ground, water and
// trees share.
//
// It is counted as the shares are (kit_test.go): under one even light.
// The leaves' broken sun splits joins, and a client holds about 1.5 times
// as many in a wood; groundRealLight prints that count.
const groundShare = 13

const groundRealLight = false

func TestGroundFitsItsShareAtEachQuality(t *testing.T) {
	if testing.Short() {
		t.Skip("builds every cell of ground round five views")
	}
	w := groundLand()
	lib, err := detail.ShippedPieces()
	if err != nil {
		t.Fatal(err)
	}
	in := detail.Inputs{Set: groundSet(), Pieces: lib}
	if groundRealLight {
		in.Light = func(x, y, z int) detail.Light { return mesh.NewLighter(w, x, y, z) }
	}
	views := []struct {
		name string
		x, z int
	}{{"the first hearth", 896, 1498}, {"the hill west of it", 832, 1507}, {"the Heartwood", 896, 1300}, {"the Hearthyard's lawn", 860, 1030}, {"the Hearthyard's middle", 896, 1016}}
	type made struct {
		cell  detail.Cell
		level detail.Level
	}
	quads := map[made]int{}
	for _, q := range []detail.Quality{detail.Low, detail.Medium, detail.High} {
		policy := detail.PolicyFor(q)
		reach := policy.Reach[detail.Fine] // plain from there on
		for _, v := range views {
			y := w.Ceiling(v.x, v.z)
			for y > 0 && w.At(v.x, y, v.z) != world.Grass && w.At(v.x, y, v.z) != world.Dirt && w.At(v.x, y, v.z) != world.KeepStone && w.At(v.x, y, v.z) != world.Flagstone {
				y--
			}
			eye := [3]float64{float64(v.x) + 0.5, float64(y) + 3, float64(v.z) + 0.5}
			sum := 0
			for _, cell := range cellsOf([3]int{v.x - reach, max(y-reach, 0), v.z - reach}, [3]int{v.x + reach, min(y+reach, world.WorldSizeY), v.z + reach}) {
				level := policy.LevelAt(cell.Distance(eye), detail.Plain)
				if level < detail.Fine {
					continue
				}
				k := made{cell, level}
				n, ok := quads[k]
				if !ok {
					n = detail.Build(w, in, cell, level).Quads()
					quads[k] = n
				}
				sum += n
			}
			t.Logf("%-6v %-24s %7d quads (%.1f%% of %d)", q, v.name, sum, float64(sum)*100/float64(policy.MaxQuads), policy.MaxQuads)
			if sum*100 > policy.MaxQuads*groundShare {
				t.Errorf("at %v from %s ground holds %d quads: over %d%% of %d", q, v.name, sum, groundShare, policy.MaxQuads)
			}
		}
	}
}

// A chipped block of grass is today's block at once, and so is one that
// water has reached; a grass block that is dug away leaves its
// neighbours dressed for the new hole.
func TestAnEditedBlockOfGroundIsPlain(t *testing.T) {
	w := new(world.World)
	for x := 0; x < 8; x++ {
		for z := 0; z < 8; z++ {
			w.Set(100+x, 50, 100+z, world.Grass)
		}
	}
	s := groundSet()
	if !s.Dresses(w, 103, 50, 103) {
		t.Fatal("a lawn is not dressed")
	}
	w.Carve(103, 50, 103, func(x, y, z int) bool { return x == 0 && y == 7 && z == 0 })
	if s.Dresses(w, 103, 50, 103) {
		t.Error("a chipped block of grass is still dressed")
	}
	if !s.Dresses(w, 104, 50, 103) {
		t.Error("the whole block beside a chipped one lost its detail")
	}
	w.Set(106, 50, 106, world.Water)
	if s.Dresses(w, 105, 50, 106) {
		t.Error("a block that touches water is dressed")
	}
}

func TestTheFootOfASandStepIsDampOverWater(t *testing.T) {
	w := new(world.World)
	w.Set(100, 50, 100, world.Sand)
	foot := func() detail.Material {
		b := detail.NewBlock(100, 50, 100)
		ground{}.Dress(detail.NewContext(w, 100, 50, 100), b)
		return b.Grid.At(4, 0, 4)
	}
	if foot() != groundSandDry {
		t.Error("sand far from water is damp")
	}
	w.Set(101, 49, 100, world.Water)
	if foot() != groundSandDamp {
		t.Error("sand over water is dry")
	}
	w.Set(101, 49, 100, world.Air)
	if foot() != groundSandDry {
		t.Error("the sand stayed damp when the water left")
	}
}

func TestTheFallsAreDressed(t *testing.T) {
	w, in, _ := stampedKeep(t)
	placed := map[string]int{}
	n := 0
	for _, p := range in.Set.Places() {
		f, ok := p.(falls)
		if !ok {
			continue
		}
		n++
		lo, hi := f.Bounds()
		ours := func(x, y, z int) bool {
			r, _ := in.Set.For(w, x, y, z)
			return r == detail.Recipe(f)
		}
		blocks, sum := 0, 0
		for _, cell := range cellsOf(lo, hi) {
			got, _, _ := checkDepth(t, w, in, cell, ours)
			blocks += got
			m := detail.Build(w, in, cell, detail.Full)
			sum += len(inBox(cell, m.Shell, lo, hi)) + len(inBox(cell, m.Pieces, lo, hi))
		}
		for x := lo[0]; x < hi[0]; x++ {
			for y := lo[1]; y < hi[1]; y++ {
				for z := lo[2]; z < hi[2]; z++ {
					if r, c := in.Set.For(w, x, y, z); r == detail.Recipe(f) {
						b := detail.NewBlock(x, y, z)
						r.Dress(c, b)
						for _, pl := range b.Places() {
							placed[pl.Piece]++
						}
					}
				}
			}
		}
		t.Logf("fall %d, pool %v: %d blocks, %d quads", f.fall, f.pool, blocks, sum)
		if blocks == 0 || sum > 9000 {
			t.Errorf("fall %d (pool %v): %d blocks dressed in %d quads, want some and at most 9,000", f.fall, f.pool, blocks, sum)
		}
	}
	if n != 6 {
		t.Errorf("%d places at the falls, want three clefts and three pools", n)
	}
	for piece, want := range map[string]int{"fall_cup": 1, "fall_nest": 1, "shore_boat": 2, "fall_splitter": 6} {
		if placed[piece] != want {
			t.Errorf("%d of %s at the falls, want %d", placed[piece], piece, want)
		}
	}
	t.Log(placed)
	// The fish is on the north fall's end wall, whole, with its eye.
	cut := 0
	for _, row := range fallsFish {
		for _, c := range row {
			if c == '#' {
				cut++
			}
		}
	}
	got := 0
	for _, p := range in.Set.Places() {
		if f, ok := p.(falls); ok && !f.pool && f.fall == 0 {
			for x := f.x - 2; x < f.x+2; x++ {
				for y := f.y + 1; y < f.y+fallsHigh; y++ {
					b := detail.NewBlock(x, y, f.z+fallsLong)
					if r, c := in.Set.For(w, x, y, f.z+fallsLong); r == detail.Recipe(f) {
						r.Dress(c, b)
						got += detail.Cubes*detail.Cubes*detail.Cubes - b.Grid.Count()
					}
				}
			}
		}
	}
	if got != cut {
		t.Errorf("%d small cubes are cut for the giants' fish, want %d", got, cut)
	}
}
