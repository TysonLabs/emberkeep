package main

import (
	"fmt"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/atlas"
	"github.com/TysonLabs/emberkeep/internal/build"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// The build bar is the action bar of build mode: the blocks that can be
// placed, along the bottom of the screen. See "Action bar" in docs/ui.md.
// It is drawn with the UI kit, in design units.

// barPlan is where the parts of an action bar go.
type barPlan struct {
	panel ui.Rect
	slots []ui.Rect
	names float32 // the top of the line of names under the slots
	head  float32 // the top of the first line in the panel: the mode and its keys
}

const (
	barPad    = 3 * ui.Grid
	barGap    = 2 * ui.Grid
	barMargin = 4 * ui.Grid // between the bar and the bottom of the screen
	barHead   = 6 * ui.Grid // the height of the first line: the mode and its keys
)

// planBar lays out an action bar of n slots at the bottom centre of a
// screen of w by h design units.
func planBar(n int, w, h float32) barPlan {
	width := float32(n*ui.SlotSize+(n-1)*barGap) + 2*barPad
	// From the top: the first line, the slots, the names.
	const nameLine = 4 * ui.Grid
	height := float32(barPad + barHead + barGap + ui.SlotSize + ui.Grid + nameLine + barGap)
	p := barPlan{panel: ui.Rect{X: (w - width) / 2, Y: h - barMargin - height, W: width, H: height}}
	p.head = p.panel.Y + barPad
	top := p.head + barHead + barGap
	for i := 0; i < n; i++ {
		p.slots = append(p.slots, ui.Rect{
			X: p.panel.X + barPad + float32(i*(ui.SlotSize+barGap)),
			Y: top, W: ui.SlotSize, H: ui.SlotSize,
		})
	}
	p.names = top + ui.SlotSize + ui.Grid
	return p
}

// modeKey is the key that changes the mode. docs/ui.md asks that it is
// shown beside the bar.
const modeKey = "B"

// drawModeKey draws the key that changes the mode and the mode it leads
// to, at the right end of a bar's first line. can is false where the
// change is refused: the key is then drawn as one that does nothing. It
// gives where it starts, so that what is left of it can keep clear.
func (s *scene) drawModeKey(p barPlan, leadsTo string, can bool) float32 {
	k := s.hud
	wide := k.KeyCapWidth(modeKey) + 2*ui.Grid + k.Measure(leadsTo, ui.Body, ui.Strong)
	x := p.panel.X + p.panel.W - barPad - wide
	start := x
	word := ui.Text
	if can {
		x += k.KeyCap(x, p.head, modeKey) + 2*ui.Grid
	} else {
		x += k.KeyCapOff(x, p.head, modeKey) + 2*ui.Grid
		word = ui.TextDim
	}
	k.Label(x, p.head+(barHead-float32(ui.Body))/2, leadsTo, ui.Body, ui.Strong, word)
	return start
}

// title gives a name with its first letter large, as a label shows it.
func title(name string) string {
	if name == "" {
		return name
	}
	return strings.ToUpper(name[:1]) + name[1:]
}

// drawBuildBar draws the build bar: the mode, the keys that matter to it,
// and a slot for each block with the chosen one marked. brush is the size
// of the brush, or 0 while chipping.
func (s *scene) drawBuildBar(blocks []world.BlockID, chosen, brush int) {
	k := s.hud
	p := planBar(len(blocks), k.W(), k.H())

	k.Panel(p.panel)
	// The first line: which mode this is, then what the brush is doing.
	x := p.panel.X + barPad
	x += k.Tag(x, p.head, "BUILD MODE", ui.Gold, ui.TextOnLight) + 3*ui.Grid
	note := func(key, text string) {
		x += k.KeyCap(x, p.head, key) + 2*ui.Grid
		k.Label(x, p.head+(barHead-float32(ui.Body))/2, text, ui.Body, ui.Strong, ui.Text)
		x += k.Measure(text, ui.Body, ui.Strong) + 4*ui.Grid
	}
	limit := s.drawModeKey(p, "Fighting mode", true)
	if brush == 0 {
		// The long line is for a bar wide enough to hold it beside the
		// mode key.
		line := "chipping: left mouse knocks pieces off"
		if x+k.KeyCapWidth("C")+2*ui.Grid+k.Measure(line, ui.Body, ui.Strong)+4*ui.Grid > limit {
			line = "chipping"
		}
		note("C", line)
	} else {
		note("R", fmt.Sprintf("brush %d", brush))
		note("C", "chip")
	}

	for i, b := range blocks {
		u0, v0, u1, v1 := atlas.UV(b.Tile(world.FaceSide))
		src := rl.NewRectangle(u0*atlas.Size, v0*atlas.Size, (u1-u0)*atlas.Size, (v1-v0)*atlas.Size)
		k.Slot(p.slots[i], ui.Slot{
			Key:      fmt.Sprint(i + 1),
			Selected: i == chosen,
			Draw: func(box rl.Rectangle) {
				rl.DrawTexturePro(s.atlas, src, box, rl.NewVector2(0, 0), 0, rl.White)
			},
		})
		name, colour := title(b.String()), ui.TextDim
		if i == chosen {
			colour = ui.Gold
		}
		w := k.Measure(name, ui.Small, ui.Plain)
		k.Label(p.slots[i].X+(ui.SlotSize-w)/2, p.names, name, ui.Small, ui.Plain, colour)
	}
}

// slotUnder gives the slot of the bar of a mode under a point of the
// screen, in pixels, or -1 for none.
func (s *scene) slotUnder(at rl.Vector2, m mode) int {
	if s.hud == nil {
		return -1
	}
	k := s.hud
	return slotAt(planBar(barSlots(m), k.W(), k.H()), at.X/k.Scale(), at.Y/k.Scale())
}

// barSlots gives how many slots the bar of a mode has.
func barSlots(m mode) int {
	if m == fighting {
		return fightSlots
	}
	return len(build.Palette)
}

// slotAt gives the slot of a bar under a point, in design units, or -1.
func slotAt(p barPlan, x, y float32) int {
	for i, r := range p.slots {
		if r.Has(x, y) {
			return i
		}
	}
	return -1
}

// pointerFree says whether the pointer is the player's to point with: in
// third person, on foot, with no button held and no menu open.
func (g *game) pointerFree(captured bool) bool {
	return g.third && !g.flying && !captured && !g.inMenu()
}

// barClick takes the clicks of a frame in third person. A click that began
// on the build bar is for the bar, not the world: a left click picks the
// slot, and neither click digs or places. It gives what is left for the
// world.
func (g *game) barClick(dig, place bool) (bool, bool) {
	if g.onSlot == 0 || !(dig || place) {
		return dig, place
	}
	if dig {
		g.slot = g.onSlot - 1
	}
	return false, false
}

// fightBarClick is barClick for the fighting bar: a left click that began
// on a skill's slot aims that skill, as its number key does, and never
// swings; a right click there puts nothing away. A slot with no skill
// does nothing. See issue #81.
func (g *game) fightBarClick(hit, away bool) (bool, bool) {
	if g.onSlot == 0 || !(hit || away) {
		return hit, away
	}
	if w := g.fight.Weapon(); hit && w != nil && g.onSlot <= len(w.Skills) {
		g.fight.Aim(g.onSlot)
	}
	return false, false
}
