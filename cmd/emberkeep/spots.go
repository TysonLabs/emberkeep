package main

import (
	"cmp"
	"math"
	"slices"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/impact"
	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/footing"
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
	featherInk = rl.NewColor(0xFF, 0xF4, 0xDC, 255) // cream, #FFF4DC
)

// boltLinger is how long a fire bolt that stopped is still told of, in
// seconds, so its soft pop (#342, abilities.json) plays where it hit.
const boltLinger = 0.35

// flight is a shot as the game knows it.
type flight struct {
	shot  proto.Shot
	ended bool
	end   [3]float64
	endAt float64 // the server's time it stopped, worked out from where
	// stuck says it stays in a creature, in, or where it stopped, and home
	// that it flies back to who threw it (parts.go, #480): then end is
	// where it is, at endAt.
	stuck, home bool
	in          int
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
	if f.shot.Family == progress.FireStaff || lookAt(f.shot.Family) != nil {
		return boltLinger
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
	// An acorn that a skill turned is this shot, and not a batted one too.
	for _, t := range g.things {
		if b := t.beast; b != nil && b.home.at == e.At && b.home.from == e.From {
			b.home = batted{}
		}
	}
}

// learnShotEnded keeps where a shot stopped.
func (g *game) learnShotEnded(e proto.ShotEnded) {
	if f := g.flights[e.ID]; f != nil && (f.stuck || f.home) {
		delete(g.flights, e.ID) // its time in the enemy is up (#480)
	} else if f != nil && finite3(e.Pos) {
		f.ended, f.end = true, e.Pos
		f.endAt = f.shot.At + dist(f.shot.From, e.Pos)/f.shot.Speed
	}
}

// learnSpot keeps a placed circle the server tells of.
func (g *game) learnSpot(e proto.Spot) {
	circle := e.Length == 0 && spotSound(e)
	strip := e.Radius == 0 && e.Length > 0 && e.Length < 64 && e.Width > 0 && e.Width < 64 && finite(e.Yaw) // #371
	if finite3(e.At) && (circle || strip) && finite(e.From) && finite(e.Until) && e.Until > e.From {
		if l := lookAt(e.Family); l != nil && l.faces {
			g.facesFrom(&e)
		}
		g.spots = append(g.spots, e)
		g.hearsRing(e) // a mix's (#469)
	}
}

// learnMended shows the player's own healing as +n (in good) by the health bar
// (#168 item 2), and keeps the health the server says.
func (g *game) learnMended(e proto.Mended) {
	g.showMended(e)
	if e.Who != me || e.Heal <= 0 {
		return
	}
	g.vitals.health = max(0, min(e.Health, max(g.vitals.most, e.Health)))
	g.vitals.loss.mend(g.vitals.health)
	g.vitals.marks = append(g.vitals.marks, mark{harm: e.Heal, heal: true, side: nextSide(g.vitals.marks)})
}

// volley is what the scene draws of the shots and spots at a server time.
// Those over are forgotten. more are the other ability effects to show
// (the boss's weak glow and spark, a full draw's glint): they come from
// what is drawn, not from the server's shots.
type volley struct {
	shots []shotLook
	spots []spotLook
	more  []tracked
	// danger says an enemy's warning shows: nothing of a keeper's may hide it.
	danger bool
	parts  partsLook // the shared skill parts' own shapes (partsdraw.go, #480)
}

// tracked is one ability effect to show, and where.
type tracked struct {
	key impact.AbilityKey
	at  impact.Anchor
}

type shotLook struct {
	at, dir [3]float64
	family  progress.Type
	gone    float64 // how far it has flown, in blocks, for its trail
	power   bool    // an arrow drawn further than a tap (#606): its trail is thicker
	stopped float64 // seconds since it stopped where it hit; below 0 still flying
	width   float64 // how wide it is, in blocks: a Hearth-Mend's crescent (#343)
	id      int     // the server's number, for its embers' flicker
	skill   int     // the skill's place in the weapon (#371 S5: its own look)
	stuck   bool    // it stays where it is: no effect of flight (#480)
	home    bool    // it flies back to who threw it
	mends   bool    // it heals the friend it meets (#480)
	mix     string  // the mix it is of (#484, mixes.go), or ""
	twist   string  // its Twist's id, and little one of its small ones (twistlook_ember.go)
	little  bool
	look    string // the Twist it is drawn as, by its id (#481)
	friend  bool   // another keeper shot it: fainter (#479)
	low     bool   // -effects low or off: fewer of a mix's small pieces
	level   int    // the level of the weapon that shot it; 0 not known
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
	family progress.Type
	skill  int
	life   float64
	id     int
	patch  bool // a Sticky Rain's patch: no arrows
	// length, width and yaw are a strip's (#371: Flame Line): a
	// rectangle from at, length along yaw and width across, in place of
	// the circle. A circle has length 0.
	length, width, yaw float64
	// arc is half the width of a raised shield's half-circle, in radians
	// round yaw (#371 S3); 0 for a whole circle. ward is a ward's circle
	// at a keeper's feet: no plus in it.
	arc  float64
	ward bool
	// ability is the effect it plays in abilities.json, when it is not
	// worked out from its family and skill (#371 S5: a circle round the
	// body, a raised shield, a ward, a dash, a hold, Meteor's fall).
	// fxOnly says it is an effect alone: no shape is drawn.
	ability string
	fxOnly  bool
	// The shared parts' (#480, partsdraw.go): the form when it is a ring
	// or a triangle, with its safe middle and its other points; how thick
	// a wave is; and a parry, a fan that stops thrown shots.
	form   int
	inner  float64
	points [2][3]float64
	thick  float64
	parry  bool
	tall   float64   // how tall the creature is that a mix's goes with (#469: Tucked In), or 0
	mix    string    // the mix it is of (#484, mixes.go), or ""
	tw     twistSeen // its Twist (twistlook_ember.go)
	// look is the Twist it is drawn as, by its id (#481, steeldraw.go),
	// and still says that nothing moves (reduced motion).
	// own says that it is seen from inside, through its keeper's own eyes.
	look       string
	still, own bool
	low        bool // the effects quality is Low or Off: fewer small shapes
	// friend says another keeper made it: its effect is fainter (#479).
	// faint says its fill is too, and its line stays whole; a friend's
	// mending near the player keeps its fill. level is the weapon's, 0
	// when it is not known.
	friend, faint bool
	level         int
	// timed says it is told of from its blow's start, since seconds after
	// it, and hits hitAt seconds after it: its effect plays its four beats.
	timed        bool
	since, hitAt float64
	on           *footing.Patch // the ground it lies on, or nil for flat ground (onground.go)
	// tip is where the keeper's weapon ends now, when tipped.
	tip    [3]float64
	tipped bool
}

// blowSpot is a short-lived shape attached to a blow rather than a
// placed server Spot. A following shape stays under its keeper until its
// hit; a cancelled blow removes all of its shapes.
type blowSpot struct {
	look        spotLook
	who         int
	seed        uint32
	from, until float64
	follow      bool
	// ride keeps it under its keeper, the way they face, to its end, not
	// only until its hit: a dash's effect (#371 S5).
	ride bool
	// timed says its effect is told of from began, the blow's start,
	// hitting hitAt seconds after it (#479). Its shape shows from from.
	timed        bool
	began, hitAt float64
}

// volleyNow gives the shots and spots to draw now, and the aimed spot's
// preview, and tells the ability effects where each is.
func (g *game) volleyNow(more []tracked) volley {
	out := g.volleyAt(g.sclock.server(g.now()))
	out.more = more
	g.trackAbilities(out)
	g.secondSlams(g.sclock.server(g.now()))
	return out
}

// volleyAt gives the shots and spots at a server time.
func (g *game) volleyAt(now float64) volley {
	var out volley
	for id, f := range g.flights {
		if at, dir, ok := g.turnedShot(f, now); ok { // #480
			if !g.homeHid(f) {
				out.shots = append(out.shots, shotLook{at: at, dir: dir, family: f.shot.Family, stopped: -1, id: id, width: shotWide(f.shot), skill: f.shot.Skill, stuck: f.stuck, home: f.home, mix: f.shot.Mix, look: twistID(f.shot.Family, f.shot.Twist),
					friend: g.mixFaint(f.shot.Mix, f.shot.Who, f.shot.At), level: g.weaponLevel(f.shot.Who, f.shot.Family)})
			}
			continue
		}
		at, ok := f.at(now)
		if !ok {
			delete(g.flights, id)
			continue
		}
		gone := math.Min(dist(f.shot.From, at), f.shot.Range)
		out.shots = append(out.shots, shotLook{at: at, dir: f.shot.Dir, family: f.shot.Family, gone: gone, power: powerShot(f.shot),
			stopped: f.stoppedFor(now), id: f.shot.ID, width: shotWide(f.shot), skill: f.shot.Skill, mends: f.shot.Mends,
			twist: emberTwistID(f.shot.Family, f.shot.Twist), little: f.shot.Speed < littleSpeed, look: twistID(f.shot.Family, f.shot.Twist), mix: f.shot.Mix,
			friend: g.mixFaint(f.shot.Mix, f.shot.Who, f.shot.At), level: g.weaponLevel(f.shot.Who, f.shot.Family)})
	}
	keepBlows := g.blowSpots[:0]
	for _, s := range g.blowSpots {
		if now > s.until {
			continue
		}
		if s.follow && (now <= s.from || s.ride) {
			if s.who == me {
				s.look.at = g.player.Pos
				if s.ride {
					s.look.yaw = g.turned
				}
			} else if o := g.others[s.who]; o != nil {
				s.look.at = o.pos
				if s.ride {
					s.look.at, s.look.yaw = o.shown, o.turned
				}
			}
		}
		keepBlows = append(keepBlows, s)
		if now >= s.from || s.timed {
			look := s.look
			look.fxOnly = look.fxOnly || now < s.from
			look.timed, look.since, look.hitAt = s.timed, now-s.began, s.hitAt
			look.faint = look.friend
			if s.timed && s.ride {
				look.tip, look.tipped = g.tips[s.who]
			}
			look.age, look.life = now-s.from, s.until-s.from
			out.spots = append(out.spots, look)
		}
	}
	g.blowSpots = keepBlows
	keep := g.spots[:0]
	for _, s := range g.spots {
		if now <= s.Until {
			keep = append(keep, s)
			if now >= s.From {
				out.spots = append(out.spots, g.partForm(s, spotLook{at: s.At, radius: s.Radius, heal: s.Heal, age: now - s.From,
					family: s.Family, skill: s.Skill, life: s.Until - s.From, id: s.ID, patch: s.Patch,
					length: s.Length, width: s.Width, yaw: s.Yaw, tw: g.twistOf(s), look: spotTwist(s), mix: s.Mix,
					friend: g.faint(s.Who) && s.Skill != giantSkill, faint: s.Skill != giantSkill && g.mixFaint(s.Mix, s.Who, s.From) && !(s.Heal && g.nearMend(s.At, s.Radius)), level: g.weaponLevel(s.Who, s.Family)}, now))
			}
		}
	}
	g.spots = keep
	g.partsOver(now)
	out.parts = g.partsAt(now)
	out.spots = append(out.spots, g.statesAt(now)...) // raised shields and wards (#371 S3)
	out.spots = append(out.spots, g.embersAt(now)...)
	out.spots = append(out.spots, g.pinsAt(now)...) // Snare Arrow's holds (#371 S5)
	if s, n := g.fight.Aimed(); s != nil && (s.Spot == nil || s.Spot.Fan != nil) && g.mode == fighting && !g.flying {
		out.spots = append(out.spots, g.aimedParts(s, n)...) // #480
	} else if s != nil && s.Spot != nil && g.mode == fighting && !g.flying {
		// The circle the server will place: the weapon has the Twists (#477).
		if st := s.Spot.Strip; st != nil {
			// A strip runs from the feet the way the blow will face (#371).
			out.spots = append(out.spots, spotLook{at: g.player.Pos, length: st.Length, width: st.Width, yaw: g.aimYaw(), aimed: true})
			out.spots = append(out.spots, aimedEnd(s, g.player.Pos, g.aimYaw())...)
		} else {
			out.spots = append(out.spots, spotLook{at: g.spotAt(s.Spot.Range), radius: s.Spot.Radius, heal: s.Spot.Friendly(), aimed: true})
		}
	}
	for i := range out.spots {
		out.spots[i].still, out.spots[i].low = g.settings.ReducedMotion, impact.CurrentQuality() != impact.High
		out.spots[i].on = g.underSpot(out.spots[i]) // #506
	}
	for i := range out.shots {
		out.shots[i].low = impact.CurrentQuality() != impact.High
	}
	out.danger = g.danger() != nil
	return out
}

// drawVolley draws the shots and spots: the circles and the arrows. Every
// effect of light on them comes from abilities.json (#355), drawn with
// the other ability effects (impact.DrawAbilities). The window's 3D mode
// must be on.
//
// The shapes on the ground and all that is see-through write no depth: a
// creature's telegraph lies a little lower and is drawn later, and was
// hidden under a friend's circle (#480: danger on top).
func drawVolley(sh volley) {
	dangerShows = sh.danger
	drawRaised(sh.parts)
	rl.DrawRenderBatchActive()
	rl.DisableDepthMask()
	mixed := 0
	for _, s := range sh.spots {
		if !s.fxOnly {
			asWhose(s.faint, func() { lying(s, func() { drawSpot(underMix(s)) }) })
		}
		if s.mix == ringsOn {
			asWhose(s.faint, func() { lying(s, func() { drawRingsOn(s) }) }) // no mix yet (#469)
		} else if s.mix != "" && (!s.faint || mixed < mixesFull) { // #484
			if s.faint {
				mixed++
			}
			asWhose(s.faint, func() { lying(s, func() { drawMixSpot(s) }) })
		}
	}
	drawAuras(sh.parts)
	rl.DrawRenderBatchActive()
	rl.EnableDepthMask()
	for _, s := range sh.shots {
		asWhose(s.friend && s.look != "boomerangs", func() { drawShot(s) }) // a thing, as an arrow is, and no light
		asWhose(s.friend, func() { drawMixShot(s) })                        // #484
	}
	drawStraws(sh.parts.straws)
	for _, m := range sh.parts.minds {
		drawMind(m, sh.parts.right, sh.parts.now)
	}
}

// spotLift is how far above the ground a circle is drawn, over the
// ground's own faces.
const spotLift = 0.06

// spotTwist gives the Twist a Spot is drawn as (#481): none for one of a
// mix, whose look is its own (#484).
func spotTwist(s proto.Spot) string {
	if s.Mix != "" {
		return ""
	}
	return twistID(s.Family, s.Twist)
}

func drawSpot(s spotLook) {
	if l := lookAt(s.family); l != nil && l.drawSpot != nil && l.drawSpot(s) {
		return // a later weapon's own (#469)
	}
	if drawEmberSpot(s) {
		return // a Twist's own shape (#482)
	}
	if drawTwistSpot(s) {
		return // #481
	}
	if drawPartSpot(s) {
		return // a wave, a ring, a triangle (#480)
	}
	if s.length > 0 {
		drawStrip(s)
		return
	}
	centre := rl.NewVector3(float32(s.at[0]), float32(s.at[1]+spotLift), float32(s.at[2]))
	r := float32(s.radius)
	edge, fill := spotColours(s)
	// The fill: a flat fan of triangles, both ways up. A raised shield's
	// is the part of the circle within arc of yaw (#371 S3).
	const sides = 48
	start, turn := 0.0, 2*math.Pi
	if s.arc > 0 {
		start, turn = s.yaw-s.arc, 2*s.arc
	}
	var rim [sides]rl.Vector3
	for i := range rim {
		sin, cos := math.Sincos(turn * float64(i) / sides)
		rim[i] = rl.NewVector3(centre.X+r*float32(cos), centre.Y, centre.Z+r*float32(sin))
	}
	filled := s.arc == 0 && layFlat(fill, rim[:]...) // whole, on uneven ground
	for i := 0; i < sides; i++ {
		a0, a1 := start+turn*float64(i)/sides, start+turn*float64(i+1)/sides
		p0 := rl.NewVector3(centre.X+r*float32(math.Cos(a0)), centre.Y, centre.Z+r*float32(math.Sin(a0)))
		p1 := rl.NewVector3(centre.X+r*float32(math.Cos(a1)), centre.Y, centre.Z+r*float32(math.Sin(a1)))
		if !filled {
			tri(centre, p1, p0, fill)
		}
		// The edge: solid gold, or dashed sky for healing.
		if !s.heal || i%2 == 0 {
			drawBand(centre, r-0.06, r+0.06, a0, a1, edge)
		}
	}
	if s.heal && !s.ward {
		// The plus in the middle.
		w, l := float32(0.12), float32(0.45)
		rl.DrawCube(rl.NewVector3(centre.X, centre.Y+0.01, centre.Z), l*2, 0.02, w*2, edge)
		rl.DrawCube(rl.NewVector3(centre.X, centre.Y+0.01, centre.Z), w*2, 0.02, l*2, edge)
	}
}

// drawStrip draws a strip (#371): its fill and a gold edge, flat on the
// ground from its near end.
func drawStrip(s spotLook) {
	edge, fill := spotColours(s)
	sin, cos := math.Sincos(s.yaw)
	y := float32(s.at[1] + spotLift)
	corner := func(forward, right float64) rl.Vector3 {
		return rl.NewVector3(float32(s.at[0]+forward*cos-right*sin), y, float32(s.at[2]+forward*sin+right*cos))
	}
	half := s.width / 2
	a, b, c, d := corner(0, -half), corner(s.length, -half), corner(s.length, half), corner(0, half)
	if !layFlat(fill, a, b, c, d) {
		tri(a, b, c, fill)
		tri(a, c, d, fill)
	}
	// The edge: a thin bar along each side.
	for _, side := range [][2]rl.Vector3{{a, b}, {b, c}, {c, d}, {d, a}} {
		from, to := side[0], side[1]
		from.Y, to.Y = y+0.005, y+0.005
		bar(from, to, 0.06, 0.06, 4, edge)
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
	if s.faint {
		// A friend's: its line stays, its fill nearly goes (#479).
		fill.A = uint8(float64(fill.A) * impact.TunedBeats().Friend.FillShare)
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
	if layFlat(col, i0, i1, o1, o0) {
		return
	}
	for _, t := range [][3]rl.Vector3{{i0, o1, o0}, {i0, i1, o1}} {
		rl.DrawTriangle3D(t[0], t[1], t[2], col)
		rl.DrawTriangle3D(t[0], t[2], t[1], col)
	}
}

// drawShot draws an arrow: its shaft, its tip and its feathers. A fire
// bolt and a Hearth-Mend are all light, from abilities.json.
func drawShot(s shotLook) {
	if l := lookAt(s.family); l != nil && l.drawShot != nil && l.drawShot(s) {
		return // a later weapon's own (#469)
	}
	drawEmberShot(s)
	if s.family == progress.EmberCenser && s.skill == 0 {
		drawMendOrb(s) // #606
		return
	}
	if s.mends || s.stuck || shotAbility(s.family, s.skill) == "" {
		drawPlainShot(s) // #480
		return
	}
	if s.family != progress.Bow || drawTwistShot(s) {
		return
	}
	tip := rl.NewVector3(float32(s.at[0]), float32(s.at[1]), float32(s.at[2]))
	back := alongV(tip, s.dir, -1.1)
	rl.DrawCylinderEx(back, tip, 0.05, 0.05, 6, arrowWood)
	rl.DrawSphere(tip, 0.08, arrowTip)
	// Two small cream feathers, crossed, just in front of its back.
	side := [3]float64{-s.dir[2], 0, s.dir[0]}
	if l := math.Hypot(side[0], side[2]); l > 1e-6 {
		side[0], side[2] = side[0]/l, side[2]/l
	} else {
		side = [3]float64{1, 0, 0}
	}
	mid := alongV(back, s.dir, 0.12)
	for _, d := range [][3]float64{side, {0, 1, 0}} {
		rl.DrawCylinderEx(alongV(mid, d, 0.11), alongV(mid, d, -0.11), 0.025, 0.025, 4, featherInk)
	}
}

// alongV gives a point d blocks along a direction from a point.
func alongV(from rl.Vector3, dir [3]float64, d float64) rl.Vector3 {
	return rl.NewVector3(from.X+float32(dir[0]*d), from.Y+float32(dir[1]*d), from.Z+float32(dir[2]*d))
}

// waveWide gives how wide a family's basic shot is, in blocks: an Ember
// Wave's crescent spreads across it (#343).
func waveWide(f progress.Type) float64 {
	if w := combat.Of(f); w != nil && w.Basic.Shot != nil {
		return w.Basic.Shot.Width
	}
	return 1
}

// The abilities whose effects come from data/effects/abilities.json
// (#353), by the name the file gives them.
const (
	arrow         = "arrow"
	powerArrow    = "power_shot"
	rainOfArrows  = "rain_of_arrows"
	fireBolt      = "fire_bolt"
	burningGround = "burning_ground"
	hearthMend    = "hearth_mend"
	ringOfEmbers  = "ring_of_embers"
	weakGlow      = "weak_glow"
	doubleSpark   = "double_spark"
	bowDraw       = "bow_draw"
)

// spotAbility gives the ability a placed circle's effect is, in
// abilities.json, or "" for none: an aimed preview and a Sticky Rain
// patch have none. A skill of #371 plays its own (S5): a burst's patch
// its burst, a circle or a strip its own fire, smoke or glow; one it
// names itself (round the body, a shield, a ward, a dash, a hold, a fall)
// that.
func spotAbility(s spotLook) string {
	look := lookOf(s.family, s.skill)
	if name, own := twistAbility(s); own && !s.aimed {
		return name
	}
	switch {
	case s.ability != "":
		return s.ability
	case s.aimed, s.mix != "": // a mix's look is its own (#484)
		return ""
	case s.patch:
		return look.burst
	case s.look == "downpour":
		return "" // its arrows hang (#481)
	case look.spot != "":
		return look.spot
	case s.family == progress.Bow && s.skill == 1:
		return rainOfArrows
	case s.family == progress.FireStaff && !s.heal:
		return burningGround
	case s.family == progress.EmberCenser && s.heal:
		return ringOfEmbers
	}
	if l := lookAt(s.family); l != nil {
		return l.spot
	}
	return ""
}

// shotAbility gives the ability a shot's effect is, in abilities.json: a
// skill's own (#371 S5), or its family's.
func shotAbility(f progress.Type, skill int) string {
	if name := lookOf(f, skill).shot; name != "" {
		return name
	}
	switch f {
	case progress.Bow:
		return arrow
	case progress.FireStaff:
		return fireBolt
	case progress.EmberCenser:
		return hearthMend
	}
	if l := lookAt(f); l != nil {
		return l.shot
	}
	return ""
}

// powerShot says whether a shot is a power shot (#606): an arrow of the Bow's
// basic attack that flies faster than a tap's, which only a draw gives
// (combat.Drawn).
func powerShot(e proto.Shot) bool {
	b := &combat.Of(progress.Bow).Basic
	return e.Family == progress.Bow && e.Skill == 0 && b.Draw != nil && e.Speed > b.Shot.Speed*b.Draw.TapSpeed+1e-6
}

// trackAbilities tells the ability effects where each shot is now, and
// which hit; those no longer shown end (#353). Every game is told of the
// same shots by the server, so every keeper sees the same effect.
func (g *game) trackAbilities(v volley) {
	g.tellGround()
	// volleyAt builds shots from a map. Put once emitters in the same
	// order on every client, so a shared cap keeps the same runs' motes.
	slices.SortFunc(v.shots, func(a, b shotLook) int { return cmp.Compare(a.id, b.id) })
	for _, s := range v.shots {
		name := shotAbility(s.family, s.skill)
		if s.power {
			name = powerArrow
		}
		if s.stuck || s.mends && s.family != progress.EmberCenser || name == "" || !impact.HasAbility(name) {
			continue
		}
		k := impact.AbilityKey{Ability: name, ID: s.id}
		g.thrown.Track(k, impact.Anchor{At: s.at, Dir: s.dir, Width: s.width, Level: s.level, Friend: s.friend})
		if s.stopped >= 0 {
			g.thrown.Strike(k, s.at)
		}
	}
	for _, s := range v.spots {
		name := spotAbility(s)
		if name == "" || !impact.HasAbility(name) {
			continue
		}
		if name == meteorFall {
			// Meteor's falling star, over its cast (#371 S5): a shot
			// falling from the sky to the circle's middle as the cast
			// bar fills.
			u := 1.0
			if s.life > 0 {
				u = s.age / s.life
			}
			a := fallAnchor(s.at, u)
			a.Level, a.Friend = s.level, s.friend
			g.thrown.Track(impact.AbilityKey{Ability: name, ID: s.id}, a)
			continue
		}
		if s.length > 0 {
			// A strip's fire is circles along it (#371: Flame Line), each
			// its own key, kept apart from the server's numbers by being
			// below 0.
			n := int(math.Ceil(s.length / s.width))
			sin, cos := math.Sincos(s.yaw)
			for i := range n {
				along := (float64(i) + 0.5) * s.length / float64(n)
				at := [3]float64{s.at[0] + along*cos, s.at[1], s.at[2] + along*sin}
				g.thrown.Track(impact.AbilityKey{Ability: name, ID: -(s.id*32 + i + 1)}, impact.Anchor{At: at, Radius: s.width / 2, Age: s.age, Life: s.life, Level: s.level, Friend: s.friend})
			}
			continue
		}
		// The spot's own radius and life, as the server placed it. One
		// that faces (a raised shield's arc, a dash) faces its way, and
		// its shield hand is near (#371 S5).
		sin, cos := math.Sincos(s.yaw)
		hand := handNear(s.at, s.yaw)
		if s.tipped {
			hand = s.tip // a gather is at the weapon itself (#479)
		}
		g.thrown.Track(impact.AbilityKey{Ability: name, ID: s.id}, impact.Anchor{At: s.at, Radius: s.radius, Age: s.age, Life: s.life,
			Dir: [3]float64{cos, 0, sin}, Tip: hand, Hand: hand, Sockets: s.ability != "",
			Level: s.level, Friend: s.friend, Timed: s.timed, Since: s.since, HitAt: s.hitAt})
	}
	for _, t := range v.more {
		if impact.HasAbility(t.key.Ability) {
			g.thrown.Track(t.key, t.at)
		}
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
