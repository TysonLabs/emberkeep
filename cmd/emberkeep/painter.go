package main

import (
	"bytes"
	"fmt"
	"image/color"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/build"
	"github.com/TysonLabs/emberkeep/internal/myblock"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/server"
	"github.com/TysonLabs/emberkeep/internal/turntable"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// clear is no colour: a box drawn as only its edge.
var clear = color.RGBA{}

// The block painter (My Blocks, #297, #537): the Guide's My Blocks page
// lists the player's 100 own blocks, and Paint opens the painter in the
// Guide's panel, with the block on a turntable. The painting itself is
// myblock.Canvas and the turntable's maths is internal/turntable. This file
// is what the painter does, painterstage.go is the block on its pedestal
// and the pointer on it, and painterdraw.go is the buttons round it.

// paintTool is what a press on the canvas does.
type paintTool int

const (
	brushPencil paintTool = iota
	brushEraser
	brushFill
	brushLine
	brushRect
	brushPick // the eyedropper: takes a colour off the block
	paintTools
)

var paintToolNames = [paintTools]string{"Brush", "Eraser", "Fill", "Line", "Rectangle", "Eyedropper"}

// painter is the painter open on one of the player's slots.
type painter struct {
	slot   int
	canvas *myblock.Canvas
	tool   paintTool
	colour byte
	name   ui.Field
	// initial is the block the slot opened with. copied is true when
	// Make a copy put a block in an empty slot: even before another edit,
	// closing would lose that unsaved copy.
	initial myblock.Block
	copied  bool
	studioPointer
	// asking is the question a button asks before it does what it says:
	// "leave" for Cancel with changes, "down" for 32 to 16, "forget".
	asking string
}

// changed says whether closing the painter would lose work.
func (p *painter) changed() bool {
	// Undo can run out before the painting returns to its starting state.
	b, c := p.initial, p.canvas
	return p.copied || p.name.Text != b.Name || c.Size != b.Size || c.Same != b.Same ||
		c.Finish != b.Finish || !bytes.Equal(c.Pixels, b.Pixels)
}

// partsEnabled says whether the painter's buttons and fields may use this
// frame's pointer release. A press on the stage owns its release, even when
// the pointer ends over another control.
func (p *painter) partsEnabled() bool { return !p.held }

// acted cancels a pending confirmation after another painter interaction.
// A later destructive click must ask again for the work as it is then.
func (p *painter) acted() { p.asking = "" }

func (p *painter) stamp(pattern myblock.Pattern) {
	p.canvas.Stamp(pattern, p.colour)
	p.acted()
}

// myPage is the Guide's My Blocks page: the chosen slot.
type myPage struct {
	chosen int
	asking bool // Forget asks first
	// kept holds paintings that something else closed before they were
	// saved, by slot: painting the slot again goes on with one.
	kept map[int]*painter
}

// openPainter starts painting a slot: the block there, or a blank one, or
// what was being painted there when something closed the painter.
func (g *game) openPainter(slot int) {
	g.myPage.asking = false
	if p := g.myPage.kept[slot]; p != nil {
		delete(g.myPage.kept, slot)
		g.guide.painting = p
		return
	}
	b := myblock.Blank(myblock.Small)
	b.Name = fmt.Sprintf("My block %d", slot+1)
	if _, have := g.mine(slot); have != nil {
		b = *have
	}
	p := &painter{slot: slot, canvas: myblock.NewCanvas(b), colour: myblock.Red, initial: b}
	p.stage.table = turntable.New()
	p.name = ui.Field{Label: "Name", Text: b.Name, Max: proto.MaxName}
	g.guide.painting = p
}

// closePainter closes the painter, back to the My Blocks page.
func (g *game) closePainter() {
	if g.guide.painting != nil {
		g.guide.painting.name.Stop()
	}
	g.guide.painting = nil
}

// shelvePainter closes the painter because something else took the screen: a
// fight in the grounds, a friend's dungeon, another world. The player did
// not choose to lose the work, so what is not saved waits in its slot.
func (g *game) shelvePainter() {
	p := g.guide.painting
	if p == nil {
		return
	}
	p.letGo()
	p.asking = ""
	g.closePainter()
	if p.changed() {
		if g.myPage.kept == nil {
			g.myPage.kept = map[int]*painter{}
		}
		g.myPage.kept[p.slot], g.myPage.chosen = p, p.slot
		g.say("Your painting is kept in My Blocks: paint it again to go on")
	}
}

// leavePainter is Cancel and Esc: with changes, it asks first.
func (g *game) leavePainter() {
	p := g.guide.painting
	if p.held {
		return // Esc waits for the stroke to finish, just like Cancel.
	}
	if p.changed() && p.asking != "leave" {
		p.asking = "leave"
		return
	}
	g.closePainter()
}

// savePainter keeps the block in the player's slot, on the server, and
// closes the painter. An empty name is the slot's own.
func (g *game) savePainter() {
	p := g.guide.painting
	b := p.canvas.Block
	b.Name = p.name.Text
	if clean, ok := server.CleanName(b.Name); ok && clean != "" {
		b.Name = clean
	} else {
		b.Name = fmt.Sprintf("My block %d", p.slot+1)
	}
	b.Pixels = bytes.Clone(b.Pixels)
	g.tell(proto.PaintBlock{Slot: p.slot, Block: b})
	g.closePainter()
}

// copyToNew copies the chosen block to the first empty slot and opens
// the painter on the copy: "Start from" an own block.
func (g *game) copyToNew(from int) {
	g.myPage.asking = false
	_, b := g.mine(from)
	if b == nil {
		return
	}
	for slot := 0; slot < world.CustomSlots; slot++ {
		if _, have := g.mine(slot); have == nil && g.myPage.kept[slot] == nil {
			c := *b
			c.Pixels = bytes.Clone(b.Pixels)
			g.myPage.chosen = slot
			g.openPainter(slot)
			g.guide.painting.canvas = myblock.NewCanvas(c)
			g.guide.painting.name.Text = c.Name
			g.guide.painting.copied = true
			return
		}
	}
}

func (g *game) putMyBlockOnBar(item proto.BarSlot, name string) {
	g.myPage.asking = false
	i := g.offerToBar(item)
	g.say(fmt.Sprintf("Put %s on your bar: slot %d", name, i+1))
}

// drawMyBlocks draws the Guide's My Blocks page below its words: the
// player's 100 slots, each its block's side, and what can be done with the
// chosen one.
func (s *scene) drawMyBlocks(g *game, x, y, wide float32) {
	k := s.hud
	const cell, gap = 26, 3
	for slot := 0; slot < world.CustomSlots; slot++ {
		box := ui.Rect{X: x + float32(slot%10)*(cell+gap), Y: y + float32(slot/10)*(cell+gap), W: cell, H: cell}
		used, over := k.Pressed(box, true)
		id, b := g.mine(slot)
		if b != nil {
			rl.DrawTexturePro(s.atlas, tileSource(id), s.screen(box), rl.NewVector2(0, 0), 0, rl.White)
			if over {
				k.ShowTooltip(box, b.Name, "")
			}
		} else {
			k.SmallBox(box, ui.PanelRaised, ui.Border, ui.BorderWidth)
		}
		if slot == g.myPage.chosen {
			k.SmallBox(ui.Rect{X: box.X - 2, Y: box.Y - 2, W: box.W + 4, H: box.H + 4}, clear, ui.Gold, ui.SelectWidth)
		} else if over {
			k.SmallBox(box, clear, ui.Text, ui.BorderWidth)
		}
		if used {
			if slot == g.myPage.chosen {
				g.openPainter(slot) // a second click paints it
			}
			g.myPage.chosen, g.myPage.asking = slot, false
		}
	}
	bx := x + 10*(cell+gap) + 16
	bw := min(180, x+wide-bx)
	_, chosen := g.mine(g.myPage.chosen)
	name := "Empty"
	if chosen != nil {
		name = chosen.Name
	}
	k.Label(bx, y, fmt.Sprintf("Block %d", g.myPage.chosen+1), ui.Small, ui.Strong, ui.TextDim)
	k.Label(bx, y+22, fitText(k, name, bw), ui.Body, ui.Strong, ui.Text)
	by := y + 56
	paint := "Paint it"
	if g.myPage.kept[g.myPage.chosen] != nil {
		paint = "Keep painting"
	} else if chosen == nil {
		paint = "Paint a block"
	}
	if k.Button(ui.Rect{X: bx, Y: by, W: bw, H: ui.ButtonHeight}, paint, ui.Primary, true) {
		g.openPainter(g.myPage.chosen)
		return
	}
	by += ui.ButtonHeight + barGap
	item := proto.BarSlot{Kind: proto.BarMyBlock, Index: g.myPage.chosen}
	put := "Put on bar"
	if chosen != nil && g.onBar(item) >= 0 {
		put = "On your bar"
	}
	if k.Button(ui.Rect{X: bx, Y: by, W: bw, H: ui.ButtonHeight}, put, ui.Quiet, chosen != nil && g.onBar(item) < 0) {
		g.putMyBlockOnBar(item, chosen.Name)
	}
	by += ui.ButtonHeight + barGap
	if k.Button(ui.Rect{X: bx, Y: by, W: bw, H: ui.ButtonHeight}, "Make a copy", ui.Quiet, chosen != nil) {
		g.copyToNew(g.myPage.chosen)
		return
	}
	by += ui.ButtonHeight + barGap
	forget, kind := "Forget", ui.Quiet
	if g.myPage.asking {
		forget, kind = "Forget it", ui.Destructive
	}
	if g.myPage.asking && chosen != nil {
		// Design's question (#297): placed copies turn blank. Whether one is
		// placed is the server's to know, so it is always said.
		qy := by + ui.ButtonHeight + barGap
		for i, line := range forgetQuestionLines(chosen.Name, bw, func(text string) float32 {
			return k.Measure(text, ui.Small, ui.Plain)
		}) {
			k.Label(bx, qy+float32(i)*float32(ui.Small)*1.35, line, ui.Small, ui.Plain, ui.Text)
		}
	}
	if k.Button(ui.Rect{X: bx, Y: by, W: bw, H: ui.ButtonHeight}, forget, kind, chosen != nil) {
		if g.myPage.asking {
			g.tell(proto.ForgetBlock{Slot: g.myPage.chosen})
			delete(g.myPage.kept, g.myPage.chosen)
			g.myPage.asking = false
		} else {
			g.myPage.asking = true
		}
	}
}

// keys are the painter's: Ctrl+Z undoes and Ctrl+Y redoes.
func (pt *painter) keys(ctrl, z, y bool) {
	if pt.held {
		return // finish the stroke before its whole step can be undone
	}
	switch {
	case ctrl && z:
		pt.canvas.Undo()
		pt.acted()
	case ctrl && y:
		pt.canvas.Redo()
		pt.acted()
	}
}

// forgetQuestion is what Forget asks on its first click.
func forgetQuestion(name string) string {
	return "Forget " + name + "? Blocks already placed in the world will turn blank."
}

// forgetQuestionLines wraps the question, including names whose single word
// is wider than the question's column. ui.Wrap otherwise leaves such a word
// wider than its line.
func forgetQuestionLines(name string, width float32, measure func(string) float32) []string {
	lines := ui.Wrap(forgetQuestion(name), width, measure)
	out := make([]string, 0, len(lines))
	for _, line := range lines {
		for measure(line) > width {
			runes := []rune(line)
			cut := len(runes) - 1
			for cut > 1 && measure(string(runes[:cut])) > width {
				cut--
			}
			if cut < 1 || measure(string(runes[:cut])) > width {
				break // even one glyph does not fit; it cannot be split further
			}
			out = append(out, string(runes[:cut]))
			line = string(runes[cut:])
		}
		out = append(out, line)
	}
	return out
}

// paintable gives the built-in blocks a painted block may start from: the
// plain whole blocks, not the lights (#400).
func paintable() []world.BlockID {
	var out []world.BlockID
	for _, b := range build.Palette[:build.Everyday] {
		if b.Shape() == nil && !b.Glows() {
			out = append(out, b)
		}
	}
	return out
}
