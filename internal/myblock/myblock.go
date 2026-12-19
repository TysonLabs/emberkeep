// Package myblock is a player's own painted block (My Blocks, #297): its
// name, its picture and how the picture becomes the block's atlas tiles.
// The game, the server and the save all use it, so it must not import a
// graphics library.
//
// A picture is stored as colours from Palette, one byte a pixel, so a
// block is small to save and send, and only the game's own colours can be
// used. A finish is applied when the tiles are painted, not stored in the
// pixels.
package myblock

import (
	"errors"
	"fmt"
	"image/color"

	"github.com/TysonLabs/emberkeep/internal/world"
)

// The two canvas sizes: 16 by 16 is the default; each of its pixels is 2
// by 2 pixels of the 32 by 32 tile.
const (
	Small = 16
	Large = 32
)

// TileSize is the size of a block tile, as the atlas has it.
const TileSize = 32

// Finish is how a block's tiles are painted from its pixels.
type Finish uint8

// The finishes.
const (
	Matte    Finish = iota // the colours as painted
	Speckled               // each pixel a little lighter or darker
	Outlined               // a darker line round each face
	finishes               // keep last
)

// Block is one painted block. Pixels holds the faces one after the other,
// each Size*Size pixels, row by row from the top: one face when Same is
// true, used on every side; otherwise the top, the side and the bottom.
type Block struct {
	Name   string
	Size   int
	Same   bool
	Finish Finish
	Pixels []byte
}

// Faces is how many faces the block's pixels hold: 1 or 3.
func (b *Block) Faces() int {
	if b.Same {
		return 1
	}
	return 3
}

// ErrBlock is wrapped by every error about a block that is not one.
var ErrBlock = errors.New("myblock: not a block")

// Check reports whether the block's picture is one a player may have. Its
// name is checked by the server, as a blueprint's is.
func (b *Block) Check() error {
	bad := func(why string, args ...any) error {
		return fmt.Errorf("%w: %s", ErrBlock, fmt.Sprintf(why, args...))
	}
	switch {
	case b.Size != Small && b.Size != Large:
		return bad("its size is %d", b.Size)
	case b.Finish >= finishes:
		return bad("there is no finish %d", b.Finish)
	case len(b.Pixels) != b.Size*b.Size*b.Faces():
		return bad("it has %d pixels", len(b.Pixels))
	}
	for _, c := range b.Pixels {
		if int(c) >= len(Palette) {
			return bad("there is no colour %d", c)
		}
	}
	return nil
}

// face gives the pixels of one face.
func (b *Block) face(f world.Face) []byte {
	n := b.Size * b.Size
	if b.Same {
		return b.Pixels[:n]
	}
	return b.Pixels[int(f)*n : (int(f)+1)*n]
}

// Tile paints one face of the block as a TileSize by TileSize tile, row
// by row from the top, 4 bytes (RGBA) a pixel. The block must pass Check.
func (b *Block) Tile(f world.Face) []byte {
	out := make([]byte, 0, TileSize*TileSize*4)
	face, scale := b.face(f), TileSize/b.Size
	for y := 0; y < TileSize; y++ {
		for x := 0; x < TileSize; x++ {
			c := Palette[face[(y/scale)*b.Size+x/scale]]
			c = b.finish(c, x, y, int(f))
			out = append(out, c.R, c.G, c.B, 255)
		}
	}
	return out
}

func (b *Block) finish(c color.RGBA, x, y, face int) color.RGBA {
	switch b.Finish {
	case Speckled:
		// The same speckle for the same pixel every time, so every game
		// paints the same tile.
		n := uint32(x)*374761393 + uint32(y)*668265263 + uint32(face)*2246822519
		n = (n ^ n>>13) * 1274126177
		return shade(c, 0.88+float64(n>>16&0xff)/255*0.24)
	case Outlined:
		if x == 0 || y == 0 || x == TileSize-1 || y == TileSize-1 {
			return shade(c, 0.55)
		}
	}
	return c
}

func shade(c color.RGBA, s float64) color.RGBA {
	ch := func(v uint8) uint8 {
		f := float64(v) * s
		if f > 255 {
			return 255
		}
		return uint8(f)
	}
	return color.RGBA{ch(c.R), ch(c.G), ch(c.B), 255}
}

// Blank gives an empty block of the size: every pixel white.
func Blank(size int) Block {
	return Block{Size: size, Same: true, Pixels: make([]byte, size*size)}
}
