package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/buildfx"
	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// How a place and a break feel in Build Mode (#280, the feedback part): a
// short swing of the right arm; a small puff of bits of the broken block; and a quick pop of
// the placed blocks. The swing is a clip (data/animation/build-swing.json);
// the bits and the pop are cmd/internal/buildfx, which the playground
// shares. Other players' edits come as changed chunks with no editor
// named, so only the player's own body swings. See "Build Mode" in
// docs/ui.md.

// buildEdit is what a Build Mode edit did.
type buildEdit int

const (
	buildPlace buildEdit = iota // blocks placed
	buildBreak                  // blocks broken
)

// buildFeedback shows a place or a break of the player's own: the swing,
// and the break's bits or the place's pop. cells are the cells the edit
// changed, and block the block placed or the block broken. Call it once
// for each edit that changed something, after the game's copy of the
// world has the change, and before the edit's chunks are meshed again
// (scene.remesh): the pop holds them back.
func (g *game) buildFeedback(kind buildEdit, cells [][3]int, block world.BlockID) {
	if len(cells) == 0 {
		return
	}
	g.buildSwing()
	switch kind {
	case buildBreak:
		// A break in a chunk a pop holds shows at once: the pops end, and
		// the chunks they held are meshed in this frame (releasePops).
		g.pops.End()
		g.builds++
		// The bits are the player's own: seeded from the world, the player
		// and how many breaks, as a blow's are (#204).
		if h, ok := buildfx.BreakHit(cells, block, blowSeed(g.at.realm, me, buildSeed, g.builds)); ok {
			g.thrown.Emit(h)
		}
	case buildPlace:
		if !g.settings.ReducedMotion {
			g.pops.Add(g.valley, cells, g.now(), buildfx.Light(g.regrowLight(g.drawn)))
		}
	}
}

// buildSeed stands in for a skill in the seed of a break's bits: no
// skill has it.
const buildSeed = -2

// buildSwing starts the swing of a place or a break. A swing going starts again, crossfading. It
// never cuts a blow: in Build Mode none plays. Without the clip (a data
// folder that has no build-swing.json) nothing swings.
func (g *game) buildSwing() {
	swing := pose.Moves[pose.BuildSwing]
	if swing == nil {
		return
	}
	if act, _, _, _ := g.anim.Acting(); act != nil && act != swing {
		return
	}
	g.anim.Stop()
	g.anim.Start(swing)
}

// endBuildSwing stops a swing still going when the player goes into
// Fighting Mode, so the first blow is not refused.
func (g *game) endBuildSwing() {
	swing := pose.Moves[pose.BuildSwing]
	if act, _, _, _ := g.anim.Acting(); act != nil && act == swing {
		g.anim.Stop()
	}
}

// releasePops ends the pops that are over and meshes again, at once, the
// chunks they held back: in the frame the pop stops drawing the placed
// blocks, the chunks show them.
func (g *game) releasePops(sc *scene) {
	sc.remesh(g.valley, g.pops.Release(g.now()))
}

// drawPops draws the placed blocks popping in, after the world's opaque
// chunks.
func (s *scene) drawPops() {
	if s.pops == nil || s.pops.Len() == 0 {
		s.popOverlay.Unload()
		return
	}
	s.popOverlay.Show(s.pops.Geometry(s.popsNow))
	s.popOverlay.Draw(s.material, rl.MatrixIdentity())
}
