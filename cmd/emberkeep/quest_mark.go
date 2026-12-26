package main

import (
	"fmt"
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/castmodel"
	"github.com/TysonLabs/emberkeep/internal/flycam"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The gold marks (#464, docs/ui.md "Quests"): where to go, for a keeper who
// cannot read. In sight of the place a gold pin with the objective's
// picture hangs over it. Out of sight the pin stands where the way there
// leaves the keeper's sight, at the stair or the door to take, and a trail
// of small embers runs along the ground to it: never a pin behind a wall.
// Off the screen the pin waits at the edge and points. The Map has a gold
// star.

// sees3 says whether nothing solid stands between the camera and a point.
func (g *game) sees3(at [3]float64) bool {
	return g.valley != nil && clearSight(g.valley, [3]float64{float64(g.cam.X), float64(g.cam.Y), float64(g.cam.Z)}, at)
}

// standsBy is how far from a mark the one to talk to may stand, in blocks,
// and standsOn how far anybody else, who is there by chance: a pin for logs is
// not over Pip beside them.
const standsBy, standsOn = 5, 1.5

// markTop gives where the pin over a mark's place points: over the head of
// whoever stands there, else a little over the ground.
func (g *game) markTop(m [3]float64) [3]float64 {
	// The one the step is about comes first: two may stand together.
	about, by := func(string) bool { return false }, float64(standsBy)
	if way := g.quests.trail.quest; way == waypointWay || way == rackWay {
		by = standsOn
	} else if o, ok := g.objective(); ok {
		by = standsOn
		about = func(who string) bool { return g.talksNow(o, who) }
	}
	var top [3]float64
	found := false
	for _, c := range g.folk {
		far := by
		if about(c.Key) {
			far = standsBy
		}
		if c.Asleep || math.Hypot(c.At[0]-m[0], c.At[2]-m[2]) > far || math.Abs(c.At[1]-m[1]) > 4 || found && !about(c.Key) {
			continue
		}
		at := c.At
		if e := g.giant.said; e != nil && c.Key == "old_keeper" {
			at, c.Rest = e.Pos, castmodel.Kneel // he is talked to by the lantern, and kneels far behind it
		}
		top, found = [3]float64{at[0], at[1] + castHead(c), at[2]}, true
	}
	if found {
		return top
	}
	return [3]float64{m[0], m[1] + 2.4, m[2]}
}

// --- In the world ---

// questShown is what the quests put in the world this frame.
type questShown struct {
	t      float64
	still  bool
	trail  []trailDot
	bright bool // the answer is being shown
	things []questThingShown
	pieces []setPiece   // the things made of pieces (quest_props.go, #467)
	bodies []questBody  // those that move or are large (quest_props_body.go)
	rays   []questRay   // of the mirrors (quest_marks_ring.go)
	wanted [][3]float64 // where of those the step wants something
	hall   []hallSpot

	lasting  lastingShown   // quest_lasting.go
	outline  []lineBox      // quest_film.go
	thread   [][3]float64   // quest_thread.go
	dragon   *dragonShown   // quest_dragon.go
	rings    []cueRingShown // quest_cues.go
	lit      [][3]float64   // the pictures of the cues
	cushions []cushion      // quest_table.go
	ring     goldRing       // quest_told.go, and how wide and bright it is
	wide     float64
	share    float64
}

// questThingShown is a thing of a quest in the world.
type questThingShown struct {
	art  string
	at   [3]float64
	yaw  float64
	done bool // lit, pulled or in its place
}

// questThingSeen is how far away a quest's things are drawn, in blocks.
const questThingSeen = 96

// questWorldNow gives what the quests put in the world now.
func (g *game) questWorldNow() questShown {
	q := &g.quests
	out := questShown{t: q.age, still: g.settings.ReducedMotion, bright: q.shown, trail: q.trail.dots} // quest_trail.go
	if g.busy() {
		return out
	}
	g.questThings(&out) // quest_props.go
	out.pieces = append(out.pieces, g.bannerPieces()...)
	g.addLasting(&out) // quest_lasting.go
	out.outline = g.buildOutline()
	out.thread = g.threadNow() // quest_thread.go
	out.ring.at, out.wide, out.share = q.ringNow()
	out.hall = g.hallNow()
	g.addFinale(&out) // quest_table.go
	return out
}

// thingArt gives the picture of a quest's thing.
func (g *game) thingArt(p proto.QuestProp) string {
	if q := g.questBook().Quest(p.Quest); q != nil {
		if prop, ok := q.Prop(p.Prop); ok {
			return questPicture(prop.Model, prop.ID)
		}
	}
	return questPicture(p.Prop, "gift")
}

// drawQuestWorld draws the trail, the things and the Great Hall's braziers.
// Call it inside the 3D view.
func (s *scene) drawQuestWorld(lens rl.Camera3D, w questShown) {
	s.quest.pieces.draw(w.pieces)
	s.quest.bodies.draw(s.quest.pieces, w.bodies, w.t)
	s.drawQuestRays(w.rays)
	drawLasting(w.lasting)
	drawOutline(w.outline, w.t, w.still)
	drawThread(w.thread)
	for _, c := range w.cushions {
		drawCushion(c)
	}
	if len(w.thread)+len(w.lasting.lamps)+len(w.trail)+len(w.things)+len(w.hall)+len(w.wanted)+len(w.lasting.stars)+
		len(w.rings)+len(w.lit)+len(w.cushions) == 0 && w.share == 0 && w.dragon == nil {
		return
	}
	at := func(p [3]float64) rl.Vector3 {
		return rl.NewVector3(float32(p[0]), float32(p[1]), float32(p[2]))
	}
	for _, t := range w.things {
		p, yaw := t.at, t.yaw
		if !t.done && !w.still {
			p[1] += 0.25 + 0.12*math.Sin(w.t*2)
			yaw += w.t * 0.7
		}
		drawQuestThing(t.art, p, 1.6, yaw)
	}
	s.drawHallFires(w)
	rl.DrawRenderBatchActive()

	// What is only light writes no depth, and is drawn over what is there.
	tex := s.glow()
	rl.DisableDepthMask()
	rl.BeginBlendMode(rl.BlendAdditive)
	gold := rl.NewColor(0xFF, 0xB8, 0x54, 0xFF)
	lightOf := func(ink rl.Color, p [3]float64, size float32, share float64) {
		rl.DrawBillboard(lens, tex, at(p), size, rl.NewColor(ink.R, ink.G, ink.B, uint8(255*math.Max(0, math.Min(1, share)))))
	}
	light := func(p [3]float64, size float32, share float64) { lightOf(gold, p, size, share) }
	for _, d := range w.trail {
		// A wave of light runs along it, the way to go.
		p, wave := d.at, 0.75
		if !w.still {
			wave = 0.45 + 0.55*math.Pow(0.5+0.5*math.Sin(w.t*5-float64(d.n)*0.75), 2)
			p[1] += 0.08 * math.Sin(w.t*2.6+float64(d.n)*1.7)
		}
		fade := (1 - 0.8*float64(d.ahead)/trailLong) * max(0, d.share)
		size := float32(1.0)
		if w.bright {
			size = 1.7
		}
		ink := gold
		if d.own {
			ink = ui.Sky
		}
		lightOf(ink, p, size, 0.8*wave*fade)
		lightOf(ink, p, size*0.4, wave*fade)
	}
	for _, t := range w.things {
		p := t.at
		p[1] += 0.9
		light(p, 3.2, 0.35)
	}
	for i, p := range w.lasting.stars {
		glow := 0.8
		if !w.still {
			glow = 0.6 + 0.3*math.Sin(w.t*1.3+float64(i)*2.1)
		}
		light(p, 0.32, glow)
	}
	for i, p := range w.lasting.lamps { // the high lanterns
		glow := 0.6
		if !w.still {
			glow += 0.08 * math.Sin(w.t*1.9+float64(i))
		}
		light(p, 4.5, glow)
	}
	for i := 0; i < len(w.thread); i += threadBead {
		glow := 0.5
		if !w.still {
			glow = 0.3 + 0.5*math.Pow(0.5+0.5*math.Sin(w.t*3.2-float64(i)*0.35), 2) // it runs on ahead
		}
		light(w.thread[i], 0.9, glow)
	}
	if w.share > 0 {
		drawGoldRing(w.ring.at, w.wide, w.share)
	}
	for _, p := range w.wanted {
		p[1] += 0.9
		light(p, 3.2, 0.35)
	}
	for _, r := range w.rings {
		drawCueRing(r)
	}
	for _, p := range w.lit {
		light(p, 4.5, 0.4)
	}
	if w.dragon != nil && w.dragon.move != "" {
		light(w.dragon.dragonLight())
	}
	for _, h := range w.hall {
		if h.lit > 0 {
			p := h.fire
			p[1] += 3.2
			light(p, float32(4+4*h.lit), 0.5)
		}
	}
	rl.DrawRenderBatchActive()
	rl.EndBlendMode()
	rl.EnableDepthMask()
	for _, d := range w.trail {
		p := d.at
		if !w.still {
			p[1] += 0.08 * math.Sin(w.t*2.6+float64(d.n)*1.7)
		}
		size := float32(0.3)
		if w.bright {
			size = 0.42
		}
		size *= float32(max(0, d.share)) // it grows as it comes, and shrinks as it goes
		ink, edge := questInk['G'], questInk['b']
		if d.own {
			ink, edge = ui.Sky, waypointEdge
		}
		if d.ahead <= trailClose { // too small to see further off
			rl.DrawCubeWires(at(p), size+0.06, size+0.06, size+0.06, edge)
		}
		rl.DrawCube(at(p), size, size, size, ink)
	}
	rl.DrawRenderBatchActive()
}

// --- Over the world ---

// questPin is where a pin is drawn, in design units: its point at x, y, and
// at the edge of the screen the way it points.
type questPin struct {
	x, y   float32
	edge   bool
	dx, dy float32
}

// The room a pin keeps from the edges, in design units: it stays clear of
// the bars at the foot and of the lines at the top.
const (
	pinSide  = 44
	pinRoom  = 60
	pinUnder = 190
)

// placePin gives where a pin for a point shows on a screen w by h: over it,
// or, when it is off the screen or behind, at the edge on that side. sx, sy
// is where the point is on the screen, and ahead, right and up where it is
// from the camera.
func placePin(sx, sy, w, h float32, ahead, right, up float64) questPin {
	if ahead > 0.1 && sx >= pinRoom && sx <= w-pinRoom && sy >= pinSide+30 && sy <= h-40 {
		return questPin{x: sx, y: sy}
	}
	if ahead < 0 && math.Hypot(right, up) < 0.05*math.Abs(ahead) {
		right = 1 // straight behind: turn right
	}
	// The way on the screen from its middle. Behind the keeper the sides
	// are what counts: up and down say little.
	dx, dy := right, -up
	if ahead <= 0 {
		dy *= 0.2
	}
	l := math.Hypot(dx, dy)
	if l == 0 {
		dx, l = 1, 1
	}
	dx, dy = dx/l, dy/l
	halfW, halfH := float64(w/2-pinRoom), float64(h/2-pinUnder)
	reach := math.Min(halfW/math.Max(1e-6, math.Abs(dx)), halfH/math.Max(1e-6, math.Abs(dy)))
	return questPin{x: w/2 + float32(dx*reach), y: h/2 + float32(dy*reach), edge: true, dx: float32(dx), dy: float32(dy)}
}

// pinOf places the pin for a point of the world, seen from a camera.
func (s *scene) pinOf(cam *flycam.Camera, at [3]float64) questPin {
	k := s.hud
	p := rl.GetWorldToScreen(rl.NewVector3(float32(at[0]), float32(at[1]), float32(at[2])), sparLens(cam))
	fx, fy, fz := cam.Forward()
	f := [3]float64{float64(fx), float64(fy), float64(fz)}
	d := [3]float64{at[0] - float64(cam.X), at[1] - float64(cam.Y), at[2] - float64(cam.Z)}
	l := math.Max(1e-6, math.Hypot(f[0], f[2]))
	r := [3]float64{-f[2] / l, 0, f[0] / l} // to the right of the view
	u := [3]float64{r[1]*f[2] - r[2]*f[1], r[2]*f[0] - r[0]*f[2], r[0]*f[1] - r[1]*f[0]}
	dot := func(a [3]float64) float64 { return a[0]*d[0] + a[1]*d[1] + a[2]*d[2] }
	return placePin(p.X/k.Scale(), p.Y/k.Scale(), k.W(), k.H(), dot(f), dot(r), dot(u))
}

// drawQuestMarks draws the pin over the world, and the stars over those who
// gave a quest that is not tracked.
func (s *scene) drawQuestMarks(g *game, cam *flycam.Camera) {
	t := &g.quests.trail
	if g.busy() || g.inMenu() || cam == nil {
		return
	}
	for _, st := range t.stars {
		if !st.seen {
			continue
		}
		if p := s.pinOf(cam, st.top); !p.edge {
			sc := s.hud.Scale()
			drawStar(sc, p.x, p.y-14, 15, ui.Ground)
			drawStar(sc, p.x, p.y-14, 11, ui.WarmGold)
		}
	}
	_, way, ok := g.pinTo() // quest_trail.go
	if !ok {
		return
	}
	art, or, ink := "star", "", ui.WarmGold
	if t.quest == waypointWay {
		art, ink = "map", ui.Sky
	} else if o, ok := g.objective(); ok {
		art, or = o.step.Icon, o.step.Kind
	}
	if way {
		art, or = "go", ""
	}
	s.drawPin(s.clearPin(g, s.pinOf(cam, t.pin)), art, or, ink, int(dist3(t.goal, g.player.Pos)/2), g)
}

// clearPin moves a pin off the quest line, to its left, and up over what is at
// the foot of the screen: both are to be seen.
func (s *scene) clearPin(g *game, p questPin) questPin {
	r := g.planTracker(s.hud).r
	if r.H > 0 && p.x > r.X-pinSide && p.y > r.Y-10 && p.y-pinSide-30 < r.Y+r.H {
		p.x = r.X - pinSide
	}
	p = g.clearPartyPin(p)
	boxes := g.footBoxes(s.hud.W(), s.hud.H())
	if p.edge {
		p.y = edgePinOver(p, boxes)
	} else {
		p.y = pinOver(p.x, p.y, boxes)
	}
	return p
}

// pinPoint is how far a pin's point goes out from the middle of its square,
// for a direction: through the square's side, whichever way it is.
func pinPoint(dx, dy float32) float32 {
	return (pinSide/2)/max(float32(math.Abs(float64(dx))), float32(math.Abs(float64(dy)))) + 12
}

// edgePinOver lifts a pin at the edge of the screen over what it would hide
// at the foot, with its point, its dark edge (4) and its bob (3).
func edgePinOver(p questPin, boxes []ui.Rect) float32 {
	out := pinPoint(p.dx, p.dy) + 4
	rx := max(pinSide/2+2, out*float32(math.Abs(float64(p.dx)))) + 3
	ry := max(pinSide/2+2, out*float32(math.Abs(float64(p.dy)))) + 3
	y := p.y
	for _, b := range boxes {
		if p.x+rx > b.X && p.x-rx < b.X+b.W && y+ry > b.Y {
			y = b.Y - ry
		}
	}
	return y
}

// footBoxes are what stands at the foot of the screen: the bar with the
// prompt over it, the player's health and level, and the buttons.
func (g *game) footBoxes(w, h float32) []ui.Rect {
	bar := ui.BarPanel(barCells, w, h)
	if g.mode == fighting {
		bar = ui.FightBand(6, w, h)
	}
	const prompt = ui.PromptGap + 40
	top := g.promptTop(h) - prompt
	menus, _ := microPanel(g.mode, w, h)
	v := g.vitalsAt(w, h)
	return []ui.Rect{{X: bar.X, Y: top, W: bar.W, H: h - top}, menus, {X: hudMargin, Y: v.top, W: max(v.room, v.potion.X+v.potion.W-hudMargin), H: h - v.top}}
}

// pinOver lifts a pin at x, y over what it would hide at the foot of the
// screen. It still points down to its place.
func pinOver(x, y float32, boxes []ui.Rect) float32 {
	for _, b := range boxes {
		if x > b.X-pinSide/2 && x < b.X+b.W+pinSide/2 && y > b.Y {
			y = b.Y
		}
	}
	return y
}

// drawPin draws a pin, gold or the waypoint's sky blue, with a picture in it: a square with a point down
// to its place, or at the edge of the screen one that points outwards. Under
// it stands how far the place is, in metres.
func (s *scene) drawPin(p questPin, art, or string, ink rl.Color, metres int, g *game) {
	k := s.hud
	sc := k.Scale()
	bob := float32(0)
	if !g.settings.ReducedMotion {
		bob = float32(3 * math.Sin(g.quests.age*3))
	}
	v := func(x, y float32) rl.Vector2 { return rl.NewVector2(x*sc, y*sc) }
	tri := func(a, b, c rl.Vector2, ink rl.Color) {
		rl.DrawTriangle(a, b, c, ink)
		rl.DrawTriangle(a, c, b, ink) // one of the two windings is drawn
	}
	r := ui.Rect{X: p.x - pinSide/2, Y: p.y - pinSide - 14 + bob, W: pinSide, H: pinSide}
	dx, dy := float32(0), float32(1)
	if p.edge {
		dx, dy = p.dx, p.dy
		r.X, r.Y = p.x-pinSide/2+dx*bob, p.y-pinSide/2+dy*bob
	}
	cx, cy := r.X+r.W/2, r.Y+r.H/2
	out := pinPoint(dx, dy)
	point := func(more, half float32, ink rl.Color) {
		tri(v(cx+dx*(out+more), cy+dy*(out+more)), v(cx-dy*half, cy+dx*half), v(cx+dy*half, cy-dx*half), ink)
	}
	point(4, 19, ui.Ground)
	k.Box(ui.Rect{X: r.X - 2, Y: r.Y - 2, W: r.W + 4, H: r.H + 4}, ui.Ground, ui.Ground, 1)
	point(0, 14, ink)
	k.Box(r, ink, ui.Cream, 1)
	k.Box(r.Inset(4), ui.PanelRaised, ui.PanelRaised, 1)
	s.drawQuestArt(g, art, or, r.X+4, r.Y+4, pinSide-8, 1)
	if metres >= 5 {
		words := fmt.Sprintf("%d m", metres)
		wx := cx - k.Measure(words, ui.Small, ui.Strong)/2
		wy := r.Y - 20
		if p.edge && dy < -0.5 {
			wy = r.Y + r.H + 6
		}
		k.Outline(wx, wy, words, ui.Small, ui.Strong, ui.Cream, 2)
	}
}

// waypointEdge is the dark edge of the waypoint's embers.
var waypointEdge = rl.NewColor(0x1E, 0x56, 0x82, 0xFF)

// tickGrown gives how much of the tick is drawn, from 0 to 1.
func tickGrown(since float64, still bool) float32 {
	if still {
		return 1
	}
	return float32(math.Max(0, math.Min(1, since/0.25)))
}

// drawTick draws a tick in a green disc, side across, share of it drawn.
func drawTick(k *ui.Kit, x, y, side, share float32) {
	sc := k.Scale()
	v := func(u, w float32) rl.Vector2 { return rl.NewVector2((x+u*side)*sc, (y+w*side)*sc) }
	rl.DrawCircleV(v(0.5, 0.5), side*0.58*sc, ui.Ground)
	rl.DrawCircleV(v(0.5, 0.5), side*0.5*sc, ui.Good)
	a, b, c := v(0.24, 0.52), v(0.43, 0.7), v(0.76, 0.32)
	thick := side * 0.13 * sc
	first := min(1, share*2.5)
	rl.DrawLineEx(a, rl.NewVector2(a.X+(b.X-a.X)*first, a.Y+(b.Y-a.Y)*first), thick, ui.Ground)
	if rest := (share - 0.4) / 0.6; rest > 0 {
		rl.DrawCircleV(b, thick/2, ui.Ground)
		rl.DrawLineEx(b, rl.NewVector2(b.X+(c.X-b.X)*rest, b.Y+(c.Y-b.Y)*rest), thick, ui.Ground)
	}
}

// drawQuestBurst draws the small burst of light of a thing done, round x, y:
// rays and sparkles that go out and fade. With reduced motion it is a glow
// that only fades.
func (s *scene) drawQuestBurst(x, y float32, since float64, still bool) {
	const last = 0.9
	if since >= last {
		return
	}
	k := s.hud
	sc := k.Scale()
	share := float32(since / last)
	alpha := 1 - share
	grown := 1 - (1-share)*(1-share)
	if still {
		grown = 0.6
	}
	mid := rl.NewVector2(x*sc, y*sc)
	rl.DrawCircleGradient(mid, 110*sc, fadedBy(ui.WarmGold, 0.7*alpha), fadedBy(ui.WarmGold, 0))
	for i := range 12 {
		a := float64(i) * math.Pi / 6
		dx, dy := float32(math.Cos(a)), float32(math.Sin(a))
		from, to := 30+30*grown, 44+58*grown
		if i%2 == 1 {
			to -= 14
		}
		rl.DrawLineEx(rl.NewVector2((x+dx*from)*sc, (y+dy*from)*sc), rl.NewVector2((x+dx*to)*sc, (y+dy*to)*sc), 3*sc, fadedBy(ui.Cream, alpha))
	}
	for i := range 6 {
		a := float64(i)*math.Pi/3 + 0.4
		d := 40 + 62*grown
		drawSparkle(sc, x+float32(math.Cos(a))*d-7, y+float32(math.Sin(a))*d-7, 14, fadedBy(ui.WarmGold, alpha))
	}
}
