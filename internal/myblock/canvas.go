package myblock

import (
	"bytes"
	"image/color"
)

// Canvas is a block being painted (#297): the block, the face being
// painted, and the steps to undo and redo. Every change is one step.
type Canvas struct {
	Block
	Face   int  // the face painted: 0 top, 1 side, 2 bottom; 0 when Same
	Mirror bool // what is drawn is drawn again mirrored left to right

	undo, redo []Block
}

// maxSteps is how many steps can be undone.
const maxSteps = 64

// NewCanvas starts painting a block: a copy of it, so the block given is
// not changed.
func NewCanvas(b Block) *Canvas {
	return &Canvas{Block: b.clone()}
}

func (b Block) clone() Block {
	b.Pixels = bytes.Clone(b.Pixels)
	return b
}

// step keeps the block as it is now to undo to. Call it before a change;
// keepIfChanged forgets what could be redone once there is a change.
func (c *Canvas) step() {
	c.undo = append(c.undo, c.Block.clone())
}

// keepIfChanged ends a step: when nothing changed, the step is dropped.
func (c *Canvas) keepIfChanged() {
	n := len(c.undo)
	if n == 0 {
		return
	}
	before := c.undo[n-1]
	if before.Name == c.Name && before.Size == c.Size && before.Same == c.Same && before.Finish == c.Finish && bytes.Equal(before.Pixels, c.Pixels) {
		c.undo = c.undo[:n-1]
		return
	}
	if n > maxSteps {
		c.undo = c.undo[n-maxSteps:]
	}
	c.redo = c.redo[:0]
}

// CanUndo and CanRedo say whether there is a step to undo or redo.
func (c *Canvas) CanUndo() bool { return len(c.undo) > 0 }
func (c *Canvas) CanRedo() bool { return len(c.redo) > 0 }

// Undo goes back one step, and Redo forward one.
func (c *Canvas) Undo() {
	if n := len(c.undo); n > 0 {
		c.redo = append(c.redo, c.Block.clone())
		c.Block, c.undo = c.undo[n-1], c.undo[:n-1]
		c.fixFace()
	}
}

func (c *Canvas) Redo() {
	if n := len(c.redo); n > 0 {
		c.undo = append(c.undo, c.Block.clone())
		c.Block, c.redo = c.redo[n-1], c.redo[:n-1]
		c.fixFace()
	}
}

func (c *Canvas) fixFace() {
	if c.Same {
		c.Face = 0
	}
}

// face gives the pixels of the face being painted.
func (c *Canvas) facePixels() []byte {
	n := c.Size * c.Size
	return c.Pixels[c.Face*n : (c.Face+1)*n]
}

// At gives the colour of a pixel of the face being painted.
func (c *Canvas) At(x, y int) byte {
	if x < 0 || y < 0 || x >= c.Size || y >= c.Size {
		return 0
	}
	return c.facePixels()[y*c.Size+x]
}

// set colours one pixel of the face, and its mirror when Mirror is on.
func (c *Canvas) set(x, y int, colour byte) {
	if x < 0 || y < 0 || x >= c.Size || y >= c.Size {
		return
	}
	f := c.facePixels()
	f[y*c.Size+x] = colour
	if c.Mirror {
		f[y*c.Size+c.Size-1-x] = colour
	}
}

// Begin starts a stroke: a press of the pencil or the eraser, which may
// colour many pixels while the button is held. End ends it. Between them
// Dot colours pixels. A stroke is one step.
func (c *Canvas) Begin() { c.step() }
func (c *Canvas) End()   { c.keepIfChanged() }

// Dot colours one pixel in a stroke, and the pixels on the line from the
// last one, so a fast stroke has no gaps.
func (c *Canvas) Dot(from, to [2]int, colour byte) {
	c.line(from, to, colour)
}

// Line draws a straight line of one colour as one step.
func (c *Canvas) Line(from, to [2]int, colour byte) {
	c.step()
	c.line(from, to, colour)
	c.keepIfChanged()
}

func (c *Canvas) line(from, to [2]int, colour byte) {
	x0, y0, x1, y1 := from[0], from[1], to[0], to[1]
	dx, dy := abs(x1-x0), -abs(y1-y0)
	sx, sy := sign(x1-x0), sign(y1-y0)
	e := dx + dy
	for {
		c.set(x0, y0, colour)
		if x0 == x1 && y0 == y1 {
			return
		}
		e2 := 2 * e
		if e2 >= dy {
			e += dy
			x0 += sx
		}
		if e2 <= dx {
			e += dx
			y0 += sy
		}
	}
}

// Rect draws the edge of a rectangle between two corners as one step.
func (c *Canvas) Rect(a, b [2]int, colour byte) {
	c.step()
	lo, hi := [2]int{min(a[0], b[0]), min(a[1], b[1])}, [2]int{max(a[0], b[0]), max(a[1], b[1])}
	c.line(lo, [2]int{hi[0], lo[1]}, colour)
	c.line([2]int{hi[0], lo[1]}, hi, colour)
	c.line(hi, [2]int{lo[0], hi[1]}, colour)
	c.line([2]int{lo[0], hi[1]}, lo, colour)
	c.keepIfChanged()
}

// Fill colours the pixel and every pixel of its colour joined to it, side
// by side, as one step.
func (c *Canvas) Fill(at [2]int, colour byte) {
	if at[0] < 0 || at[1] < 0 || at[0] >= c.Size || at[1] >= c.Size {
		return
	}
	from := c.At(at[0], at[1])
	if from == colour {
		return
	}
	c.step()
	face := bytes.Clone(c.facePixels())
	seen := make([]bool, len(face))
	todo := [][2]int{at}
	for len(todo) > 0 {
		p := todo[len(todo)-1]
		todo = todo[:len(todo)-1]
		if p[0] < 0 || p[1] < 0 || p[0] >= c.Size || p[1] >= c.Size {
			continue
		}
		i := p[1]*c.Size + p[0]
		if seen[i] || face[i] != from {
			continue
		}
		seen[i] = true
		todo = append(todo, [2]int{p[0] + 1, p[1]}, [2]int{p[0] - 1, p[1]}, [2]int{p[0], p[1] + 1}, [2]int{p[0], p[1] - 1})
	}
	for i, fill := range seen {
		if fill {
			c.set(i%c.Size, i/c.Size, colour)
		}
	}
	c.keepIfChanged()
}

// Stamp lays a pattern over the whole face in one colour, as one step:
// the pattern's pixels take the colour, the others stay.
func (c *Canvas) Stamp(p Pattern, colour byte) {
	if p >= patterns {
		return
	}
	c.step()
	scale := c.Size / Small // a pattern's pixel is a 16 by 16 canvas's
	for y := 0; y < c.Size; y++ {
		for x := 0; x < c.Size; x++ {
			if p.On(x/scale, y/scale) {
				c.set(x, y, colour)
			}
		}
	}
	c.keepIfChanged()
}

// Clear paints the whole face one colour, as one step.
func (c *Canvas) Clear(colour byte) {
	c.step()
	f := c.facePixels()
	for i := range f {
		f[i] = colour
	}
	c.keepIfChanged()
}

// Resize changes the canvas size, as one step. Going up keeps the picture
// (each pixel becomes 2 by 2); going down keeps every other pixel, so a
// game asks first.
func (c *Canvas) Resize(size int) {
	if size == c.Size || (size != Small && size != Large) {
		return
	}
	c.step()
	old, faces := c.Block, c.Faces()
	c.Size, c.Pixels = size, make([]byte, size*size*faces)
	for f := 0; f < faces; f++ {
		for y := 0; y < size; y++ {
			for x := 0; x < size; x++ {
				ox, oy := x*old.Size/size, y*old.Size/size
				c.Pixels[f*size*size+y*size+x] = old.Pixels[f*old.Size*old.Size+oy*old.Size+ox]
			}
		}
	}
	c.keepIfChanged()
}

// SetSame chooses one face for all sides, or a top, a side and a bottom,
// as one step. Going to three faces starts each from the one face; going
// to one keeps the side.
func (c *Canvas) SetSame(same bool) {
	if same == c.Same {
		return
	}
	c.step()
	n := c.Size * c.Size
	if same {
		c.Pixels = bytes.Clone(c.Pixels[n : 2*n])
	} else {
		c.Pixels = append(append(bytes.Clone(c.Pixels), c.Pixels...), c.Pixels...)
	}
	c.Same, c.Face = same, min(c.Face, 1)
	if same {
		c.Face = 0
	}
	c.keepIfChanged()
}

// StartFrom paints the face from a picture, as one step: each pixel the
// nearest colour of the palette. rgba is TileSize by TileSize pixels, 4
// bytes each, as the atlas has a tile.
func (c *Canvas) StartFrom(rgba []byte) {
	if len(rgba) != TileSize*TileSize*4 {
		return
	}
	c.step()
	scale := TileSize / c.Size
	f := c.facePixels()
	for y := 0; y < c.Size; y++ {
		for x := 0; x < c.Size; x++ {
			var r, g, b, n int
			for py := y * scale; py < (y+1)*scale; py++ {
				for px := x * scale; px < (x+1)*scale; px++ {
					i := (py*TileSize + px) * 4
					r, g, b, n = r+int(rgba[i]), g+int(rgba[i+1]), b+int(rgba[i+2]), n+1
				}
			}
			f[y*c.Size+x] = Nearest(color.RGBA{uint8(r / n), uint8(g / n), uint8(b / n), 255})
		}
	}
	c.keepIfChanged()
}

// Nearest gives the colour of the palette nearest a colour.
func Nearest(want color.RGBA) byte {
	best, far := 0, 1<<30
	for i, c := range Palette {
		dr, dg, db := int(c.R)-int(want.R), int(c.G)-int(want.G), int(c.B)-int(want.B)
		if d := 3*dr*dr + 4*dg*dg + 2*db*db; d < far {
			best, far = i, d
		}
	}
	return byte(best)
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func sign(v int) int {
	switch {
	case v < 0:
		return -1
	case v > 0:
		return 1
	}
	return 0
}

// Pattern is a stamp's pattern.
type Pattern int

// The patterns (#297).
const (
	Stripes Pattern = iota
	Checker
	Bricks
	Dots
	Stars
	Hearts
	patterns // keep last
)

// PatternNames are the patterns' names, for their buttons.
var PatternNames = [patterns]string{"Stripes", "Checker", "Bricks", "Dots", "Stars", "Hearts"}

// stamps are the patterns as 8 by 8 masks, a row a byte, the left pixel
// the top bit. They repeat across the face.
var stamps = [patterns][8]byte{
	Stripes: {0b11000011, 0b10000111, 0b00001111, 0b00011110, 0b00111100, 0b01111000, 0b11110000, 0b11100001},
	Checker: {0xF0, 0xF0, 0xF0, 0xF0, 0x0F, 0x0F, 0x0F, 0x0F},
	Bricks:  {0xFF, 0x80, 0x80, 0x80, 0xFF, 0x08, 0x08, 0x08},
	Dots:    {0x00, 0x60, 0x60, 0x00, 0x00, 0x06, 0x06, 0x00},
	Stars:   {0x10, 0x10, 0xFE, 0x38, 0x6C, 0x44, 0x00, 0x00},
	Hearts:  {0x6C, 0xFE, 0xFE, 0x7C, 0x38, 0x10, 0x00, 0x00},
}

// On says whether a pattern colours a pixel of a 16 by 16 canvas.
func (p Pattern) On(x, y int) bool { return stamps[p][y%8]>>(7-x%8)&1 == 1 }

// Ghost gives the face as it would be with a line, or a rectangle's
// edge, between two cells: what a drag shows before it is let go. The
// canvas does not change.
func (c *Canvas) Ghost(from, to [2]int, colour byte, rect bool) []byte {
	g := &Canvas{Block: c.Block.clone(), Face: c.Face, Mirror: c.Mirror}
	if rect {
		g.Rect(from, to, colour)
	} else {
		g.Line(from, to, colour)
	}
	return g.facePixels()
}

// FacePixels gives the pixels of the face being painted, row by row: to
// draw, not to change.
func (c *Canvas) FacePixels() []byte { return c.facePixels() }

// SetFinish changes the finish, as one step.
func (c *Canvas) SetFinish(f Finish) {
	if f == c.Finish || f >= finishes {
		return
	}
	c.step()
	c.Finish = f
	c.keepIfChanged()
}
