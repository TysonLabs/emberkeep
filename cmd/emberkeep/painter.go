package main

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/atlas"
	"github.com/TysonLabs/emberkeep/internal/build"
	"github.com/TysonLabs/emberkeep/internal/myblock"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/server"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// clear is no colour: a box drawn as only its edge.
var clear = color.RGBA{}

// The block painter (My Blocks, #297): the Guide's My Blocks page lists
// the player's 100 own blocks, and Paint opens the painter in the Guide's
// panel. The painting itself is myblock.Canvas; this is its screen.

// paintTool is what a press on the canvas does.
type paintTool int

const (
	brushPencil paintTool = iota
	brushEraser
	brushFill
	brushLine
	brushRect
	paintTools
)

var paintToolNames = [paintTools]string{"Pencil", "Eraser", "Fill", "Line", "Rectangle"}

// painter is the painter open on one of the player's slots.
type painter struct {
	slot   int
	canvas *myblock.Canvas
	tool   paintTool
	colour byte
	name   ui.Field
	// initialName is the name the slot opened with. copied is true when
	// Make a copy put a block in an empty slot: even before another edit,
	// closing would lose that unsaved copy.
	initialName string
	copied      bool
	held        bool   // the button went down on the canvas and is still down
	from        [2]int // where the press began
	last        [2]int // the cell the pointer was on in the last frame
	// asking is the question a button asks before it does what it says:
	// "leave" for Cancel with changes, "down" for 32 to 16, "forget".
	asking string
}

// changed says whether closing the painter would lose work.
func (p *painter) changed() bool {
	return p.copied || p.canvas.CanUndo() || p.name.Text != p.initialName
}

// partsEnabled says whether the painter's buttons and fields may use this
// frame's pointer release. A canvas drag owns its release, even when the
// pointer ends over another control.
func (p *painter) partsEnabled() bool { return !p.held }

// acted cancels a pending confirmation after another painter interaction.
// A later destructive click must ask again for the work as it is then.
func (p *painter) acted() { p.asking = "" }

func (p *painter) stamp(pattern myblock.Pattern) {
	p.canvas.Stamp(pattern, p.colour)
	p.acted()
}

// myPage is the Guide's My Blocks page: the chosen slot.
type myPage struct {
	chosen int
	asking bool // Forget asks first
}

// openPainter starts painting a slot: the block there, or a blank one.
func (g *game) openPainter(slot int) {
	g.myPage.asking = false
	b := myblock.Blank(myblock.Small)
	b.Name = fmt.Sprintf("My block %d", slot+1)
	if _, have := g.mine(slot); have != nil {
		b = *have
	}
	p := &painter{slot: slot, canvas: myblock.NewCanvas(b), colour: myblock.Red, initialName: b.Name}
	p.name = ui.Field{Label: "Name", Text: b.Name, Max: proto.MaxName}
	g.guide.painting = p
}

// closePainter closes the painter, back to the My Blocks page.
func (g *game) closePainter() {
	if g.guide.painting != nil {
		g.guide.painting.name.Stop()
	}
	g.guide.painting = nil
}

// leavePainter is Cancel and Esc: with changes, it asks first.
func (g *game) leavePainter() {
	p := g.guide.painting
	if p.changed() && p.asking != "leave" {
		p.asking = "leave"
		return
	}
	g.closePainter()
}

// savePainter keeps the block in the player's slot, on the server, and
// closes the painter. An empty name is the slot's own.
func (g *game) savePainter() {
	p := g.guide.painting
	b := p.canvas.Block
	b.Name = p.name.Text
	if clean, ok := server.CleanName(b.Name); ok && clean != "" {
		b.Name = clean
	} else {
		b.Name = fmt.Sprintf("My block %d", p.slot+1)
	}
	b.Pixels = bytes.Clone(b.Pixels)
	g.tell(proto.PaintBlock{Slot: p.slot, Block: b})
	g.closePainter()
}

// copyToNew copies the chosen block to the first empty slot and opens
// the painter on the copy: "Start from" an own block.
func (g *game) copyToNew(from int) {
	_, b := g.mine(from)
	if b == nil {
		return
	}
	for slot := 0; slot < world.CustomSlots; slot++ {
		if _, have := g.mine(slot); have == nil {
			c := *b
			c.Pixels = bytes.Clone(b.Pixels)
			g.myPage.chosen = slot
			g.openPainter(slot)
			g.guide.painting.canvas = myblock.NewCanvas(c)
			g.guide.painting.name.Text = c.Name
			g.guide.painting.copied = true
			return
		}
	}
}

// The painter's layout, from the panel's top left, in design units: it
// fits the smallest window (1024 by 600).
const (
	paintCanvas = 384 // the canvas's side
	paintCol    = 208 // the middle column's width
	paintGap    = 20
	paintLabel  = 20 // a small label and the space under it
	paintToolH  = 30 // a tool button's height
	paintSwatch = 24
)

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

// paintFrame lays out the painter in the panel.
type paintFrame struct {
	canvas, mid, right ui.Rect
}

func paintLayout(p ui.Rect) paintFrame {
	top := p.Y + codexHead + 16
	x := p.X + codexEdge
	mid := ui.Rect{X: x + paintCanvas + paintGap, Y: top, W: paintCol, H: paintCanvas}
	right := ui.Rect{X: mid.X + paintCol + paintGap, Y: top}
	right.W = p.X + p.W - codexEdge - right.X
	right.H = paintCanvas
	return paintFrame{canvas: ui.Rect{X: x, Y: top, W: paintCanvas, H: paintCanvas}, mid: mid, right: right}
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
	f := paintLayout(p)
	s.drawCanvas(g, f.canvas)
	s.drawPaintTools(g, f.mid, parts)
	s.drawPaintSide(g, f.right, parts)
	k.Label(f.canvas.X, f.canvas.Y+f.canvas.H+10, "Ctrl+Z undo   Ctrl+Y redo   Esc goes back", ui.Small, ui.Plain, ui.TextDim)
}

// drawCanvas draws the face being painted, large, and paints with the
// pointer.
func (s *scene) drawCanvas(g *game, r ui.Rect) {
	k, pt := s.hud, g.guide.painting
	c := pt.canvas
	cell := r.W / float32(c.Size)
	mx, my, down := k.Pointer()
	at := [2]int{int(math.Floor(float64((mx - r.X) / cell))), int(math.Floor(float64((my - r.Y) / cell)))}
	on := r.Has(mx, my)
	at = [2]int{min(max(at[0], 0), c.Size-1), min(max(at[1], 0), c.Size-1)}
	colour := pt.colour
	if pt.tool == brushEraser {
		colour = myblock.White
	}
	switch {
	case down && !pt.held && on:
		pt.held, pt.from, pt.last, pt.asking = true, at, at, ""
		switch pt.tool {
		case brushPencil, brushEraser:
			c.Begin()
			c.Dot(at, at, colour)
		case brushFill:
			c.Fill(at, colour)
		}
	case down && pt.held:
		if pt.tool == brushPencil || pt.tool == brushEraser {
			c.Dot(pt.last, at, colour)
		}
		pt.last = at
	case !down && pt.held:
		pt.held = false
		switch pt.tool {
		case brushPencil, brushEraser:
			c.End()
		case brushLine:
			c.Line(pt.from, pt.last, colour)
		case brushRect:
			c.Rect(pt.from, pt.last, colour)
		}
	}
	face := c.FacePixels()
	if pt.held && (pt.tool == brushLine || pt.tool == brushRect) {
		face = c.Ghost(pt.from, pt.last, colour, pt.tool == brushRect)
	}
	k.Box(ui.Rect{X: r.X - 2, Y: r.Y - 2, W: r.W + 4, H: r.H + 4}, ui.PanelRaised, ui.Border, 2)
	for y := 0; y < c.Size; y++ {
		for x := 0; x < c.Size; x++ {
			// Square pixels, edge to edge: a kit box has round corners.
			rl.DrawRectangleRec(s.screen(ui.Rect{X: r.X + float32(x)*cell, Y: r.Y + float32(y)*cell, W: cell, H: cell}), myblock.Palette[face[y*c.Size+x]])
		}
	}
	if on && !pt.held {
		k.Box(ui.Rect{X: r.X + float32(at[0])*cell, Y: r.Y + float32(at[1])*cell, W: cell, H: cell}, clear, ui.Gold, 2)
	}
	if c.Mirror {
		rl.DrawRectangleRec(s.screen(ui.Rect{X: r.X + r.W/2 - 1, Y: r.Y, W: 2, H: r.H}), ui.Gold)
	}
}

// drawPaintTools draws the middle column: the tools, the stamps, Start
// from, the finish and the size.
func (s *scene) drawPaintTools(g *game, r ui.Rect, parts bool) {
	k, pt := s.hud, g.guide.painting
	c := pt.canvas
	y := r.Y
	label := func(text string) {
		k.Label(r.X, y, text, ui.Small, ui.Strong, ui.TextDim)
		y += paintLabel
	}
	half := (r.W - 8) / 2
	button := func(i int, text string, can, marked bool) bool {
		b := ui.Rect{X: r.X + float32(i%2)*(half+8), Y: y + float32(i/2)*(paintToolH+6), W: half, H: paintToolH}
		return k.ChoiceIf(b, text, ui.Quiet, parts && can, marked)
	}
	label("Tools")
	for t := paintTool(0); t < paintTools; t++ {
		if button(int(t), paintToolNames[t], true, pt.tool == t) {
			pt.tool, pt.asking = t, ""
		}
	}
	if button(5, "Mirror", true, c.Mirror) {
		c.Mirror = !c.Mirror
		pt.acted()
	}
	if button(6, "Undo", c.CanUndo(), false) {
		c.Undo()
		pt.acted()
	}
	if button(7, "Redo", c.CanRedo(), false) {
		c.Redo()
		pt.acted()
	}
	y += 4*(paintToolH+6) + 6

	label("Stamps")
	x := r.X
	for i, name := range myblock.PatternNames {
		if x+k.ChipWidth(name) > r.X+r.W {
			x, y = r.X, y+6*ui.Grid+6
		}
		if k.ChipButton(x, y, name, parts, false) {
			pt.stamp(myblock.Pattern(i))
		}
		x += k.ChipWidth(name) + 6
	}
	y += 6*ui.Grid + 12

	label("Start from")
	for i, b := range paintable() {
		box := ui.Rect{X: r.X + float32(i)*(paintSwatch+2), Y: y, W: paintSwatch, H: paintSwatch}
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
	y += paintSwatch + 12

	label("Look")
	x = r.X
	for i, name := range []string{"Plain", "Speckled", "Outlined"} {
		if k.ChipButton(x, y, name, parts, c.Finish == myblock.Finish(i)) {
			if c.Finish != myblock.Finish(i) {
				c.SetFinish(myblock.Finish(i))
			}
			pt.acted()
		}
		x += k.ChipWidth(name) + 6
	}
	y += 6*ui.Grid + 12

	label("Size")
	x = r.X
	if k.ChipButton(x, y, "16 × 16", parts, c.Size == myblock.Small) && c.Size != myblock.Small {
		if pt.asking == "down" {
			c.Resize(myblock.Small)
			pt.asking = ""
		} else {
			pt.asking = "down"
		}
	}
	x += k.ChipWidth("16 × 16") + 6
	if k.ChipButton(x, y, "32 × 32", parts, c.Size == myblock.Large) {
		c.Resize(myblock.Large)
		pt.acted()
	}
	if pt.asking == "down" {
		k.Label(r.X, y+6*ui.Grid+4, "Click 16 × 16 again. Some detail will go away.", ui.Small, ui.Plain, ui.Text)
	}
}

// drawPaintSide draws the right column: the colours, the turning block,
// the faces and the name.
func (s *scene) drawPaintSide(g *game, r ui.Rect, parts bool) {
	k, pt := s.hud, g.guide.painting
	c := pt.canvas
	y := r.Y
	k.Label(r.X, y, "Colours", ui.Small, ui.Strong, ui.TextDim)
	y += paintLabel
	per, sw := paletteGrid(r.W, len(myblock.Palette))
	for i, col := range myblock.Palette {
		box := ui.Rect{X: r.X + float32(i%per)*(sw+3), Y: y + float32(i/per)*(sw+3), W: sw, H: sw}
		used, over := k.Pressed(box, parts)
		k.Swatch(box, col)
		if byte(i) == pt.colour {
			k.SmallBox(ui.Rect{X: box.X - 2, Y: box.Y - 2, W: box.W + 4, H: box.H + 4}, clear, ui.Gold, ui.SelectWidth)
		} else if over {
			k.SmallBox(box, clear, ui.Text, ui.BorderWidth)
		}
		if used {
			pt.colour = byte(i)
			if pt.tool == brushEraser {
				pt.tool = brushPencil
			}
			pt.acted()
		}
	}
	y += float32((len(myblock.Palette)+per-1)/per)*(sw+3) + 8

	// The block, turning (still with reduced motion): drawn before the
	// frame by preparePreview.
	side := float32(paintPreview)
	box := ui.Rect{X: r.X, Y: y, W: side, H: side}
	k.Box(box, ui.PanelRaised, ui.Border, 1)
	src := rl.NewRectangle(0, 0, paintPreviewPixels, -paintPreviewPixels)
	rl.DrawTexturePro(s.preview.target.Texture, src, s.screen(box), rl.NewVector2(0, 0), 0, rl.White)
	fx := r.X + side + 12
	fy := y
	k.Label(fx, fy, "Faces", ui.Small, ui.Strong, ui.TextDim)
	fy += paintLabel
	if k.ChipButton(fx, fy, "All the same", parts, c.Same) {
		c.SetSame(true)
		pt.acted()
	}
	fy += 6*ui.Grid + 6
	if k.ChipButton(fx, fy, "Different faces", parts, !c.Same) {
		c.SetSame(false)
		pt.acted()
	}
	fy += 6*ui.Grid + 6
	if !c.Same {
		x := fx
		for f, name := range []string{"Top", "Side", "Bottom"} {
			if k.ChipButton(x, fy, name, parts, c.Face == f) {
				c.Face = f
				pt.acted()
			}
			x += k.ChipWidth(name) + 4
		}
	}
	y += side + paintLabel + 14
	beforeName, wasTyping := pt.name.Text, pt.name.Typing()
	k.Field(ui.Rect{X: r.X, Y: y, W: r.W, H: 36}, &pt.name)
	if !parts {
		pt.name.Stop()
	} else if pt.name.Text != beforeName || !wasTyping && pt.name.Typing() {
		pt.acted()
	}
}

// screen gives a design-unit box in screen pixels, for drawing a texture.
func (s *scene) screen(r ui.Rect) rl.Rectangle {
	sc := s.hud.Scale()
	return rl.NewRectangle(r.X*sc, r.Y*sc, r.W*sc, r.H*sc)
}

// The turning block beside the canvas.
const (
	paintPreview       = 112 // its side, in design units
	paintPreviewPixels = 224 // its texture's side
)

// blockPreview is the textures of the painter's turning block: the
// block's three faces side by side, and the picture of the block.
type blockPreview struct {
	faces  rl.Texture2D
	target rl.RenderTexture2D
	drawn  []byte // the faces the texture has, to paint again on a change
	turn   float64
}

// preparePreview draws the painter's block into its texture, before the
// frame: it turns slowly, and not with reduced motion.
func (s *scene) preparePreview(g *game, dt float64) {
	pt := g.guide.painting
	if pt == nil || !g.at.menu {
		return
	}
	pv := &s.preview
	if pv.target.ID == 0 {
		pv.target = rl.LoadRenderTexture(paintPreviewPixels, paintPreviewPixels)
		img := rl.GenImageColor(3*myblock.TileSize, myblock.TileSize, rl.White)
		pv.faces = rl.LoadTextureFromImage(img)
		rl.UnloadImage(img)
		rl.SetTextureFilter(pv.faces, rl.FilterPoint)
	}
	faces := image.NewRGBA(image.Rect(0, 0, 3*myblock.TileSize, myblock.TileSize))
	for f := 0; f < 3; f++ {
		px := pt.canvas.Tile(world.Face(f))
		for y := 0; y < myblock.TileSize; y++ {
			copy(faces.Pix[faces.PixOffset(f*myblock.TileSize, y):], px[y*myblock.TileSize*4:(y+1)*myblock.TileSize*4])
		}
	}
	if !bytes.Equal(faces.Pix, pv.drawn) {
		rl.UpdateTexture(pv.faces, faces)
		pv.drawn = faces.Pix
	}
	if !g.settings.ReducedMotion {
		pv.turn += dt * 0.6
	}
	a := pv.turn + math.Pi/4
	cam := rl.Camera3D{
		Position:   rl.NewVector3(float32(3*math.Sin(a)), 2.2, float32(3*math.Cos(a))),
		Target:     rl.NewVector3(0, 0, 0),
		Up:         rl.NewVector3(0, 1, 0),
		Fovy:       32,
		Projection: rl.CameraPerspective,
	}
	rl.BeginTextureMode(pv.target)
	rl.ClearBackground(ui.PanelRaised)
	rl.BeginMode3D(cam)
	drawPreviewCube(pv.faces)
	rl.EndMode3D()
	rl.EndTextureMode()
}

// drawPreviewCube draws a cube of side 1 at the origin, each face from
// its third of the faces texture (top, side, bottom), lit by direction.
func drawPreviewCube(tex rl.Texture2D) {
	type quad struct {
		corners [4][3]float32
		face    int
		light   uint8
	}
	const h = 0.5
	quads := []quad{
		{[4][3]float32{{-h, h, -h}, {-h, h, h}, {h, h, h}, {h, h, -h}}, 0, 255},     // top
		{[4][3]float32{{-h, h, h}, {-h, -h, h}, {h, -h, h}, {h, h, h}}, 1, 220},     // +Z
		{[4][3]float32{{h, h, -h}, {h, -h, -h}, {-h, -h, -h}, {-h, h, -h}}, 1, 200}, // -Z
		{[4][3]float32{{h, h, h}, {h, -h, h}, {h, -h, -h}, {h, h, -h}}, 1, 180},     // +X
		{[4][3]float32{{-h, h, -h}, {-h, -h, -h}, {-h, -h, h}, {-h, h, h}}, 1, 170}, // -X
		{[4][3]float32{{-h, -h, h}, {-h, -h, -h}, {h, -h, -h}, {h, -h, h}}, 2, 140}, // bottom
	}
	uv := [4][2]float32{{0, 0}, {0, 1}, {1, 1}, {1, 0}}
	rl.SetTexture(tex.ID)
	rl.Begin(rl.Quads)
	for _, q := range quads {
		rl.Color4ub(q.light, q.light, q.light, 255)
		for i, c := range q.corners {
			rl.TexCoord2f((float32(q.face)+uv[i][0])/3, uv[i][1])
			rl.Vertex3f(c[0], c[1], c[2])
		}
	}
	rl.End()
	rl.SetTexture(0)
}

// drawMyBlocks draws the Guide's My Blocks page below its words: the
// player's 100 slots, each its block's side, and what can be done with the
// chosen one.
func (s *scene) drawMyBlocks(g *game, x, y, wide float32) {
	k := s.hud
	const cell, gap = 26, 3
	for slot := 0; slot < world.CustomSlots; slot++ {
		box := ui.Rect{X: x + float32(slot%10)*(cell+gap), Y: y + float32(slot/10)*(cell+gap), W: cell, H: cell}
		used, over := k.Pressed(box, true)
		id, b := g.mine(slot)
		if b != nil {
			rl.DrawTexturePro(s.atlas, tileSource(id), s.screen(box), rl.NewVector2(0, 0), 0, rl.White)
			if over {
				k.ShowTooltip(box, b.Name, "")
			}
		} else {
			k.SmallBox(box, ui.PanelRaised, ui.Border, ui.BorderWidth)
		}
		if slot == g.myPage.chosen {
			k.SmallBox(ui.Rect{X: box.X - 2, Y: box.Y - 2, W: box.W + 4, H: box.H + 4}, clear, ui.Gold, ui.SelectWidth)
		} else if over {
			k.SmallBox(box, clear, ui.Text, ui.BorderWidth)
		}
		if used {
			if slot == g.myPage.chosen {
				g.openPainter(slot) // a second click paints it
			}
			g.myPage.chosen, g.myPage.asking = slot, false
		}
	}
	bx := x + 10*(cell+gap) + 16
	bw := min(180, x+wide-bx)
	_, chosen := g.mine(g.myPage.chosen)
	name := "Empty"
	if chosen != nil {
		name = chosen.Name
	}
	k.Label(bx, y, fmt.Sprintf("Block %d", g.myPage.chosen+1), ui.Small, ui.Strong, ui.TextDim)
	k.Label(bx, y+22, fitText(k, name, bw), ui.Body, ui.Strong, ui.Text)
	by := y + 56
	paint := "Paint it"
	if chosen == nil {
		paint = "Paint a block"
	}
	if k.Button(ui.Rect{X: bx, Y: by, W: bw, H: ui.ButtonHeight}, paint, ui.Primary, true) {
		g.openPainter(g.myPage.chosen)
		return
	}
	by += ui.ButtonHeight + barGap
	item := proto.BarSlot{Kind: proto.BarMyBlock, Index: g.myPage.chosen}
	put := "Put on bar"
	if chosen != nil && g.onBar(item) >= 0 {
		put = "On your bar"
	}
	if k.Button(ui.Rect{X: bx, Y: by, W: bw, H: ui.ButtonHeight}, put, ui.Quiet, chosen != nil && g.onBar(item) < 0) {
		i := g.offerToBar(item)
		g.say(fmt.Sprintf("Put %s on your bar: slot %d", chosen.Name, i+1))
	}
	by += ui.ButtonHeight + barGap
	if k.Button(ui.Rect{X: bx, Y: by, W: bw, H: ui.ButtonHeight}, "Make a copy", ui.Quiet, chosen != nil) {
		g.copyToNew(g.myPage.chosen)
		return
	}
	by += ui.ButtonHeight + barGap
	forget, kind := "Forget", ui.Quiet
	if g.myPage.asking {
		forget, kind = "Forget it", ui.Destructive
	}
	if g.myPage.asking && chosen != nil {
		// Design's question (#297): placed copies turn blank. Whether one is
		// placed is the server's to know, so it is always said.
		qy := by + ui.ButtonHeight + barGap
		for i, line := range forgetQuestionLines(chosen.Name, bw, func(text string) float32 {
			return k.Measure(text, ui.Small, ui.Plain)
		}) {
			k.Label(bx, qy+float32(i)*float32(ui.Small)*1.35, line, ui.Small, ui.Plain, ui.Text)
		}
	}
	if k.Button(ui.Rect{X: bx, Y: by, W: bw, H: ui.ButtonHeight}, forget, kind, chosen != nil) {
		if g.myPage.asking {
			g.tell(proto.ForgetBlock{Slot: g.myPage.chosen})
			g.myPage.asking = false
		} else {
			g.myPage.asking = true
		}
	}
}

// keys are the painter's: Ctrl+Z undoes and Ctrl+Y redoes.
func (pt *painter) keys(ctrl, z, y bool) {
	if pt.held {
		return // finish the canvas gesture before its whole step can be undone
	}
	switch {
	case ctrl && z:
		pt.canvas.Undo()
		pt.acted()
	case ctrl && y:
		pt.canvas.Redo()
		pt.acted()
	}
}

// forgetQuestion is what Forget asks on its first click.
func forgetQuestion(name string) string {
	return "Forget " + name + "? Blocks already placed in the world will turn blank."
}

// forgetQuestionLines wraps the question, including names whose single word
// is wider than the question's column. ui.Wrap otherwise leaves such a word
// wider than its line.
func forgetQuestionLines(name string, width float32, measure func(string) float32) []string {
	lines := ui.Wrap(forgetQuestion(name), width, measure)
	out := make([]string, 0, len(lines))
	for _, line := range lines {
		for measure(line) > width {
			runes := []rune(line)
			cut := len(runes) - 1
			for cut > 1 && measure(string(runes[:cut])) > width {
				cut--
			}
			if cut < 1 || measure(string(runes[:cut])) > width {
				break // even one glyph does not fit; it cannot be split further
			}
			out = append(out, string(runes[:cut]))
			line = string(runes[cut:])
		}
		out = append(out, line)
	}
	return out
}

// paintable gives the built-in blocks a painted block may start from: the
// plain whole blocks, not the lights (#400).
func paintable() []world.BlockID {
	var out []world.BlockID
	for _, b := range build.Palette {
		if b.Shape() == nil && !b.Glows() {
			out = append(out, b)
		}
	}
	return out
}
