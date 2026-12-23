package main

import (
	"errors"
	"fmt"
	"image"
	"math"
	"time"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/gpumesh"
	"github.com/TysonLabs/emberkeep/internal/detail"
	"github.com/TysonLabs/emberkeep/internal/fitting"
	"github.com/TysonLabs/emberkeep/internal/flycam"
	"github.com/TysonLabs/emberkeep/internal/view"
	"github.com/TysonLabs/emberkeep/internal/workshop"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// Detail on the graphics card. It is drawn with the block shader, the
// palette picture bound in place of the atlas (docs/detail.md, "Light,
// shadow, fog and the time of day"): a quad's vertex colour is the same
// light code a block's face has, so the hour, the lamps, the fog, the
// mists, the character's shadow and a hit's flash reach detail with no
// code of their own, and no detail is made again as the day passes.

// attach gives the view the graphics card: the palette as a texture, and
// a material that draws with the scene's block shader. The window must be
// open.
func (v *detailView) attach(shader rl.Shader) error {
	if v == nil {
		return nil
	}
	tex := paletteTexture(v.palette)
	if tex.ID == 0 {
		return errors.New("could not load the palette of fine detail")
	}
	// The material is finished before it goes into the view, as the
	// scene's is (newScene).
	m := rl.LoadMaterialDefault()
	v.plain = m.Shader
	m.Shader = shader
	rl.SetMaterialTexture(&m, rl.MapDiffuse, tex)
	v.material, v.loaded = m, true
	v.card = detailCard{send: sendArrays, free: gpumesh.Free, blank: blankQuads}
	return nil
}

// paletteTexture puts a palette picture (detail.Palette) on the card.
func paletteTexture(pix []uint8) rl.Texture2D {
	high := len(pix) / 4 / detail.PaletteWide
	pic := &image.RGBA{Pix: pix, Stride: detail.PaletteWide * 4, Rect: image.Rect(0, 0, detail.PaletteWide, high)}
	img := rl.NewImageFromImage(pic)
	tex := rl.LoadTextureFromImage(img)
	rl.UnloadImage(img)
	if tex.ID == 0 {
		return tex
	}
	// One texel is one material: never blended with the next.
	rl.SetTextureFilter(tex, rl.FilterPoint)
	rl.SetTextureWrap(tex, rl.WrapClamp)
	return tex
}

// solidPalette is the palette as a texture for a shader that knows nothing
// of grain, which is the palette's alpha: a ghost's and a thumbnail's.
func (v *detailView) solidPalette() rl.Texture2D {
	if v == nil || len(v.palette) == 0 {
		return rl.Texture2D{}
	}
	pix := append([]uint8(nil), v.palette...)
	for i := 3; i < len(pix); i += 4 {
		pix[i] = 255
	}
	return paletteTexture(pix)
}

// sendArrays puts one vertex array of detail on the graphics card, as it
// is: no index array (gpumesh.Upload takes none).
func sendArrays(a *detail.Arrays) rl.Mesh {
	n := len(a.Positions) / 3
	if n == 0 {
		return rl.Mesh{}
	}
	gpu := rl.Mesh{
		VertexCount:   int32(n),
		TriangleCount: int32(n / 3),
		Vertices:      &a.Positions[0],
		Texcoords:     &a.UVs[0],
		Colors:        &a.Colours[0],
	}
	cardUpload(&gpu) // the graphics card has the only copy now
	return gpu
}

// blankQuads makes quads of a mesh sent by sendArrays draw nothing: all their
// corners go to one point. The rest of the mesh stays as it is, so what a
// player takes down is gone in the same frame with no mesh made again.
func blankQuads(m *rl.Mesh, from, n int) {
	const quad = 6 * 3 * 4 // bytes of position
	if m.VboID == nil || n <= 0 {
		return
	}
	rl.UpdateMeshBuffer(*m, 0, make([]byte, n*quad), from*quad)
}

// close takes everything of detail off the graphics card. The shader is
// the scene's, and is not unloaded here.
func (v *detailView) close() {
	if v == nil {
		return
	}
	v.unload()
	if !v.loaded {
		return
	}
	// The shadow's picture and the block shader are not this material's.
	v.material.GetMap(rl.MapEmission).Texture = rl.Texture2D{}
	v.material.Shader = v.plain
	rl.UnloadMaterial(v.material) // also unloads the palette texture
	v.material, v.loaded = rl.Material{}, false
}

// show notes a cell to draw in detail this frame, in place of its part of
// Dressed (scene.draw).
func (v *detailView) show(dc *detailCell) { v.now = append(v.now, dc) }

// draw draws the cells noted this frame, after the chunks' own faces.
// flowTime is the block shader's flowTime: it is 0 while detail is drawn,
// so that a palette texel which lies where a tile of flowing water is in
// the atlas is not moved (flowShader), and flow again after.
func (v *detailView) draw(s *scene, flow float32) {
	if v == nil {
		return
	}
	st := &v.stats
	st.cells, st.quads, st.calls = 0, 0, 0
	fits := v.fitsInView()
	if len(v.now) == 0 && len(fits) == 0 || !v.loaded {
		v.now = v.now[:0]
		return
	}
	if !v.shadowed && s.shadowed {
		// The character's shadow rides in the material's emission map
		// (figure.UseShadow): the same picture as the scene's.
		v.material.GetMap(rl.MapEmission).Texture = s.material.GetMap(rl.MapEmission).Texture
		v.shadowed = true
	}
	shader := s.material.Shader
	rl.SetShaderValue(shader, s.flowTime, []float32{0}, rl.ShaderUniformFloat)
	// The palette's alpha is each material's grain (detail.Grain).
	rl.SetShaderValue(shader, s.grain, []float32{1}, rl.ShaderUniformFloat)
	pass := startSolid(&v.material)
	for _, dc := range v.now {
		for i := range dc.shell {
			pass.whole(&dc.shell[i], dc.at)
		}
		for i := range dc.pieces {
			pass.whole(&dc.pieces[i], dc.at)
		}
		st.cells++
		st.quads += dc.shellQuads + dc.pieceQuads
		st.calls += len(dc.shell) + len(dc.pieces)
		for side := range dc.sheets {
			if len(dc.sheets[side]) == 0 || v.joins(dc, side) {
				continue
			}
			for i := range dc.sheets[side] {
				pass.whole(&dc.sheets[side][i], dc.at)
			}
			st.quads += dc.sheetQuads[side]
			st.calls += len(dc.sheets[side])
		}
	}
	// Their light is packed as a lit block's is, in the plain look too.
	s.setCoded(true)
	for _, dc := range fits {
		for _, b := range dc.fits.batches {
			for i := range b.meshes {
				pass.whole(&b.meshes[i], dc.at)
			}
			st.quads += b.quads
			st.calls += len(b.meshes)
		}
	}
	s.setCoded(s.look == lit)
	pass.end()
	rl.SetShaderValue(shader, s.grain, []float32{0}, rl.ShaderUniformFloat)
	rl.SetShaderValue(shader, s.flowTime, []float32{flow}, rl.ShaderUniformFloat)
	v.now = v.now[:0]
}

// joins reports whether the cell next to dc on a side is drawn in detail
// with the same shell: a recess then runs on from one into the other, and
// the sheets that close dc on that side are not drawn (detail.CellMesh's
// Sheets). Any other neighbour, plain, coarser, finer or not there, has
// them drawn: every cell is closed by itself.
func (v *detailView) joins(dc *detailCell, side int) bool {
	n := &detail.Sides[side].Normal
	next := v.cells[detail.Cell{dc.cell[0] + n[0], dc.cell[1] + n[1], dc.cell[2] + n[2]}]
	return next.shown() && detail.SameShell(next.level, dc.level)
}

// detailStats is what detail cost, for F3's line and -bench.
type detailStats struct {
	// Jobs: how many ran and the cells they made, how long the last
	// took, the longest and all of them, and how many were called off.
	jobs, made        int
	lastJob, mostJob  time.Duration
	jobTime           time.Duration
	calledOff         int
	wait              time.Duration // the longest a write to the world waited for jobs to stop
	last, most, spent time.Duration // the frame thread's time on detail: the last frame, the most in one, in all
	frames            int
	bytes, mostBytes  int // vertex data sent in the last frame, and the most in one
	missing           int // placements that named a piece the game does not have
	// Drawn in the last frame: cells in detail, their quads, their
	// meshes, and the calls that the parts of Dressed drawn plain
	// between them cost: those over one a chunk (scene.draw).
	cells, quads, calls, parts int
	// held is the cells that hold detail, as of the last frame.
	held int
	// click is the time of the last edit of the player's own, and mostClick
	// the longest: the wait for the workers and the chunks made and sent
	// again in its frame (docs/fine-building.md, "One click").
	click, mostClick time.Duration
	// since is when detail could first be made, and settledIn how long
	// after that it was all there for the first time.
	since     time.Time
	settledIn time.Duration
}

func (s *detailStats) job(took time.Duration, cells int) {
	s.jobs++
	s.made += cells
	s.lastJob, s.jobTime = took, s.jobTime+took
	s.mostJob = max(s.mostJob, took)
}

func (s *detailStats) waited(d time.Duration) { s.wait = max(s.wait, d) }

func (s *detailStats) frame(d time.Duration) {
	s.last, s.spent = d, s.spent+d
	s.most = max(s.most, d)
	s.frames++
}

func (s *detailStats) sent(bytes int) {
	s.bytes = bytes
	s.mostBytes = max(s.mostBytes, bytes)
}

// noteSettled keeps how long detail took to be all there, the first time
// it is.
func (v *detailView) noteSettled(chunks bool) {
	st := &v.stats
	if chunks || v.quality == detail.Off {
		return
	}
	if st.since.IsZero() {
		st.since = time.Now()
	}
	if st.settledIn == 0 && v.settled() {
		st.settledIn = max(time.Since(st.since), 1)
	}
}

// line is F3's line of detail: the quality, the cells that hold detail
// and those drawn, the quads held and drawn, the draw calls (detail's
// meshes and what plain parts between them cost), the last job's time and
// the longest, the jobs called off, and the frame thread's time.
func (v *detailView) line() string {
	if v == nil {
		return "detail: off (its data could not be read)"
	}
	st := &v.stats
	return fmt.Sprintf("detail %s: %d cells, %d drawn   quads %d held, %d drawn   calls %d + %d plain   job %.1f ms (most %.1f), %d called off   frame %.2f ms (most %.2f)   click %.1f ms (most %.1f)",
		v.quality, st.held, st.cells, v.quads, st.quads, st.calls, st.parts, ms(st.lastJob), ms(st.mostJob), st.calledOff, ms(st.last), ms(st.most), ms(st.click), ms(st.mostClick))
}

// detailBench sums what detail drew over the measured frames of -bench.
type detailBench struct {
	frames              int
	cells, quads, calls int
	parts               int
	mostQuads           int
}

// add counts one measured frame.
func (b *detailBench) add(v *detailView) {
	if v == nil {
		return
	}
	st := &v.stats
	b.frames++
	b.cells += st.cells
	b.quads += st.quads
	b.calls += st.calls
	b.parts += st.parts
	b.mostQuads = max(b.mostQuads, v.quads)
}

// report is detail's part of what -bench prints: the numbers part 1 of
// #459 sets the budgets from (docs/detail.md, "Budgets").
func (b *detailBench) report(v *detailView) string {
	if v == nil {
		return "detail off: its data could not be read\n"
	}
	if v.quality == detail.Off {
		return fmt.Sprintf("detail off; %d quads of players' small things held\n", v.quads)
	}
	st := &v.stats
	n := float64(max(b.frames, 1))
	meanJob, perCell := 0.0, 0.0
	if st.jobs > 0 {
		meanJob = ms(st.jobTime) / float64(st.jobs)
	}
	if st.made > 0 {
		perCell = ms(st.jobTime) / float64(st.made)
	}
	settled := "not in this flight"
	if st.settledIn > 0 {
		settled = fmt.Sprintf("%.2f s after the land", st.settledIn.Seconds())
	}
	p := v.policy
	return fmt.Sprintf(`detail %s: full to %d blocks, fine to %d, coarse to %d; at most %d quads, %d jobs, %d KB sent a frame
  cells in detail a frame %.0f, %d hold detail at the end
  quads drawn a frame %.0f; held %d at the end, %d at most (%.1f MB on the card)
  draw calls a frame %.0f of detail, %.0f of plain parts
  jobs %d made %d cells: mean %.2f ms a job, %.2f ms a cell, longest %.2f ms; %d called off
  frame thread %.3f ms a frame on detail, %.2f ms at most; %d KB sent in a frame at most
  a write to the world waited %.2f ms at most; all there %s
  placements of a piece the game does not have %d
`, v.quality, p.Reach[detail.Full], p.Reach[detail.Fine], p.Reach[detail.Coarse], p.MaxQuads, p.Jobs, p.UploadBytes>>10,
		float64(b.cells)/n, st.held,
		float64(b.quads)/n, v.quads, b.mostQuads, float64(b.mostQuads)*detail.QuadBytes/(1<<20),
		float64(b.calls)/n, float64(b.parts)/n,
		st.jobs, st.made, meanJob, perCell, ms(st.mostJob), st.calledOff,
		ms(st.spent)/float64(max(st.frames, 1)), ms(st.most), st.mostBytes>>10,
		ms(st.wait), settled, st.missing)
}

// drew notes how many calls the parts of Dressed drawn plain cost, and gives
// the quads of detail it drew, for the scene's count of faces drawn.
func (v *detailView) drew(plainCalls int) int {
	if v == nil {
		return 0
	}
	v.stats.parts = plainCalls
	return v.stats.quads
}

// tendDetail is the scene's frame of detail (detailView.tend): cells are
// wanted by their distance from the camera, those in view first. A cell
// is not made while its chunk is held by a placed block's pop, nor in
// the workshop's chunk while a slice of the room is shown; and none
// while any chunk waits to be meshed or is being meshed.
func (s *scene) tendDetail(cam *flycam.Camera) {
	if s.detail == nil {
		return
	}
	s.detail.slice = s.slice
	eye := [3]float64{float64(cam.X), float64(cam.Y), float64(cam.Z)}
	fx, fy, fz := cam.Forward()
	ahead := [3]float64{float64(fx), float64(fy), float64(fz)}
	aspect := float64(rl.GetScreenWidth()) / float64(max(1, rl.GetScreenHeight()))
	inView := func(c detail.Cell, radius float64) bool {
		o := c.Origin()
		middle := [3]float64{float64(o[0]) + detail.CellSize/2, float64(o[1]) + detail.CellSize/2, float64(o[2]) + detail.CellSize/2}
		return view.InView(eye, ahead, fieldOfView*math.Pi/180, aspect, middle, radius)
	}
	seen := func(c detail.Cell) bool { return inView(c, cellRadius) }
	// A fitting may reach out of its cell by its own length.
	s.detail.sees = func(c detail.Cell) bool { return inView(c, cellRadius+fitting.MaxSide/world.Voxels) }
	s.detail.tend(eye, seen, s.detailBlocked, !s.loaded || s.waiting() > 0 || s.again.job != nil)
}

// cellRadius is the distance from a cell's middle to its corners, in
// blocks.
var cellRadius = detail.CellSize * math.Sqrt(3) / 2

// detailBlocked reports whether no cell of a chunk may be made or drawn
// in detail now: the workshop's chunk while a slice of the room is shown
// (#296), as its mesh is then of a copy of the world without the hidden
// layers.
func (s *scene) detailBlocked(chunk [3]int) bool {
	return s.slice != 0 && chunk == workshop.Chunk
}
