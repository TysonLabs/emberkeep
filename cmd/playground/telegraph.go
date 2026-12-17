package main

import (
	"errors"
	"fmt"
	"math"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/figure"
	"github.com/TysonLabs/emberkeep/cmd/internal/telegraph"
	"github.com/TysonLabs/emberkeep/internal/creature"
	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// The playground shows an enemy's ground telegraph, drawn by the game's
// own code (cmd/internal/telegraph), in two ways: under a creature's bite
// (-telegraph), and on a sheet of every designed shape seen from above
// (-telegraphs), to set beside the design's sheets. See issue #163 and
// "Previewing a telegraph" in docs/playground.md.

// The Ember Lunge, the Cinderhound's attack in the design: a rectangle
// from its middle along the way it faces, in blocks. The creature here
// bites; its telegraph fills over the bite's own wind-up, up to its hit.
const (
	lungeLength = 6
	lungeWidth  = 1.5
)

// lunge gives the telegraph of a creature's bite, begun at 0: the creature
// stands at the middle of the stage and faces +X.
func lunge(k *creature.Kind) telegraph.Telegraph {
	return telegraph.Telegraph{
		Shape:  telegraph.Shape{Form: telegraph.Rect, Length: lungeLength, Width: lungeWidth},
		WindUp: k.Bite.HitTime(),
	}
}

// telegraphRise is how high the camera stands to see a telegraph, as a
// share of its distance: well above it, as the game's camera is.
const telegraphRise = 0.8

// telegraphFocus is the space to show a creature and its telegraph in,
// in a picture aspect times as wide as it is high: from the creature's
// tail to the far end of the lunge, with a little room round them.
func telegraphFocus(k *creature.Kind, aspect float64) focus {
	f, _ := focusKind("body", k)
	back := k.Long / 2
	f.along = (lungeLength - back) / 2
	wide := (lungeLength + back) * 1.15
	f.span = math.Max(f.span, wide/math.Max(aspect, 0.25))
	return f
}

// checkTelegraph checks that -telegraph has a creature's bite to show.
func checkTelegraph(k *creature.Kind, motion string) error {
	if k == nil || k.Bite == nil || !creature.Motions[motion].Bite {
		return errors.New("-telegraph shows a creature's attack on the ground: it goes with a creature's bite, such as -model Cinderhound -motion bite")
	}
	return nil
}

// biteMoments are the names -at takes for the moments of a bite.
var biteMoments = []string{"start", "windup", "hit", "strike", "end"}

// biteTimeNamed gives a moment of a bite, asked for by name or in ms from
// its start, and the name to label it with.
func biteTimeNamed(b *pose.Action, asked string) (float64, string, error) {
	asked = strings.ToLower(strings.TrimSpace(asked))
	for i, name := range biteMoments {
		if asked == name {
			return []float64{0, b.WindUp, b.HitTime(), b.WindUp + b.Strike, b.Length()}[i], name, nil
		}
	}
	ms, ok := typed(asked)
	if !ok || ms < 0 {
		return 0, "", fmt.Errorf("-at %q: give a moment by name (%s) or a time in ms from 0", asked, strings.Join(biteMoments, ", "))
	}
	if t := ms / 1000; t <= b.Length()+nearly {
		return t, "", nil
	}
	return 0, "", fmt.Errorf("-at %s: the bite plays for %d ms", asked, int(math.Round(b.Length()*1000)))
}

// biteLabel is how a sheet labels the i'th moment of a bite, at t: its
// number, its time, its name, its part, the telegraph's fill, and HIT on
// the hit.
func biteLabel(i int, b *pose.Action, t float64, said string, shown bool) (label string, hit bool) {
	label = fmt.Sprintf("%d  %d ms", i+1, int(math.Round(t*1000)))
	if said != "" {
		label += "  " + said
	}
	if phase := b.PhaseAt(t + nearly).String(); phase != said && t < b.Length() {
		label += ", " + phase
	}
	if shown {
		if l := (&telegraph.Telegraph{WindUp: b.HitTime()}).Look(t); l.Shown {
			label += fmt.Sprintf("  fill %d%%", int(math.Round(100*l.Fill)))
		}
	}
	hit = math.Abs(t-b.HitTime()) < nearly
	if hit {
		label += "  HIT"
	}
	return label, hit
}

// biteAtCells gives the cells of a sheet of a creature's bite at the
// moments -at names.
func (r request) biteAtCells(k *creature.Kind) ([]cell, string, error) {
	m := creature.Motions[r.motion]
	if !m.Bite {
		return nil, "", fmt.Errorf("-at picks moments of a creature's bite: use -motion bite")
	}
	out := make([]cell, 0, len(r.at))
	for i, asked := range r.at {
		t, said, err := biteTimeNamed(k.Bite, asked)
		if err != nil {
			return nil, "", err
		}
		a := creature.Animator{Kind: k}
		a.At(m, t)
		c := cell{alone: -1, model: r.model, beast: standing(&a), angle: r.angle, act: k.Bite, since: t}
		c.label, c.hit = biteLabel(i, k.Bite, t, said, r.telegraph)
		out = append(out, c)
	}
	return out, fmt.Sprintf("%s: bite at %s", k.Name, strings.Join(r.at, ", ")), nil
}

// A row of the sheet of telegraphs: one attack of the design, or several
// at once.
type telegraphRow struct {
	name string
	ts   []telegraph.Telegraph // the first gives the row's time
}

// telegraphRows are the shapes of the design (issue #163), each in a
// space 9.5 blocks wide and 4.5 deep, and wave 3's overlap: a lunge
// across two hops, one of them in its flash.
var telegraphRows = []telegraphRow{
	{"Sproutling, Seedling Hop: circle r 1.5, 1,000 ms", []telegraph.Telegraph{
		{Shape: telegraph.Shape{Form: telegraph.Circle, Radius: 1.5}, WindUp: 1}}},
	{"Cinderhound, Ember Lunge: 6 x 1.5, 800 ms", []telegraph.Telegraph{
		{Shape: telegraph.Shape{Form: telegraph.Rect, At: [3]float32{-3, 0, 0}, Length: 6, Width: 1.5}, WindUp: 0.8}}},
	{"Brambleback, Bramble Roll: 8 x 2, 1,000 ms", []telegraph.Telegraph{
		{Shape: telegraph.Shape{Form: telegraph.Rect, At: [3]float32{-4, 0, 0}, Length: 8, Width: 2}, WindUp: 1}}},
	{"Overlap, wave 3: a lunge over two hops; the left hop starts 100 ms after the lunge, the right one 200 ms before", []telegraph.Telegraph{
		{Shape: telegraph.Shape{Form: telegraph.Rect, At: [3]float32{-3.5, 0, 0.3}, Length: 6, Width: 1.5}, WindUp: 0.8},
		{Shape: telegraph.Shape{Form: telegraph.Circle, At: [3]float32{-1.6, 0, -0.6}, Radius: 1.5}, WindUp: 1, Start: 0.1},
		{Shape: telegraph.Shape{Form: telegraph.Circle, At: [3]float32{1.9, 0, 0.6}, Radius: 1.5}, WindUp: 1, Start: -0.2}}},
}

// The space each cell of the sheet of telegraphs shows, in blocks, and
// how many points a block is drawn.
const (
	telegraphCellW   = 9.5
	telegraphCellH   = 4.5
	telegraphPerBlck = 44
	telegraphLabel   = 22 // the label under each row of cells
)

// telegraphColumn is one moment of every row: a share of the row's
// wind-up, or with -at a time in ms from its start.
type telegraphColumn struct {
	name  string
	at    func(windUp float64) float64
	fixed bool
}

// telegraphColumns gives the moments the sheet shows: those -at names in
// ms, or the design's own (0%, 50%, 90% in the flash, 100% at the hit)
// and one in the fade after the hit.
func telegraphColumns(at []string) ([]telegraphColumn, error) {
	if len(at) == 0 {
		share := func(name string, s float64) telegraphColumn {
			return telegraphColumn{name: name, at: func(w float64) float64 { return s * w }}
		}
		return []telegraphColumn{
			share("0%: the wind-up starts", 0), share("50%", 0.5), share("90%: the flash", 0.9), share("100%: the hit lands", 1),
			{name: "hit + 140 ms: fading", at: func(w float64) float64 { return w + telegraph.HitHold + telegraph.FadeOut/2 }},
		}, nil
	}
	out := make([]telegraphColumn, 0, len(at))
	for _, asked := range at {
		ms, ok := typed(strings.TrimSpace(asked))
		if !ok || ms < 0 || ms > 5000 {
			return nil, fmt.Errorf("-at %q: with -telegraphs give times in ms from the start of the wind-up, 0 to 5000", asked)
		}
		t := ms / 1000
		out = append(out, telegraphColumn{name: fmt.Sprintf("%d ms", int(math.Round(ms))), at: func(float64) float64 { return t }, fixed: true})
	}
	return out, nil
}

// drawTelegraphSheet draws every designed shape at each moment, from
// straight above, on a ground of a block, and saves the sheet.
func drawTelegraphSheet(out string, block world.BlockID, at []string) error {
	cols, err := telegraphColumns(at)
	if err != nil {
		return err
	}
	cellW, cellH := int(telegraphCellW*telegraphPerBlck), int(telegraphCellH*telegraphPerBlck)
	w := len(cols) * cellW
	h := titleRoom + len(telegraphRows)*(labelRoom+cellH+telegraphLabel)
	if w > maxSheet || h > maxSheet {
		return fmt.Errorf("%d moments do not fit on one sheet", len(cols))
	}
	rl.SetTraceLogLevel(rl.LogWarning)
	rl.SetConfigFlags(rl.FlagWindowHidden)
	rl.InitWindow(320, 240, "Emberkeep playground")
	defer rl.CloseWindow()
	if !rl.IsWindowReady() {
		return errors.New("could not open a window to draw in")
	}
	st, err := newStage()
	if err != nil {
		return err
	}
	defer st.unload()
	st.paint(groundColour(block))
	sheet := rl.LoadRenderTexture(int32(w), int32(h))
	defer rl.UnloadRenderTexture(sheet)
	const over = 2
	shot := rl.LoadRenderTexture(int32(cellW*over), int32(cellH*over))
	defer rl.UnloadRenderTexture(shot)
	if sheet.ID == 0 || shot.ID == 0 {
		return errors.New("the graphics card could not make a picture to draw the sheet in")
	}
	rl.SetTextureFilter(shot.Texture, rl.FilterBilinear)
	rl.BeginTextureMode(sheet)
	rl.ClearBackground(paper)
	rl.DrawText(fmt.Sprintf("Ember telegraphs on %s, from above, %d points a block, a line every block", strings.ToLower(block.String()), telegraphPerBlck), 10, 6, 20, ink)
	rl.EndTextureMode()
	// Straight down, with +X to the right and +Z down the picture.
	top := rl.Camera3D{
		Position: rl.NewVector3(0, 20, 0), Target: rl.NewVector3(0, 0, 0), Up: rl.NewVector3(0, 0, -1),
		Fovy: telegraphCellH, Projection: rl.CameraOrthographic,
	}
	calm := shown{cast: func() { figure.CastShadow(nil) }, draw: func() {}, sun: 1}
	for r, row := range telegraphRows {
		y := titleRoom + r*(labelRoom+cellH+telegraphLabel)
		rl.BeginTextureMode(sheet)
		rl.DrawText(row.name, 10, int32(y+3), 18, ink)
		rl.EndTextureMode()
		for c, col := range cols {
			now := row.ts[0].Start + col.at(row.ts[0].WindUp)
			s := calm
			s.extra = func(rl.Camera3D) { telegraph.Draw(row.ts, now) }
			st.light(s)
			rl.BeginTextureMode(shot)
			rl.ClearBackground(sky)
			st.sceneThrough(s, top)
			rl.EndTextureMode()
			x := c * cellW
			rl.BeginTextureMode(sheet)
			src := rl.NewRectangle(0, 0, float32(shot.Texture.Width), -float32(shot.Texture.Height))
			dst := rl.NewRectangle(float32(x), float32(y+labelRoom), float32(cellW), float32(cellH))
			rl.DrawTexturePro(shot.Texture, src, dst, rl.Vector2{}, 0, rl.White)
			label := col.name
			if !col.fixed {
				label = fmt.Sprintf("%s  (%d ms)", col.name, int(math.Round(1000*(now-row.ts[0].Start))))
			}
			rl.DrawText(label, int32(x)+8, int32(y+labelRoom+cellH)+3, 16, ink)
			rl.EndTextureMode()
		}
	}
	img := rl.LoadImageFromTexture(sheet.Texture)
	if img == nil || img.Width == 0 {
		return errors.New("could not read the sheet back from the graphics card")
	}
	defer rl.UnloadImage(img)
	rl.ImageFlipVertical(img)
	if !rl.ExportImage(*img, out) {
		return fmt.Errorf("could not save the sheet to %s", out)
	}
	fmt.Printf("%s: %d shapes at %d moments, %dx%d\n", out, len(telegraphRows), len(cols), w, h)
	return nil
}
