package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/build"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// The Guide's "What should I do?" page (#296): cards with a picture and a
// line of what to try. Pure inspiration: nothing is locked or required.
// A card's picture is a small build drawn like a blueprint's thumbnail,
// or an icon. The words are drafts for the Player Experience lead.

// idea is one card.
type idea struct {
	title, text string
	icon        string       // the picture when there is no build
	shape       *build.Shape // the picture's build, made once (ideaShapes)
}

// ideas are the cards, top to bottom.
var ideas = []idea{
	{title: "Build a tower", text: "Stack blocks as high as you like. Try a different block for the top."},
	{title: "Make tiny furniture", text: "Press T until the brush is 1/8 of a block. Then build a chair or a table."},
	{title: "Build a house", text: "In your workshop, build half a house. Then click Mirror X to finish it."},
	{title: "Try Sparring", text: "At the training grounds, stand in the gold ring. Beat your best score!", icon: "target"},
}

// ideaShapes gives the builds of the cards' pictures, in the order of
// ideas, nil for a card with an icon. They are made the first time.
func ideaShapes() []*build.Shape {
	if ideas[0].shape == nil {
		for i, w := range []*world.World{ideaTower(), ideaChair(), ideaHouse(), nil} {
			if w != nil {
				ideas[i].shape, _ = build.ReadBlueprint(w.AppendChunk(nil, 0, 0, 0))
			}
		}
	}
	out := make([]*build.Shape, len(ideas))
	for i := range ideas {
		out[i] = ideas[i].shape
	}
	return out
}

// ideaAt is where the cards' builds start in their chunk: away from its
// low sides, which are the world's edge, where faces are not drawn.
const ideaAt = 8

// ideaTower is a tower of brick two blocks across, with a top of planks.
func ideaTower() *world.World {
	w := new(world.World)
	for y := 0; y < 7; y++ {
		b := world.Brick
		if y == 6 {
			b = world.Planks
		}
		for _, c := range [4][2]int{{0, 0}, {1, 0}, {0, 1}, {1, 1}} {
			w.Set(ideaAt+c[0], y, ideaAt+c[1], b)
		}
	}
	return w
}

// ideaChair is a chair of small cubes in one block: four legs, a seat
// and a back.
func ideaChair() *world.World {
	w := new(world.World)
	const n = world.Parts
	w.PutPieces(ideaAt, 0, ideaAt, world.Planks, func(x, y, z int) bool {
		leg := (x == 1 || x == n-2) && (z == 1 || z == n-2) && y < 4
		seat := y == 4 && x >= 1 && x <= n-2 && z >= 1 && z <= n-2
		back := z == n-2 && x >= 1 && x <= n-2 && y > 4
		return leg || seat || back
	})
	return w
}

// ideaHouse is a little house: stone walls with a door, under a roof of
// planks.
func ideaHouse() *world.World {
	w := new(world.World)
	const wide, deep, high = 6, 5, 3
	for y := 0; y < high; y++ {
		for z := 0; z < deep; z++ {
			for x := 0; x < wide; x++ {
				wall := x == 0 || x == wide-1 || z == 0 || z == deep-1
				door := z == 0 && (x == 2 || x == 3) && y < 2
				if wall && !door {
					w.Set(ideaAt+x, y, ideaAt+z, world.Stone)
				}
			}
		}
	}
	for z := -1; z <= deep; z++ {
		for x := -1; x <= wide; x++ {
			w.Set(ideaAt+x, high, ideaAt+z, world.Planks) // the roof reaches past the walls
		}
	}
	return w
}

// Card sizes, in design units.
const (
	ideaTall = 84
	ideaGap  = 8
	ideaPic  = 64
)

// drawIdeas draws the cards from (x, y), wide across.
func (s *scene) drawIdeas(x, y, wide float32) {
	k := s.hud
	shapes := ideaShapes()
	for i, c := range ideas {
		r := ui.Rect{X: x, Y: y, W: wide, H: ideaTall}
		k.PlainPanel(r)
		pic := ui.Rect{X: r.X + 10, Y: r.Y + (ideaTall-ideaPic)/2, W: ideaPic, H: ideaPic}
		if draw := s.thumbDraw(shapes[i]); draw != nil {
			k.Slot(pic, ui.Slot{Draw: draw})
		} else {
			k.Slot(pic, ui.Slot{Draw: func(rl.Rectangle) {}})
			k.Icon(pic.X+12, pic.Y+12, ideaPic-24, ui.IconNamed(c.icon), ui.Gold)
		}
		tx := pic.X + ideaPic + 14
		k.Label(tx, r.Y+12, c.title, ui.Heading, ui.Strong, ui.Gold)
		ly := r.Y + 12 + float32(ui.Heading) + 8
		for _, line := range ui.Wrap(c.text, r.X+r.W-12-tx, func(t string) float32 { return k.Measure(t, ui.Small, ui.Plain) }) {
			k.Label(tx, ly, line, ui.Small, ui.Plain, ui.Text)
			ly += float32(ui.Small) + 4
		}
		y += ideaTall + ideaGap
	}
}
