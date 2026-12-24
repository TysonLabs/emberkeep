package impact

import (
	"encoding/binary"
	"hash/fnv"
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/internal/atlas"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// What a hit throws up, made from the emitters of emitters.json: pieces
// of the ground, puffs of dust, grass blades, sparks and splinters. A hit
// is made from its seed alone, so every game that is given the same hit
// throws the same pieces the same way, whatever it threw before (spec
// vfx_destruction_v1.md, sections 5, 6, 9 and 10).

// Hit is one hit that throws something up: what every game knows of it.
type Hit struct {
	Move Move
	// Seed scatters what it throws. Every game must give the same seed
	// for the same hit (HitSeed).
	Seed uint32
	// At is the place the move throws from, on the ground: the feet of
	// the one who struck for a swing or a dodge, the middle of a slam's
	// shape, a creature's landing. The move's at_blocks moves it on along
	// Facing, unless Placed.
	At [3]float64
	// Placed says At is the very place: the swing's blade tip, read from
	// the body. The move's at_blocks is then not added.
	Placed bool
	// Facing is the way the move faces, as a yaw: 0 is +X, and it grows
	// towards +Z.
	Facing float64
	// From is where the one who struck stands, for pieces that fly away
	// from them.
	From [3]float64
	// Shape is the ground the move covers, for emitters that start from
	// it, and for the slam's flash and ripple. It may be nil.
	Shape *Shape
	// Ground gives the block whose top is under a point, for the colour
	// of the pieces and the material's extras. nil is no block: the
	// pieces are grey and the material adds nothing.
	Ground func(x, z float64) world.BlockID
	// Danger reports whether a point on the ground is inside an enemy's
	// telegraph that shows now. There, less is thrown (in_telegraph in
	// emitters.json). nil is nowhere.
	Danger func(x, z float64) bool
	// Level is the level of the weapon that struck, for how much a skill's
	// hit throws (beats.json, growth); 0 when it is not known.
	Level int
	// Friend says another keeper struck: less shows (beats.json, friend).
	Friend bool
}

// HitSeed gives the seed of a hit from numbers every game knows of it,
// such as the world, who struck, the move and the server's time of the
// hit. The same numbers always give the same seed.
func HitSeed(v ...int64) uint32 {
	h := fnv.New32a()
	var b [8]byte
	for _, x := range v {
		binary.LittleEndian.PutUint64(b[:], uint64(x))
		h.Write(b[:])
	}
	return h.Sum32()
}

// rng is the numbers that scatter one hit. The zero value is seeded 0.
type rng struct{ s uint32 }

// next gives a number from 0 to 1, different each time.
func (r *rng) next() float64 {
	r.s = r.s*1664525 + 1013904223
	return float64(r.s>>8) / float64(1<<24)
}

// between gives a number from lo to hi.
func (r *rng) between(lo, hi float64) float64 { return lo + (hi-lo)*r.next() }

// The pools things are counted in, each with its own cap.
// cubeLight gives how bright a face of a thing in the air is, of the light
// on it. A cube's shaded sides are lifted half way to its own colour: seen
// from their dark side, small ones read as dark grit and not as the ground
// they came from (#479). Its faces still differ, so it reads solid.
func cubeLight(kind string, light float64) float64 {
	if kind == kindDebris {
		return (1 + light) / 2
	}
	return light
}

// edgeFrom is the size from which a cube is drawn with an edge, in blocks.
const edgeFrom = 0.09

const (
	poolDebris = iota // pieces of the ground
	poolPuffs         // dust puffs
	poolBits          // sparks, grass blades, splinters and sparkles
	poolEmbers        // a creature's embers, drawn over the telegraphs
	pools
)

// particle is one thing thrown up.
type particle struct {
	kind       string
	pos, vel   [3]float64
	floor      float64 // the height it lies at on the ground
	gravity    float64
	bounces    []float64 // shared with the emitter; never changed
	bounced    int
	axis       [3]float32
	turn       float64 // degrees
	spin       float64 // degrees a second
	flutter    float64 // degrees a second a blade rocks, back and forth
	phase      float64 // where in its rocking a blade starts
	size       [3]float64
	grow       [2]float64
	rise       float64
	colour     rl.Color // its own colour, its opacity in A
	tail       rl.Color
	age        float64 // seconds; below 0 it is still to come
	life       float64
	shrinkAt   float64 // the age it starts to shrink at
	shrinkFrom float64 // its scale when this shrink began; 1 unless it was already shrinking
	forced     bool    // it is shrinking early, to make room under a cap
}

// pool gives the pool a kind of thing is counted in.
func pool(kind string) int {
	switch kind {
	case kindDebris:
		return poolDebris
	case kindDust:
		return poolPuffs
	case kindEmber:
		return poolEmbers
	}
	return poolBits
}

// capsNow gives the caps of the quality in use, in the order of the
// pools.
func capsNow() (perHit int, most [pools]int) {
	c := CapsOf(quality)
	return c.DebrisPerHit, [pools]int{poolDebris: c.Debris, poolPuffs: c.Puffs, poolBits: c.Bits, poolEmbers: marksCaps().EmbersOnScreen}
}

// Emit throws up what a hit throws: the move's emitters and its
// material's extras. Past the caps of the effects quality the oldest
// things shrink away to make room. Every random choice is drawn in the
// same order whatever the quality and the caps, so what is kept of a hit
// is always the same pieces.
func (e *Effects) Emit(h Hit) {
	if h.Move < 0 || h.Move >= Moves {
		return
	}
	m := &moveUses[h.Move]
	fs, fc := math.Sincos(h.Facing)
	at := [3]float64{h.At[0] + m.at[0]*fc - m.at[1]*fs, h.At[1], h.At[2] + m.at[0]*fs + m.at[1]*fc}
	if h.Placed {
		at = h.At
	}
	ems := m.emitters
	on := ""
	if mat := materialOf[blockAt(h.Ground, at[0], at[2])]; mat != nil {
		on = mat.name
		switch m.extras {
		case "swing":
			ems = append(ems[:len(ems):len(ems)], mat.swing...)
		case "slam":
			ems = append(ems[:len(ems):len(ems)], mat.slam...)
		}
	}
	if m.extras != "none" {
		// A keeper's hit in the ground: the ground answers in its own way
		// (#479). A skill's grows with its weapon.
		grown := 1.0
		if m.extras == "slam" {
			grown = GrowthAt(h.Level).CubesShare
		}
		ems = thrownAt(ems, on, h.Friend, grown)
	}
	e.emitFrom(h, at, ems)
}

// groundCubes throws up the cubes a skill's hit throws where it lands
// (abilities.json, ground), as the ground there answers, with what its
// material adds to a slam. With no ground known, or none there, nothing.
func (e *Effects) groundCubes(g *GroundThrowFile, a Anchor, at [3]float64, seed uint32) {
	if g == nil || e.Ground == nil {
		return
	}
	if e.Surface != nil {
		at[1], _ = e.Surface(at[0], at[1], at[2])
	}
	ground := func(x, z float64) world.BlockID { return e.Ground(x, at[1], z) }
	b := ground(at[0], at[2])
	if b == world.Air {
		return
	}
	cubes := readyEmitter(EmitterFile{
		Kind: kindDebris, Count: g.Cubes, From: "disc",
		RadiusBlocks: [2]float64{g.AreaShare[0] * a.Radius, g.AreaShare[1] * a.Radius},
		Aim:          "away", SpreadDegrees: 25, OutBlocksS: g.OutBlocksS, UpBlocksS: g.UpBlocksS,
		Gravity: 20, BounceShares: []float64{0.35, 0.2}, LifeMS: [2]float64{1100, 1500}, ShrinkMS: 500,
		SpinTurnsS: 1.5, SizeBlocks: [3]float64{0.125, 0.125, 0.125}, Colour: "ground", Opacity: 1, BrightnessJitter: 0.08,
	})
	ems := []emitter{cubes}
	if mat := materialOf[b]; mat != nil {
		ems = append(ems, mat.slam...)
	}
	h := Hit{Seed: seed, At: at, From: at, Ground: ground, Danger: e.Danger, Level: a.Level, Friend: a.Friend}
	e.emitFrom(h, at, thrownAt(ems, groundOf(b), a.Friend, GrowthAt(a.Level).CubesShare))
}

// emitFrom throws up what a list of emitters throws for a hit, from a
// place, under the caps and the telegraph rules.
func (e *Effects) emitFrom(h Hit, at [3]float64, ems []emitter) {
	r := rng{s: h.Seed}
	perHit, _ := capsNow()
	// How many pieces of the ground each emitter may keep: the cap a hit
	// has, shared out in proportion.
	debris := 0
	for _, em := range ems {
		if em.kind == kindDebris {
			debris += em.count
		}
	}
	keep := make([]int, len(ems))
	given := 0
	for i, em := range ems {
		keep[i] = em.count
		if em.kind == kindDebris && debris > perHit {
			keep[i] = em.count * perHit / debris
			given += keep[i]
		}
	}
	for i, em := range ems {
		if given >= perHit || debris <= perHit {
			break
		}
		if em.kind == kindDebris && keep[i] < em.count {
			keep[i]++
			given++
		}
	}
	for i, em := range ems {
		keep[i] = min(keep[i], int(math.Round(float64(em.count)*(1-em.drop))))
	}
	rules := tunedEmitters.InTelegraph
	for i := range ems {
		em := &ems[i]
		for n := 0; n < em.count; n++ {
			p, stay := e.make(&r, em, h, at)
			if n >= keep[i] {
				continue
			}
			if h.Danger != nil && h.Danger(p.pos[0], p.pos[2]) {
				switch em.kind {
				case kindDebris:
					if stay >= rules.DebrisShare {
						continue
					}
				case kindSpark:
					if !rules.Sparks {
						continue
					}
				case kindDust:
					p.colour.A = min(p.colour.A, uint8(math.Round(255*rules.DustOpacityMost)))
				}
			}
			e.add(p)
		}
	}
}

// blockAt gives the block under a point, or Air with no way to know.
func blockAt(ground func(x, z float64) world.BlockID, x, z float64) world.BlockID {
	if ground == nil {
		return world.Air
	}
	return ground(x, z)
}

// grey is the colour of a piece with no block under it.
var grey = rl.NewColor(138, 138, 138, 255)

// make makes one thing of an emitter for a hit thrown from at. It draws
// the same numbers in the same order every time, used or not, and gives
// one more, stay, from 0 to 1, that decides whether a piece in a
// telegraph is kept.
func (e *Effects) make(r *rng, em *emitter, h Hit, at [3]float64) (p particle, stay float64) {
	// Where it starts.
	ang, rad := r.between(0, 2*math.Pi), r.next()
	sq, side := r.next(), r.next()
	delay := r.between(em.delay[0], em.delay[1])
	start := at
	if em.fromShape && h.Shape != nil && len(h.Shape.Squares) > 0 {
		q := h.Shape.Squares[int(sq*float64(len(h.Shape.Squares)))%len(h.Shape.Squares)]
		s := float64(h.Shape.Side)
		start = [3]float64{float64(q[0]) + s*rad, float64(q[1]), float64(q[2]) + s*side}
	} else {
		// Even over the area between the radii; a wave moves the ring out.
		lo, hi := em.radius[0], em.radius[1]
		d := math.Sqrt(lo*lo + (hi*hi-lo*lo)*rad)
		d += em.wave * delay
		start[0] += d * math.Cos(ang)
		start[2] += d * math.Sin(ang)
	}
	// The way it flies.
	aim := h.Facing
	switch em.aim {
	case "away":
		dx, dz := start[0]-h.From[0], start[2]-h.From[2]
		if math.Hypot(dx, dz) > 1e-6 {
			aim = math.Atan2(dz, dx)
		} else {
			aim = ang
		}
	case "back":
		aim += math.Pi
	case "around":
		aim = ang
	}
	pick, sideOf := r.next(), r.next()
	if em.aim == "sides" {
		aim += math.Pi / 2
		if sideOf < 0.5 {
			aim += math.Pi
		}
	}
	turn := r.between(-1, 1)
	switch {
	case em.bias > 0 && pick < em.bias:
		aim += turn * math.Min(em.biasAt, em.spread)
	case em.bias > 0:
		// The rest fly outside the bias, anywhere else in the spread.
		in := math.Min(em.biasAt, em.spread)
		aim += math.Copysign(in+math.Abs(turn)*(em.spread-in), turn)
	case em.aim != "around":
		aim += turn * em.spread
	}
	out, up := r.between(em.out[0], em.out[1]), r.between(em.up[0], em.up[1])
	life := r.between(em.life[0], em.life[1])
	ax, az := r.between(-1, 1), r.between(-1, 1)
	spin := r.between(-1, 1) * em.spin
	bright := 1 + r.between(-1, 1)*em.jitter
	phase := r.between(0, 2*math.Pi)
	stay = r.next()

	colour := rl.NewColor(em.colour[0], em.colour[1], em.colour[2], 255)
	if em.ground {
		colour = grey
		if b := blockAt(h.Ground, start[0], start[2]); b != world.Air && b.Known() {
			colour = atlas.Average(b.Tile(world.FaceTop))
		}
	}
	colour = shaded(colour, bright)
	colour.A = uint8(math.Round(255 * em.opacity))
	c, s := math.Cos(aim), math.Sin(aim)
	size := em.size
	if em.sizeJitter > 0 {
		// Drawn from a number already drawn, so the others stay as they were.
		k := 1 + em.sizeJitter*(2*stay-1)
		size = [3]float64{size[0] * k, size[1] * k, size[2] * k}
	}
	half := size[1] / 2
	if em.kind == kindSpark || em.kind == kindDust || em.kind == kindBlade {
		half = 0
	}
	p = particle{
		kind:       em.kind,
		pos:        [3]float64{start[0], start[1] + half, start[2]},
		vel:        [3]float64{c * out, up, s * out},
		floor:      start[1] + half,
		gravity:    em.gravity,
		bounces:    em.bounces,
		axis:       [3]float32{float32(ax), 1, float32(az)},
		spin:       spin,
		flutter:    em.flutter,
		phase:      phase,
		size:       size,
		grow:       em.grow,
		rise:       em.rise,
		colour:     colour,
		tail:       rl.NewColor(em.tail[0], em.tail[1], em.tail[2], 0),
		age:        -delay,
		life:       life,
		shrinkAt:   life - em.shrink,
		shrinkFrom: 1,
	}
	if em.kind == kindDust {
		p.vel = [3]float64{}
	}
	if em.kind == kindBlade {
		p.axis = [3]float32{float32(-s), 0, float32(c)} // it rocks about the way across its flight
		p.turn = turn * 30
	}
	return p, stay
}

// add puts a thing in the air. Past its pool's cap, the oldest that is
// not yet shrinking starts to shrink at once, over cap_shrink_ms, to make
// room: none pops. A pool at twice its cap lets its oldest go at once,
// so the caps hold however fast things come.
func (e *Effects) add(p particle) {
	_, most := capsNow()
	k := pool(p.kind)
	c := most[k]
	if c <= 0 {
		return
	}
	s := &e.parts[k]
	e.fitPool(k, c, 1)
	*s = append(*s, p)
}

// fitPool makes room live places and total places in a pool under its
// current cap. This also reconciles particles already in the air after
// the quality is lowered.
func (e *Effects) fitPool(k, cap, room int) {
	s := &e.parts[k]
	if cap <= 0 {
		*s = (*s)[:0]
		return
	}
	live := 0
	for i := range *s {
		if !(*s)[i].forced {
			live++
		}
	}
	wantLive := max(0, cap-room)
	force := max(0, live-wantLive)
	shrink := tunedEmitters.CapShrinkMS / 1000
	for i := range *s {
		if force == 0 {
			break
		}
		q := &(*s)[i]
		if q.forced {
			continue
		}
		q.forced = true
		force--
		if q.age < 0 {
			// It has not appeared yet. Keep its negative age so the draw
			// path continues to skip it; Pass will discard it before it
			// can appear.
			q.life = 0
			continue
		}
		q.shrinkFrom = q.scale()
		left := math.Min(q.life-q.age, shrink)
		q.life = q.age + left
		q.shrinkAt = q.age
	}
	wantTotal := max(0, 2*cap-room)
	if len(*s) > wantTotal {
		copy((*s)[:wantTotal], (*s)[len(*s)-wantTotal:])
		*s = (*s)[:wantTotal]
	}
}

// passParts moves every thing on by dt seconds, and lets go of those over.
func (e *Effects) passParts(dt float64) {
	_, most := capsNow()
	for k := range e.parts {
		e.fitPool(k, most[k], 0)
		keep := e.parts[k][:0]
		for _, p := range e.parts[k] {
			was := p.age
			p.age += dt
			if p.age >= p.life {
				continue
			}
			if p.age > 0 {
				p.move(math.Min(dt, p.age-math.Max(was, 0)))
			}
			keep = append(keep, p)
		}
		e.parts[k] = keep
	}
}

// move moves a thing on by dt seconds: it falls, spins, and bounces on the
// ground until it has no bounces left, then lies still.
func (p *particle) move(dt float64) {
	if p.kind == kindDust {
		return // a puff rises by its age (puffLook)
	}
	p.vel[1] -= p.gravity * dt
	for a := range p.pos {
		p.pos[a] += p.vel[a] * dt
	}
	p.turn += p.spin * dt
	if p.flutter > 0 {
		p.turn += p.flutter * dt * math.Copysign(1, math.Sin(2*math.Pi*p.age+p.phase))
	}
	if p.pos[1] >= p.floor {
		return
	}
	p.pos[1] = p.floor
	if p.bounced < len(p.bounces) {
		k := p.bounces[p.bounced]
		p.bounced++
		p.vel = [3]float64{p.vel[0] * k, -p.vel[1] * k, p.vel[2] * k}
		return
	}
	p.vel, p.spin, p.flutter = [3]float64{}, 0, 0
}

// scale gives how large a thing is now, as a share of its size: whole,
// then shrinking to nothing over its last moments, ease-in quad.
func (p *particle) scale() float64 {
	from := p.shrinkFrom
	if from == 0 {
		from = 1 // the useful zero value of particle starts whole
	}
	if p.age <= p.shrinkAt || p.life <= p.shrinkAt {
		return from
	}
	u := math.Min(1, (p.age-p.shrinkAt)/(p.life-p.shrinkAt))
	return from * (1 - u*u)
}

// puffLook gives the frame of a puff now, from 0 to 3, its size in blocks
// and how high it has risen.
func (p *particle) puffLook() (frame int, size, rise float64) {
	share := math.Min(1, math.Max(0, p.age/p.life))
	frame = min(3, int(share*4))
	size = p.grow[0] + (p.grow[1]-p.grow[0])*share
	if p.forced {
		size *= p.scale()
	}
	return frame, size, p.rise * share
}

// Count gives how many things of each pool there are: pieces of the
// ground, puffs, and sparks, blades and splinters together. Things still
// to come count.
func (e *Effects) Count() (debris, puffs, bits int) {
	return len(e.parts[poolDebris]), len(e.parts[poolPuffs]), len(e.parts[poolBits])
}

// Live gives how many things of each pool are not shrinking early to make
// room: the numbers the caps hold.
func (e *Effects) Live() (debris, puffs, bits int) {
	n := func(s []particle) int {
		c := 0
		for i := range s {
			if !s[i].forced {
				c++
			}
		}
		return c
	}
	return n(e.parts[poolDebris]), n(e.parts[poolPuffs]), n(e.parts[poolBits])
}

// Piece is what a test or a tool sees of one thing thrown up.
type Piece struct {
	Kind    string
	Pos     [3]float64
	Vel     [3]float64
	Size    [3]float64
	Colour  rl.Color
	Age     float64
	Life    float64
	Shrinks bool // shrinking early, to make room under a cap
}

// Pieces gives every thing thrown up: pieces of the ground, then puffs,
// then sparks, blades and splinters, each the oldest first.
func (e *Effects) Pieces() []Piece {
	var out []Piece
	for k := range e.parts {
		for _, p := range e.parts[k] {
			out = append(out, Piece{Kind: p.kind, Pos: p.pos, Vel: p.vel, Size: p.size, Colour: p.colour, Age: p.age, Life: p.life, Shrinks: p.forced})
		}
	}
	return out
}

// drawParts draws every thing in the air that has started. They test
// against what is drawn before them but do not write the depth, so an
// enemy's telegraph drawn after them always shows over them (spec
// section 4).
//
// A cube smaller than edgeFrom has no darker edge: its lines would cover
// all of it, and it would no longer be the ground's colour (#479).
func (e *Effects) drawParts(lens rl.Camera3D, f *Frames) {
	rl.DrawRenderBatchActive()
	rl.DisableDepthMask()
	defer func() {
		rl.DrawRenderBatchActive()
		rl.EnableDepthMask()
	}()
	edge := tunedEmitters.Debris.EdgeShade
	for k := range e.parts {
		for i := range e.parts[k] {
			p := &e.parts[k][i]
			if p.age < 0 || p.kind == kindDust || p.kind == kindSpark || p.kind == kindEmber || p.kind == kindSparkle {
				continue
			}
			s := p.scale()
			if s <= 0 {
				continue
			}
			size := [3]float64{p.size[0] * s, p.size[1] * s, p.size[2] * s}
			if p.kind == kindBlade {
				drawBlade(p, size)
				continue
			}
			// Each face lit by the sun as the land is, so a piece reads as a
			// solid block even against the ground it came from, which is the
			// same colour (#131: flat faces showed only the edges there).
			for _, fc := range boxFaces(p.pos, size, p.turn, p.axis) {
				c := shaded(p.colour, cubeLight(p.kind, fc.light))
				rl.DrawTriangle3D(fc.at[0], fc.at[1], fc.at[2], c)
				rl.DrawTriangle3D(fc.at[0], fc.at[2], fc.at[3], c)
			}
			if p.kind == kindDebris && size[0] >= edgeFrom {
				rl.PushMatrix()
				rl.Translatef(float32(p.pos[0]), float32(p.pos[1]), float32(p.pos[2]))
				rl.Rotatef(float32(p.turn), p.axis[0], p.axis[1], p.axis[2])
				// A darker edge, so that a piece shows against the ground it came from.
				rl.DrawCubeWires(rl.NewVector3(0, 0, 0), float32(size[0]), float32(size[1]), float32(size[2]), shaded(p.colour, edge))
				rl.PopMatrix()
			}
		}
	}
	if f != nil {
		for i := range e.parts[poolPuffs] {
			p := &e.parts[poolPuffs][i]
			if p.age < 0 {
				continue
			}
			frame, size, rise := p.puffLook()
			if f.dust[frame].ID == 0 || size <= 0 {
				continue
			}
			at := rl.NewVector3(float32(p.pos[0]), float32(p.pos[1]+rise+size/2), float32(p.pos[2]))
			rl.DrawBillboard(lens, f.dust[frame], at, float32(size), p.colour)
		}
	}
	// Sparks add their light to what is behind them.
	rl.DrawRenderBatchActive()
	rl.BeginBlendMode(rl.BlendAdditive)
	rl.DisableBackfaceCulling()
	for i := range e.parts[poolBits] {
		p := &e.parts[poolBits][i]
		switch {
		case p.age < 0:
		case p.kind == kindSpark:
			drawSpark(p, lens.Position)
		}
	}
	rl.DrawRenderBatchActive()
	rl.EndBlendMode()
	// Sparkles keep their pale colour over light ground: see-through, not
	// added.
	beginSeeThrough()
	for i := range e.parts[poolBits] {
		if p := &e.parts[poolBits][i]; p.age >= 0 && p.kind == kindSparkle {
			drawSparkle(p, lens)
		}
	}
	rl.DrawRenderBatchActive()
	rl.EndBlendMode()
	rl.EnableBackfaceCulling()
}

// drawBlade draws a grass blade: a thin flat card, seen from both sides.
func drawBlade(p *particle, size [3]float64) {
	r := turning(p.turn, p.axis)
	w, h := size[0]/2, size[1]/2
	// The card stands across its flight: across is the axis it rocks about.
	across := [3]float64{float64(p.axis[0]), float64(p.axis[1]), float64(p.axis[2])}
	var corners [4]rl.Vector3
	for i, s := range [4][2]float64{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}} {
		local := [3]float64{across[0] * w * s[0], h * s[1], across[2] * w * s[0]}
		v := r.apply(local)
		corners[i] = rl.NewVector3(float32(p.pos[0]+v[0]), float32(p.pos[1]+h+v[1]), float32(p.pos[2]+v[2]))
	}
	rl.DrawTriangle3D(corners[0], corners[1], corners[2], p.colour)
	rl.DrawTriangle3D(corners[0], corners[2], corners[3], p.colour)
	rl.DrawTriangle3D(corners[0], corners[2], corners[1], p.colour)
	rl.DrawTriangle3D(corners[0], corners[3], corners[2], p.colour)
}

// drawSpark draws a spark: a streak along its flight, its core colour at
// its head fading to its tail colour and to nothing behind, turned to face
// the eye.
func drawSpark(p *particle, eye rl.Vector3) {
	v := p.vel
	l := math.Sqrt(v[0]*v[0] + v[1]*v[1] + v[2]*v[2])
	if l < 1e-6 {
		return
	}
	d := [3]float64{v[0] / l, v[1] / l, v[2] / l}
	head := p.pos
	tail := [3]float64{head[0] - d[0]*p.size[1], head[1] - d[1]*p.size[1], head[2] - d[2]*p.size[1]}
	to := [3]float64{float64(eye.X) - head[0], float64(eye.Y) - head[1], float64(eye.Z) - head[2]}
	across := cross(d, to)
	al := math.Sqrt(across[0]*across[0] + across[1]*across[1] + across[2]*across[2])
	if al < 1e-9 {
		return
	}
	w := p.size[0] / 2 / al
	across = [3]float64{across[0] * w, across[1] * w, across[2] * w}
	fade := 1 - p.age/p.life
	core := p.colour
	core.A = uint8(float64(core.A) * fade)
	tc := p.tail
	tc.A = core.A
	rl.Begin(rl.Quads)
	rl.Color4ub(core.R, core.G, core.B, core.A)
	rl.Vertex3f(float32(head[0]-across[0]), float32(head[1]-across[1]), float32(head[2]-across[2]))
	rl.Color4ub(tc.R, tc.G, tc.B, tc.A)
	rl.Vertex3f(float32(tail[0]-across[0]), float32(tail[1]-across[1]), float32(tail[2]-across[2]))
	rl.Vertex3f(float32(tail[0]+across[0]), float32(tail[1]+across[1]), float32(tail[2]+across[2]))
	rl.Color4ub(core.R, core.G, core.B, core.A)
	rl.Vertex3f(float32(head[0]+across[0]), float32(head[1]+across[1]), float32(head[2]+across[2]))
	rl.End()
}

// facingEye gives the way right and the way up of a picture that faces
// the camera.
func facingEye(lens rl.Camera3D) (right, up [3]float64) {
	f := [3]float64{float64(lens.Target.X - lens.Position.X), float64(lens.Target.Y - lens.Position.Y), float64(lens.Target.Z - lens.Position.Z)}
	right = cross(f, [3]float64{0, 1, 0})
	if l := math.Sqrt(right[0]*right[0] + right[1]*right[1] + right[2]*right[2]); l > 1e-9 {
		right = [3]float64{right[0] / l, right[1] / l, right[2] / l}
	} else {
		right = [3]float64{1, 0, 0}
	}
	up = cross(right, f)
	if l := math.Sqrt(up[0]*up[0] + up[1]*up[1] + up[2]*up[2]); l > 1e-9 {
		up = [3]float64{up[0] / l, up[1] / l, up[2] / l}
	} else {
		up = [3]float64{0, 1, 0}
	}
	return right, up
}

// quadFacing adds a quad about a middle, w wide along right and h high
// along up, in one colour, to the quads being drawn.
func quadFacing(at, right, up [3]float64, w, h float64, c rl.Color) {
	rl.Color4ub(c.R, c.G, c.B, c.A)
	for _, s := range [4][2]float64{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}} {
		rl.Vertex3f(float32(at[0]+right[0]*w/2*s[0]+up[0]*h/2*s[1]),
			float32(at[1]+right[1]*w/2*s[0]+up[1]*h/2*s[1]),
			float32(at[2]+right[2]*w/2*s[0]+up[2]*h/2*s[1]))
	}
}

// drawSparkle draws a sparkle: a small four-pointed star facing the eye,
// shrinking away at its end.
func drawSparkle(p *particle, lens rl.Camera3D) {
	s := p.scale()
	if s <= 0 {
		return
	}
	right, up := facingEye(lens)
	w, l := p.size[0]*s, p.size[1]*s
	rl.SetTexture(rl.GetTextureIdDefault()) // plain colour, whatever was drawn before
	rl.Begin(rl.Quads)
	quadFacing(p.pos, right, up, l, w/4, p.colour)
	quadFacing(p.pos, right, up, w/4, l, p.colour)
	quadFacing(p.pos, right, up, w/2.5, w/2.5, p.colour)
	rl.End()
	rl.SetTexture(0)
}

// drawEmbers draws a creature's embers: glowing specks that cool from
// their colour to their tail colour, adding their light. They are drawn
// after the telegraphs, and write no depth.
func (e *Effects) drawEmbers(lens rl.Camera3D) {
	if len(e.parts[poolEmbers]) == 0 {
		return
	}
	rl.DrawRenderBatchActive()
	rl.DisableDepthMask()
	beginGlow()
	rl.DisableBackfaceCulling()
	right, up := facingEye(lens)
	rl.SetTexture(rl.GetTextureIdDefault()) // plain colour, whatever was drawn before
	rl.Begin(rl.Quads)
	for i := range e.parts[poolEmbers] {
		p := &e.parts[poolEmbers][i]
		if p.age < 0 {
			continue
		}
		s := p.scale()
		u := math.Min(1, math.Max(0, p.age/p.life))
		c := rl.NewColor(mixByte(p.colour.R, p.tail.R, u), mixByte(p.colour.G, p.tail.G, u), mixByte(p.colour.B, p.tail.B, u), p.colour.A)
		quadFacing(p.pos, right, up, p.size[0]*s, p.size[1]*s, c)
	}
	rl.End()
	rl.SetTexture(0)
	rl.DrawRenderBatchActive()
	rl.EnableBackfaceCulling()
	rl.EndBlendMode()
	rl.EnableDepthMask()
}

// mixByte mixes two colour channels: u 0 is a, 1 is b.
func mixByte(a, b uint8, u float64) uint8 {
	return uint8(math.Round(float64(a) + (float64(b)-float64(a))*u))
}

// Embers gives how many embers there are, and the cap of the effects
// quality in use.
func (e *Effects) Embers() (n, most int) {
	_, m := capsNow()
	return len(e.parts[poolEmbers]), m[poolEmbers]
}
