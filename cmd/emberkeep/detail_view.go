package main

import (
	"context"
	"math"
	"sort"
	"time"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/internal/detail"
	"github.com/TysonLabs/emberkeep/internal/mesh"
	"github.com/TysonLabs/emberkeep/internal/world"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
)

// detailCell is one cell that has something to dress (its part of its
// chunk's Dressed mesh has faces) or a fitting. Its blocks are drawn in detail when it holds a
// shell, and as that part of Dressed when it does not: too far, not made
// yet, just edited, over the budget.
type detailCell struct {
	cell  detail.Cell
	chunk [3]int
	place int       // in its column's list (detail_near.go)
	at    rl.Matrix // to its lowest corner: where its fittings are drawn
	// level is the level of the meshes on the card, or Plain for none.
	level detail.Level
	// shell and pieces are the two parts on the card, changed apart
	// (detail.Remake), as runs in meshes shared with the other cells of
	// their job (detail_join.go), and the quads they hold.
	shell, pieces          []detailRun
	shellQuads, pieceQuads int
	// sheets are the shell's sheets at the cell's border, by the side
	// the next cell is on (detail.CellMesh.Sheets): a side's are drawn
	// only while that cell is not drawn in detail with the same shell.
	sheets     [6][]detailRun
	sheetQuads [6]int
	// far says the cell has blocks that are in detail at every level
	// (its part of mesh.ChunkMesh.Dressed has faces). A cell without is
	// never made Coarse: there would be nothing in it.
	far bool
	// sig is the signature of the blocks the meshes were made from
	// (detailSignature): what an edit near is checked against.
	sig uint64
	// detailAsking is how the blocks' detail is asked for; fits has its
	// own.
	detailAsking
	// barren says a build of it gave nothing to draw: it is not asked
	// for again until it changes.
	barren bool
	// near is far for the blocks that are in detail at 6 cm and finer
	// (mesh.ChunkMesh.Near). A cell with neither dresses no block: it is
	// known for its fittings alone.
	near bool
	// bare says its chunk was meshed with nothing dressed (detail off, the
	// plain look): its fittings go by detail.BarePolicy.
	bare bool
	// fits is the pieces players put in the cell, or nil for none
	// (detail_fittings.go).
	fits *cellFits
}

// detailAsking is the state of something that jobs make: a cell's detail,
// or its fittings.
type detailAsking struct {
	// version counts the times its light went old (refresh), and
	// built is the version its meshes are of. They differ while it
	// waits to be made again; the old meshes stay drawn.
	version, built uint32
	// gen counts the times it was forgotten. A job's of an older gen is
	// dropped when it comes.
	gen uint32
	// asked says a job is making it, or its meshes are on their way to
	// the card.
	asked bool
	// off is how often the job that was making it was called off, since
	// it was last made. At detailHeldAfter the next job of it is held.
	off int
	// cost is the quads it held when the budget last freed it, or 0: it
	// is not made again where that many would not fit (want).
	cost int
}

// shown reports whether the cell is drawn in detail: it holds a shell.
// Otherwise its part of Dressed is drawn.
func (c *detailCell) shown() bool { return c != nil && c.level != detail.Plain && len(c.shell) > 0 }

// quads is how many quads the cell holds on the card.
func (c *detailCell) quads() int {
	n := c.shellQuads + c.pieceQuads
	for _, q := range c.sheetQuads {
		n += q
	}
	return n
}

// stale reports whether the meshes are of an older light.
func (c *detailAsking) stale() bool { return c.built != c.version }

// detailHeldAfter is how often a cell is called off running before its
// next job is held: it then counts as meshing, and server changes wait
// for it (docs/detail.md, "No starving").
const detailHeldAfter = 2

// detailCard is the graphics card as detail uses it. Tests put a card of
// their own in its place: they have no window.
type detailCard struct {
	// send puts one vertex array on the card.
	send func(a *detail.Arrays) rl.Mesh
	// free takes a mesh off it.
	free func(m *rl.Mesh)
	// blank makes n quads of a mesh of send's, from quad from on, draw
	// nothing.
	blank func(m *rl.Mesh, from, n int)
}

// detailView is the fine detail of the world the scene draws: which cells
// have any, at which level each is drawn, the jobs that make them and
// what is held on the graphics card. A nil *detailView is detail off:
// every method does nothing.
//
// Everything here runs on the frame thread. Only detail.BuildChunk and
// detailSignature run on a job's goroutine (detail_jobs.go).
type detailView struct {
	quality detail.Quality
	policy  detail.Policy
	in      detail.Inputs
	world   *world.World
	card    detailCard
	// build makes the cells of one chunk: detail.BuildChunk. Tests put
	// their own in its place.
	build func(ctx context.Context, w *world.World, in detail.Inputs, chunk [3]int, jobs []detail.Job) []*detail.CellMesh

	// cells holds every cell whose part of Dressed has faces or that has
	// a fitting, and no other: nothing is remembered for an empty cell.
	cells map[detail.Cell]*detailCell
	// columns are the same cells by the x and z of their chunk, holds
	// those with meshes on the card, and fitted those of them with
	// fittings on it, in the order of cellBefore (detail_near.go).
	columns map[[2]int][]*detailCell
	holds   map[*detailCell]bool
	fitted  []*detailCell
	// quiet says the last look, from lookedAt, found nothing to make and
	// nothing has changed since (calm).
	quiet    bool
	lookedAt [3]float64
	// heldBack are the chunks a placed block's pop holds: the world has
	// the block, and the chunk's mesh is still the old one. No cell of
	// them is made until the chunk is meshed (meshed).
	heldBack map[[3]int]bool
	// quads is the quads held on the card: what Policy.MaxQuads counts.
	quads int
	// frontier is the distance of the nearest cell freed, or not made,
	// for the budget since the quads held were last under the refill
	// mark (detail.Policy.Fits); farthest is the distance of the
	// farthest cell held, as of the last trim.
	frontier, farthest float64

	// eye is where the camera was in the last frame, and slice how many
	// layers of the workshop's room are shown, 0 for all.
	eye   [3]float64
	slice int
	// sees reports whether something of a cell's fittings may be in view
	// this frame; nil is all of them.
	sees func(detail.Cell) bool

	running  []*detailJob
	arriving []*detailArrival
	// busy says the last frame found cells to make, or could not look.
	busy bool
	// again says the land must be meshed again: detail went on or off,
	// which changes the split of Opaque and Dressed.
	again bool

	// work is the frame's shared budget (framework.go).
	work *frameWork

	stats detailStats

	// The graphics card's side (detail_draw.go): the block shader with
	// the palette as its texture.
	material rl.Material
	loaded   bool
	shadowed bool
	plain    rl.Shader // the default material's own shader, to unload it with
	palette  []uint8   // the palette picture, wide by high
	now      []*detailCell
	// nowMeshes are the meshes to draw this frame (noteCells).
	nowMeshes []*detailMesh
}

// newDetail makes the detail of world w on land l at a quality. It reads
// the game's pieces and freezes the materials (detail.Palette). It needs
// no window: attach gives it the graphics card.
func newDetail(w *world.World, l worldgen.Land, quality detail.Quality) (*detailView, error) {
	began := time.Now()
	in, err := detailInputs(w, l)
	if err != nil {
		return nil, err
	}
	glog.Printf("fine detail: its recipes and %d pieces were ready after %.0f ms", len(in.Pieces.Names()), ms(time.Since(began)))
	pix, _, high := detail.Palette()
	in.PaletteRows = high
	v := &detailView{
		in: in, world: w, palette: pix,
		build:    detail.BuildChunk,
		cells:    map[detail.Cell]*detailCell{},
		heldBack: map[[3]int]bool{},
		frontier: math.Inf(1),
	}
	v.quality, v.policy = quality, detail.PolicyFor(quality)
	v.busy = true // until the first frame has looked
	return v, nil
}

// leave drops the world the player left: no cell of it is kept, and no
// recipe. Until enter, every chunk is meshed as with detail off.
func (v *detailView) leave() {
	if v == nil {
		return
	}
	v.unload()
	v.in.Set = nil
}

// enter takes up the recipes of the world the player is now in (a world
// of the protocol's: proto.Land and the others). Call it when that world
// has come whole and before it is meshed: the places of a dungeon and of
// the grounds are found in its blocks. of is what a quest's set piece is a
// copy of: it has that world's recipes. nil anywhere else.
func (v *detailView) enter(realm int, l worldgen.Land, of *copyOf) {
	if v == nil {
		return
	}
	v.unload()
	if of != nil {
		v.in.Set = of.set(l)
		return
	}
	v.in.Set = detailSet(realm, v.world, l)
}

// setQuality takes up the Detail setting. Between Off and any other the
// land must be meshed again (takeAgain): the split of Opaque and Dressed
// changes. Among the others only cells are freed or made.
func (v *detailView) setQuality(q detail.Quality) {
	if v == nil || q == v.quality {
		return
	}
	was := v.quality
	v.quality, v.policy = q, detail.PolicyFor(q)
	v.frontier = math.Inf(1)
	v.stir()
	if (was == detail.Off) != (q == detail.Off) {
		v.reset()
		v.again = true
	}
}

// takeAgain reports, once, that the land must be meshed again.
func (v *detailView) takeAgain() bool {
	if v == nil || !v.again {
		return false
	}
	v.again = false
	return true
}

// dresser gives the chunk mesher's question in a look: nil with detail
// off and in the plain look, which draws none.
func (v *detailView) dresser(l look) mesh.Dresser {
	if v == nil || v.quality == detail.Off || l != lit {
		return nil
	}
	return detailDresser(v.in.Set)
}

// source tells the view what a chunk's new mesh says of one cell: far is
// whether its part of Dressed has faces, and near whether its part of
// Near has. It gives the cell to draw in place of those parts, or nil for
// a cell with nothing to dress, of which nothing is kept.
func (v *detailView) source(c detail.Cell, far, near bool) *detailCell {
	if v == nil {
		return nil
	}
	dc := v.cells[c]
	if !far && !near {
		if dc != nil {
			v.forget1(dc)
			dc.far, dc.near = false, false
			v.dropEmpty(dc)
		}
		return nil
	}
	if dc == nil {
		dc = v.newCell(c)
	}
	if dc.far != far || dc.near != near {
		v.stir()
	}
	dc.far, dc.near = far, near
	return dc
}

// levelOf gives the level a cell is to be drawn at, dist blocks from the
// eye (detail.Policy.LevelAt): Plain in place of Coarse for a cell whose
// blocks are all plain at Coarse (detail.PlainWhenCoarse).
func (v *detailView) levelOf(dc *detailCell, dist float64) detail.Level {
	if !dc.far && !dc.near {
		return detail.Plain
	}
	l := v.policy.LevelAt(dist, dc.level)
	if l == detail.Coarse && !dc.far {
		return detail.Plain
	}
	return l
}

// hold notes chunks a placed block's pop holds back from being meshed.
func (v *detailView) hold(chunks [][3]int) {
	if v == nil {
		return
	}
	for _, c := range chunks {
		v.heldBack[c] = true
	}
}

// meshed notes that a chunk has a new mesh: it is held back no more.
func (v *detailView) meshed(chunk [3]int) {
	if v != nil {
		delete(v.heldBack, chunk)
		v.stir()
	}
}

// detailSignature gives a number for everything a cell's detail is made
// from but the light: the blocks, and which of them have lost pieces, up
// to detail.EditReach from the cell on every side, diagonals too. That is
// what detail.CellsNear goes by: a changed block changes the signature of
// exactly the cells CellsNear lists for it, and of no other. It only
// reads the world.
func detailSignature(w *world.World, c detail.Cell) uint64 {
	const r = detail.EditReach
	o := c.Origin()
	h := uint64(14695981039346656037)
	for y := o[1] - r; y < o[1]+detail.CellSize+r; y++ {
		for z := o[2] - r; z < o[2]+detail.CellSize+r; z++ {
			for x := o[0] - r; x < o[0]+detail.CellSize+r; x++ {
				b := uint64(w.At(x, y, z)) << 1
				if w.PartAt(x, y, z) != nil {
					b |= 1
				}
				h = (h ^ b) * 1099511628211
			}
		}
	}
	return h
}

// changed is told that the world's blocks changed somewhere in chunks, or
// that their light did: the chunks an edit, a server change, a carve or a
// regrowth gives to mesh again (build.Edit.Chunks, carve.Chunks). It must
// be called after the change, for every one, with detail called off
// before it (callOff).
//
// Those lists name chunks, not blocks, and a chunk the server sends
// whole names none at all. So the cells to forget are found from the
// blocks themselves: every cell that holds detail within
// detail.EditReach of a named chunk has its signature taken again, and
// is forgotten if it differs: exactly the cells of detail.CellsNear for
// the blocks that changed. A forgotten cell draws its part of Dressed at
// once. The other cells of the named chunks have only an older light:
// they are made again with their old meshes still drawn (refresh).
func (v *detailView) changed(chunks [][3]int) {
	if v == nil || len(chunks) == 0 {
		return
	}
	v.callOff() // a job still running would be of the world as it was
	for _, ch := range chunks {
		v.takeFittings(ch)
	}
	if len(v.cells) == 0 {
		return
	}
	w := v.world
	const n = world.ChunkSize / detail.CellSize
	seen := map[detail.Cell]bool{}
	var forget []detail.Cell
	for _, ch := range chunks {
		// The chunk's own cells and the ring of cells round it: a block
		// of the chunk is within EditReach of no other.
		for dy := -1; dy <= n; dy++ {
			for dz := -1; dz <= n; dz++ {
				for dx := -1; dx <= n; dx++ {
					c := detail.Cell{ch[0]*n + dx, ch[1]*n + dy, ch[2]*n + dz}
					if seen[c] {
						continue
					}
					seen[c] = true
					dc := v.cells[c]
					if dc == nil || !v.made(dc) {
						continue
					}
					if !v.same(w, dc) {
						forget = append(forget, c)
					}
				}
			}
		}
	}
	v.forget(forget)
	v.refresh(chunks)
}

// made reports whether a cell has meshes on the card or on their way.
func (v *detailView) made(dc *detailCell) bool {
	return dc.level != detail.Plain || dc.barren || v.arrivalOf(dc) != nil
}

// same reports whether the blocks a cell's meshes were made from, those
// on the card and those on their way, are the blocks of w now.
func (v *detailView) same(w *world.World, dc *detailCell) bool {
	sig := detailSignature(w, dc.cell)
	if (dc.level != detail.Plain || dc.barren) && dc.sig != sig {
		return false
	}
	if a := v.arrivalOf(dc); a != nil && a.sig != sig {
		return false
	}
	return true
}

// forget drops the detail of cells whose blocks changed
// (detail.CellsNear): each draws its part of Dressed at once, and is made
// again when its chunk has its new mesh.
func (v *detailView) forget(cells []detail.Cell) {
	if v == nil {
		return
	}
	for _, c := range cells {
		if dc := v.cells[c]; dc != nil {
			v.forget1(dc)
		}
	}
}

// forget1 takes one cell's meshes off the card and drops what is on its
// way.
func (v *detailView) forget1(dc *detailCell) {
	v.freeParts(dc, detail.PartsAll)
	v.setLevel(dc, detail.Plain)
	dc.sig, dc.barren = 0, false
	v.stir()
	dc.built = dc.version
	dc.gen++
	if a := v.arrivalOf(dc); a != nil {
		v.dropArrival(a)
	}
}

// refresh marks the cells of chunks whose light went old: a glowing block
// came or went, or a block near one. Each is made again, and keeps its
// meshes drawn until the new ones are on the card.
func (v *detailView) refresh(chunks [][3]int) {
	if v == nil {
		return
	}
	for _, ch := range chunks {
		for _, c := range detail.CellsOf(ch) {
			dc := v.cells[c]
			if dc != nil && v.made(dc) {
				dc.version++
				dc.barren = false
				v.stir()
			}
			if dc != nil && dc.fits != nil {
				dc.fits.version++
				v.stir()
			}
		}
	}
}

// freeParts takes parts of a cell off the card.
func (v *detailView) freeParts(dc *detailCell, parts detail.Parts) {
	if parts&detail.PartShell != 0 {
		v.letGo(dc.shell)
		v.quads -= dc.shellQuads
		dc.shell, dc.shellQuads = nil, 0
		for s := range dc.sheets {
			v.letGo(dc.sheets[s])
			v.quads -= dc.sheetQuads[s]
			dc.sheets[s], dc.sheetQuads[s] = nil, 0
		}
	}
	if parts&detail.PartPlaced != 0 {
		v.letGo(dc.pieces)
		v.quads -= dc.pieceQuads
		dc.pieces, dc.pieceQuads = nil, 0
	}
}

// reset calls every job off and takes every cell's detail off the card.
// The cells stay known: their chunks' meshes still name them.
func (v *detailView) reset() {
	if v == nil {
		return
	}
	v.callOff()
	for _, dc := range v.cells {
		v.forget1(dc)
		dc.off = 0
		if dc.fits != nil {
			v.freeFits(dc)
			dc.fits.off = 0
		}
	}
	v.send() // everything on its way was dropped: this only lets go of it
	v.arriving = nil
	v.frontier, v.farthest, v.busy = math.Inf(1), 0, true // until the next frame has looked
}

// unload is reset for a world the scene forgets: no cell is kept.
func (v *detailView) unload() {
	if v == nil {
		return
	}
	v.reset()
	v.cells, v.heldBack = map[detail.Cell]*detailCell{}, map[[3]int]bool{}
	v.columns, v.holds, v.fitted = nil, nil, nil
	v.noted()
}

// detailWant is one cell to make: the level, the parts of it, and how far
// it is. Its fittings are a want of their own (PartFittings alone).
type detailWant struct {
	cell   *detailCell
	level  detail.Level
	parts  detail.Parts
	dist   float64
	inView bool
}

// want lists the cells to make and the parts of each, those in view
// before those behind, nearest first. Only a cell whose part of Dressed
// has faces is ever in it (source), and none that is being made, whose
// chunk is blocked (held by a pop, or the workshop's while a slice is
// shown), that is past the reach of detail, or that the budget keeps out
// (detail.Policy.Fits).
func (v *detailView) want(eye [3]float64, seen func(detail.Cell) bool, blocked func(chunk [3]int) bool) []detailWant {
	if v == nil {
		return nil
	}
	var out []detailWant
	limits := v.limits()
	v.inReach(eye, func(dc *detailCell) {
		dist := dc.cell.Distance(eye)
		if level := v.wantFits(dc, dist); level != detail.Plain && v.room(&dc.fits.detailAsking, dc.fits.level == detail.Plain, dist, limits) {
			out = append(out, detailWant{cell: dc, level: level, parts: detail.PartFittings, dist: dist, inView: seen == nil || seen(dc.cell)})
		}
		if dc.asked || dc.barren && !dc.stale() {
			return
		}
		level := v.levelOf(dc, dist)
		if level == detail.Plain {
			return
		}
		parts := detail.Remake(dc.level, level)
		if dc.stale() {
			parts = detail.Remake(detail.Plain, level)
		}
		parts &^= detail.PartFittings
		if parts == 0 || v.heldBack[dc.chunk] || blocked != nil && blocked(dc.chunk) {
			return
		}
		if !v.room(&dc.detailAsking, dc.level == detail.Plain, dist, limits) {
			return
		}
		out = append(out, detailWant{cell: dc, level: level, parts: parts, dist: dist, inView: seen == nil || seen(dc.cell)})
	})
	sort.Slice(out, func(i, j int) bool {
		a, b := &out[i], &out[j]
		if a.inView != b.inView {
			return a.inView
		}
		if a.dist != b.dist {
			return a.dist < b.dist
		}
		if a.cell != b.cell {
			return cellBefore(a.cell.cell, b.cell.cell)
		}
		return a.parts > b.parts // the fittings first: they are quick
	})
	return out
}

// room reports whether the budget lets something dist blocks away be made.
// none says it holds nothing now.
func (v *detailView) room(a *detailAsking, none bool, dist float64, limits detail.Policy) bool {
	if !limits.Fits(dist, v.frontier) {
		return false
	}
	if none && dist >= v.farthest && v.quads+max(a.cost, 1) > limits.MaxQuads {
		// It is farther than every cell held, and would not fit:
		// making it would only free it again. It is not made, for
		// the budget. (The refill mark alone does not stop that
		// when one cell is more than a tenth of the budget.)
		v.frontier = math.Min(v.frontier, dist)
		return false
	}
	return true
}

// limits is the policy whose budgets hold: the quality's, or with detail off
// that of the fittings, which are drawn all the same.
func (v *detailView) limits() detail.Policy {
	if v.quality == detail.Off {
		return detail.BarePolicy()
	}
	return v.policy
}

// cellBefore orders two cells, so equal distances come the same every
// time.
func cellBefore(a, b detail.Cell) bool {
	for i := range a {
		if a[i] != b[i] {
			return a[i] < b[i]
		}
	}
	return false
}

// trim frees what is far and what is over the budget: a cell that left
// the reach of detail by the margin at once, and, over Policy.MaxQuads,
// the cells farthest from the eye first. A freed cell draws its part of
// Dressed. The frontier remembers the nearest cell the budget freed, so
// that it is not made and freed again and again (detail.Policy.Fits),
// until the quads held are under the refill mark.
func (v *detailView) trim(eye [3]float64) {
	if v == nil {
		return
	}
	type heldCell struct {
		dc   *detailCell
		dist float64
	}
	var held []heldCell
	v.farthest = 0
	limits := v.limits()
	for dc := range v.holds {
		fits := dc.fits != nil && dc.fits.level != detail.Plain
		dist := dc.cell.Distance(eye)
		if fits && v.fitLevel(dc, dist) == detail.Plain {
			v.freeFits(dc)
			fits = false
		}
		if dc.level != detail.Plain && v.levelOf(dc, dist) == detail.Plain {
			v.forget1(dc)
		}
		if dc.level == detail.Plain && !fits {
			continue
		}
		held = append(held, heldCell{dc, dist})
		v.farthest = math.Max(v.farthest, dist)
	}
	v.stats.held = len(held)
	if v.quads > limits.MaxQuads {
		sort.Slice(held, func(i, j int) bool {
			if held[i].dist != held[j].dist {
				return held[i].dist > held[j].dist
			}
			return cellBefore(held[i].dc.cell, held[j].dc.cell)
		})
		n := 0
		for ; n < len(held) && v.quads > limits.MaxQuads; n++ {
			dc := held[n].dc
			if dc.level != detail.Plain {
				dc.cost = dc.quads()
				v.forget1(dc)
			}
			if dc.fits != nil && dc.fits.level != detail.Plain {
				dc.fits.cost = dc.fits.quads()
				v.freeFits(dc)
			}
			v.frontier = math.Min(v.frontier, held[n].dist)
		}
		v.stats.held = len(held) - n
		v.farthest = 0
		if n < len(held) {
			v.farthest = held[n].dist
		}
	}
	if limits.Refilled(v.quads) && !math.IsInf(v.frontier, 1) {
		v.frontier = math.Inf(1)
		v.stir()
	}
}

// tend is one frame of detail on the frame thread: it takes what the jobs
// finished and sends it to the card within the frame's budget, frees
// what is far or over the budget, and starts the next jobs. chunks says
// a chunk waits to be meshed or is being meshed, or the land is still
// loading: chunks go first, and no detail job starts.
func (v *detailView) tend(eye [3]float64, seen func(detail.Cell) bool, blocked func(chunk [3]int) bool, chunks bool) {
	if v == nil {
		return
	}
	began := time.Now()
	v.eye = eye
	v.collect()
	v.trim(eye)
	if chunks {
		v.busy = true
	} else if v.calm(eye) {
		v.busy = false
	} else if len(v.running) < v.limits().Jobs {
		// With every worker busy no job could start: the list would
		// only be made to be thrown away. With detail off there are the
		// players' small things to look for.
		wants := v.want(eye, seen, blocked)
		v.busy = len(wants) > 0
		v.quiet, v.lookedAt = !v.busy, eye
		v.start(wants)
	}
	v.noteSettled(chunks)
	v.stats.frame(time.Since(began))
}

// settled reports whether detail is all there for where the eye is:
// nothing to make, nothing being made and nothing on its way to the card.
// A picture waits for it.
func (v *detailView) settled() bool {
	return v == nil || !v.busy && len(v.running) == 0 && len(v.arriving) == 0
}

// holding reports whether a held job runs: one of a cell that was called
// off again and again. It counts as meshing, so server changes wait for
// it (scene.meshing).
func (v *detailView) holding() bool {
	if v == nil {
		return false
	}
	for _, j := range v.running {
		if j.held {
			return true
		}
	}
	return false
}
