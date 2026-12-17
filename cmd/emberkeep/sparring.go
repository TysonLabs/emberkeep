package main

import (
	"fmt"
	"image/color"
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
)

// The HUD of Sparring, HearthKeeper's playtest slice (action bar v2,
// #162): wave dots and a clean-dodge counter to the right of the fighting
// bar, and no mode pill. No mode of the game has waves or counts clean
// dodges yet, so nothing sets these but the -sparring picture; the parts
// are ready for the mode that does. See "HUD" in docs/ui.md.

// sparring is what a Sparring round shows on the HUD.
type sparring struct {
	waves  waveTrack
	dodges dodgeTally
}

// pass lets time pass for the pops.
func (s *sparring) pass(dt float64) {
	if s == nil || !(dt > 0) {
		return
	}
	s.waves.pop = max(0, s.waves.pop-dt)
	s.dodges.pop = max(0, s.dodges.pop-dt)
}

// The wave dots: 16 across, 8 apart, a cleared dot pops over 150 ms.
const (
	waveDot    = 16
	waveGap    = 8
	waveDrop   = 8 // from the top of the slots to the top of the dots
	wavePop    = 0.15
	wavePopMax = 1.25
)

// waveTrack is a round's waves: how many there are (3, or 4 with the
// stretch wave), how many are cleared, and the time left of the last
// one's pop.
type waveTrack struct {
	total, cleared int
	pop            float64
}

// clear marks the wave being fought cleared.
func (w *waveTrack) clear() {
	if w.cleared < w.total {
		w.cleared++
		w.pop = wavePop
	}
}

// dotLook is how one wave dot is drawn.
type dotLook struct {
	fill, edge color.RGBA
	scale      float32
}

// waveDark is the fill of a wave not yet cleared: #14110F at 69%.
var waveDark = color.RGBA{0x14, 0x11, 0x0F, 0xB0}

// dots gives how each wave dot looks: gold for a cleared wave, a light
// edge for the wave being fought, a dim edge for those to come. The last
// cleared dot grows to 1.25 and back while it pops; with reduced motion
// (still) it only changes colour.
func (w waveTrack) dots(still bool) []dotLook {
	out := make([]dotLook, max(0, w.total))
	for i := range out {
		switch {
		case i < w.cleared:
			out[i] = dotLook{ui.Gold, ui.Ground, 1}
		case i == w.cleared:
			out[i] = dotLook{waveDark, ui.Text, 1}
		default:
			out[i] = dotLook{waveDark, ui.TextDim, 1}
		}
	}
	if !still && w.pop > 0 && w.cleared > 0 && w.cleared <= len(out) {
		// Up over the first half, down over the second.
		t := 1 - w.pop/wavePop
		up := 1 - 2*math.Abs(t-0.5)
		out[w.cleared-1].scale = float32(1 + (wavePopMax-1)*up)
	}
	return out
}

// The clean-dodge counter: a pill 72 by 32; on a clean dodge it grows to
// 78 by 36 with a gold edge, holds 250 ms and eases back over 150 ms.
const (
	tallyDrop = 36 // from the top of the slots to the top of the pill
	tallyWide = 72
	tallyTall = 32
	tallyGrow = 6 // how much wider it grows, and 4 taller
	tallyHold = 0.25
	tallyEase = 0.15
)

// dodgeTally counts clean dodges, with the time left of the last one's
// pop.
type dodgeTally struct {
	n   int
	pop float64
}

// add counts a clean dodge.
func (d *dodgeTally) add() {
	d.n++
	d.pop = tallyHold + tallyEase
}

// look gives how much the pill has grown, from 0 to 1, and whether it is
// gold: the edge and the count. With reduced motion (still) it does not
// grow, and the count is gold for the same 400 ms.
func (d dodgeTally) look(still bool) (grown float32, gold bool) {
	if d.pop <= 0 {
		return 0, false
	}
	if still {
		return 0, true
	}
	if d.pop >= tallyEase {
		return 1, true
	}
	t := d.pop / tallyEase // from 1 down to 0 over the ease
	return float32(t * t * (3 - 2*t)), true
}

// drawSparring draws the wave dots and the clean-dodge counter to the
// right of the fighting bar, whose last slot is last.
func (s *scene) drawSparring(sp *sparring, last ui.Rect, still bool) {
	if sp == nil {
		return
	}
	k := s.hud
	x := last.X + last.W + ui.FightSide
	for i, d := range sp.waves.dots(still) {
		cx := x + waveDot/2 + float32(i*(waveDot+waveGap))
		size := waveDot * d.scale
		k.Dot(cx, last.Y+waveDrop+waveDot/2, size, d.fill, d.edge, 2)
	}
	grown, gold := sp.dodges.look(still)
	w, h := tallyWide+tallyGrow*grown, tallyTall+4*grown
	r := ui.Rect{X: x - (w-tallyWide)/2, Y: last.Y + tallyDrop - (h-tallyTall)/2, W: w, H: h}
	edge, width, ink := ui.Border, float32(ui.BorderWidth), ui.Text
	if gold {
		ink = ui.Gold
		if !still {
			edge, width = ui.Gold, ui.SelectWidth
		}
	}
	k.Pill(r, edge, width)
	const mark = 22
	sc := k.Scale()
	rollGlyph(rl.NewRectangle((r.X+8)*sc, (r.Y+(r.H-mark)/2)*sc, mark*sc, mark*sc), ui.Gold)
	count := fmt.Sprint(sp.dodges.n)
	size := tallySize(grown)
	cw := k.Measure(count, size, ui.Strong)
	k.Label(r.X+r.W-14-cw, r.Y+(r.H-float32(size))/2, count, size, ui.Strong, ink)
}

// tallySize gives the size of the clean-dodge count as the counter grows,
// from 0 (at rest) to 1 (fully grown): it grows with the pill, from
// TallyCount to TallyPop. With reduced motion the counter does not grow,
// so neither does the count.
func tallySize(grown float32) ui.Size {
	return ui.TallyCount + (ui.TallyPop-ui.TallyCount)*ui.Size(grown)
}
