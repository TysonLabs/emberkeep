package impact

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/internal/atlas"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// The marks a hit leaves on the ground and what follows it (#204, spec
// section 9), from marks.json: the slam's crack ring and ground ripple,
// the Cinderhound's scorch and embers, and a creature's defeat. They lie
// on the ground as it is now; real carving (#203) ties them to its
// crater. See "Combat impact" in docs/ui.md.

// The most of each a game keeps; the oldest go first.
const (
	maxRings    = 16
	maxRipples  = 16
	maxScorches = 16
	maxSources  = 16
)

// ringCrack is one crack of a crack ring.
type ringCrack struct {
	x, z   float64 // its middle
	r      float64 // how far from the ring's middle
	turn   float64 // radians
	size   float64
	stage2 bool
}

// crackRing is the ring of cracks a slam leaves round the middle of its
// shape.
type crackRing struct {
	x, y, z float64 // its middle, on the ground as it was at the hit
	cracks  []ringCrack
	age     float64
}

// rippleSquare is one square of a slam's shape whose top lifts.
type rippleSquare struct {
	x, y, z float32 // its lowest corner, on the ground
	d       float64 // how far its middle is from the ripple's middle
	block   world.BlockID
}

// ripple is the slam's ground lift, moving out from the middle.
type ripple struct {
	side    float32
	squares []rippleSquare
	age     float64
	last    float64 // the age it is over at
	speed   float64 // how fast the wave goes out, in blocks a second
}

// scorch is the streak a Cinderhound burns behind it as it lunges.
type scorch struct {
	owner      int
	from       [3]float64
	dirX, dirZ float64
	length     float64
	growFor    float64      // seconds it grows over, from its age 0
	age        float64      // below 0 it is still to come
	speckles   [][3]float64 // along (0 to 1), across (-0.5 to 0.5), size share
}

// emberSource is where a creature's embers rise from for a while.
type emberSource struct {
	owner     int
	seed      uint32
	at        func() ([3]float64, bool)
	age, next float64
	until     float64
	n         int
}

// Ring lays a slam's crack ring round a middle: it grows over grow_ms
// and stays its time. seed lays its cracks: every game gives the same
// one for the same slam.
func (e *Effects) Ring(seed uint32, mid [3]float64) {
	c := tunedMarks.CrackRing
	r := rng{s: seed ^ 0x9e3779b9}
	ring := crackRing{x: mid[0], y: mid[1], z: mid[2]}
	for _, band := range c.Rings {
		off := r.next() * 2 * math.Pi
		for i := 0; i < band.Count; i++ {
			a := off + 2*math.Pi*float64(i)/float64(band.Count) + r.between(-0.2, 0.2)
			d := band.RadiusBlocks * r.between(0.9, 1.1)
			ring.cracks = append(ring.cracks, ringCrack{
				x: mid[0] + d*math.Cos(a), z: mid[2] + d*math.Sin(a), r: d,
				turn: a + r.between(-0.3, 0.3), size: band.SizeBlocks * r.between(0.85, 1.15),
				stage2: d < c.Stage2WithinBlocks,
			})
		}
	}
	if len(e.rings) == maxRings {
		e.rings = e.rings[1:]
	}
	e.rings = append(e.rings, ring)
}

// Ripple lifts the tops of a slam's squares as a ripple moving out from
// its middle, when the effects quality keeps it. ground gives the block
// under each square, for its look.
func (e *Effects) Ripple(s *Shape, mid [3]float64, ground func(x, z float64) world.BlockID) {
	if s == nil || len(s.Squares) == 0 || !marksCaps().Ripple {
		return
	}
	rp := tunedMarks.Ripple
	w := ripple{side: s.Side}
	far := 0.0
	for _, q := range s.Squares {
		cx, cz := float64(q[0]+s.Side/2), float64(q[2]+s.Side/2)
		d := math.Hypot(cx-mid[0], cz-mid[2])
		far = math.Max(far, d)
		w.squares = append(w.squares, rippleSquare{x: q[0], y: q[1], z: q[2], d: d, block: blockAt(ground, cx, cz)})
	}
	own := (rp.UpMS + rp.DownMS + rp.BounceMS) / 1000 // each square's lift, after the wave reaches it
	w.speed = rp.SpeedBlocksS
	if reach := rp.EndMS/1000 - own; far > w.speed*reach {
		w.speed = far / reach // fast enough that the last square ends by end_ms
	}
	w.last = far/w.speed + own
	if len(e.ripples) == maxRipples {
		e.ripples = e.ripples[1:]
	}
	e.ripples = append(e.ripples, w)
}

// rippleLift gives how far a square's top is lifted t seconds after the
// ripple reached it: up (ease-out), down (ease-in), a small bounce, then
// still.
func rippleLift(t float64) float64 {
	rp := tunedMarks.Ripple
	up, down, bounce := rp.UpMS/1000, rp.DownMS/1000, rp.BounceMS/1000
	switch {
	case t <= 0:
		return 0
	case t < up:
		u := 1 - t/up
		return rp.LiftBlocks * (1 - u*u)
	case t < up+down:
		u := (t - up) / down
		return rp.LiftBlocks * (1 - u*u)
	case t < up+down+bounce:
		return rp.BounceBlocks * math.Sin(math.Pi*(t-up-down)/bounce)
	}
	return 0
}

// liftAt gives how far one of this ripple's squares is lifted now. The
// ripple may go faster than the configured speed so its farthest square
// can finish by end_ms.
func (w *ripple) liftAt(d float64) float64 {
	return rippleLift(w.age - d/w.speed)
}

// LiftAt gives how far the ground's top at a point is lifted by a ripple
// now, in blocks: what lies on it is lifted with it.
func (e *Effects) LiftAt(x, z float64) float64 {
	lift := 0.0
	for i := range e.ripples {
		w := &e.ripples[i]
		for _, q := range w.squares {
			if x >= float64(q.x) && x < float64(q.x+w.side) && z >= float64(q.z) && z < float64(q.z+w.side) {
				lift = math.Max(lift, w.liftAt(q.d))
			}
		}
	}
	return lift
}

// Scorch lays the streak a Cinderhound's lunge burns: from where it
// starts, along a way, as long as the lunge travels. It starts in
// startIn seconds (below 0: it began that long ago) and grows over
// growFor, as the creature travels. seed lays its speckles.
func (e *Effects) Scorch(owner int, seed uint32, from [3]float64, facing, length, startIn, growFor float64) {
	if !(length > 0) {
		return
	}
	sc := tunedMarks.Scorch
	r := rng{s: seed ^ 0x85ebca6b}
	s := scorch{owner: owner, from: from, dirX: math.Cos(facing), dirZ: math.Sin(facing), length: length,
		growFor: math.Max(growFor, 1e-3), age: -startIn}
	for i := 0; i < sc.Speckles; i++ {
		s.speckles = append(s.speckles, [3]float64{r.next(), r.between(-0.5, 0.5), r.between(0.6, 1.4)})
	}
	if len(e.scorches) == maxScorches {
		e.scorches = e.scorches[1:]
	}
	e.scorches = append(e.scorches, s)
}

// StopScorch stops a creature's newest streak growing where it is now:
// its current lunge was cut short. Older streaks from that creature have
// already been laid and must keep their own cooling times.
func (e *Effects) StopScorch(owner int) {
	e.stopScorch(owner, 0, 0, false)
}

// AgeScorch moves a creature's newest streak to age seconds after its travel
// began. A server-driven caller uses this when a newer stamp improves its
// clock estimate.
func (e *Effects) AgeScorch(owner int, age float64) {
	if math.IsNaN(age) || math.IsInf(age, 0) {
		return
	}
	for i := len(e.scorches) - 1; i >= 0; i-- {
		if s := &e.scorches[i]; s.owner == owner {
			s.age = math.Max(s.age, age)
			return
		}
	}
}

// StopScorchAt stops a creature's newest streak at laidAge seconds after its
// travel began, while age is how old the effect is now. Keeping both lets a
// delayed server event cut the permanent mark at its event time without
// restarting its cooling time when the event is received.
func (e *Effects) StopScorchAt(owner int, laidAge, age float64) {
	e.stopScorch(owner, laidAge, age, true)
}

func (e *Effects) stopScorch(owner int, laidAge, age float64, timed bool) {
	for i := len(e.scorches) - 1; i >= 0; i-- {
		s := &e.scorches[i]
		if s.owner != owner {
			continue
		}
		if timed {
			if math.IsNaN(laidAge) || math.IsInf(laidAge, 0) || math.IsNaN(age) || math.IsInf(age, 0) {
				return
			}
			s.age = math.Max(s.age, math.Max(laidAge, age))
		} else {
			laidAge = s.age
		}
		if laidAge >= s.growFor {
			return // this streak was already completely laid
		}
		laid := 0.0
		if laidAge > 0 {
			laid = s.length * math.Min(1, laidAge/s.growFor)
		}
		if laid <= 0 {
			s.length = 0
			return
		}
		// Keep only speckles that had already been laid, at their original
		// distance and cooling time along the shortened streak.
		speckles := s.speckles[:0]
		for _, sp := range s.speckles {
			along := sp[0] * s.length
			if along > laid {
				continue
			}
			sp[0] = along / laid
			speckles = append(speckles, sp)
		}
		s.speckles = speckles
		s.length, s.growFor = laid, math.Max(laidAge, 1e-3)
		return
	}
}

// laid gives how long a streak is now.
func (s *scorch) laid() float64 {
	if s.age <= 0 {
		return 0
	}
	return s.length * math.Min(1, s.age/s.growFor)
}

// EmbersFrom makes embers rise from a creature for embers' time: from
// startIn seconds (below 0: that long ago), every_ms, where at says it
// is. at gives false once the creature is gone: no more rise. seed
// scatters them.
func (e *Effects) EmbersFrom(owner int, seed uint32, startIn float64, at func() ([3]float64, bool)) {
	m := tunedMarks.Embers
	src := emberSource{owner: owner, seed: seed, at: at, age: -startIn - m.FromMS/1000, until: (m.ToMS - m.FromMS) / 1000}
	if len(e.sources) == maxSources {
		e.sources = e.sources[1:]
	}
	e.sources = append(e.sources, src)
}

// Defeat throws up what rises where a creature is defeated: soft puffs
// and pale sparkles (marks.json, defeat). seed scatters them.
func (e *Effects) Defeat(seed uint32, feet [3]float64) {
	at := [3]float64{feet[0], feet[1] + tunedMarks.Defeat.LiftBlocks, feet[2]}
	e.emitFrom(Hit{Seed: seed, At: at, From: feet, Placed: true}, at, defeatEmitter)
}

// DefeatShrink gives how large a defeated creature is drawn, t seconds
// after it was defeated: whole, shrinking to nothing (ease-in) over
// shrink_ms. Gone gives true once it has shrunk away.
func DefeatShrink(t float64) (size float64, gone bool) {
	d := tunedMarks.Defeat.ShrinkMS / 1000
	if t >= d {
		return 0, true
	}
	u := math.Max(0, t) / d
	return 1 - u*u, false
}

// passMarks moves the marks on by dt seconds.
func (e *Effects) passMarks(dt float64) {
	cr := tunedMarks.CrackRing
	rings := e.rings[:0]
	for _, r := range e.rings {
		r.age += dt
		// A ring stays with its crater: while the ground at its middle is
		// carved, it does not start to fade (#203).
		if fade := (cr.StayMS - cr.FadeMS) / 1000; r.age > fade && e.Surface != nil {
			if _, carved := e.Surface(r.x, r.y, r.z); carved {
				r.age = fade
			}
		}
		if r.age < cr.StayMS/1000 {
			rings = append(rings, r)
		}
	}
	e.rings = rings
	ripples := e.ripples[:0]
	for _, w := range e.ripples {
		if w.age += dt; w.age < w.last {
			ripples = append(ripples, w)
		}
	}
	e.ripples = ripples
	sc := tunedMarks.Scorch
	scorches := e.scorches[:0]
	for _, s := range e.scorches {
		// It goes when its last part, laid at the end of its growth, has
		// stayed and faded.
		if s.age += dt; s.age < s.growFor+(sc.StayMS+sc.FadeMS)/1000 && s.length > 0 {
			scorches = append(scorches, s)
		}
	}
	e.scorches = scorches
	every := tunedMarks.Embers.EveryMS / 1000
	sources := e.sources[:0]
	for _, s := range e.sources {
		s.age += dt
		gone := false
		for !gone && s.next <= s.age && s.next <= s.until+1e-9 {
			at, ok := s.at()
			if !ok {
				gone = true
				break
			}
			h := Hit{Seed: HitSeed(int64(s.seed), int64(s.n)), At: at, From: at, Placed: true}
			e.emitFrom(h, at, []emitter{emberEmitter})
			s.n++
			s.next += every
		}
		if !gone && s.next <= s.until+1e-9 {
			sources = append(sources, s)
		}
	}
	e.sources = sources
}

// Marks gives how many crack rings, ripples, scorches and ember sources
// there are.
func (e *Effects) Marks() (rings, ripples, scorches, sources int) {
	return len(e.rings), len(e.ripples), len(e.scorches), len(e.sources)
}

// RingCracks gives how many cracks of the newest crack ring show now,
// and how many of those show the second picture.
func (e *Effects) RingCracks() (shown, stage2 int) {
	if len(e.rings) == 0 {
		return 0, 0
	}
	r := &e.rings[len(e.rings)-1]
	reach := ringReach(r.age)
	for _, c := range r.cracks {
		if c.r <= reach {
			shown++
			if c.stage2 {
				stage2++
			}
		}
	}
	return shown, stage2
}

// ringReach gives how far out a crack ring has grown at an age.
func ringReach(age float64) float64 {
	c := tunedMarks.CrackRing
	g0, g1 := c.GrowMS[0]/1000, c.GrowMS[1]/1000
	switch {
	case age < g0:
		return -1
	case age >= g1 || g1 <= g0:
		return c.RadiusBlocks
	}
	return c.RadiusBlocks * (age - g0) / (g1 - g0)
}

// ScorchLaid gives how long the newest scorch is now, in blocks, and the
// colour of its first speckle.
func (e *Effects) ScorchLaid() (laid float64, speckle rl.Color) {
	if len(e.scorches) == 0 {
		return 0, rl.Color{}
	}
	s := &e.scorches[len(e.scorches)-1]
	if len(s.speckles) > 0 {
		speckle = speckleColour(s, s.speckles[0][0])
	}
	return s.laid(), speckle
}

// speckleColour gives the colour of a speckle laid at a share of a
// streak's length: hot when laid, cooling to the streak's colour.
func speckleColour(s *scorch, along float64) rl.Color {
	sc := tunedMarks.Scorch
	hot, _ := HexColour(sc.SpeckleColour)
	cool, _ := HexColour(sc.Colour)
	laidAt := along * s.growFor
	u := 1.0
	if sc.CoolMS > 0 {
		u = math.Min(1, math.Max(0, (s.age-laidAt)/(sc.CoolMS/1000)))
	}
	return rl.NewColor(mixByte(hot.R, cool.R, u), mixByte(hot.G, cool.G, u), mixByte(hot.B, cool.B, u), 255)
}

// scorchShare gives how opaque the part of a streak laid laidAt seconds
// into its growth is, when the streak is age seconds old: whole for
// stay_ms from when it is laid, then fading to nothing over fade_ms
// (#204).
func scorchShare(age, laidAt float64) float64 {
	sc := tunedMarks.Scorch
	over := age - laidAt - sc.StayMS/1000
	switch {
	case over <= 0:
		return 1
	case sc.FadeMS <= 0:
		return 0
	}
	return math.Max(0, 1-over/(sc.FadeMS/1000))
}

// scorchPiece is the longest piece a streak is drawn in, in blocks: each
// piece fades as the part of the streak it shows was laid.
const scorchPiece = 0.25

// pieces calls each with each piece of the laid streak still to be seen:
// from and to along it, in blocks, and how opaque it is.
func (s *scorch) pieces(each func(from, to, share float64)) {
	laid := s.laid()
	if laid <= 0 {
		return
	}
	n := int(math.Ceil(laid / scorchPiece))
	for i := 0; i < n; i++ {
		from, to := laid*float64(i)/float64(n), laid*float64(i+1)/float64(n)
		if share := scorchShare(s.age, (from+to)/2/s.length*s.growFor); share > 0 {
			each(from, to, share)
		}
	}
}

// fadeShare gives how opaque a mark of an age is that stays stay seconds
// and fades over its last fade.
func fadeShare(age, stay, fade float64) float64 {
	if age <= stay-fade || fade <= 0 {
		return 1
	}
	return math.Max(0, (stay-age)/fade)
}

// drawMarks draws the marks on the ground: the ripple's lifted tops with
// the block atlas, the crack rings, then the scorches.
func (e *Effects) drawMarks(f *Frames) {
	if f == nil {
		f = &Frames{} // no pictures: no ripple and no ring
	}
	if f.atlas.ID != 0 && len(e.ripples) > 0 {
		rl.DrawRenderBatchActive()
		rl.DisableBackfaceCulling()
		for i := range e.ripples {
			e.drawRipple(&e.ripples[i], f.atlas)
		}
		rl.DrawRenderBatchActive()
		rl.EnableBackfaceCulling()
	}
	beginSeeThrough()
	defer rl.EndBlendMode()
	cr := tunedMarks.CrackRing
	for _, r := range e.rings {
		reach := ringReach(r.age)
		a := uint8(math.Round(255 * fadeShare(r.age, cr.StayMS/1000, cr.FadeMS/1000)))
		for _, c := range r.cracks {
			if c.r > reach {
				continue
			}
			t := f.cracks[0]
			if c.stage2 {
				t = f.cracks[1]
			}
			if t.ID == 0 {
				continue
			}
			y := r.y
			if e.Surface != nil {
				y, _ = e.Surface(c.x, r.y, c.z) // down in the crater
			}
			if on := e.ground([3]float64{r.x, r.y, r.z}, 8); on != nil {
				y = r.y + on.Rise(c.x, c.z, r.y) // and up the hill (#506)
			}
			y += float64(decalLift) + e.LiftAt(c.x, c.z)
			flatTurned(t, c.x, y, c.z, c.size, c.size, c.turn, rl.NewColor(255, 255, 255, a))
		}
	}
	sc := tunedMarks.Scorch
	base, _ := HexColour(sc.Colour)
	for i := range e.scorches {
		s := &e.scorches[i]
		laid := s.laid()
		if laid <= 0 {
			continue
		}
		y := s.from[1] + float64(decalLift)*1.5
		turn := math.Atan2(s.dirZ, s.dirX)
		on := e.ground(s.from, 16)
		high := func(x, z float64) float64 { return y + on.Rise(x, z, s.from[1]) } // #506
		// Each part fades on its own clock, from when it was laid.
		s.pieces(func(from, to, share float64) {
			mid := (from + to) / 2
			flatTurned(rl.Texture2D{}, s.from[0]+s.dirX*mid, high(s.from[0]+s.dirX*mid, s.from[2]+s.dirZ*mid), s.from[2]+s.dirZ*mid, to-from, sc.WidthBlocks, turn, WithShare(base, sc.Opacity*share))
		})
		for _, sp := range s.speckles {
			along := sp[0] * s.length
			if along > laid {
				continue
			}
			share := scorchShare(s.age, sp[0]*s.growFor)
			if share <= 0 {
				continue
			}
			x := s.from[0] + s.dirX*along - s.dirZ*sp[1]*sc.WidthBlocks
			z := s.from[2] + s.dirZ*along + s.dirX*sp[1]*sc.WidthBlocks
			sc2 := speckleColour(s, sp[0])
			sc2.A = uint8(math.Round(255 * share))
			w := sc.SpeckleBlocks * sp[2]
			flatTurned(rl.Texture2D{}, x, high(x, z)+0.002, z, w, w, turn, sc2)
		}
	}
}

// flatTurned draws a flat rectangle on the ground about a middle, long
// along a turn (radians from +X toward +Z) and wide across it, with a
// picture or (with none) in its colour alone.
func flatTurned(t rl.Texture2D, x, y, z, long, wide, turn float64, c rl.Color) {
	cs, sn := math.Cos(turn), math.Sin(turn)
	lx, lz := cs*long/2, sn*long/2
	wx, wz := -sn*wide/2, cs*wide/2
	// With no picture, the plain white one: a quad drawn after another
	// picture would otherwise take that picture.
	id := t.ID
	if id == 0 {
		id = rl.GetTextureIdDefault()
	}
	rl.SetTexture(id)
	rl.Begin(rl.Quads)
	rl.Color4ub(c.R, c.G, c.B, c.A)
	rl.Normal3f(0, 1, 0)
	corners := [4][3]float64{{x - lx - wx, y, z - lz - wz}, {x - lx + wx, y, z - lz + wz}, {x + lx + wx, y, z + lz + wz}, {x + lx - wx, y, z + lz - wz}}
	uv := [4][2]float32{{0, 0}, {0, 1}, {1, 1}, {1, 0}}
	for i, p := range corners {
		rl.TexCoord2f(uv[i][0], uv[i][1])
		rl.Vertex3f(float32(p[0]), float32(p[1]), float32(p[2]))
	}
	rl.End()
	rl.SetTexture(0)
}

// drawRipple draws the lifted tops of a ripple's squares: each top in its
// block's picture, with its sides, so no gap shows under it.
func (e *Effects) drawRipple(w *ripple, tex rl.Texture2D) {
	for _, q := range w.squares {
		lift := float32(w.liftAt(q.d))
		if lift <= 0 || !q.block.Known() || q.block == world.Air {
			continue
		}
		u0, v0, u1, v1 := atlas.UV(q.block.Tile(world.FaceTop))
		su0, sv0, su1, sv1 := atlas.UV(q.block.Tile(world.FaceSide))
		// The part of the block's picture this square shows.
		fx := q.x - float32(math.Floor(float64(q.x)))
		fz := q.z - float32(math.Floor(float64(q.z)))
		tu0, tu1 := u0+(u1-u0)*fx, u0+(u1-u0)*(fx+w.side)
		tv0, tv1 := v0+(v1-v0)*fz, v0+(v1-v0)*(fz+w.side)
		x0, z0, x1, z1 := q.x, q.z, q.x+w.side, q.z+w.side
		y0, y1 := q.y, q.y+lift
		rl.SetTexture(tex.ID)
		rl.Begin(rl.Quads)
		rl.Color4ub(255, 255, 255, 255)
		rl.Normal3f(0, 1, 0)
		rl.TexCoord2f(tu0, tv0)
		rl.Vertex3f(x0, y1, z0)
		rl.TexCoord2f(tu0, tv1)
		rl.Vertex3f(x0, y1, z1)
		rl.TexCoord2f(tu1, tv1)
		rl.Vertex3f(x1, y1, z1)
		rl.TexCoord2f(tu1, tv0)
		rl.Vertex3f(x1, y1, z0)
		// The sides, a thin strip of the side picture's top, a little
		// darker as the land's sides are.
		sh := su0 + (su1-su0)*w.side
		sv := sv0 + (sv1-sv0)*(lift)
		rl.Color4ub(205, 205, 205, 255)
		for _, s := range [4][4]float32{{x0, z0, x1, z0}, {x1, z0, x1, z1}, {x1, z1, x0, z1}, {x0, z1, x0, z0}} {
			rl.TexCoord2f(su0, sv0)
			rl.Vertex3f(s[0], y1, s[1])
			rl.TexCoord2f(su0, sv)
			rl.Vertex3f(s[0], y0, s[1])
			rl.TexCoord2f(sh, sv)
			rl.Vertex3f(s[2], y0, s[3])
			rl.TexCoord2f(sh, sv0)
			rl.Vertex3f(s[2], y1, s[3])
		}
		rl.End()
		rl.SetTexture(0)
	}
}

// beginSeeThrough starts the usual see-through blending, but keeps the
// opacity that is already in the frame: a see-through mark drawn into a
// render texture (a playground picture, a layer) would otherwise leave
// the frame itself see-through there. End it with rl.EndBlendMode.
func beginSeeThrough() {
	rl.SetBlendFactorsSeparate(rl.SrcAlpha, rl.OneMinusSrcAlpha, rl.One, rl.OneMinusSrcAlpha, rl.FuncAdd, rl.FuncAdd)
	rl.BeginBlendMode(rl.BlendCustomSeparate)
}

// beginGlow starts blending that adds light, keeping the frame's opacity
// as it is. End it with rl.EndBlendMode.
func beginGlow() {
	rl.SetBlendFactorsSeparate(rl.SrcAlpha, rl.One, rl.Zero, rl.One, rl.FuncAdd, rl.FuncAdd)
	rl.BeginBlendMode(rl.BlendCustomSeparate)
}
