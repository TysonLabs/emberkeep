package myblock

import (
	"errors"
	"image/color"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/world"
)

func TestOrangeAndRedArePaintable(t *testing.T) {
	r, o := Palette[Red], Palette[Orange]
	if r.R < 0xC0 || r.G > 0x60 || o.R < 0xC0 || o.G < 0x60 || o.G > 0xA0 || o.B > 0x40 {
		t.Errorf("red is %v and orange %v", r, o)
	}
	seen := map[[3]uint8]bool{}
	for i, c := range Palette {
		if seen[[3]uint8{c.R, c.G, c.B}] || c.A != 255 {
			t.Errorf("colour %d is %v: a repeat, or see-through", i, c)
		}
		seen[[3]uint8{c.R, c.G, c.B}] = true
	}
}

func TestABlockIsChecked(t *testing.T) {
	good := Blank(Small)
	if err := good.Check(); err != nil {
		t.Fatal(err)
	}
	three := Block{Size: Large, Pixels: make([]byte, 3*Large*Large)}
	if err := three.Check(); err != nil {
		t.Fatal(err)
	}
	for name, b := range map[string]Block{
		"a size that is not a canvas": {Size: 8, Same: true, Pixels: make([]byte, 64)},
		"too few pixels":              {Size: Small, Same: true, Pixels: make([]byte, 255)},
		"one face for three":          {Size: Small, Pixels: make([]byte, 256)},
		"a colour past the palette":   {Size: Small, Same: true, Pixels: append(make([]byte, 255), byte(len(Palette)))},
		"a finish there is not":       {Size: Small, Same: true, Finish: finishes, Pixels: make([]byte, 256)},
	} {
		if err := b.Check(); !errors.Is(err, ErrBlock) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestTilesArePaintedFromThePixels(t *testing.T) {
	b := Blank(Small)
	b.Pixels[0] = Red          // top left: a 2 by 2 square of the tile
	b.Pixels[16*16-1] = Orange // bottom right
	tile := b.Tile(world.FaceSide)
	at := func(x, y int) [3]byte { i := (y*TileSize + x) * 4; return [3]byte{tile[i], tile[i+1], tile[i+2]} }
	red, orange, white := Palette[Red], Palette[Orange], Palette[White]
	for _, p := range [][2]int{{0, 0}, {1, 1}} {
		if at(p[0], p[1]) != [3]byte{red.R, red.G, red.B} {
			t.Errorf("pixel %v is %v", p, at(p[0], p[1]))
		}
	}
	if at(2, 0) != [3]byte{white.R, white.G, white.B} || at(31, 31) != [3]byte{orange.R, orange.G, orange.B} {
		t.Error("a 16 by 16 picture is not drawn 2 by 2 a pixel")
	}

	faces := Block{Size: Large, Pixels: make([]byte, 3*Large*Large)}
	faces.Pixels[Large*Large] = Red // the side's first pixel
	if s, top := faces.Tile(world.FaceSide), faces.Tile(world.FaceTop); s[0] != red.R || top[0] != white.R {
		t.Error("the faces are not each their own")
	}

	b.Finish = Outlined
	if edge, mid := b.Tile(world.FaceTop), b.Tile(world.FaceTop); edge[4*TileSize*16] >= white.R || mid[(16*TileSize+16)*4] != white.R {
		t.Error("an outlined face has no darker edge")
	}
	b.Finish = Speckled
	sp := b.Tile(world.FaceTop)
	if string(sp) != string(b.Tile(world.FaceTop)) {
		t.Error("a speckled tile is not the same each time")
	}
	differ := false
	for i := 4; i < len(sp); i += 4 {
		differ = differ || sp[i] != sp[0]
	}
	if !differ {
		t.Error("a speckled tile has no speckles")
	}
}

func TestThePaletteIsThirtyTwoWithDarkPinkLast(t *testing.T) {
	// Design (#297): 32 colours, eight a row; dark pink was added at the end
	// so pictures painted before keep their colours.
	if len(Palette) != 32 {
		t.Fatalf("%d colours, want 32", len(Palette))
	}
	if Palette[31] != (color.RGBA{0x9E, 0x2A, 0x6B, 255}) || Palette[Red] != (color.RGBA{0xD6, 0x3A, 0x2F, 255}) {
		t.Errorf("the colours moved: 31 is %v, red is %v", Palette[31], Palette[Red])
	}
}
