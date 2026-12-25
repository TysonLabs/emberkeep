package main

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/impact"
	"github.com/TysonLabs/emberkeep/internal/audio"
	"github.com/TysonLabs/emberkeep/internal/flycam"
	"github.com/TysonLabs/emberkeep/internal/loot"
	"github.com/TysonLabs/emberkeep/internal/lootdrop"
)

// Loot on the ground (#604, docs/ui.md): pieces that pop up, fly and lie,
// each under a beam of light in its rarity's colour, with its chime and its
// card. How they fly is package lootdrop's, the light cmd/internal/impact's
// (loot.go), the card loot_card.go's. The server sends it (loot_take.go), and
// so does -loot-demo (loot_demo.go).

// lootSeen is the loot on the ground as this game knows it.
type lootSeen struct {
	drops   []lootdrop.Drop
	drawnAt float64 // use the same instant for the pieces and their card
	// chimes are the sounds of what was dropped in this frame.
	chimes []lootdrop.Chime
	worn   loot.Worn // what the demo compares with (groundCard)
	demo   lootDemo
}

// dropLoot shows pieces that were thrown up together.
func (g *game) dropLoot(drops []lootdrop.Drop) {
	g.loot.drops = append(g.loot.drops, drops...)
	g.loot.chimes = append(g.loot.chimes, lootdrop.Chimes(drops, g.settings.ReducedMotion)...)
}

// lootShown is one piece as it is drawn.
type lootShown struct {
	item  loot.Item
	pose  lootdrop.Pose
	light impact.LootLight
}

// lootNow gives the pieces to draw at a time on this game's clock.
func (g *game) lootNow(now float64) []lootShown {
	g.loot.drawnAt = now
	g.loot.chimes = nil // heard by now, if anything hears
	if len(g.loot.drops) == 0 {
		return nil
	}
	out := make([]lootShown, 0, len(g.loot.drops))
	for _, d := range g.loot.drops {
		p := d.Pose(now, g.settings.ReducedMotion)
		if !p.Out {
			continue
		}
		out = append(out, lootShown{item: d.Item, pose: p, light: impact.LootLight{
			Rarity: d.Item.Rarity, At: d.To, Lies: p.Lies, Since: p.Since, From: d.From, Popped: now - d.At, Seed: d.Seed,
		}})
	}
	return out
}

// lootSounds plays the chimes of what was just dropped, each at its moment.
func (d *director) lootSounds(g *game) {
	now := g.now()
	for _, c := range g.loot.chimes {
		d.out.Cue(audio.Cue{Event: "loot." + c.Rarity.ID(), Pos: up(c.Pos, 0.5), Delay: c.At - now, Gain: c.Gain})
	}
}

// lootSolid is how near a piece is drawn, in blocks: past that its beam
// alone shows where it lies.
const lootSolid = 60.0

// drawLootPieces draws the pieces themselves, with the solid things.
func (s *scene) drawLootPieces(lens rl.Camera3D) {
	eye := lens.Position
	for _, l := range s.loot {
		if far := math.Hypot(l.pose.At[0]-float64(eye.X), l.pose.At[2]-float64(eye.Z)); far > lootSolid {
			continue
		}
		drawLootPiece(l.item, l.pose)
	}
}

// drawLootLights draws the beams, sparkles and pops.
func (s *scene) drawLootLights(lens rl.Camera3D) {
	lights := make([]impact.LootLight, len(s.loot))
	for i, l := range s.loot {
		lights[i] = l.light
	}
	impact.DrawLoot(lens, &s.frames, lights)
}

// lootLooked gives the piece whose card shows, and false for none.
func (g *game) lootLooked(cam *flycam.Camera) (loot.Item, bool) {
	if d, ok := g.lootHere(); ok {
		return d.Item, true // the one F picks up
	}
	i := g.lootLookedOf(g.loot.drops, cam, g.loot.drawnAt)
	if i < 0 {
		return loot.Item{}, false
	}
	return g.loot.drops[i].Item, true
}

// lootLookedOf gives which of some pieces is looked at, and -1 for none.
func (g *game) lootLookedOf(of []lootdrop.Drop, cam *flycam.Camera, now float64) int {
	fx, fy, fz := cam.Forward()
	return lootdrop.Looked(of, now, g.settings.ReducedMotion, g.player.Pos,
		[3]float64{float64(cam.X), float64(cam.Y), float64(cam.Z)}, [3]float64{float64(fx), float64(fy), float64(fz)})
}
