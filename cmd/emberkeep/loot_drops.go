package main

import (
	"math"
	"slices"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/impact"
	"github.com/TysonLabs/emberkeep/internal/audio"
	"github.com/TysonLabs/emberkeep/internal/flycam"
	"github.com/TysonLabs/emberkeep/internal/loot"
	"github.com/TysonLabs/emberkeep/internal/lootdrop"
	"github.com/TysonLabs/emberkeep/internal/proto"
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
	// chimes and sounds are what is heard of what was dropped in this frame:
	// sounds are the pop and the landings.
	chimes []lootdrop.Chime
	sounds []lootSound
	worn   loot.Worn // what the demo compares with (groundCard)
	demo   lootDemo
}

// lootSound is a sound of a fountain beside its chimes.
type lootSound struct {
	event string
	at    float64 // when it is heard, on this game's clock
	pos   [3]float64
}

// dropLoot shows pieces that were thrown up together.
func (g *game) dropLoot(drops []lootdrop.Drop) {
	g.loot.drops = append(g.loot.drops, drops...)
	still := g.settings.ReducedMotion
	g.loot.chimes = append(g.loot.chimes, lootdrop.Chimes(drops, still)...)
	if at, from, ok := lootdrop.Pop(drops); ok {
		g.loot.sounds = append(g.loot.sounds, lootSound{"loot.fountain_pop", at, from})
	}
	if still {
		return // nothing falls
	}
	for _, d := range drops {
		g.loot.sounds = append(g.loot.sounds, lootSound{"loot.land", d.Touches(), d.To})
	}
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
	g.loot.chimes, g.loot.sounds = nil, nil // heard by now, if anything hears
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

// lootHeard is what the director keeps of loot.
type lootHeard struct {
	// waits are the pop and the landings still to come. Each is given when it
	// is due: the mixer counts a sound that waits as one that plays, so a
	// fountain's landings given together would push each other out.
	waits  []lootSound
	taken  bool                   // a piece was just picked up: its Found comes next
	carded map[lootdrop.Drop]bool // the pieces whose card was heard
}

// lootSteps are how much faster the pickup of each rarity plays: up a chord
// of D major, the rarer the higher.
var lootSteps = [loot.Rarities]float64{1, 1.26, 1.498, 2, 2.52}

// tookLoot is the answer to F on a piece.
func (d *director) tookLoot(g *game, e proto.LootNote) {
	if e.Note != proto.LootTaken {
		return
	}
	for _, l := range g.loot.drops {
		if r := l.Item.Rarity; l.ID == e.ID && r >= 0 && r < loot.Rarities {
			d.out.Cue(audio.Cue{Event: "loot.pickup", Pos: d.ears, Speed: lootSteps[r]})
			d.loots.taken = true
			return
		}
	}
}

// lootSounds plays what was just dropped, each sound at its moment, and the
// tick of a card that shows: once for a piece, so that a walk past many is
// not a rattle.
func (d *director) lootSounds(g *game, sc *scene) {
	now := g.now()
	d.loots.waits = slices.DeleteFunc(append(d.loots.waits, g.loot.sounds...), func(s lootSound) bool {
		if s.at > now {
			return false
		}
		d.out.Cue(audio.Cue{Event: s.event, Pos: up(s.pos, 0.5), Delay: s.at - now})
		return true
	})
	for _, c := range g.loot.chimes {
		d.out.Cue(audio.Cue{Event: "loot." + c.Rarity.ID(), Pos: up(c.Pos, 0.5), Delay: c.At - now, Gain: c.Gain})
	}
	if len(g.loot.drops) == 0 {
		d.loots.carded = nil
		return
	}
	if sc == nil || !g.showsLootCard(len(sc.telegraphs)) {
		return
	}
	if l, ok := g.lootCarded(&g.cam); ok && !d.loots.carded[l] {
		if d.loots.carded == nil {
			d.loots.carded = map[lootdrop.Drop]bool{}
		}
		d.loots.carded[l] = true
		d.here("loot.compare_show")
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
	d, ok := g.lootCarded(cam)
	return d.Item, ok
}

// lootCarded gives the drop whose card shows, and false for none.
func (g *game) lootCarded(cam *flycam.Camera) (lootdrop.Drop, bool) {
	if d, ok := g.lootHere(); ok {
		return d, true // the one F picks up
	}
	i := g.lootLookedOf(g.loot.drops, cam, g.loot.drawnAt)
	if i < 0 {
		return lootdrop.Drop{}, false
	}
	return g.loot.drops[i], true
}

// lootLookedOf gives which of some pieces is looked at, and -1 for none.
func (g *game) lootLookedOf(of []lootdrop.Drop, cam *flycam.Camera, now float64) int {
	fx, fy, fz := cam.Forward()
	return lootdrop.Looked(of, now, g.settings.ReducedMotion, g.player.Pos,
		[3]float64{float64(cam.X), float64(cam.Y), float64(cam.Z)}, [3]float64{float64(fx), float64(fy), float64(fz)})
}
