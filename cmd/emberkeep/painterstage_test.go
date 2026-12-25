package main

import (
	"bytes"
	"testing"

	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/myblock"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/turntable"
)

// hand moves the mouse over the painter's stage in a test.
type hand struct {
	pt *painter
	in stageInput
	r  ui.Rect
}

func painting(t *testing.T) (*game, *painter, *hand) {
	t.Helper()
	g := &game{}
	g.at.menu = true
	g.openPainter(0)
	pt := g.guide.painting
	h := &hand{pt: pt, r: ui.Rect{X: 250, Y: 100, W: 460, H: 380}}
	h.in.live = true
	return g, pt, h
}

func (h *hand) frame() { h.pt.pointer(h.in, h.r) }

// spot moves the mouse to a place on a side of the block.
func (h *hand) spot(f turntable.Face, u, v float64) {
	x, y := h.pt.stage.table.Point(f.At(u, v), float64(h.r.W), float64(h.r.H))
	h.in.x, h.in.y = h.r.X+float32(x), h.r.Y+float32(y)
}

func (h *hand) press(f turntable.Face, u, v float64) {
	h.spot(f, u, v)
	h.frame()
	h.in.left = true
	h.frame()
}

func (h *hand) release() { h.in.left = false; h.frame() }

func count(pixels []byte, colour byte) int { return bytes.Count(pixels, []byte{colour}) }

func (h *hand) eye() turntable.Vec { eye, _ := h.pt.stage.table.Camera(); return eye }

func TestLeftDragPaintsAndRightDragTurns(t *testing.T) {
	_, pt, h := painting(t)
	eye := h.eye()
	h.press(turntable.South, 0.1, 0.5)
	h.spot(turntable.South, 0.9, 0.5)
	h.frame()
	h.release()
	if n := count(pt.canvas.Pixels, myblock.Red); n < 12 {
		t.Errorf("a stroke along the front coloured %d pixels", n)
	}
	if h.eye() != eye {
		t.Error("a left drag turned the view")
	}
	before := bytes.Clone(pt.canvas.Pixels)
	h.spot(turntable.South, 0.5, 0.8)
	h.in.right = true
	h.frame()
	h.in.x, h.in.y = h.in.x+60, h.in.y+20
	h.frame()
	if h.eye() == eye || !pt.stage.turning {
		t.Error("a right drag did not turn the view")
	}
	h.in.x = h.r.X - 200 // the drag goes on past the stage
	eye = h.eye()
	h.frame()
	if h.eye() == eye {
		t.Error("the drag stopped at the stage's edge")
	}
	h.in.right = false
	h.frame()
	eye = h.eye()
	h.in.x += 50
	h.frame()
	if h.eye() != eye || pt.stage.turning {
		t.Error("the view turns with no button down")
	}
	if !bytes.Equal(before, pt.canvas.Pixels) {
		t.Error("a right drag painted")
	}
}

func TestTheWheelZoomsOnlyOnTheStage(t *testing.T) {
	_, pt, h := painting(t)
	h.spot(turntable.South, 0.5, 0.5)
	h.in.wheel = 0.4 // part of a notch, as a trackpad gives
	eye := h.eye()
	h.frame()
	if h.eye() == eye {
		t.Error("the wheel did not zoom")
	}
	eye = h.eye()
	h.in.x = h.r.X + h.r.W + 20
	h.frame()
	if h.eye() != eye {
		t.Error("the wheel zoomed with the mouse on the colours")
	}
	h.in.left = true // and not under a stroke
	h.spot(turntable.South, 0.5, 0.5)
	h.in.wheel = 0
	h.frame()
	h.in.wheel, h.in.right = 1, true
	h.frame()
	if h.eye() != eye || pt.stage.turning {
		t.Error("the view moved under a stroke")
	}
}

// A stroke over an edge paints both pictures with no gap, and one Undo
// takes it all back.
func TestAStrokeOverAnEdgeIsOneStep(t *testing.T) {
	for _, size := range []int{myblock.Small, myblock.Large} {
		_, pt, h := painting(t)
		pt.canvas.Resize(size)
		pt.canvas.SetSame(false)
		clean := bytes.Clone(pt.canvas.Pixels)
		h.press(turntable.Up, 0.5, 0.5)
		h.spot(turntable.South, 0.5, 0.5) // in one frame
		h.frame()
		h.release()
		n := size * size
		top, side, bottom := pt.canvas.Pixels[:n], pt.canvas.Pixels[n:2*n], pt.canvas.Pixels[2*n:]
		if count(top[n-size:], myblock.Red) == 0 || count(side[:size], myblock.Red) == 0 {
			t.Errorf("%d: the stroke has a gap at the edge", size)
		}
		if count(top, myblock.Red) < size/2 || count(side, myblock.Red) < size/2 || count(bottom, myblock.Red) != 0 {
			t.Errorf("%d: coloured %d on top, %d on the sides, %d below", size, count(top, myblock.Red), count(side, myblock.Red), count(bottom, myblock.Red))
		}
		if pt.canvas.Face != 1 {
			t.Errorf("the chosen face is %d, want the side the stroke ended on", pt.canvas.Face)
		}
		pt.canvas.Undo()
		if !bytes.Equal(pt.canvas.Pixels, clean) {
			t.Error("one Undo did not take back the whole stroke")
		}
	}
}

func TestAStrokeOffTheBlockStopsAndComesBack(t *testing.T) {
	_, pt, h := painting(t)
	h.press(turntable.South, 0.2, 0.2)
	h.in.x, h.in.y = h.r.X+2, h.r.Y+h.r.H-2 // off the block, over the edge
	h.frame()
	n := count(pt.canvas.Pixels, myblock.Red)
	h.in.x, h.in.y = h.r.X-200, h.r.Y+h.r.H+60 // past the stage, over the buttons
	h.frame()
	if got := count(pt.canvas.Pixels, myblock.Red); got != n {
		t.Errorf("off the block it coloured %d more", got-n)
	}
	h.in.x, h.in.y = h.r.X+2, h.r.Y+h.r.H-2
	h.frame()
	h.spot(turntable.South, 0.8, 0.9)
	h.frame()
	if pt.canvas.At(12, 14) != myblock.Red || pt.partsEnabled() {
		t.Error("the stroke did not go on when it came back")
	}
	h.release()
	pt.canvas.Undo()
	if count(pt.canvas.Pixels, myblock.Red) != 0 || pt.canvas.CanUndo() {
		t.Error("it is not one step")
	}
}

func TestAPressOffTheBlockNeverPaints(t *testing.T) {
	_, pt, h := painting(t)
	h.in.x, h.in.y, h.in.left = h.r.X+3, h.r.Y+3, true
	h.frame()
	h.spot(turntable.South, 0.5, 0.5)
	h.frame()
	h.release()
	h.in.x, h.in.left = h.r.X-50, true // on the rail, then onto the block
	h.frame()
	h.spot(turntable.South, 0.5, 0.5)
	h.frame()
	if pt.held || pt.canvas.CanUndo() {
		t.Error("a press off the block painted")
	}
}

// The line stays on its side when the drag goes over the edge, shows before
// it is let go, and is one step.
func TestALineStaysOnItsSide(t *testing.T) {
	_, pt, h := painting(t)
	pt.canvas.SetSame(false)
	pt.tool = brushLine
	h.press(turntable.South, 0.03, 0.5)
	h.spot(turntable.East, 0.9, 0.5)
	h.frame()
	n := 16 * 16
	if s := pt.shown(); count(s.Pixels[n:2*n], myblock.Red) < 16 || count(pt.canvas.Pixels, myblock.Red) != 0 {
		t.Error("the line does not show before it is let go, or is painted already")
	}
	h.release()
	if got := count(pt.canvas.Pixels[n:2*n], myblock.Red); got < 16 || count(pt.canvas.Pixels, myblock.Red) != got {
		t.Errorf("the line coloured %d on the sides, %d in all", got, count(pt.canvas.Pixels, myblock.Red))
	}
	pt.canvas.Undo()
	if count(pt.canvas.Pixels, myblock.Red) != 0 {
		t.Error("the line is not one step")
	}
}

func TestTheEyedropperTakesTheColourAndGivesTheBrush(t *testing.T) {
	_, pt, h := painting(t)
	pt.canvas.SetSame(false)
	pt.canvas.Face = 0
	pt.canvas.Fill([2]int{0, 0}, myblock.Orange)
	pt.canvas.Face = 1
	pt.useRail(railPick)
	h.press(turntable.Up, 0.5, 0.5)
	h.release()
	if pt.colour != myblock.Orange || pt.tool != brushPencil || pt.canvas.Face != 0 {
		t.Errorf("colour %d, tool %d, face %d", pt.colour, pt.tool, pt.canvas.Face)
	}
	pt.canvas.Undo()
	if pt.canvas.CanRedo() == false {
		t.Error("the fill was not the last step: taking a colour made one")
	}
}

// The press chooses the picture of the side it is on, turned over too.
func TestClickingASideChoosesIt(t *testing.T) {
	_, pt, h := painting(t)
	pt.canvas.SetSame(false)
	pt.tool = brushFill
	for _, c := range []struct {
		view turnButton
		side turntable.Face
		face int
	}{{viewTop, turntable.Up, 0}, {viewFront, turntable.South, 1}, {viewFlip, turntable.Down, 2}, {viewSide, turntable.East, 1}} {
		pt.useView(c.view)
		pt.stage.table.Step(0, true)
		h.press(c.side, 0.5, 0.5)
		h.release()
		if pt.canvas.Face != c.face {
			t.Errorf("view %d: face %d, want %d", c.view, pt.canvas.Face, c.face)
		}
	}
	if count(pt.canvas.Pixels, myblock.Red) != 3*16*16 {
		t.Error("the three fills did not colour the three pictures")
	}
}

// The buttons of the right panel choose a picture and turn to it.
func TestTheFaceButtonsTurnTheBlockToTheirPicture(t *testing.T) {
	_, pt, h := painting(t)
	for face := range faceNames {
		pt.showFace(face)
		pt.stage.table.Step(0, true)
		h.in.x, h.in.y = h.r.X+h.r.W/2, h.r.Y+h.r.H/2
		h.frame()
		if pt.canvas.Same || pt.canvas.Face != face || !pt.within || int(pt.under.Face.Picture()) != face {
			t.Errorf("%s: face %d, the middle shows %+v", faceNames[face], pt.canvas.Face, pt.under)
		}
	}
}

// Another window in front ends the press: a stroke is kept as one step, a
// line is not drawn, and the button still down does not begin a new one.
func TestLosingTheWindowEndsThePress(t *testing.T) {
	_, pt, h := painting(t)
	h.press(turntable.South, 0.3, 0.5)
	h.in.live = false
	h.frame()
	if pt.held || !pt.partsEnabled() || !pt.canvas.CanUndo() {
		t.Fatal("the stroke did not end")
	}
	pt.keys(true, true, false)
	if count(pt.canvas.Pixels, myblock.Red) != 0 || pt.canvas.CanUndo() {
		t.Error("the stroke is not one step")
	}
	h.in.live = true
	h.frame()
	if pt.held {
		t.Error("the button that was down began a new stroke")
	}
	h.release()
	pt.tool = brushRect
	h.press(turntable.South, 0.2, 0.2)
	h.spot(turntable.South, 0.8, 0.8)
	h.frame()
	h.in.live = false
	h.frame()
	if pt.canvas.CanUndo() {
		t.Error("a rectangle that was not let go was drawn")
	}
	h.in = stageInput{live: true, right: true}
	h.spot(turntable.South, 0.5, 0.5)
	h.frame()
	h.in.live = false
	h.frame()
	eye := h.eye()
	h.in.live, h.in.x = true, h.in.x+90
	h.frame()
	if h.eye() != eye {
		t.Error("the view goes on turning after the window was lost")
	}
}

// Something else closes the menu in the middle of a stroke: the work waits
// in its slot, and is not lost.
func TestAPaintingThatWasCutShortIsKept(t *testing.T) {
	cuts := map[string]func(g *game){
		"the menu closes": func(g *game) { g.closeMenu() },
		"another world":   func(g *game) { g.shelvePainter(); g.at.menu = false },
	}
	for name, cut := range cuts {
		g, pt, h := painting(t)
		g.link = linkFunc(func(proto.Request) {})
		h.press(turntable.South, 0.3, 0.5)
		pt.asking = "leave"
		cut(g)
		if g.guide.painting != nil || g.said == "" {
			t.Fatalf("%s: the painter is open still, or nothing was said", name)
		}
		g.at.menu = true
		g.openPainter(1)
		if g.guide.painting == pt {
			t.Errorf("%s: another slot opened the kept painting", name)
		}
		g.closePainter()
		g.openPainter(0)
		got := g.guide.painting
		if got != pt || got.held || got.asking != "" || count(got.canvas.Pixels, myblock.Red) == 0 {
			t.Fatalf("%s: it goes on with %+v", name, got)
		}
		got.canvas.Undo()
		if count(got.canvas.Pixels, myblock.Red) != 0 {
			t.Errorf("%s: the cut stroke is not one step", name)
		}
		got.canvas.Redo()
		g.savePainter()
		if g.openPainter(0); g.guide.painting == pt {
			t.Errorf("%s: it is kept after it was saved", name)
		}
	}
	// With nothing to lose, nothing is kept or said.
	g, _, _ := painting(t)
	g.closeMenu()
	if len(g.myPage.kept) != 0 || g.said != "" {
		t.Error("an untouched painting was kept")
	}
}

// A copy does not go over a painting that waits in an empty slot.
func TestACopyLeavesAKeptPaintingAlone(t *testing.T) {
	g, pt, _ := painting(t)
	pt.canvas.Fill([2]int{0, 0}, myblock.Red)
	g.closeMenu()
	g.learnMyBlock(proto.MyBlock{Who: me, Slot: 5, Block: myblock.Blank(myblock.Small)})
	g.copyToNew(5)
	if g.guide.painting.slot != 1 || g.myPage.kept[0] != pt {
		t.Errorf("the copy went to slot %d", g.guide.painting.slot)
	}
}

// The server's word on the slot being painted does not change the painting.
func TestTheServersBlockDoesNotTouchThePainting(t *testing.T) {
	g, pt, h := painting(t)
	h.press(turntable.South, 0.3, 0.5)
	before := bytes.Clone(pt.canvas.Pixels)
	b := myblock.Blank(myblock.Large)
	g.learnMyBlock(proto.MyBlock{Who: me, Slot: 0, Block: b})
	h.release()
	if g.guide.painting != pt || !bytes.Equal(before, pt.canvas.Pixels) {
		t.Error("the painting changed")
	}
}

// Every other thing the player does takes a question back.
func TestEveryActionTakesAQuestionBack(t *testing.T) {
	acts := map[string]func(pt *painter, h *hand){
		"press": func(pt *painter, h *hand) { h.press(turntable.South, 0.5, 0.5) },
		"zoom":  func(pt *painter, h *hand) { h.spot(turntable.South, 0.5, 0.5); h.in.wheel = 1; h.frame() },
		"turn": func(pt *painter, h *hand) {
			h.spot(turntable.South, 0.5, 0.5)
			h.in.right = true
			h.frame()
			h.in.x += 20
			h.frame()
		},
		"face": func(pt *painter, h *hand) { pt.showFace(1) },
	}
	for b := railButton(0); b < railButtons; b++ {
		acts[railRows[b].name] = func(pt *painter, h *hand) { pt.useRail(b) }
	}
	for b := turnButton(0); b < turnButtons; b++ {
		acts["view "+turnRows[b].name] = func(pt *painter, h *hand) { pt.useView(b) }
	}
	for name, act := range acts {
		_, pt, h := painting(t)
		pt.asking = "leave"
		act(pt, h)
		if pt.asking != "" {
			t.Errorf("%s left the question open", name)
		}
	}
	_, pt, _ := painting(t)
	pt.canvas.Resize(myblock.Large)
	pt.shrink()
	pt.useView(viewReset)
	pt.shrink()
	if pt.canvas.Size != myblock.Large || pt.asking != "down" {
		t.Error("16 by 16 did not ask again")
	}
	pt.shrink()
	if pt.canvas.Size != myblock.Small {
		t.Error("the second click did not shrink it")
	}
}

// The flat picture paints the chosen face, held to its edges.
func TestTheFlatPicturePaintsTheChosenFace(t *testing.T) {
	_, pt, h := painting(t)
	pt.showFace(2)
	pt.useRail(railFlat)
	c := flatCanvas(h.r)
	h.in.x, h.in.y, h.in.left = c.X+1, c.Y+1, true
	h.frame()
	h.in.x = c.X + c.W + 80
	h.frame()
	h.release()
	n := 16 * 16
	if count(pt.canvas.Pixels[2*n:2*n+16], myblock.Red) != 16 || count(pt.canvas.Pixels, myblock.Red) != 16 {
		t.Error("the flat stroke did not colour the top row of the bottom")
	}
	h.in.right = true
	h.in.x, h.in.y = c.X+20, c.Y+20
	eye := h.eye()
	h.frame()
	h.in.x += 40
	h.frame()
	if h.eye() != eye {
		t.Error("the hidden block turned")
	}
	pt.useView(viewFront)
	if pt.flat {
		t.Error("a view did not bring the block back")
	}
}

// The studio fits every window at every UI size: nothing overlaps, nothing
// is past the panel, and the words are inside their buttons.
func TestTheStudioFitsEveryWindow(t *testing.T) {
	for _, win := range [][2]int{{1024, 600}, {1280, 720}, {1920, 1080}, {2560, 1440}, {3440, 1440}, {1024, 768}} {
		for z := range uiSizes {
			sc := ui.AutoScale(win[0], win[1], uiSizeOffsets[z])
			p := paneRect(float32(win[0])/sc, float32(win[1])/sc)
			f := studioLayout(p)
			boxes := map[string]ui.Rect{"stage": f.stage, "palette": f.palette, "all": f.all, "start": f.start, "name": f.name,
				"look": {X: f.side.X, Y: f.lookAt, W: f.side.W, H: paintLabel + 6*ui.Grid}, "size": {X: f.side.X, Y: f.sizeAt, W: f.side.W, H: 6 * ui.Grid},
				"the name's label": {X: f.side.X, Y: f.nameTop, W: f.side.W, H: float32(ui.Small)}, "the stamps' label": {X: f.tools[0].X, Y: f.stampsAt, W: studioRail, H: float32(ui.Small)}}
			word := func(what string, r ui.Rect, text string, size ui.Size) {
				if w := wideText(text, size, ui.Strong); w > r.W {
					t.Errorf("%v: %s: %q is %v wide, in %v", win, what, text, w, r.W)
				}
			}
			for i, r := range f.tools {
				boxes["tool "+railRows[i].name] = r
				word("a tool", r, railRows[i].name, ui.Small)
			}
			for i, r := range f.views {
				boxes["view "+turnRows[i].name] = r
				word("a view", r, turnRows[i].name, ui.Small)
			}
			for i, r := range f.faces {
				boxes["face "+faceNames[i]] = r
				word("a face", r, faceNames[i], ui.Body)
			}
			for i, r := range f.stamps {
				boxes["stamp "+myblock.PatternNames[i]] = r
			}
			word("all", f.all, "Paint all 6 sides", ui.Body)
			if w := float32(len(paintable()))*(paintSwatch+3) - 3; w > f.start.W {
				t.Errorf("Start from is %v wide, in %v", w, f.start.W)
			}
			if f.stage.W < 380 || f.stage.H < 360 {
				t.Errorf("%v at %v: the stage is only %v by %v", win, uiSizeWords[z], f.stage.W, f.stage.H)
			}
			for a, r := range boxes {
				if r.X < p.X+codexEdge-0.1 || r.X+r.W > p.X+p.W-codexEdge+0.1 || r.Y < p.Y+codexHead+8 || r.Y+r.H > p.Y+p.H-12 {
					t.Errorf("%v at %v: %s, %+v, is outside the panel %+v", win, uiSizeWords[z], a, r, p)
				}
				for b, q := range boxes {
					if a < b && r.X < q.X+q.W && q.X < r.X+r.W && r.Y < q.Y+q.H && q.Y < r.Y+r.H {
						t.Errorf("%v at %v: %s overlaps %s", win, uiSizeWords[z], a, b)
					}
				}
			}
		}
	}
}

func TestStrokeIncludesReleaseFrame(t *testing.T) {
	for _, tool := range []paintTool{brushPencil, brushLine, brushRect} {
		_, pt, h := painting(t)
		pt.tool = tool
		h.press(turntable.South, .1, .3)
		h.spot(turntable.South, .9, .7)
		h.release()
		if pt.canvas.At(14, 11) != myblock.Red {
			t.Errorf("%s missed the release pixel", paintToolNames[tool])
		}
		pt.canvas.Undo()
		if pt.canvas.CanUndo() || count(pt.canvas.Pixels, myblock.Red) != 0 {
			t.Error("one undo did not clear the stroke")
		}
	}
}

func TestZoomedStrokeStopsAtStageBorder(t *testing.T) {
	_, pt, h := painting(t)
	pt.useView(viewTop)
	pt.stage.table.Step(0, true)
	pt.stage.table.Zoom(100)
	h.press(turntable.Up, .51, .51)
	h.in.y = h.r.Y - 60
	h.frame()
	n := count(pt.canvas.Pixels, myblock.Red)
	h.in.x += 100
	h.frame()
	if count(pt.canvas.Pixels, myblock.Red) != n || pt.canvas.At(8, 1) == myblock.Red {
		t.Error("painted hidden pixels above the stage")
	}
	h.spot(turntable.Up, .7, .5)
	h.frame()
	h.release()
	if pt.canvas.At(11, 8) != myblock.Red {
		t.Error("stroke did not resume")
	}
}

func TestKeptPaintingAfterUndoHistoryFills(t *testing.T) {
	g, pt, _ := painting(t)
	for i := 0; i < 65; i++ {
		at := [2]int{i % 16, i / 16}
		pt.canvas.Line(at, at, myblock.Red)
	}
	for pt.canvas.CanUndo() {
		pt.canvas.Undo()
	}
	if pt.canvas.At(0, 0) != myblock.Red {
		t.Fatal("expected first edit beyond undo history")
	}
	g.closeMenu()
	g.openPainter(0)
	if g.guide.painting.canvas.At(0, 0) != myblock.Red {
		t.Error("lost the edit beyond undo history")
	}
}

func TestPainterQuestionDuringStroke(t *testing.T) {
	g, pt, h := painting(t)
	h.press(turntable.South, .2, .2)
	g.escape()
	h.spot(turntable.South, .8, .8)
	h.frame()
	h.release()
	g.escape()
	if g.guide.painting != pt || pt.asking != "leave" {
		t.Error("Esc discarded the continued stroke")
	}
}

func TestForgetQuestionAfterWorldChange(t *testing.T) {
	g := fighter()
	g.at.menu, g.myPage.asking = true, true
	if !g.enters(proto.Entered{World: proto.Dungeon}) || g.myPage.asking {
		t.Error("Forget still armed in the new world")
	}
}

func TestForgetQuestionWhenCopyHasNoRoom(t *testing.T) {
	g, pt, _ := painting(t)
	pt.name.Text = "Kept"
	g.closeMenu()
	for i := 1; i < 100; i++ {
		g.learnMyBlock(proto.MyBlock{Who: me, Slot: i, Block: myblock.Blank(myblock.Small)})
	}
	g.myPage.chosen, g.myPage.asking = 1, true
	g.copyToNew(1)
	if g.myPage.asking || g.guide.painting != nil || g.myPage.kept[0] != pt {
		t.Error("failed copy left Forget armed or replaced work")
	}
}

func TestForgetQuestionAfterPutOnBar(t *testing.T) {
	g := &game{}
	g.link = linkFunc(func(proto.Request) {})
	g.myPage.asking = true
	g.putMyBlockOnBar(proto.BarSlot{Kind: proto.BarMyBlock, Index: 0}, "Block")
	if g.myPage.asking {
		t.Error("Put on bar left Forget armed")
	}
}

func TestPainterQuestionAfterRightPress(t *testing.T) {
	_, pt, h := painting(t)
	pt.asking = "down"
	h.spot(turntable.South, .5, .5)
	h.in.right = true
	h.frame()
	h.in.right = false
	h.frame()
	if pt.asking != "" {
		t.Error("starting a turn left the question armed")
	}
}
