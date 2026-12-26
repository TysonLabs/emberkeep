package main

import (
	"math"
	"math/rand/v2"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/figure"
	"github.com/TysonLabs/emberkeep/internal/creature"
	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The Acorn Slinger's two tricks as the game shows them: the giant acorn
// that he heaves, that lies there with its fuse burning, and that goes home
// when a keeper hits it; and the hollow log with its rocket. They follow the
// attack's own times (creature.AcornBomb, AcornBazooka). Nothing here hurts.

// trickThing is one of his things for a frame.
type trickThing struct {
	log  bool
	at   [3]float64
	by   turnedBy
	size float64
}

// trickBit is a loose bit: shell, dust, smoke or a spark.
type trickBit struct {
	at, v        [3]float64
	size, life   float64
	ink          rl.Color
	floats, glow bool
	nut          bool // an acorn, with its cap
	floor        float64
}

// trickFlash is the light of a burst.
type trickFlash struct {
	at        [3]float64
	age, wide float64
}

const (
	mostTrickBits = 700
	rocketHigh    = 1.32 // how high the rocket leaves the log
	bombLies      = 0.36 // how high its middle is as the acorn lies there
)

type trickKey struct{ ms, a, b, c, d float64 }

// carriedAcorn says where the giant acorn is until he throws it: how far
// ahead of the middle between his paws, how far up, and how big.
var carriedAcorn = []trickKey{
	{440, -0.25, -0.05, 0, 0}, {560, -0.15, 0, 0.35, 0}, {680, 0.05, 0.05, 1.12, 0}, {760, 0.08, 0.04, 1, 0},
	{820, 0.08, 0.06, 1, 0}, {930, 0.3, 0.3, 1, 0}, {1040, 0, 0.66, 1, 0}, {1540, -0.08, 0.6, 1, 0}, {1650, 0.12, 0.35, 1, 0},
}

// logPlaces says where the log is: how far ahead of his feet and above them
// its middle is, how far it is tipped up, in degrees, and how big.
var logPlaces = []trickKey{
	{150, -0.7, 0.7, 60, 0}, {230, -0.4, 1.5, 120, 0.9}, {340, 0.78, 0.7, 90, 1}, {390, 0.78, 0.76, 90, 1}, {440, 0.78, 0.7, 90, 1},
	{820, 0.78, 0.7, 90, 1}, {920, 0.6, 1.35, 50, 1}, {1020, 0.15, 1.72, 6, 1}, {1140, 0.15, 1.24, 0, 1}, {1640, 0.15, 1.24, 0, 1},
	{1700, 0, 1.5, 14, 1}, {1800, 0.1, 1.5, 40, 1}, {2010, 0.5, 0.5, 14, 1}, {2100, 0.62, 0.26, 0, 1}, {2700, 0.62, 0.26, 0, 1}, {2860, 0.62, 0.2, 0, 0},
}

// placeAt gives the values between two of a list at a time, if it is in it.
func placeAt(list []trickKey, ms float64) (trickKey, bool) {
	for i := 1; i < len(list); i++ {
		p, q := list[i-1], list[i]
		if ms < p.ms || ms >= q.ms {
			continue
		}
		s := (ms - p.ms) / (q.ms - p.ms)
		mix := func(a, b float64) float64 { return a + (b-a)*s }
		return trickKey{ms, mix(p.a, q.a), mix(p.b, q.b), mix(p.c, q.c), mix(p.d, q.d)}, true
	}
	return trickKey{}, false
}

// trickNow adds what a slinger has out at now, in server seconds, of a frame
// dt long. f is his body as it is drawn.
func (g *game) trickNow(b *beast, f *figure.Figure, now, dt float64) {
	if b.home.big {
		g.bombHome(b, now, dt)
	}
	w := b.wind
	if w == nil || w.ended || b.fading {
		return
	}
	since := now - w.start
	switch w.attack.ID {
	case proto.AcornBomb:
		g.bombNow(w, f, since, dt)
	case proto.AcornBazooka:
		g.bazookaNow(w, f, since, dt)
	}
}

// bombNow is the giant acorn from the satchel to its burst.
func (g *game) bombNow(w *attacking, f *figure.Figure, since, dt float64) {
	a := w.attack
	l, _ := f.Where("hand_l")
	r, ok := f.Where("hand_r")
	if !ok {
		return
	}
	sin, cos := math.Sincos(w.facing)
	head := w.facing * 180 / math.Pi
	mid := [3]float64{(l[0] + r[0]) / 2, (l[1] + r[1]) / 2, (l[2] + r[2]) / 2}
	lies := [3]float64{w.ground[0], w.ground[1] + bombLies, w.ground[2]}
	switch {
	case since < a.Throw:
		if k, ok := placeAt(carriedAcorn, since*1000); ok {
			g.trick(trickThing{at: [3]float64{mid[0] + k.a*cos, mid[1] + k.b, mid[2] + k.a*sin}, by: turnedBy{head: head}, size: k.c})
		}
	case since < a.Lands:
		s := (since - a.Throw) / (a.Lands - a.Throw)
		from := [3]float64{w.from[0] + cos, w.from[1] + 1.75, w.from[2] + sin}
		at := trickWay(from, lies, s)
		at[1] += 4 * 1.7 * s * (1 - s)
		g.trick(trickThing{at: at, by: turnedBy{head: head, spin: s * 360}, size: 1})
		g.trickSparks(at, 90, dt)
	case since < a.WindUp:
		s := (since - a.Lands) / (a.WindUp - a.Lands)
		at := lies
		if !g.settings.ReducedMotion {
			at[1] += math.Abs(math.Sin(s*math.Pi*5)) * 0.14 * math.Exp(-4*s)
		}
		swell := 1 + 0.05*math.Sin(s*s*60) + 0.22*s*s
		g.trick(trickThing{at: at, by: turnedBy{head: head}, size: swell})
		at[1] += 0.62 * swell
		g.trickSparks(at, 90+260*s, dt)
	case !w.burst:
		w.burst = true
		if since < a.WindUp+0.5 { // else this game came late
			g.trickBang(lies, a.Radius)
		}
	}
}

// bazookaNow is the log, and the acorn that leaves it.
func (g *game) bazookaNow(w *attacking, f *figure.Figure, since, dt float64) {
	a := w.attack
	sin, cos := math.Sincos(w.facing)
	head := w.facing * 180 / math.Pi
	feet := [3]float64{float64(f.X), float64(f.Y), float64(f.Z)}
	ahead := func(from [3]float64, d, up float64) [3]float64 {
		return [3]float64{from[0] + d*cos, from[1] + up, from[2] + d*sin}
	}
	if k, ok := placeAt(logPlaces, since*1000); ok {
		at := ahead(feet, k.a, k.b)
		g.trick(trickThing{log: true, at: at, by: turnedBy{head: head, spin: -k.c}, size: 0.86 * k.d})
		if since > 1.9 && since < 2.6 && rand.Float64() < 20*dt {
			g.trickPuff(ahead(at, 0.8, 0.1), [3]float64{0, 0.7, 0}, 0.12)
		}
	}
	if hand, ok := f.Where("hand_r"); ok && since > 0.43 && since < 0.66 {
		g.trick(trickThing{at: [3]float64{hand[0], hand[1] + 0.05, hand[2]}, by: turnedBy{head: head}, size: 0.42})
	}
	fly := since - a.WindUp
	if fly < 0 || w.burst {
		return
	}
	mouth := ahead(w.from, 0.9, rocketHigh)
	if !w.fired {
		w.fired = true
		if fly < 0.3 {
			for range 26 {
				t, v := rand.Float64()*2*math.Pi, 1+3*rand.Float64()
				g.trickPuff(mouth, [3]float64{v*math.Cos(t) + 4*cos, v * 0.5, v*math.Sin(t) + 4*sin}, 0.09+0.13*rand.Float64())
				g.trickPuff(ahead(w.from, -0.6, rocketHigh), [3]float64{v*math.Cos(t)*0.6 - 7*cos, v * 0.4, v*math.Sin(t)*0.6 - 7*sin}, 0.09+0.13*rand.Float64())
			}
			g.trickFlashes = append(g.trickFlashes, trickFlash{at: mouth, wide: 0.7})
		}
	}
	far := 1 + fly*a.Speed
	at := ahead(w.from, far, rocketHigh-0.3*math.Min(1, far/a.Length))
	if far >= a.Length || g.rocketMeets(w, far) {
		w.burst = true
		if fly < a.Length/a.Speed+0.3 {
			g.trickBang(at, 1.1)
		}
		return
	}
	g.trick(trickThing{at: at, by: turnedBy{head: head, spin: 90}, size: 0.55})
	for n := range 6 {
		if q := ahead(w.from, far-0.4-float64(n)*0.16, at[1]-w.from[1]); dt > 0 {
			g.trickPuff(q, [3]float64{0, 0.3 + 0.4*rand.Float64(), 0}, 0.07+0.09*rand.Float64())
		}
	}
	g.trickSparks(ahead(at, -0.5, 0), 120, dt)
}

// rocketMeets says whether a keeper stands where the rocket is, so far along
// its strip: anywhere across it, as the server has it.
func (g *game) rocketMeets(w *attacking, far float64) bool {
	sin, cos := math.Sincos(w.facing)
	near := func(p [3]float64) bool {
		x, z := p[0]-w.from[0], p[2]-w.from[2]
		along, side := x*cos+z*sin, z*cos-x*sin
		return along > far-1.2 && along < far+0.3 && math.Abs(side) < w.attack.Width/2+physics.HalfWidth && math.Abs(p[1]-w.from[1]) < 2
	}
	if near(g.player.Pos) {
		return true
	}
	for _, o := range g.others {
		if near(o.shown) {
			return true
		}
	}
	return false
}

// bombHome is the giant acorn on its way back to him, wherever he runs.
func (g *game) bombHome(b *beast, now, dt float64) {
	h := &b.home
	to := [3]float64{b.shown[0], b.shown[1] + 1, b.shown[2]}
	long := creature.BombHome(math.Hypot(h.from[0]-h.to[0], h.from[2]-h.to[2]))
	switch s := (now - h.at) / long; {
	case s < 0:
	case s < 1:
		at := trickWay(h.from, to, s)
		at[1] += 4 * 0.8 * s * (1 - s)
		g.trick(trickThing{at: at, by: turnedBy{head: b.turned * 180 / math.Pi, spin: -s * 540}, size: 1})
		g.trickSparks(at, 200, dt)
	default:
		if s < 2 {
			g.trickBang(to, creature.BombBlast)
		}
		*h = batted{}
	}
}

func trickWay(p, q [3]float64, s float64) [3]float64 {
	for i := range p {
		p[i] += (q[i] - p[i]) * s
	}
	return p
}

func (g *game) trick(t trickThing) {
	if t.size > 0.02 {
		g.trickThings = append(g.trickThings, t)
	}
}

func (g *game) trickBit(b trickBit) {
	if len(g.trickBits) < mostTrickBits {
		g.trickBits = append(g.trickBits, b)
	}
}

func (g *game) trickPuff(at, v [3]float64, size float64) {
	k := uint8(196 + rand.IntN(50))
	g.trickBit(trickBit{at: at, v: v, size: size, life: 0.35 + 0.5*rand.Float64(), ink: rl.NewColor(k, k-6, k-18, 255), floats: true})
}

// trickSparks throws up so many sparks a second from a fuse.
func (g *game) trickSparks(at [3]float64, perSecond, dt float64) {
	for n := perSecond * dt; n > 0; n-- {
		if n < 1 && rand.Float64() > n {
			return
		}
		g.trickBit(trickBit{at: at, v: [3]float64{rand.NormFloat64() * 0.9, 1 + 1.6*rand.Float64(), rand.NormFloat64() * 0.9}, size: 0.05,
			life: 0.12 + 0.2*rand.Float64(), ink: rl.NewColor(255, uint8(180+rand.IntN(70)), 90, 255), floor: at[1] - 3})
	}
}

// spill throws acorns out of his satchel as he is hit, and all that is in it
// with the last blow.
func (g *game) spill(at [3]float64, last bool) {
	n := 2 + rand.IntN(2)
	if last {
		n = 11
	}
	if g.settings.ReducedMotion {
		n = (n + 1) / 2
	}
	for range n {
		w, v := rand.Float64()*2*math.Pi, 1+2*rand.Float64()
		g.trickBit(trickBit{at: [3]float64{at[0], at[1] + 0.7, at[2]}, v: [3]float64{v * math.Cos(w), 2.5 + 2.5*rand.Float64(), v * math.Sin(w)},
			size: 0.13, life: 1.6 + 1.2*rand.Float64(), ink: rl.NewColor(196, 122, 44, 255), nut: true, floor: at[1]})
	}
}

// trickBang bursts an acorn: shell and cap all over, a ring of dust as wide
// as it hurts, smoke that rises, and a flash.
func (g *game) trickBang(at [3]float64, wide float64) {
	g.trickFlashes = append(g.trickFlashes, trickFlash{at: at, wide: wide})
	ground, share := at[1]-bombLies, math.Min(1, wide/2.4)
	if g.settings.ReducedMotion {
		share *= 0.4
	}
	for i := range int(150 * share) {
		w, v := rand.Float64()*2*math.Pi, 2+5*rand.Float64()
		ink := rl.NewColor(206, 128, 46, 255)
		if i%3 == 0 {
			ink = rl.NewColor(96, 60, 34, 255)
		}
		g.trickBit(trickBit{at: at, v: [3]float64{v * math.Cos(w), 2 + 6*rand.Float64(), v * math.Sin(w)}, size: 0.06 + 0.11*rand.Float64(), life: 0.7 + 0.8*rand.Float64(), ink: ink, floor: ground})
	}
	for i := range int(44 * share) {
		w := float64(i) * 2 * math.Pi / math.Max(1, 44*share)
		g.trickBit(trickBit{at: [3]float64{at[0], ground + 0.2, at[2]}, v: [3]float64{wide * 3.6 * math.Cos(w), 0.5 + rand.Float64(), wide * 3.6 * math.Sin(w)},
			size: 0.24 + 0.2*rand.Float64(), life: 0.5 + 0.35*rand.Float64(), ink: rl.NewColor(226, 206, 170, 255), floats: true})
	}
	for range int(26 * share) {
		w, v := rand.Float64()*2*math.Pi, 0.4+1.2*rand.Float64()
		g.trickBit(trickBit{at: at, v: [3]float64{v * math.Cos(w), 2 + 3.5*rand.Float64(), v * math.Sin(w)}, size: 0.1 + 0.14*rand.Float64(), life: 0.7 + 0.6*rand.Float64(),
			ink: rl.NewColor(255, uint8(150+rand.IntN(70)), 84, 255), floats: true, glow: true})
	}
}

// trickStep moves the loose bits on by a frame.
func (g *game) trickStep(dt float64) {
	keep := g.trickBits[:0]
	for _, q := range g.trickBits {
		if q.life -= dt; q.life <= 0 {
			continue
		}
		for i := range q.at {
			q.at[i] += q.v[i] * dt
		}
		if q.floats {
			slow := math.Exp(-3 * dt)
			q.v[0], q.v[1], q.v[2] = q.v[0]*slow, q.v[1]*slow, q.v[2]*slow
		} else if q.v[1] -= 14 * dt; q.at[1] < q.floor+q.size/2 && q.v[1] < 0 {
			q.at[1], q.v[0], q.v[1], q.v[2] = q.floor+q.size/2, q.v[0]*0.6, -q.v[1]*0.4, q.v[2]*0.6
		}
		keep = append(keep, q)
	}
	g.trickBits = keep
	lit := g.trickFlashes[:0]
	for _, f := range g.trickFlashes {
		if f.age += dt; f.age < 0.4 {
			lit = append(lit, f)
		}
	}
	g.trickFlashes = lit
}

// slingerThings are the two models, made when first drawn.
var slingerThings [2]*figure.Item

// drawTricks draws his things, the loose bits and the flashes.
func drawTricks(things []trickThing, bits []trickBit, flashes []trickFlash) {
	if len(things) > 0 && withGPU && slingerThings[0] == nil {
		slingerThings = [2]*figure.Item{figure.GiantAcornItem(true), figure.HollowLogItem(true)}
	}
	for _, t := range things {
		it := slingerThings[0]
		if t.log {
			it = slingerThings[1]
		}
		drawThing(it, v3(t.at), t.by, float32(t.size))
	}
	for _, q := range bits {
		e := float32(q.size * math.Min(1, q.life*4))
		if q.glow && q.life < 0.5 { // the glow goes out as it rises
			q.ink = rl.NewColor(150, 132, 116, 255)
		}
		rl.DrawCube(v3(q.at), e, e, e, q.ink)
		if q.nut {
			cap := v3(q.at)
			cap.Y += e * 0.6
			rl.DrawCube(cap, e*1.25, e*0.5, e*1.25, rl.NewColor(83, 50, 28, 255))
		}
	}
	for _, f := range flashes {
		if s := f.age / 0.16; s < 1 {
			rl.DrawSphere(v3(f.at), float32(f.wide*(0.25+0.5*s)), rl.NewColor(255, 236, 170, uint8(230*(1-s))))
		}
	}
}
