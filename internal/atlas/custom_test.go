package atlas

import (
	"image/color"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/world"
)

func TestTheAtlasHoldsEveryCustomTile(t *testing.T) {
	if tilesPerRow*tilesPerRow < int(world.TileTotal) {
		t.Fatalf("the atlas holds %d tiles, not %d", tilesPerRow*tilesPerRow, world.TileTotal)
	}
	last := world.TileTotal - 1
	if x, y := origin(last); x == 0 && y == 0 {
		t.Error("the last custom tile is drawn as the missing one")
	}
	if Size>>MaxMipLevel < tilesPerRow {
		t.Error("the last mipmap level blends tiles")
	}
}

func TestACustomTileIsPaintedAndUnpainted(t *testing.T) {
	img := Image(nil)
	b, _ := world.Custom(5, 3)
	tiles, _ := b.CustomTiles()
	ox, oy := origin(tiles[1])
	before := img.RGBAAt(ox+5, oy+5)
	red := make([]byte, TileSize*TileSize*4)
	for i := 0; i < len(red); i += 4 {
		red[i], red[i+3] = 200, 255
	}
	PaintTile(img, tiles[1], red)
	if c := img.RGBAAt(ox+5, oy+5); c.R != 200 || c.G != 0 {
		t.Fatalf("the painted tile is %v", c)
	}
	if c := img.RGBAAt(ox+TileSize+5, oy+5); c == (color.RGBA{200, 0, 0, 255}) {
		t.Error("the tile beside it was painted")
	}
	PaintTile(img, tiles[1], nil)
	if c := img.RGBAAt(ox+5, oy+5); c != before {
		t.Errorf("unpainted, the tile is %v, want %v", c, before)
	}
	grass := img.RGBAAt(origin(world.TileGrassTop))
	PaintTile(img, world.TileGrassTop, red)
	if img.RGBAAt(origin(world.TileGrassTop)) != grass {
		t.Error("a built-in tile was painted over")
	}
}

func TestTilePixelsGivesWhatPaintTilePainted(t *testing.T) {
	img := Image(nil)
	b, _ := world.Custom(0, 0)
	tiles, _ := b.CustomTiles()
	px := make([]byte, TileSize*TileSize*4)
	for i := range px {
		px[i] = byte(i * 7)
	}
	PaintTile(img, tiles[0], px)
	if got := TilePixels(img, tiles[0]); string(got) != string(px) {
		t.Error("the tile read back is not the one painted")
	}
}
