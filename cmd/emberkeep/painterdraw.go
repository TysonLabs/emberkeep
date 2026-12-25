package main

import (
	"image/color"
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/atlas"
	"github.com/TysonLabs/emberkeep/internal/myblock"
	"github.com/TysonLabs/emberkeep/internal/turntable"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// The buttons round the painter's stage (#537): the tools at the left, the
// ways to turn the block under it, and what is painted at the right.

// The studio's sizes, in design units: it fits the smallest window (1024 by
// 600), and a larger panel gives the stage all it has more.
const (
	studioGap   = 16
	studioRail  = 144 // the tools
	studioSide  = 216 // the colours
	studioArtW  = 68  // a tool's button
	studioArtH  = 54
	studioViewH = 50
	stampSide   = 40
	paintRow    = 30 // a button of the right panel
	paintLabel  = 20 // a small label and the space under it
	paintSwatch = 24
)

// railButton is a button of the left rail: a tool, or something it does.
type railButton int

const (
	railBrush railButton = iota
	railFill
	railPick
	railEraser
	railLine
	railRect
	railUndo
	railRedo
	railMirror
	railFlat
	railButtons
)

// railRows are the rail's buttons: their words, picture and tool, or -1.
var railRows = [railButtons]struct {
	name string
	art  studioArt
	tool paintTool
}{
	railBrush:  {paintToolNames[brushPencil], artBrush, brushPencil},
	railFill:   {paintToolNames[brushFill], artFill, brushFill},
	railPick:   {paintToolNames[brushPick], artPick, brushPick},
	railEraser: {paintToolNames[brushEraser], artEraser, brushEraser},
	railLine:   {paintToolNames[brushLine], artLine, brushLine},
	railRect:   {paintToolNames[brushRect], artRect, brushRect},
	railUndo:   {"Undo", artUndo, -1},
	railRedo:   {"Redo", artRedo, -1},
	railMirror: {"Mirror", artMirror, -1},
	railFlat:   {"Flat", artFlat, -1},
}

// turnButton is a button under the stage.
type turnButton int

const (
	viewSpinLeft turnButton = iota
	viewSpinRight
	viewFlip
	viewFront
	viewSide
	viewTop
	viewReset
	turnButtons
)

var turnRows = [turnButtons]struct {
	name string
	art  studioArt
}{
	viewSpinLeft:  {"Spin left", artSpinLeft},
	viewSpinRight: {"Spin right", artSpinRight},
	viewFlip:      {"Flip", artFlip},
	viewFront:     {"Front", artFront},
	viewSide:      {"Side", artSide},
	viewTop:       {"Top", artTop},
	viewReset:     {"Reset", artReset},
}

// faceNames are the words of the buttons that choose what is painted, by
// the canvas's face. The four sides share one picture.
var faceNames = [3]string{"Top", "Sides", "Bottom"}

// studioFrame lays out the painter in the panel.
type studioFrame struct {
	stage  ui.Rect
	tools  [railButtons]ui.Rect
	stamps [len(myblock.PatternNames)]ui.Rect
	views  [turnButtons]ui.Rect
	side   ui.Rect

	stampsAt                                  float32 // the labels' tops
	palette                                   ui.Rect
	paintAt, startAt, lookAt, sizeAt, nameTop float32
	all                                       ui.Rect
	faces                                     [3]ui.Rect
	start                                     ui.Rect // a row of swatches
	name                                      ui.Rect
}

func studioLayout(p ui.Rect) studioFrame {
	var f studioFrame
	top, foot := p.Y+codexHead+16, p.Y+p.H-20
	x := p.X + codexEdge
	for i := range f.tools {
		f.tools[i] = ui.Rect{X: x + float32(i%2)*(studioArtW+8), Y: top + float32(i/2)*(studioArtH+6), W: studioArtW, H: studioArtH}
	}
	f.stampsAt = top + float32((railButtons+1)/2)*(studioArtH+6) + 6
	for i := range f.stamps {
		f.stamps[i] = ui.Rect{X: x + float32(i%3)*(stampSide+12), Y: f.stampsAt + paintLabel + float32(i/3)*(stampSide+6), W: stampSide, H: stampSide}
	}
	f.side = ui.Rect{X: p.X + p.W - codexEdge - studioSide, Y: top, W: studioSide, H: foot - top}
	f.stage = ui.Rect{X: x + studioRail + studioGap, Y: top}
	f.stage.W = f.side.X - studioGap - f.stage.X
	f.stage.H = foot - top - studioViewH - 8
	step := (f.stage.W + 6) / float32(turnButtons)
	for i := range f.views {
		f.views[i] = ui.Rect{X: f.stage.X + float32(i)*step, Y: foot - studioViewH, W: step - 6, H: studioViewH}
	}

	r, y := f.side, top
	per, swatch := paletteGrid(r.W, len(myblock.Palette))
	rows := float32((len(myblock.Palette) + per - 1) / per)
	f.palette = ui.Rect{X: r.X, Y: y + paintLabel, W: r.W, H: rows*(swatch+3) - 3}
	y = f.palette.Y + f.palette.H + 10
	f.paintAt = y
	f.all = ui.Rect{X: r.X, Y: y + paintLabel, W: r.W, H: paintRow}
	y = f.all.Y + paintRow + 6
	third := (r.W - 12) / 3
	for i := range f.faces {
		f.faces[i] = ui.Rect{X: r.X + float32(i)*(third+6), Y: y, W: third, H: paintRow}
	}
	y += paintRow + 10
	f.startAt = y
	f.start = ui.Rect{X: r.X, Y: y + paintLabel, W: r.W, H: paintSwatch}
	f.lookAt = f.start.Y + paintSwatch + 10
	f.sizeAt = f.lookAt + paintLabel + 6*ui.Grid + 10
	f.nameTop = f.sizeAt + 6*ui.Grid + 10
	f.name = ui.Rect{X: r.X, Y: f.nameTop + paintLabel, W: r.W, H: 36}
	return f
}

// useRail does what a button of the rail does.
func (pt *painter) useRail(b railButton) {
	switch b {
	case railUndo:
		pt.canvas.Undo()
	case railRedo:
		pt.canvas.Redo()
	case railMirror:
		pt.canvas.Mirror = !pt.canvas.Mirror
	case railFlat:
		pt.flat = !pt.flat
	default:
		pt.tool = railRows[b].tool
	}
	pt.acted()
}

// useView does what a button under the stage does. Each shows the block
// again when its flat picture was open.
func (pt *painter) useView(b turnButton) {
	pt.flat = false
	t := pt.stage.table
	switch b {
	case viewSpinLeft:
		t.Spin(-1)
	case viewSpinRight:
		t.Spin(1)
	case viewFlip:
		t.Flip()
	case viewFront:
		t.Look(turntable.Front)
	case viewSide:
		t.Look(turntable.Side)
	case viewTop:
		t.Look(turntable.Top)
	case viewReset:
		t.Look(turntable.Start)
	}
	pt.acted()
}

// stageHint is the line over the stage: a question that waits, or how the
// mouse works here.
func (pt *painter) stageHint() string {
	switch {
	case pt.asking == "down":
		return "Click 16 × 16 again. Some detail will go away."
	case pt.flat && pt.canvas.Same:
		return "All 6 sides, flat"
	case pt.flat:
		return faceNames[pt.canvas.Face] + ", flat"
	}
	return "Right-drag turns the block. The wheel zooms."
}

// drawPainter draws the painter in the Guide's panel and does what it is
// asked.
func (s *scene) drawPainter(g *game, p ui.Rect) {
	k, pt := s.hud, g.guide.painting
	parts := pt.partsEnabled()
	k.Label(p.X+codexEdge, p.Y+22, "PAINT A BLOCK", ui.Title, ui.Display, ui.Gold)
	cancel := "Cancel"
	if pt.asking == "leave" {
		cancel = "Leave without saving?"
	}
	cw := k.Measure(cancel, ui.Body, ui.Strong) + 8*ui.Grid
	save := ui.Rect{X: p.X + p.W - codexEdge - 112, Y: p.Y + 22, W: 112, H: 36}
	if k.ChoiceIf(save, "Save", ui.Primary, parts, false) {
		g.savePainter()
		return
	}
	kind := ui.Quiet
	if pt.asking == "leave" {
		kind = ui.Destructive
	}
	if k.ChoiceIf(ui.Rect{X: save.X - 8 - cw, Y: save.Y, W: cw, H: 36}, cancel, kind, parts, false) {
		g.leavePainter()
		return
	}
	k.Rule(p.X+codexEdge, p.Y+codexHead+8, p.W-2*codexEdge)
	f := studioLayout(p)
	s.drawStage(g, f.stage)
	hint := pt.stageHint()
	// Dark behind the words: the pedestal is pale, seen from above.
	wide := k.Measure(hint, ui.Small, ui.Strong)
	k.SmallBox(ui.Rect{X: f.stage.X + 6, Y: f.stage.Y + 5, W: wide + 12, H: 22}, ui.Slate.Well, clear, 0)
	k.Label(f.stage.X+12, f.stage.Y+10, hint, ui.Small, ui.Strong, ui.Text)
	s.drawRail(pt, f, parts)
	for b, r := range f.views {
		if s.artButton(r, turnRows[b].name, turnRows[b].art, parts, turnButton(b) == viewFlip && pt.stage.table.Flipped() && !pt.flat) {
			pt.useView(turnButton(b))
		}
	}
	s.drawPaintSide(pt, f, parts)
}

// drawRail draws the left rail: the tools and the stamps.
func (s *scene) drawRail(pt *painter, f studioFrame, parts bool) {
	k, c := s.hud, pt.canvas
	for i, r := range f.tools {
		b := railButton(i)
		can, marked, tip := parts, railRows[b].tool == pt.tool, ""
		switch b {
		case railUndo:
			can, tip = parts && c.CanUndo(), "Ctrl+Z"
		case railRedo:
			can, tip = parts && c.CanRedo(), "Ctrl+Y"
		case railMirror:
			marked, tip = c.Mirror, "Paints both halves at once"
		case railFlat:
			marked, tip = pt.flat, "The chosen picture, flat and large"
		case railPick:
			tip = "Takes a colour from the block"
		}
		if s.artButton(r, railRows[b].name, railRows[b].art, can, marked) {
			pt.useRail(b)
		}
		if over, _ := k.Marked(); over && tip != "" {
			k.ShowTooltip(r, railRows[b].name, tip)
		}
	}
	k.Label(f.stamps[0].X, f.stampsAt, "Stamps", ui.Small, ui.Strong, ui.TextDim)
	for i, box := range f.stamps {
		used, over := k.Pressed(box, parts)
		edge := ui.Border
		if over {
			edge = ui.Gold
			k.ShowTooltip(box, myblock.PatternNames[i], "")
		}
		k.SmallBox(box, ui.PanelRaised, edge, ui.BorderWidth)
		const dots, in = 8, 6
		cell := (box.W - 2*in) / dots
		for y := 0; y < dots; y++ {
			for x := 0; x < dots; x++ {
				if myblock.Pattern(i).On(x, y) {
					rl.DrawRectangleRec(s.screen(ui.Rect{X: box.X + in + float32(x)*cell, Y: box.Y + in + float32(y)*cell, W: cell, H: cell}), ui.Text)
				}
			}
		}
		if used {
			pt.stamp(myblock.Pattern(i))
		}
	}
}

// drawPaintSide draws the right panel: the colours, what is painted, Start
// from, the look, the size and the name.
func (s *scene) drawPaintSide(pt *painter, f studioFrame, parts bool) {
	k, c, r := s.hud, pt.canvas, f.side
	label := func(y float32, text string) { k.Label(r.X, y, text, ui.Small, ui.Strong, ui.TextDim) }
	label(r.Y, "Colours")
	per, sw := paletteGrid(f.palette.W, len(myblock.Palette))
	for i, col := range myblock.Palette {
		box := ui.Rect{X: f.palette.X + float32(i%per)*(sw+3), Y: f.palette.Y + float32(i/per)*(sw+3), W: sw, H: sw}
		used, over := k.Pressed(box, parts)
		k.Swatch(box, col)
		if byte(i) == pt.colour {
			k.SmallBox(ui.Rect{X: box.X - 2, Y: box.Y - 2, W: box.W + 4, H: box.H + 4}, clear, ui.Gold, ui.SelectWidth)
		} else if over {
			k.SmallBox(box, clear, ui.Text, ui.BorderWidth)
		}
		if used {
			pt.colour = byte(i)
			if pt.tool == brushEraser || pt.tool == brushPick {
				pt.tool = brushPencil
			}
			pt.acted()
		}
	}

	label(f.paintAt, "Paint on")
	if k.ChoiceIf(f.all, "Paint all 6 sides", ui.Quiet, parts, c.Same) {
		c.SetSame(true)
		pt.acted()
	}
	for i, box := range f.faces {
		if k.ChoiceIf(box, faceNames[i], ui.Quiet, parts, !c.Same && c.Face == i) {
			pt.showFace(i)
		}
	}

	label(f.startAt, "Start from")
	for i, b := range paintable() {
		box := ui.Rect{X: f.start.X + float32(i)*(paintSwatch+3), Y: f.start.Y, W: paintSwatch, H: paintSwatch}
		used, over := k.Pressed(box, parts)
		rl.DrawTexturePro(s.atlas, tileSource(b), s.screen(box), rl.NewVector2(0, 0), 0, rl.White)
		if over {
			k.SmallBox(box, clear, ui.Gold, ui.SelectWidth)
			k.ShowTooltip(box, title(b.String()), "Start with this block")
		}
		if used {
			c.StartFrom(atlas.TilePixels(s.painted, b.Tile(world.Face(min(c.Face, 2)))))
			pt.acted()
		}
	}

	label(f.lookAt, "Look")
	x := r.X
	for i, name := range []string{"Plain", "Speckled", "Outlined"} {
		if k.ChipButton(x, f.lookAt+paintLabel, name, parts, c.Finish == myblock.Finish(i)) {
			c.SetFinish(myblock.Finish(i))
			pt.acted()
		}
		x += k.ChipWidth(name) + 8
	}

	k.Label(r.X, f.sizeAt+6, "Size", ui.Small, ui.Strong, ui.TextDim)
	x = r.X + 48
	if k.ChipButton(x, f.sizeAt, "16 × 16", parts, c.Size == myblock.Small) {
		pt.shrink()
	}
	x += k.ChipWidth("16 × 16") + 8
	if k.ChipButton(x, f.sizeAt, "32 × 32", parts, c.Size == myblock.Large) {
		c.Resize(myblock.Large)
		pt.acted()
	}

	beforeName, wasTyping := pt.name.Text, pt.name.Typing()
	k.Field(f.name, &pt.name)
	if !parts {
		pt.name.Stop()
	} else if pt.name.Text != beforeName || !wasTyping && pt.name.Typing() {
		pt.acted()
	}
}

// shrink is 16 by 16: from 32 by 32 it asks first, because detail is lost.
func (pt *painter) shrink() {
	if pt.canvas.Size == myblock.Small {
		pt.acted()
		return
	}
	if pt.asking != "down" {
		pt.asking = "down"
		return
	}
	pt.canvas.Resize(myblock.Small)
	pt.acted()
}

// screen gives a design-unit box in screen pixels, for drawing a texture.
func (s *scene) screen(r ui.Rect) rl.Rectangle {
	sc := s.hud.Scale()
	return rl.NewRectangle(r.X*sc, r.Y*sc, r.W*sc, r.H*sc)
}

// paletteMinColumns is the fewest colours a row of the painter's palette
// holds: 32 colours make at most four rows.
const paletteMinColumns = 8

// paletteGrid returns how many colours a row of the palette holds in a
// column w wide, and a swatch's side. Every row is full (#310): the count
// is the largest divisor of n that fits at the full swatch size, and never
// under paletteMinColumns; when that many do not fit, the swatches shrink.
func paletteGrid(w float32, n int) (per int, side float32) {
	fit := int((w + 3) / (paintSwatch + 3))
	per = paletteMinColumns
	if n < per {
		per = n
	}
	for c := fit; c > per; c-- {
		if n%c == 0 {
			per = c
			break
		}
	}
	side = paintSwatch
	if per > fit {
		side = (w+3)/float32(per) - 3
	}
	return per, side
}

// artButton draws a button with a picture over its word.
func (s *scene) artButton(r ui.Rect, label string, art studioArt, can, marked bool) bool {
	k := s.hud
	used, over := k.Pressed(r, can)
	ink, edge, body := ui.Text, ui.Border, ui.PanelRaised
	switch {
	case !can:
		ink = ui.TextDim
		ink.A = 0x80
	case over:
		edge = ui.Gold
	}
	if marked {
		body = ui.Slate.Active
	}
	k.SmallBox(r, body, edge, ui.BorderWidth)
	if marked && can {
		k.SmallBox(ui.Rect{X: r.X - 2, Y: r.Y - 2, W: r.W + 4, H: r.H + 4}, clear, ui.Gold, ui.SelectWidth)
	}
	const side = 24
	drawStudioArt(art, s.screen(ui.Rect{X: r.X + (r.W-side)/2, Y: r.Y + 6, W: side, H: side}), ink)
	k.LabelIn(ui.Rect{X: r.X, Y: r.Y + r.H - 21, W: r.W, H: 16}, label, ui.Small, ui.Strong, ink)
	return used
}

// studioArt is a picture on a button of the studio, drawn with lines.
type studioArt int

const (
	artBrush studioArt = iota
	artFill
	artPick
	artEraser
	artLine
	artRect
	artUndo
	artRedo
	artMirror
	artFlat
	artSpinLeft
	artSpinRight
	artFlip
	artFront
	artSide
	artTop
	artReset
)

// drawStudioArt draws a picture in a square box of the screen.
func drawStudioArt(a studioArt, box rl.Rectangle, ink color.RGBA) {
	at := func(x, y float64) rl.Vector2 {
		return rl.NewVector2(box.X+float32(x)*box.Width, box.Y+float32(y)*box.Height)
	}
	thick := box.Width * 0.09
	line := func(xy ...float64) {
		for i := 0; i < len(xy); i += 2 {
			rl.DrawCircleV(at(xy[i], xy[i+1]), thick/2, ink) // round ends and joints
			if i > 0 {
				rl.DrawLineEx(at(xy[i-2], xy[i-1]), at(xy[i], xy[i+1]), thick, ink)
			}
		}
	}
	solid := func(xy ...float64) { // a convex shape, whichever way round it is given
		for i := 4; i < len(xy); i += 2 {
			a, b, c := at(xy[0], xy[1]), at(xy[i-2], xy[i-1]), at(xy[i], xy[i+1])
			if (b.X-a.X)*(c.Y-a.Y)-(b.Y-a.Y)*(c.X-a.X) > 0 {
				b, c = c, b
			}
			rl.DrawTriangle(a, b, c, ink)
		}
	}
	// arc goes round x, y from one angle to another (0 is right, a quarter
	// turn is down) and ends in an arrow's head.
	arc := func(x, y, rx, ry, from, to float64) {
		const parts = 14
		var xy []float64
		for i := 0; i <= parts; i++ {
			sin, cos := math.Sincos(from + (to-from)*float64(i)/parts)
			xy = append(xy, x+rx*cos, y+ry*sin)
		}
		line(xy...)
		n := len(xy)
		ex, ey := xy[n-2], xy[n-1]
		dx, dy := ex-xy[n-4], ey-xy[n-3]
		l := math.Hypot(dx, dy)
		dx, dy = dx/l*0.2, dy/l*0.2
		solid(ex+dx*1.3, ey+dy*1.3, ex-dy, ey+dx, ex+dy, ey-dx)
	}
	switch a {
	case artBrush:
		line(0.92, 0.08, 0.5, 0.5)
		solid(0.42, 0.42, 0.58, 0.58, 0.44, 0.78, 0.08, 0.92, 0.22, 0.56)
	case artFill: // a bucket that tips, and a drop
		line(0.42, 0.1, 0.12, 0.44, 0.5, 0.8, 0.82, 0.44, 0.42, 0.1)
		solid(0.12, 0.44, 0.82, 0.44, 0.5, 0.8)
		line(0.9, 0.62, 0.9, 0.82)
		rl.DrawCircleV(at(0.9, 0.82), box.Width*0.09, ink)
	case artPick:
		solid(0.66, 0.1, 0.9, 0.34, 0.72, 0.52, 0.48, 0.28)
		line(0.42, 0.24, 0.76, 0.58)
		line(0.54, 0.36, 0.18, 0.72, 0.08, 0.92, 0.28, 0.82, 0.64, 0.46)
	case artEraser:
		line(0.56, 0.12, 0.9, 0.46, 0.5, 0.86, 0.3, 0.86, 0.1, 0.62, 0.56, 0.12)
		solid(0.33, 0.37, 0.67, 0.69, 0.5, 0.86, 0.3, 0.86, 0.1, 0.62)
		line(0.5, 0.9, 0.92, 0.9)
	case artLine:
		line(0.12, 0.88, 0.88, 0.12)
	case artRect:
		line(0.1, 0.2, 0.9, 0.2, 0.9, 0.8, 0.1, 0.8, 0.1, 0.2)
	case artUndo:
		arc(0.52, 0.56, 0.34, 0.32, math.Pi*0.45, -math.Pi*0.85)
	case artRedo:
		arc(0.48, 0.56, 0.34, 0.32, math.Pi*0.55, math.Pi*1.85)
	case artMirror:
		line(0.5, 0.06, 0.5, 0.94)
		solid(0.38, 0.22, 0.38, 0.8, 0.06, 0.8)
		line(0.64, 0.25, 0.64, 0.78, 0.92, 0.78, 0.64, 0.25)
	case artFlat:
		line(0.12, 0.12, 0.88, 0.12, 0.88, 0.88, 0.12, 0.88, 0.12, 0.12)
		line(0.37, 0.12, 0.37, 0.88)
		line(0.63, 0.12, 0.63, 0.88)
		line(0.12, 0.37, 0.88, 0.37)
		line(0.12, 0.63, 0.88, 0.63)
	case artSpinLeft:
		arc(0.5, 0.5, 0.42, 0.24, -math.Pi*0.25, math.Pi*0.95)
	case artSpinRight:
		arc(0.5, 0.5, 0.42, 0.24, math.Pi*1.25, math.Pi*0.05)
	case artFlip:
		arc(0.5, 0.5, 0.24, 0.42, -math.Pi*0.8, math.Pi*0.35)
	case artReset:
		arc(0.5, 0.52, 0.36, 0.36, -math.Pi*0.35, math.Pi*1.3)
		rl.DrawCircleV(at(0.5, 0.52), box.Width*0.1, ink)
	case artFront, artSide, artTop:
		line(0.5, 0.06, 0.9, 0.27, 0.9, 0.72, 0.5, 0.94, 0.1, 0.72, 0.1, 0.27, 0.5, 0.06)
		line(0.1, 0.27, 0.5, 0.49, 0.9, 0.27)
		line(0.5, 0.49, 0.5, 0.94)
		switch a {
		case artFront:
			solid(0.1, 0.27, 0.5, 0.49, 0.5, 0.94, 0.1, 0.72)
		case artSide:
			solid(0.9, 0.27, 0.5, 0.49, 0.5, 0.94, 0.9, 0.72)
		case artTop:
			solid(0.5, 0.06, 0.9, 0.27, 0.5, 0.49, 0.1, 0.27)
		}
	}
}
