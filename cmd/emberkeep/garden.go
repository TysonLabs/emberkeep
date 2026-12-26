package main

import (
	"image/color"
	"math"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/impact"
	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/dungeon"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The Elemental's Garden (#325): the bar of the end boss or a mini-boss
// at the top of the screen, the boss's banners, its gold glow and
// its blossom-pink mending in the world, the seeds lobbers throw, the
// Spring Ember, the Hearth's upgrade and the Season 1 complete screen.
// The server runs the fight (internal/server/boss.go); the game shows it.
// See "The Elemental's Garden" in docs/ui.md.

// The garden's colours. Ember and hot ember stay the enemy's danger and
// telegraphs only; the boss's healing is blossom pink with a dashed cream
// edge, never the sky blue of a keeper's healing; its glow is gold with
// a cream core, round its whole body (#340).
var (
	blossomInk  = color.RGBA{0xF2, 0xA7, 0xC3, 0xFF}
	blossomWash = color.RGBA{0xF2, 0xA7, 0xC3, 0x99}
	rootInk     = color.RGBA{0x8A, 0x5A, 0x32, 0xFF}
	thornInk    = color.RGBA{0x5E, 0xA0, 0x4A, 0xFF}
	seedInk     = color.RGBA{0x6B, 0x4A, 0x2A, 0xFF}
	nutInk      = color.RGBA{0xE0, 0x96, 0x3C, 0xFF}
	springInk   = color.RGBA{0x9F, 0xD8, 0x6A, 0xFF} // the Spring Ember's flame
	hearthGlow  = color.RGBA{0xFF, 0xE6, 0xA0, 0x40}
)

// bossShown is the boss or mini-boss whose bar shows, as the server last
// said (proto.Boss). Times are server seconds.
type bossShown struct {
	id, kind, phase int // phase is -1 for a mini-boss of a dungeon
	weak, mend      [2]float64
	mendAt          [3]float64
	mendRadius      float64
	beforeMend      int // lowest health before mending this boss
}

// bossHears takes what the server says of a boss.
func (g *game) bossHears(e proto.Boss) {
	if kindOf(e.Kind) == nil || e.Phase < -1 || e.Phase > proto.PhaseBlossom ||
		!finite(e.Weak[0], e.Weak[1], e.Mend[0], e.Mend[1], e.MendAt[0], e.MendAt[1], e.MendAt[2], e.MendRadius) {
		return
	}
	if e.Health == 0 && g.dungeon == nil { // the keeper is in that fight no more (#670)
		if g.landBoss != nil && g.landBoss.id == e.ID {
			g.landBoss = nil
		}
		return
	}
	b := &bossShown{id: e.ID, kind: e.Kind, phase: e.Phase, weak: e.Weak, mend: e.Mend, mendAt: e.MendAt, mendRadius: e.MendRadius}
	var previous *bossShown // the end boss may mend, and its notches stay past
	if d := g.dungeon; d != nil {
		previous, d.boss = d.boss, b
	} else {
		g.landBoss = b
	}
	if t := g.things[e.ID]; t != nil && e.Health >= 0 && e.Health <= t.most {
		if previous != nil && previous.id == e.ID {
			b.beforeMend = previous.beforeMend
		}
		if e.Health > t.health {
			if g.dungeon != nil && (b.beforeMend == 0 || t.health < b.beforeMend) {
				b.beforeMend = t.health
			}
			t.loss.mend(e.Health) // it mended: the bar grows back
		}
		t.health = e.Health
	}
}

// bossNow gives the boss whose bar shows now and its thing, or nil: it
// shows while the boss is in the world and not fading.
func (g *game) bossNow() (*bossShown, *seen) {
	b := g.landBoss // #670
	if d := g.dungeon; d != nil {
		b = d.boss
	}
	if b == nil {
		return nil, nil
	}
	t := g.things[b.id]
	if t == nil || t.beast == nil || t.beast.fading {
		return nil, nil
	}
	return b, t
}

// overhead gives the things whose health shows over their heads: all but
// the boss or mini-boss whose bar shows at the top, and those that lie
// defeated.
func (g *game) overhead() map[int]*seen {
	boss := -1
	if b, _ := g.bossNow(); b != nil {
		boss = b.id
	}
	now := g.sclock.server(g.now())
	out := make(map[int]*seen, len(g.things))
	for id, t := range g.things {
		if id != boss && !t.beast.overDead(now) {
			out[id] = t
		}
	}
	return out
}

// The boss bar's measures, in design units.
const (
	bossBarTop   = 14
	bossBarWide  = 560
	bossBarTall  = 16
	bossBarDrop  = 64 // how far the banners move down while it shows
	bossMarkSide = 26
)

// bannerDrop is how far a run's banners move down: under the boss bar
// while it shows.
func (g *game) bannerDrop() float32 {
	if b, _ := g.bossNow(); b != nil {
		return bossBarDrop
	}
	return 0
}

func (b *bossShown) notchShare(t *seen) float32 {
	health := t.health
	if b.beforeMend > 0 {
		health = min(health, b.beforeMend)
	}
	return float32(health) / float32(max(1, t.most))
}

// drawBossBar draws the bar of the boss or mini-boss at the top of the
// screen: its name, its health with a notch at each quarter (#670), and for
// the end boss its three phases' marks, root, thorn and blossom, the ones gone dimmed.
func (s *scene) drawBossBar(g *game) {
	b, t := g.bossNow()
	if b == nil {
		return
	}
	k := s.hud
	kind := kindOf(b.kind)
	wide := float32(math.Min(bossBarWide, float64(k.W()-80)))
	x := (k.W() - wide) / 2
	name := strings.TrimSuffix(kind.Name, " Boss") // the Crystal Troll, as his banner has it
	nameY := float32(bossBarTop)
	// Its level after its name (#367), in danger red above the keeper's.
	lv, ink := levelWords(t.level, g.progress.Character.Level)
	if lv != "" {
		lv = "  " + lv
	}
	nx := x + (wide-k.Measure(name, ui.Heading, ui.Strong)-k.Measure(lv, ui.Heading, ui.Strong))/2
	k.Outlined(nx, nameY, name, ui.Heading, ui.Strong, ui.Cream)
	if lv != "" {
		if ink == ui.Text {
			ink = ui.Cream
		}
		k.Outlined(nx+k.Measure(name, ui.Heading, ui.Strong), nameY, lv, ui.Heading, ui.Strong, ink)
	}
	bar := ui.Rect{X: x, Y: nameY + float32(ui.Heading) + 6, W: wide, H: bossBarTall}
	most := float32(max(1, t.most))
	k.BarTrail(bar, float32(t.health)/most, float32(t.trail())/most, ui.Danger)
	if notched(b.kind) {
		drawNotches(k, bar, b.notchShare(t)) // #670
	}
	if b.kind != proto.NatureElemental {
		return
	}
	// The marks sit on the bar where each phase starts: Roots at the full
	// end, Thorns and Blossom at the file's shares of its health.
	shares := [3]float64{1, 0.66, 0.33}
	if e := dungeonTier().End.Boss.Phases; e[0] > 0 {
		shares[1], shares[2] = e[0], e[1]
	}
	for i, share := range shares {
		cx := bar.X + bar.W*float32(share)
		if i == 0 {
			cx = bar.X + bar.W - bossMarkSide/2
		}
		box := ui.Rect{X: cx - bossMarkSide/2, Y: bar.Y + bar.H/2 - bossMarkSide/2, W: bossMarkSide, H: bossMarkSide}
		edge, alpha := ui.Gold, float32(1)
		if i < b.phase {
			edge, alpha = ui.Border, 0.45 // a phase gone
		}
		k.Box(box, ui.Panel, edge, ui.BorderWidth)
		drawPhaseIcon(k.Scale(), i, box.X+3, box.Y+3, bossMarkSide-6, alpha)
	}
}

// drawPhaseIcon draws a phase's icon in a square of side d, in design
// units: roots, a thorn or a blossom.
func drawPhaseIcon(scale float32, phase int, x, y, d, alpha float32) {
	switch phase {
	case proto.PhaseRoots:
		drawRootIcon(scale, x, y, d, fadedBy(rootInk, alpha))
	case proto.PhaseThorns:
		drawThornIcon(scale, x, y, d, fadedBy(thornInk, alpha))
	default:
		drawBlossomIcon(scale, x, y, d, fadedBy(blossomInk, alpha), fadedBy(ui.Cream, alpha))
	}
}

// drawRootIcon draws roots: a stem that splits three ways down.
func drawRootIcon(scale, x, y, d float32, c color.RGBA) {
	v := func(fx, fy float32) rl.Vector2 { return rl.NewVector2((x+fx*d)*scale, (y+fy*d)*scale) }
	w := 0.12 * d * scale
	rl.DrawLineEx(v(0.5, 0.05), v(0.5, 0.5), w, c)
	rl.DrawLineEx(v(0.5, 0.5), v(0.18, 0.92), w, c)
	rl.DrawLineEx(v(0.5, 0.5), v(0.5, 0.95), w, c)
	rl.DrawLineEx(v(0.5, 0.5), v(0.82, 0.92), w, c)
	rl.DrawLineEx(v(0.3, 0.75), v(0.1, 0.7), w*0.7, c)
}

// drawThornIcon draws a thorny stem: a stem with three thorns.
func drawThornIcon(scale, x, y, d float32, c color.RGBA) {
	v := func(fx, fy float32) rl.Vector2 { return rl.NewVector2((x+fx*d)*scale, (y+fy*d)*scale) }
	rl.DrawLineEx(v(0.2, 0.95), v(0.8, 0.05), 0.12*d*scale, c)
	for _, t := range [][3][2]float32{
		{{0.32, 0.78}, {0.44, 0.6}, {0.12, 0.55}},
		{{0.5, 0.52}, {0.62, 0.34}, {0.82, 0.62}},
		{{0.6, 0.36}, {0.7, 0.2}, {0.38, 0.12}},
	} {
		a, b, tip := v(t[0][0], t[0][1]), v(t[1][0], t[1][1]), v(t[2][0], t[2][1])
		rl.DrawTriangle(a, b, tip, c)
		rl.DrawTriangle(a, tip, b, c)
	}
}

// drawBlossomIcon draws a blossom: five petals round a cream middle.
func drawBlossomIcon(scale, x, y, d float32, petal, middle color.RGBA) {
	cx, cy := (x+d/2)*scale, (y+d/2)*scale
	for i := range 5 {
		a := float64(i)*2*math.Pi/5 - math.Pi/2
		rl.DrawCircleV(rl.NewVector2(cx+float32(math.Cos(a))*0.26*d*scale, cy+float32(math.Sin(a))*0.26*d*scale), 0.2*d*scale, petal)
	}
	rl.DrawCircleV(rl.NewVector2(cx, cy), 0.14*d*scale, middle)
}

// drawSpringEmber draws the Spring Ember in a square of side d, in design
// units: a round flame in spring green with a cream heart and a leaf.
func drawSpringEmber(scale, x, y, d float32, alpha float64) {
	green, cream, gold := springInk, ui.Cream, ui.Gold
	green.A, cream.A, gold.A = uint8(255*alpha), uint8(255*alpha), uint8(255*alpha)
	drawEssence(scale, x, y, d, gold)
	drawEssence(scale, x+0.14*d, y+0.2*d, 0.72*d, green)
	rl.DrawCircleV(rl.NewVector2((x+d/2)*scale, (y+0.66*d)*scale), 0.12*d*scale, cream)
	leaf := func(fx, fy float32) rl.Vector2 { return rl.NewVector2((x+fx*d)*scale, (y+fy*d)*scale) }
	rl.DrawTriangle(leaf(0.62, 0.2), leaf(0.95, 0.02), leaf(0.78, 0.32), green)
	rl.DrawTriangle(leaf(0.62, 0.2), leaf(0.78, 0.32), leaf(0.95, 0.02), green)
}

// --- In the world ---

// gardenMarks are what the garden draws in the world this frame.
type gardenMarks struct {
	// seeds are the lobbers' seeds in flight.
	seeds [][3]float64
	// nuts are the Acorn Slingers' acorns in the air, both ways.
	nuts [][3]float64
	// glow is the gold that wraps the boss while its Bloom Blast charges
	// (#340): the middle of its body, the half sizes of its body, where
	// its core burns, and how much it shows (0 for none); its pulse grows
	// and shrinks unless motion is reduced.
	// weakAge and weakLife are how long it has shown and how long it
	// shows, in seconds. The glow itself is weak_glow in abilities.json.
	glow     [3]float64
	glowHalf [3]float64
	core     [3]float64
	weakShow float64
	weakAge  float64
	weakLife float64
	// spark is the gold flash of a blow that did double harm in the glow,
	// on the boss's body, if sparking: its size, and which spark it is,
	// so each bursts once (double_spark in abilities.json).
	spark     [3]float64
	sparkSize float64
	sparkFrom int
	sparkN    int
	sparking  bool
	// mend is the boss's mending patch: its middle and radius, and how
	// much it shows (0 for none); bloom is where its blossom floats.
	mend       [3]float64
	mendRadius float64
	mendShow   float64
	bloom      [3]float64
	// hearth is where the keeper's upgraded hearth burns, if it shows.
	hearth     [3]float64
	hearthShow bool
}

// gardenNow works out the garden's marks at local, on this game's clock.
func (g *game) gardenNow(local float64) gardenMarks {
	var m gardenMarks
	now := g.sclock.server(local)
	for _, w := range g.warnings {
		if !(w.lob > 0) || now < w.throw || now >= w.t.HitAt() || w.t.Cancelled && now >= w.t.CancelAt {
			continue
		}
		to := [3]float64{float64(w.t.At[0]), float64(w.t.At[1]), float64(w.t.At[2])}
		s := (now - w.throw) / math.Max(w.t.HitAt()-w.throw, 1e-6)
		far := math.Hypot(to[0]-w.from[0], to[2]-w.from[2])
		rise := math.Max(1.2, math.Min(3, far*0.3))
		list := &m.seeds
		if w.nut { // a sling shoots flatter
			rise, list = math.Min(1.1, far*0.08), &m.nuts
		}
		*list = append(*list, [3]float64{
			w.from[0] + (to[0]-w.from[0])*s,
			w.from[1] + 1 + (to[1]-w.from[1]-1)*s + 4*rise*s*(1-s),
			w.from[2] + (to[2]-w.from[2])*s,
		})
	}
	for _, t := range g.things {
		if b := t.beast; b != nil && !b.fading {
			if at, ok := b.home.flies([3]float64{b.shown[0], b.shown[1] + 1, b.shown[2]}, now); ok {
				m.nuts = append(m.nuts, at)
			}
		}
	}
	if b, t := g.bossNow(); b != nil && b.kind == proto.NatureElemental {
		k := t.beast.kind
		at := t.beast.shown
		if now >= b.weak[0] && now <= b.weak[1] {
			// Round its whole body, so that a blow anywhere on it is
			// seen to count; its core burns on its chest, towards the
			// way it faces.
			sin, cos := math.Sincos(t.beast.turned)
			m.glow = [3]float64{at[0], at[1] + k.Tall*0.5, at[2]}
			m.glowHalf = [3]float64{k.Long*0.5 + 0.35, k.Tall*0.5 + 0.3, k.Wide*0.5 + 0.35}
			m.core = [3]float64{at[0] + cos*k.Long*0.3, at[1] + k.Tall*0.55, at[2] + sin*k.Long*0.3}
			m.weakShow = 1
			m.weakAge, m.weakLife = now-b.weak[0], b.weak[1]-b.weak[0]
		}
		if t.spark > 0 {
			m.spark = [3]float64{at[0], at[1] + k.Tall*0.55, at[2]}
			m.sparkSize = math.Max(k.Long, k.Wide) * 0.5
			m.sparkFrom, m.sparkN, m.sparking = t.sparkFirst, t.sparks, true
		}
		if now >= b.mend[0] && now <= b.mend[1]+0.3 {
			m.mend, m.mendRadius = b.mendAt, b.mendRadius
			m.mendShow = math.Min(1, math.Min((now-b.mend[0])/0.3, (b.mend[1]+0.3-now)/0.3))
			// The blossom floats before its chest, towards the way it faces.
			sin, cos := math.Sincos(t.beast.turned)
			m.bloom = [3]float64{at[0] + cos*(k.Long*0.5+0.6), at[1] + k.Tall*0.8, at[2] + sin*(k.Long*0.5+0.6)}
		}
	}
	if g.at.realm == proto.Land && g.deeds.SeasonDone() {
		x, z := g.land.Grid().Centre(g.land.Layout.Place(me))
		m.hearth = [3]float64{x, float64(g.land.Ground(int(x), int(z))) + 1, z}
		m.hearthShow = true
	}
	return m
}

// drawGarden draws the garden's marks in the 3D scene: after the
// telegraphs, as they are see-through.
func drawGarden(m gardenMarks, still bool) {
	v := func(p [3]float64) rl.Vector3 { return rl.NewVector3(float32(p[0]), float32(p[1]), float32(p[2])) }
	for _, p := range m.seeds {
		rl.DrawSphere(v(p), 0.24, seedInk)
		rl.DrawSphereWires(v(p), 0.27, 6, 8, ui.Ember)
	}
	for _, p := range m.nuts {
		q := v(p)
		rl.DrawCube(q, 0.24, 0.26, 0.24, nutInk)
		q.Y += 0.15
		rl.DrawCube(q, 0.3, 0.1, 0.3, seedInk)
		q.Y += 0.09
		rl.DrawCube(q, 0.07, 0.1, 0.07, seedInk)
	}
	if m.mendShow > 0 {
		drawMendPatch(m.mend, m.mendRadius, m.mendShow)
		drawBlossom3D(m.bloom, float32(m.mendShow))
	}
	if m.hearthShow {
		drawHearthFlame(m.hearth, still)
	}
}

// gardenRuns gives the garden's ability effects to show (#355): the
// boss's gold glow while it is weak, round its body with its core on its
// chest, and the gold spark of each blow that did double harm in it.
// Gold, never ember: the orange ring on the ground is the danger.
func gardenRuns(m gardenMarks) []tracked {
	var out []tracked
	if m.weakShow > 0 {
		out = append(out, tracked{key: impact.AbilityKey{Ability: weakGlow, ID: 1}, at: impact.Anchor{
			At: m.glow, Radius: math.Max(m.glowHalf[0], m.glowHalf[2]),
			Tip: m.core, Hand: m.core, Sockets: true, Age: m.weakAge, Life: m.weakLife,
		}})
	}
	if m.sparking {
		for n := m.sparkFrom; n <= m.sparkN; n++ {
			out = append(out, tracked{key: impact.AbilityKey{Ability: doubleSpark, ID: n},
				at: impact.Anchor{At: m.spark, Radius: m.sparkSize}})
		}
	}
	return out
}

// drawMendPatch draws the boss's mending on the ground: a blossom-pink
// wash with a dashed cream edge, faded in and out by show.
func drawMendPatch(at [3]float64, r float64, show float64) {
	y := float32(at[1]) + 0.05
	n := 48
	wash := fadedBy(blossomWash, float32(show))
	edge := fadedBy(ui.Cream, float32(show))
	c := rl.NewVector3(float32(at[0]), y, float32(at[2]))
	pt := func(i int, rr float64) rl.Vector3 {
		a := 2 * math.Pi * float64(i) / float64(n)
		return rl.NewVector3(float32(at[0]+rr*math.Cos(a)), y, float32(at[2]+rr*math.Sin(a)))
	}
	for i := range n {
		a, b := pt(i, r), pt(i+1, r)
		rl.DrawTriangle3D(c, b, a, wash)
		rl.DrawTriangle3D(c, a, b, wash)
		if i%2 == 0 { // the dashes
			ai, bi := pt(i, r-0.12), pt(i+1, r-0.12)
			rl.DrawTriangle3D(ai, a, b, edge)
			rl.DrawTriangle3D(ai, b, a, edge)
			rl.DrawTriangle3D(ai, b, bi, edge)
			rl.DrawTriangle3D(ai, bi, b, edge)
		}
	}
}

// drawBlossom3D draws a blossom floating over the boss as it mends: five
// pink petals round a cream middle.
func drawBlossom3D(at [3]float64, show float32) {
	for i := range 5 {
		a := float64(i) * 2 * math.Pi / 5
		rl.DrawSphere(rl.NewVector3(float32(at[0]+0.45*math.Cos(a)), float32(at[1]+0.45*math.Sin(a)), float32(at[2])), 0.34, fadedBy(blossomInk, show))
	}
	rl.DrawSphere(rl.NewVector3(float32(at[0]), float32(at[1]), float32(at[2])), 0.26, fadedBy(ui.Cream, show))
}

// drawHearthFlame draws the Spring Ember burning in the keeper's hearth:
// a warm flame on the logs with a green-gold heart and a soft glow.
func drawHearthFlame(at [3]float64, still bool) {
	t := rl.GetTime()
	flick := float32(1)
	if !still {
		flick = 1 + 0.08*float32(math.Sin(t*7))
	}
	base := rl.NewVector3(float32(at[0]), float32(at[1])+0.2, float32(at[2]))
	// The Spring Ember glows green at the heart of the logs; the flame
	// rises gold from it.
	rl.DrawSphere(rl.NewVector3(base.X, base.Y+0.3, base.Z), 0.5, springInk)
	rl.DrawSphere(rl.NewVector3(base.X, base.Y+0.75, base.Z), 0.4*flick, ui.Gold)
	rl.DrawCylinderEx(rl.NewVector3(base.X, base.Y+0.8, base.Z), rl.NewVector3(base.X, base.Y+0.8+1.1*flick, base.Z), 0.38, 0.02, 10, ui.Gold)
	rl.DrawSphere(rl.NewVector3(base.X, base.Y+0.75, base.Z), 0.22, ui.Cream)
	rl.DrawSphere(rl.NewVector3(base.X, base.Y+0.6, base.Z), 1.8, hearthGlow)
}

// --- The end dungeon's card ---

// endWhy says why the end dungeon cannot be started now, or "".
func (g *game) endWhy() string {
	if !dungeonTier().EndOpen(g.deeds) {
		return dungeonTier().End.Locked
	}
	return g.dungeonWhy()
}

// isEnd says whether a dungeon ID is the tier's end dungeon.
func isEnd(id string) bool { return id == dungeonTier().End.ID }

// dungeonOf gives a dungeon of the tier by its ID, the end dungeon too,
// or nil.
func dungeonOf(id string) *dungeon.Dungeon { return dungeonTier().Any(id) }

// --- Pictures ---

// screenWaitsForFoes says whether a -dungeon-screen waits for the room's
// foes to be out before the picture.
func screenWaitsForFoes(name string) bool {
	switch name {
	case "fight", "boss", "sweep", "slam", "thorns", "weak", "mend", "petals", "calmed", "lob", "ring", "rootsweep":
		return true
	}
	return false
}

// showGarden puts the game in a moment of a boss fight for a picture
// (#325), as the server's events would bring it: the keeper stands facing
// the boss or mini-boss, and its attack is half wound up.
func showGarden(g *game, name string) {
	d := g.dungeon
	var foe *seen
	id := 0
	for i, t := range g.things {
		if t.beast != nil && t.beast.kind != nil && (foe == nil || t.most > foe.most) {
			foe, id = t, i
		}
	}
	if foe == nil {
		return
	}
	const t0 = 200.0 // server seconds
	clock := t0
	g.wall = func() float64 { return clock }
	g.sclock = serverClock{}
	d.banners = nil
	// The keeper stands before it, looking at it.
	b := foe.beast
	b.shown, b.since, b.wind = foe.pos, 0, nil
	away := 9.0
	if name == "ring" || name == "rootsweep" {
		away = 7.5
	}
	at := [3]float64{foe.pos[0] + 1.5, foe.pos[1], foe.pos[2] - away}
	g.player.Pos = at
	g.from = eye(&g.player)
	g.to, g.eye = g.from, g.from
	g.cam.X, g.cam.Y, g.cam.Z = float32(g.from[0]), float32(g.from[1]), float32(g.from[2])
	g.cam.LookAt(float32(foe.pos[0]), float32(foe.pos[1])+float32(b.kind.Tall)*0.45, float32(foe.pos[2]))
	g.facing, g.turned, g.bodyAim = g.cam.Yaw, float64(g.cam.Yaw), float64(g.cam.Yaw)
	foe.yaw = math.Atan2(at[2]-foe.pos[2], at[0]-foe.pos[0])
	b.turned = foe.yaw
	// Every event comes at t0, as the server's clock learns from them;
	// the picture is taken later by into.
	start, into := t0, 0.6
	facing := foe.yaw
	boss := proto.Boss{ID: id, Kind: foe.kind, Phase: proto.PhaseRoots, Health: foe.health}
	if foe.kind != proto.NatureElemental {
		boss.Phase = -1 // a mini-boss: its name alone
	}
	note := func(n int) { g.hear([]proto.Event{proto.DungeonNote{Note: n, At: start}}) }
	wind := func(attack, form int, at [3]float64, face, radius, length, width, arc, inner, windUp, lob float64) {
		g.hear([]proto.Event{proto.WindUp{ID: id, Attack: attack, Form: form, At: at, Facing: face, Radius: radius,
			Length: length, Width: width, Start: start, WindUp: windUp, Arc: arc, Inner: inner, Lob: lob}})
	}
	ground := [3]float64{0, foe.pos[1], 0}
	on := func(dx, dz float64) [3]float64 { return [3]float64{at[0] + dx, ground[1], at[2] + dz} }
	switch name {
	case "boss":
		note(proto.NoteBoss)
	case "sweep":
		wind(proto.ElementalSweep, proto.Sector, foe.pos, facing, 10, 0, 0, 110*math.Pi/180, 0, 1.4, 0)
	case "slam":
		wind(proto.ElementalSlam, proto.Circle, on(0, 0), facing, 2.2, 0, 0, 0, 0, 1.2, 0)
	case "thorns":
		boss.Phase = proto.PhaseThorns
		foe.health = foe.most * 6 / 10
		note(proto.NoteThorns)
		// Two walls between the keeper and the boss, their gaps on
		// opposite sides.
		for i, z := range []float64{at[2] + 2.5, at[2] + 6} {
			gap := at[0] + 4 - float64(i)*8
			wind(proto.ThornWalls, proto.Strip, [3]float64{gap + 2, ground[1], z}, 0, 0, 14, 2, 0, 0, 1.6, 0)
			wind(proto.ThornWalls, proto.Strip, [3]float64{gap - 2 - 14, ground[1], z}, 0, 0, 14, 2, 0, 0, 1.6, 0)
		}
	case "weak":
		boss.Phase = proto.PhaseThorns
		foe.health = foe.most / 2
		boss.Weak = [2]float64{start, start + 2.2}
		note(proto.NoteWeak)
		blast := dungeonTier().End.Boss.Attacks[dungeon.PatternBlast]
		wind(proto.BloomBlast, proto.Circle, foe.pos, facing, blast.Radius, 0, 0, 0, 0, blast.WindUp, 0)
		// A keeper's blow in the glow: its ×2! and the gold spark (#340).
		g.hear([]proto.Event{proto.Hurt{ID: id, By: me, Harm: 20, Health: foe.health - 20, Weak: true}})
	case "mend":
		boss.Phase = proto.PhaseBlossom
		foe.health = foe.most / 4
		boss.Mend, boss.MendAt, boss.MendRadius = [2]float64{start, start + 3}, foe.pos, 4.5
		note(proto.NoteMend)
	case "petals":
		boss.Phase = proto.PhaseBlossom
		foe.health = foe.most / 4
		note(proto.NoteBlossom)
		wind(proto.FallingPetals, proto.Circle, on(0, 0), facing, 1.8, 0, 0, 0, 0, 1.4, 0)
		for i := range 4 {
			a := float64(i)*math.Pi/2 + 0.4
			wind(proto.FallingPetals, proto.Circle, on(4.2*math.Cos(a), 4.2*math.Sin(a)), facing, 1.8, 0, 0, 0, 0, 1.4, 0)
		}
	case "calmed":
		foe.health = 1
		note(proto.NoteCalmed)
	case "lob":
		// The Drowned Gardener's three splashes, thrown: the seeds fly.
		into = 1.05
		across := [2]float64{-math.Sin(facing), math.Cos(facing)}
		for _, k := range []float64{-1, 0, 1} {
			wind(proto.Splash, proto.Circle, on(across[0]*k*5.4, across[1]*k*5.4), facing, 1.8, 0, 0, 0, 0, 0.9+0.75, 11)
		}
	case "ring":
		wind(proto.ThornRing, proto.Ring, foe.pos, facing, 6, 0, 0, 0, 2.5, 1.0, 0)
	case "rootsweep":
		wind(proto.RootSweep, proto.Sector, foe.pos, facing, 7, 0, 0, 100*math.Pi/180, 0, 1.2, 0)
	}
	if boss.Phase >= 0 || name == "lob" || name == "ring" || name == "rootsweep" {
		boss.Health = foe.health
		g.hear([]proto.Event{boss})
	}
	clock += into
}

// lookAtHearth stands the keeper beside their own hearth, looking at it,
// for a picture of it.
func lookAtHearth(g *game) {
	x, z := g.land.Grid().Centre(g.land.Layout.Place(me))
	y := float64(g.land.Ground(int(x), int(z))) + 1
	g.player.Pos = [3]float64{x + 3.5, y, z + 3.5}
	g.from = eye(&g.player)
	g.to, g.eye = g.from, g.from
	g.cam.X, g.cam.Y, g.cam.Z = float32(g.from[0]), float32(g.from[1]), float32(g.from[2])
	g.cam.LookAt(float32(x), float32(y)+0.3, float32(z))
	g.facing, g.turned, g.bodyAim = g.cam.Yaw, float64(g.cam.Yaw), float64(g.cam.Yaw)
}
