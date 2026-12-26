package main

import (
	"fmt"
	"image/color"
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/impact"
	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/codex"
	"github.com/TysonLabs/emberkeep/internal/flycam"
	"github.com/TysonLabs/emberkeep/internal/loot"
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
	realm    int     // the world the player is in: proto.Land, proto.Grounds, proto.Workshop or proto.Dungeon
	scene    string  // the quest's set piece the player is in (proto.SceneState)
	copy     *copyOf // what that is a copy of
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
	x, z := g.land.Grid().Centre(g.land.Layout.Place(me))
	return math.Hypot(g.player.Pos[0]-x, g.player.Pos[2]-z) <= hearthNear
}

// busy says the player is between two worlds: the body does not move and
// the server is told nothing, because it would take it as said in the
// world the player is leaving.
func (g *game) busy() bool { return g.at.asked > 0 || g.at.arriving > 0 }

// mayTravel says whether the prompt offers something of the place: in the
// training grounds or the workshop, beside the hearth, or in a dungeon
// arch of the Keep (#429). The Guide's Go buttons work from anywhere
// (protocol 9).
func (g *game) mayTravel() bool {
	if g.busy() {
		return false
	}
	if _, ok := g.inArch(); ok {
		return true
	}
	if _, _, ok := g.secretAt(); ok {
		return true
	}
	if _, ok := g.chestAt(); ok || g.atBoard() {
		return true
	}
	return g.at.realm == proto.Grounds || g.at.realm == proto.Workshop || g.atHearth()
}

// closeMenu closes the menu. The click that closed it is not also a blow.
func (g *game) closeMenu() {
	g.at.menu = false
	g.shop.name.Stop()
	g.myPage.asking = false
	g.shelvePainter()
	g.closeHearth()
	g.guide.board, g.guide.used = false, false // #451, #507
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
// workshop: above the body and behind it, in blocks. workshopAim is how
// far into the room, from its near edge, the camera looks: near enough
// that the floor it looks at is within armReach, so the first click
// places a block (#296).
const workshopRise, workshopBack, workshopAim = 6, 3, 4

// workshopArrival gives where the camera is and the point it looks at on
// arriving in the workshop at at.
func workshopArrival(at [3]float64) (eye, look [3]float32) {
	eye = [3]float32{float32(at[0]), float32(at[1]) + workshopRise, float32(at[2]) - workshopBack}
	look = [3]float32{float32(workshop.Min + workshop.Size/2), float32(workshop.Floor), float32(workshop.Min + workshopAim)}
	return eye, look
}

// travel asks the server to take the player to another world.
func (g *game) travel(to int) {
	if g.busy() || to == g.at.realm {
		return
	}
	// Home is where the player leaves the land, and the server knows it from
	// where it last heard the player stands: tell it now.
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
	if (e.World != proto.Land && e.World != proto.Grounds && e.World != proto.Workshop && e.World != proto.Dungeon && e.World != proto.Scene) || !finite(e.At[0], e.At[1], e.At[2], e.Yaw) ||
		e.Chunks < 0 || e.Chunks > maxArriving {
		return false
	}
	if g.rpg.open == rpgMap {
		g.closeRPG() // it was of the old world: a friend started a dungeon
	}
	g.myPage.asking = false
	g.shelvePainter() // the menu goes with the old world
	// Everything known of the old world is over.
	*g.valley = world.World{}
	landChanges.Add(1)
	g.regrow.Clear()
	g.pops.Clear() // the new world is meshed whole
	g.others, g.things, g.folk = nil, nil, nil
	g.sclock, g.warnings = serverClock{}, nil                      // the clock is learnt again from the new world's events
	g.thrown = impact.Effects{Surface: g.surface, Lay: g.layRound} // what was thrown up stays in the old world
	g.trail.Clear()                                                // so does the player's last blade ribbon
	g.glows = impact.Glows{}                                       // its flashes of light stay there too
	g.target = target{}
	g.arenas, g.landBoss = nil, nil
	g.dungeon, g.props = nil, nil    // a run's state comes after Entered (#324)
	g.ward, g.wardBanners = nil, nil // and a ward's state and overlays (#443)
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

	if (e.World == proto.Grounds || e.World == proto.Dungeon || e.World == proto.Scene) && g.mode == building {
		g.changeMode() // the grounds, the dungeons and a quest's scenes are for fighting
	}
	if e.World == proto.Workshop {
		if g.mode == fighting {
			g.changeMode() // the workshop is for building
		}
		// Move round what is built from the air; Z lands the body. The
		// camera starts above and behind the body, looking down into the
		// room, so the view is not from inside the player's own head.
		g.flying = true
		eye, look := workshopArrival(e.At)
		g.cam.X, g.cam.Y, g.cam.Z = eye[0], eye[1], eye[2]
		g.cam.LookAt(look[0], look[1], look[2])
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
		landChanges.Add(1)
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
	s.inView, s.farWater = s.inView[:0], s.farWater[:0]
	s.alive = nil // the Keep's life is the land's
	s.dropFar()   // and so is the far view
	s.dropFarGlow()
	if s.props != nil {
		s.props.unload()
		s.dpieces.unload()
		s.hpieces.unload()
		s.quest.pieces.unload()
	}
	if s.plot != nil {
		s.plot.hide()
	}
}

// noLand tells the block shader that there are no hexagons: nothing is in
// mist. It is for a world that is not the land.
func (s *scene) noLand() {
	s.bog = nil // nor the bog
	s.bogCount(0)
	s.meadow = nil // nor the meadow, nor a hearth
	s.meadowCount(0)
	s.crags = nil
	s.cragsCount(0)
	s.amber = nil
	s.amberCount(0)
	s.mountain = nil
	s.mountainCount(0)
	s.hearths = nil
	rl.SetShaderValue(s.material.Shader, s.placedN, []float32{math.Float32frombits(0)}, rl.ShaderUniformInt)
	s.setFarZone(farZone{}) // no Keep
	s.setKeepLight(keepLight{})
}

// promptWord gives the word beside the prompt's key cap (promptKey): what F
// does here, or "Guide" for Tab, in the training grounds and in the workshop,
// where the Guide is the way on. It is "" elsewhere, and during a Sparring run,
// where the prompt would cover the ground under the player's feet, where
// telegraphs show.
func (g *game) promptWord() string {
	if g.duelWord() != "" {
		return "" // F answers the duel card before taking a hand.
	}
	if w, use := g.weaponUses(); use != nil {
		return w // in a fight too: a friend holds out a hand (#469)
	}
	if g.duel.on && g.at.realm == proto.Grounds && g.duel.side(me) >= 0 {
		return "" // the duel's card has its keys (#635)
	}
	if h, ok := g.questHere(); ok {
		return h.word // F there talks, takes or uses for a quest (#464)
	}
	if g.rackHere() {
		return rackTake // the first weapon (#609)
	}
	if d, ok := g.lootHere(); ok && !g.questModal() {
		return "Pick up " + loot.Built().Name(d.Item) // #604
	}
	if _, ok := g.standHere(); ok && !g.inMenu() {
		return "Armour stand" // F there opens it (#604)
	}
	if _, ok := g.waystoneHere(); ok && !g.questModal() {
		return "Waystone" // F there opens the Map to travel (#633)
	}
	if b, ok := g.bannerHere(); ok && !g.questModal() {
		return g.bannerWord(b) // F there turns the boss's challenge (#635)
	}
	switch {
	case !g.mayTravel() || g.questModal() || g.at.realm == proto.Grounds && (g.spar != nil || g.sparUI.open()):
		return ""
	case g.inRing():
		return "Spar"
	case g.atHearth():
		return "Hearth" // F there opens the Hearth station (#337)
	}
	if a, ok := g.inArch(); ok {
		return archWord(a) // F there opens the arch's dungeon (#429)
	}
	if _, w, ok := g.secretAt(); ok {
		return w // F there uses the Keep's secret (#444)
	}
	if c, ok := g.chestAt(); ok {
		return g.chestWord(c) // F there opens the Keep's chest (#451)
	}
	if g.atBoard() {
		return "Bounties" // F there opens the Guide's Bounties page
	}
	if _, w, ok := g.strawAt(); ok {
		return w // F there asks a straw keeper for its skill (#484)
	}
	return guideWord
}

// drawTravel draws what the hearth has to say: the key that opens the
// menu, the menu, or that the player is on the way.
func (s *scene) drawTravel(g *game) {
	k := s.hud
	switch {
	case g.busy():
		line := "Going to the training grounds"
		switch {
		case g.at.asked > 0 && g.at.going == proto.Dungeon || g.at.asked == 0 && g.at.realm == proto.Dungeon:
			line = "Going to the dungeon"
		case g.at.asked == 0 && g.at.realm == proto.Scene:
			line = "Here we go!"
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
		s.drawGuide(g)
	case g.library.open:
		// The Build Library is drawn with the bar, and nothing is
		// offered over it.
	case g.promptWord() != "":
		word := g.promptWord()
		key := promptKey(word)
		const h = 9 * ui.Grid
		wide := k.KeyCapWidth(key) + 8 + k.Measure(word, ui.Body, ui.Strong) + 2*barPad
		r := ui.PromptAbove(g.promptTop(k.H()), wide, k.W())
		k.PlainPanel(r)
		cap := k.KeyCap(r.X+barPad, r.Y+(h-24)/2, key)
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

// levelWords gives a creature's level as its bar shows it, "Lv 9", and
// its colour (#367): danger red when it is above the keeper's level, so
// their blows do less to it; "" for a thing with no level.
func levelWords(level, keeper int) (string, color.RGBA) {
	if level <= 0 {
		return "", ui.Text
	}
	if level > keeper {
		return fmt.Sprintf("Lv %d", level), ui.Danger
	}
	return fmt.Sprintf("Lv %d", level), ui.Text
}

// markTop gives the top of a harm number. It leaves a grid step above the
// health words even at the number's largest pop, including its outline and
// shadow, while keeping the pop centred on itself.
func markTop(wordsY float32, nominal, size ui.Size, rise float32) float32 {
	bottom := wordsY - ui.Grid - ui.OutlineWidth - ui.ShadowDrop
	middle := bottom - float32(nominal)*popScale/2 - rise
	return middle - float32(size)/2
}

// drawHealth draws, over each thing in view, the harm of the blows that
// have just landed on it, and over those in bars its health too, after
// its level (#367). The boss, whose bar is at the top of the screen, has
// its harm alone (#340).
func (s *scene) drawHealth(cam *flycam.Camera, things, bars map[int]*seen, keeper int) {
	k := s.hud
	fx, fy, fz := cam.Forward()
	lens := rl.Camera3D{
		Position:   rl.NewVector3(cam.X, cam.Y, cam.Z),
		Target:     rl.NewVector3(cam.X+fx, cam.Y+fy, cam.Z+fz),
		Up:         rl.NewVector3(0, 1, 0),
		Fovy:       fieldOfView,
		Projection: rl.CameraPerspective,
	}
	for id, t := range things {
		barred := bars[id] != nil
		if !barred && len(t.marks) == 0 {
			continue
		}
		at, top := t.drawnAt(), t.top(impact.DummyTall)
		dx, dy, dz := float32(at[0])-cam.X, float32(at[1])+top-cam.Y, float32(at[2])-cam.Z
		far := math.Sqrt(float64(dx*dx + dy*dy + dz*dz))
		if dx*fx+dy*fy+dz*fz <= 0 || far > thingsSeen {
			continue // behind the camera, or too far to matter
		}
		on := rl.GetWorldToScreen(rl.NewVector3(float32(at[0]), float32(at[1])+top+0.35, float32(at[2])), lens)
		x, y := on.X/k.Scale(), on.Y/k.Scale()
		const wide, tall = 120, 10
		wordsY := y + 10 // no bar: the harm starts just over its head
		if barred {
			wordsY = y - tall - 20
			most := float32(max(1, t.most))
			bar := ui.Rect{X: x - wide/2, Y: y - tall, W: wide, H: tall}
			k.BarTrail(bar, float32(t.health)/most, float32(t.trail())/most, ui.Danger)
			words := fmt.Sprintf("%d / %d", t.health, t.most)
			lv, ink := levelWords(t.level, keeper)
			if lv != "" {
				// "Lv 9" before the health, in danger red when it is above
				// the keeper's level: their blows do less (#367).
				lv += "  "
			}
			lx := x - (k.Measure(lv, ui.Small, ui.Strong)+k.Measure(words, ui.Small, ui.Strong))/2
			k.Label(lx, wordsY, lv, ui.Small, ui.Strong, ink)
			k.Label(lx+k.Measure(lv, ui.Small, ui.Strong), wordsY, words, ui.Small, ui.Strong, ui.Text)
		}
		// A blow's harm starts above the health in words, so it never
		// covers it. The player's own blows are the larger, and a blow in
		// the boss's glow the largest, in gold with ×2!.
		for _, m := range t.marks {
			nominal, colour, words := markStyle(m)
			grow, rise, alpha := markLook(m.age)
			size := ui.Size(float32(nominal) * grow)
			colour.A = uint8(255 * alpha)
			k.Outlined(x+m.side-k.Measure(words, size, ui.Strong)/2, markTop(wordsY, nominal, size, rise), words, size, ui.Strong, colour)
		}
	}
}
