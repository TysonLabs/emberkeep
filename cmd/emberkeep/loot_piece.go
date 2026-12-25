package main

import (
	"image/color"
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/impact"
	"github.com/TysonLabs/emberkeep/internal/loot"
	"github.com/TysonLabs/emberkeep/internal/lootdrop"
)

// lootBox is one box of a placeholder: its middle and its size, in blocks.
// trim is the part in the rarity's colour.
type lootBox struct {
	x, y, z, w, h, d float32
	trim             bool
}

// lootBoxes are the placeholders' shapes, by slot, lying on the ground.
var lootBoxes = [loot.Slots][]lootBox{
	loot.Helm:     {{0, 0.25, 0, 0.6, 0.5, 0.6, false}, {0, 0.52, 0, 0.16, 0.12, 0.64, true}},
	loot.Chest:    {{0, 0.12, 0, 0.8, 0.24, 0.7, false}, {0, 0.25, 0, 0.3, 0.06, 0.5, true}},
	loot.Legs:     {{-0.18, 0.1, 0, 0.26, 0.2, 0.8, false}, {0.18, 0.1, 0, 0.26, 0.2, 0.8, false}, {0, 0.12, -0.36, 0.66, 0.26, 0.14, true}},
	loot.Boots:    {{-0.2, 0.2, 0, 0.24, 0.4, 0.3, false}, {0.2, 0.2, 0, 0.24, 0.4, 0.3, false}, {-0.2, 0.08, 0.18, 0.26, 0.16, 0.3, true}, {0.2, 0.08, 0.18, 0.26, 0.16, 0.3, true}},
	loot.Gloves:   {{-0.2, 0.1, 0, 0.26, 0.2, 0.4, false}, {0.2, 0.1, 0, 0.26, 0.2, 0.4, false}, {-0.2, 0.11, -0.2, 0.3, 0.24, 0.12, true}, {0.2, 0.11, -0.2, 0.3, 0.24, 0.12, true}},
	loot.Cape:     {{0, 0.06, 0, 0.7, 0.12, 0.9, false}, {0, 0.08, -0.42, 0.74, 0.16, 0.12, true}},
	loot.Amulet:   {{0, 0.04, 0, 0.5, 0.06, 0.5, false}, {0, 0.1, 0.2, 0.2, 0.18, 0.2, true}},
	loot.Ring:     {{0, 0.06, 0, 0.36, 0.12, 0.36, false}, {0, 0.16, 0, 0.16, 0.14, 0.16, true}},
	loot.MainHand: {{0, 0.06, 0.15, 0.16, 0.1, 1.0, false}, {0, 0.07, -0.36, 0.44, 0.14, 0.12, true}, {0, 0.06, -0.52, 0.1, 0.1, 0.24, false}},
	loot.OffHand:  {{0, 0.08, 0, 0.7, 0.14, 0.8, false}, {0, 0.16, 0, 0.24, 0.1, 0.24, true}},
}

// The placeholders' own colours.
var (
	lootPlain = color.RGBA{0x8A, 0x8E, 0x9C, 0xFF}
	lootEdge  = color.RGBA{0x2A, 0x2D, 0x38, 0xFF}
)

// drawLootPiece draws one piece as it flies or lies: Design's model of it
// (figure.Lying), or a simple shape for its slot where there is none yet.
func drawLootPiece(it loot.Item, p lootdrop.Pose) {
	if it.Slot < 0 || it.Slot >= loot.Slots {
		return
	}
	if l := lyingPiece(it); l != nil {
		l.Draw(p.At, p.Yaw, p.Tumble)
		return
	}
	rl.PushMatrix()
	rl.Translatef(float32(p.At[0]), float32(p.At[1]), float32(p.At[2]))
	rl.Rotatef(float32(-p.Yaw*180/math.Pi), 0, 1, 0)
	if p.Tumble != 0 { // about its middle, not its foot
		rl.Translatef(0, 0.2, 0)
		rl.Rotatef(float32(p.Tumble*180/math.Pi), 1, 0, 0)
		rl.Translatef(0, -0.2, 0)
	}
	for _, b := range lootBoxes[it.Slot] {
		c := lootPlain
		if b.trim {
			c = impact.LootColour(it.Rarity)
		}
		rl.DrawCube(rl.NewVector3(b.x, b.y, b.z), b.w, b.h, b.d, c)
		rl.DrawCubeWires(rl.NewVector3(b.x, b.y, b.z), b.w, b.h, b.d, lootEdge)
	}
	rl.PopMatrix()
}
