package main

import (
	"fmt"
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/impact"
	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/build"
	"github.com/TysonLabs/emberkeep/internal/codex"
	"github.com/TysonLabs/emberkeep/internal/flycam"
	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/server"
	"github.com/TysonLabs/emberkeep/internal/workshop"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// Going from the land to the training grounds and back.
//
// T beside the player's own hearth opens the hearth's menu, and the menu
// has the way to the training grounds. In the grounds, T opens the way
// home. The server moves the player: it answers with Entered and then the
// whole of the world the player is now in.

// travel is where the game is in going to another world.
type travel struct {
	realm    int     // the world the player is in: proto.Land, proto.Grounds or proto.Workshop
	menu     bool    // the hearth's menu is open
	asked    float64 // seconds since the server was asked; 0 when it was not
	going    int     // the world asked for, while asked is not 0
	warned   bool    // the player was told that the answer is taking a while
	arriving int     // chunks of the new world still to come
	cleared  bool    // the old world is gone: the scene has to forget it
	arrived  bool    // the new world has come whole: the scene has to draw it
}

const (
	// hearthNear is how near the middle of the hearth the player stands to
	// use it: a block inside what the server allows, so that a step taken
	// while the request is on its way does not matter.
	hearthNear = server.HearthReach - 1
	// askWait is how long before the game says the answer is taking a while.
	askWait = 6.0
	// maxArriving is the most chunks a world has.
	maxArriving = world.WorldChunksX * world.WorldChunksY * world.WorldChunksZ
)

// atHearth says whether the player stands beside their own hearth.
func (g *game) atHearth() bool {
	if g.at.realm != proto.Land || g.flying {
		return false
	}
	x, z := g.land.Grid().Centre(hexgrid.Place(me))
	return math.Hypot(g.player.Pos[0]-x, g.player.Pos[2]-z) <= hearthNear
}

// busy says the player is between two worlds: the body does not move and
// the server is told nothing, because it would take it as said in the
// world the player is leaving.
func (g *game) busy() bool { return g.at.asked > 0 || g.at.arriving > 0 }

// mayTravel says whether T does anything where the player is.
func (g *game) mayTravel() bool {
	return !g.busy() && (g.at.realm == proto.Grounds || g.at.realm == proto.Workshop || g.atHearth())
}

// toggleMenu opens the menu, where there is one, or closes it.
func (g *game) toggleMenu() {
	// During a run T has no action, even if its travel menu happened to be
	// open when another player started the run.
	if g.at.realm == proto.Grounds && g.spar != nil {
		return
	}
	if g.at.menu {
		g.closeMenu()
		return
	}
	if g.at.realm == proto.Grounds && !g.busy() {
		// Sparring (sparscreens.go): T does nothing during a run; in the
		// ring it opens "Ready to spar?", and closes it again.
		switch {
		case g.sparUI.modal == modalReady || g.sparUI.modal == modalTeach:
			g.sparClose()
			return
		case g.inRing():
			g.sparOpen()
			return
		}
	}
	if !g.mayTravel() {
		if g.at.realm == proto.Land && !g.busy() {
			g.say("Stand beside your hearth to use it")
		}
		return
	}
	g.at.menu = true
	g.fight.PutAway()
	if g.at.realm == proto.Land {
		g.meet(codex.EnterPlace, "hearth")
	}
}

// closeMenu closes the menu. The click that closed it is not also a blow.
func (g *game) closeMenu() {
	g.at.menu = false
	g.settle()
}

// settle readies play after a menu: the click that closed the menu is not
// also a blow or a block.
func (g *game) settle() {
	g.hold = [2]holdRepeat{}
	g.skillKey = skillKey{}
	g.changingMode = true
}

// workshopRise and workshopBack place the camera on arriving in the
// workshop: above the body and behind it, in blocks.
const workshopRise, workshopBack = 6, 3

// saveRow is how tall the workshop menu's row of blueprint slots is, with
// its label.
const saveRow = 28 + ui.ButtonHeight + barGap

// drawSaveRow draws "Save as blueprint" and a button for each slot, at x,
// y and wide across, and saves to the slot clicked. A filled slot's
// button is gold. It gives the y below the row.
func (g *game) drawSaveRow(k *ui.Kit, x, y, wide float32) float32 {
	k.Label(x, y, "Save as blueprint", ui.Small, ui.Strong, ui.Text)
	y += 28
	each := (wide - (build.Slots-1)*barGap) / build.Slots
	for i := 0; i < build.Slots; i++ {
		kind := ui.Quiet
		if g.blueprints[i] != nil {
			kind = ui.Primary
		}
		if k.Button(ui.Rect{X: x + float32(i)*(each+barGap), Y: y, W: each, H: ui.ButtonHeight}, fmt.Sprint(i+1), kind, true) {
			g.saveBlueprint(i)
		}
	}
	return y + ui.ButtonHeight + barGap
}

// saveBlueprint asks the server to keep the workshop's build in a slot,
// and says what that does: an empty workshop empties the slot.
func (g *game) saveBlueprint(slot int) {
	// Input runs before server events are heard each frame. Do not leave the
	// old shape usable while the server replaces it: a stamp in that gap
	// could put the old shape in the game's world while the server stamps the
	// new one (or none). The Blueprint answer fills the slot again.
	g.blueprints[slot] = nil
	g.tell(proto.SaveBlueprint{Slot: slot})
	if build.TakeBlueprint(g.valley, workshop.Chunk) == nil {
		g.say(fmt.Sprintf("The workshop is empty: blueprint %d is emptied", slot+1))
	} else {
		g.say(fmt.Sprintf("Saved as blueprint %d. Place it on your land with the Blueprint brush (R)", slot+1))
	}
	g.closeMenu()
}

// way is a button of the travel menu: its words and the world it goes to.
type way struct {
	label string
	to    int
}

// travel asks the server to take the player to another world.
func (g *game) travel(to int) {
	if g.busy() || to == g.at.realm {
		return
	}
	// The server judges the hearth from where it last heard the player
	// stands: tell it now.
	aim := g.aimYaw()
	g.tell(proto.Moved{Pos: g.player.Pos, Yaw: g.turned, Aim: aim})
	g.reported, g.reportedYaw, g.reportedAim = g.player.Pos, g.turned, aim
	g.tell(proto.Travel{To: to})
	g.at.asked = 1e-9
	g.at.going = to
	g.closeMenu()
}

// wait counts how long the server has been asked. A slow answer cannot be
// taken as a refusal: the server may already be in the new world, so the
// game must remain still and say nothing until Entered arrives.
func (g *game) wait(dt float64) {
	if g.at.asked == 0 {
		return
	}
	g.at.asked += dt
	if g.at.asked > askWait && !g.at.warned {
		g.at.warned = true
		g.say("The way is taking a while to open")
	}
}

// enters takes the server's word that the player is in another world. It
// reports whether it was one.
func (g *game) enters(e proto.Entered) bool {
	if (e.World != proto.Land && e.World != proto.Grounds && e.World != proto.Workshop) || !finite(e.At[0], e.At[1], e.At[2], e.Yaw) ||
		e.Chunks < 0 || e.Chunks > maxArriving {
		return false
	}
	// Everything known of the old world is over.
	*g.valley = world.World{}
	g.regrow.Clear()
	g.pops.Clear() // the new world is meshed whole
	g.others, g.things = nil, nil
	g.sclock, g.warnings = serverClock{}, nil     // the clock is learnt again from the new world's events
	g.thrown = impact.Effects{Surface: g.surface} // what was thrown up stays in the old world
	g.trail.Clear()                               // so does the player's last blade ribbon
	g.glows = impact.Glows{}                      // its flashes of light stay there too
	g.target = target{}
	if g.at.realm == proto.Grounds && e.World == proto.Land {
		g.stats.backs++
	}
	g.at = travel{realm: e.World, arriving: e.Chunks, cleared: true, arrived: e.Chunks == 0}
	g.entered++
	g.coming.begin()
	g.meet(codex.EnterPlace, placeCodex[e.World])
	if e.World == proto.Grounds {
		g.stats.visits++
	}

	g.flying = false
	g.player = physics.Player{Pos: e.At}
	g.from = eye(&g.player)
	g.to, g.eye = g.from, g.from
	g.cam = flycam.Camera{X: float32(g.to[0]), Y: float32(g.to[1]), Z: float32(g.to[2])}
	sin, cos := math.Sincos(e.Yaw)
	g.cam.LookAt(float32(g.to[0]+cos*8), float32(g.to[1]-2), float32(g.to[2]+sin*8))
	g.facing, g.turned, g.bodyAim = g.cam.Yaw, e.Yaw, e.Yaw
	g.reported, g.reportedYaw = e.At, e.Yaw

	if e.World == proto.Grounds && g.mode == building {
		g.changeMode() // the grounds are for fighting
	}
	if e.World == proto.Workshop {
		if g.mode == fighting {
			g.changeMode() // the workshop is for building
		}
		// Fly round what is built; F lands the body. The camera starts
		// above and behind the body, looking down into the room, so the
		// view is not from inside the player's own head.
		g.flying = true
		g.cam.X, g.cam.Y, g.cam.Z = float32(e.At[0]), float32(e.At[1])+workshopRise, float32(e.At[2])-workshopBack
		g.cam.LookAt(float32(workshop.Min+workshop.Size/2), float32(workshop.Floor), float32(workshop.Min+workshop.Size/2))
	}
	return true
}

// arrives takes one chunk of a world that is still coming. It reports
// whether the chunk was one of those.
func (g *game) arrives(c proto.Chunk) bool {
	if g.at.arriving == 0 {
		return false
	}
	if world.InWorld(c.At[0]*world.ChunkSize, c.At[1]*world.ChunkSize, c.At[2]*world.ChunkSize) {
		_ = g.valley.LoadChunk(c.At[0], c.At[1], c.At[2], c.Data) // a chunk that is none is left as air
	}
	if g.at.arriving--; g.at.arriving == 0 {
		g.at.arrived = true
	}
	return true
}

// clear takes every chunk off the graphics card: the world they were of
// is gone.
func (s *scene) clear() {
	s.forgetMeshing()
	for i := range s.chunks {
		s.free(&s.chunks[i])
	}
	s.chunks, s.where, s.faces = nil, map[[3]int]int{}, 0
	s.inView = s.inView[:0]
	if s.props != nil {
		s.props.unload()
	}
	if s.plot != nil {
		s.plot.hide()
	}
}

// noLand tells the block shader that there are no hexagons: nothing is in
// mist. It is for a world that is not the land.
func (s *scene) noLand() {
	rl.SetShaderValue(s.material.Shader, s.placedN, []float32{math.Float32frombits(0)}, rl.ShaderUniformInt)
}

// promptWord gives the word beside the T key cap: "Hearth" beside the
// player's hearth, "Leave" in the training grounds, and "Spar" in the
// Sparring ring. It is "" where T does nothing, and during a Sparring run,
// where the prompt would cover the ground under the player's feet, where
// telegraphs show.
func (g *game) promptWord() string {
	switch {
	case !g.mayTravel() || g.at.realm == proto.Grounds && (g.spar != nil || g.sparUI.open()):
		return ""
	case g.inRing():
		return "Spar"
	case g.at.realm == proto.Grounds, g.at.realm == proto.Workshop:
		return "Leave"
	}
	return "Hearth"
}

// drawTravel draws what the hearth has to say: the key that opens the
// menu, the menu, or that the player is on the way.
func (s *scene) drawTravel(g *game) {
	k := s.hud
	switch {
	case g.busy():
		line := "Going to the training grounds"
		switch {
		case g.at.realm != proto.Land && g.at.asked > 0 || g.at.realm == proto.Land && g.at.arriving > 0:
			line = "Going home"
		case g.at.realm == proto.Workshop || g.at.going == proto.Workshop:
			line = "Going to your workshop"
		}
		const h = 9 * ui.Grid
		wide := k.Measure(line, ui.Body, ui.Strong) + 2*barPad
		r := ui.Rect{X: (k.W() - wide) / 2, Y: (k.H() - h) / 2, W: wide, H: h}
		k.PlainPanel(r)
		k.LabelIn(r, line, ui.Body, ui.Strong, ui.Text)
	case g.at.menu:
		title, note := "Hearth", "Your land's fire. More will be done here."
		ways := []way{{"Go to the training grounds", proto.Grounds}, {"Go to your workshop", proto.Workshop}}
		switch g.at.realm {
		case proto.Grounds:
			title, note, ways = "Training grounds", "An arena with a target to practise on.", []way{{"Go home", proto.Land}}
		case proto.Workshop:
			title, note, ways = "Workshop", "Your own place to build. F flies.", []way{{"Go home", proto.Land}}
		}
		const wide, pad = 360, 5 * ui.Grid
		tall := float32(pad + 40 + 28 + (len(ways)+1)*(ui.ButtonHeight+barGap) + pad)
		saving := g.at.realm == proto.Workshop
		if saving {
			tall += saveRow
		}
		r := ui.Rect{X: (k.W() - wide) / 2, Y: (k.H() - tall) / 2, W: wide, H: tall}
		k.Fill(ui.Scrim)
		k.Panel(r)
		k.Label(r.X+pad, r.Y+pad, title, ui.Heading, ui.Display, ui.Gold)
		k.Label(r.X+pad, r.Y+pad+36, note, ui.Small, ui.Plain, ui.TextDim)
		y := r.Y + pad + 40 + 28
		if saving {
			y = g.drawSaveRow(k, r.X+pad, y, wide-2*pad)
		}
		for _, w := range ways {
			if k.Button(ui.Rect{X: r.X + pad, Y: y, W: wide - 2*pad, H: ui.ButtonHeight}, w.label, ui.Primary, true) {
				g.travel(w.to)
			}
			y += ui.ButtonHeight + barGap
		}
		if k.Button(ui.Rect{X: r.X + pad, Y: y, W: wide - 2*pad, H: ui.ButtonHeight}, "Close", ui.Quiet, true) {
			g.closeMenu()
		}
	case g.promptWord() != "":
		word := g.promptWord()
		const h = 9 * ui.Grid
		wide := 36 + k.Measure(word, ui.Body, ui.Strong) + 2*barPad
		r := ui.PromptAbove(fightBandTop(k.H()), wide, k.W())
		k.PlainPanel(r)
		cap := k.KeyCap(r.X+barPad, r.Y+(h-24)/2, "T")
		k.Label(r.X+barPad+cap+8, r.Y+(h-20)/2, word, ui.Body, ui.Strong, ui.Text)
	}
}

// Things: what the server says is in the world besides players.

const thingsSeen = 60.0 // how far a thing's health shows, in blocks

// drawThings draws the things in the 3D scene.
func drawThings(things map[int]*seen) {
	for _, t := range things {
		if t.kind == proto.Dummy && t.beast == nil {
			impact.DrawDummy(t.pos, t.yaw, t.struck)
		}
	}
}

// markTop gives the top of a harm number. It leaves a grid step above the
// health words even at the number's largest pop, including its outline and
// shadow, while keeping the pop centred on itself.
func markTop(wordsY float32, nominal, size ui.Size, rise float32) float32 {
	bottom := wordsY - ui.Grid - ui.OutlineWidth - ui.ShadowDrop
	middle := bottom - float32(nominal)*popScale/2 - rise
	return middle - float32(size)/2
}

// drawHealth draws, over each thing in view, its health and the harm of
// the blows that have just landed on it.
func (s *scene) drawHealth(cam *flycam.Camera, things map[int]*seen) {
	k := s.hud
	fx, fy, fz := cam.Forward()
	lens := rl.Camera3D{
		Position:   rl.NewVector3(cam.X, cam.Y, cam.Z),
		Target:     rl.NewVector3(cam.X+fx, cam.Y+fy, cam.Z+fz),
		Up:         rl.NewVector3(0, 1, 0),
		Fovy:       fieldOfView,
		Projection: rl.CameraPerspective,
	}
	for _, t := range things {
		at, top := t.drawnAt(), t.top(impact.DummyTall)
		dx, dy, dz := float32(at[0])-cam.X, float32(at[1])+top-cam.Y, float32(at[2])-cam.Z
		far := math.Sqrt(float64(dx*dx + dy*dy + dz*dz))
		if dx*fx+dy*fy+dz*fz <= 0 || far > thingsSeen {
			continue // behind the camera, or too far to matter
		}
		on := rl.GetWorldToScreen(rl.NewVector3(float32(at[0]), float32(at[1])+top+0.35, float32(at[2])), lens)
		x, y := on.X/k.Scale(), on.Y/k.Scale()
		const wide, tall = 120, 10
		most := float32(max(1, t.most))
		bar := ui.Rect{X: x - wide/2, Y: y - tall, W: wide, H: tall}
		k.BarTrail(bar, float32(t.health)/most, float32(t.trail())/most, ui.Danger)
		words := fmt.Sprintf("%d / %d", t.health, t.most)
		wordsY := bar.Y - 20
		k.Label(x-k.Measure(words, ui.Small, ui.Strong)/2, wordsY, words, ui.Small, ui.Strong, ui.Text)
		// A blow's harm starts above the health in words, so it never
		// covers it. The player's own blows are the larger.
		for _, m := range t.marks {
			nominal := ui.Harm
			if !m.mine {
				nominal = ui.Heading + 8
			}
			grow, rise, alpha := markLook(m.age)
			size := ui.Size(float32(nominal) * grow)
			colour := ui.White
			colour.A = uint8(255 * alpha)
			words := fmt.Sprintf("-%d", m.harm)
			k.Outlined(x+m.side-k.Measure(words, size, ui.Strong)/2, markTop(wordsY, nominal, size, rise), words, size, ui.Strong, colour)
		}
	}
}
