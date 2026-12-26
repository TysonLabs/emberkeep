package main

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/figure"
	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/homehex"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/rack"
	"github.com/TysonLabs/emberkeep/internal/server"
)

// The Starter Weapon Rack in the courtyard (#609, docs/ui.md "The Starter
// Weapon Rack"): a keeper who has no weapon yet takes their first from it. Its
// picker is one of Pip's talks of the first minutes (quest_first.go), so it
// has the screen, the keys and the voice of one.

const (
	rackUse  = server.RackNear - 1 // so near to its middle F opens it, in blocks
	rackHigh = server.RackHigh
	rackFar  = 120.0 // and as far it is drawn

	rackTake = "Choose a weapon"
	rackWait = "Not yet"
	rackFind = "Take your first weapon from the rack."

	rackTurn = 1.2 // how a weapon stands before it turns: its broad side in view

	// rackWay stands for a quest's name on the trail to the rack.
	rackWay = "\x00rack"
)

// rackTold is a weapon the keeper asked for, until the server gives it.
type rackTold struct {
	asked progress.Type
	waits bool
}

// rackFirst says whether the way to a new keeper's first weapon is the rack.
// In an old world it stands in the Keep, far from where a keeper begins, and
// Pip shows the lessons at once.
func (g *game) rackFirst() bool { return g.newHere() && !g.land.HasKeep() }

// rackHere says whether the keeper stands by the rack and may take from it.
func (g *game) rackHere() bool {
	if g.at.realm != proto.Land || g.busy() || g.flying || g.inMenu() || g.downed() || !g.quests.heard || !g.unarmed() {
		return false
	}
	at, ok := g.land.StarterRack()
	p := g.player.Pos
	return ok && math.Hypot(p[0]-at[0], p[2]-at[2]) <= rackUse && math.Abs(p[1]-at[1]) <= rackHigh
}

// useRack opens the picker, and says whether the keeper stands by the rack.
func (g *game) useRack() bool {
	if !g.rackHere() {
		return false
	}
	g.openWake(wakePick)
	return true
}

// pickFirst asks the server for the nth weapon of the rack, from 1.
func (g *game) pickFirst(n int) {
	all := rack.Built()
	if n < 1 || n > len(all) {
		return
	}
	g.closeTalk()
	g.rack = rackTold{asked: all[n-1].Type, waits: true}
	g.tell(proto.ArrivalAct{Act: proto.ArrivalTake, Type: all[n-1].Type})
}

// passRack says so when the weapon that was asked for is there.
func (g *game) passRack() {
	if g.unarmed() {
		return
	}
	if t := g.quests.talk; t != nil && t.wake && t.talk.ID == wakePick {
		g.closeTalk() // they got one in another way
	}
	if g.rack.waits && g.progress.Character.Has(g.rack.asked) {
		g.gear.toasts = append(g.gear.toasts, toast{kind: toastSecret, words: "You took the " + weaponName(g.rack.asked) + "!", hint: "It is in your hand"})
	}
	g.rack = rackTold{}
}

// --- The picker ---

// rackPlan is where the picker's parts are.
type rackPlan struct {
	panel, face, text, later ui.Rect
	cards                    []rackCard
}

type rackCard struct{ r, art, name, line ui.Rect }

const rackLines = 3 // of a card's words, at most

// planRack places n weapons on a screen w by h, in a row under Pip's words.
func planRack(w, h float32, n int) rackPlan {
	const pad, gap, head, name, line = 20, 12, 64, 26, 19
	card := min(224, (w-2*hudMargin-2*pad-float32(n-1)*gap)/float32(n))
	wide := float32(n)*card + float32(n-1)*gap + 2*pad
	const words = 8 + name + rackLines*line + 12
	rest := float32(pad + head + 12 + words + 12 + ui.ButtonHeight + pad)
	art := min(card-16, h-2*hudMargin-rest)
	tall := rest + art
	p := rackPlan{panel: ui.Rect{X: (w - wide) / 2, Y: (h - tall) / 2, W: wide, H: tall}}
	x, y := p.panel.X+pad, p.panel.Y+pad
	p.face = ui.Rect{X: x, Y: y, W: head, H: head}
	p.text = ui.Rect{X: x + head + 16, Y: y, W: wide - 2*pad - head - 16, H: head}
	y += head + 12
	for i := range n {
		r := ui.Rect{X: x + float32(i)*(card+gap), Y: y, W: card, H: art + words}
		p.cards = append(p.cards, rackCard{
			r:    r,
			art:  ui.Rect{X: r.X + (r.W-art)/2, Y: r.Y + 4, W: art, H: art},
			name: ui.Rect{X: r.X + 6, Y: r.Y + art + 8, W: r.W - 12, H: name},
			line: ui.Rect{X: r.X + 10, Y: r.Y + art + 8 + name, W: r.W - 20, H: rackLines * line},
		})
	}
	p.later = ui.Rect{X: p.panel.X + (wide-200)/2, Y: y + art + words + 12, W: 200, H: ui.ButtonHeight}
	return p
}

// drawRack draws the picker. It is false for any other talk.
func (s *scene) drawRack(g *game) bool {
	t := g.quests.talk
	if !t.wake || t.talk.ID != wakePick {
		return false
	}
	k, all := s.hud, rack.Built()
	p := planRack(k.W(), k.H(), len(all))
	k.SolidFrame(p.panel)
	s.drawFace(g, "pip", p.face)
	k.Label(p.text.X, p.text.Y, g.castName("pip"), ui.Dialog, ui.Strong, ui.Gold)
	k.Label(p.text.X, p.text.Y+34, fitIn(k, t.line().Text, ui.Heading, ui.Plain, p.text.W), ui.Heading, ui.Plain, ui.Text)
	ready := t.age >= talkGrace
	for i, c := range all {
		at := p.cards[i]
		used, over, ringed := k.Part(at.r, ready)
		t.markLesson(k, at.r, i+1, over, ringed)
		edge, fill := ui.Border, ui.PanelRaised
		if over {
			edge, fill = ui.Gold, ui.PanelActive
		}
		k.Box(at.r, fill, edge, ui.SelectWidth)
		turn := rackTurn
		if !g.settings.ReducedMotion {
			turn += 0.9 * t.age
		}
		if r := weaponShown(c.Type); r.item != nil {
			if c.Type == progress.SwordShield {
				_, r.other = arms(&models[0], c.Type) // the shield too: the picker says so
			}
			s.drawTurning(r.item, r.other, at.art, turn)
		} else {
			drawQuestPicture(k, r.art, at.art.X, at.art.Y, at.art.W, 1, 1)
		}
		k.LabelIn(at.name, fitIn(k, weaponName(c.Type), ui.Heading, ui.Strong, at.name.W), ui.Heading, ui.Strong, ui.Cream)
		y := at.line.Y + 2
		for _, l := range ui.Wrap(c.Line, at.line.W, func(w string) float32 { return k.Measure(w, ui.Body, ui.Plain) }) {
			k.LabelIn(ui.Rect{X: at.line.X, Y: y, W: at.line.W, H: 19}, l, ui.Body, ui.Plain, ui.Text)
			y += 19
		}
		k.KeyCap(at.r.X+8, at.r.Y+8, string(rune('1'+i)))
		if ringed {
			k.Ring(at.r)
		}
		if used {
			g.pickFirst(i + 1)
			return true
		}
	}
	if k.Button(p.later, rackWait, ui.Quiet, ready) {
		g.skipTalk()
	}
	return true
}

// --- In the world ---

// rackShown is the rack as the scene draws it.
type rackShown struct {
	at [3]float64
	on bool
}

func (g *game) rackNow() (out rackShown) {
	if g.at.realm != proto.Land || g.busy() {
		return out
	}
	at, ok := g.land.StarterRack()
	return rackShown{at, ok && math.Hypot(at[0]-float64(g.cam.X), at[2]-float64(g.cam.Z)) <= rackFar}
}

var (
	rackWood = rl.NewColor(0x7A, 0x56, 0x38, 0xFF)
	rackDark = rl.NewColor(0x55, 0x3B, 0x27, 0xFF)
)

// drawRackStand draws the rack with a weapon in each place: a placeholder until
// Design's rack.vox.
func (s *scene) drawRackStand(v rackShown) {
	x, y, z := float32(v.at[0]), float32(v.at[1]), float32(v.at[2])
	wood, dark, trim := s.litInk(rackWood, v.at), s.litInk(rackDark, v.at), s.litInk(waystoneGold, v.at)
	box := func(dx, up, dz, wide, high, deep float32, ink rl.Color) {
		rl.DrawCube(rl.NewVector3(x+dx, y+up+high/2, z+dz), wide, high, deep, ink)
	}
	const half = float32(homehex.RackWide)/2 - 0.15
	box(0, 0, 0, 2*half, 0.18, 0.9, dark) // the foot
	for _, side := range []float32{-half + 0.1, half - 0.1} {
		box(side, 0, -0.25, 0.2, 2.3, 0.2, wood)
	}
	box(0, 2.1, -0.25, 2*half+0.2, 0.2, 0.26, wood)
	box(0, 2.3, -0.25, 2*half+0.2, 0.05, 0.3, trim)
	box(0, 0.75, -0.3, 2*half, 0.16, 0.1, dark)
	box(0, 1.35, -0.3, 2*half, 0.16, 0.1, dark)
	if len(models) == 0 {
		return
	}
	all := rack.Built()
	step := 2 * half / float32(len(all))
	for i, c := range all {
		at := x - half + step*(float32(i)+0.5)
		main, off := arms(&models[0], c.Type)
		if off != nil && main != nil {
			(&figure.Display{Item: off, X: at + 0.2, Y: y + 0.18, Z: z + 0.2, Sun: 1}).Draw()
			at -= 0.25
		}
		for _, it := range []*figure.Item{main, off} {
			if it != nil {
				(&figure.Display{Item: it, X: at, Y: y + 0.18, Z: z - 0.05, Sun: 1}).Draw()
				break
			}
		}
	}
}

// demoRack opens the picker for a new keeper with bare hands, for a picture:
// "-menu rack".
func demoRack(g *game) {
	g.progress.Character = progress.Newcomer()
	g.wield(progress.NoWeapon)
	g.quests = questTold{heard: true, sample: true}
	g.openWake(wakePick)
	g.quests.talk.age = 1
}
