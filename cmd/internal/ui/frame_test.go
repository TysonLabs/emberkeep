package ui

import (
	"bytes"
	"image"
	"image/png"
	"testing"
)

func TestThePanelFrameIsTheDesignsPicture(t *testing.T) {
	img, err := png.Decode(bytes.NewReader(frameArt))
	if err != nil {
		t.Fatalf("the frame is not a PNG: %v", err)
	}
	if b := img.Bounds(); b.Dx() != FrameArtSide || b.Dy() != FrameArtSide {
		t.Fatalf("the frame is %v, want %d square", b, FrameArtSide)
	}
	// Its corners hold gold (the brackets); what is stretched is plain, so
	// the line taken from the middle stands for the whole edge.
	gold := func(x, y int) bool {
		r, g, b, a := img.At(x, y).RGBA()
		return a > 0xF000 && r > g && g > b && r > 0xC000
	}
	for _, c := range []image.Point{{8, 8}, {FrameArtSide - 9, 8}, {8, FrameArtSide - 9}, {FrameArtSide - 9, FrameArtSide - 9}} {
		if !gold(c.X, c.Y) {
			t.Errorf("no gold bracket at %v: %v", c, img.At(c.X, c.Y))
		}
	}
	for i := 0; i < FrameArtSide; i++ {
		for j := FrameInset + 2; j < FrameArtSide-FrameInset-2; j++ {
			if img.At(j, i) != img.At(frameMid, i) {
				t.Fatalf("row %d is not plain at %d: the stretched edge would not match the picture", i, j)
			}
			if img.At(i, j) != img.At(i, frameMid) {
				t.Fatalf("column %d is not plain at %d", i, j)
			}
		}
	}
}

func TestTheFrameIsDrawnAtWholePixels(t *testing.T) {
	for s, want := range map[float32]int{1: 1, 1.25: 1, 1.5: 2, 1.75: 2, 2: 2, 2.25: 2, 2.5: 3, 2.75: 3, 3: 3} {
		if got := FramePixels(s); got != want {
			t.Errorf("FramePixels(%v) = %d, want %d", s, got, want)
		}
	}
	// At every scale the kit draws at, a panel FrameLeast on a side holds
	// two corners, and the frame is never far from the design's size.
	for s := float32(MinScale); s <= MaxScale; s += 0.25 {
		n := FramePixels(s)
		corner := float32(FrameInset*n) / s // in design units
		if 2*corner > FrameLeast {
			t.Errorf("at %v two corners take %v units, more than FrameLeast", s, 2*corner)
		}
		if corner < 0.75*FrameInset || corner > 1.4*FrameInset {
			t.Errorf("at %v a corner is %v units, far from the design's %d", s, corner, FrameInset)
		}
		r := Rect{X: 320.3, Y: 40.6, W: 640, H: FrameLeast}
		p, ok := framePieces(r, s, n)
		if !ok {
			t.Fatalf("at %v a panel FrameLeast tall has no frame", s)
		}
		for i, q := range p {
			for _, v := range []float32{q.dst.X, q.dst.Y, q.dst.Width, q.dst.Height} {
				if v != float32(int(v)) {
					t.Errorf("at %v piece %d is not on whole pixels: %+v", s, i, q.dst)
				}
			}
			// A corner is drawn pixel for pixel.
			if i == 0 || i == 2 || i == 6 || i == 8 {
				if q.src.Width != q.dst.Width || q.src.Height != q.dst.Height {
					t.Errorf("at %v corner %d is scaled: %+v from %+v", s, i, q.dst, q.src)
				}
			}
		}
		// The pieces meet edge to edge and fill the panel.
		if p[0].dst.X+p[0].dst.Width != p[1].dst.X || p[1].dst.X+p[1].dst.Width != p[2].dst.X ||
			p[0].dst.Y+p[0].dst.Height != p[3].dst.Y || p[3].dst.Y+p[3].dst.Height != p[6].dst.Y {
			t.Errorf("at %v the pieces do not meet: %+v", s, p)
		}
		if right := p[2].dst.X + p[2].dst.Width; right != float32(int(r.X*s+r.W*s+0.5)) {
			t.Errorf("at %v the frame ends at %v", s, right)
		}
	}
	if _, ok := framePieces(Rect{W: 36, H: 36}, 1, 1); ok {
		t.Error("a box smaller than two corners was framed")
	}
	if Framed(Rect{W: 400, H: 36}) || !Framed(Rect{W: FrameLeast, H: FrameLeast}) {
		t.Error("Framed is wrong about a prompt or a panel")
	}
}
