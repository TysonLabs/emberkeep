package atlas

import (
	"image"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/world"
)

func TestUVsAreSeparateTiles(t *testing.T) {
	type rect struct{ u0, v0, u1, v1 float32 }
	var seen []rect
	for tile := world.Tile(0); tile < world.TileCount; tile++ {
		u0, v0, u1, v1 := UV(tile)
		if u0 < 0 || v0 < 0 || u1 > 1 || v1 > 1 || u0 >= u1 || v0 >= v1 {
			t.Fatalf("tile %d: bad rectangle (%v,%v)-(%v,%v)", tile, u0, v0, u1, v1)
		}
		// Just under one tile wide: the inset must not eat the texture.
		if w := (u1 - u0) * Size; w < TileSize-1 || w >= TileSize {
			t.Errorf("tile %d: width %v pixels, want just under %d", tile, w, TileSize)
		}
		for i, r := range seen {
			if u0 < r.u1 && r.u0 < u1 && v0 < r.v1 && r.v0 < v1 {
				t.Errorf("tile %d overlaps tile %d", tile, i)
			}
		}
		seen = append(seen, rect{u0, v0, u1, v1})
	}
}

func TestMaxMipLevelIsOnePixelPerTile(t *testing.T) {
	if got := TileSize >> MaxMipLevel; got != 1 {
		t.Errorf("a tile is %d pixels wide at mip level %d, want exactly 1", got, MaxMipLevel)
	}
}

func TestUnknownTileIsMissing(t *testing.T) {
	au0, av0, au1, av1 := UV(world.TileTotal + 3)
	bu0, bv0, bu1, bv1 := UV(world.TileMissing)
	if au0 != bu0 || av0 != bv0 || au1 != bu1 || av1 != bv1 {
		t.Error("an undefined tile does not map to the missing tile")
	}
}

// tilePixels returns the pixels of one tile, read through its UV rectangle so
// the test covers UV and Image together.
func tilePixels(img *image.RGBA, tile world.Tile) []uint8 {
	u0, v0, _, _ := UV(tile)
	ox, oy := int(u0*Size), int(v0*Size)
	var out []uint8
	for y := 0; y < TileSize; y++ {
		i := img.PixOffset(ox, oy+y)
		out = append(out, img.Pix[i:i+TileSize*4]...)
	}
	return out
}

// shares are design's tints of the exposed tiles (data/effects/carve.json).
var shares = map[world.Tile]float64{world.TileSandExposed: -0.12, world.TileDirtExposed: -0.10, world.TileStoneExposed: 0.08}

func TestImage(t *testing.T) {
	img := Image(shares)
	if b := img.Bounds(); b.Dx() != Size || b.Dy() != Size {
		t.Fatalf("atlas is %dx%d, want %dx%d", b.Dx(), b.Dy(), Size, Size)
	}
	for i := 3; i < len(img.Pix); i += 4 {
		if img.Pix[i] != 255 {
			t.Fatalf("pixel %d is not opaque", i/4)
		}
	}
	tiles := map[world.Tile][]uint8{}
	for tile := world.Tile(0); tile < world.TileCount; tile++ {
		px := tilePixels(img, tile)
		colours := map[[3]uint8]bool{}
		for i := 0; i < len(px); i += 4 {
			colours[[3]uint8{px[i], px[i+1], px[i+2]}] = true
		}
		if len(colours) < 2 {
			t.Errorf("tile %d is a single flat colour", tile)
		}
		for other, opx := range tiles {
			if string(opx) == string(px) {
				t.Errorf("tile %d is identical to tile %d", tile, other)
			}
		}
		tiles[tile] = px
	}
}

func TestGrassSideHasGrassOnTop(t *testing.T) {
	img := Image(nil)
	px := tilePixels(img, world.TileGrassSide)
	greener := func(row int) int {
		n := 0
		for x := 0; x < TileSize; x++ {
			i := (row*TileSize + x) * 4
			if px[i+1] > px[i] { // green above red
				n++
			}
		}
		return n
	}
	if got := greener(0); got != TileSize {
		t.Errorf("top row has %d green pixels, want %d", got, TileSize)
	}
	if got := greener(TileSize - 1); got != 0 {
		t.Errorf("bottom row has %d green pixels, want 0 (dirt)", got)
	}
}

func TestEveryTileHasAPainter(t *testing.T) {
	for tile := world.Tile(0); tile < world.TileCount; tile++ {
		if _, exposed := tile.MadeFrom(); painters[tile] == nil && !exposed {
			t.Errorf("tile %d has no painter, so it would draw as missing", tile)
		}
	}
	if int(world.TileCount) > tilesPerRow*tilesPerRow {
		t.Errorf("%d tiles do not fit in a %d×%d atlas", world.TileCount, tilesPerRow, tilesPerRow)
	}
}

func TestUnusedCellsAreFiller(t *testing.T) {
	if int(world.TileTotal) >= tilesPerRow*tilesPerRow {
		t.Skip("the atlas is full, so there are no unused cells")
	}
	img := Image(nil)
	want := img.RGBAAt(Size-1, Size-1) // the last cell is unused
	if want.R == 255 && want.B == 255 {
		t.Fatalf("unused cells are magenta (%v); they tint the small mipmaps", want)
	}
	for cell := int(world.TileTotal); cell < tilesPerRow*tilesPerRow; cell++ {
		ox, oy := cell%tilesPerRow*TileSize, cell/tilesPerRow*TileSize
		for _, p := range [][2]int{{0, 0}, {TileSize - 1, TileSize - 1}, {7, 19}} {
			if got := img.RGBAAt(ox+p[0], oy+p[1]); got != want {
				t.Fatalf("unused cell %d pixel %v = %v, want the filler %v", cell, p, got, want)
			}
		}
	}
}

// TestBuildingTilesHaveSeams checks that planks and brick are not flat: the
// seam rows are clearly darker or lighter than the rows beside them.
func TestBuildingTilesHaveSeams(t *testing.T) {
	img := Image(nil)
	row := func(tile world.Tile, py int) float64 {
		ox, oy := origin(tile)
		sum := 0.0
		for px := 0; px < TileSize; px++ {
			c := img.RGBAAt(ox+px, oy+py)
			sum += float64(c.R) + float64(c.G) + float64(c.B)
		}
		return sum / TileSize / 3
	}
	if seam, board := row(world.TilePlanks, 7), row(world.TilePlanks, 3); !(seam < board*0.8) {
		t.Errorf("planks: the seam row is %v and a board row %v, want the seam clearly darker", seam, board)
	}
	if mortar, stone := row(world.TileBrick, 15), row(world.TileBrick, 11); !(mortar > stone*1.15) {
		t.Errorf("brick: the mortar row is %v and a stone row %v, want the mortar clearly paler", mortar, stone)
	}
}

func TestATilesAverageIsItsOwnColour(t *testing.T) {
	grass, sand, stone := Average(world.TileGrassTop), Average(world.TileSand), Average(world.TileStone)
	if !(grass.G > grass.R && grass.G > grass.B) {
		t.Errorf("grass averages %v, not green", grass)
	}
	if !(sand.R > sand.B && sand.G > sand.B) {
		t.Errorf("sand averages %v, not sandy", sand)
	}
	if d := int(stone.R) - int(stone.B); d > 20 || d < -20 {
		t.Errorf("stone averages %v, not grey", stone)
	}
	if Average(world.Tile(250)) != Average(world.TileMissing) {
		t.Error("an unknown tile does not average as the missing one")
	}
	for _, c := range []interface{ RGBA() (r, g, b, a uint32) }{grass, sand, stone} {
		if _, _, _, a := c.RGBA(); a != 0xffff {
			t.Error("an average is not opaque")
		}
	}
}

// TestExposedTilesAreTinted: an exposed tile is the tile it is made from,
// each channel darker or lighter by its share; with no share it is the
// same.
func TestExposedTilesAreTinted(t *testing.T) {
	plain, tinted := Image(nil), Image(shares)
	for _, tile := range []world.Tile{world.TileSandExposed, world.TileDirtExposed, world.TileStoneExposed} {
		from, ok := tile.MadeFrom()
		if !ok {
			t.Fatalf("tile %d is not made from another", tile)
		}
		base := tilePixels(plain, from)
		if got := tilePixels(plain, tile); string(got) != string(base) {
			t.Errorf("tile %d with no share differs from tile %d", tile, from)
		}
		got := tilePixels(tinted, tile)
		var sumBase, sumGot float64
		for i := 0; i < len(base); i += 4 {
			for c := 0; c < 3; c++ {
				sumBase += float64(base[i+c])
				sumGot += float64(got[i+c])
			}
		}
		if ratio := sumGot / sumBase; ratio < 1+shares[tile]-0.01 || ratio > 1+shares[tile]+0.01 {
			t.Errorf("tile %d is %.3f of tile %d, want %.2f", tile, ratio, from, 1+shares[tile])
		}
	}
}
