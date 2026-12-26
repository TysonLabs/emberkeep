package main

import (
	"fmt"
	"image/color"
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/flycam"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/view"
)

// The signs for the party (#609, docs/ui.md "Pings"): three things to say
// without typing. Comma opens a small wheel; what is chosen shows in the
// world for the whole party, over the keeper who gave it or at the place
// they looked at, and rings. The server decides who sees it and for how
// long (Pinged). Each has a shape of its own: colour is never the only sign.

// pingKey opens the wheel of signs. It is a placeholder until Design
// chooses one.
const pingKey = rl.KeyComma

const (
	pingFar   = 120.0 // blocks the look for Look here! goes
	pingAir   = 40.0  // and where it is when nothing is hit
	pingSlack = 0.2   // seconds waited longer than the server asks
)

// pingLook is how a sign shows: its words, its colour and its sound.
type pingLook struct {
	words string
	ink   color.RGBA
	sound string
}

var pingLooks = [proto.Pings]pingLook{
	proto.PingFollow: {"Follow me!", color.RGBA{0xF5, 0xC4, 0x51, 0xFF}, "progress.ping_follow"},
	proto.PingLook:   {"Look here!", ui.Cream, "progress.ping_look"},
	proto.PingHeal:   {"Need heal!", ui.Sky, "progress.ping_heal"},
}

// pingsSeen is what this game knows of the party's signs.
type pingsSeen struct {
	by    map[int]pingSeen // the last one of each keeper, by number
	used  bool             // the wheel took the keys this frame, even if it closed
	wheel bool             // the wheel is open, at the tile pick
	pick  int
	spot  [3]float64 // what the player looked at as they opened it
	again float64    // when they may give the next one
}

// pingSeen is a sign a keeper gave, until a moment of this game's clock.
type pingSeen struct {
	what  int
	at    [3]float64
	until float64
}

// pingHeard says whether a sign is one this game shows and rings for.
func (g *game) pingHeard(e proto.Pinged) bool {
	return e.What >= 0 && e.What < proto.Pings && finite(e.At[0], e.At[1], e.At[2], e.Until) && g.isMember(e.Who)
}

// pingsHear takes what the server says of the signs, and drops those of
// who left the party or the world.
func (g *game) pingsHear(e proto.Event) {
	s := &g.pings
	switch e := e.(type) {
	case proto.Pinged:
		if !g.pingHeard(e) {
			return
		}
		if !g.sclock.known {
			g.sclock.hear(g.now(), e.Until-proto.PingShown)
		}
		if s.by == nil {
			s.by = map[int]pingSeen{}
		}
		s.by[e.Who] = pingSeen{e.What, e.At, min(g.sclock.local(e.Until), g.now()+proto.PingShown)}
	case proto.Party:
		in := map[int]bool{}
		shared := false
		for _, m := range e.Members {
			in[m.Who] = true
			if m.Who != me && g.isMember(m.Who) {
				shared = true
			}
		}
		if !shared {
			delete(s.by, me) // leaving or joining a different party
		}
		for who := range s.by {
			if !in[who] {
				delete(s.by, who)
			}
		}
		if len(e.Members) < 2 {
			s.wheel = false
		}
	case proto.Gone:
		delete(s.by, e.Who)
	case proto.Entered:
		s.by, s.wheel = nil, false // of the old world
	}
}

// pingOf gives a keeper's sign that shows now.
func (g *game) pingOf(who int) (pingSeen, bool) {
	p, ok := g.pings.by[who]
	return p, ok && g.now() < p.until
}

// --- The wheel ---

// pingKeys is what the keyboard asks of the signs, once a frame. pressed
// says whether a key went down.
func (g *game) pingKeys(pressed func(int32) bool) {
	g.pings.used = g.pings.wheel
	if pressed(pingKey) {
		g.pressPing()
		return
	}
	if !g.pings.wheel {
		return
	}
	switch {
	case pressed(rl.KeyLeft):
		g.pings.pick = proto.PingFollow
	case pressed(rl.KeyUp):
		g.pings.pick = proto.PingLook
	case pressed(rl.KeyRight):
		g.pings.pick = proto.PingHeal
	case pressed(rl.KeyEnter), pressed(rl.KeyKpEnter), pressed(rl.KeySpace):
		g.givePing(g.pings.pick)
	case pressed(rl.KeyOne):
		g.givePing(proto.PingFollow)
	case pressed(rl.KeyTwo):
		g.givePing(proto.PingLook)
	case pressed(rl.KeyThree):
		g.givePing(proto.PingHeal)
	}
}

// pressPing opens the wheel, or closes it. Who is down may call too.
func (g *game) pressPing() {
	s := &g.pings
	switch {
	case s.wheel:
		s.wheel = false
	case g.inMenu(), g.busy():
	case !g.inParty():
		g.say("Join a party to call your friends!")
	case g.now() < s.again:
		g.say("Wait a moment!")
	default:
		s.wheel, s.pick, s.spot = true, proto.PingLook, g.pingSpot()
	}
}

// pingSpot gives the place in the middle of the view: where the look meets
// a block, or a point in the air when it meets none.
func (g *game) pingSpot() [3]float64 {
	fx, fy, fz := g.cam.Forward()
	from := [3]float64{float64(g.cam.X), float64(g.cam.Y), float64(g.cam.Z)}
	dir := [3]float64{float64(fx), float64(fy), float64(fz)}
	if _, _, at, ok := view.PickPoint(g.aimWorld(), from, dir, pingFar); ok {
		return at
	}
	return [3]float64{from[0] + dir[0]*pingAir, from[1] + dir[1]*pingAir, from[2] + dir[2]*pingAir}
}

// givePing asks the server to show a sign to the party.
func (g *game) givePing(what int) {
	s := &g.pings
	s.wheel, s.again = false, g.now()+proto.PingAgain+pingSlack
	r := proto.Ping{What: what}
	if what == proto.PingLook {
		r.At = s.spot
	}
	g.tell(r)
}

// --- What is drawn ---

const (
	pingTileWide, pingTileTall = 120, 64
	pingWheelWide              = 130 // from the middle to the tiles at its sides
	pingWheelTall              = 104 // and to the one over it
)

// pingTile gives the box of a tile of the wheel: Follow me! at the left,
// Look here! over the middle and Need heal! at the right. The middle, and
// what is fought there, stays in sight.
func pingTile(what int, w, h float32) ui.Rect {
	x, y := w/2, h/2
	switch what {
	case proto.PingFollow:
		x -= pingWheelWide
	case proto.PingHeal:
		x += pingWheelWide
	default:
		y -= pingWheelTall
	}
	return ui.Rect{X: x - pingTileWide/2, Y: y - pingTileTall/2, W: pingTileWide, H: pingTileTall}
}

// drawPingWheel draws the three signs to choose from. Nothing is darkened
// behind them: a fight goes on there.
func (s *scene) drawPingWheel(g *game) {
	k, p := s.hud, &g.pings
	for what, look := range pingLooks {
		r := pingTile(what, k.W(), k.H())
		used, over := k.Pressed(r, true)
		if over {
			p.pick = what
		}
		edge, wide := ui.Border, float32(ui.BorderWidth)
		if what == p.pick {
			edge, wide = ui.Gold, 2
		}
		k.Box(r, ui.Panel, edge, wide)
		drawPingIcon(k.Scale(), what, r.X+r.W/2, r.Y+24, 28)
		k.LabelIn(ui.Rect{X: r.X, Y: r.Y + 41, W: r.W, H: 20}, look.words, ui.Small, ui.Strong, ui.Cream)
		k.Label(r.X+8, r.Y+6, fmt.Sprint(what+1), ui.Small, ui.Strong, ui.TextDim)
		if used {
			g.givePing(what)
		}
	}
}

// drawPingIcon draws a sign's picture, side across, its middle at x, y in
// design units: a flag, an eye or a cross.
func drawPingIcon(scale float32, what int, x, y, side float32) {
	ink := pingLooks[what].ink
	v := func(u, w float32) rl.Vector2 { return rl.NewVector2((x+u*side)*scale, (y+w*side)*scale) }
	box := func(u, w, wide, tall float32, c color.RGBA) {
		at := v(u, w)
		rl.DrawRectangleV(at, rl.NewVector2(wide*side*scale, tall*side*scale), c)
	}
	switch what {
	case proto.PingFollow:
		box(-0.34, -0.48, 0.12, 0.96, ink)
		rl.DrawTriangle(v(-0.22, -0.46), v(-0.22, 0.14), v(0.46, -0.16), ink)
	case proto.PingLook:
		// Two arcs that meet at the corners of the eye.
		const steps = 14
		for i := range steps {
			lid := func(i int) (u, w float32) {
				a := float64(i) / steps
				return float32(a) - 0.5, 0.34 * float32(math.Sin(math.Pi*a))
			}
			u0, w0 := lid(i)
			u1, w1 := lid(i + 1)
			a, b, c, d := v(u0, -w0), v(u0, w0), v(u1, w1), v(u1, -w1)
			rl.DrawTriangle(a, b, c, ink)
			rl.DrawTriangle(a, c, d, ink)
		}
		rl.DrawCircleV(v(0, 0), 0.19*side*scale, ui.Ground)
		rl.DrawCircleV(v(0.05, -0.06), 0.06*side*scale, ink)
	case proto.PingHeal:
		box(-0.15, -0.46, 0.3, 0.92, ink)
		box(-0.46, -0.15, 0.92, 0.3, ink)
	}
}

const (
	pingDisc    = 38 // how wide a sign in the world is
	pingPoint   = 10 // and how far its point goes down
	pingOverTop = 0.6
	// pingOverDown lifts the sign of a friend who is down over their heart,
	// their name and the ring of their bubble.
	pingOverDown = 84
)

// drawPings draws the party's signs over the world, and at the edge of the
// screen the way to each friend who is out of view, and to a place to look
// at (partyhud.go).
func (s *scene) drawPings(g *game, cam *flycam.Camera) {
	if g.busy() || !g.inParty() || g.inMenu() && !g.pings.wheel {
		return
	}
	k := s.hud
	taken := s.hudTaken(g, cam)
	var edges []edgeArrow
	for _, m := range g.party.Members {
		p, on := g.pingOf(m.Who)
		o := g.others[m.Who]
		if on && p.what == proto.PingLook {
			if pin := s.pinOf(cam, p.at); pin.edge {
				edges = append(edges, edgeArrow{pin: pin, name: m.Name, what: p.what, place: true})
			} else {
				taken = append(taken, s.drawPingMark(g, m.Name, p.what, pin.x, pin.y, taken))
			}
		}
		over, what := on && p.what != proto.PingLook, -1
		if over {
			what = p.what
		}
		var feet [3]float64
		switch {
		case o != nil:
			feet = o.shown
		case m.Who == me && over && g.third:
			feet = g.player.Pos
		default:
			continue // elsewhere, or the player's own eyes
		}
		pin := s.pinOf(cam, up(feet, friendMiddle))
		if pin.edge {
			if m.Who != me {
				edges = append(edges, edgeArrow{pin: pin, name: m.Name, what: what, down: g.friends[m.Who].down})
			}
			continue
		}
		if !over {
			continue
		}
		x, y, ok := s.onScreen(cam, up(feet, friendTall+pingOverTop))
		if !ok {
			continue
		}
		if g.friends[m.Who].down && m.Who != me {
			y -= pingOverDown
		} else if m.Who == me && g.downed() {
			y = k.H()*0.5 - 60
		}
		taken = append(taken, s.drawPingMark(g, m.Name, what, x, y, taken))
	}
	s.drawEdgeArrows(edges, taken)
}

// drawPingMark draws a sign with its point at x, y, moved off what the HUD
// has there, and gives the room it took.
func (s *scene) drawPingMark(g *game, name string, what int, x, y float32, taken []ui.Rect) ui.Rect {
	k := s.hud
	look := pingLooks[what]
	if !g.settings.ReducedMotion {
		y += float32(3 * math.Sin(g.now()*4))
	}
	name = fitIn(k, name, ui.Small, ui.Strong, pingNameWide)
	words := name + ": " + look.words
	wide := max(pingDisc, k.Measure(words, ui.Small, ui.Strong)) + 8
	const tall = float32(ui.Small) + 6 + pingDisc + pingPoint
	r := freeOf(ui.Rect{X: x - wide/2, Y: y - tall, W: wide, H: tall}, taken, k.W(), k.H())
	cx, cy := r.X+wide/2, r.Y+tall-pingPoint-pingDisc/2
	sc := k.Scale()
	v := func(dx, dy float32) rl.Vector2 { return rl.NewVector2((cx+dx)*sc, (cy+dy)*sc) }
	const half = pingDisc / 2
	rl.DrawTriangle(v(-15, half-8), v(0, half+pingPoint+4), v(15, half-8), ui.Ground)
	k.Dot(cx, cy, pingDisc+4, ui.Ground, ui.Ground, 0)
	rl.DrawTriangle(v(-11, half-6), v(0, half+pingPoint), v(11, half-6), look.ink)
	k.Dot(cx, cy, pingDisc, ui.Ground, look.ink, 2)
	drawPingIcon(sc, what, cx, cy, 20)
	k.Outline(cx-k.Measure(words, ui.Small, ui.Strong)/2, r.Y+2, words, ui.Small, ui.Strong, ui.Cream, 2)
	return r
}
