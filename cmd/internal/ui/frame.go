package ui

import (
	_ "embed"
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The panel frame: the design's nine-slice picture (issue #88). Its four
// corners hold the gold brackets and are drawn as they are; its edges and
// its middle are plain and stretch. See "Game menu" in docs/ui.md.
//
//go:embed art/panel_frame_9slice.png
var frameArt []byte

const (
	// FrameArtSide is the side of the picture, in its own pixels.
	FrameArtSide = 96
	// FrameInset is how far in from each side the slices are cut, in the
	// picture's pixels: a corner is FrameInset square.
	FrameInset = 20
	// FrameLeast is the smallest side, in design units, a panel needs to
	// carry the frame at every UI scale. A smaller panel, such as a prompt
	// on the HUD, keeps the plain panel: two corners would not fit on it.
	FrameLeast = 56
	// frameMid is where the stretched edges and the middle are taken
	// from: a line of the picture's pixels away from the corners'
	// brackets, whose soft edges run two pixels past the cut.
	frameMid = FrameArtSide / 2
)

// FramePixels gives how many screen pixels each of the picture's pixels
// takes at a UI scale: the scale rounded to a whole number, never below
// 1. A picture drawn at a whole number of pixels stays sharp at every
// scale, where a scale such as 1.25 would blur it or make its lines
// uneven. So the frame is a little smaller or larger than the design at
// scales between whole numbers.
func FramePixels(scale float32) int {
	return max(1, int(math.Round(float64(scale))))
}

// framePiece is one of the nine pieces: where it is taken from in the
// picture, scaled up by FramePixels, and where it goes on the screen, in
// pixels.
type framePiece struct {
	src, dst rl.Rectangle
}

// framePieces cuts a box of the screen, in design units, into the nine
// pieces of a frame drawn at n screen pixels per picture pixel. The box
// is rounded to whole pixels first, so the pieces meet with no gap and no
// overlap. ok is false when the box is too small for two corners.
func framePieces(r Rect, scale float32, n int) (p [9]framePiece, ok bool) {
	x0 := float32(math.Round(float64(r.X * scale)))
	y0 := float32(math.Round(float64(r.Y * scale)))
	x1 := float32(math.Round(float64((r.X + r.W) * scale)))
	y1 := float32(math.Round(float64((r.Y + r.H) * scale)))
	c := float32(FrameInset * n)
	side := float32(FrameArtSide * n)
	mid := float32(frameMid * n)
	if x1-x0 < 2*c || y1-y0 < 2*c {
		return p, false
	}
	w, h := x1-x0-2*c, y1-y0-2*c
	rect := rl.NewRectangle
	// The columns and rows: where each is taken from (a line of pixels
	// for what stretches), and where it goes.
	srcX := [3][2]float32{{0, c}, {mid, 1}, {side - c, c}}
	srcY := srcX
	dstX := [3][2]float32{{x0, c}, {x0 + c, w}, {x1 - c, c}}
	dstY := [3][2]float32{{y0, c}, {y0 + c, h}, {y1 - c, c}}
	for row := 0; row < 3; row++ {
		for col := 0; col < 3; col++ {
			p[row*3+col] = framePiece{
				src: rect(srcX[col][0], srcY[row][0], srcX[col][1], srcY[row][1]),
				dst: rect(dstX[col][0], dstY[row][0], dstX[col][1], dstY[row][1]),
			}
		}
	}
	return p, true
}

// Framed says whether a panel of a box carries the frame: both its sides
// are at least FrameLeast.
func Framed(r Rect) bool { return r.W >= FrameLeast && r.H >= FrameLeast }

// frameTexture gives the picture scaled up n times, pixel for pixel. It is
// made the first time it is wanted at a scale, and kept.
func (k *Kit) frameTexture(n int) (rl.Texture2D, bool) {
	if n < 1 || n >= len(k.frames) {
		return rl.Texture2D{}, false
	}
	if k.frames[n].ID != 0 {
		return k.frames[n], true
	}
	img := rl.LoadImageFromMemory(".png", frameArt, int32(len(frameArt)))
	if img == nil || img.Width != FrameArtSide || img.Height != FrameArtSide {
		if img != nil {
			rl.UnloadImage(img)
		}
		return rl.Texture2D{}, false
	}
	rl.ImageResizeNN(img, int32(FrameArtSide*n), int32(FrameArtSide*n))
	t := rl.LoadTextureFromImage(img)
	rl.UnloadImage(img)
	if t.ID == 0 {
		return t, false
	}
	// Each pixel is drawn as a block: the pieces are placed on whole
	// pixels, so nothing is smoothed and no piece takes colour from the
	// next.
	rl.SetTextureFilter(t, rl.FilterPoint)
	k.frames[n] = t
	return t, true
}

// frame draws the nine-slice frame on a box, body and edge, and reports
// whether it could: a box too small, or a picture that would not load,
// leaves it to the caller to draw the plain panel.
func (k *Kit) frame(r Rect) bool {
	if !Framed(r) {
		return false
	}
	n := FramePixels(k.scale)
	pieces, ok := framePieces(r, k.scale, n)
	if !ok {
		return false
	}
	t, ok := k.frameTexture(n)
	if !ok {
		return false
	}
	for _, p := range pieces {
		rl.DrawTexturePro(t, p.src, p.dst, rl.Vector2{}, 0, rl.White)
	}
	return true
}

// unloadFrames gives back the frame's pictures.
func (k *Kit) unloadFrames() {
	for i, t := range k.frames {
		if t.ID != 0 {
			rl.UnloadTexture(t)
		}
		k.frames[i] = rl.Texture2D{}
	}
}
