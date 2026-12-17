package impact

import (
	"math"
	"sort"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Cracks drawn on the top of the blocks a heavy hit lands on, for the eye
// only. Until blocks really chip (issue #87 step 4), a crack stands in for
// the chip the hit would make, at the stage that chip's depth would show,
// and goes when the chip would mend. See "Combat impact" in docs/ui.md.

// Set from the effect settings (settings.go).
var (
	crackBlocks int     // blocks a heavy hit cracks, the nearest the shape's middle first
	maxCracks   int     // cracked blocks at once; the oldest go first
	crackHold   float64 // seconds a crack stays: as long as a chip takes to mend
	crackFade   float64 // seconds it fades at the end: as long as the mend shimmer
)

// crackLift is how far above a block's top a crack lies, from
// vfx.json. The depths are read from it as they are used.
var crackLift float32

// block is a block, by its lowest corner.
type block struct{ x, y, z int }

// crack is a cracked block top.
type crack struct {
	at    block
	depth int // eighths of the block the chip would have taken
	age   float64
}

// crackStage gives the picture for a depth: 1 up to
// crack_depth.stage_1_most_parts (a quarter of the block), 2 up to
// stage_2_most_parts (a half), 3 past that.
func crackStage(depth int) int {
	switch c := tunedVFX.CrackDepth; {
	case depth <= c.Stage1MostParts:
		return 1
	case depth <= c.Stage2MostParts:
		return 2
	}
	return 3
}

// crackShare gives how opaque a crack of an age is: whole, then fading to
// nothing over its last moments.
func crackShare(age float64) float64 {
	if age <= crackHold-crackFade {
		return 1
	}
	return math.Max(0, (crackHold-age)/crackFade)
}

// underShape gives the blocks whose tops the squares of a shape lie on,
// the nearest the shape's middle first, at most n.
func underShape(squares [][3]float32, side float32, n int) []block {
	if len(squares) == 0 || n <= 0 {
		return nil
	}
	var mx, mz float64
	seen := map[block]bool{}
	var out []block
	for _, q := range squares {
		cx, cz := float64(q[0]+side/2), float64(q[2]+side/2)
		mx, mz = mx+cx, mz+cz
		b := block{int(math.Floor(cx)), int(math.Round(float64(q[1]))) - 1, int(math.Floor(cz))}
		if !seen[b] {
			seen[b] = true
			out = append(out, b)
		}
	}
	mx, mz = mx/float64(len(squares)), mz/float64(len(squares))
	away := func(b block) float64 { return math.Hypot(float64(b.x)+0.5-mx, float64(b.z)+0.5-mz) }
	sort.SliceStable(out, func(i, j int) bool { return away(out[i]) < away(out[j]) })
	return out[:min(n, len(out))]
}

// CrackUnder cracks the blocks under a heavy hit's shape: a shallow bowl,
// the middle block deeper than the rest (crack_depth in vfx.json). A
// block cracked again goes one eighth deeper, never past the deepest, and
// stays its time again.
func (e *Effects) CrackUnder(squares [][3]float32, side float32) {
	cd := tunedVFX.CrackDepth
	deepest := cd.DeepestParts
	for i, b := range underShape(squares, side, crackBlocks) {
		depth := cd.HeavyParts
		if i == 0 {
			depth += cd.MiddleExtraParts
		}
		found := false
		for j := range e.cracks {
			if c := &e.cracks[j]; c.at == b {
				c.depth, c.age, found = min(deepest, max(depth, c.depth+1)), 0, true
				break
			}
		}
		if found {
			continue
		}
		if len(e.cracks) == maxCracks {
			e.cracks = e.cracks[1:]
		}
		e.cracks = append(e.cracks, crack{at: b, depth: depth})
	}
}

// passCracks ages the cracks by dt seconds, and lets go of those over.
func (e *Effects) passCracks(dt float64) {
	keep := e.cracks[:0]
	for _, c := range e.cracks {
		if c.age += dt; c.age < crackHold {
			keep = append(keep, c)
		}
	}
	e.cracks = keep
}

// drawCracks draws each crack flat on its block's top, under the flashes
// and the shapes on the ground.
func (e *Effects) drawCracks(f *[3]rl.Texture2D) {
	for _, c := range e.cracks {
		t := f[crackStage(c.depth)-1]
		if t.ID == 0 {
			continue
		}
		x0, z0 := float32(c.at.x), float32(c.at.z)
		y := float32(c.at.y+1) + crackLift + float32(e.LiftAt(float64(c.at.x)+0.5, float64(c.at.z)+0.5))
		a := uint8(math.Round(255 * crackShare(c.age)))
		rl.SetTexture(t.ID)
		rl.Begin(rl.Quads)
		rl.Color4ub(255, 255, 255, a)
		rl.Normal3f(0, 1, 0)
		rl.TexCoord2f(0, 0)
		rl.Vertex3f(x0, y, z0)
		rl.TexCoord2f(0, 1)
		rl.Vertex3f(x0, y, z0+1)
		rl.TexCoord2f(1, 1)
		rl.Vertex3f(x0+1, y, z0+1)
		rl.TexCoord2f(1, 0)
		rl.Vertex3f(x0+1, y, z0)
		rl.End()
		rl.SetTexture(0)
	}
}
