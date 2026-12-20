package main

import (
	"cmp"
	"math"
	"slices"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/impact"
	"github.com/TysonLabs/emberkeep/internal/combat"

	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The starter weapons' arrows, bolts and placed circles (#321), as the
// server tells of them: Shot and ShotEnded, Spot and Mended. A shot is
// moved here from where and when the server says it left, and stops where
// the server says it stopped. A spot lies from its From to its Until.
// Their colours keep to the player's side (skill-shot rule 5): a harming
// circle has the friendly gold solid edge, and a healing one the sky
// dashed edge with a plus in the middle and a soft pulse (#168 item 1).
// Orange and red are the enemies' only.

var (
	friendGold = rl.NewColor(0xD9, 0xA4, 0x41, 255) // the friendly edge
	healSky    = rl.NewColor(0x58, 0xC4, 0xFF, 255) // a healing circle
	arrowWood  = rl.NewColor(0x9A, 0x6A, 0x3E, 255)
	arrowTip   = rl.NewColor(0xF2, 0xEC, 0xDC, 255) // cool white
	boltCore   = rl.NewColor(0xFF, 0xF4, 0xDC, 255) // cream, #FFF4DC
	boltGlow   = rl.NewColor(0xF6, 0xD9, 0x8A, 120) // pale gold, #F6D98A, see-through
)

// flight is a shot as the game knows it.
type flight struct {
	shot  proto.Shot
	ended bool
	end   [3]float64
	endAt float64 // the server's time it stopped, worked out from where
}

// at gives where a flight is at a server time, and whether it is still
// seen: a shot that stopped is seen a moment longer where it stopped.
func (f *flight) at(now float64) ([3]float64, bool) {
	s := f.shot
	gone := max(0, now-s.At) * s.Speed
	if f.ended {
		if now > f.endAt+f.linger() {
			return f.end, false
		}
		if gone >= dist(s.From, f.end) {
			return f.end, true
		}
	} else if gone > s.Range {
		return [3]float64{}, false
	}
	return [3]float64{s.From[0] + s.Dir[0]*gone, s.From[1] + s.Dir[1]*gone, s.From[2] + s.Dir[2]*gone}, true
}

// linger is how long a shot that stopped is seen where it stopped, in
// seconds: a fire bolt's soft pop (#342) needs a little longer.
func (f *flight) linger() float64 {
	if f.shot.Family == progress.FireStaff {
		return popTime
	}
	return 0.15
}

// stoppedFor gives how long ago a shot stopped where it hit, or a
// negative number if it is still flying.
func (f *flight) stoppedFor(now float64) float64 {
	if !f.ended || dist(f.shot.From, f.end) > max(0, now-f.shot.At)*f.shot.Speed {
		return -1
	}
	return now - f.endAt
}

func dist(a, b [3]float64) float64 {
	return math.Sqrt((a[0]-b[0])*(a[0]-b[0]) + (a[1]-b[1])*(a[1]-b[1]) + (a[2]-b[2])*(a[2]-b[2]))
}

// learnShot keeps a shot the server tells of.
func (g *game) learnShot(e proto.Shot) {
	if !finite3(e.From) || !finite3(e.Dir) || !(e.Speed > 0) || !(e.Range > 0) || !finite(e.At) {
		return
	}
	if g.flights == nil {
		g.flights = map[int]*flight{}
	}
	g.flights[e.ID] = &flight{shot: e}
}

// learnShotEnded keeps where a shot stopped.
func (g *game) learnShotEnded(e proto.ShotEnded) {
	if f := g.flights[e.ID]; f != nil && finite3(e.Pos) {
		f.ended, f.end = true, e.Pos
		f.endAt = f.shot.At + dist(f.shot.From, e.Pos)/f.shot.Speed
	}
}

// learnSpot keeps a placed circle the server tells of.
func (g *game) learnSpot(e proto.Spot) {
	if finite3(e.At) && e.Radius > 0 && e.Radius < 64 && finite(e.From) && finite(e.Until) && e.Until > e.From {
		g.spots = append(g.spots, e)
	}
}

// learnMended shows the player's own healing as +n (in good) by the health bar
// (#168 item 2), and keeps the health the server says.
func (g *game) learnMended(e proto.Mended) {
	if e.Who != me || e.Heal <= 0 {
		return
	}
	g.vitals.health = max(0, min(e.Health, max(g.vitals.most, e.Health)))
	g.vitals.loss.mend(g.vitals.health)
	g.vitals.marks = append(g.vitals.marks, mark{harm: e.Heal, heal: true, side: nextSide(g.vitals.marks)})
}

// volley is what the scene draws of the shots and spots at a server time.
// Those over are forgotten.
type volley struct {
	shots []shotLook
	spots []spotLook
}

type shotLook struct {
	at, dir [3]float64
	family  progress.Family
	gone    float64 // how far it has flown, in blocks, for its trail
	full    bool    // a fully drawn arrow (#341): its trail is brighter
	stopped float64 // seconds since it stopped where it hit; below 0 still flying
	width   float64 // how wide it is, in blocks: an Ember Wave's crescent (#343)
	id      int     // the server's number, for its embers' flicker
}

type spotLook struct {
	at     [3]float64
	radius float64
	heal   bool
	age    float64 // seconds since it was placed
	aimed  bool    // the player's own, aimed and not yet placed
	// family and skill are whose skill it is (#341): the Bow's Rain of
	// Arrows rains arrows. life is how long it lasts, in seconds, and id
	// the server's number, which scatters its arrows the same way in
	// every game.
	family progress.Family
	skill  int
	life   float64
	id     int
	patch  bool // a Sticky Rain's patch: no arrows
}

// volleyNow gives the shots and spots to draw now, and the aimed spot's
// preview, and tells the ability effects where each is.
func (g *game) volleyNow() volley {
	out := g.volleyAt(g.sclock.server(g.now()))
	g.trackAbilities(out)
	return out
}

// volleyAt gives the shots and spots at a server time.
func (g *game) volleyAt(now float64) volley {
	var out volley
	for id, f := range g.flights {
		at, ok := f.at(now)
		if !ok {
			delete(g.flights, id)
			continue
		}
		gone := math.Min(dist(f.shot.From, at), f.shot.Range)
		full := f.shot.Family == progress.Bow && f.shot.Speed >= combat.Of(progress.Bow).Basic.Shot.Speed-1e-9
		out.shots = append(out.shots, shotLook{at: at, dir: f.shot.Dir, family: f.shot.Family, gone: gone, full: full,
			stopped: f.stoppedFor(now), id: f.shot.ID, width: waveWide(f.shot.Family)})
	}
	keep := g.spots[:0]
	for _, s := range g.spots {
		if now <= s.Until {
			keep = append(keep, s)
			if now >= s.From {
				out.spots = append(out.spots, spotLook{at: s.At, radius: s.Radius, heal: s.Heal, age: now - s.From,
					family: s.Family, skill: s.Skill, life: s.Until - s.From, id: s.ID, patch: s.Patch})
			}
		}
	}
	g.spots = keep
	if s, n := g.fight.Aimed(); s != nil && s.Spot != nil && g.mode == fighting && !g.flying {
		// The circle the server will place: with the perks and mastery (#322).
		_, mastered := g.progress.Character.Mastered(progress.Built(), g.inHand())
		p := combat.Perked(g.fight.Weapon(), s, n, 0, g.perks(), mastered)
		out.spots = append(out.spots, spotLook{at: g.spotAt(p.Spot.Range), radius: p.Spot.Radius, heal: p.Spot.Heal > 0, aimed: true})
	}
	return out
}

// drawVolley draws the shots and spots. The window's 3D mode must be on.
func drawVolley(sh volley) {
	for _, s := range sh.spots {
		drawSpot(s)
		if !s.aimed && !s.patch && s.family == progress.Bow && s.skill == 1 {
			drawRain(s) // Rain of Arrows (#341, vfx.go)
		}
		if !s.aimed && s.family == progress.FireStaff && s.skill == 1 {
			drawFlames(s) // Burning Ground (#342, vfx.go)
		}
		if !s.aimed && s.heal && s.family == progress.EmberCenser {
			drawRisingEmbers(s) // Ring of Embers (#343, vfx.go)
		}
	}
	for _, s := range sh.shots {
		drawShot(s)
	}
}

// spotLift is how far above the ground a circle is drawn, over the
// ground's own faces.
const spotLift = 0.06

func drawSpot(s spotLook) {
	centre := rl.NewVector3(float32(s.at[0]), float32(s.at[1]+spotLift), float32(s.at[2]))
	r := float32(s.radius)
	edge, fill := spotColours(s)
	// The fill: a flat fan of triangles, both ways up.
	const sides = 48
	for i := 0; i < sides; i++ {
		a0, a1 := 2*math.Pi*float64(i)/sides, 2*math.Pi*float64(i+1)/sides
		p0 := rl.NewVector3(centre.X+r*float32(math.Cos(a0)), centre.Y, centre.Z+r*float32(math.Sin(a0)))
		p1 := rl.NewVector3(centre.X+r*float32(math.Cos(a1)), centre.Y, centre.Z+r*float32(math.Sin(a1)))
		rl.DrawTriangle3D(centre, p1, p0, fill)
		rl.DrawTriangle3D(centre, p0, p1, fill)
		// The edge: solid gold, or dashed sky for healing.
		if !s.heal || i%2 == 0 {
			drawBand(centre, r-0.06, r+0.06, a0, a1, edge)
		}
	}
	if s.heal {
		// The plus in the middle.
		w, l := float32(0.12), float32(0.45)
		rl.DrawCube(rl.NewVector3(centre.X, centre.Y+0.01, centre.Z), l*2, 0.02, w*2, edge)
		rl.DrawCube(rl.NewVector3(centre.X, centre.Y+0.01, centre.Z), w*2, 0.02, l*2, edge)
	}
}

// spotColours gives a spot's edge and fill. An aimed preview is always
// fainter than a placed circle, including a healing circle whose placed
// fill pulses.
func spotColours(s spotLook) (edge, fill rl.Color) {
	edge, fill = friendGold, friendGold
	fill.A = 46
	if s.heal {
		edge, fill = healSky, healSky
		// A soft pulse, once a second.
		fill.A = uint8(40 + 24*(1-math.Cos(2*math.Pi*s.age))/2)
	}
	if s.aimed {
		fill.A = 28
	}
	return edge, fill
}

// drawBand draws a piece of a flat ring from in to out between two angles,
// both ways up.
func drawBand(c rl.Vector3, in, out float32, a0, a1 float64, col rl.Color) {
	at := func(r float32, a float64) rl.Vector3 {
		return rl.NewVector3(c.X+r*float32(math.Cos(a)), c.Y+0.005, c.Z+r*float32(math.Sin(a)))
	}
	i0, i1, o0, o1 := at(in, a0), at(in, a1), at(out, a0), at(out, a1)
	for _, t := range [][3]rl.Vector3{{i0, o1, o0}, {i0, i1, o1}} {
		rl.DrawTriangle3D(t[0], t[1], t[2], col)
		rl.DrawTriangle3D(t[0], t[2], t[1], col)
	}
}

func drawShot(s shotLook) {
	tip := rl.NewVector3(float32(s.at[0]), float32(s.at[1]), float32(s.at[2]))
	if s.family == progress.EmberCenser {
		drawCrescent(s) // Ember Wave's crescent of embers (#343, vfx.go)
		return
	}
	if s.family == progress.FireStaff {
		if s.stopped >= 0 {
			if !impact.HasAbility(fireBolt) {
				drawBoltPop(s, tip) // its soft pop where it hit (#342, vfx.go)
			}
			return
		}
		if !impact.HasAbility(fireBolt) {
			drawEmberTrail(s, tip) // its trail of embers (#342, vfx.go)
		}
		rl.DrawSphere(tip, 0.32, boltGlow)
		rl.DrawSphere(tip, 0.18, boltCore)
		return
	}
	back := rl.NewVector3(tip.X-float32(s.dir[0])*1.1, tip.Y-float32(s.dir[1])*1.1, tip.Z-float32(s.dir[2])*1.1)
	rl.DrawCylinderEx(back, tip, 0.05, 0.05, 6, arrowWood)
	rl.DrawSphere(tip, 0.08, arrowTip)
	if s.family == progress.Bow {
		drawFletching(s, back) // its feathers and trail (#341, vfx.go)
	}
}

// The abilities whose effects come from data/effects/abilities.json
// (#353), by the name the file gives them.
const (
	fireBolt      = "fire_bolt"
	rainOfArrows  = "rain_of_arrows"
	burningGround = "burning_ground"
	ringOfEmbers  = "ring_of_embers"
)

// spotAbility gives the ability a placed circle's effect is, in
// abilities.json, or "" for none: an aimed preview and a Sticky Rain
// patch have none.
func spotAbility(s spotLook) string {
	switch {
	case s.aimed || s.patch:
		return ""
	case s.family == progress.Bow && s.skill == 1:
		return rainOfArrows
	case s.family == progress.FireStaff && s.skill == 1:
		return burningGround
	case s.family == progress.EmberCenser && s.heal:
		return ringOfEmbers
	}
	return ""
}

// shotAbility gives the ability a shot's effect is, in abilities.json,
// or "" for one drawn here.
func shotAbility(f progress.Family) string {
	if f == progress.FireStaff {
		return fireBolt
	}
	return ""
}

// trackAbilities tells the ability effects where each shot is now, and
// which hit; those no longer shown end (#353). Every game is told of the
// same shots by the server, so every keeper sees the same effect.
func (g *game) trackAbilities(v volley) {
	// volleyAt builds shots from a map. Put once emitters in the same
	// order on every client, so a shared cap keeps the same runs' motes.
	slices.SortFunc(v.shots, func(a, b shotLook) int { return cmp.Compare(a.id, b.id) })
	for _, s := range v.shots {
		name := shotAbility(s.family)
		if name == "" || !impact.HasAbility(name) {
			continue
		}
		k := impact.AbilityKey{Ability: name, ID: s.id}
		g.thrown.Track(k, impact.Anchor{At: s.at, Dir: s.dir})
		if s.stopped >= 0 {
			g.thrown.Strike(k, s.at)
		}
	}
	for _, s := range v.spots {
		name := spotAbility(s)
		if name == "" || !impact.HasAbility(name) {
			continue
		}
		// The spot's own radius and life, as the server placed it.
		g.thrown.Track(impact.AbilityKey{Ability: name, ID: s.id}, impact.Anchor{At: s.at, Radius: s.radius, Age: s.age, Life: s.life})
	}
	g.thrown.Sweep()
}

// warmAbilities runs the ability effects for the last seconds of server
// time, a frame at a time, so a picture taken now shows a trail already
// laid (-skill-fx).
func (g *game) warmAbilities(seconds float64) {
	const dt = 1.0 / 60
	now := g.sclock.server(g.now())
	for t := -seconds; t < 0; t += dt {
		g.trackAbilities(g.volleyAt(now + t))
		g.thrown.Pass(dt)
	}
}
