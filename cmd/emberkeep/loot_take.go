package main

import (
	"fmt"
	"math"
	"os"
	"slices"

	"github.com/TysonLabs/emberkeep/cmd/internal/figure"
	"github.com/TysonLabs/emberkeep/internal/gear"
	"github.com/TysonLabs/emberkeep/internal/loot"
	"github.com/TysonLabs/emberkeep/internal/lootdrop"
	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The server's loot on the ground (#604): what it tells of, and picking it up
// with F.

// lootAt is how near a piece must lie for F to pick it up, a little less
// than what the server allows.
const lootAt = 3.5

// learnLoot shows what dropped for this keeper.
func (g *game) learnLoot(e proto.LootDropped) {
	drops := make([]lootdrop.Drop, len(e.Drops))
	for i, d := range e.Drops {
		drops[i] = lootdrop.Drop{ID: d.ID, Item: d.Item, From: e.From, To: d.To, At: d.At, Seed: d.Seed}
	}
	g.dropLoot(drops)
}

// lootNote takes what became of a piece away from the ground, or says why it
// still lies there. What was found comes as toasts of its own (learnFound).
func (g *game) lootNote(e proto.LootNote) {
	switch e.Note {
	case proto.LootFull:
		g.say("Your backpack is full! Make room first.")
		return
	case proto.LootFar:
		g.say("Step closer to pick it up.")
		return
	case proto.LootKept:
		g.say("Your loot is in your backpack!")
	}
	g.loot.drops = slices.DeleteFunc(g.loot.drops, func(d lootdrop.Drop) bool { return d.ID == e.ID })
}

// lootHere gives the piece that F picks up: of those near the one aimed at,
// else the nearest. The demo's cannot be picked up.
func (g *game) lootHere() (lootdrop.Drop, bool) {
	if len(g.loot.drops) == 0 || g.busy() {
		return lootdrop.Drop{}, false
	}
	feet := g.player.Pos
	near := make([]lootdrop.Drop, 0, len(g.loot.drops))
	for _, d := range g.loot.drops {
		if d.ID != 0 && math.Hypot(d.To[0]-feet[0], d.To[2]-feet[2]) <= lootAt && math.Abs(d.To[1]-feet[1]) <= lootAt {
			near = append(near, d)
		}
	}
	i := g.lootLookedOf(near, &g.cam, g.now())
	if i < 0 {
		return lootdrop.Drop{}, false
	}
	return near[i], true
}

// takeLoot asks for the piece near, and says whether there is one.
func (g *game) takeLoot() bool {
	d, ok := g.lootHere()
	if ok {
		g.tell(proto.TakeLoot{ID: d.ID})
	}
	return ok
}

// lootWorn gives what a kit wears, to compare a piece with.
func lootWorn(t *gear.Tuning, k gear.Kit) (w loot.Worn) {
	for _, p := range k.Pieces {
		if k.IsWorn(p.ID) {
			it := t.Item(p)
			w[it.Slot] = &it
		}
	}
	return w
}

// sureFeet makes water and muck no slower for one who wears Bog-Walker (#604).
func (g *game) sureFeet(in physics.Input) physics.Input {
	k := g.kit()
	in.Sure = slices.ContainsFunc(k.Pieces, func(p gear.Piece) bool { return p.Perk == loot.MuckWalker && k.IsWorn(p.ID) })
	return in
}

// lyingPieces are the models of the pieces that lie, by file. nil is one that
// could not be made: it is drawn as a placeholder.
var lyingPieces = map[string]*figure.Lying{}

// lyingPiece gives the model a piece lies as, or nil for none.
func lyingPiece(it loot.Item) *figure.Lying {
	name := figure.LyingFile(it)
	if name == "" || !withGPU {
		return nil
	}
	l, made := lyingPieces[name]
	if !made {
		var err error
		if l, err = figure.NewLying(it, true); err != nil {
			fmt.Fprintln(os.Stderr, "loot:", err)
			l = nil
		}
		lyingPieces[name] = l
	}
	return l
}
