package main

import (
	"fmt"
	"image/color"
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/codex"
	"github.com/TysonLabs/emberkeep/internal/flycam"
	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/server"
	"github.com/TysonLabs/emberkeep/internal/view"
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
	realm    int     // the world the player is in: proto.Land or proto.Grounds
	menu     bool    // the hearth's menu is open
	asked    float64 // seconds since the server was asked; 0 when it was not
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
	return !g.busy() && (g.at.realm == proto.Grounds || g.atHearth())
}

// toggleMenu opens the menu, where there is one, or closes it.
func (g *game) toggleMenu() {
	if g.at.menu {
		g.closeMenu()
		return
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
	g.taps = [2]view.Tap{}
	g.repeat = 0
	g.changingMode = true
}

// travel asks the server to take the player to another world.
func (g *game) travel(to int) {
	if g.busy() || to == g.at.realm {
		return
	}
	// The server judges the hearth from where it last heard the player
	// stands: tell it now.
	g.tell(proto.Moved{Pos: g.player.Pos, Yaw: g.turned})
	g.reported, g.reportedYaw = g.player.Pos, g.turned
	g.tell(proto.Travel{To: to})
	g.at.asked = 1e-9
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
	if (e.World != proto.Land && e.World != proto.Grounds) || !finite(e.At[0], e.At[1], e.At[2], e.Yaw) ||
		e.Chunks < 0 || e.Chunks > maxArriving {
		return false
	}
	// Everything known of the old world is over.
	*g.valley = world.World{}
	g.others, g.things = nil, nil
	g.thrown = effects{} // what was thrown up stays in the old world
	g.target = target{}
	if g.at.realm == proto.Grounds && e.World == proto.Land {
		g.stats.backs++
	}
	g.at = travel{realm: e.World, arriving: e.Chunks, cleared: true, arrived: e.Chunks == 0}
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

// drawTravel draws what the hearth has to say: the key that opens the
// menu, the menu, or that the player is on the way.
func (s *scene) drawTravel(g *game) {
	k := s.hud
	p := planBar(fightSlots, k.W(), k.H())
	switch {
	case g.busy():
		line := "Going to the training grounds"
		if g.at.realm == proto.Grounds && g.at.asked > 0 || g.at.realm == proto.Land && g.at.arriving > 0 {
			line = "Going home"
		}
		const h = 9 * ui.Grid
		wide := k.Measure(line, ui.Body, ui.Strong) + 2*barPad
		r := ui.Rect{X: (k.W() - wide) / 2, Y: (k.H() - h) / 2, W: wide, H: h}
		k.Panel(r)
		k.LabelIn(r, line, ui.Body, ui.Strong, ui.Text)
	case g.at.menu:
		title, note, button, to := "Hearth", "Your land's fire. More will be done here.", "Go to the training grounds", proto.Grounds
		if g.at.realm == proto.Grounds {
			title, note, button, to = "Training grounds", "An arena with a target to practise on.", "Go home", proto.Land
		}
		const wide, pad = 360, 5 * ui.Grid
		tall := float32(pad + 40 + 28 + 2*(ui.ButtonHeight+barGap) + pad)
		r := ui.Rect{X: (k.W() - wide) / 2, Y: (k.H() - tall) / 2, W: wide, H: tall}
		k.Fill(ui.Scrim)
		k.Panel(r)
		k.Label(r.X+pad, r.Y+pad, title, ui.Heading, ui.Display, ui.Gold)
		k.Label(r.X+pad, r.Y+pad+36, note, ui.Small, ui.Plain, ui.TextDim)
		y := r.Y + pad + 40 + 28
		if k.Button(ui.Rect{X: r.X + pad, Y: y, W: wide - 2*pad, H: ui.ButtonHeight}, button, ui.Primary, true) {
			g.travel(to)
		}
		y += ui.ButtonHeight + barGap
		if k.Button(ui.Rect{X: r.X + pad, Y: y, W: wide - 2*pad, H: ui.ButtonHeight}, "Close", ui.Quiet, true) {
			g.closeMenu()
		}
	case g.mayTravel():
		word := "Hearth"
		if g.at.realm == proto.Grounds {
			word = "Leave"
		}
		const h = 9 * ui.Grid
		wide := 36 + k.Measure(word, ui.Body, ui.Strong) + 2*barPad
		r := ui.Rect{X: (k.W() - wide) / 2, Y: p.panel.Y - barGap - h, W: wide, H: h}
		k.Panel(r)
		cap := k.KeyCap(r.X+barPad, r.Y+(h-24)/2, "T")
		k.Label(r.X+barPad+cap+8, r.Y+(h-20)/2, word, ui.Body, ui.Strong, ui.Text)
	}
}

// Things: what the server says is in the world besides players.

var (
	dummyWood  = rl.NewColor(0x6E, 0x4C, 0x2A, 255)
	dummyDark  = rl.NewColor(0x3F, 0x2B, 0x17, 255)
	dummyStraw = rl.NewColor(0xC9, 0xA2, 0x4B, 255)
	dummySack  = rl.NewColor(0xA8, 0x84, 0x3A, 255)
	dummyMark  = rl.NewColor(0xB2, 0x3A, 0x2E, 255)
)

const (
	dummyTall  = 2.3  // to the top of its head, in blocks
	dummyRock  = 0.35 // seconds it rocks after a blow
	dummyLean  = 14.0 // degrees it leans back at the blow
	thingsSeen = 60.0 // how far a thing's health shows, in blocks
)

// drawThings draws the things in the 3D scene.
func drawThings(things map[int]*seen) {
	for _, t := range things {
		if t.kind == proto.Dummy {
			drawDummy(t)
		}
	}
}

// drawDummy draws a target to practise on: a post on a foot, a straw body
// with a round mark, arms on a bar and a sack for a head. It faces +X
// before it is turned, and rocks back from a blow.
func drawDummy(t *seen) {
	wood, straw, sack, target := dummyWood, dummyStraw, dummySack, dummyMark
	if t.struck < hitFlash {
		wood, straw, sack, target = flashed(wood), flashed(straw), flashed(sack), flashed(target)
	}
	lean := float32(0)
	if t.struck < dummyRock {
		left := 1 - t.struck/dummyRock
		lean = float32(dummyLean * left * math.Cos(t.struck*30))
	}
	box := func(x, y, z, w, h, d float32, c color.RGBA) {
		rl.DrawCubeV(rl.NewVector3(x, y+h/2, z), rl.NewVector3(w, h, d), c)
		rl.DrawCubeWiresV(rl.NewVector3(x, y+h/2, z), rl.NewVector3(w, h, d), dummyDark)
	}
	rl.PushMatrix()
	rl.Translatef(float32(t.pos[0]), float32(t.pos[1]), float32(t.pos[2]))
	rl.Rotatef(float32(-t.yaw*180/math.Pi), 0, 1, 0)
	box(0, 0, 0, 0.9, 0.12, 0.9, wood)
	rl.Rotatef(lean, 0, 0, 1) // back, away from where it faces
	box(0, 0.12, 0, 0.2, 1.7, 0.2, wood)
	box(0, 0.75, 0, 0.5, 0.95, 0.75, straw)
	box(0, 1.42, 0, 0.16, 0.16, 1.6, wood)
	box(0, 1.75, 0, 0.44, 0.46, 0.44, sack)
	// The mark to aim at, on its front.
	rl.DrawCubeV(rl.NewVector3(0.26, 1.22, 0), rl.NewVector3(0.02, 0.34, 0.34), target)
	rl.DrawCubeV(rl.NewVector3(0.27, 1.22, 0), rl.NewVector3(0.02, 0.14, 0.14), straw)
	rl.PopMatrix()
}

// flashed gives a colour as it is drawn in the moment a blow lands: near
// white, with a trace of the colour so the shape still reads.
func flashed(c color.RGBA) color.RGBA {
	mix := func(v uint8) uint8 { return uint8(int(v)/5 + 255*4/5) }
	return color.RGBA{mix(c.R), mix(c.G), mix(c.B), c.A}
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
		dx, dy, dz := float32(t.pos[0])-cam.X, float32(t.pos[1])+dummyTall-cam.Y, float32(t.pos[2])-cam.Z
		far := math.Sqrt(float64(dx*dx + dy*dy + dz*dz))
		if dx*fx+dy*fy+dz*fz <= 0 || far > thingsSeen {
			continue // behind the camera, or too far to matter
		}
		at := rl.GetWorldToScreen(rl.NewVector3(float32(t.pos[0]), float32(t.pos[1])+dummyTall+0.35, float32(t.pos[2])), lens)
		x, y := at.X/k.Scale(), at.Y/k.Scale()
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
