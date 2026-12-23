package mesh

import (
	"context"
	"reflect"
	"sync"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/detail"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// stage is a floor of stone, 32 by 32, with a wall of brick on it.
func stage() (w *world.World, cx, cy, cz int) {
	w = new(world.World)
	cx, cy, cz = 28, 2, 28
	ox, oy, oz := cx*world.ChunkSize, cy*world.ChunkSize, cz*world.ChunkSize
	for z := 0; z < world.ChunkSize; z++ {
		for x := 0; x < world.ChunkSize; x++ {
			w.Set(ox+x, oy, oz+z, world.Stone)
		}
	}
	for x := 8; x < 16; x++ {
		for y := 1; y < 5; y++ {
			w.Set(ox+x, oy+y, oz+10, world.Brick)
		}
	}
	return w, cx, cy, cz
}

// The faces of the blocks the Dresser names move to the Dressed mesh, and
// nothing else changes: drawn together, the chunk is as before.
func TestDressedBlocksFacesGoToTheirOwnMesh(t *testing.T) {
	w, cx, cy, cz := stage()
	plain := BuildLit(w, cx, cy, cz)
	if plain.DressedVertices() != 0 || plain.Split {
		t.Fatal("without a Dresser the Dressed mesh is not empty")
	}
	asked := 0
	m := BuildLitWith(w, cx, cy, cz, func(_ *world.World, x, y, z int) Dressing {
		asked++
		if w.PartAt(x, y, z) != nil {
			t.Errorf("asked about a parted block at %d, %d, %d", x, y, z)
		}
		return bricks(w, x, y, z)
	})
	if asked == 0 {
		t.Fatal("the Dresser was not asked")
	}
	if !m.Split {
		t.Error("Split is not set though a Dresser was given")
	}
	if m.Dressed[0].VertexCount() == 0 {
		t.Fatal("the wall's faces are not in the Dressed mesh of its cell")
	}
	// Brick and stone never join, so the faces are the same ones.
	if got, want := m.Opaque.VertexCount()+m.DressedVertices(), plain.Opaque.VertexCount(); got != want {
		t.Errorf("%d vertices in all, want %d as without a Dresser", got, want)
	}
	// The wall: 8 long, 4 high, 1 thick. Its faces hold no stone, and it
	// stands in one cell.
	if got, want := area(&m.Dressed[0]), float64(2*8*4+2*4+8); got != want {
		t.Errorf("the Dressed mesh covers %v block faces, want %v", got, want)
	}
	if got := m.DressedVertices() - m.Dressed[0].VertexCount(); got != 0 {
		t.Errorf("%d vertices in the parts of cells the wall is not in", got)
	}
}

// bricks is a Dresser that dresses brick at every level.
func bricks(w *world.World, x, y, z int) Dressing {
	if w.At(x, y, z) == world.Brick {
		return DressedAll
	}
	return NotDressed
}

// The faces of a block that is in detail only at 6 cm and finer go to
// Near, the others to Dressed, and none of the two kinds are joined:
// under a coarse cell the client draws Near's and not Dressed's.
func TestNearBlocksFacesAreKeptApart(t *testing.T) {
	if uint8(NotDressed) != uint8(detail.NotDressed) || uint8(DressedAll) != uint8(detail.DressedAll) || uint8(DressedNear) != uint8(detail.DressedNear) {
		t.Fatal("mesh.Dressing and detail.Dressing do not have the same values")
	}
	w, cx, cy, cz := stage()
	oy := cy * world.ChunkSize
	all := BuildLitWith(w, cx, cy, cz, bricks)
	// The wall's lower two rows are in detail only near.
	m := BuildLitWith(w, cx, cy, cz, func(w *world.World, x, y, z int) Dressing {
		d := bricks(w, x, y, z)
		if d != NotDressed && y-oy < 3 {
			d = DressedNear
		}
		return d
	})
	// 8 long, 4 high, 1 thick: each kind has two rows of both sides and
	// of both ends; the top is the upper rows'.
	if got, want := area(&m.Near[0]), float64(2*8*2+2*2); got != want {
		t.Errorf("Near covers %v block faces, want %v", got, want)
	}
	if got, want := area(&m.Dressed[0]), float64(2*8*2+2*2+8); got != want {
		t.Errorf("Dressed covers %v block faces, want %v", got, want)
	}
	if got, want := area(&m.Near[0])+area(&m.Dressed[0]), area(&all.Dressed[0]); got != want {
		t.Errorf("the two kinds cover %v block faces, want the %v of one kind", got, want)
	}
	if m.Opaque.VertexCount() != all.Opaque.VertexCount() {
		t.Errorf("Opaque has %d vertices, want %d: it holds no dressed face of either kind", m.Opaque.VertexCount(), all.Opaque.VertexCount())
	}
	for v := 0; v < m.Near[0].VertexCount(); v++ {
		if y := m.Near[0].Positions[3*v+1]; y > 3 {
			t.Fatalf("Near has a vertex at y = %v, in the rows that are dressed at every level", y)
		}
	}
	if got := m.DressedVertices(); got != m.Dressed[0].VertexCount()+m.Near[0].VertexCount() {
		t.Errorf("DressedVertices is %d, want the two parts' %d", got, m.Dressed[0].VertexCount()+m.Near[0].VertexCount())
	}
}

// Each cell's dressed faces are in its own part of Dressed, so the client
// can draw detail for one cell and plain blocks for the next: no face is
// joined across the border of two cells.
func TestDressedFacesAreKeptByCell(t *testing.T) {
	w, cx, cy, cz := stage()
	ox, oy, oz := cx*world.ChunkSize, cy*world.ChunkSize, cz*world.ChunkSize
	for x := 16; x < 20; x++ { // the wall goes on into the next cell
		for y := 1; y < 5; y++ {
			w.Set(ox+x, oy+y, oz+10, world.Brick)
		}
	}
	m := BuildLitWith(w, cx, cy, cz, bricks)
	// 12 long now; each cell has its length of both sides and the top,
	// and its own end.
	if got, want := area(&m.Dressed[0]), float64(2*8*4+4+8); got != want {
		t.Errorf("the first cell's part covers %v block faces, want %v", got, want)
	}
	if got, want := area(&m.Dressed[1]), float64(2*4*4+4+4); got != want {
		t.Errorf("the next cell's part covers %v block faces, want %v", got, want)
	}
	for i, lo := range [2]float32{0, 16} {
		for v := 0; v < m.Dressed[i].VertexCount(); v++ {
			if x := m.Dressed[i].Positions[3*v]; x < lo || x > lo+16 {
				t.Fatalf("part %d has a vertex at x = %v, outside its cell", i, x)
			}
		}
	}
	if DressedPart(16, 0, 0) != 1 || DressedPart(0, 16, 0) != 2 || DressedPart(0, 0, 16) != 4 || DressedPart(31, 31, 31) != 7 {
		t.Error("DressedPart does not count x, then y, then z")
	}
	// The world the Dresser is asked about is the one being meshed.
	other := new(world.World)
	other.Set(ox+3, oy+3, oz+3, world.Brick)
	BuildLitWith(other, cx, cy, cz, func(got *world.World, x, y, z int) Dressing {
		if got != other {
			t.Fatal("the Dresser was handed another world than the one meshed")
		}
		return NotDressed
	})
}

// area sums the area of a mesh's faces, in block faces.
func area(m *Mesh) float64 {
	total := 0.0
	for i := 0; i < m.VertexCount(); i += 3 {
		a, b, c := vertex(m, i), vertex(m, i+1), vertex(m, i+2)
		total += length(cross(sub(b, a), sub(c, a))) / 2
	}
	return total
}

// The Lighter gives detail the light the lit look gives a block's own
// small faces: sun in the open, none in a shadow, and the code of a face
// that glows is the one detail writes.
func TestTheLighterLightsAPointAsTheLitLookDoes(t *testing.T) {
	w, cx, cy, cz := stage()
	ox, oy, oz := float32(cx*world.ChunkSize), float32(cy*world.ChunkSize), float32(cz*world.ChunkSize)
	var light detail.Light = NewLighter(w, cx, cy, cz)
	const top = 2 // detail.Sides: +Y
	if s := sides[top].normal; s != (vec{0, 1, 0}) {
		t.Fatalf("side %d is %v, not up", top, s)
	}
	for i := range sides {
		for a := 0; a < 3; a++ {
			if float32(detail.Sides[i].Normal[a]) != sides[i].normal[a] || float32(detail.Sides[i].Right[a]) != sides[i].right[a] || float32(detail.Sides[i].Up[a]) != sides[i].up[a] {
				t.Fatalf("detail.Sides[%d] is not the mesher's side %d", i, i)
			}
		}
	}
	open := light.At([3]float32{ox + 25.5, oy + 1, oz + 25.5}, top)
	if open[1] == 0 || open[0] == 0 {
		t.Errorf("the floor in the open: light %v, want sky and sun", open)
	}
	// A roof over part of the floor, high enough that the walk to the
	// sun meets it.
	for z := 0; z < 12; z++ {
		for x := 0; x < 12; x++ {
			w.Set(int(ox)+16+x, int(oy)+4, int(oz)+16+z, world.Stone)
		}
	}
	light = NewLighter(w, cx, cy, cz)
	if under := light.At([3]float32{ox + 19.5, oy + 1, oz + 19.5}, top); under[1] != 0 {
		t.Errorf("the floor under a roof: light %v, want no sun", under)
	}
	if SelfLit() != [3]uint8(detail.SelfLit) {
		t.Errorf("the mesher's code of a face that glows is %v, and detail's %v", SelfLit(), detail.SelfLit)
	}
}

// A face of detail that is set back into its block (a recessed panel, a
// window's reveal, a backing face) gets the lamp light of the open cell
// its block looks into: the cell just in front of it is the dressed
// block itself, which is whole and lets no light in.
func TestARecessedFaceHasTheLampLightOfTheFlushFace(t *testing.T) {
	w, cx, cy, cz := stage()
	ox, oy, oz := cx*world.ChunkSize, cy*world.ChunkSize, cz*world.ChunkSize
	// The wall stands at z = oz+10 and looks south (+Z) at a torch.
	w.Set(ox+11, oy+2, oz+12, world.Torch)
	light := NewLighter(w, cx, cy, cz)
	const south, east, up = 4, 0, 2
	at := func(x, y, z float32) [3]float32 { return [3]float32{float32(ox) + x, float32(oy) + y, float32(oz) + z} }
	near := func(a, b [3]uint8) bool { return a[2] != 0 && max(a[2], b[2])-min(a[2], b[2]) <= 8 }
	flush := light.At(at(11.5, 2.5, 11), south)
	if flush[2] == 0 {
		t.Fatalf("the flush face has no lamp light: %v", flush)
	}
	// The back of a recess one small cube deep.
	if got := light.At(at(11.5, 2.5, 11-1.0/8), south); !near(got, flush) {
		t.Errorf("a face recessed one cube: light %v, want the flush face's %v", got, flush)
	}
	// The sides of the recess look along the wall and up and down it:
	// the cell in front of them is the wall's own block, or the next
	// block of the wall.
	for _, side := range []int{east, east ^ 1, up, up ^ 1} {
		if got := light.At(at(11.5, 2.5, 11-1.0/16), side); !near(got, flush) {
			t.Errorf("a side of the recess (side %d): light %v, want about the flush face's %v", side, got, flush)
		}
	}
	// Light still does not pass the wall: its far side is dark.
	if got := light.At(at(11.5, 2.5, 10), south^1); got[2] != 0 {
		t.Errorf("the far side of the wall: lamp light %v, want none", got)
	}
	// Nor does a point deep in a block find light it is not next to.
	if got := light.At(at(11.5, 2.5, 10.5), south); got[2] != 0 {
		t.Errorf("the middle of a block: lamp light %v, want none", got)
	}
}

// brick dresses every brick as a full block of plaster with the top
// layer of cubes gone where the block over it is open.
type brick struct{}

func (brick) Name() string                { return "brick" }
func (brick) Claims(*detail.Context) bool { return true }
func (brick) Dress(c *detail.Context, out *detail.Block) {
	out.Grid.Fill(detail.Plaster)
	if c.Open(0, 1, 0) {
		out.Grid.Box([3]int{0, detail.Cubes - 1, 0}, [3]int{detail.Cubes, detail.Cubes, detail.Cubes}, detail.Empty)
	}
}

// A Lighter is for one goroutine. The background work of detail is one
// chunk's cells on one worker with one Lighter (detail.BuildChunk), and
// several such jobs run at once: also two of the same chunk give the
// same meshes as one alone. Run with -race, this fails if a Lighter, or
// anything else that is written to, is shared between jobs.
func TestJobsOfDetailRunSideBySide(t *testing.T) {
	w, cx, cy, cz := stage()
	ox, oy, oz := cx*world.ChunkSize, cy*world.ChunkSize, cz*world.ChunkSize
	for x := 16; x < 20; x++ { // the wall goes on into the next cell
		for y := 1; y < 5; y++ {
			w.Set(ox+x, oy+y, oz+10, world.Brick)
		}
	}
	w.Set(ox+11, oy+2, oz+12, world.Torch)
	lighters := 0
	var mu sync.Mutex
	in := detail.Inputs{
		Set: detail.NewSetOf(map[world.BlockID]detail.Recipe{world.Brick: brick{}}),
		Light: func(cx, cy, cz int) detail.Light {
			mu.Lock()
			lighters++
			mu.Unlock()
			return NewLighter(w, cx, cy, cz)
		},
		PaletteRows: 1,
	}
	chunk := [3]int{cx, cy, cz}
	var jobs []detail.Job
	for _, c := range detail.CellsOf(chunk) {
		jobs = append(jobs, detail.Job{Cell: c, Level: detail.Fine, Parts: detail.PartsAll})
	}
	alone := detail.BuildChunk(context.Background(), w, in, chunk, jobs)
	if len(alone) != len(jobs) || alone[0].Quads() == 0 || alone[1].Quads() == 0 {
		t.Fatalf("%d meshes; the wall's two cells have %d and %d quads", len(alone), alone[0].Quads(), alone[1].Quads())
	}
	lit := false
	for _, q := range alone[0].Shell {
		lit = lit || q.Light[0][2] != 0
	}
	if !lit {
		t.Error("no quad has the torch's light: the test does not use the Lighter's lamps")
	}
	const workers = 4
	got := make([][]*detail.CellMesh, workers)
	var wg sync.WaitGroup
	for i := range got {
		wg.Add(1)
		go func() {
			defer wg.Done()
			got[i] = detail.BuildChunk(context.Background(), w, in, chunk, jobs)
		}()
	}
	wg.Wait()
	for i := range got {
		if !reflect.DeepEqual(got[i], alone) {
			t.Errorf("job %d, run beside others, gives other meshes than one run alone", i)
		}
	}
	if lighters != 1+workers {
		t.Errorf("%d Lighters were made for %d jobs: each job has its own, and one for all its cells", lighters, 1+workers)
	}
}

// The chunk mesher's parts of Dressed are detail's cells, in the same
// order.
func TestThePartsOfDressedAreDetailsCells(t *testing.T) {
	if DressedCells != world.ChunkSize/detail.CellSize || DressedParts != len(detail.CellsOf([3]int{})) {
		t.Fatalf("%d parts of %d a side, and detail has %d cells of %d blocks", DressedParts, DressedCells, len(detail.CellsOf([3]int{})), detail.CellSize)
	}
	chunk := [3]int{28, 2, 28}
	for i, c := range detail.CellsOf(chunk) {
		o := c.Origin()
		if got := DressedPart(o[0]-chunk[0]*world.ChunkSize, o[1]-chunk[1]*world.ChunkSize, o[2]-chunk[2]*world.ChunkSize); got != i {
			t.Errorf("cell %d of a chunk (%v) is part %d of Dressed", i, c, got)
		}
	}
	// What the mesher splits by is what detail dresses: a part is empty
	// exactly when its cell has no dressed block to draw.
	w, cx, cy, cz := stage()
	set := detail.NewSetOf(map[world.BlockID]detail.Recipe{world.Brick: brick{}})
	m := BuildLitWith(w, cx, cy, cz, func(w *world.World, x, y, z int) Dressing { return Dressing(set.Dressing(w, x, y, z)) })
	for i, c := range detail.CellsOf([3]int{cx, cy, cz}) {
		built := detail.Build(w, detail.Inputs{Set: set}, c, detail.Fine)
		if (m.Dressed[i].VertexCount() > 0) != (built.Blocks > 0) {
			t.Errorf("cell %v: its part of Dressed has %d vertices, and detail dresses %d blocks", c, m.Dressed[i].VertexCount(), built.Blocks)
		}
		if got := int(area(&m.Dressed[i]) + 0.5); got != built.Faces {
			t.Errorf("cell %v: its part of Dressed covers %d block faces, and detail counts %d", c, got, built.Faces)
		}
	}
}
