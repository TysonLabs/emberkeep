package main

import (
	"math"
	"sort"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/flycam"
	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The party on the HUD (#609, docs/ui.md "Parties"): a slim bar at the left
// for each friend, with their name, health and state, and an arrow at the
// edge of the screen toward each who is out of view. A keeper alone has
// neither.

const (
	friendRowTall = 36 // from one friend to the next
	friendTallBox = 32
	friendWide    = 208
	friendSlot    = 26 // the picture at the right of a friend's bar
	inviteTall    = 38 // the row of a friend who asks to play

	friendTall   = physics.Height
	friendMiddle = physics.Height / 2
	pingNameWide = 90 // a name beside a sign or an arrow is cut to this
)

// friendState is what a friend's bar says besides their health.
type friendState int

const (
	friendWell friendState = iota
	friendDown             // knocked out
	friendAway             // in another world
)

func (s friendState) words() string {
	return [...]string{"", "Down", "Away"}[s]
}

// friendIs gives a friend's state. Whoever is in this world is known by
// their body.
func (g *game) friendIs(who int) friendState {
	switch {
	case g.others[who] == nil:
		return friendAway
	case g.friends[who].down:
		return friendDown
	}
	return friendWell
}

// friendRow gives the box of the i-th friend's bar, the first at y.
func friendRow(i int, y float32) ui.Rect {
	return ui.Rect{X: hudMargin, Y: y + float32(i)*friendRowTall, W: friendWide, H: friendTallBox}
}

// drawFriends draws a bar for each friend in the party, from y down, and
// gives where they end.
func (s *scene) drawFriends(g *game, y float32) float32 {
	k, i := s.hud, 0
	for _, m := range g.party.Members {
		if m.Who == me {
			continue
		}
		r := friendRow(i, y)
		i++
		f, state := g.friends[m.Who], g.friendIs(m.Who)
		ink := ui.Cream
		if state != friendWell {
			ink = ui.TextDim
		}
		k.Box(r, ui.Panel, ui.Border, ui.BorderWidth)
		room := r.W - 8 - friendSlot - 8
		words := state.words()
		ww := k.Measure(words, ui.Small, ui.Strong)
		k.Label(r.X+8, r.Y+4, fitIn(k, m.Name, ui.Small, ui.Strong, room-ww-6), ui.Small, ui.Strong, ink)
		k.Label(r.X+8+room-ww, r.Y+4, words, ui.Small, ui.Strong, ui.Cream)
		bar := ui.Rect{X: r.X + 8, Y: r.Y + r.H - 11, W: room, H: 6}
		k.SmallBox(bar, ui.Well, ui.Ground, 1)
		if f.most > 0 && f.health > 0 {
			bar.W *= min(1, float32(f.health)/float32(f.most))
			k.SmallBox(bar, ui.Good, ui.Good, 0)
		}
		cx, cy := r.X+r.W-4-friendSlot/2, r.Y+r.H/2
		if p, on := g.pingOf(m.Who); on {
			drawPingIcon(k.Scale(), p.what, cx, cy, 18)
		} else if state == friendDown {
			share := 0.0
			if rv, ok := g.revivesShown()[m.Who]; ok {
				share = rv.now(g.now())
			}
			drawFriendBubble(k.Scale(), cx, cy, friendSlot/2-1, share)
		} else if state == friendAway {
			k.Icon(cx-8, cy-8, 16, ui.IconHome, ui.TextDim)
		}
	}
	return y + float32(i)*friendRowTall
}

// drawFriendBubble draws the sky-blue bubble round a friend who is knocked
// out, r from its middle to its edge: its ring fills as they are helped up.
func drawFriendBubble(scale, cx, cy, r float32, share float64) {
	c := rl.NewVector2(cx*scale, cy*scale)
	rl.DrawCircleV(c, r*scale, fadedBy(ui.Sky, 0.22))
	rl.DrawRing(c, (r-2)*scale, r*scale, 0, 360, 36, fadedBy(ui.Sky, 0.55))
	if share > 0 {
		rl.DrawRing(c, (r-3)*scale, r*scale, -90, -90+float32(360*share), 36, ui.Sky)
	}
	drawHeartIn(scale, ui.Rect{X: cx - r*0.5, Y: cy - r*0.45, W: r, H: r}, ui.Ground, ui.Cream)
}

// --- The way to those out of view ---

// edgeArrow is an arrow at the edge of the screen: toward a friend, or
// toward the place of their Look here!.
type edgeArrow struct {
	pin   questPin
	name  string
	what  int // the sign it carries, below 0 for none
	down  bool
	place bool
}

const (
	arrowDisc = 30
	arrowOut  = 11 // how far its point is past the disc, without its dark edge
	arrowTall = arrowDisc + 2*arrowOut + 4 + float32(ui.Small) + 2
	arrowWide = pingNameWide + 6
)

// arrowRoom gives all the room an arrow takes, with its name under it.
func arrowRoom(p questPin) ui.Rect {
	return ui.Rect{X: p.x - arrowWide/2, Y: p.y - arrowDisc/2 - arrowOut - 4, W: arrowWide, H: arrowTall}
}

// placeArrows gives each arrow room of its own: at the edge, near where it
// belongs, off everything taken and off the arrows before it.
func placeArrows(edges []edgeArrow, taken []ui.Rect, w, h float32) []ui.Rect {
	out := make([]ui.Rect, len(edges))
	taken = append([]ui.Rect(nil), taken...)
	for i, e := range edges {
		out[i] = freeOf(arrowRoom(e.pin), taken, w, h)
		taken = append(taken, out[i])
	}
	return out
}

func (s *scene) drawEdgeArrows(edges []edgeArrow, taken []ui.Rect) {
	k := s.hud
	sc := k.Scale()
	for i, r := range placeArrows(edges, taken, k.W(), k.H()) {
		e := edges[i]
		cx, cy := r.X+r.W/2, r.Y+4+arrowOut+arrowDisc/2
		dx, dy := e.pin.dx, e.pin.dy
		ink := ui.Cream
		if e.what >= 0 {
			ink = pingLooks[e.what].ink
		} else if e.down {
			ink = ui.Sky
		}
		v := func(on, side float32) rl.Vector2 {
			return rl.NewVector2((cx+dx*on-dy*side)*sc, (cy+dy*on+dx*side)*sc)
		}
		const half = arrowDisc / 2
		// A dark edge round both: they show before anything.
		rl.DrawTriangle(v(half+arrowOut+4, 0), v(half-7, -15), v(half-7, 15), ui.Ground)
		k.Dot(cx, cy, arrowDisc+4, ui.Ground, ui.Ground, 0)
		rl.DrawTriangle(v(half+arrowOut, 0), v(half-5, -11), v(half-5, 11), ink)
		k.Dot(cx, cy, arrowDisc, ui.Ground, ink, 2)
		switch {
		case e.what >= 0:
			drawPingIcon(sc, e.what, cx, cy, 16)
		case e.down:
			drawHeartIn(sc, ui.Rect{X: cx - 7, Y: cy - 6, W: 14, H: 14}, ui.Ground, ui.Cream)
		default:
			k.Icon(cx-9, cy-9, 18, ui.IconFriends, ui.Cream)
		}
		name := fitIn(k, e.name, ui.Small, ui.Strong, pingNameWide)
		k.Outline(cx-k.Measure(name, ui.Small, ui.Strong)/2, r.Y+arrowDisc+2*arrowOut+4, name, ui.Small, ui.Strong, ui.Cream, 2)
	}
}

// hudTaken is what the signs and the arrows keep off: the party's own bars,
// the column at the right, the counters and what is at the foot of the
// screen, the lantern and the gold pin.
func (s *scene) hudTaken(g *game, cam *flycam.Camera) []ui.Rect {
	k := s.hud
	w, h := k.W(), k.H()
	out := append(g.footBoxes(w, h), g.partyRoom())
	out = append(out, ui.Rect{X: hudMargin, Y: g.vitalsAt(w, h).top - 14 - lanternTall - 50, W: friendWide, H: lanternTall + 50})
	if b, _ := g.bossNow(); b != nil {
		out = append(out, ui.Rect{X: (w - bossBarWide) / 2, Y: 0, W: bossBarWide, H: hudMargin + bossBarDrop})
	}
	if top := g.columnTop(); max(g.columnUnder(k), g.gear.under) > top {
		x := w - hudMargin - questTrackWide
		if r := g.planTracker(k).r; r.H > 0 {
			x = min(x, r.X)
		}
		out = append(out, ui.Rect{X: x, Y: top, W: w - x, H: max(g.columnUnder(k), g.gear.under) - top})
	}
	if g.spar != nil {
		out = append(out, sparringAt(w, h))
	}
	if _, _, ok := g.pinTo(); ok {
		p := s.clearPin(g, s.pinOf(cam, g.quests.trail.pin))
		const half = pinSide/2 + 20
		out = append(out, ui.Rect{X: p.x - half, Y: p.y - pinSide - 40, W: 2 * half, H: pinSide + 40 + half})
	}
	return out
}

// partyRoom is the room of the party's part of the HUD, at the top left.
func (g *game) partyRoom() ui.Rect {
	r := ui.Rect{X: hudMargin, Y: hudMargin, W: friendWide}
	if g.hasBanner() && g.inParty() {
		r.H += partyBannerTall
	}
	r.H += float32(max(0, len(g.party.Members)-1)) * friendRowTall
	if len(g.party.Invites) > 0 && g.dungeon == nil {
		r.H += inviteTall
	}
	if g.partyWarpShown() {
		r.H += partyWarpTall
	}
	return r
}

// freeSteps are the ways to move a thing out of the way, the shortest first.
var freeSteps = func() (out [][2]float32) {
	const reach, step = 400, 8
	for x := -reach; x <= reach; x += step {
		for y := -reach; y <= reach; y += step {
			out = append(out, [2]float32{float32(x), float32(y)})
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		return math.Hypot(float64(out[i][0]), float64(out[i][1])) < math.Hypot(float64(out[j][0]), float64(out[j][1]))
	})
	return out
}()

// freeOf moves a box the least way that brings it off everything taken and
// onto a screen of w by h. With no room anywhere it stays.
func freeOf(r ui.Rect, taken []ui.Rect, w, h float32) ui.Rect {
	const edge = 4
	r.X, r.Y = max(edge, min(r.X, w-edge-r.W)), max(edge, min(r.Y, h-edge-r.H))
next:
	for _, d := range freeSteps {
		at := ui.Rect{X: r.X + d[0], Y: r.Y + d[1], W: r.W, H: r.H}
		if at.X < edge || at.Y < edge || at.X+at.W > w-edge || at.Y+at.H > h-edge {
			continue
		}
		for _, b := range taken {
			if at.X < b.X+b.W && b.X < at.X+at.W && at.Y < b.Y+b.H && b.Y < at.Y+at.H {
				continue next
			}
		}
		return at
	}
	return r
}

// --- Pictures ---

// demoPings sets up a picture of the party on the HUD (-menu): party-hud,
// three friends of whom one is down, one away and one hurt; party-warp, the
// same with all of them far away; pings, each of
// the signs in the world and at the edge; ping-wheel, the wheel over it.
func demoPings(g *game, what string) bool {
	if what != "party-hud" && what != "party-warp" && what != "pings" && what != "ping-wheel" {
		return false
	}
	g.mode = fighting // show the HUD even without -demo or -fight
	fx, _, fz := g.cam.Forward()
	d := math.Hypot(float64(fx), float64(fz))
	ax, az := float64(fx)/d, float64(fz)/d
	put := func(on, side float64) [3]float64 {
		x, z := g.player.Pos[0]+ax*on-az*side, g.player.Pos[2]+az*on+ax*side
		return [3]float64{x, g.markHeight(x, z), z}
	}
	var events []proto.Event
	party := proto.Party{Members: []proto.PartyKeeper{{Who: me, Name: "Ann"}}}
	for i, name := range []string{"Bo", "Cat", "Maximiliana"} {
		who := me + 1 + i
		party.Members = append(party.Members, proto.PartyKeeper{Who: who, Name: name})
		at := put([]float64{9, -8, 6}[i], []float64{-3, -14, 40}[i])
		if what == "party-warp" {
			at = put(partyWarpFar+30*float64(i+1), 40*float64(i))
		}
		if i < 2 || what != "party-hud" {
			events = append(events, proto.Player{Who: who, Name: name, Pos: at, Yaw: math.Atan2(-az, -ax)})
		}
	}
	events = append(events, party,
		proto.Vitals{Who: me + 1, Health: 64, Most: 110}, proto.Vitals{Who: me + 2, Health: 0, Most: 100}, proto.Vitals{Who: me + 3, Health: 120, Most: 120})
	if what == "pings" || what == "ping-wheel" {
		until := g.sclock.server(g.now()) + proto.PingShown
		events = append(events,
			proto.Pinged{Who: me + 1, What: proto.PingFollow, Until: until},
			proto.Pinged{Who: me + 2, What: proto.PingHeal, Until: until},
			proto.Pinged{Who: me + 3, What: proto.PingLook, At: put(14, 4), Until: until})
	}
	g.hear(events)
	g.pings.wheel, g.pings.pick = what == "ping-wheel", proto.PingLook
	if what == "party-warp" {
		g.warp = partyWarp{far: true, since: g.now()}
	}
	return true
}

// Keep the pin and its distance below the party when looking up and left.
func (g *game) clearPartyPin(p questPin) questPin {
	if r := g.partyRoom(); g.inParty() && p.x < r.X+r.W+pinSide {
		p.y = max(p.y, r.Y+r.H+pinSide+40)
	}
	return p
}
