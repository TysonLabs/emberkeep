package main

import (
	"fmt"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/impact"
)

// The effect counts overlay (X, or -counts; issue #207's debug overlay,
// built with #204): how many pieces, puffs, small bits and embers are in
// the air against the caps of the effects quality, and how many flashes
// of light shine against theirs. See "Reviewing effects" in docs/playground.md.

// countLines gives the overlay's lines for what is thrown up and the
// lights at a moment, at the effects quality in use. A number past its
// cap counts things shrinking away to make room.
func countLines(e *impact.Effects, g impact.Glows) []string {
	q := impact.CurrentQuality()
	c := impact.CapsOf(q)
	d, p, b := e.Count()
	ld, lp, lb := e.Live()
	embers, most := e.Embers()
	motes, mostMotes := e.AbilityMotes()
	line := func(name string, all, live, most int) string {
		s := fmt.Sprintf("%s %d / %d", name, live, most)
		if all > live {
			s += fmt.Sprintf("  (+%d shrinking)", all-live)
		}
		return s
	}
	return []string{
		fmt.Sprintf("effects %s: %d pieces a hit at most", q, c.DebrisPerHit),
		line("pieces", d, ld, c.Debris),
		line("puffs", p, lp, c.Puffs),
		line("sparks, blades, splinters, sparkles", b, lb, c.Bits),
		fmt.Sprintf("embers %d / %d", embers, most),
		fmt.Sprintf("ability motes and ribbon points %d / %d", motes, mostMotes),
		fmt.Sprintf("lights %d / %d", g.Count(), impact.MostLights(q)),
	}
}

// drawCounts draws the effect counts overlay at the bottom left, over the
// time bar, when it is on and the hit preview shows.
func (v *viewer) drawCounts() {
	if !v.counts || !v.fx.on {
		return
	}
	lines := countLines(&v.mo.thrown, v.mo.glows)
	const size, gap = 18, 22
	y := int32(rl.GetScreenHeight()) - barBelow - 12 - int32(len(lines))*gap
	w := int32(0)
	for _, l := range lines {
		w = max(w, rl.MeasureText(l, size))
	}
	rl.DrawRectangle(barMargin-6, y-6, w+12, int32(len(lines))*gap+8, rl.NewColor(0, 0, 0, 120))
	for i, l := range lines {
		rl.DrawText(l, barMargin, y+int32(i)*gap, size, rl.RayWhite)
	}
}
