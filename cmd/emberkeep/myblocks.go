package main

import (
	"image"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/internal/atlas"
	"github.com/TysonLabs/emberkeep/internal/myblock"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/workshop"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// My Blocks (#297): every player's own painted blocks, as the server
// tells them, and their tiles in the atlas.

// learnMyBlock keeps what the server says a player's own block is now,
// and marks its tiles to paint again.
func (g *game) learnMyBlock(e proto.MyBlock) {
	id, ok := world.Custom(e.Who-1, e.Slot)
	if !ok {
		return
	}
	if e.Block.Size == 0 {
		delete(g.myBlocks, id)
	} else if e.Block.Check() == nil {
		if g.myBlocks == nil {
			g.myBlocks = map[world.BlockID]myblock.Block{}
		}
		g.myBlocks[id] = e.Block
	} else {
		glog.Printf("the server sent own block %d of player %d that is not one", e.Slot, e.Who)
		return
	}
	g.changedBlocks = append(g.changedBlocks, id)
}

// mine gives the player's own block in a slot, and whether it is painted.
func (g *game) mine(slot int) (world.BlockID, *myblock.Block) {
	id, ok := world.Custom(me-1, slot)
	if !ok {
		return world.Air, nil
	}
	if b, ok := g.myBlocks[id]; ok {
		return id, &b
	}
	return id, nil
}

// paintBlocks paints the tiles of the blocks that changed into the
// atlas, and puts the atlas on the card again once for them all. Call it
// once a frame, before drawing.
func (s *scene) paintBlocks(g *game) {
	if len(g.changedBlocks) == 0 || s.atlas.ID == 0 {
		return
	}
	for _, id := range g.changedBlocks {
		tiles, _ := id.CustomTiles()
		b, painted := g.myBlocks[id]
		for f, t := range tiles {
			var px []byte
			if painted {
				px = b.Tile(world.Face(f))
				s.customTiles[t] = px
			} else {
				delete(s.customTiles, t)
			}
			atlas.PaintTile(s.painted, t, px)
		}
	}
	g.changedBlocks = g.changedBlocks[:0]
	rl.UpdateTexture(s.atlas, s.painted)
	rl.GenTextureMipmaps(&s.atlas)
}

// overCustom paints the custom tiles the scene has on an atlas painted
// again (carving.Tint.Keep), and keeps it as the atlas on the card.
func (s *scene) overCustom(img *image.RGBA) {
	for t, px := range s.customTiles {
		atlas.PaintTile(img, t, px)
	}
	s.painted = img
}

// demoMyBlocks paints four blocks and builds with them in the workshop,
// for -workshop -demo -menu myblocks.
func (g *game) demoMyBlocks() {
	stripes, checker, bricks, faces := myblock.Blank(myblock.Small), myblock.Blank(myblock.Small), myblock.Blank(myblock.Large), myblock.Blank(myblock.Small)
	stripes.Name, checker.Name, bricks.Name, faces.Name = "Lava stripes", "Checker", "Red bricks", "Grassy"
	for i := range stripes.Pixels {
		x, y := i%16, i/16
		stripes.Pixels[i] = []byte{myblock.Red, myblock.Orange}[(x+y)/3%2]
		checker.Pixels[i] = []byte{myblock.White, 21}[(x/4+y/4)%2] // blue
	}
	for i := range bricks.Pixels {
		x, y := i%32, i/32
		bricks.Pixels[i] = myblock.Red
		if y%8 == 7 || (x+y/8%2*8)%16 == 15 {
			bricks.Pixels[i] = 1 // light grey mortar
		}
	}
	bricks.Finish = myblock.Speckled
	faces.Same, faces.Finish = false, myblock.Outlined
	faces.Pixels = make([]byte, 3*16*16)
	for i := range faces.Pixels {
		switch face, y := i/256, i%256/16; {
		case face == 0 || (face == 1 && y < 4):
			faces.Pixels[i] = 15 // green
		default:
			faces.Pixels[i] = 29 // brown
		}
	}
	at := [3]int{workshop.Min + 13, workshop.Floor, workshop.Min + 8}
	for slot, b := range []myblock.Block{stripes, checker, bricks, faces} {
		g.tell(proto.PaintBlock{Slot: slot, Block: b})
		id, _ := world.Custom(me-1, slot)
		g.tell(proto.Place{Cell: [3]int{at[0] + 3*slot, at[1], at[2]}, Size: 2, Block: id})
		g.tell(proto.Place{Cell: [3]int{at[0] + 3*slot, at[1] + 2, at[2]}, Size: 2, Block: id})
	}
}
