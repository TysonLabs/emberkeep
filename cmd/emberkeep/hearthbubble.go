package main

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The Hearth-Bubble (#609): a keeper knocked out on the open land sits in a
// see-through sky-blue bubble where they fell. A ring low round it runs out
// until it opens by itself, and a ring round its middle fills while a friend
// helps them up. The server decides when they are up (bubble.go there); the
// words and the ring on the screen are in party.go. In a dungeon and in
// Sparring nobody has a bubble. See "Parties" in docs/ui.md.

// bubbleSky is the bubble's sky blue, and that of its rings.
var bubbleSky = rl.NewColor(0x5C, 0xC8, 0xFF, 0xFF)

// bubbleAlone is what a keeper in a bubble reads with no friend near.
const bubbleAlone = "Hang on! You will be up again soon!"

const (
	bubbleWide   = 1.9  // blocks from its middle to its skin: round a keeper who sits
	bubbleMiddle = 1.35 // its middle over the feet
	bubbleGrow   = 0.35 // seconds until it is whole
	bubbleSides  = 48   // of its rings
)

// bubbleLook is one bubble as it is drawn this frame.
type bubbleLook struct {
	at      [3]float64 // the feet of who is in it
	size    float64    // how far it has grown, 0 to 1
	left    float64    // how much of its time is left, 0 to 1
	revived float64    // how far they are helped up, 0 to 1
	inside  bool       // seen from in it: its rings alone show
}

// inBubble says whether falls are shown with a bubble: in a ward of the Keep
// or at an encounter site, not in Sparring, a dungeon or a quest's fight.
func (g *game) inBubble() bool { return g.ward != nil && g.fightRun() == &g.ward.body }

// bubbleLeft gives how much of a bubble's time is left at now: whole at down,
// none at opens. A bubble whose opening nobody told of has none.
func bubbleLeft(now, down, opens float64) float64 {
	if opens <= down {
		return 0
	}
	return max(0, min(1, (opens-now)/(opens-down)))
}

// bubblesNow gives the bubbles to draw: the player's own, and that of each
// friend who is down.
func (g *game) bubblesNow() (out []bubbleLook) {
	if !g.inBubble() {
		return nil
	}
	now, body := g.now(), &g.ward.body
	add := func(who int, at [3]float64, down, opens float64) {
		if now < down {
			return
		}
		b := bubbleLook{at: at, size: 1, left: bubbleLeft(now, down, opens)}
		if !g.settings.ReducedMotion {
			b.size = easeOut((now - down) / bubbleGrow)
		}
		if rv, ok := g.ward.revives[who]; ok {
			b.revived = rv.now(now)
		}
		out = append(out, b)
	}
	if body.downed {
		add(me, [3]float64{g.eye[0], g.eye[1] - physics.EyeHeight, g.eye[2]}, body.downAt, body.opens)
		for i := range out {
			out[i].inside = !g.flying && !g.third
		}
	}
	for who, f := range body.fallen {
		if o := g.others[who]; o != nil && !f.rising {
			add(who, o.shown, f.down, f.opens)
		}
	}
	return out
}

// friendNear says whether a friend who is up is near enough to see the
// player's bubble, and so may come and help.
func (g *game) friendNear() bool {
	for who, o := range g.others {
		if f := g.fightRun().fallenOf(who); (f == nil || f.rising) && dist(o.shown, g.player.Pos) <= friendSeen {
			return true
		}
	}
	return false
}

// drawBubbles draws the bubbles. It must be called inside the 3D view. They
// write no depth, so nothing drawn later is hidden by them.
func drawBubbles(list []bubbleLook) {
	rl.DrawRenderBatchActive()
	rl.DisableDepthMask()
	for _, b := range list {
		if b.size <= 0 {
			continue
		}
		r := bubbleWide * b.size
		mid := up(b.at, bubbleMiddle)
		if !b.inside {
			rl.DrawSphereEx(v3(mid), float32(r), 14, 24, faint(bubbleSky, 70))
			// Its shine, high on one side.
			rl.DrawSphereEx(v3([3]float64{mid[0] + 0.45*r, mid[1] + 0.68*r, mid[2] + 0.3*r}), float32(0.13*r), 6, 8, rl.NewColor(255, 255, 255, 150))
		}
		low := up(b.at, bubbleMiddle-0.55*r)
		bubbleRing(low, 0.9*r, 0.05, b.left, 150)
		if b.revived > 0 {
			bubbleRing(mid, r+0.08, 0.16, 1, 70)
			bubbleRing(mid, r+0.08, 0.16, b.revived, 255)
		}
	}
	rl.DrawRenderBatchActive()
	rl.EnableDepthMask()
}

// bubbleRing draws a share of a level ring round a point: a band that stands
// up and one that lies flat, so it shows from the side and from above.
func bubbleRing(at [3]float64, r, wide, share float64, alpha uint8) {
	ink := faint(bubbleSky, alpha)
	quad := func(a, b, c, d rl.Vector3) {
		for _, t := range [][3]rl.Vector3{{a, b, c}, {a, c, d}, {a, c, b}, {a, d, c}} {
			rl.DrawTriangle3D(t[0], t[1], t[2], ink)
		}
	}
	whole := share * bubbleSides
	for i := 0; float64(i) < whole; i++ {
		from := 2 * math.Pi * float64(i) / bubbleSides
		to := 2 * math.Pi * min(float64(i+1), whole) / bubbleSides
		quad(v3(up(round(at, from, r), -wide/2)), v3(up(round(at, to, r), -wide/2)), v3(up(round(at, to, r), wide/2)), v3(up(round(at, from, r), wide/2)))
		quad(v3(round(at, from, r-wide/2)), v3(round(at, to, r-wide/2)), v3(round(at, to, r+wide/2)), v3(round(at, from, r+wide/2)))
	}
}

// demoBubble shows a friend's bubble with help on its way (-menu bubble) or
// the player's own, alone (-menu bubble-own), for a picture. It reports
// whether it knew the name.
func demoBubble(g *game, what string) bool {
	if what != "bubble" && what != "bubble-own" {
		return false
	}
	now := g.sclock.server(g.now())
	g.sclock.hear(g.now(), now) // or the fall, told late, would set the clock
	g.hear([]proto.Event{proto.WardState{Name: "Garden Ward", Levels: [2]int{1, 3}}})
	g.wardBanners = nil
	if what == "bubble-own" {
		g.hear([]proto.Event{proto.Downed{Who: me, At: now - 4, UpAt: now + 8}})
		return true
	}
	fx, _, fz := g.cam.Forward()
	d := math.Hypot(float64(fx), float64(fz))
	x, z := g.player.Pos[0]+5*float64(fx)/d, g.player.Pos[2]+5*float64(fz)/d
	g.hear([]proto.Event{
		proto.Player{Who: me + 1, Name: "Bo", Pos: [3]float64{x, g.markHeight(x, z), z}, Yaw: g.turned + math.Pi},
		proto.Downed{Who: me + 1, At: now - 4, UpAt: now + 8},
		proto.Revive{Who: me + 1, Share: 0.6, At: now},
	})
	return true
}
