// Package physics moves a player through the world: gravity, jumping,
// collision with blocks, stepping up single blocks, and swimming.
//
// It advances in fixed ticks, so the same inputs always give the same
// movement. That lets a server run the same code later. It does not depend on
// a graphics library.
package physics

import (
	"math"

	"github.com/TysonLabs/emberkeep/internal/world"
)

// Tick is the length of one physics step, in seconds.
const Tick = 1.0 / 60

// The player's body, in blocks. One block is 0.5 m, so the player is just
// under 1.5 m tall and 0.5 m wide: short and sturdy. The eye is in the
// middle of the head. The character model in the client is sculpted to
// these sizes (pose.Standard).
const (
	Height    = 2.95
	HalfWidth = 0.5
	EyeHeight = 2.69
)

// Movement tuning. Distances are in blocks and times in seconds.
const (
	gravity     = 64.0  // downward acceleration in air
	maxHaste    = 2.0   // the most a haste makes of the speed (Input.Haste), as data/weapons allows
	maxHop      = 8.0   // the highest a move throws the body, in blocks (Input.Hop)
	jumpSpeed   = 18.5  // upward speed at the start of a jump: clears 2 blocks, not 3
	maxFall     = 110.0 // fastest fall
	walkSpeed   = 9.0
	sprintSpeed = 14.0
	stepHeight  = 1.0 // the tallest ledge walked up without a jump

	// backFactor is the speed going straight backwards. People are slower
	// backwards than forwards.
	backFactor = 0.65

	// grip is how much of the gap to the wanted speed closes each tick. On
	// the ground the body is at a run, or stopped, in about a tenth of a
	// second: quick, as in an action game, but not a jump in speed.
	groundGrip = 0.30
	stopGrip   = 0.34

	// A dodge roll is a short burst along the ground, faster than a sprint.
	rollTime  = 0.42 // seconds a roll lasts
	rollSpeed = 19.0
	rollWait  = 1.3 // seconds from the start of one roll to the next
	rollGrip  = 0.5
	airGrip   = 0.04
	waterGrip = 0.10

	wadeFactor   = 0.8  // speed with feet in water
	swimFactor   = 0.6  // speed when swimming
	waterGravity = 14.0 // sinking acceleration
	swimPush     = 50.0 // upward acceleration while swimming up
	waterDrag    = 0.92 // vertical speed kept each tick in water
	maxSink      = 6.0
	maxSwimUp    = 7.0
	// climbOutReach is how far above the water surface the push out of
	// water lifts the feet: over a bank two blocks above the water, not three.
	climbOutReach = 2.4

	// liftKept is how much of the eye's lag behind a step-up is left after
	// each tick. It turns the one-block snap of a step into a short glide.
	liftKept = 0.8

	// slideStep is the longest move tested in one go. It is under one block,
	// so a fast player cannot pass through a wall between checks.
	slideStep = 0.5
	// skin is how far a box may reach into a cell without touching it. It
	// absorbs rounding, so a player resting on a face is not inside it.
	skin = 1e-7
)

// Player is a body in the world. Pos is the centre of the feet.
type Player struct {
	Pos, Vel [3]float64 // x, y, z; y is up
	OnGround bool       // standing on a solid block
	Swimming bool       // in water to the waist or deeper

	againstWall bool    // the last sideways move was blocked
	lift        float64 // how far the eye still lags behind a recent step: below after a step up, above after a step down

	rolling  float64    // seconds left of a dodge roll
	rollWait float64    // seconds until the next roll may start
	rollDir  [2]float64 // the roll's direction over the ground, x and z

	hopping bool    // in the air from Input.Hop, until it lands
	hopFrom float64 // the height it left the ground at
}

// RollWait returns how much of the wait before the next roll is left: 1
// just after a roll starts, falling to 0 when a roll may start again.
func (p *Player) RollWait() float64 {
	return math.Max(0, math.Min(1, p.rollWait/rollWait))
}

// Rolling returns how far through a dodge roll the player is: above 0 and up
// to 1 during a roll, and 0 otherwise.
func (p *Player) Rolling() float64 {
	if p.rolling <= 0 {
		return 0
	}
	return math.Max(1e-9, 1-p.rolling/rollTime)
}

// RollDir gives the way the last dodge roll went over the ground, x and z.
func (p *Player) RollDir() [2]float64 { return p.rollDir }

// Input is what the player asks for during one tick.
type Input struct {
	Forward, Right float64 // -1 to 1 each
	Yaw            float64 // facing direction in radians; 0 looks along +X
	Jump, Sprint   bool
	Roll           bool // start a dodge roll, if one is allowed now
	// Push is a blow's forward step this tick, in blocks along x and z
	// (#235). It moves the body on the ground through the same collision
	// as walking: it stops at walls and slides along them, and it never
	// climbs. A tick of it that would leave the body over a drop taller
	// than PushDrop blocks is not made. It does nothing during a roll, in
	// water or in the air.
	Push     [2]float64
	PushDrop float64
	// Hop throws the body so many blocks up this tick, from the ground
	// (#480: a move that goes up). Until it lands, Push moves it in the
	// air as well. It does nothing during a roll, in water or in the air.
	Hop float64
	// AttackShare is the share of its speed the body keeps while an
	// attack clip plays (#339), a shield is raised or a creature's chill
	// holds (#578): above 0 and below 1 the walk, the sprint
	// and the steering in the air are that much slower. 0, 1 or more is
	// full speed: no attack. A dodge roll and swimming are never slowed.
	AttackShare float64
	// Sure says that water and muck round the feet do not slow the body: the
	// Bog-Walker Boots (#604). Swimming is as slow as ever.
	Sure bool
	// Haste is how many times its speed a body walks and sprints at (#480:
	// March!, Hurrah), above 1 up to maxHaste. Anything else is its own
	// speed. A dodge roll and swimming are never faster.
	Haste float64
	// Solids are the short-lived solid things near the body now (#480).
	Solids []Solid
}

// solid reports whether a cell stops the player, as a whole: where a body
// is first put (Spawn). The world's floor and its four outer walls are
// solid, so nobody can leave. Above the world is open. A block with fewer
// than half of its small cubes does not count (world.Firm). Moving bodies
// meet small cubes one by one (blocked).
func solid(w *world.World, x, y, z int) bool {
	if y < 0 || x < 0 || x >= world.WorldSizeX || z < 0 || z >= world.WorldSizeZ {
		return true
	}
	return w.Firm(x, y, z)
}

// blocked reports whether a player with feet at pos would overlap what is
// solid: a solid whole block, or a small cube of a solid block that holds
// pieces (chipped or built with a brush under a block), so the body stands
// on chipped ground at its height and meets the pieces it walks into.
func blocked(w *world.World, pos [3]float64) bool {
	return filled(w,
		[3]float64{pos[0] - HalfWidth + skin, pos[1] + skin, pos[2] - HalfWidth + skin},
		[3]float64{pos[0] + HalfWidth - skin, pos[1] + Height - skin, pos[2] + HalfWidth - skin})
}

// filled reports whether anything solid is in the box from lo to hi.
func filled(w *world.World, lo, hi [3]float64) bool {
	x0, x1 := int(math.Floor(lo[0])), int(math.Floor(hi[0]))
	y0, y1 := int(math.Floor(lo[1])), int(math.Floor(hi[1]))
	z0, z1 := int(math.Floor(lo[2])), int(math.Floor(hi[2]))
	for y := y0; y <= y1; y++ {
		for z := z0; z <= z1; z++ {
			for x := x0; x <= x1; x++ {
				if y < 0 || x < 0 || x >= world.WorldSizeX || z < 0 || z >= world.WorldSizeZ {
					return true // the world's floor and walls
				}
				if !w.At(x, y, z).Solid() {
					continue
				}
				part := w.PartAt(x, y, z)
				if part == nil || piecesIn(part, [3]int{x, y, z}, lo, hi) {
					return true
				}
			}
		}
	}
	return false
}

// piecesIn reports whether a block's pieces include one that overlaps the
// box from lo to hi, in blocks.
func piecesIn(part *world.Part, cell [3]int, lo, hi [3]float64) bool {
	var from, to [3]int
	for a := range from {
		from[a] = max(0, int(math.Floor((lo[a]-float64(cell[a]))*world.Parts)))
		to[a] = min(world.Parts-1, int(math.Floor((hi[a]-float64(cell[a]))*world.Parts)))
	}
	for y := from[1]; y <= to[1]; y++ {
		for z := from[2]; z <= to[2]; z++ {
			for x := from[0]; x <= to[0]; x++ {
				if part.Has(x, y, z) {
					return true
				}
			}
		}
	}
	return false
}

// supported reports whether the player has solid ground immediately below
// their feet. OnGround is cached for callers, but support can change between
// ticks when the player walks off a ledge or the world is edited.
func supported(w *world.World, pos [3]float64) bool {
	pos[1] -= 2 * skin
	return blocked(w, pos)
}

// extent returns how far the body reaches below and above Pos on an axis.
func extent(axis int) (lo, hi float64) {
	if axis == 1 {
		return 0, Height
	}
	return -HalfWidth, HalfWidth
}

// slide moves the player up to d along one axis and stops flush against the
// first solid block in the way. It reports whether it was stopped.
func (p *Player) slide(w *world.World, axis int, d float64) bool {
	for d != 0 {
		step := math.Max(-slideStep, math.Min(slideStep, d))
		d -= step
		next := p.Pos
		next[axis] += step
		if !blocked(w, next) {
			p.Pos = next
			continue
		}
		// The leading face crossed into a layer that holds something solid.
		// Put that face on the near side of the layer of small cubes it
		// entered (a whole block's side is one of those too), and back off a
		// layer at a time while that is still in something.
		lo, hi := extent(axis)
		if step > 0 {
			next[axis] = math.Floor((next[axis]+hi-skin)*world.Parts)/world.Parts - hi
		} else {
			next[axis] = (math.Floor((next[axis]+lo+skin)*world.Parts)+1)/world.Parts - lo
		}
		for i := 0; i <= world.Parts && (next[axis]-p.Pos[axis])*step >= 0; i++ {
			if !blocked(w, next) {
				p.Pos = next
				break
			}
			next[axis] -= math.Copysign(1.0/world.Parts, step)
		}
		return true
	}
	return false
}

// waterAt reports whether the point up above the feet is under water: in
// a block of water, below its surface (flowing water is shallower, #388).
func (p *Player) waterAt(w *world.World, up float64) bool {
	y := p.Pos[1] + up
	return y-math.Floor(y) < w.WaterHeight(int(math.Floor(p.Pos[0])), int(math.Floor(y)), int(math.Floor(p.Pos[2])))
}

// depth returns how far the feet are below the water surface. Call it only
// when the feet are in water.
func (p *Player) depth(w *world.World) float64 {
	x, z := int(math.Floor(p.Pos[0])), int(math.Floor(p.Pos[2]))
	y := int(math.Floor(p.Pos[1] + 0.2))
	top := float64(y)
	for ; w.At(x, y, z).Liquid(); y++ {
		top = float64(y) + w.WaterHeight(x, y, z)
	}
	return top - p.Pos[1]
}

// usable returns the input with anything that is not a finite number
// replaced by "no movement". One bad number would otherwise spread to the
// position and never leave it.
func usable(in Input) Input {
	for _, v := range []float64{in.Forward, in.Right, in.Yaw} {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return Input{Jump: in.Jump, Sprint: in.Sprint, Roll: in.Roll, Solids: in.Solids}
		}
	}
	for _, v := range []float64{in.Push[0], in.Push[1], in.PushDrop} {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			in.Push, in.PushDrop = [2]float64{}, 0
		}
	}
	if !(in.Hop > 0 && in.Hop <= maxHop) {
		in.Hop = 0
	}
	if !(in.AttackShare > 0 && in.AttackShare < 1) {
		in.AttackShare = 0 // NaN too: full speed
	}
	if !(in.Haste > 1 && in.Haste <= maxHaste) {
		in.Haste = 1
	}
	in.Forward = clamp(in.Forward, -1, 1)
	in.Right = clamp(in.Right, -1, 1)
	return in
}

// Step advances the player by one Tick.
func (p *Player) Step(w *world.World, in Input) {
	in = usable(in)
	p.carry(w, in.Solids)
	p.OnGround = p.stands(w, in.Solids)
	p.Swimming = p.waterAt(w, Height/2)
	wading := p.waterAt(w, 0.2)

	// Sideways: steer the current speed towards the wanted one.
	forward, right := in.Forward, in.Right
	if l := math.Hypot(forward, right); l > 1 {
		forward, right = forward/l, right/l
	}
	speed, grip := walkSpeed, airGrip
	if in.Sprint && forward > 0 {
		speed = sprintSpeed // there is no sprinting backwards or sideways
	}
	if forward < 0 {
		// Slower the more of the movement is backwards.
		back := -forward / math.Hypot(forward, right)
		speed *= 1 - (1-backFactor)*back
	}
	switch {
	case p.Swimming:
		speed, grip = speed*swimFactor, waterGrip
	case p.OnGround:
		grip = groundGrip
		if forward == 0 && right == 0 {
			grip = stopGrip
		}
		if wading && !in.Sure {
			speed *= wadeFactor
		}
	}
	if in.AttackShare > 0 && !p.Swimming {
		speed *= in.AttackShare // an attack plays: a slower walk (#339)
	}
	if !p.Swimming {
		speed *= in.Haste
	}
	sin, cos := math.Sincos(in.Yaw)
	wantX, wantZ := (cos*forward-sin*right)*speed, (sin*forward+cos*right)*speed

	// A dodge roll starts on the ground, goes the way the player is moving
	// or else the way they face, and cannot be steered or cut short.
	p.rollWait = math.Max(0, p.rollWait-Tick)
	p.rolling = math.Max(0, p.rolling-Tick)
	if p.Swimming {
		p.rolling = 0
	}
	if in.Roll && p.rollWait == 0 && p.OnGround && !p.Swimming {
		p.rollDir = [2]float64{cos, sin}
		if l := math.Hypot(wantX, wantZ); l > 0 {
			p.rollDir = [2]float64{wantX / l, wantZ / l}
		}
		p.rolling, p.rollWait = rollTime, rollWait
	}
	if p.rolling > 0 {
		wantX, wantZ, grip = p.rollDir[0]*rollSpeed, p.rollDir[1]*rollSpeed, rollGrip
		in.Jump = false
	}
	p.Vel[0] += (wantX - p.Vel[0]) * grip
	p.Vel[2] += (wantZ - p.Vel[2]) * grip

	// Up and down.
	if p.Swimming {
		p.Vel[1] -= waterGravity * Tick
		if in.Jump {
			p.Vel[1] += swimPush * Tick
		}
		p.Vel[1] = math.Max(-maxSink, math.Min(maxSwimUp, p.Vel[1]*waterDrag))
	} else {
		// A jump needs ground underfoot. The one exception gets a swimmer
		// out of the lake: pushing against a bank with feet still in water.
		switch {
		case in.Hop > 0 && p.OnGround && p.rolling == 0:
			// A tick's fall is taken off each tick's rise: half a tick more
			// speed makes up for it, and it rises Hop blocks.
			p.Vel[1] = math.Sqrt(2*gravity*in.Hop) + gravity*Tick/2
			p.hopping, p.hopFrom = true, p.Pos[1]
		case in.Jump && p.OnGround:
			p.Vel[1] = jumpSpeed
		case in.Jump && wading && p.againstWall:
			// Aim for a fixed height above the surface, however deep the
			// feet are, so repeated pushes cannot add up to a higher climb.
			p.Vel[1] = math.Sqrt(2 * gravity * (p.depth(w) + climbOutReach))
		}
		p.Vel[1] = math.Max(-maxFall, p.Vel[1]-gravity*Tick)
	}

	falling := p.Vel[1] < 0
	hit := p.fall(w, in.Solids, p.Vel[1]*Tick)
	p.OnGround = hit && falling
	if hit {
		p.Vel[1] = 0
	}
	p.lift *= liftKept
	p.walk(w, p.Vel[0]*Tick, p.Vel[2]*Tick, p.OnGround || p.Swimming)
	if p.OnGround || p.Swimming {
		p.hopping = false
	}
	if (p.OnGround || p.hopping) && !p.Swimming && !p.waterAt(w, 0.2) && p.rolling == 0 {
		drop := in.PushDrop
		if p.hopping {
			drop += math.Max(0, p.Pos[1]-p.hopFrom) // the drop is from where it left the ground
		}
		p.push(w, in.Solids, in.Push, drop)
	}
	p.meet(w, in.Solids)

	// Walking off a ledge no taller than a step: go straight down onto the
	// ground below instead of falling to it. Downhill is then as smooth as
	// uphill, and the player keeps their footing all the way.
	if p.OnGround && !p.Swimming && !p.stands(w, in.Solids) {
		edge := p.Pos
		p.fall(w, in.Solids, -stepHeight)
		if p.stands(w, in.Solids) {
			p.lift -= edge[1] - p.Pos[1] // the eye glides down after the body
		} else {
			p.Pos, p.OnGround = edge, false // a real drop: fall
		}
	}
}

// push makes a blow's forward step for one tick: slid along each axis
// like walking, so a wall stops it and it slides along the wall, but
// without walking's climb onto a step. If the body would then stand over a
// drop taller than drop blocks, the tick's step is not made: the body
// stays at the edge.
func (p *Player) push(w *world.World, solids []Solid, d [2]float64, drop float64) {
	if d == [2]float64{} {
		return
	}
	start := p.Pos
	p.slide(w, 0, d[0])
	p.slide(w, 2, d[1])
	if p.stands(w, solids) {
		return
	}
	below := *p
	below.fall(w, solids, -math.Max(0, drop))
	if !below.stands(w, solids) {
		p.Pos = start
	}
}

// walk makes the sideways move. When a block is in the way and canStep is
// set, it also tries the move one step higher, or less where there is no
// headroom for that, and keeps the first that gets further. That is what
// carries the player up half-metre steps and onto small cubes.
func (p *Player) walk(w *world.World, dx, dz float64, canStep bool) {
	start := p.Pos
	hitX, hitZ := p.slide(w, 0, dx), p.slide(w, 2, dz)

	if (hitX || hitZ) && canStep {
		flat := p.Pos
		// A whole step first, then lower ones by a small cube at a time: a
		// low step under a low lintel has no room to rise a whole one.
		stepped := false
		for rise := stepHeight; rise > 0 && !stepped; rise -= 1.0 / world.Parts {
			p.Pos = start
			p.slide(w, 1, rise) // as far as the headroom allows
			upX, upZ := p.slide(w, 0, dx), p.slide(w, 2, dz)
			p.slide(w, 1, -rise) // settle onto the step
			if stepped = travelled(start, p.Pos) > travelled(start, flat)+1e-9; stepped {
				hitX, hitZ = upX, upZ
				p.lift += math.Max(0, p.Pos[1]-start[1])
			}
		}
		if !stepped {
			p.Pos = flat
		}
	}

	if hitX {
		p.Vel[0] = 0
	}
	if hitZ {
		p.Vel[2] = 0
	}
	p.againstWall = hitX || hitZ
}

// travelled is the squared sideways distance between two positions.
func travelled(a, b [3]float64) float64 {
	dx, dz := b[0]-a[0], b[2]-a[2]
	return dx*dx + dz*dz
}

// Eye returns the position the player sees from. After a step up or down it
// trails the body for a moment, so walking on stairs does not jolt the view.
func (p *Player) Eye() (x, y, z float64) {
	return p.Pos[0], p.Pos[1] + EyeHeight - p.lift, p.Pos[2]
}

// Free moves the player to the nearest place the body fits: sideways into
// the world if it is outside, then straight up until it is clear of solid
// blocks. Use it after placing a player somewhere that may not be open.
func (p *Player) Free(w *world.World) {
	p.Pos[0] = clamp(p.Pos[0], HalfWidth, world.WorldSizeX-HalfWidth)
	p.Pos[1] = clamp(p.Pos[1], 0, maxStartHeight)
	p.Pos[2] = clamp(p.Pos[2], HalfWidth, world.WorldSizeZ-HalfWidth)
	// Nothing is solid above the world, so the climb ends there at the latest.
	for p.Pos[1] < world.WorldSizeY && blocked(w, p.Pos) {
		p.Pos[1] = math.Floor(p.Pos[1]) + 1
	}
}

// maxStartHeight is the highest Free leaves a player, in blocks.
const maxStartHeight = 100000

// clamp returns v held between lo and hi. A value that is not a number
// becomes lo.
func clamp(v, lo, hi float64) float64 {
	if !(v >= lo) {
		return lo
	}
	return math.Min(v, hi)
}

// Spawn returns a player standing still on the highest solid block at the
// column (x, z), clear of anything beside it. A column outside the world is
// moved to the nearest one inside.
func Spawn(w *world.World, x, z float64) Player {
	p := Player{Pos: [3]float64{x, 0, z}}
	p.Free(w) // into the world, so the column below can be read
	y := w.Ceiling(int(math.Floor(p.Pos[0])), int(math.Floor(p.Pos[2])))
	for y > 0 && !solid(w, int(math.Floor(p.Pos[0])), y-1, int(math.Floor(p.Pos[2]))) {
		y--
	}
	p.Pos[1] = float64(y)
	p.Free(w)
	return p
}

// maxCatchUp is the most game time one frame may add, in seconds. A longer
// pause (a dragged window, a slow frame) is dropped instead of replayed.
const maxCatchUp = 0.25

// Clock turns frames of any length into whole ticks.
type Clock struct {
	owed float64 // time not yet turned into ticks
}

// Advance adds a frame of dt seconds. It returns how many ticks to run now,
// and how far the game is into the next tick, from 0 up to 1. Draw that far
// between the last two tick results for smooth motion at any frame rate.
func (c *Clock) Advance(dt float64) (ticks int, into float64) {
	if dt > 0 { // a NaN or negative frame time adds nothing
		c.owed += math.Min(dt, maxCatchUp)
	}
	ticks = int(c.owed / Tick)
	c.owed -= float64(ticks) * Tick
	return ticks, c.owed / Tick
}

// FitsOpen reports whether the four corners of a player's footprint centred
// at (x, z) are on open ground. That is the whole footprint when the edge
// of open ground is straight. Where it has corners, give Confine a test
// that knows them.
func FitsOpen(x, z float64, open func(x, z float64) bool) bool {
	return open(x-HalfWidth, z-HalfWidth) && open(x+HalfWidth, z-HalfWidth) &&
		open(x-HalfWidth, z+HalfWidth) && open(x+HalfWidth, z+HalfWidth)
}

// Confine keeps the player on open ground after a Step. before is where the
// player was before the step, and fits says whether the whole footprint of
// a player centred at a place is on ground that may be stood on. A step that would take any part of the body off
// open ground is undone along the axis that left it, so the player slides
// along the edge. A player who was not on open ground to begin with is left
// alone, so that they can walk back.
func (p *Player) Confine(w *world.World, before [3]float64, fits func(x, z float64) bool) {
	if fits(p.Pos[0], p.Pos[2]) || !fits(before[0], before[2]) {
		return
	}
	after := *p
	switch {
	case fits(after.Pos[0], before[2]):
		p.Pos[2], p.Vel[2] = before[2], 0
	case fits(before[0], after.Pos[2]):
		p.Pos[0], p.Vel[0] = before[0], 0
	default:
		p.Pos[0], p.Pos[2], p.Vel[0], p.Vel[2] = before[0], before[2], 0, 0
	}
	if blocked(w, p.Pos) {
		// The ground is not the same height there: go back altogether.
		p.Pos, p.Vel = before, [3]float64{}
	}
}
