package main

import (
	"bytes"
	"image"
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/myblock"
	"github.com/TysonLabs/emberkeep/internal/turntable"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// The painter's stage (#537): the block on a lit pedestal. The left button
// uses the tool, the right one turns the view and the wheel comes nearer.
// The rules are here without a window, so that they can be tested.

// stageInput is the mouse in one frame, in design units. live false means
// that the game has no mouse now: its window is not the one in front.
type stageInput struct {
	x, y        float32
	left, right bool
	wheel       float32
	live        bool
}

// stageView is a turntable on the screen and the drag that turns it.
type stageView struct {
	table   *turntable.Table
	turning bool // the right button went down on the stage and is still down
	right   bool // it was down in the last frame
	x, y    float32
}

// stageTurn is how far a design unit of a drag turns the view, in radians.
const stageTurn = 0.009

// use turns and zooms the view with the mouse over the stage r. can false
// lets nothing new begin. It reports whether the player turned, began turning or zoomed.
func (v *stageView) use(in stageInput, r ui.Rect, can bool) (moved bool) {
	pressed := in.right && !v.right
	v.right = in.right
	if !in.live || !in.right || !can {
		v.turning = false
	}
	if !in.live || !can {
		return false
	}
	over := r.Has(in.x, in.y)
	switch {
	case v.turning && (in.x != v.x || in.y != v.y):
		v.table.Orbit(float64(v.x-in.x)*stageTurn, float64(in.y-v.y)*stageTurn)
		moved = true
	case pressed && over:
		v.turning, moved = true, true
	}
	v.x, v.y = in.x, in.y
	if over && in.wheel != 0 {
		v.table.Zoom(float64(in.wheel))
		moved = true
	}
	return moved
}

// ray gives the line of sight through a point of the screen.
func (v *stageView) ray(x, y float32, r ui.Rect) turntable.Ray {
	return v.table.Ray(float64(x-r.X), float64(y-r.Y), float64(r.W), float64(r.H))
}

// studioPointer is what the mouse is doing in the painter.
type studioPointer struct {
	stage stageView
	flat  bool // the flat picture of the chosen face shows, not the block

	held   bool           // the left button went down on the stage and is still down
	doing  paintTool      // the tool it began with; paintTools when it does nothing more
	down   bool           // the left button was down in the last frame
	area   ui.Rect        // the stage in the last frame of a press
	x, y   float32        // the pointer in the last frame of a press
	side   turntable.Face // the side of the cube where the press began
	from   [2]int         // the pixel where it began
	last   [2]int         // and the pixel it is on: a line's ends
	within bool           // the pointer is on a pixel now; under says which
	under  turntable.Spot
}

// flatSpot gives where the pointer is on the flat picture, held to its
// edges, and whether it is on it.
func (pt *painter) flatSpot(in stageInput, r ui.Rect) (turntable.Spot, bool) {
	c := flatCanvas(r)
	u, v := float64((in.x-c.X)/c.W), float64((in.y-c.Y)/c.H)
	side := [3]turntable.Face{turntable.Up, turntable.South, turntable.Down}[pt.canvas.Face]
	return turntable.Spot{Face: side, U: min(max(u, 0), 1), V: min(max(v, 0), 1)}, c.Has(in.x, in.y)
}

// flatCanvas is the flat picture in the stage: the largest square under the
// stage's line of words.
func flatCanvas(r ui.Rect) ui.Rect {
	const words, edge = 32, 8
	side := min(r.W-2*edge, r.H-words-edge)
	return ui.Rect{X: r.X + (r.W-side)/2, Y: r.Y + words + (r.H-words-edge-side)/2, W: side, H: side}
}

// choose makes the side of the cube the one that is painted.
func (pt *painter) choose(f turntable.Face) {
	if !pt.canvas.Same {
		pt.canvas.Face = int(f.Picture())
	}
}

// ink is the colour a tool lays: the eraser's is white.
func (pt *painter) ink() byte {
	if pt.tool == brushEraser {
		return myblock.White
	}
	return pt.colour
}

// pointer takes one frame of the mouse over the stage r: it turns the view,
// or uses the tool. A press that begins off the block does nothing, and a
// stroke is one step however many sides it crosses.
func (pt *painter) pointer(in stageInput, r ui.Rect) {
	pt.within = false
	pressed := in.left && !pt.down
	pt.down = in.left
	if pt.stage.use(in, r, !pt.held && !pt.flat) {
		pt.acted()
	}
	if !in.live {
		pt.letGo()
		return
	}
	spot, on := pt.flatSpot(in, r)
	if !pt.flat {
		spot, on = pt.stage.ray(in.x, in.y, r).Cube()
		on = on && r.Has(in.x, in.y)
	}
	if on && !pt.stage.turning {
		pt.within, pt.under = true, spot
	}
	switch {
	case pt.held:
		// The last movement and the release can arrive in the same frame.
		if in.left || in.x != pt.x || in.y != pt.y {
			pt.drag(in, r, spot, on)
		}
		if !in.left {
			pt.land()
		}
	case pressed && r.Has(in.x, in.y) && !pt.stage.turning:
		pt.held, pt.doing = true, paintTools
		pt.acted()
		if on {
			pt.press(spot)
		}
	}
	pt.area, pt.x, pt.y = r, in.x, in.y
}

// press begins using the tool on a pixel.
func (pt *painter) press(spot turntable.Spot) {
	c := pt.canvas
	pt.choose(spot.Face)
	at := spot.Cell(c.Size)
	pt.doing, pt.side, pt.from, pt.last = pt.tool, spot.Face, at, at
	switch pt.tool {
	case brushPencil, brushEraser:
		c.Begin()
		c.Dot(at, at, pt.ink())
	case brushFill:
		c.Fill(at, pt.ink())
	case brushPick:
		pt.colour = c.At(at[0], at[1])
	}
}

// clipStage keeps only the visible part of a segment. At close zoom the
// block can extend behind the buttons outside the stage.
func clipStage(r ui.Rect, x0, y0, x1, y1 float32) (float32, float32, float32, float32, bool) {
	lo, hi := float32(0), float32(1)
	clip := func(a, d, start, end float32) bool {
		if d == 0 {
			return start <= a && a < end
		}
		t0, t1 := (start-a)/d, (end-a)/d
		lo = max(lo, min(t0, t1))
		hi = min(hi, max(t0, t1))
		return lo <= hi
	}
	dx, dy := x1-x0, y1-y0
	if !clip(x0, dx, r.X, r.X+r.W) || !clip(y0, dy, r.Y, r.Y+r.H) {
		return 0, 0, 0, 0, false
	}
	return x0 + lo*dx, y0 + lo*dy, x0 + hi*dx, y0 + hi*dy, true
}

// drag goes on with a press. The brush paints every side it crosses, and
// stops off the block; a line and a rectangle stay on their side.
func (pt *painter) drag(in stageInput, r ui.Rect, spot turntable.Spot, on bool) {
	c := pt.canvas
	switch pt.doing {
	case brushPencil, brushEraser:
		if pt.flat {
			at := spot.Cell(c.Size)
			c.Dot(pt.last, at, pt.ink())
			pt.last = at
			return
		}
		x, y := pt.x, pt.y
		if pt.area != r { // the window changed size
			x, y = in.x, in.y
		}
		x0, y0, x1, y1, visible := clipStage(r, x, y, in.x, in.y)
		if !visible {
			return
		}
		for _, s := range turntable.Across(pt.stage.ray(x0, y0, r), pt.stage.ray(x1, y1, r)) {
			pt.choose(s.To.Face)
			c.Dot(s.From.Cell(c.Size), s.To.Cell(c.Size), pt.ink())
		}
	case brushLine, brushRect:
		if !pt.flat {
			spot, on = pt.stage.ray(in.x, in.y, r).Side(pt.side)
			if !on {
				return
			}
		}
		pt.last = spot.Cell(c.Size)
	case brushPick:
		if on {
			pt.choose(spot.Face)
			at := spot.Cell(c.Size)
			pt.colour = c.At(at[0], at[1])
		}
	}
}

// land ends a press as the player ends it, with the button let go.
func (pt *painter) land() {
	switch pt.doing {
	case brushLine:
		pt.canvas.Line(pt.from, pt.last, pt.ink())
	case brushRect:
		pt.canvas.Rect(pt.from, pt.last, pt.ink())
	case brushPick:
		pt.tool = brushPencil // the colour is for painting with
	}
	pt.letGo()
}

// letGo ends a press that something else cut short: another window, a menu,
// a fight. What a brush has painted stays, as one step; a line that was not
// let go yet is not drawn.
func (pt *painter) letGo() {
	if pt.held && (pt.doing == brushPencil || pt.doing == brushEraser) {
		pt.canvas.End()
	}
	pt.held, pt.stage.turning, pt.within = false, false, false
}

// showFace chooses what a button of the right panel paints, and turns the
// block so that the player sees it: 0 top, 1 the sides, 2 the bottom.
func (pt *painter) showFace(face int) {
	pt.canvas.SetSame(false)
	pt.canvas.Face = face
	pt.stage.table.Look([3]turntable.View{turntable.Top, turntable.Front, turntable.Under}[face])
	pt.acted()
}

// shown is the block as it shows: with the line or the rectangle that the
// pointer is drawing.
func (pt *painter) shown() myblock.Block {
	b := pt.canvas.Block
	if pt.held && (pt.doing == brushLine || pt.doing == brushRect) {
		n := b.Size * b.Size
		b.Pixels = bytes.Clone(b.Pixels)
		copy(b.Pixels[pt.canvas.Face*n:], pt.canvas.Ghost(pt.from, pt.last, pt.ink(), pt.doing == brushRect))
	}
	return b
}

// blockPreview is the textures of the painter's stage: the block's three
// pictures side by side, and the stage drawn with them.
type blockPreview struct {
	faces  rl.Texture2D
	target rl.RenderTexture2D
	drawn  []byte // the pictures the texture has, to paint again on a change
}

// stageSharp is how many pixels the stage is drawn with for one of the
// screen, each way: a render texture has no smooth edges of its own.
// stageMost is the most across.
const (
	stageSharp = 2
	stageMost  = 3000
)

// preparePreview draws the painter's block on its pedestal into a texture,
// before the frame.
func (s *scene) preparePreview(g *game, dt float64) {
	pt := g.guide.painting
	if pt == nil || !g.at.menu {
		return
	}
	if !pt.held {
		pt.stage.table.Step(dt, g.settings.ReducedMotion) // the block stands still under a stroke
	}
	if pt.flat {
		return
	}
	pv := &s.preview
	if pv.faces.ID == 0 {
		img := rl.GenImageColor(3*myblock.TileSize, myblock.TileSize, rl.White)
		pv.faces = rl.LoadTextureFromImage(img)
		rl.UnloadImage(img)
		rl.SetTextureFilter(pv.faces, rl.FilterPoint)
	}
	r := s.screen(studioLayout(paneRect(s.hud.W(), s.hud.H())).stage)
	sharp := min(stageSharp, stageMost/r.Width)
	w, h := int32(r.Width*sharp), int32(r.Height*sharp)
	if w <= 0 || h <= 0 {
		return // the window is hidden
	}
	if pv.target.ID == 0 || pv.target.Texture.Width != w || pv.target.Texture.Height != h {
		if pv.target.ID != 0 {
			rl.UnloadRenderTexture(pv.target)
		}
		pv.target = rl.LoadRenderTexture(w, h)
		rl.SetTextureFilter(pv.target.Texture, rl.FilterBilinear)
	}
	faces := image.NewRGBA(image.Rect(0, 0, 3*myblock.TileSize, myblock.TileSize))
	shown := pt.shown()
	for f := 0; f < 3; f++ {
		px := shown.Tile(world.Face(f))
		for y := 0; y < myblock.TileSize; y++ {
			copy(faces.Pix[faces.PixOffset(f*myblock.TileSize, y):], px[y*myblock.TileSize*4:(y+1)*myblock.TileSize*4])
		}
	}
	if !bytes.Equal(faces.Pix, pv.drawn) {
		rl.UpdateTexture(pv.faces, faces)
		pv.drawn = faces.Pix
	}
	eye, up := pt.stage.table.Camera()
	cam := rl.Camera3D{Position: vec3(eye), Up: vec3(up), Fovy: turntable.Lens * 180 / math.Pi, Projection: rl.CameraPerspective}
	rl.BeginTextureMode(pv.target)
	rl.ClearBackground(ui.Slate.Well)
	rl.DrawCircleGradient(rl.NewVector2(float32(w)/2, float32(h)*0.45), float32(h)*0.75, rl.NewColor(0x4A, 0x42, 0x3A, 0xFF), ui.Slate.Well)
	rl.BeginMode3D(cam)
	drawPedestal()
	drawStageCube(pv.faces, pt.stage.table)
	rl.EndMode3D()
	rl.EndTextureMode()
}

func vec3(v turntable.Vec) rl.Vector3 {
	return rl.NewVector3(float32(v[0]), float32(v[1]), float32(v[2]))
}

// drawPedestal draws the round stone under the block: a warm light falls on
// its top, darker close to the block.
func drawPedestal() {
	const parts, rings = 64, 14
	stone := func(light, warm float64) {
		rl.Color4ub(uint8(150*light), uint8((132+10*warm)*light), uint8((112+24*warm)*light), 255)
	}
	at := func(i int, radius, y float64) {
		sin, cos := math.Sincos(2 * math.Pi * float64(i) / parts)
		rl.Vertex3f(float32(sin*radius), float32(y), float32(cos*radius))
	}
	rl.SetTexture(0)
	rl.Begin(rl.Triangles)
	top := func(i int, radius, wide, y float64) {
		sin, cos := math.Sincos(2 * math.Pi * float64(i) / parts)
		off := math.Max(math.Max(math.Abs(sin), math.Abs(cos))*radius-0.5, 0) // from the block
		stone(0.5+0.5*math.Min(off/0.3, 1)*(1.1-0.3*radius/wide), 0)
		at(i, radius, y)
	}
	disc := func(from, wide, y float64) {
		for n := 0; n < rings; n++ {
			in, out := from+(wide-from)*float64(n)/rings, from+(wide-from)*float64(n+1)/rings
			for i := 0; i < parts; i++ {
				top(i, in, wide, y)
				top(i, out, wide, y)
				top(i+1, out, wide, y)
				top(i, in, wide, y)
				top(i+1, out, wide, y)
				top(i+1, in, wide, y)
			}
		}
	}
	band := func(radius, high, low float64) {
		light := func(i int) { stone(0.42+0.16*math.Cos(2*math.Pi*float64(i)/parts-0.5), 1) }
		for i := 0; i < parts; i++ {
			for _, c := range [][2]float64{{0, high}, {0, low}, {1, low}, {0, high}, {1, low}, {1, high}} {
				light(i + int(c[0]))
				at(i+int(c[0]), radius, c[1])
			}
		}
	}
	const y = -0.503 // the block's foot is at -0.5
	disc(0, 0.98, y)
	band(0.98, y, y-0.1)
	disc(0.98, 1.12, y-0.1)
	band(1.12, y-0.1, y-0.26)
	rl.End()
}

// drawStageCube draws the block as its table holds it, each side with its
// picture, lit from above.
func drawStageCube(tex rl.Texture2D, table *turntable.Table) {
	rl.SetTexture(tex.ID)
	rl.Begin(rl.Quads)
	for f := turntable.Face(0); f < turntable.Faces; f++ {
		out := table.Direction(f.Out())
		light := uint8(200 + 55*math.Max(out[1], 0) - 60*math.Max(-out[1], 0) + 18*out[2] + 8*out[0])
		rl.Color4ub(light, light, light, 255)
		for _, c := range [][2]float64{{0, 0}, {0, 1}, {1, 1}, {1, 0}} {
			// A hair inside the picture, so its neighbour does not show.
			rl.TexCoord2f((float32(f.Picture())+float32(0.001+0.998*c[0]))/3, float32(0.001+0.998*c[1]))
			p := table.Turned(f.At(c[0], c[1]))
			rl.Vertex3f(float32(p[0]), float32(p[1]), float32(p[2]))
		}
	}
	rl.End()
	rl.SetTexture(0)
}

// drawStage draws the stage and takes the mouse on it.
func (s *scene) drawStage(g *game, r ui.Rect) {
	k, pt := s.hud, g.guide.painting
	mx, my, down := k.Pointer()
	pt.pointer(stageInput{
		x: mx, y: my, left: down,
		right: rl.IsMouseButtonDown(rl.MouseButtonRight),
		wheel: rl.GetMouseWheelMove(),
		live:  rl.IsWindowFocused(),
	}, r)
	if pt.flat {
		s.drawFlat(pt, r)
		return
	}
	tex := s.preview.target.Texture
	src := rl.NewRectangle(0, 0, float32(tex.Width), -float32(tex.Height))
	rl.DrawTexturePro(tex, src, s.screen(r), rl.NewVector2(0, 0), 0, rl.White)
	k.SmallBox(r, clear, ui.Border, ui.BorderWidth)
	if !pt.within {
		return
	}
	// The pixel under the pointer, and with Mirror the middle of its side.
	n := float64(pt.canvas.Size)
	at := pt.under.Cell(pt.canvas.Size)
	u, v := float64(at[0])/n, float64(at[1])/n
	line := func(points ...[2]float64) {
		for i := 1; i < len(points); i++ {
			var ends [2]rl.Vector2
			for e, p := range points[i-1 : i+1] {
				x, y := pt.stage.table.Point(pt.under.Face.At(p[0], p[1]), float64(r.W), float64(r.H))
				ends[e] = rl.NewVector2(r.X+float32(x), r.Y+float32(y))
			}
			if x0, y0, x1, y1, ok := clipStage(r, ends[0].X, ends[0].Y, ends[1].X, ends[1].Y); ok {
				sc := k.Scale()
				rl.DrawLineEx(rl.NewVector2(x0*sc, y0*sc), rl.NewVector2(x1*sc, y1*sc), 2*sc, ui.Gold)
			}
		}
	}
	if pt.canvas.Mirror {
		line([2]float64{0.5, 0}, [2]float64{0.5, 1})
	}
	line([2]float64{u, v}, [2]float64{u + 1/n, v}, [2]float64{u + 1/n, v + 1/n}, [2]float64{u, v + 1/n}, [2]float64{u, v})
}

// drawFlat draws the picture of the chosen face, flat and large.
func (s *scene) drawFlat(pt *painter, r ui.Rect) {
	k, size := s.hud, pt.canvas.Size
	k.SmallBox(r, ui.Slate.Well, ui.Border, ui.BorderWidth)
	c := flatCanvas(r)
	cell := c.W / float32(size)
	b := pt.shown()
	face := b.Pixels[pt.canvas.Face*size*size:]
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			// Square pixels, edge to edge: a kit box has round corners.
			rl.DrawRectangleRec(s.screen(ui.Rect{X: c.X + float32(x)*cell, Y: c.Y + float32(y)*cell, W: cell, H: cell}), myblock.Palette[face[y*size+x]])
		}
	}
	if pt.canvas.Mirror {
		rl.DrawRectangleRec(s.screen(ui.Rect{X: c.X + c.W/2 - 1, Y: c.Y, W: 2, H: c.H}), ui.Gold)
	}
	if pt.within {
		at := pt.under.Cell(size)
		rl.DrawRectangleLinesEx(s.screen(ui.Rect{X: c.X + float32(at[0])*cell, Y: c.Y + float32(at[1])*cell, W: cell, H: cell}), 2*k.Scale(), ui.Gold)
	}
}
