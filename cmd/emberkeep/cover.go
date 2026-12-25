package main

import (
	"math"
	"time"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/gpumesh"
	"github.com/TysonLabs/emberkeep/internal/detail"
	"github.com/TysonLabs/emberkeep/internal/mesh"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// The fine ground cover of #459 (docs/ground-water.md): the meadow
// (cover_meadow.go) and the ponds' shores (cover_shore.go). It stands
// beside the props of props.go, which stay as they are, and is drawn only
// with Detail on and in the lit look. It reads the blocks and nothing
// else, so it is the same on every machine, and it is only drawn: nothing
// collides with it.
//
// It is sculpted in the props' patches, a little each frame on the frame
// thread: a patch in the making is worked on for coverFrame at most, row
// by row, so walking over a meadow never holds a frame back. A patch
// that an edit touched is drawn as it was until its new mesh is ready, a
// few frames later.

// coverFrame is the most time one frame spends sculpting cover, but for
// the row it is in.
const coverFrame = 1500 * time.Microsecond

// coverPolicy is how far cover is drawn, in blocks across the level from
// the eye to the nearest point of a patch: near within fine, and thinner,
// with wider blades and pieces at half fineness, within far.
type coverPolicy struct {
	fine, far float64
	// most is the most quads of cover, near and thin together, that the
	// tests let any view hold.
	most int
}

func coverPolicyFor(q detail.Quality) coverPolicy {
	switch q {
	case detail.Ultra:
		return coverPolicy{fine: 48, far: 128, most: 340_000}
	case detail.High:
		return coverPolicy{fine: 34, far: 96, most: 225_000}
	case detail.Medium:
		return coverPolicy{fine: 2, far: 56, most: 85_000}
	case detail.Low:
		return coverPolicy{fine: -1, far: 32, most: 20_000}
	}
	return coverPolicy{}
}

// coverMargin is how far past fine a patch keeps its near mesh.
const coverMargin = 6

// coverKinds are what grows, each asked about every column of a patch.
// A builder with ground cover of their own adds a function here.
var coverKinds = []func(s *coverSculpt, x, z int){coverMeadow, coverShore}

// cover holds the patches of fine ground cover near the camera.
type cover struct {
	w       *world.World
	lib     *detail.Library
	quality func() detail.Quality
	grows   func(x, z int) bool
	tended  func(x, z int) bool // the mown grass round a hearth (tended.go); nil for nowhere
	patches map[[2]int]*coverPatch
	making  *coverSculpt
	drawnAt detail.Quality
	faces   int // held, near and thin
	waiting bool
	work    *frameWork // the frame's shared budget
}

type coverPatch struct {
	propPatch
	fine, stale bool
}

func newCover(w *world.World, lib *detail.Library, quality func() detail.Quality, grows func(x, z int) bool) *cover {
	return &cover{w: w, lib: lib, quality: quality, grows: grows, patches: map[[2]int]*coverPatch{}, waiting: true}
}

// coverDistance is how far a patch's nearest point is from a point.
func coverDistance(k [2]int, x, z float32) float64 {
	gap := func(p int, v float32) float64 {
		lo := float64(p * propSpan)
		return max(lo-float64(v), float64(v)-lo-propSpan, 0)
	}
	return math.Hypot(gap(k[0], x), gap(k[1], z))
}

// want gives the nearest patch that is to be sculpted, and whether near.
func (c *cover) want(x, z float32, p coverPolicy) (k [2]int, fine, ok bool) {
	best := math.Inf(1)
	n := int(p.far)/propSpan + 1
	mx, mz := int(x)/propSpan, int(z)/propSpan
	for pz := mz - n; pz <= mz+n; pz++ {
		for px := mx - n; px <= mx+n; px++ {
			if px < 0 || pz < 0 || px >= world.WorldSizeX/propSpan || pz >= world.WorldSizeZ/propSpan {
				continue
			}
			at := [2]int{px, pz}
			d := coverDistance(at, x, z)
			if d > p.far || d >= best {
				continue
			}
			near := d <= p.fine
			if m := c.patches[at]; m != nil && !m.stale && (m.fine == near || m.fine && d <= p.fine+coverMargin) {
				continue
			}
			best, k, fine, ok = d, at, near, true
		}
	}
	return k, fine, ok
}

// trim frees what is far from a point, and all of it when the quality
// changed. It runs in every look.
func (c *cover) trim(x, z float32) {
	if c == nil {
		return
	}
	q := c.quality()
	if q != c.drawnAt {
		c.unload()
		c.drawnAt = q
	}
	p := coverPolicyFor(q)
	for k, m := range c.patches {
		if coverDistance(k, x, z) > p.far+coverMargin || p.far == 0 {
			c.free(k, m)
		}
	}
}

// tend sculpts for a moment.
func (c *cover) tend(x, z float32) {
	if c == nil {
		return
	}
	p := coverPolicyFor(c.drawnAt)
	c.waiting = false
	if p.far == 0 {
		return
	}
	began := time.Now()
	for time.Since(began) < coverFrame {
		if !c.work.may(workCover) {
			c.waiting = c.waiting || c.making != nil || c.wants(x, z, p)
			return
		}
		row := time.Now()
		if c.making == nil {
			k, fine, ok := c.want(x, z, p)
			if !ok {
				return
			}
			c.making = sculptCover(c.w, c.lib, c.grows, c.drawnAt, k, fine)
			c.making.tended = c.tended
		}
		c.waiting = true
		if !c.making.row() {
			c.work.did1(workCover, row)
			continue
		}
		s := c.making
		c.making = nil
		if old := c.patches[s.at]; old != nil {
			c.free(s.at, old)
		}
		c.patches[s.at] = &coverPatch{propPatch: s.patch(), fine: s.fine}
		c.faces += s.quads()
		c.work.did1(workCover, row)
		return // one upload a frame
	}
}

// wants reports whether a patch is to be sculpted.
func (c *cover) wants(x, z float32, p coverPolicy) bool {
	_, _, ok := c.want(x, z, p)
	return ok
}

// settled reports whether all cover near is there: a picture waits for it.
func (c *cover) settled() bool { return c == nil || !c.waiting }

func (c *cover) draw(seen func(middle [3]float64, radius float64) bool) (faces int) {
	if c == nil {
		return 0
	}
	for k, m := range c.patches {
		if m.VertexCount == 0 || !seen(m.sphere(k[0], k[1])) {
			continue
		}
		rl.DrawMesh(m.Mesh, propMaterial, identity)
		faces += int(m.TriangleCount) / 2
	}
	return faces
}

// forget has the patches over the given chunks sculpted again. A column's
// cover reads up to coverLooks blocks round it, so the patches beside an
// edit at a patch's border may have to change too: all that touch it do.
func (c *cover) forget(chunks [][3]int) {
	if c == nil {
		return
	}
	for _, ch := range chunks {
		for dz := -1; dz <= 1; dz++ {
			for dx := -1; dx <= 1; dx++ {
				k := [2]int{ch[0] + dx, ch[2] + dz}
				if m := c.patches[k]; m != nil {
					m.stale = true
				}
				if c.making != nil && c.making.at == k {
					c.making = nil
				}
			}
		}
	}
	c.waiting = true
}

func (c *cover) free(k [2]int, m *coverPatch) {
	c.faces -= int(m.TriangleCount) / 2
	gpumesh.Free(&m.Mesh)
	delete(c.patches, k)
}

func (c *cover) unload() {
	if c == nil {
		return
	}
	for k, m := range c.patches {
		c.free(k, m)
	}
	c.making, c.waiting = nil, true
}

// coverSculpt is one patch in the making. It touches no graphics card
// until patch, so tests sculpt with it.
type coverSculpt struct {
	w       *world.World
	lib     *detail.Library
	grows   func(x, z int) bool
	tended  func(x, z int) bool
	quality detail.Quality
	at      [2]int
	fine    bool

	next   int // the next row of columns
	pos    []float32
	col    []uint8
	lamps  map[[3]int]mesh.Lamps
	light  [3]uint8
	lamp   uint8
	set    *shoreSet
	setSet bool
}

func sculptCover(w *world.World, lib *detail.Library, grows func(x, z int) bool, q detail.Quality, at [2]int, fine bool) *coverSculpt {
	return &coverSculpt{w: w, lib: lib, grows: grows, quality: q, at: at, fine: fine, lamps: map[[3]int]mesh.Lamps{}}
}

// row sculpts the next row of the patch's columns, and reports whether
// that was the last.
func (s *coverSculpt) row() (done bool) {
	z := s.at[1]*propSpan + s.next
	for x := s.at[0] * propSpan; x < (s.at[0]+1)*propSpan; x++ {
		if s.grows != nil && !s.grows(x, z) {
			continue
		}
		for _, kind := range coverKinds {
			kind(s, x, z)
		}
	}
	s.next++
	return s.next >= propSpan
}

func (s *coverSculpt) quads() int { return len(s.pos) / 18 }

func (s *coverSculpt) patch() propPatch {
	if len(s.pos) == 0 {
		return propPatch{}
	}
	out := propPatch{lo: s.pos[1], hi: s.pos[1]}
	for i := 1; i < len(s.pos); i += 3 {
		out.lo, out.hi = min(out.lo, s.pos[i]), max(out.hi, s.pos[i])
	}
	out.Mesh = rl.Mesh{VertexCount: int32(len(s.pos) / 3), TriangleCount: int32(len(s.pos) / 9), Vertices: &s.pos[0], Colors: &s.col[0]}
	gpumesh.Upload(&out.Mesh)
	return out
}

// lit takes the light that falls on the top of the block at (x, y, z) for
// what is sculpted next.
func (s *coverSculpt) lit(x, y, z int) {
	s.light = topLight(s.w, x, y, z)
	c := [3]int{x / world.ChunkSize, (y + 1) / world.ChunkSize, z / world.ChunkSize}
	l, ok := s.lamps[c]
	if !ok {
		l = mesh.LampsNear(s.w, c[0], c[1], c[2])
		s.lamps[c] = l
	}
	s.lamp = propAlpha(l.At(x, y+1, z))
}

// coverShade is how bright each side of cover is, in the order of
// detail.Sides: the props' own shades.
var coverShade = [6]float32{0.84, 0.70, 1, 0.55, 0.78, 0.90}

// face adds one rectangle: its lowest corner in the world's voxels, the
// side it looks to and its size along that side's right and up axes.
func (s *coverSculpt) face(at [3]int, side, w, h int, c rl.Color, tone float32, glow bool) {
	q := detail.Quad{Side: uint8(side), W: uint16(w), H: uint16(h)}
	k := coverShade[side] * tone
	shade := func(v, l uint8) uint8 {
		if glow {
			return v
		}
		return shadeByte(v, k*float32(l)/255)
	}
	rgba := [4]uint8{shade(c.R, s.light[0]), shade(c.G, s.light[1]), shade(c.B, s.light[2]), s.lamp}
	if glow {
		rgba[3] = propAlpha(1)
	}
	corners := q.Corners()
	for _, i := range [6]int{0, 1, 2, 0, 2, 3} {
		p := corners[i]
		s.pos = append(s.pos, float32(at[0])*propVoxel+p[0], float32(at[1])*propVoxel+p[1], float32(at[2])*propVoxel+p[2])
		s.col = append(s.col, rgba[:]...)
	}
}

// box adds a box of one colour with no bottom, from lo up to hi (not
// included) in voxels from the lowest corner of the block (x, y, z).
func (s *coverSculpt) box(x, y, z int, lo, hi [3]int, c rl.Color, tone float32) {
	o := [3]int{x * detail.Voxels, y * detail.Voxels, z * detail.Voxels}
	for side := range detail.Sides {
		if side == 3 {
			continue // nobody sees under it
		}
		d := &detail.Sides[side]
		at := [3]int{o[0] + lo[0], o[1] + lo[1], o[2] + lo[2]}
		if d.Normal[d.Axis] > 0 {
			at[d.Axis] = o[d.Axis] + hi[d.Axis]
		}
		s.face(at, side, hi[d.RightAxis]-lo[d.RightAxis], hi[d.UpAxis]-lo[d.UpAxis], c, tone, false)
	}
}

// coverPiece is a piece of data/pieces that stands in the ground cover:
// its anchor voxel goes to At, in the world's voxels.
type coverPiece struct {
	name string
	at   [3]int
	turn int
}

// piece adds a piece: at full fineness near, and at half when thin.
func (s *coverSculpt) piece(p coverPiece) {
	m := s.lib.Piece(p.name)
	if m == nil {
		return // TestCoverNamesOnlyPiecesThatAreThere
	}
	pl := detail.Placement{Turn: uint8(p.turn & 3)}
	for a := range pl.At {
		pl.At[a] = int32(p.at[a])
	}
	for _, q := range m.Quads(!s.fine) {
		d := pl.Quad(m.Anchor, q)
		def := d.Mat.Def()
		s.face(d.At, d.Side, d.W, d.H, rgb(def.RGB[0], def.RGB[1], def.RGB[2]), 1, def.Glow)
	}
}

// coverNoise is a smooth field over the land, 0 up to 1, with a value at
// each point of a grid span blocks apart.
func coverNoise(x, z, span int, salt uint32) float32 {
	x, z = x-world.LandShift, z-world.LandShift
	ix, iz := floorDiv(x, span), floorDiv(z, span)
	fx, fz := float32(x-ix*span)/float32(span), float32(z-iz*span)/float32(span)
	fx, fz = fx*fx*(3-2*fx), fz*fz*(3-2*fz)
	a, b := landChance(ix, iz, salt), landChance(ix+1, iz, salt)
	c, d := landChance(ix, iz+1, salt), landChance(ix+1, iz+1, salt)
	return (a*(1-fx)+b*fx)*(1-fz) + (c*(1-fx)+d*fx)*fz
}

// coverTread is how far, in blocks, a column of grass is from a place
// people walk: a doorway, or a path they laid. 0 is right before one, 1 a
// block from it, 2 further.
//
// A doorway is found from the blocks alone: a place beside the column
// that a keeper can step into, with something built over it.
func coverTread(w *world.World, x, y, z int) int {
	for reach := 1; reach <= 2; reach++ {
		for _, d := range [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			nx, nz := x+d[0]*reach, z+d[1]*reach
			if !world.InWorld(nx, y, nz) {
				continue
			}
			under, in, over := w.At(nx, y, nz), w.At(nx, y+1, nz), w.At(nx, y+2, nz)
			if in == world.Air && over == world.Air && (coverLaid(under) || coverRoofed(w, nx, y+3, nz)) {
				return reach - 1
			}
		}
	}
	return 2
}

// coverLaid reports whether a block is one that people laid to walk on.
func coverLaid(b world.BlockID) bool {
	switch b {
	case world.Grass, world.Dirt, world.Sand, world.Stone, world.CragRock, world.Log, world.Leaves:
		return false
	}
	return b.Opaque()
}

// coverRoofed reports whether something that did not grow is over a
// place, near enough to be a door's lintel or a porch.
func coverRoofed(w *world.World, x, y, z int) bool {
	for up := y; up < y+5; up++ {
		if b := w.At(x, up, z); b != world.Air {
			return b != world.Leaves && b != world.Log && b != world.Grass && b != world.Dirt
		}
	}
	return false
}

func floorDiv(a, b int) int {
	q := a / b
	if a%b != 0 && (a < 0) != (b < 0) {
		q--
	}
	return q
}
