package myblock

import (
	"bytes"
	"testing"
)

func count(c *Canvas, colour byte) (n int) {
	for y := 0; y < c.Size; y++ {
		for x := 0; x < c.Size; x++ {
			if c.At(x, y) == colour {
				n++
			}
		}
	}
	return n
}

func TestPaintingToolsAreEachOneStep(t *testing.T) {
	c := NewCanvas(Blank(Small))
	c.Line([2]int{0, 0}, [2]int{15, 15}, Red)
	if count(c, Red) != 16 || c.At(7, 7) != Red {
		t.Fatalf("the diagonal line has %d red pixels", count(c, Red))
	}
	c.Rect([2]int{2, 2}, [2]int{5, 4}, Orange)
	if c.At(2, 2) != Orange || c.At(5, 4) != Orange || c.At(3, 3) == Orange {
		t.Error("the rectangle is not its edge")
	}
	// The fill stops at the red line: it splits the face in two.
	c.Fill([2]int{15, 0}, 21)
	if c.At(15, 0) != 21 || c.At(0, 15) == 21 {
		t.Error("the fill crossed the line")
	}
	c.Undo()
	if c.At(15, 0) != White || !c.CanRedo() {
		t.Error("undo did not take back the fill")
	}
	c.Redo()
	if c.At(15, 0) != 21 {
		t.Error("redo did not do the fill again")
	}
	c.Undo()
	c.Undo()
	c.Undo()
	if count(c, White) != 256 || c.CanUndo() {
		t.Error("three undos do not give the blank face")
	}
	// A stroke is one step; a fill of the same colour is none.
	c.Begin()
	c.Dot([2]int{0, 0}, [2]int{0, 0}, Red)
	c.Dot([2]int{0, 0}, [2]int{4, 0}, Red)
	c.End()
	if count(c, Red) != 5 {
		t.Errorf("the stroke has %d red pixels, want 5 with no gaps", count(c, Red))
	}
	c.Fill([2]int{0, 0}, Red)
	c.Undo()
	if count(c, Red) != 0 {
		t.Error("the stroke was more than one step")
	}
	c.Begin()
	c.End()
	if c.CanUndo() {
		t.Error("a stroke that changed nothing is a step")
	}
}

func TestMirrorDrawsBothSides(t *testing.T) {
	c := NewCanvas(Blank(Small))
	c.Mirror = true
	c.Line([2]int{1, 3}, [2]int{1, 5}, Red)
	if c.At(14, 3) != Red || c.At(14, 5) != Red || count(c, Red) != 6 {
		t.Error("the mirrored line is not on the right")
	}
}

func TestMirroredFillColoursTheWholeJoinedArea(t *testing.T) {
	c := NewCanvas(Blank(Small))
	// The left end of the row joins the vertical tail. Filling from the
	// right must reach the tail even though the first mirrored pixel is
	// that joining pixel.
	for x := 0; x < c.Size; x++ {
		c.Pixels[c.Size+x] = Orange
	}
	for y := 1; y < 5; y++ {
		c.Pixels[y*c.Size] = Orange
	}
	c.Mirror = true
	c.Fill([2]int{c.Size - 1, 1}, Red)
	if c.At(0, 4) != Red || c.At(c.Size-1, 4) != Red {
		t.Error("the mirrored fill did not colour the whole joined area and its mirror")
	}
}

func TestMirrorAppliesToStamps(t *testing.T) {
	c := NewCanvas(Blank(Small))
	c.Mirror = true
	c.Stamp(Stripes, Red)
	if c.At(14, 1) != Red || c.At(1, 1) != Red {
		t.Error("the stamp was not drawn on both sides of the mirror")
	}
}

func TestANoOpStrokeKeepsRedo(t *testing.T) {
	c := NewCanvas(Blank(Small))
	c.Line([2]int{1, 1}, [2]int{1, 1}, Red)
	c.Undo()
	if !c.CanRedo() {
		t.Fatal("the painted dot cannot be redone")
	}
	// This is the eraser clicking an already blank pixel in the painter.
	c.Begin()
	c.Dot([2]int{0, 0}, [2]int{0, 0}, White)
	c.End()
	if !c.CanRedo() {
		t.Fatal("a stroke that changed nothing discarded the redo")
	}
	c.Redo()
	if c.At(1, 1) != Red {
		t.Error("redo did not restore the painted dot")
	}
}

func TestResizingUpKeepsThePictureAndFacesSplit(t *testing.T) {
	b := Blank(Small)
	b.Pixels[1] = Red // (1, 0)
	c := NewCanvas(b)
	c.Resize(Large)
	if c.Size != Large || c.At(2, 0) != Red || c.At(3, 1) != Red || c.At(1, 0) != White {
		t.Fatal("a pixel did not become 2 by 2")
	}
	if b.Pixels[1] != Red || len(b.Pixels) != 256 {
		t.Error("the canvas changed the block it was started from")
	}
	c.SetSame(false)
	if c.Faces() != 3 || len(c.Pixels) != 3*Large*Large || c.Check() != nil {
		t.Fatal("three faces are not made")
	}
	c.Face = 2
	c.Clear(Orange)
	c.Face = 1
	if c.At(2, 0) != Red || c.At(5, 5) == Orange {
		t.Error("clearing the bottom changed the side")
	}
	c.SetSame(true)
	if c.Faces() != 1 || c.Face != 0 || c.At(2, 0) != Red {
		t.Error("one face for all did not keep the side")
	}
	c.Resize(Small)
	if c.At(1, 0) != Red || c.Check() != nil {
		t.Error("going down lost the picture")
	}
	for c.CanUndo() {
		c.Undo()
	}
	if c.Size != Small || c.Faces() != 1 || !bytes.Equal(c.Pixels, b.Pixels) {
		t.Error("undoing every step does not give the block back")
	}
}

func TestStampsAndStartFrom(t *testing.T) {
	for p := Pattern(0); p < patterns; p++ {
		c := NewCanvas(Blank(Small))
		c.Stamp(p, Red)
		if n := count(c, Red); n == 0 || n == 256 {
			t.Errorf("%s colours %d pixels", PatternNames[p], n)
		}
		big := NewCanvas(Blank(Large))
		big.Stamp(p, Red)
		if count(big, Red) != 4*count(c, Red) {
			t.Errorf("%s is not the same pattern on a 32 by 32 canvas", PatternNames[p])
		}
	}
	tile := make([]byte, TileSize*TileSize*4)
	for i := 0; i < len(tile); i += 4 {
		o := Palette[Orange]
		tile[i], tile[i+1], tile[i+2], tile[i+3] = o.R+3, o.G-2, o.B, 255
	}
	c := NewCanvas(Blank(Small))
	c.StartFrom(tile)
	if count(c, Orange) != 256 {
		t.Error("starting from a near-orange picture is not orange")
	}
}
