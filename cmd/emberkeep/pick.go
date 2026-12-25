package main

import (
	"fmt"

	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/build"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// Two quick ways onto the build bar (#311): "Put on bar" for what was just
// made, and the middle mouse button to pick a block from the world.

// onBar gives the bar's slot that holds an item, or -1.
func (g *game) onBar(item proto.BarSlot) int {
	for i, b := range g.bar {
		if b == item {
			return i
		}
	}
	return -1
}

// offerToBar puts an item on the bar and chooses its slot: where it is
// already, else the first empty slot, else the chosen slot. It gives the
// slot.
func (g *game) offerToBar(item proto.BarSlot) int {
	i := g.onBar(item)
	if i < 0 {
		i = g.onBar(proto.BarSlot{})
	}
	if i < 0 {
		i = g.slot
	}
	bar := g.bar
	bar[i] = item
	g.setBar(bar)
	g.pickBar(i)
	g.offer = barOffer{}
	return i
}

// endOffer ends an offer for item. An offer belongs to the blueprint as it
// was just saved: deleting it, or putting it on the bar another way, makes
// that offer stale.
func (g *game) endOffer(item proto.BarSlot) {
	if g.offer.item == item {
		g.offer = barOffer{}
	}
}

// barOffer is "Put on bar" offered over the bar after a save from the
// workshop's toolbar, for offerTime seconds.
type barOffer struct {
	item proto.BarSlot
	name string
	left float64
}

const offerTime = 15

// offerAfterSave offers to put a blueprint just saved from the toolbar on
// the bar, unless it is there already.
func (g *game) offerAfterSave(slot int, name string) {
	g.offer = barOffer{} // this save supersedes any earlier save's offer
	item := proto.BarSlot{Kind: proto.BarBlueprint, Index: slot}
	if g.onBar(item) >= 0 {
		return
	}
	g.offer = barOffer{item: item, name: name, left: offerTime}
}

// offerBox gives where the offer's panel and its button are: where a line
// said goes, above the prompt over the bar, for its words measured.
func offerBox(w, h float32, words, button float32) (panel, b ui.Rect) {
	prompt := ui.PromptAbove(buildBandTop(h), 0, w)
	const tall = 11 * ui.Grid
	wide := words + 3*ui.Grid + button + 2*barPad
	panel = ui.Rect{X: (w - wide) / 2, Y: prompt.Y - barGap - tall, W: wide, H: tall}
	b = ui.Rect{X: panel.X + panel.W - barPad - button, Y: panel.Y + (tall-36)/2, W: button, H: 36}
	return panel, b
}

// offerWords is what the offer says.
func (o barOffer) words() string { return fmt.Sprintf("Saved %s.", o.name) }

const offerButton = "Put on bar"

// useOfferAt takes a click at a point, in design units: on the offer's
// button it puts the item on the bar. It reports whether it did.
func (g *game) useOfferAt(w, h, x, y float32, measure func(string, ui.Size, ui.Face) float32) bool {
	if g.offer.left <= 0 {
		return false
	}
	_, b := offerBox(w, h, measure(g.offer.words(), ui.Body, ui.Strong), measure(offerButton, ui.Body, ui.Strong)+6*ui.Grid)
	if !b.Has(x, y) {
		return false
	}
	slot := g.offerToBar(g.offer.item)
	g.say(fmt.Sprintf("On your bar: slot %d", slot+1))
	return true
}

// drawOffer draws the offer over the bar, in place of the line said.
func (s *scene) drawOffer(o barOffer) {
	k := s.hud
	words := o.words()
	panel, b := offerBox(k.W(), k.H(), k.Measure(words, ui.Body, ui.Strong), k.Measure(offerButton, ui.Body, ui.Strong)+6*ui.Grid)
	k.PlainPanel(panel)
	k.Label(panel.X+barPad, panel.Y+(panel.H-float32(ui.Body))/2, words, ui.Body, ui.Strong, ui.Text)
	k.Button(b, offerButton, ui.Primary, true)
}

// pickedItem gives the bar item that places a block of the world: a
// built-in block, or one of the player's own painted blocks. Other
// blocks, and other players' own blocks, give false.
func (g *game) pickedItem(b world.BlockID) (proto.BarSlot, bool) {
	for i, p := range build.Palette {
		if p == b {
			return proto.BarSlot{Kind: proto.BarBlock, Index: i}, true
		}
	}
	owner, slot, custom := b.CustomOf()
	if custom && owner == me-1 {
		if _, mb := g.mine(slot); mb != nil {
			return proto.BarSlot{Kind: proto.BarMyBlock, Index: slot}, true
		}
	}
	return proto.BarSlot{}, false
}

// pickBlock is the middle mouse button (#311): the block aimed at is
// chosen on the bar where it is, or put in the chosen slot. Of a mixed
// block it is the small cube aimed at. A small thing that is pointed at
// comes first (pickSmall).
func (g *game) pickBlock() {
	if s, first := g.smallFirst(); first {
		g.pickSmall(s)
		return
	}
	if !g.target.aimed() {
		return
	}
	h := g.target.hit
	b := g.valley.At(h[0], h[1], h[2])
	if g.valley.PartAt(h[0], h[1], h[2]).Mixed() {
		if p, _, ok := build.PickPiece(g.valleySeen(), g.rayFrom, g.rayDir, aimLength()); ok {
			b = g.valley.CubeAt(p.Cell[0], p.Cell[1], p.Cell[2], p.Sub[0], p.Sub[1], p.Sub[2])
		}
	}
	item, ok := g.pickedItem(b)
	if !ok {
		if b != world.Air {
			g.say("Only the building blocks and your own blocks can be picked")
		}
		return
	}
	g.pickToBar(item)
}

// pickToBar chooses the item's slot of the bar, or puts it in the chosen
// slot when it is not there.
func (g *game) pickToBar(item proto.BarSlot) {
	if i := g.onBar(item); i >= 0 {
		g.pickBar(i)
		return
	}
	bar := g.bar
	bar[g.slot] = item
	g.setBar(bar)
	g.pickBar(g.slot)
}
