package main

import (
	"fmt"
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/castmodel"
	"github.com/TysonLabs/emberkeep/internal/flycam"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
)

// The gold marks (#464, docs/ui.md "Quests"): where to go, for a keeper who
// cannot read. In sight of the place a gold pin with the objective's
// picture hangs over it. Out of sight the pin stands where the way there
// leaves the keeper's sight, at the stair or the door to take, and a trail
// of small embers runs along the ground to it: never a pin behind a wall.
// Off the screen the pin waits at the edge and points. The small map has a
// gold star.

const (
	questEyesEvery = 0.15 // how often it is looked whether the place is in sight, in seconds
	questSeenFar   = 220  // the furthest a place is in sight, in blocks
	questAgain     = 1.2  // the least time between two searches for the way
	questOff       = 6.0  // how far off the way a keeper is before it is worked out again
	questStray     = 40.0 // how far off it is still the way to go back to
	questTrailLong = 26   // embers, one a block
	questAhead     = 48   // how far along the way a place in sight is looked for
)

// questTrail is the way to the nearest gold mark.
type questTrail struct {
	on     bool
	goal   [3]float64
	seen   bool // the goal is in sight
	path   *questPath
	lead   [3]float64 // where the pin stands while the goal is not in sight
	leads  bool
	at     int // where on the way the keeper is
	eyesIn float64
	since  float64 // since the last search began
	ready  bool    // it is to one who has a quest to give (quest_ready.go)
	quiet  bool    // and the keeper said not now: only the star is left
}

// passTrail keeps the way to the gold mark up to date. It reads the world,
// so it is called on the frame thread.
func (g *game) passTrail(dt float64) {
	t := &g.quests.trail
	marks := g.quests.marker.Marks
	next, ready := g.pointed() // quest_ready.go
	if len(marks) == 0 && ready {
		marks = [][3]float64{next.at}
	} else {
		ready = false
	}
	if len(marks) == 0 || g.busy() || g.valley == nil {
		*t = questTrail{}
		return
	}
	p := g.player.Pos
	// The nearest mark, and the one already led to while it is as good.
	best, far := marks[0], math.Inf(1)
	for _, m := range marks {
		d := math.Hypot(math.Hypot(m[0]-p[0], m[2]-p[2]), m[1]-p[1])
		if t.on && m == t.goal {
			d -= 4
		}
		if d < far {
			best, far = m, d
		}
	}
	if !t.on || best != t.goal {
		*t = questTrail{on: true, goal: best, since: questAgain}
	}
	t.ready, t.quiet = ready, ready && g.hushed()
	t.since += dt
	if t.path != nil {
		t.path.search(g.valley, pathPerFrame)
	}
	if t.eyesIn -= dt; t.eyesIn > 0 {
		return
	}
	t.eyesIn = questEyesEvery
	top := g.markTop(t.goal)
	t.seen = far <= questSeenFar && (g.sees3(top) || g.sees3([3]float64{t.goal[0], t.goal[1] + 1.2, t.goal[2]}))
	if t.seen || g.flying || t.quiet {
		t.leads = false
		return
	}
	g.followPath(t)
}

// followPath finds where on the way the keeper is, and how far along it
// they can see. It starts a search when there is none or they have left
// the way.
func (g *game) followPath(t *questTrail) {
	p := g.player.Pos
	if t.path != nil && !t.path.done {
		return
	}
	off := math.Inf(1)
	if t.path != nil {
		t.at, off = t.path.near(p)
		from := t.path.from.middle()
		switch {
		case t.path.leads(t.goal):
		case t.path.most == pathShort:
			off = math.Inf(1) // no short way back to it: all of it anew
		case math.Hypot(from[0]-p[0], from[2]-p[2]) <= questStray:
			t.leads = false
			return // there was no way from here a moment ago
		default:
			off = math.Inf(1)
		}
	}
	if off > questOff {
		if t.since >= questAgain {
			if old := t.path; old != nil && old.whole && off <= questStray {
				t.path = old.rejoin(g.valley, p, t.at)
			} else {
				t.path = questWay(g.valley, g.land, p, t.goal)
			}
			t.since = 0
			t.path.search(g.valley, pathPerFrame)
		}
		return
	}
	t.leads = false
	for i := min(len(t.path.way)-1, t.at+questAhead); i > t.at+2; i-- {
		m := t.path.way[i].middle()
		m[1] += 1.6
		if g.sees3(m) {
			t.lead, t.leads = m, true
			break
		}
	}
}

// sees3 says whether nothing solid stands between the camera and a point.
func (g *game) sees3(at [3]float64) bool {
	return g.valley != nil && clearSight(g.valley, [3]float64{float64(g.cam.X), float64(g.cam.Y), float64(g.cam.Z)}, at)
}

// markTop gives where the pin over a mark's place points: over the head of
// whoever stands there, else a little over the ground.
func (g *game) markTop(m [3]float64) [3]float64 {
	// The one the step is about comes first: two may stand together.
	about := func(string) bool { return false }
	if o, ok := g.objective(); ok {
		about = func(who string) bool { return g.talksNow(o, who) }
	}
	var top [3]float64
	found := false
	for _, c := range g.folk {
		if c.Asleep || math.Hypot(c.At[0]-m[0], c.At[2]-m[2]) > 5 || math.Abs(c.At[1]-m[1]) > 4 || found && !about(c.Key) {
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
	trail  [][3]float64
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
	out := questShown{t: q.age, still: g.settings.ReducedMotion, bright: q.shown}
	if g.busy() {
		return out
	}
	if t := &q.trail; t.on && !t.seen && !g.flying && !t.quiet && t.path.leads(t.goal) {
		out.trail = trailPoints(t.path.way, t.at)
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

// trailPoints gives where the embers of the trail are: a little over the
// way, which is made smooth, as a way over blocks turns only square.
func trailPoints(way []pathSpot, at int) [][3]float64 {
	var out [][3]float64
	for i := at + 2; i < len(way) && len(out) < questTrailLong; i++ {
		var sum [3]float64
		n := 0.0
		for j := max(0, i-3); j <= min(len(way)-1, i+3); j++ {
			m := way[j].middle()
			for a := range sum {
				sum[a] += m[a]
			}
			n++
		}
		// The height is the place's own, so that none is in a stair.
		out = append(out, [3]float64{sum[0] / n, float64(way[i][1]) + 0.35, sum[2] / n})
	}
	return out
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
	light := func(p [3]float64, size float32, share float64) {
		rl.DrawBillboard(lens, tex, at(p), size, rl.NewColor(0xFF, 0xB8, 0x54, uint8(255*math.Max(0, math.Min(1, share)))))
	}
	for i, p := range w.trail {
		// A wave of light runs along it, the way to go.
		wave := 0.75
		if !w.still {
			wave = 0.45 + 0.55*math.Pow(0.5+0.5*math.Sin(w.t*5-float64(i)*0.75), 2)
			p[1] += 0.08 * math.Sin(w.t*2.6+float64(i)*1.7)
		}
		fade := 1 - float64(i)/float64(questTrailLong+4)
		size := float32(1.0)
		if w.bright {
			size = 1.7
		}
		light(p, size, 0.8*wave*fade)
		light(p, size*0.4, wave*fade)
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
	for i, p := range w.trail {
		if !w.still {
			p[1] += 0.08 * math.Sin(w.t*2.6+float64(i)*1.7)
		}
		size := float32(0.3)
		if w.bright {
			size = 0.42
		}
		rl.DrawCubeWires(at(p), size+0.06, size+0.06, size+0.06, questInk['b'])
		rl.DrawCube(at(p), size, size, size, questInk['G'])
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

// drawQuestMarks draws the pins over the world.
func (s *scene) drawQuestMarks(g *game, cam *flycam.Camera) {
	t := &g.quests.trail
	if !t.on || g.busy() || g.inMenu() || cam == nil || t.quiet && !t.seen {
		return
	}
	art, or := "star", ""
	if o, ok := g.objective(); ok {
		art, or = o.step.Icon, o.step.Kind
	}
	p := g.player.Pos
	metres := int(math.Hypot(math.Hypot(t.goal[0]-p[0], t.goal[2]-p[2]), t.goal[1]-p[1]) / 2)
	switch {
	case t.leads && !t.seen:
		s.drawPin(s.pinOf(cam, t.lead), "go", "", metres, g)
	case t.seen || g.flying || t.path != nil && t.path.done && t.at >= len(t.path.way)-4:
		// In sight; or the way ends here, and the pin shows where the
		// place is after all.
		s.drawPin(s.pinOf(cam, g.markTop(t.goal)), art, or, metres, g)
	case t.path == nil || !t.path.done:
		// The way is being worked out: no pin that could mislead.
	case !t.path.leads(t.goal):
		// No way was found: only where it is, and no lights that end
		// somewhere else.
		s.drawPin(s.pinOf(cam, g.markTop(t.goal)), art, or, metres, g)
	default:
		// Off the way, or its next bend is out of sight: the trail leads.
		m := t.path.way[min(t.at+4, len(t.path.way)-1)].middle()
		m[1] += 1.6
		s.drawPin(s.pinOf(cam, m), "go", "", metres, g)
	}
}

// drawPin draws a gold pin with a picture in it: a square with a point down
// to its place, or at the edge of the screen one that points outwards. Under
// it stands how far the place is, in metres.
func (s *scene) drawPin(p questPin, art, or string, metres int, g *game) {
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
	// The point goes out through the square's side, whichever way it is.
	out := (pinSide/2)/max(float32(math.Abs(float64(dx))), float32(math.Abs(float64(dy)))) + 12
	point := func(more, half float32, ink rl.Color) {
		tri(v(cx+dx*(out+more), cy+dy*(out+more)), v(cx-dy*half, cy+dx*half), v(cx+dy*half, cy-dx*half), ink)
	}
	point(4, 19, ui.Ground)
	k.Box(ui.Rect{X: r.X - 2, Y: r.Y - 2, W: r.W + 4, H: r.H + 4}, ui.Ground, ui.Ground, 1)
	point(0, 14, ui.WarmGold)
	k.Box(r, ui.WarmGold, ui.Cream, 1)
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

// drawQuestStar draws the gold star of the quest on the small map: at its
// place, or at the rim towards it.
func (s *scene) drawQuestStar(g *game, pic ui.Rect) {
	t := &g.quests.trail
	if !t.on {
		return
	}
	sc := s.hud.Scale()
	dx, dz := t.goal[0]-g.player.Pos[0], t.goal[2]-g.player.Pos[2]
	x, y, out := smallPlace(pic, dx, dz)
	if out {
		smallPinMark(sc, x, y, dx, dz, ui.WarmGold)
		l := math.Hypot(dx, dz)
		x, y = x-float32(dx/l)*9, y-float32(dz/l)*9
	}
	drawStar(sc, x, y, 9, ui.Ground)
	drawStar(sc, x, y, 6.5, ui.WarmGold)
}

// --- The objective, always on the screen ---

const (
	questLineTall = 60 // of one line of words
	questLineWide = 420
	questLineIcon = 48
)

// drawObjective draws the objective at the top left: its picture, at most
// eight words, and how many are done. One that is just done has a tick and
// a small burst of light. It gives how much of the top it takes.
func (s *scene) drawObjective(g *game) {
	q := &g.quests
	o, ok := g.lineNow()
	done := q.doneLeft > 0
	if !ok || !g.questLineShown() {
		return
	}
	k := s.hud
	size, line := ui.Heading, float32(24)
	lines := questWords(k, o.step)
	r := g.questLineAt(k, o)
	still := g.settings.ReducedMotion
	edge, width := ui.Gold, float32(ui.BorderWidth)
	if o.soft {
		edge = ui.Border // an offer, and not a task
	}
	if done || q.shown && !still && math.Mod(q.age, 1) < 0.5 {
		edge, width = ui.WarmGold, ui.SelectWidth
	}
	ix, iy := r.X+6, r.Y+(r.H-questLineIcon)/2
	since := questTickTime - q.doneLeft
	if done {
		s.drawQuestBurst(ix+questLineIcon/2, iy+questLineIcon/2, since, still)
	}
	k.Box(r, ui.Panel, edge, width)
	k.Box(ui.Rect{X: ix, Y: iy, W: questLineIcon, H: questLineIcon}, ui.PanelRaised, ui.PanelRaised, 1)
	s.drawQuestArt(g, o.step.Icon, o.step.Kind, ix+4, iy+4, questLineIcon-8, 1)
	ink := ui.Text
	if done {
		ink = ui.Good
		drawTick(k, ix+questLineIcon-20, iy+questLineIcon-22, 24, tickGrown(since, still))
	}
	x, y := ix+questLineIcon+12, r.Y+(r.H-float32(len(lines))*line)/2+1
	for i, l := range lines {
		k.Label(x, y+float32(i)*line, l, size, ui.Strong, ink)
	}
	if o.of > 1 {
		words := fmt.Sprintf("%d / %d", o.count, o.of)
		c := ui.Gold
		if q.popLeft > 0 {
			c = ui.Cream
		}
		k.Label(r.X+r.W-14-k.Measure(words, ui.Heading, ui.Strong), r.Y+(r.H-20)/2, words, ui.Heading, ui.Strong, c)
	}
	s.drawAlso(g, o, r) // quest_group.go
	if !done {
		s.drawBuildPictures(g, o, r) // quest_film.go
	}
	s.drawCarried(g, r) // quest_hand.go
	s.drawStepPicture(g)
}

// questWords gives an objective's words in lines.
func questWords(k *ui.Kit, st *quest.Step) []string {
	return ui.Wrap(st.Objective, questLineWide-questLineIcon-32, func(t string) float32 { return k.Measure(t, ui.Heading, ui.Strong) })
}

// questLineAt gives where the objective's line is.
func (g *game) questLineAt(k *ui.Kit, o objective) ui.Rect {
	lines := questWords(k, o.step)
	wide := float32(0)
	for _, l := range lines {
		wide = max(wide, k.Measure(l, ui.Heading, ui.Strong))
	}
	wide += questLineIcon + 34
	if o.of > 1 {
		wide += k.Measure(fmt.Sprintf("%d / %d", o.of, o.of), ui.Heading, ui.Strong) + 24
	}
	return ui.Rect{X: hudMargin, Y: hudMargin, W: wide, H: questLineTall + float32(max(0, len(lines)-2))*24}
}

// questLineShown says whether the objective shows: in play, in every world
// a quest may lead to.
func (g *game) questLineShown() bool {
	return !g.busy() && !g.menu.open && g.spar == nil && !g.dungeonModal()
}

// questLineRoom gives how much the lines at the top left move down for the
// objective, in design units.
func (g *game) questLineRoom(k *ui.Kit) float32 {
	o, ok := g.lineNow()
	if !ok || !g.questLineShown() {
		return 0
	}
	room := g.questLineAt(k, o).H + g.alsoRoom(o) + 8
	if r, _, ok := g.stepPictureAt(k); ok {
		room += r.H + 8
	}
	return room
}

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
