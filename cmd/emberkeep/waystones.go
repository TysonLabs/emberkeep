package main

import (
	"math"
	"slices"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/glow"
	"github.com/TysonLabs/emberkeep/internal/feats"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
	"github.com/TysonLabs/emberkeep/internal/zones"
)

// The waystones and fast travel (#633). Where they stand is
// worldgen.Land.Waystones; which are lit, and whether one may travel, the
// server says. See "Waystones" in docs/ui.md.

const (
	waystoneUse  = 4.0  // so near to one F opens the Map, in blocks
	waystoneFar  = 160  // and as far one is drawn
	waystoneTall = 3.4  // the pillar's height, under its ember
	waystoneReap = 10.0 // so near to where one arrives a move is a warp's
	warpLeap     = 20.0 // and one to a friend is at least so long (#609)

	warpWait = 3.0 // seconds for the server's answer; then one may ask again

	swirlTime = 1.3 // seconds
	swirlMost = 24
)

// waystoneGold is the ember's light and the swirl, and waystoneCold an ember
// that nobody lit.
var (
	waystoneGold  = rl.NewColor(0xF5, 0xC4, 0x51, 0xFF)
	waystoneHeart = rl.NewColor(0xFF, 0xF4, 0xDC, 0xFF)
	waystoneCold  = rl.NewColor(0x5A, 0x60, 0x6E, 0xFF)
	waystoneStone = rl.NewColor(0xA6, 0xA9, 0xB2, 0xFF)
	waystoneDark  = rl.NewColor(0x74, 0x78, 0x84, 0xFF)
)

// waystonesTold is what the server said of the waystones.
type waystonesTold struct {
	lit    feats.Waystones
	swirls []swirl
	// asked is when this keeper asked for a Warp that the server has not
	// answered, 0 for none.
	asked float64
	shot  bool // a -menu picture: a swirl in its middle
}

// swirl is the warm gold that whirls where one lights a waystone, leaves by
// one or arrives.
type swirl struct {
	at   [3]float64
	from float64
}

// waystoneLit says whether one may travel to a zone's: the one at home always.
func (g *game) waystoneLit(zone string) bool {
	return zone == "" || slices.Contains(g.waystones.lit, zone)
}

// warping says whether a Warp waits for the server's answer.
func (g *game) warping() bool {
	return g.waystones.asked > 0 && g.now()-g.waystones.asked < warpWait
}

// waystoneName is a waystone's name.
func waystoneName(zone string) string {
	if zone == "" {
		return "Hearth Waystone"
	}
	for _, z := range zones.Built().All() {
		if z.ID == zone {
			return z.Name + " Waystone"
		}
	}
	return "Waystone"
}

func (g *game) swirlAt(at [3]float64) {
	if !finite(at[0], at[1], at[2]) {
		return
	}
	s := &g.waystones.swirls
	*s = slices.DeleteFunc(*s, func(o swirl) bool { return g.now()-o.from > swirlTime })
	if len(*s) < swirlMost {
		*s = append(*s, swirl{at, g.now()})
	}
}

// learnWaystones takes which waystones are lit, and shows a new one.
func (g *game) learnWaystones(e proto.Waystones) {
	g.waystones.lit = e.Lit
	i := slices.IndexFunc(g.land.Waystones(), func(w worldgen.Waystone) bool { return w.Zone == e.New })
	if e.New == "" || i < 0 {
		return
	}
	g.swirlAt(g.land.Waystones()[i].Pos)
	words := waystoneName(e.New) + " is lit!"
	if o := g.others[e.Who]; o != nil && o.name != "" {
		words = o.name + " lit the " + waystoneName(e.New) + "!"
	}
	g.gear.toasts = append(g.gear.toasts, toast{kind: toastSecret, words: words, hint: "Travel there from the Map (M)"})
}

// warpNote says why the server let nobody travel.
func (g *game) warpNote(e proto.WarpNote) {
	g.waystones.asked = 0
	switch e.Note {
	case proto.WarpDanger:
		g.say("Finish the fight first!")
	case proto.WarpUnlit:
		g.say("Nobody has lit that Waystone yet")
	case proto.WarpNobody:
		g.say("They are not in your party now")
	case proto.WarpNoPlace:
		if e.Who != 0 {
			name := "your friend"
			if m, ok := g.keeperOf(e.Who); ok && m.Name != "" {
				name = m.Name
			}
			g.say("You cannot warp to " + name + " right now")
			return
		}
		g.say("You cannot travel there now")
	}
}

// warps says whether an Up is the end of a journey: nobody was down, and it is
// by a waystone, or far from where they were and beside another keeper.
func (g *game) warps(e proto.Up) bool {
	if g.at.realm != proto.Land || !finite(e.Pos[0], e.Pos[1], e.Pos[2]) {
		return false
	}
	if e.Who == me {
		return g.warping() && !g.downed()
	}
	o := g.others[e.Who]
	if o == nil || g.fightRun().fallenOf(e.Who) != nil {
		return false
	}
	near := func(at [3]float64, most float64) bool { return math.Hypot(at[0]-e.Pos[0], at[2]-e.Pos[2]) <= most }
	if !near(o.pos, warpLeap) {
		if near(g.player.Pos, waystoneReap) {
			return true
		}
		for who, f := range g.others {
			if who != e.Who && near(f.pos, waystoneReap) {
				return true
			}
		}
	}
	return slices.ContainsFunc(g.land.Waystones(), func(w worldgen.Waystone) bool {
		return g.waystoneLit(w.Zone) && math.Hypot(w.Arrive[0]-e.Pos[0], w.Arrive[2]-e.Pos[2]) <= waystoneReap
	})
}

// warped shows a journey before the game moves the body.
func (g *game) warped(e proto.Up) {
	if !g.warps(e) {
		return
	}
	from := g.player.Pos
	if o := g.others[e.Who]; e.Who != me && o != nil {
		from = o.pos
	}
	if e.Who == me {
		g.waystones.asked = 0
	}
	g.swirlAt(from)
	g.swirlAt(e.Pos)
}

// waystoneHere gives the lit waystone the keeper stands by.
func (g *game) waystoneHere() (worldgen.Waystone, bool) {
	if g.at.realm != proto.Land || g.busy() || g.flying || g.inMenu() {
		return worldgen.Waystone{}, false
	}
	p := g.player.Pos
	for _, w := range g.land.Waystones() {
		if g.waystoneLit(w.Zone) && math.Hypot(p[0]-w.Pos[0], p[2]-w.Pos[2]) <= waystoneUse && math.Abs(p[1]-w.Pos[1]) <= waystoneUse {
			return w, true
		}
	}
	return worldgen.Waystone{}, false
}

// useWaystone opens the Map on the whole land, with the lit waystones, and
// says whether the keeper stands by one.
func (g *game) useWaystone() bool {
	if _, ok := g.waystoneHere(); !ok || !g.rpgKeysWork() {
		return false
	}
	g.openRPG(rpgMap)
	g.rpg.world.wide = true
	return true
}

// --- On the Map ---

// waystoneMarks gives the lit waystones.
func (g *game) waystoneMarks() (out []mapMark) {
	for _, w := range g.land.Waystones() {
		if g.waystoneLit(w.Zone) {
			out = append(out, mapMark{kind: mapWaystone, x: w.Pos[0], y: w.Pos[1], z: w.Pos[2], id: w.Zone, name: waystoneName(w.Zone), line: "Its ember is lit. You can travel here at once."})
		}
	}
	return out
}

// fastTravel asks the server to take the keeper to a waystone on the Map. The
// Map closes: what the server says shows over the world.
func (g *game) fastTravel(mark mapMark) {
	if mark.kind != mapWaystone || g.warping() {
		return
	}
	g.waystones.asked = g.now()
	g.tell(proto.Warp{Waystone: mark.id})
	g.closeRPG()
}

// --- In the world ---

// waystoneShown is a waystone as it is drawn.
type waystoneShown struct {
	at  [3]float64
	lit bool
}

// waystonesShown is what the scene draws of them.
type waystonesShown struct {
	stones []waystoneShown
	swirls []swirl
	now    float64
	still  bool
}

func (g *game) waystonesNow() (out waystonesShown) {
	if g.at.realm != proto.Land || g.busy() {
		return out
	}
	out.now, out.still, out.swirls = g.now(), g.settings.ReducedMotion, g.waystones.swirls
	if g.waystones.shot {
		out.now = out.swirls[0].from + 0.35*swirlTime
	}
	for _, w := range g.land.Waystones() {
		if math.Hypot(w.Pos[0]-float64(g.cam.X), w.Pos[2]-float64(g.cam.Z)) <= waystoneFar {
			out.stones = append(out.stones, waystoneShown{w.Pos, g.waystoneLit(w.Zone)})
		}
	}
	return out
}

// lamps adds the lit embers' light to a frame's, while there is room.
func (v waystonesShown) lamps(lights []glow.Light, dim [3]float32) []glow.Light {
	dark := 1 - (dim[0]+dim[1]+dim[2])/3
	for _, w := range v.stones {
		if w.lit && dark > 0.02 && len(lights) < glow.Most {
			c := [3]float32{0xF5 / 255.0, 0xC4 / 255.0, 0x51 / 255.0}
			lights = append(lights, glow.Light{
				At:    [3]float32{float32(w.at[0]), float32(w.at[1] + waystoneTall), float32(w.at[2])},
				Reach: 12, Core: c, Edge: c, Strength: lampBright * dark, Lamp: true,
			})
		}
	}
	return lights
}

// drawWaystones draws the pillars and their embers: a placeholder until
// Design's waystone.vox.
func (s *scene) drawWaystones(v waystonesShown) {
	for _, w := range v.stones {
		x, y, z := float32(w.at[0]), float32(w.at[1]), float32(w.at[2])
		box := func(up, wide, high float32, ink rl.Color) {
			rl.DrawCube(rl.NewVector3(x, y+up+high/2, z), wide, high, wide, ink)
		}
		stone, dark := s.litInk(waystoneStone, w.at), s.litInk(waystoneDark, w.at)
		box(0, 1.6, 0.3, dark)
		box(0.3, 1.2, 0.25, stone)
		box(0.55, 0.8, 2.1, stone)
		box(1.4, 0.86, 0.18, dark)
		box(2.65, 1.1, 0.25, dark)
		ember := s.litInk(waystoneCold, w.at)
		up := float32(waystoneTall - 0.25)
		if w.lit {
			ember = waystoneGold
			if !v.still {
				up += 0.08 * float32(math.Sin(v.now*1.8))
			}
			box(1.4, 0.9, 0.06, waystoneGold)
		}
		rl.PushMatrix()
		rl.Translatef(x, y+up, z)
		rl.Rotatef(45, 0, 1, 0)
		rl.DrawCube(rl.Vector3{}, 0.5, 0.7, 0.5, ember)
		if w.lit {
			rl.DrawCube(rl.Vector3{}, 0.3, 0.8, 0.3, waystoneHeart)
		}
		rl.PopMatrix()
	}
}

// drawWaystoneLights draws the glow of the lit embers and the swirls.
func (s *scene) drawWaystoneLights(v waystonesShown) {
	if len(v.stones)+len(v.swirls) == 0 {
		return
	}
	rl.DrawRenderBatchActive()
	rl.DisableDepthMask()
	for _, w := range v.stones {
		if !w.lit {
			continue
		}
		breath := 0.5
		if !v.still {
			breath += 0.5 * math.Sin(v.now*1.8)
		}
		at := rl.NewVector3(float32(w.at[0]), float32(w.at[1]+waystoneTall-0.25), float32(w.at[2]))
		for i := range 10 { // so many thin shells look like one soft glow
			c := waystoneGold
			c.A = uint8((14 - float64(i)) * (0.75 + 0.25*breath))
			rl.DrawSphere(at, 0.5+0.1*float32(i), c)
		}
	}
	for _, sw := range v.swirls {
		for _, m := range sw.motes(v.now, v.still) {
			rl.DrawCube(rl.NewVector3(float32(m.at[0]), float32(m.at[1]), float32(m.at[2])), m.size, m.size, m.size, m.ink)
		}
	}
	rl.DrawRenderBatchActive()
	rl.EnableDepthMask()
}

type swirlMote struct {
	at   [3]float64
	size float32
	ink  rl.Color
}

// motes gives a swirl at a moment: two arms of warm gold that wind up round a
// keeper and fade. With Reduced motion they fade where they are.
func (w swirl) motes(now float64, still bool) (out []swirlMote) {
	t := (now - w.from) / swirlTime
	if t < 0 || t >= 1 {
		return nil
	}
	turn, rise := 7*t, 1.4*t
	if still {
		turn, rise = 0, 0.7
	}
	const n = 48
	for i := range n {
		u := float64(i) / n
		a := turn + 5*u + math.Pi*float64(i%2)
		r := 1.5 - 0.5*u
		ink := waystoneGold
		if i%4 == 0 {
			ink = waystoneHeart
		}
		ink.A = uint8(230 * (1 - t))
		out = append(out, swirlMote{[3]float64{w.at[0] + r*math.Cos(a), w.at[1] + 0.2 + 1.6*u + rise, w.at[2] + r*math.Sin(a)}, 0.18, ink})
	}
	return out
}

// demoWaystone shows a swirl before the keeper, for a picture: "-menu waystone".
func demoWaystone(g *game) {
	g.waystones.shot = true
	g.waystones.swirls = []swirl{{at: g.land.Waystones()[0].Arrive}}
}

// demoWaystones lights some waystones for a -menu picture: the one at home and
// every other.
func demoWaystones(g *game) {
	for i, w := range g.land.Waystones() {
		if i%2 == 1 {
			g.waystones.lit = append(g.waystones.lit, w.Zone)
		}
	}
	slices.Sort(g.waystones.lit)
}
