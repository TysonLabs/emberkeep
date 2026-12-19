package main

import (
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/myblock"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

func TestThePainterSavesAsksBeforeLosingWorkAndCopies(t *testing.T) {
	g := &game{}
	asked := &[]proto.Request{}
	g.link = linkFunc(func(r proto.Request) { *asked = append(*asked, r) })
	g.at.menu = true

	// A blank slot: a 16 by 16 white block named for its slot.
	g.openPainter(4)
	pt := g.guide.painting
	if pt == nil || pt.canvas.Size != myblock.Small || pt.name.Text != "My block 5" {
		t.Fatalf("the painter opened on %+v", pt)
	}
	// With no change, Cancel and Esc close at once.
	g.escape()
	if g.guide.painting != nil || !g.at.menu {
		t.Fatal("Esc with no change did not go back to the My Blocks page")
	}

	g.openPainter(4)
	pt = g.guide.painting
	pt.name.Text = "A new name"
	g.leavePainter()
	if g.guide.painting == nil || pt.asking != "leave" {
		t.Fatal("Cancel after changing only the name did not ask first")
	}
	g.closePainter()

	g.openPainter(4)
	pt = g.guide.painting
	pt.canvas.Fill([2]int{0, 0}, myblock.Orange)
	g.leavePainter()
	if g.guide.painting == nil || pt.asking != "leave" {
		t.Fatal("Cancel with a change did not ask first")
	}
	pt.name.Text = "  Lava   pool "
	g.savePainter()
	if g.guide.painting != nil || len(*asked) != 1 {
		t.Fatalf("save sent %v", *asked)
	}
	sent := (*asked)[0].(proto.PaintBlock)
	if sent.Slot != 4 || sent.Block.Name != "Lava pool" || sent.Block.Pixels[0] != myblock.Orange || sent.Block.Check() != nil {
		t.Errorf("save sent %+v", sent)
	}

	// The server says so; Make a copy paints a copy in the first empty
	// slot, and an empty name is the slot's.
	g.learnMyBlock(proto.MyBlock{Who: me, Slot: 0, Block: sent.Block})
	g.learnMyBlock(proto.MyBlock{Who: me, Slot: 4, Block: sent.Block})
	g.copyToNew(4)
	if pt = g.guide.painting; pt == nil || pt.slot != 1 || pt.canvas.Pixels[0] != myblock.Orange {
		t.Fatalf("the copy opened on %+v", pt)
	}
	g.leavePainter()
	if g.guide.painting == nil || pt.asking != "leave" {
		t.Fatal("Cancel did not ask before losing the unsaved copy")
	}
	pt.asking = ""
	pt.name = ui.Field{Text: ""}
	g.savePainter()
	if last := (*asked)[len(*asked)-1].(proto.PaintBlock); last.Slot != 1 || last.Block.Name != "My block 2" {
		t.Errorf("the copy was saved as %+v", last)
	}

	// Closing the Guide closes the painter.
	g.openPainter(0)
	g.closeMenu()
	if g.guide.painting != nil {
		t.Error("the painter stayed open with the Guide closed")
	}
}

func TestThePainterKeysUndoAndRedo(t *testing.T) {
	g := &game{}
	g.openPainter(0)
	pt := g.guide.painting
	pt.canvas.Fill([2]int{3, 3}, myblock.Red)
	pt.keys(true, true, false)
	if pt.canvas.At(3, 3) != myblock.White {
		t.Error("Ctrl+Z did not undo")
	}
	pt.keys(true, false, true)
	if pt.canvas.At(3, 3) != myblock.Red {
		t.Error("Ctrl+Y did not redo")
	}
	pt.keys(false, true, false)
	if pt.canvas.At(3, 3) != myblock.Red {
		t.Error("Z alone undid")
	}
}

func TestCtrlZWaitsForTheCanvasGesture(t *testing.T) {
	g := &game{}
	g.openPainter(0)
	pt := g.guide.painting
	pt.canvas.Fill([2]int{3, 3}, myblock.Red)
	pt.held = true
	pt.keys(true, true, false)
	if pt.canvas.At(3, 3) != myblock.Red {
		t.Error("Ctrl+Z undid the open canvas gesture")
	}
}

func TestACanvasGestureOwnsItsPointerRelease(t *testing.T) {
	g := &game{}
	g.openPainter(0)
	pt := g.guide.painting
	pt.held = true
	if pt.partsEnabled() {
		t.Error("another painter control can use a canvas gesture's release")
	}
}

func TestPainterEditRearmsTheLeaveConfirmation(t *testing.T) {
	g := &game{}
	g.openPainter(0)
	pt := g.guide.painting
	pt.canvas.Line([2]int{0, 0}, [2]int{0, 0}, myblock.Red)
	g.leavePainter()
	if pt.asking != "leave" {
		t.Fatal("the first leave did not ask")
	}
	pt.colour = myblock.Orange
	pt.stamp(myblock.Dots)
	g.leavePainter()
	if g.guide.painting == nil || pt.asking != "leave" {
		t.Fatal("Cancel after another edit used the stale leave confirmation")
	}
}

func TestLeavingTheMyBlocksPageClearsForgetConfirmation(t *testing.T) {
	g := &game{}
	g.myPage.asking = true
	g.openPainter(0)
	if g.myPage.asking {
		t.Error("opening the painter left Forget confirmed behind it")
	}
	g.myPage.asking = true
	g.closeMenu()
	if g.myPage.asking {
		t.Error("closing the Guide left Forget confirmed for its next opening")
	}
}

func TestForgetSaysPlacedBlocksTurnBlank(t *testing.T) {
	if q := forgetQuestion("Red bricks"); q != "Forget Red bricks? Blocks already placed in the world will turn blank." {
		t.Errorf("Forget asks %q", q)
	}
}

func TestForgetQuestionWrapsAnUnspacedMaximumLengthName(t *testing.T) {
	name := strings.Repeat("W", proto.MaxName)
	measure := func(text string) float32 {
		var width float32
		for _, r := range text {
			if r == 'W' {
				width += 10 // the widest accepted Latin letter in the UI face
			} else {
				width += 6
			}
		}
		return width
	}
	const width = 180
	lines := forgetQuestionLines(name, width, measure)
	for _, line := range lines {
		if measure(line) > width {
			t.Errorf("Forget question line %q is %v wide, past %v", line, measure(line), width)
		}
	}
	joined := strings.ReplaceAll(strings.Join(lines, ""), " ", "")
	want := strings.ReplaceAll(forgetQuestion(name), " ", "")
	if joined != want {
		t.Errorf("wrapped question is %q, want all of %q", joined, want)
	}
}
