package main

import (
	"cmp"
	"math"
	"slices"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/glow"
	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/gear"
	"github.com/TysonLabs/emberkeep/internal/loot"
	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/wildlife"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// What keepsakes do (#466), as this game shows it for every keeper the same
// way: from what each wears (their Outfit; the player's own gear), and from
// the charms used (CharmUsed). What each does is in
// data/gear/keepsakes.json. O uses the charm worn. See "Keepsakes" in
// docs/ui.md.

// charmKey is the key that uses the charm worn.
const charmKey = rl.KeyO

// charmsSeen is what this game knows of the keepsakes about.
type charmsSeen struct {
	worn    map[int][]string        // what each of the others wears
	used    map[int]proto.CharmUsed // the last charm each keeper used
	lantern map[int]bool            // which of the others have the perk Lantern Light (#604)
	sparks  []warmSpark             // the perk Warm Spark's on their way (perks.go)
	steps   map[int]flowerStep      // where each keeper's last flower grew
	flowers []bloom
	seconds float64 // for what moves by itself
}

// bloom is a flower that grew where a keeper walked.
type bloom struct {
	at         [3]float64
	kind       int
	age, stays float64
}

// flowerStep is where a keeper's last flower grew, and which it was.
type flowerStep struct {
	at [3]float64
	n  int
}

const (
	flowerApart = 0.7 // blocks walked between two flowers
	flowerSide  = 0.3 // how far from the middle of the way they grow
	flowerGrow  = 0.35
	flowerFade  = 1.5
	mostFlowers = 240
)

// typesHear takes the events of charms and of the offer of a first weapon,
// and says whether the event was only for them.
func (g *game) typesHear(e proto.Event) bool {
	c := &g.charms
	switch e := e.(type) {
	case proto.CharmUsed:
		if _, ok := gear.KeepsakeOf(e.Keepsake); !ok || !finite(e.At[0], e.At[1], e.At[2], e.From, e.Until) {
			return true
		}
		if c.used == nil {
			c.used = map[int]proto.CharmUsed{}
		}
		c.used[e.Who] = e
		return true
	case proto.Outfit:
		if c.worn == nil {
			c.worn, c.lantern = map[int][]string{}, map[int]bool{}
		}
		c.lantern[e.Who] = e.Lantern
		c.worn[e.Who] = e.Keepsakes // the Twists of it are for others to read
	case proto.Gone:
		delete(c.worn, e.Who)
		delete(c.lantern, e.Who)
		delete(c.used, e.Who)
		delete(c.steps, e.Who)
	case proto.PerkSpark:
		g.sparkFlies(e)
		return true
	case proto.Entered:
		c.used, c.steps, c.flowers, c.sparks = nil, nil, nil, nil // of the old world
	case proto.QuestNote:
		return g.offerHears(e)
	}
	return false
}

// keepsakesOf gives the keepsakes a keeper wears.
func (g *game) keepsakesOf(who int) (out []*gear.Keepsake) {
	if who != me {
		for _, id := range g.charms.worn[who] {
			if k, ok := gear.KeepsakeOf(id); ok {
				out = append(out, k)
			}
		}
		return out
	}
	kit := g.kit()
	for slot := range loot.Slots {
		if p, ok := kit.WornIn(slot); ok && p.Keepsake != "" {
			if k, ok := gear.KeepsakeOf(p.Keepsake); ok {
				out = append(out, k)
			}
		}
	}
	return out
}

// charmNow gives the charm a keeper uses now, or nil.
func (g *game) charmNow(who int) (*gear.Keepsake, proto.CharmUsed) {
	u, ok := g.charms.used[who]
	if now := g.sclock.server(g.now()); !ok || now >= u.Until {
		return nil, u
	}
	k, _ := gear.KeepsakeOf(u.Keepsake)
	return k, u
}

// charmUse gives the charm the player wears that is used, or nil.
func (g *game) charmUse() *gear.Keepsake {
	for _, k := range g.keepsakesOf(me) {
		if k.Use != nil {
			return k
		}
	}
	return nil
}

// charmWaits says whether the player's charm cannot be used yet.
func (g *game) charmWaits(k *gear.Keepsake) bool {
	u, ok := g.charms.used[me]
	return ok && g.sclock.server(g.now()) < u.Until+k.Use.Wait
}

// useCharm asks the server to use the charm worn: where the player looks,
// for one that is used at a place.
func (g *game) useCharm() {
	k := g.charmUse()
	if k == nil || g.charmWaits(k) || g.downed() || g.busy() {
		return
	}
	at := g.player.Pos
	if k.Use.Reach > 0 {
		x, z := g.placedAt(k.Use.Reach * 0.9)
		at = [3]float64{x, g.markHeight(x, z), z}
		if d := math.Hypot(math.Hypot(x-g.player.Pos[0], z-g.player.Pos[2]), at[1]-g.player.Pos[1]); d > k.Use.Reach {
			at[1] = g.player.Pos[1]
		}
	}
	g.tell(proto.UseCharm{Keepsake: k.ID, At: at})
}

// markHeight gives the top of the open ground in a column that is nearest
// to the player's height, on a hill or in a valley.
func (g *game) markHeight(x, z float64) float64 {
	feet := g.player.Pos[1]
	cx, cz := int(math.Floor(x)), int(math.Floor(z))
	open := func(y int) bool {
		return y >= 1 && g.valley.At(cx, y, cz) == world.Air && g.valley.At(cx, y-1, cz) != world.Air
	}
	for d := 0; d <= 48; d++ {
		for _, y := range [2]int{int(feet) + d, int(feet) - d} {
			if open(y) {
				return float64(y)
			}
		}
	}
	return feet
}

// --- What is drawn ---

// charmLook is a look of a keepsake to draw now.
type charmLook struct {
	show string
	at   [3]float64
	yaw  float64
	roll float64
	from float64 // how long it has shown
}

// charmsShown is what the scene draws of the keepsakes this frame.
type charmsShown struct {
	flowers []bloom
	looks   []charmLook
	sparks  [][3]float64 // where each cube of a Warm Spark is, the first ahead
	seconds float64
	still   bool // reduced motion
}

// keeperSeen is a keeper as this frame draws them.
type keeperSeen struct {
	who  int
	at   [3]float64
	yaw  float64
	body bool // the body is drawn: not the player's own in first person
}

// keepersSeen gives every keeper in the world, the player first.
func (g *game) keepersSeen() []keeperSeen {
	out := []keeperSeen{{who: me, at: g.player.Pos, yaw: g.turned, body: g.third}}
	if g.flying {
		out = out[:0] // the free camera is nobody
	}
	for who, o := range g.others {
		out = append(out, keeperSeen{who, o.shown, o.turned, true})
	}
	return out
}

// passCharms lets dt seconds pass for the keepsakes' looks and gives what
// to draw: the flowers that grew, and each look of what is worn or used.
func (g *game) passCharms(dt float64) charmsShown {
	c := &g.charms
	c.seconds += dt
	c.flowers = slices.DeleteFunc(c.flowers, func(f bloom) bool { return f.age+dt >= f.stays })
	for i := range c.flowers {
		c.flowers[i].age += dt
	}
	out := charmsShown{seconds: c.seconds, still: g.settings.ReducedMotion}
	for _, who := range g.keepersSeen() {
		for _, k := range g.keepsakesOf(who.who) {
			if k.Use != nil {
				continue // it shows only while it is used
			}
			if e, ok := k.Effect(gear.EffectLook, "flowers"); ok {
				g.growFlowers(who, e.Seconds)
			}
			if _, ok := k.Effect(gear.EffectLook, "warmth"); ok && who.body {
				out.looks = append(out.looks, charmLook{show: "warmth", at: who.at})
			}
		}
		k, u := g.charmNow(who.who)
		if k == nil {
			continue
		}
		from := g.now() - g.sclock.local(u.From)
		if _, ok := k.Effect(gear.EffectLook, "ghost"); ok && who.body {
			out.looks = append(out.looks, charmLook{show: "ghost", at: who.at, yaw: who.yaw, roll: g.charmRoll(who.who), from: from})
		}
		if _, ok := k.Effect(gear.EffectLook, "mark"); ok {
			out.looks = append(out.looks, charmLook{show: "mark", at: u.At, from: from})
		}
	}
	out.flowers, out.sparks = c.flowers, g.passSparks()
	return out
}

// growFlowers grows a flower when a keeper who wears them has walked on, by
// the left and the right of their way in turn, on open ground at their feet.
func (g *game) growFlowers(k keeperSeen, stays float64) {
	c := &g.charms
	last, walked := c.steps[k.who]
	if walked && math.Hypot(k.at[0]-last.at[0], k.at[2]-last.at[2]) < flowerApart {
		return
	}
	if c.steps == nil {
		c.steps = map[int]flowerStep{}
	}
	c.steps[k.who] = flowerStep{at: k.at, n: last.n + 1}
	dx, dz := k.at[0]-last.at[0], k.at[2]-last.at[2]
	d := math.Hypot(dx, dz)
	if !walked || d > 4 || len(c.flowers) >= mostFlowers {
		return // they came here, or were moved
	}
	side := flowerSide
	if last.n%2 == 0 {
		side = -side
	}
	at := [3]float64{last.at[0] - dz/d*side, last.at[1], last.at[2] + dx/d*side}
	x, y, z := int(math.Floor(at[0])), int(math.Floor(at[1]+0.1)), int(math.Floor(at[2]))
	if g.valley.At(x, y, z) != world.Air {
		return // in water, or in something
	}
	switch g.valley.At(x, y-1, z) {
	case world.Air, world.Water:
		return // in the air: a jump
	}
	at[1] = float64(y)
	c.flowers = append(c.flowers, bloom{at: at, kind: last.n + k.who, stays: stays})
}

// flowerSize gives how big a flower is at its age, from 0 to 1.
func flowerSize(f bloom) float64 {
	return max(0, min(1, f.age/flowerGrow, (f.stays-f.age)/flowerFade))
}

// charmRoll gives the lean to a side of a keeper whose charm moves them.
func (g *game) charmRoll(who int) float64 {
	k, _ := g.charmNow(who)
	if k == nil || g.settings.ReducedMotion {
		return 0
	}
	if _, ok := k.Effect(gear.EffectMove, "wobble"); ok {
		return 0.13 * math.Sin(9*g.charms.seconds)
	}
	if _, ok := k.Effect(gear.EffectMove, "sway"); ok {
		return 0.12 * math.Sin(2.2*g.charms.seconds)
	}
	return 0
}

// charmPose moves a body as the charm its keeper uses does: the wobble of
// a ghost with its arms held out, or a hum's slow sway.
func (g *game) charmPose(who int, p pose.Pose) pose.Pose {
	k, _ := g.charmNow(who)
	if k == nil {
		return p
	}
	p.Roll += g.charmRoll(who)
	if _, ok := k.Effect(gear.EffectMove, "wobble"); ok {
		for i := range p.Arm {
			p.Arm[i], p.ArmOut[i], p.Elbow[i] = 1.4, 0.15, 0.2
		}
	}
	if _, ok := k.Effect(gear.EffectMove, "sway"); ok {
		p.HeadPitch += 0.15
	}
	return p
}

// charmsHeard gives where the animals listen to a charm now.
func (g *game) charmsHeard() (out []wildlife.Listen) {
	for _, who := range g.keepersSeen() {
		if k, _ := g.charmNow(who.who); k != nil {
			if e, ok := k.Effect(gear.EffectSound, ""); ok && e.Listen > 0 {
				out = append(out, wildlife.Listen{At: who.at, Blocks: e.Listen})
			}
		}
	}
	return out
}

// lampColour is the colour of a keepsake's light, and lampBright how bright
// it is in full darkness.
var lampColour = [3]float32{1, 0.78, 0.46}

const lampBright = 0.55

// keepersNearFirst gives the bodies nearest the view first. keepersSeen
// includes map-backed friends, whose iteration order cannot decide which
// lamp survives the frame's light limit.
func (g *game) keepersNearFirst() []keeperSeen {
	out := g.keepersSeen()
	distance := func(k keeperSeen) float64 {
		dx, dy, dz := k.at[0]-g.eye[0], k.at[1]-g.eye[1], k.at[2]-g.eye[2]
		return dx*dx + dy*dy + dz*dz
	}
	slices.SortFunc(out, func(a, b keeperSeen) int {
		if n := cmp.Compare(distance(a), distance(b)); n != 0 {
			return n
		}
		return cmp.Compare(a.who, b.who)
	})
	return out
}

// charmLamps adds the lights of the keepsakes and the perk Lantern Light to a
// frame's lights, the nearest first while there is room. A keeper has one light
// however many they wear: the brightest, and of two the wider. dim is the
// hour's share of the day's light: a lamp is not seen by day, but the perk's is
// where the day does not come in, as in a cave.
func (g *game) charmLamps(lights []glow.Light, dim [3]float32) []glow.Light {
	dark := 1 - (dim[0]+dim[1]+dim[2])/3
	if g.at.realm == proto.Dungeon {
		dark = max(dark, 0.6)
	}
	for _, who := range g.keepersNearFirst() {
		if len(lights) >= glow.Most {
			break
		}
		var reach, bright float32
		for _, k := range g.keepsakesOf(who.who) {
			if e, ok := k.Effect(gear.EffectLight, ""); ok {
				reach, bright = max(reach, float32(e.Blocks)), dark
			}
		}
		if g.lanternLight(who.who) {
			reach = max(reach, float32(loot.Built().PerkNumbers.LanternLight.Blocks))
			bright = max(dark, g.underRock(who.at))
		}
		if bright <= 0.02 {
			continue
		}
		lights = append(lights, glow.Light{
			At:    [3]float32{float32(who.at[0]), float32(who.at[1] + physics.EyeHeight), float32(who.at[2])},
			Reach: reach, Core: lampColour, Edge: lampColour, Strength: lampBright * bright, Lamp: true,
		})
	}
	return lights
}

// flowerInks are the petals' colours.
var flowerInks = [...]rl.Color{{R: 244, G: 154, B: 178, A: 255}, {R: 250, G: 214, B: 96, A: 255}, {R: 168, G: 152, B: 236, A: 255}, {R: 250, G: 246, B: 236, A: 255}}

var (
	flowerStem  = rl.NewColor(92, 150, 74, 255)
	flowerHeart = rl.NewColor(214, 140, 52, 255)
	sheetInk    = rl.NewColor(240, 238, 230, 255)
	sheetShade  = rl.NewColor(214, 212, 210, 255)
	sheetEye    = rl.NewColor(44, 40, 52, 255)
	markInk     = rl.NewColor(255, 200, 84, 255)
)

// litInk dims a colour as the light of the ground at a place does.
func (s *scene) litInk(ink rl.Color, at [3]float64) rl.Color {
	if s.wild == nil || s.wild.valley == nil {
		return ink
	}
	l := topLight(s.wild.valley, int(math.Floor(at[0])), int(math.Floor(at[1]+0.1))-1, int(math.Floor(at[2])))
	dim := func(v uint8, i int) uint8 {
		return uint8(float32(v) * min(1, max(0.25, float32(l[i])/255*s.wild.dim[i])))
	}
	return rl.NewColor(dim(ink.R, 0), dim(ink.G, 1), dim(ink.B, 2), ink.A)
}

// drawCharms draws the keepsakes' looks, in the 3D view. The light of the
// ground dims them as it does an animal.
func (s *scene) drawCharms(c charmsShown) {
	if len(c.flowers) == 0 && len(c.looks) == 0 && len(c.sparks) == 0 {
		return
	}
	lit := s.litInk
	box := func(x, y, z, w, h, d float32, ink rl.Color) { rl.DrawCube(rl.NewVector3(x, y, z), w, h, d, ink) }
	place := func(at [3]float64, yaw, roll float64) {
		rl.PushMatrix()
		rl.Translatef(float32(at[0]), float32(at[1]), float32(at[2]))
		rl.Rotatef(float32(-yaw*180/math.Pi), 0, 1, 0)
		rl.Rotatef(float32(roll*180/math.Pi), 1, 0, 0)
	}
	for _, f := range c.flowers {
		v := float32(flowerSize(f))
		if v <= 0 {
			continue
		}
		ink := lit(flowerInks[((f.kind%len(flowerInks))+len(flowerInks))%len(flowerInks)], f.at)
		place(f.at, float64(f.kind)*0.9, 0)
		h := (0.26 + 0.05*float32(((f.kind%3)+3)%3)) * v
		box(0, h/2, 0, 0.04*v, h, 0.04*v, lit(flowerStem, f.at))
		box(0.07*v, h*0.35, 0, 0.12*v, 0.03*v, 0.06*v, lit(flowerStem, f.at))
		p := 0.1 * v
		box(p, h, 0, p, p*0.7, p, ink)
		box(-p, h, 0, p, p*0.7, p, ink)
		box(0, h, p, p, p*0.7, p, ink)
		box(0, h, -p, p, p*0.7, p, ink)
		box(0, h+0.02*v, 0, p, p*0.8, p, lit(flowerHeart, f.at))
		rl.PopMatrix()
	}
	drawSparks(c.sparks)
	for _, l := range c.looks {
		t := c.seconds
		if c.still {
			t = 0
		}
		switch l.show {
		case "ghost":
			grow := float32(min(1, l.from/0.2))
			if c.still {
				grow = 1
			}
			place(l.at, l.yaw, l.roll)
			sheet, shade := lit(sheetInk, l.at), lit(sheetShade, l.at)
			top := float32(physics.Height) + 0.12
			hem := top - (top-0.7)*grow
			// The sheet: wider to its hem, with a wavy edge, and its
			// keeper's feet showing under it.
			box(0, top-0.1, 0, 0.62, 0.2, 0.62, sheet)
			box(0, top-0.4, 0, 0.86, 0.5, 0.86, sheet)
			box(0, (top-0.6+hem)/2, 0, 1.12, max(0.02, top-0.6-hem), 1.0, sheet)
			for i := range 8 {
				a := float64(i) * math.Pi / 4
				d := 0.18 + 0.07*float32(math.Sin(5*t+float64(i)*2))
				box(0.46*float32(math.Cos(a)), hem-d/2, 0.42*float32(math.Sin(a)), 0.26, d, 0.26, shade)
			}
			// Two eyes, not quite level, and a small mouth, in front.
			box(0.43, top-0.36, -0.17, 0.06, 0.2, 0.14, sheetEye)
			box(0.43, top-0.41, 0.17, 0.06, 0.17, 0.14, sheetEye)
			box(0.43, top-0.6, 0.02, 0.06, 0.1, 0.12, sheetEye)
			rl.PopMatrix()
		case "warmth":
			for i := range 6 {
				a := float64(i)*math.Pi/3 + 0.6*t
				up := 0.5 + 0.35*float64(i%3) + 0.12*math.Sin(1.4*t+float64(i))
				p := rl.NewVector3(float32(l.at[0]+0.85*math.Cos(a)), float32(l.at[1]+up), float32(l.at[2]+0.85*math.Sin(a)))
				rl.DrawCube(p, 0.09, 0.09, 0.09, markInk)
			}
		case "mark":
			grow := min(1, l.from/0.3)
			at := func(up float64) rl.Vector3 {
				return rl.NewVector3(float32(l.at[0]), float32(l.at[1]+up), float32(l.at[2]))
			}
			bob := 0.25 * math.Sin(2.4*t)
			for i := range 4 { // an arrow of blocks that points down at it
				side := float32(0.35 + 0.35*float64(i))
				rl.DrawCube(at((3+0.36*float64(i)+bob)*grow), side, 0.36, side, markInk)
			}
			for i := range 12 {
				a := float64(i) * math.Pi / 6
				rl.DrawCube(rl.NewVector3(float32(l.at[0]+1.4*math.Cos(a)), float32(l.at[1]+0.06), float32(l.at[2]+1.4*math.Sin(a))), 0.3, 0.1, 0.3, markInk)
			}
			rl.DrawRenderBatchActive()
			rl.DisableDepthMask()
			rl.DrawCylinder(at(0), 0.3, 0.3, float32(14*grow), 12, rl.Fade(markInk, 0.3))
			rl.DrawRenderBatchActive()
			rl.EnableDepthMask()
		}
	}
	rl.DrawRenderBatchActive()
}

// charmPill draws the button of the charm worn over the weapon in hand:
// its words and its key, dim while it waits. A click uses it (hudClick).
func (s *scene) charmPill(g *game, p vitalsPlan) {
	g.rpg.stripCharm = ui.Rect{}
	c := g.charmUse()
	if c == nil {
		return
	}
	k := s.hud
	const key = "O"
	cap := k.KeyCapWidthIn(key, ui.Small)
	words := fitIn(k, c.Use.Button, ui.Small, ui.Strong, p.room-cap-20)
	box := p.charm
	box.W = 8 + k.Measure(words, ui.Small, ui.Strong) + 6 + cap + 4
	k.Box(box, fadedBy(ui.Panel, 0.7), ui.Border, ui.BorderWidth)
	ink, waits := ui.Text, g.charmWaits(c)
	if waits {
		ink = ui.TextDim
	}
	k.Label(box.X+8, box.Y+(box.H-float32(ui.Small))/2-1, words, ui.Small, ui.Strong, ink)
	k.KeyCapIn(box.X+box.W-cap-4, box.Y, key, ui.Small, waits)
	g.rpg.stripCharm = box
	if !g.inMenu() {
		k.Tooltip(box, c.Name, c.Words)
	}
}

// menuFrame gives the frame of a picture at which -menu acts, or -1 with no
// -menu: just before the end, but a keepsake needs time for what it does.
func menuFrame(what string) int {
	switch {
	case what == "":
		return -1
	case strings.HasPrefix(what, "charm-"):
		return 0
	}
	return screenshotFrames - 1
}

// demoCharm puts a keepsake on a friend who stands ahead of the player, and
// on the player, and uses it, for a picture: "-menu charm-<id>".
func demoCharm(g *game, id string) {
	k, ok := gear.KeepsakeOf(id)
	if !ok {
		return
	}
	kit, p, _ := g.kit().GiveKeepsake(gear.Built(), id)
	kit.Worn[k.Slot] = p.ID
	g.gear.last = proto.Gear{Kit: kit}
	fx, _, fz := g.cam.Forward()
	d := math.Hypot(float64(fx), float64(fz))
	ax, az := float64(fx)/d, float64(fz)/d
	put := func(on, side float64) [3]float64 {
		x, z := g.player.Pos[0]+ax*on-az*side, g.player.Pos[2]+az*on+ax*side
		return [3]float64{x, g.markHeight(x, z), z}
	}
	at := put(0.5, 2.6)
	now := g.sclock.server(g.now())
	friend := me + 1
	g.hear([]proto.Event{
		proto.Player{Who: friend, Name: "Bo", Pos: at, Yaw: math.Atan2(-az, -ax) + 0.4, Weapon: progress.NoWeapon},
		proto.Outfit{Who: friend, Keepsakes: []string{id}},
	})
	if k.Use != nil {
		spot := at
		if k.Use.Reach > 0 {
			spot = put(13, 3)
		}
		g.hear([]proto.Event{proto.CharmUsed{Who: friend, Keepsake: id, At: spot, From: now - 2, Until: now + 30},
			proto.CharmUsed{Who: me, Keepsake: id, At: spot, From: now - 2, Until: now + 30}})
	}
	if e, ok := k.Effect(gear.EffectLook, "flowers"); ok {
		for i := range 24 { // the way the friend came
			g.growFlowers(keeperSeen{who: friend, at: put(0.5+0.14*float64(23-i), 2.6+0.1*float64(23-i))}, e.Seconds)
			for j := range g.charms.flowers {
				g.charms.flowers[j].age = min(g.charms.flowers[j].age+0.15, e.Seconds-0.8)
			}
		}
	}
}
