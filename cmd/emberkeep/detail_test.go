package main

import (
	"context"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/buildfx"
	"github.com/TysonLabs/emberkeep/data"
	"github.com/TysonLabs/emberkeep/internal/build"
	"github.com/TysonLabs/emberkeep/internal/detail"
	"github.com/TysonLabs/emberkeep/internal/mesh"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/workshop"
	"github.com/TysonLabs/emberkeep/internal/world"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
)

// The tests of fine detail in the client (#459, docs/detail.md, "What
// each builder supplies": ENGINE). They have no window: a card of their
// own counts what is sent and freed, and the scene's own put, remesh,
// queue and settle are run as the game runs them.

// boards is a recipe of the tests' own, so that they do not change when
// the game's recipes do: every block of planks, one material, whole.
type boards struct{}

func (boards) Name() string                { return "test_boards" }
func (boards) Claims(*detail.Context) bool { return true }
func (boards) Dress(_ *detail.Context, out *detail.Block) {
	out.Grid.Fill(detail.Plank)
}

// fakeCard stands in for the graphics card.
type fakeCard struct {
	live      int // meshes on the card
	sent      int // arrays sent in all
	bytes     int // vertex data sent in this frame
	mostBytes int // the most in one frame
	next      uint32
	blanked   int // quads blanked in all
}

func (c *fakeCard) blank(m *rl.Mesh, from, n int) {
	if m.VaoID == 0 || from < 0 || n <= 0 || (from+n)*6 > int(m.VertexCount) {
		panic("quads that the mesh does not have")
	}
	c.blanked += n
}

func (c *fakeCard) send(a *detail.Arrays) rl.Mesh {
	c.live++
	c.sent++
	c.bytes += a.Bytes()
	c.next++
	return rl.Mesh{VertexCount: int32(len(a.Positions) / 3), VaoID: c.next}
}

func (c *fakeCard) free(m *rl.Mesh) {
	if m.VaoID != 0 {
		c.live--
	}
	*m = rl.Mesh{}
}

// detailFixture is a scene with detail and no window.
type detailFixture struct {
	t    testing.TB
	w    *world.World
	s    *scene
	v    *detailView
	card *fakeCard
	// built counts the cells the jobs were asked for.
	built atomic.Int64
}

func newDetailFixture(t testing.TB, q detail.Quality) *detailFixture {
	t.Helper()
	pieces, err := detail.ShippedPieces()
	if err != nil {
		t.Fatal(err)
	}
	_, _, high := detail.Palette()
	f := &detailFixture{t: t, w: new(world.World), card: &fakeCard{}}
	f.v = &detailView{
		in: detail.Inputs{
			Set:         detail.NewSetOf(map[world.BlockID]detail.Recipe{world.Planks: boards{}}),
			Pieces:      pieces,
			PaletteRows: high,
			Light:       func(cx, cy, cz int) detail.Light { return mesh.NewLighter(f.w, cx, cy, cz) },
		},
		world:    f.w,
		card:     detailCard{send: f.card.send, free: f.card.free, blank: f.card.blank},
		cells:    map[detail.Cell]*detailCell{},
		heldBack: map[[3]int]bool{},
		frontier: math.Inf(1),
		busy:     true,
	}
	f.v.build = func(ctx context.Context, w *world.World, in detail.Inputs, chunk [3]int, jobs []detail.Job) []*detail.CellMesh {
		return detail.BuildChunk(ctx, w, in, chunk, jobs)
	}
	f.v.quality, f.v.policy = q, detail.PolicyFor(q)
	f.s = &scene{where: map[[3]int]int{}, detail: f.v, look: lit, loaded: true}
	old := cardUpload
	cardUpload = func(m *rl.Mesh) {
		// As gpumesh.Upload: the mesh no longer points at Go memory.
		m.Vertices, m.Texcoords, m.Texcoords2, m.Colors = nil, nil, nil, nil
	}
	t.Cleanup(func() {
		f.v.callOff()
		cardUpload = old
	})
	return f
}

// count has the fixture count the cells the jobs are asked for.
func (f *detailFixture) count() {
	inner := f.v.build
	f.v.build = func(ctx context.Context, w *world.World, in detail.Inputs, chunk [3]int, jobs []detail.Job) []*detail.CellMesh {
		f.built.Add(int64(len(jobs))) // on the job's goroutine
		return inner(ctx, w, in, chunk, jobs)
	}
}

// floor lays a floor of planks, one block thick.
func (f *detailFixture) floor(x0, x1, y, z0, z1 int) {
	for x := x0; x <= x1; x++ {
		for z := z0; z <= z1; z++ {
			if !f.w.Set(x, y, z, world.Planks) {
				f.t.Fatalf("could not put planks at %d %d %d", x, y, z)
			}
		}
	}
}

// mesh meshes chunks as the game does, through the scene's one builder,
// and puts them on the card.
func (f *detailFixture) mesh(chunks ...[3]int) {
	for _, c := range chunks {
		f.s.put(c, f.s.builder()(f.w, c[0], c[1], c[2]))
	}
}

// frame is one frame of detail with the eye at eye.
func (f *detailFixture) frame(eye [3]float64) {
	f.card.bytes = 0
	f.v.tend(eye, nil, f.s.detailBlocked, !f.s.loaded || f.s.waiting() > 0 || f.s.again.job != nil)
	f.card.mostBytes = max(f.card.mostBytes, f.card.bytes)
}

// finish meshes every chunk that waits, and takes the meshes.
func (f *detailFixture) finish() {
	for f.s.waiting() > 0 || f.s.again.job != nil {
		f.s.start(f.w, 1)
		f.s.collect()
	}
}

// wait waits for the jobs that run to finish, without taking what they
// made.
func (f *detailFixture) wait() {
	for _, j := range f.v.running {
		b := <-j.done
		j.done <- b
	}
}

// settle runs frames until detail is all there, and gives how many.
func (f *detailFixture) settle(eye [3]float64) int {
	f.t.Helper()
	for n := 1; n < 10000; n++ {
		f.wait()
		f.frame(eye)
		if f.v.settled() {
			return n
		}
	}
	f.t.Fatal("detail never settled")
	return 0
}

// shown lists the cells drawn in detail.
func (f *detailFixture) shown() map[detail.Cell]bool {
	out := map[detail.Cell]bool{}
	for c, dc := range f.v.cells {
		if dc.shown() {
			out[c] = true
		}
	}
	return out
}

// TestDetailStreamsInAndIsDrawnInPlaceOfItsPart: the cells whose part of
// Dressed has faces, and only those, are made in the background and
// swapped in; each is then drawn as its detail, and every other part as
// today.
func TestDetailStreamsInAndIsDrawnInPlaceOfItsPart(t *testing.T) {
	f := newDetailFixture(t, detail.High)
	f.floor(4, 11, 40, 4, 11)
	f.w.Set(40, 40, 40, world.Stone) // a block no recipe dresses, in another cell
	chunk := [3]int{0, 1, 0}
	f.mesh(chunk, [3]int{1, 1, 1})
	cell := detail.CellOf(4, 40, 4)
	if len(f.v.cells) != 1 || f.v.cells[cell] == nil {
		t.Fatalf("cells known %v, want only %v: nothing is kept for an empty cell", f.v.cells, cell)
	}
	d := &f.s.chunks[f.s.where[chunk]]
	part := mesh.DressedPart(4, 40-world.ChunkSize, 4) // from the chunk's lowest block
	if d.cells[part] != f.v.cells[cell] || d.dressed[part].VertexCount == 0 {
		t.Fatalf("the chunk's part %d does not name its cell", part)
	}
	if f.v.cells[cell].shown() {
		t.Fatal("a cell is drawn in detail before it was made")
	}
	eye := [3]float64{8, 44, 8}
	f.settle(eye)
	dc := f.v.cells[cell]
	if !dc.shown() || dc.level != detail.Full || f.v.quads != dc.quads() || dc.quads() == 0 {
		t.Fatalf("after streaming: shown %v at %v with %d quads, %d held", dc.shown(), dc.level, dc.quads(), f.v.quads)
	}
	want := detail.Build(f.w, f.v.in, cell, detail.Full)
	if dc.quads() != want.Quads() || f.card.live != len(want.ShellArrays)+len(want.PieceArrays) {
		t.Errorf("%d quads in %d meshes, want %d in %d", dc.quads(), f.card.live, want.Quads(), len(want.ShellArrays)+len(want.PieceArrays))
	}
	if f.v.stats.jobs == 0 || f.v.stats.made != 1 {
		t.Errorf("stats: %d jobs made %d cells", f.v.stats.jobs, f.v.stats.made)
	}
}

// TestAnEditTwoBlocksFromACellAcrossAChunksBorderForgetsIt: the chunks an
// edit meshes again do not name the cell on the other side of the border,
// and its detail reads that far (detail.EditReach). It falls to its part
// of Dressed at once, and is made again; a cell that is further keeps
// its detail.
func TestAnEditTwoBlocksFromACellAcrossAChunksBorderForgetsIt(t *testing.T) {
	f := newDetailFixture(t, detail.High)
	f.floor(20, 31, 40, 4, 11) // up to the border of chunk 0, in the cell {1, 2, 0}
	f.floor(2, 9, 40, 4, 11)   // far from the edit, in the cell {0, 2, 0}
	left, right := [3]int{0, 1, 0}, [3]int{1, 1, 0}
	f.mesh(left, right)
	eye := [3]float64{20, 44, 8}
	f.settle(eye)
	near, far := f.v.cells[detail.Cell{1, 2, 0}], f.v.cells[detail.Cell{0, 2, 0}]
	if !near.shown() || !far.shown() {
		t.Fatalf("not both in detail: near %v, far %v", near.shown(), far.shown())
	}

	// Three blocks from the cell: nothing of it changes.
	e := build.Place(f.w, [3]int{34, 40, 6}, 1, world.Stone)
	if !reflect.DeepEqual(e.Chunks, [][3]int{right}) {
		t.Fatalf("the edit meshes %v again, want only %v", e.Chunks, right)
	}
	f.s.remesh(f.w, e.Chunks)
	if !near.shown() || near.gen != 0 {
		t.Fatal("an edit three blocks away forgot the cell")
	}

	// Two blocks from it, across the chunk's border.
	e = build.Place(f.w, [3]int{33, 40, 6}, 1, world.Stone)
	if !reflect.DeepEqual(e.Chunks, [][3]int{right}) {
		t.Fatalf("the edit meshes %v again, want only %v", e.Chunks, right)
	}
	if got := detail.CellsNear([][3]int{{33, 40, 6}}); !containsCell(got, near.cell) || containsCell(got, far.cell) {
		t.Fatalf("CellsNear gives %v: the fixture is wrong", got)
	}
	f.s.remesh(f.w, e.Chunks)
	if near.shown() || near.level != detail.Plain || near.quads() != 0 {
		t.Fatalf("the cell two blocks from the edit keeps its detail: level %v, %d quads", near.level, near.quads())
	}
	if !far.shown() || far.gen != 0 {
		t.Error("a cell far from the edit lost its detail")
	}
	if f.v.quads != far.quads() {
		t.Errorf("%d quads held, want the far cell's %d", f.v.quads, far.quads())
	}
	// It is made again, of the world as it is now.
	f.settle(eye)
	if want := detail.Build(f.w, f.v.in, near.cell, detail.Full); !near.shown() || near.quads() != want.Quads() {
		t.Errorf("made again: shown %v with %d quads, want %d", near.shown(), near.quads(), want.Quads())
	}
}

func containsCell(cells []detail.Cell, c detail.Cell) bool {
	for _, x := range cells {
		if x == c {
			return true
		}
	}
	return false
}

// TestTheSignatureChangesForTheCellsNearAChangeAndNoOther: the signature
// an edit is checked by goes exactly as far as detail.CellsNear.
func TestTheSignatureChangesForTheCellsNearAChangeAndNoOther(t *testing.T) {
	w := new(world.World)
	for x := 0; x < 96; x++ {
		for z := 0; z < 96; z++ {
			w.Set(x, 40, z, world.Planks)
		}
	}
	var all []detail.Cell
	for x := 0; x < 6; x++ {
		for y := 1; y < 4; y++ {
			for z := 0; z < 6; z++ {
				all = append(all, detail.Cell{x, y, z})
			}
		}
	}
	for _, b := range [][3]int{{33, 41, 40}, {47, 41, 48}, {50, 46, 18}, {32, 41, 32}, {40, 40, 40}} {
		before := map[detail.Cell]uint64{}
		for _, c := range all {
			before[c] = detailSignature(w, c)
		}
		was := w.At(b[0], b[1], b[2])
		w.Set(b[0], b[1], b[2], world.Stone)
		near := detail.CellsNear([][3]int{b})
		for _, c := range all {
			if changed := detailSignature(w, c) != before[c]; changed != containsCell(near, c) {
				t.Errorf("block %v: the signature of cell %v changed %v, CellsNear says %v", b, c, changed, containsCell(near, c))
			}
		}
		w.Set(b[0], b[1], b[2], was)
	}
	// A block that loses a piece changes it too: the block is then drawn
	// as today.
	c := detail.CellOf(40, 40, 40)
	before := detailSignature(w, c)
	if w.Carve(40, 40, 40, func(x, y, z int) bool { return x == 0 && y == 7 && z == 0 }) == 0 {
		t.Fatal("could not chip the block")
	}
	if detailSignature(w, c) == before {
		t.Error("a chipped block left the signature as it was")
	}
}

// TestAChunkHeldByAPopMakesNoCell: while a placed block pops in, its
// chunk keeps the mesh from before the block. The cell at the edit falls
// to that old part of Dressed at once and is not made until the pop ends
// and the chunk is meshed: the block is never drawn twice.
func TestAChunkHeldByAPopMakesNoCell(t *testing.T) {
	f := newDetailFixture(t, detail.High)
	f.floor(4, 11, 40, 4, 11)
	chunk := [3]int{0, 1, 0}
	f.mesh(chunk)
	eye := [3]float64{8, 44, 8}
	f.settle(eye)
	dc := f.v.cells[detail.CellOf(4, 40, 4)]
	if !dc.shown() {
		t.Fatal("the floor is not in detail")
	}
	var pops buildfx.Pops
	f.s.pops = &pops
	placed := [3]int{8, 41, 8}
	e := build.Place(f.w, placed, 1, world.Planks)
	if e.Changed != 1 || !pops.Add(f.w, [][3]int{placed}, 10, nil) {
		t.Fatal("the block was not placed, or its pop did not start")
	}
	old := f.s.chunks[f.s.where[chunk]].dressed
	f.s.remesh(f.w, e.Chunks)
	if f.s.chunks[f.s.where[chunk]].dressed != old {
		t.Fatal("the chunk was meshed under the pop")
	}
	if dc.shown() {
		t.Fatal("the cell at the edit still draws its old detail")
	}
	if !f.v.heldBack[chunk] {
		t.Fatal("the view does not know the chunk is held")
	}
	f.count()
	for range 5 {
		f.frame(eye)
		f.wait()
	}
	if f.built.Load() != 0 || dc.shown() || len(f.v.running) != 0 {
		t.Fatalf("a cell of a held chunk was made: %d cells asked for, shown %v", f.built.Load(), dc.shown())
	}
	if f.v.settled() != true {
		t.Error("a held chunk keeps detail from settling: a picture would wait for ever")
	}
	// The pop ends: the chunk is meshed with the block, and the cell is made.
	f.s.remesh(f.w, pops.Release(10+buildfx.GrowSeconds()+1))
	if f.v.heldBack[chunk] {
		t.Fatal("the chunk is still held after its pop ended")
	}
	f.settle(eye)
	if want := detail.Build(f.w, f.v.in, dc.cell, detail.Full); !dc.shown() || dc.quads() != want.Quads() {
		t.Errorf("after the pop: shown %v with %d quads, want %d", dc.shown(), dc.quads(), want.Quads())
	}
}

// TestAChunkWithoutSplitDrawsNoCells: a chunk meshed without the Dresser
// has every face in Opaque. Detail over it would fight with them: none
// of its cells is known, made or drawn.
func TestAChunkWithoutSplitDrawsNoCells(t *testing.T) {
	f := newDetailFixture(t, detail.High)
	f.floor(4, 11, 40, 4, 11)
	chunk := [3]int{0, 1, 0}
	// Meshed as before #459.
	plainMesh := mesh.BuildLit(f.w, chunk[0], chunk[1], chunk[2])
	if plainMesh.Split || plainMesh.DressedVertices() != 0 {
		t.Fatal("BuildLit split a mesh")
	}
	f.s.put(chunk, plainMesh)
	// And a mesh that has parts but says it is not split: the guard.
	odd := f.s.builder()(f.w, chunk[0], chunk[1], chunk[2])
	if !odd.Split || odd.DressedVertices() == 0 {
		t.Fatal("the scene's builder did not split the mesh")
	}
	odd.Split = false
	f.s.put(chunk, odd)
	d := &f.s.chunks[f.s.where[chunk]]
	if len(f.v.cells) != 0 || d.cells != [mesh.DressedParts]*detailCell{} {
		t.Fatalf("a chunk without Split has cells: %v", f.v.cells)
	}
	for k := range d.dressed {
		if d.dressed[k].VertexCount != 0 {
			t.Fatalf("part %d of a chunk without Split is drawn", k)
		}
	}
	f.count()
	f.frame([3]float64{8, 44, 8})
	f.wait()
	if f.built.Load() != 0 || !f.v.settled() {
		t.Fatalf("%d cells made for a chunk without Split", f.built.Load())
	}
	// Meshed with the Dresser it has its cell; meshed without again, the
	// cell and its detail go.
	f.mesh(chunk)
	f.settle([3]float64{8, 44, 8})
	if len(f.shown()) != 1 {
		t.Fatalf("%d cells in detail, want 1", len(f.shown()))
	}
	f.s.put(chunk, plainMesh)
	if len(f.v.cells) != 0 || f.v.quads != 0 || f.card.live != 0 {
		t.Errorf("after a mesh without Split: %d cells, %d quads, %d meshes on the card", len(f.v.cells), f.v.quads, f.card.live)
	}
}

// TestEveryWayAChunkIsMeshedUsesTheOneBuilder: the look alone no longer
// says how a chunk is meshed. With detail off, or in the plain look, the
// mesh is the one of before #459.
func TestEveryWayAChunkIsMeshedUsesTheOneBuilder(t *testing.T) {
	for _, name := range []string{"main.go", "scene.go", "remesh.go"} {
		src, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		for _, banned := range []string{"look.build()", "startLook.build()", "mesh.BuildLit(", "mesh.BuildAsync("} {
			if strings.Contains(string(src), banned) {
				t.Errorf("%s meshes chunks with %s: use scene.builder or chunkBuilder", name, banned)
			}
		}
	}
	f := newDetailFixture(t, detail.High)
	f.floor(4, 11, 40, 4, 11)
	lit0 := f.s.builder()(f.w, 0, 1, 0)
	if !lit0.Split || lit0.DressedVertices() == 0 {
		t.Fatal("the lit look with detail does not split the mesh")
	}
	before := mesh.BuildLit(f.w, 0, 1, 0)
	f.v.setQuality(detail.Off)
	if !f.v.takeAgain() || f.v.takeAgain() {
		t.Error("turning detail off must mesh the land again, once")
	}
	if off := f.s.builder()(f.w, 0, 1, 0); !reflect.DeepEqual(off, before) {
		t.Error("with detail off the chunk's mesh is not that of before")
	}
	f.v.setQuality(detail.Medium)
	if !f.v.takeAgain() {
		t.Error("turning detail on must mesh the land again")
	}
	f.v.setQuality(detail.Low)
	if f.v.takeAgain() {
		t.Error("a change among Low, Medium and High meshed the land again")
	}
	f.s.look = plain
	if p := f.s.builder()(f.w, 0, 1, 0); p.Split || p.DressedVertices() != 0 {
		t.Error("the plain look split a mesh")
	}
	// The workshop's room is meshed from the copy without its hidden
	// layers, and the Dresser is asked about that copy.
	f.s.look, f.s.slice = lit, 1
	if !f.s.detailBlocked(workshop.Chunk) || f.s.detailBlocked([3]int{0, 1, 0}) {
		t.Error("only the workshop's chunk is blocked while a slice is shown")
	}
}

// bigBuild gives a build that makes every cell of quads quads, without
// reading the world.
func bigBuild(quads int) func(context.Context, *world.World, detail.Inputs, [3]int, []detail.Job) []*detail.CellMesh {
	return func(ctx context.Context, _ *world.World, in detail.Inputs, _ [3]int, jobs []detail.Job) []*detail.CellMesh {
		var out []*detail.CellMesh
		for _, j := range jobs {
			m := &detail.CellMesh{Cell: j.Cell, Level: j.Level, Parts: j.Parts, Blocks: 1, Faces: 1}
			if j.Parts&detail.PartShell != 0 {
				m.Shell = make([]detail.Quad, quads)
				for i := range m.Shell {
					m.Shell[i] = detail.Quad{W: 1, H: 1, Mat: detail.Plank, Side: 2}
				}
				m.ShellArrays = detail.Vertices(m.Shell, in.PaletteRows)
			}
			out = append(out, m)
		}
		return out
	}
}

// TestAFramesUploadsStayWithinTheBudget: detail sends at most
// Policy.UploadBytes of vertex data a frame, the first upload included; a
// large cell goes over several frames and is swapped in only when all of
// it is on the card.
func TestAFramesUploadsStayWithinTheBudget(t *testing.T) {
	for _, q := range []detail.Quality{detail.Low, detail.Medium, detail.High, detail.Ultra} {
		f := newDetailFixture(t, q)
		const quads = 3*detail.ArrayQuads + 100 // four arrays a cell
		f.v.build = bigBuild(quads)
		cells := []detail.Cell{{0, 2, 0}, {1, 2, 0}, {0, 2, 1}, {2, 2, 0}}
		for _, c := range cells {
			f.v.source(c, true, false)
		}
		eye := [3]float64{8, 40, 8}
		budget := f.v.policy.UploadBytes
		frames := 0
		for n := 0; !f.v.settled(); n++ {
			if n > 1000 {
				t.Fatalf("%v: never settled", q)
			}
			f.wait()
			f.frame(eye)
			if f.card.bytes > budget {
				t.Fatalf("%v: a frame sent %d bytes, over the budget of %d", q, f.card.bytes, budget)
			}
			if f.card.bytes > 0 {
				frames++
			}
			for _, c := range cells {
				dc := f.v.cells[c]
				if n := runQuads(dc.shell); dc.shown() && n != quads {
					t.Fatalf("%v: a cell is drawn with %d of its %d quads", q, n, quads)
				}
			}
		}
		if len(f.shown()) != len(cells) || f.v.quads != len(cells)*quads {
			t.Fatalf("%v: %d cells in detail with %d quads, want %d with %d", q, len(f.shown()), f.v.quads, len(cells), len(cells)*quads)
		}
		total := len(cells) * quads * detail.QuadBytes
		if least := (total + budget - 1) / budget; frames < least {
			t.Errorf("%v: %d bytes went in %d frames, fewer than the %d the budget allows", q, total, frames, least)
		}
		if f.card.mostBytes < detail.ArrayQuads*detail.QuadBytes || f.v.stats.mostBytes != f.card.mostBytes {
			t.Errorf("%v: the most a frame sent is %d (stats say %d): every frame can send one array", q, f.card.mostBytes, f.v.stats.mostBytes)
		}
	}
}

// TestTheLevelFollowsTheDistanceWithoutFlicker: a cell goes finer at once
// and coarser only a margin past its level's reach; walking along a
// boundary makes nothing again; while a new level is made the old one
// stays drawn; and between Full and Fine the shell is neither made nor
// sent again.
func TestTheLevelFollowsTheDistanceWithoutFlicker(t *testing.T) {
	f := newDetailFixture(t, detail.High)
	f.floor(4, 11, 40, 4, 11)
	f.mesh([3]int{0, 1, 0})
	cell := detail.CellOf(4, 40, 4) // x 0 to 15
	dc := f.v.cells[cell]
	at := func(dist float64) [3]float64 { return [3]float64{16 + dist, 40, 8} }
	if d := cell.Distance(at(50)); d != 50 {
		t.Fatalf("the fixture's distance is %v", d)
	}
	f.settle(at(40))
	if dc.level != detail.Full {
		t.Fatalf("at 40 blocks the cell is %v", dc.level)
	}
	f.count()
	sent := f.card.sent
	// Along the boundary of Full (48, and 8 of margin): nothing is made.
	for _, d := range []float64{50, 47, 55.9, 48.5, 30, 56, 49} {
		f.frame(at(d))
		f.wait()
		f.frame(at(d))
		if f.built.Load() != 0 || dc.level != detail.Full || !dc.shown() {
			t.Fatalf("at %v blocks: %d cells made again, level %v", d, f.built.Load(), dc.level)
		}
	}
	// Past the margin it goes to Fine. Only the pieces are made, and the
	// old meshes stay drawn until the new are on the card.
	inner := f.v.build
	gate := make(chan struct{})
	var asked []detail.Job
	f.v.build = func(ctx context.Context, w *world.World, in detail.Inputs, chunk [3]int, jobs []detail.Job) []*detail.CellMesh {
		asked = append(asked, jobs...)
		<-gate
		return inner(ctx, w, in, chunk, jobs)
	}
	shell := dc.shell[0].mesh.gpu.VaoID
	f.frame(at(60))
	for range 3 {
		f.frame(at(60))
		if !dc.shown() || dc.level != detail.Full || dc.shell[0].mesh.gpu.VaoID != shell {
			t.Fatal("the cell flickered while its next level was made")
		}
	}
	close(gate)
	f.settle(at(60))
	if len(asked) != 1 || asked[0].Level != detail.Fine || asked[0].Parts != detail.PartPlaced {
		t.Fatalf("from Full to Fine the job was %+v, want the pieces alone at Fine", asked)
	}
	if dc.level != detail.Fine || dc.shell[0].mesh.gpu.VaoID != shell || f.card.sent != sent {
		t.Fatalf("at 60 blocks: level %v; the shell was sent again: %v", dc.level, f.card.sent != sent)
	}
	// Back inside Full's reach it is finer at once.
	f.settle(at(47))
	if dc.level != detail.Full || dc.shell[0].mesh.gpu.VaoID != shell {
		t.Fatalf("at 47 blocks the cell is %v", dc.level)
	}
	// Coarse has a shell of its own, and beyond every reach the cell is
	// plain again, with nothing left on the card.
	f.settle(at(150))
	if dc.level != detail.Coarse || !dc.shown() || dc.shell[0].mesh.gpu.VaoID == shell {
		t.Fatalf("at 150 blocks the cell is %v", dc.level)
	}
	f.settle(at(199))
	if dc.level != detail.Coarse {
		t.Fatalf("at 199 blocks, inside the margin, the cell is %v", dc.level)
	}
	f.settle(at(201))
	if dc.shown() || dc.level != detail.Plain || f.v.quads != 0 || f.card.live != 0 {
		t.Fatalf("at 201 blocks: level %v, %d quads held, %d meshes on the card", dc.level, f.v.quads, f.card.live)
	}
	// And it is not made for what is not near.
	before := len(asked)
	for range 3 {
		f.frame(at(400))
		f.wait()
	}
	if len(asked) != before || !f.v.settled() {
		t.Error("a cell out of reach was made")
	}
}

// TestDetailIsCalledOffForAWorldWrite: a job does not hold the game back.
// settle calls it off and it returns at once; the cells it had finished
// are kept; the cell it was in is asked for again; and a cell called off
// twice running is next made in a held job, which counts as meshing.
func TestDetailIsCalledOffForAWorldWrite(t *testing.T) {
	f := newDetailFixture(t, detail.High)
	f.floor(4, 11, 40, 4, 11)  // the cell {0, 2, 0}
	f.floor(20, 27, 40, 4, 11) // the cell {1, 2, 0}, of the same chunk
	f.floor(36, 43, 40, 4, 11) // the cell {2, 2, 0}, of the next chunk
	f.mesh([3]int{0, 1, 0}, [3]int{1, 1, 0})
	eye := [3]float64{8, 44, 8}
	inner := f.v.build
	// The first cell of a job is made; the job then waits to be called off.
	f.v.build = func(ctx context.Context, w *world.World, in detail.Inputs, chunk [3]int, jobs []detail.Job) []*detail.CellMesh {
		out := inner(context.Background(), w, in, chunk, jobs[:1])
		if len(jobs) > 1 {
			<-ctx.Done()
		}
		return out
	}
	f.frame(eye)
	if len(f.v.running) != 2 {
		t.Fatalf("%d jobs run, want 2: one a chunk", len(f.v.running))
	}
	if f.s.meshing() {
		t.Fatal("a job of detail counts as meshing: server changes would wait for it")
	}
	f.s.settle() // the player is about to change the world
	if len(f.v.running) != 0 || f.v.stats.calledOff != 2 {
		t.Fatalf("after settle %d jobs run, %d called off", len(f.v.running), f.v.stats.calledOff)
	}
	first, second, other := f.v.cells[detail.Cell{0, 2, 0}], f.v.cells[detail.Cell{1, 2, 0}], f.v.cells[detail.Cell{2, 2, 0}]
	if second.asked || second.off != 1 || first.off != 0 {
		t.Fatalf("the cell the job was in: asked %v, called off %d", second.asked, second.off)
	}
	// What was finished is kept, and goes to the card in the next frame.
	f.v.build = func(ctx context.Context, w *world.World, in detail.Inputs, chunk [3]int, jobs []detail.Job) []*detail.CellMesh {
		<-ctx.Done()
		return nil
	}
	f.frame(eye)
	for len(f.v.arriving) > 0 {
		f.frame(eye) // a large cell goes to the card over several frames
	}
	if !first.shown() || !other.shown() || second.shown() {
		t.Fatalf("after the call off: first %v, other %v, second %v", first.shown(), other.shown(), second.shown())
	}
	if len(f.v.running) != 1 || f.v.running[0].held {
		t.Fatalf("the cell called off once is not asked for again in a job like any other")
	}
	f.s.settle()
	if second.off != 2 {
		t.Fatalf("called off %d times, want 2", second.off)
	}
	// Now it is held: server changes wait, the player's edit does not.
	f.frame(eye)
	if !f.v.holding() || !f.s.meshing() || len(f.v.running) != 1 || len(f.v.running[0].items) != 1 {
		t.Fatalf("a cell called off twice is not made held: holding %v", f.v.holding())
	}
	f.s.settle()
	if f.s.meshing() || len(f.v.running) != 0 {
		t.Fatal("the player's edit did not call a held job off")
	}
	f.v.build = inner
	f.settle(eye)
	if !second.shown() || second.off != 0 || f.v.holding() {
		t.Fatalf("the cell was never made: shown %v, called off %d", second.shown(), second.off)
	}
	if f.v.stats.wait <= 0 {
		t.Error("the wait of a world write was not measured")
	}
}

// TestNoJobStartsWhileAChunkWaitsOrTheLandLoads: chunks go first.
func TestNoJobStartsWhileAChunkWaitsOrTheLandLoads(t *testing.T) {
	f := newDetailFixture(t, detail.High)
	f.floor(4, 11, 40, 4, 11)
	f.mesh([3]int{0, 1, 0})
	eye := [3]float64{8, 44, 8}
	f.s.loaded = false
	f.frame(eye)
	if len(f.v.running) != 0 || f.v.settled() {
		t.Fatal("detail was made while the land loads, or says it is all there")
	}
	f.s.loaded = true
	f.s.queue([][3]int{{3, 1, 3}})
	f.frame(eye)
	if len(f.v.running) != 0 || f.v.settled() {
		t.Fatal("detail was made while a chunk waits to be meshed")
	}
	f.s.start(f.w, 1)
	f.frame(eye)
	if len(f.v.running) != 0 {
		t.Fatal("detail was made while a chunk is being meshed")
	}
	f.finish()
	f.settle(eye)
	if len(f.shown()) != 1 {
		t.Fatal("detail was not made once the chunks were done")
	}
}

// TestTheBudgetFreesTheFarthestAndDoesNotMakeThemAgain: over
// Policy.MaxQuads the farthest cells are freed first; the frontier keeps
// them from being made and freed frame after frame; a nearer cell is
// still made, and pushes a farther one out.
func TestTheBudgetFreesTheFarthestAndDoesNotMakeThemAgain(t *testing.T) {
	f := newDetailFixture(t, detail.High)
	f.v.build = bigBuild(100)
	f.count()
	f.v.policy.MaxQuads = 250                                          // two cells of 100, and not a third
	cells := []detail.Cell{{0, 2, 0}, {2, 2, 0}, {4, 2, 0}, {6, 2, 0}} // 32 blocks apart along x
	for _, c := range cells {
		f.v.source(c, true, false)
	}
	eye := [3]float64{8, 40, 8}
	f.settle(eye)
	held := func() (out []int) {
		for i, c := range cells {
			if f.v.cells[c].shown() {
				out = append(out, i)
			}
		}
		return out
	}
	if got := held(); !reflect.DeepEqual(got, []int{0, 1}) || f.v.quads != 200 {
		t.Fatalf("cells %v held with %d quads, want the two nearest with 200", got, f.v.quads)
	}
	made := f.built.Load()
	if made > int64(len(cells)) {
		t.Errorf("%d cells were made to fill a budget of two: some were made to be freed", made)
	}
	for range 50 {
		f.frame(eye)
		f.wait()
	}
	if f.built.Load() != made {
		t.Fatalf("at the budget's edge %d more cells were made in 50 frames", f.built.Load()-made)
	}
	// The eye moves to the far end: the cells there are nearer now, are
	// made, and push out the farthest.
	eye = [3]float64{104, 40, 8}
	f.settle(eye)
	if got := held(); !reflect.DeepEqual(got, []int{2, 3}) || f.v.quads != 200 {
		t.Fatalf("after the walk cells %v are held with %d quads, want the two nearest", got, f.v.quads)
	}
	// With room again the frontier is forgotten.
	f.v.policy.MaxQuads = 1000
	f.settle(eye)
	if len(held()) != 4 {
		t.Fatalf("with room for all, %d cells are held", len(held()))
	}
	// Freeing everything leaves nothing on the card.
	f.v.unload()
	if f.v.quads != 0 || f.card.live != 0 || len(f.v.cells) != 0 {
		t.Fatalf("unload left %d quads, %d meshes, %d cells", f.v.quads, f.card.live, len(f.v.cells))
	}
}

// TestALightChangeRefreshesWithTheOldMeshDrawn: a torch put near a wall
// changes the light of the chunks round it. The cell at the torch falls
// to plain; the others are made again with their old meshes drawn until
// the new are ready, and then carry the torch's light.
func TestALightChangeRefreshesWithTheOldMeshDrawn(t *testing.T) {
	f := newDetailFixture(t, detail.High)
	f.floor(4, 11, 40, 4, 11)  // the cell {0, 2, 0}
	f.floor(16, 27, 40, 4, 11) // the cell {1, 2, 0}
	// A roof, so that the sun and the sky are not all the light there is.
	for x := 0; x < 32; x++ {
		for z := 0; z < 32; z++ {
			f.w.Set(x, 46, z, world.Stone)
		}
	}
	var lamp [3]uint8 // the most lamp light of a quad, by cell x
	inner := f.v.build
	f.v.build = func(ctx context.Context, w *world.World, in detail.Inputs, chunk [3]int, jobs []detail.Job) []*detail.CellMesh {
		out := inner(ctx, w, in, chunk, jobs)
		for _, m := range out {
			for _, q := range m.Shell {
				for _, l := range q.Light {
					lamp[m.Cell[0]] = max(lamp[m.Cell[0]], l[2])
				}
			}
		}
		return out
	}
	f.mesh([3]int{0, 1, 0})
	eye := [3]float64{16, 44, 8}
	f.settle(eye)
	if lamp[0] != 0 || lamp[1] != 0 {
		t.Fatalf("lamp light %v with no lamp", lamp)
	}
	at, beside := f.v.cells[detail.Cell{0, 2, 0}], f.v.cells[detail.Cell{1, 2, 0}]
	e := build.Place(f.w, [3]int{12, 41, 8}, 1, world.Torch)
	if e.Changed != 1 || !e.GlowChanged {
		t.Fatalf("the torch was not placed: %+v", e)
	}
	f.s.remesh(f.w, e.Chunks)
	if at.shown() {
		t.Error("the cell at the torch keeps its detail")
	}
	if !beside.shown() || !beside.stale() {
		t.Fatalf("the cell beside: shown %v, to be made again %v", beside.shown(), beside.stale())
	}
	gate := make(chan struct{})
	lit1 := f.v.build
	f.v.build = func(ctx context.Context, w *world.World, in detail.Inputs, chunk [3]int, jobs []detail.Job) []*detail.CellMesh {
		<-gate
		return lit1(ctx, w, in, chunk, jobs)
	}
	for range 3 {
		f.frame(eye)
		if !beside.shown() {
			t.Fatal("the cell beside went plain while it was made again")
		}
	}
	close(gate)
	f.settle(eye)
	if !at.shown() || !beside.shown() || beside.stale() {
		t.Fatalf("after the refresh: at %v, beside %v, still old %v", at.shown(), beside.shown(), beside.stale())
	}
	if lamp[0] == 0 || lamp[1] == 0 || lamp[0] == 255 {
		t.Errorf("lamp light by cell %v: the torch does not light the detail", lamp)
	}
}

// TestAnotherWorldAndTheLookForgetDetail: leaving the world drops every
// cell and what is on its way; the look's change keeps the cells known
// and takes their detail off the card.
func TestAnotherWorldAndTheLookForgetDetail(t *testing.T) {
	f := newDetailFixture(t, detail.High)
	f.floor(4, 11, 40, 4, 11)
	f.mesh([3]int{0, 1, 0})
	eye := [3]float64{8, 44, 8}
	f.settle(eye)
	f.v.reset()
	if len(f.v.cells) != 1 || f.v.quads != 0 || f.card.live != 0 || f.v.settled() {
		t.Fatalf("reset: %d cells, %d quads, %d meshes, settled %v", len(f.v.cells), f.v.quads, f.card.live, f.v.settled())
	}
	f.settle(eye)
	// A job is running and a cell is on its way when the world goes.
	f.v.reset()
	f.frame(eye)
	if len(f.v.running) != 1 {
		t.Fatal("no job runs")
	}
	f.s.forgetMeshing()
	if len(f.v.cells) != 0 || len(f.v.running) != 0 || len(f.v.arriving) != 0 || f.card.live != 0 {
		t.Fatalf("forgetting the world left %d cells, %d jobs, %d on their way, %d meshes", len(f.v.cells), len(f.v.running), len(f.v.arriving), f.card.live)
	}
}

// TestANilViewIsDetailOff: with no view the scene works as before.
func TestANilViewIsDetailOff(t *testing.T) {
	var v *detailView
	v.setQuality(detail.High)
	v.changed([][3]int{{0, 0, 0}})
	v.forget(nil)
	v.refresh(nil)
	v.hold(nil)
	v.meshed([3]int{})
	v.callOff()
	v.collect()
	v.trim([3]float64{})
	v.tend([3]float64{}, nil, nil, false)
	v.reset()
	v.unload()
	v.close()
	v.leave()
	v.enter(proto.Land, worldgen.New(1, 1), nil)
	if v.dresser(lit) != nil || v.source(detail.Cell{}, true, false) != nil || v.holding() || !v.settled() || v.takeAgain() || v.want([3]float64{}, nil, nil) != nil {
		t.Fatal("a nil view does something")
	}
	if v.attach(rl.Shader{}) != nil || v.drew(3) != 0 || !strings.Contains(v.line(), "off") {
		t.Fatal("a nil view draws something")
	}
	var b detailBench
	b.add(v)
	if !strings.Contains(b.report(v), "off") {
		t.Fatal("the bench of a nil view")
	}
}

// TestTheDetailSettingAndTheFlag: the setting is kept as "detail", High
// when it is missing; its buttons are Ultra, High, Medium, Low, Off; -detail
// overrides it until a button is picked.
func TestTheDetailSettingAndTheFlag(t *testing.T) {
	defer func(old *detail.Quality) { detailOverride = old }(detailOverride)
	detailOverride = nil
	if q := (settings{}).detailQuality(); q != detail.High {
		t.Fatalf("with no setting the quality is %v", q)
	}
	if q := (settings{Detail: "nonsense"}).detailQuality(); q != detail.High {
		t.Fatalf("a setting that is not known gives %v", q)
	}
	if !reflect.DeepEqual(choices(setDetail), []string{"Ultra", "High", "Medium", "Low", "Off"}) {
		t.Fatalf("the buttons are %v", choices(setDetail))
	}
	path := filepath.Join(t.TempDir(), settingsFile)
	g := &game{keepAt: path}
	for i, want := range []detail.Quality{detail.Ultra, detail.High, detail.Medium, detail.Low, detail.Off} {
		g.pickChoice(setDetail, i)
		if g.detailQuality() != want || g.chosen(setDetail) != i {
			t.Fatalf("button %d gives %v, shown as button %d", i, g.detailQuality(), g.chosen(setDetail))
		}
		if kept := loadSettings(path); kept.Detail != want.String() {
			t.Fatalf("button %d was kept as %q", i, kept.Detail)
		}
	}
	// A file from before the setting has none, and saving one that was
	// never chosen leaves it out.
	if b, err := os.ReadFile(path); err != nil || !strings.Contains(string(b), `"detail":"off"`) {
		t.Fatalf("the file is %s (%v)", b, err)
	}
	fresh := filepath.Join(t.TempDir(), settingsFile)
	if err := saveSettings(fresh, settings{ReducedMotion: true}); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(fresh); strings.Contains(string(b), "detail") {
		t.Fatalf("a detail never chosen was kept: %s", b)
	}
	// The row is among the settings, under GRAPHICS.
	found := false
	for _, r := range settingList {
		found = found || r.at == setDetail && r.name == "Detail" && strings.Contains(r.about, "slow one")
	}
	if !found {
		t.Error("the Detail row is not in the Settings pane")
	}

	if err := parseDetailFlag("low"); err != nil || detailOverride == nil || g.detailQuality() != detail.Low {
		t.Fatalf("-detail low: %v, quality %v", err, g.detailQuality())
	}
	if g.settings.Detail != "off" {
		t.Fatal("-detail changed the setting")
	}
	if startDetail(true) != detail.Low || startDetail(false) != detail.Low {
		t.Fatal("the first meshing does not use -detail")
	}
	g.pickChoice(setDetail, 2)
	if detailOverride != nil || g.detailQuality() != detail.Medium {
		t.Fatal("a pick in Settings did not end -detail")
	}
	if startDetail(false) != detail.High {
		t.Fatal("a picture without -detail is not at High")
	}
	if err := parseDetailFlag("best"); err == nil {
		t.Fatal("-detail best was taken")
	}
	if err := parseDetailFlag(""); err != nil || detailOverride != nil {
		t.Fatal("no -detail is an override")
	}
}

// TestF3AndTheBenchCountDetail: the faces of detail are counted where the
// chunks' are.
func TestF3AndTheBenchCountDetail(t *testing.T) {
	f := newDetailFixture(t, detail.High)
	f.floor(4, 11, 40, 4, 11)
	f.mesh([3]int{0, 1, 0})
	f.settle([3]float64{8, 44, 8})
	dc := f.v.cells[detail.CellOf(4, 40, 4)]
	// As scene.draw does for a chunk in view, without the card.
	f.v.show(dc)
	st := &f.v.stats
	st.cells, st.quads, st.calls = 1, dc.quads(), len(dc.shell)+len(dc.pieces)
	if got := f.v.drew(2); got != dc.quads() || st.parts != 2 {
		t.Fatalf("drew gives %d quads and %d parts", got, st.parts)
	}
	line := f.v.line()
	for _, want := range []string{"detail high", "1 cells", "quads", "called off", "job"} {
		if !strings.Contains(line, want) {
			t.Errorf("F3's line %q does not say %q", line, want)
		}
	}
	var b detailBench
	b.add(f.v)
	b.add(f.v)
	rep := b.report(f.v)
	for _, want := range []string{"detail high", "quads drawn a frame", "draw calls a frame", "called off", "all there", "MB on the card"} {
		if !strings.Contains(rep, want) {
			t.Errorf("the bench's report does not say %q:\n%s", want, rep)
		}
	}
	if b.quads != 2*dc.quads() || b.mostQuads != f.v.quads {
		t.Errorf("the bench counted %d quads drawn, %d held at most", b.quads, b.mostQuads)
	}
	f.v.setQuality(detail.Off)
	if !strings.Contains(b.report(f.v), "detail off") {
		t.Error("the bench does not say detail is off")
	}
}

// slabs is a recipe of the tests' own that is plain at Coarse: every
// block of stone, whole, in detail only at 6 cm and finer.
type slabs struct{}

func (slabs) Name() string                { return "test_slabs" }
func (slabs) Claims(*detail.Context) bool { return true }
func (slabs) PlainWhenCoarse() bool       { return true }
func (slabs) Dress(_ *detail.Context, out *detail.Block) {
	out.Grid.Fill(detail.Stone)
}

// TestABlockThatIsPlainWhenCoarseCostsNothingPastFine: the faces of such
// a block are in the chunk's Near parts. A cell that has only such blocks
// is never made Coarse; a cell that has others too is made Coarse without
// them, and their plain faces stay drawn under it.
func TestABlockThatIsPlainWhenCoarseCostsNothingPastFine(t *testing.T) {
	f := newDetailFixture(t, detail.High)
	f.v.in.Set = detail.NewSetOf(map[world.BlockID]detail.Recipe{world.Planks: boards{}, world.Stone: slabs{}})
	chunk := [3]int{0, 1, 0}
	// One cell of stone alone, and one of stone with a strip of planks.
	for x := 4; x < 12; x++ {
		for z := 4; z < 12; z++ {
			f.w.Set(x, 40, z, world.Stone)
			f.w.Set(x, 40, z+16, world.Stone)
		}
		f.w.Set(x, 41, 24, world.Planks)
	}
	f.mesh(chunk)
	alone, mixed := detail.CellOf(4, 40, 4), detail.CellOf(4, 40, 20)
	d := &f.s.chunks[f.s.where[chunk]]
	pa, pm := mesh.DressedPart(4, 40-world.ChunkSize, 4), mesh.DressedPart(4, 40-world.ChunkSize, 20)
	if d.dressed[pa].VertexCount != 0 || d.near[pa].VertexCount == 0 || d.nearFaces[pa] == 0 {
		t.Fatalf("the cell of stone alone: %d vertices in Dressed and %d in Near, want none and some", d.dressed[pa].VertexCount, d.near[pa].VertexCount)
	}
	if d.dressed[pm].VertexCount == 0 || d.near[pm].VertexCount == 0 {
		t.Fatalf("the mixed cell: %d vertices in Dressed and %d in Near, want some of both", d.dressed[pm].VertexCount, d.near[pm].VertexCount)
	}
	a, m := f.v.cells[alone], f.v.cells[mixed]
	if a == nil || m == nil || a.far || !m.far {
		t.Fatalf("the cells: %v (far %v) and %v (far %v)", a != nil, a != nil && a.far, m != nil, m != nil && m.far)
	}
	// Inside Fine's reach both are in detail, the stone too.
	f.settle([3]float64{8 + 60, 40, 16})
	if !a.shown() || a.level != detail.Fine || !m.shown() || m.level != detail.Fine {
		t.Fatalf("at 60 blocks: the cells are %v and %v", a.level, m.level)
	}
	if want := detail.Build(f.w, f.v.in, mixed, detail.Fine); m.quads() != want.Quads() || want.Blocks != 64+8 {
		t.Errorf("the mixed cell at Fine: %d quads, want %d of %d blocks", m.quads(), want.Quads(), want.Blocks)
	}
	// Past it the cell of stone alone is plain, with nothing on the card,
	// and is not asked for; the mixed one is Coarse, of its planks alone.
	f.count()
	f.settle([3]float64{8 + 150, 40, 16})
	if a.shown() || a.level != detail.Plain || a.quads() != 0 {
		t.Errorf("at 150 blocks the cell of stone alone is %v with %d quads, want plain", a.level, a.quads())
	}
	want := detail.Build(f.w, f.v.in, mixed, detail.Coarse)
	if !m.shown() || m.level != detail.Coarse || m.quads() != want.Quads() || want.Blocks != 8 {
		t.Errorf("at 150 blocks the mixed cell is %v with %d quads, want coarse with %d of %d blocks", m.level, m.quads(), want.Quads(), want.Blocks)
	}
	if n := f.built.Load(); n != 1 {
		t.Errorf("%d cells were built for Coarse, want the mixed one alone", n)
	}
	if f.v.quads != m.quads() {
		t.Errorf("%d quads held, want the mixed cell's %d", f.v.quads, m.quads())
	}
}

// dips is a recipe of the tests' own with a recess that runs on from
// block to block: planks with the top layer of small cubes gone.
type dips struct{}

func (dips) Name() string                { return "test_dips" }
func (dips) Claims(*detail.Context) bool { return true }
func (dips) Dress(c *detail.Context, out *detail.Block) {
	out.Grid.Fill(detail.Plank)
	if c.Open(0, 1, 0) {
		out.Grid.Box([3]int{0, detail.Cubes - 1, 0}, [3]int{detail.Cubes, detail.Cubes, detail.Cubes}, detail.Empty)
	}
}

// TestSheetsAreDrawnOnlyTowardsACellThatIsNotInDetail: a recess that runs
// on over a cell's border is closed by sheets in both cells
// (detail.CellMesh.Sheets). They are on the card, and counted, but a
// side's are drawn only while the cell on that side is not drawn in
// detail with the same shell: so a set-back panel has no strip across it
// every 16 blocks, and a cell beside a plain one still has no hole.
func TestSheetsAreDrawnOnlyTowardsACellThatIsNotInDetail(t *testing.T) {
	f := newDetailFixture(t, detail.High)
	f.v.in.Set = detail.NewSetOf(map[world.BlockID]detail.Recipe{world.Planks: dips{}})
	f.floor(8, 23, 40, 4, 11) // over the border of two cells, at x = 16
	f.mesh([3]int{0, 1, 0})
	west, east := f.v.cells[detail.CellOf(8, 40, 4)], f.v.cells[detail.CellOf(16, 40, 4)]
	f.settle([3]float64{16, 44, 8})
	if !west.shown() || !east.shown() {
		t.Fatal("the two cells are not in detail")
	}
	want := detail.Build(f.w, f.v.in, west.cell, detail.Full)
	if len(west.sheets[0]) == 0 || west.sheetQuads[0] != len(want.Sheets[0]) || west.sheetQuads[0] == 0 || len(east.sheets[1]) == 0 {
		t.Fatalf("the west cell has %d meshes of %d sheet quads on its east side (want %d quads), the east cell %d meshes on its west", len(west.sheets[0]), west.sheetQuads[0], len(want.Sheets[0]), len(east.sheets[1]))
	}
	if west.quads() != want.Quads() || f.v.quads != west.quads()+east.quads() {
		t.Errorf("the west cell holds %d quads, want %d with its sheets; %d held in all", west.quads(), want.Quads(), f.v.quads)
	}
	if !f.v.joins(west, 0) || !f.v.joins(east, 1) {
		t.Error("two cells in detail side by side: the sheets between them are drawn")
	}
	if f.v.joins(west, 1) || f.v.joins(west, 2) {
		t.Error("a side with no cell in detail: its sheets are not drawn")
	}
	// The east cell at another fineness, or plain: the west cell's sheets
	// are drawn again.
	east.level = detail.Coarse
	if f.v.joins(west, 0) {
		t.Error("the next cell is coarse: the sheets towards it are not drawn")
	}
	east.level = detail.Fine // Full and Fine have one shell
	if !f.v.joins(west, 0) {
		t.Error("the next cell is fine and this one full: the sheets between them are drawn")
	}
	live := f.card.live
	f.v.forget([]detail.Cell{east.cell})
	if f.v.joins(west, 0) {
		t.Error("the next cell is plain: the sheets towards it are not drawn")
	}
	if f.card.live != live || east.quads() != 0 || f.v.quads != west.quads() { // the two share their mesh
		t.Errorf("a forgotten cell keeps %d quads; %d meshes on the card, %d before", east.quads(), f.card.live, live)
	}
	f.v.forget([]detail.Cell{west.cell})
	if f.card.live != 0 || f.v.quads != 0 {
		t.Errorf("with both forgotten: %d meshes on the card and %d quads held", f.card.live, f.v.quads)
	}
}

// testRing is a place of the tests' own in the training grounds: it
// dresses the wall, and keeps the floor as it is drawn today.
type testRing struct{ lo, hi [3]int }

func (testRing) Name() string                               { return "test_ring" }
func (r testRing) Bounds() (lo, hi [3]int)                  { return r.lo, r.hi }
func (testRing) Claims(c *detail.Context) bool              { return c.Block == world.Brick }
func (testRing) Plain(c *detail.Context) bool               { return c.Block == world.Sand }
func (testRing) Dress(_ *detail.Context, out *detail.Block) { out.Grid.Fill(detail.Stone) }

// testRingMade counts the times the ring was made from a world.
var testRingMade int

func init() {
	detail.RegisterRealm("test_ring", detail.RealmGrounds, func(w *world.World) []detail.Place {
		testRingMade++
		if w.At(80, 8, 80) != world.Brick {
			return nil // not whole: there is no wall yet
		}
		return []detail.Place{testRing{[3]int{80, 0, 80}, [3]int{112, 20, 112}}}
	})
}

// TestAnotherWorldGetsItsOwnPlaces: going to the training grounds drops
// the land's recipes at once and takes up the grounds' when they are
// whole; the wall is then drawn in detail and the sand as today; and the
// way home gives the land's recipes again.
func TestAnotherWorldGetsItsOwnPlaces(t *testing.T) {
	f := newDetailFixture(t, detail.High)
	f.floor(100, 110, 10, 100, 110)
	f.mesh([3]int{3, 0, 3})
	f.settle([3]float64{105, 12, 105})
	if len(f.shown()) == 0 {
		t.Fatal("nothing is drawn in detail before leaving")
	}

	f.s.where, f.s.chunks = map[[3]int]int{}, nil
	f.v.leave()
	if len(f.v.cells) != 0 || f.card.live != 0 {
		t.Fatalf("%d cells and %d meshes are kept of the world that was left", len(f.v.cells), f.card.live)
	}
	if f.v.dresser(lit) != nil {
		t.Fatal("a world that has not come has recipes")
	}

	*f.w = world.World{}
	for x := 80; x < 112; x++ {
		for z := 80; z < 112; z++ {
			f.w.Set(x, 7, z, world.Sand)
			if x == 80 || x == 111 || z == 80 || z == 111 {
				f.w.Set(x, 8, z, world.Brick)
			}
		}
	}
	was := testRingMade
	f.v.enter(proto.Grounds, worldgen.Land{}, nil)
	if testRingMade != was+1 {
		t.Fatalf("the grounds' places were made %d times, want once", testRingMade-was)
	}
	walls, sand := 0, 0
	for x := 80; x < 112; x++ {
		for z := 80; z < 112; z++ {
			for y := 0; y < 20; y++ {
				switch f.w.At(x, y, z) {
				case world.Brick:
					if f.v.in.Set.Dresses(f.w, x, y, z) {
						walls++
					}
				case world.Sand:
					if f.v.in.Set.Dresses(f.w, x, y, z) {
						sand++
					}
				}
			}
		}
	}
	if walls == 0 || sand != 0 {
		t.Fatalf("%d blocks of the wall and %d of the sand are dressed, want some and none", walls, sand)
	}
	f.mesh([3]int{2, 0, 2}, [3]int{2, 0, 3}, [3]int{3, 0, 2}, [3]int{3, 0, 3})
	f.settle([3]float64{96, 10, 96})
	if len(f.shown()) == 0 {
		t.Fatal("the wall of the grounds is not drawn in detail")
	}

	f.v.leave()
	f.v.enter(proto.Dungeon, worldgen.Land{}, nil)
	for _, p := range f.v.in.Set.Places() {
		if p.Name() == "test_ring" {
			t.Fatal("a dungeon has the grounds' place")
		}
	}
}

// TestThePiecesReadEarlyAreAllThere: detail made while the pieces are
// still being read in the background waits for them. Run it alone with
// -race: the pieces are read once in a program.
func TestThePiecesReadEarlyAreAllThere(t *testing.T) {
	readPiecesEarly()
	v, err := newDetail(new(world.World), worldgen.New(1, 1), detail.High)
	if err != nil {
		t.Fatal(err)
	}
	files, err := data.Pieces.ReadDir(detail.PiecesDir)
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, f := range files {
		if strings.HasSuffix(f.Name(), ".json") {
			n++
		}
	}
	if got := len(v.in.Pieces.Names()); n == 0 || got != n {
		t.Fatalf("detail has %d pieces, want the %d of data/pieces", got, n)
	}
	if _, _, high := detail.Palette(); v.in.PaletteRows != high {
		t.Fatalf("the palette has %d rows and detail draws with %d", high, v.in.PaletteRows)
	}
}
