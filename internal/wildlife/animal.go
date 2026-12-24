package wildlife

import (
	"math"

	"github.com/TysonLabs/emberkeep/internal/world"
)

// state is what an animal is doing.
type state uint8

const (
	idle     state = iota // grazing, perched or resting
	going                 // going somewhere at its own pace
	fleeing               // getting away from a keeper
	flying                // a bird in the air
	curled                // rolled up, waiting
	sitting               // on its haunches, looking about
	pouncing              // creeping up on nothing, leaping, and looking for it
	sniffing              // its nose along the ground
)

// Animal is one animal. The drawing reads its place, its heading and the
// angles of its parts; the herd moves it.
type Animal struct {
	Kind      *Kind
	KindIndex int // which of the tuning's kinds
	Tint      int // which of its kind's tints it wears
	// Pos is the middle of its feet, in blocks, and Yaw the way it faces:
	// 0 looks along +x, and a quarter turn along +z. Pitch tips its nose
	// up (above 0) or down.
	Pos        [3]float64
	Yaw, Pitch float64
	// The angles its parts are turned by, in radians: Legs swings the
	// front legs forwards and the back legs back, Wings lifts both wings,
	// Tail sways it to one side and Head dips it.
	Legs, Wings, Tail, Head float64
	// How far it is in each pose, from 0 to 1 (pose.go): rolled up,
	// sitting, and creeping low. Look turns its head to one side: above 0
	// is to its right.
	Curl, Sit, Low, Look float64
	// Size is 1 for a grown animal, and less for a young one.
	Size float64
	// Shine is how brightly it glows, from 0 to 1, for a kind that glows.
	Shine float64
	// Clock is its own time in seconds, for its animation.
	Clock float64
	// Gone says it has left: flown off, or dived into a pond.
	Gone bool

	st     state
	rng    rnd
	timer  float64    // seconds left of resting
	home   [2]float64 // where it goes about, across the ground
	target [3]float64 // where it is going
	ground float64    // the height of the ground under it
	lift   float64    // how high a hop has it off the ground
	hop    float64    // how far through a hop, from 0 to 1
	vel    [3]float64 // a bird in the air: its speed
	climb  float64    // a bird taking off: the height it climbs to
	leave  float64    // a bird in the air: how far from home it is gone
	hears  bool       // it listens to a hum (listen.go), at to
	to     [3]float64
	check  float64 // seconds until a perched bird looks at its perch again
	lead   *Animal // in a row: the one it follows
	haste  float64 // from 0 to 1, how much it is running for it: its tail
	trust  float64 // seconds it goes on, though a keeper stands by
}

// newAnimal places an animal of a kind in a column.
func newAnimal(k *Kind, index int, c Column, x, z int, seed uint64) *Animal {
	a := &Animal{Kind: k, KindIndex: index, Size: 1, rng: rnd{seed}}
	a.Tint = a.rng.intn(len(k.Tints))
	a.Pos = [3]float64{float64(x) + a.rng.in(0.25, 0.75), float64(c.Ground), float64(z) + a.rng.in(0.25, 0.75)}
	a.Yaw = a.rng.in(0, 2*math.Pi)
	a.Clock = a.rng.in(0, 10)
	a.home = [2]float64{a.Pos[0], a.Pos[2]}
	a.ground = float64(c.Ground)
	a.timer = a.rng.in(0, 3)
	switch k.Move {
	case Fly:
		a.Pos[1] = float64(c.Perch)
		a.ground = a.Pos[1]
	case Flutter:
		a.Pos[1] += a.rng.in(k.HeightBlocks[0], k.HeightBlocks[1])
		a.target = a.Pos
	case Swim:
		a.Pos[1] = a.swimHeight(c)
		a.target = a.Pos
	}
	return a
}

// swimHeight is the height a fish swims at in a column of water.
func (a *Animal) swimHeight(c Column) float64 {
	k := a.Kind
	y := float64(c.Ground) - a.rng.in(k.HeightBlocks[0], k.HeightBlocks[1])
	return math.Max(y, float64(c.Bed)+0.3)
}

// frightened says whether a keeper frightens the animal now.
func (a *Animal) frightened(k Keeper, running bool) bool {
	reach := a.Kind.ShyBlocks
	if running {
		reach = a.Kind.WaryBlocks
	}
	if reach <= 0 || math.Abs(k.Pos[1]-a.Pos[1]) > reach+4 {
		return false
	}
	return math.Hypot(a.Pos[0]-k.Pos[0], a.Pos[2]-k.Pos[2]) < reach
}

// away gives the heading from a keeper to the animal, a little turned.
func (a *Animal) away(k Keeper) float64 {
	return math.Atan2(a.Pos[2]-k.Pos[2], a.Pos[0]-k.Pos[0]) + a.rng.in(-0.5, 0.5)
}

// update moves the animal on by dt seconds. It says whether a bird took
// off just now, so its group goes with it.
func (a *Animal) update(land Terrain, k Keeper, running bool, dt float64) (tookOff bool) {
	a.Clock += dt
	if a.listen(dt) {
		return false
	}
	switch a.Kind.Move {
	case Hop, Run:
		a.walk(land, k, running, dt)
	case Fly:
		return a.fly(land, k, running, dt)
	case Flutter:
		a.flutter(land, k, running, dt)
	case Swim:
		a.swim(land, k, running, dt)
	}
	return false
}

// rest makes the animal stop for a while.
func (a *Animal) rest() {
	a.st = idle
	a.timer = a.rng.in(1.5, 5)
}

// hopTime is how long one hop takes, in seconds, and hopHeight how high
// it goes, in blocks.
const hopTime, hopHeight = 0.34, 0.35

// walk is an animal on the ground: it rests, goes about near home, and
// flees.
func (a *Animal) walk(land Terrain, k Keeper, running bool, dt float64) {
	kind := a.Kind
	a.trust = math.Max(0, a.trust-dt)
	if a.st != fleeing && a.st != curled && (running || a.trust == 0) && a.frightened(k, running) {
		if kind.Fright == CurlUp {
			a.curlUp()
		} else {
			a.st = fleeing
			a.Yaw = a.away(k)
		}
	}
	speed := a.follow(dt)
	var p posture
	switch a.st {
	case curled, sitting, pouncing, sniffing:
		p = a.act(land, k, running, dt)
	case idle:
		a.timer -= dt
		// Grazing: the head goes down and up now and then.
		a.Head = 0.5 * math.Max(0, math.Sin(a.Clock*1.3))
		if a.timer <= 0 {
			r := a.rng.in(0, kind.WanderBlocks)
			t := a.rng.in(0, 2*math.Pi)
			a.target = [3]float64{a.home[0] + r*math.Cos(t), 0, a.home[1] + r*math.Sin(t)}
			a.st = going
		}
	case going:
		dx, dz := a.target[0]-a.Pos[0], a.target[2]-a.Pos[2]
		if speed > 0 {
			break // it follows another
		}
		if math.Hypot(dx, dz) < 0.3 {
			a.rest()
			a.pickHabit(land)
			break
		}
		a.Yaw = turnTo(a.Yaw, math.Atan2(dz, dx), 6*dt)
		speed = kind.SpeedBlocksS
	case fleeing:
		far := math.Max(kind.WaryBlocks, kind.ShyBlocks*2) * 1.3
		if math.Hypot(a.Pos[0]-k.Pos[0], a.Pos[2]-k.Pos[2]) > far {
			a.home = [2]float64{a.Pos[0], a.Pos[2]}
			a.rest()
			if kind.habit(Sit) {
				a.sitDown() // and looks back at who that was
			}
			break
		}
		a.Yaw = turnTo(a.Yaw, a.away(k), 3*dt)
		speed = kind.FleeSpeedBlocksS
	}
	if speed > 0 {
		a.step(land, speed*dt)
	}
	if a.Gone {
		return
	}
	a.Head *= boolTo(a.st == idle || a.st >= curled)
	if kind.Move == Hop {
		// A hop, once started, is finished, so it never stops in the air.
		if speed > 0 || a.hop > 0 {
			a.hop += dt / hopTime
			if a.hop >= 1 {
				a.hop -= math.Floor(a.hop)
				if speed == 0 {
					a.hop = 0
				}
			}
		}
		a.lift = hopHeight * math.Sin(math.Pi*a.hop)
		a.Legs = 0.6 * math.Sin(2*math.Pi*a.hop)
		a.Pitch = -0.25 * math.Cos(math.Pi*a.hop) * boolTo(a.hop > 0)
	} else {
		a.lift = p.lift
		gait := speed / 0.9 * 2 * math.Pi // a stride of about 0.9 blocks
		a.hop += gait * dt / (2 * math.Pi)
		a.Legs = 0.55 * math.Sin(2*math.Pi*a.hop) * math.Min(1, speed/math.Max(kind.SpeedBlocksS, 0.1))
	}
	a.Tail = 0.3 * math.Sin(a.Clock*3)
	a.ease(p, dt)
	want := a.ground + a.lift
	a.Pos[1] += (want - a.Pos[1]) * math.Min(1, dt*14)
	if math.Abs(want-a.Pos[1]) < 0.02 {
		a.Pos[1] = want
	}
}

// mayStand says whether the animal may step into a column from height y. One
// that keeps its own hours goes on natural ground only, never on what
// somebody built.
func (a *Animal) mayStand(c Column, y float64) bool {
	return walkable(c, y) && (a.Kind.When != ByHours || natural(c.Surface))
}

// step moves a ground animal forwards by d blocks, if the ground lets it.
func (a *Animal) step(land Terrain, d float64) {
	// A fleeing deer can cover a little over one block in the longest
	// frame the game passes us. Look at every column along that distance,
	// rather than letting it skip a narrow cliff, pond or strip of fog.
	n := max(1, int(math.Ceil(d/0.5)))
	d /= float64(n)
	for range n {
		nx, nz := a.Pos[0]+math.Cos(a.Yaw)*d, a.Pos[2]+math.Sin(a.Yaw)*d
		cx, cz := int(math.Floor(nx)), int(math.Floor(nz))
		if cx != int(math.Floor(a.Pos[0])) || cz != int(math.Floor(a.Pos[2])) {
			c := land.Column(cx, cz)
			if a.st == fleeing && a.Kind.Has(Shore) && c.OK && c.Surface == world.Water {
				a.Gone = true // a frog dives into the pond
				return
			}
			if !a.mayStand(c, a.ground) || !land.allowed(cx, cz) {
				// Blocked: turn and try another way.
				if a.rng.float() < 0.5 {
					a.Yaw += math.Pi / 2
				} else {
					a.Yaw -= math.Pi / 2
				}
				if a.st == going {
					a.rest()
				}
				return
			}
			a.ground = float64(c.Ground)
		}
		a.Pos[0], a.Pos[2] = nx, nz
	}
}

// takeOff sends a perched bird into the air, away from a keeper.
func (a *Animal) takeOff(k Keeper) {
	kind := a.Kind
	a.st = flying
	a.Yaw = a.away(k)
	v := kind.FleeSpeedBlocksS
	a.vel = [3]float64{math.Cos(a.Yaw) * v, 0, math.Sin(a.Yaw) * v}
	a.climb = a.Pos[1] + a.rng.in(10, 18)
	a.leave = 80
	a.home = [2]float64{a.Pos[0], a.Pos[2]}
}

// fly is a bird: perched, it looks about and pecks; frightened, or with its
// perch gone, it takes off and flies away, and is gone.
func (a *Animal) fly(land Terrain, k Keeper, running bool, dt float64) bool {
	if a.st != flying {
		a.Wings = 0
		a.Pitch = 0
		a.Head = 0.6 * math.Max(0, math.Sin(a.Clock*2.1)*math.Sin(a.Clock*0.7))
		a.timer -= dt
		if a.timer <= 0 {
			a.Yaw += a.rng.in(-1.2, 1.2)
			a.timer = a.rng.in(1, 4)
		}
		a.check -= dt
		lost := false
		if a.check <= 0 {
			a.check = 0.5
			c := land.Column(int(math.Floor(a.Pos[0])), int(math.Floor(a.Pos[2])))
			lost = float64(c.Perch) != a.Pos[1]
		}
		if lost || a.frightened(k, running) {
			a.takeOff(k)
			return true
		}
		return false
	}
	// In the air.
	if a.climb > 0 {
		a.vel[1] = math.Min(4, (a.climb-a.Pos[1])*1.5)
		if a.Pos[1] >= a.climb-0.1 {
			a.climb, a.vel[1] = 0, 0
		}
	}
	for i := range a.Pos {
		a.Pos[i] += a.vel[i] * dt
	}
	a.Wings = 0.9 * math.Sin(a.Clock*14)
	a.Pitch = 0.08 * a.vel[1]
	a.Head = 0
	if math.Hypot(a.Pos[0]-a.home[0], a.Pos[2]-a.home[1]) > a.leave {
		a.Gone = true
	}
	return false
}

// flutter is a butterfly or a firefly: it drifts from point to point above
// the ground near home, and away from a keeper who comes too near.
func (a *Animal) flutter(land Terrain, k Keeper, running bool, dt float64) {
	kind := a.Kind
	scared := a.frightened(k, running)
	speed := kind.SpeedBlocksS
	if scared {
		speed = kind.FleeSpeedBlocksS
	}
	d := [3]float64{a.target[0] - a.Pos[0], a.target[1] - a.Pos[1], a.target[2] - a.Pos[2]}
	dist := math.Sqrt(d[0]*d[0] + d[1]*d[1] + d[2]*d[2])
	if dist < 0.2 || (scared && a.st != fleeing) {
		a.st = going
		heading := a.rng.in(0, 2*math.Pi)
		r := a.rng.in(0, kind.WanderBlocks)
		x, z := a.home[0]+r*math.Cos(heading), a.home[1]+r*math.Sin(heading)
		if scared {
			a.st = fleeing
			away := a.away(k)
			x, z = a.Pos[0]+3*math.Cos(away), a.Pos[2]+3*math.Sin(away)
		}
		c := land.Column(int(math.Floor(x)), int(math.Floor(z)))
		if !c.OK {
			x, z = a.Pos[0], a.Pos[2]
			c = land.Column(int(math.Floor(x)), int(math.Floor(z)))
		}
		ground := a.Pos[1] - kind.HeightBlocks[0]
		if c.OK {
			ground = float64(c.Ground)
		}
		a.target = [3]float64{x, ground + a.rng.in(kind.HeightBlocks[0], kind.HeightBlocks[1]), z}
		return
	}
	if !scared && a.st == fleeing {
		a.st = going
	}
	step := math.Min(dist, speed*dt)
	for i := range a.Pos {
		a.Pos[i] += d[i] / dist * step
	}
	a.Yaw = turnTo(a.Yaw, math.Atan2(d[2], d[0]), 5*dt)
	a.Pos[1] += 0.25 * math.Sin(a.Clock*4) * dt // a bob as it drifts
	a.Wings = 1.0 * math.Sin(a.Clock*22)
	if kind.Glows {
		a.Shine = 0.35 + 0.65*math.Max(0, math.Sin(a.Clock*1.7+float64(a.Tint)))
	}
}

// swim is a fish: it swims from point to point in its pond, and darts away
// from a keeper who comes too near.
func (a *Animal) swim(land Terrain, k Keeper, running bool, dt float64) {
	kind := a.Kind
	scared := a.frightened(k, running)
	d := [3]float64{a.target[0] - a.Pos[0], a.target[1] - a.Pos[1], a.target[2] - a.Pos[2]}
	dist := math.Sqrt(d[0]*d[0] + d[1]*d[1] + d[2]*d[2])
	if dist < 0.2 || (scared && a.st != fleeing) {
		a.st = going
		for t := 0; t < 4; t++ {
			heading := a.rng.in(0, 2*math.Pi)
			r := a.rng.in(1, math.Max(1, kind.WanderBlocks))
			x, z := a.home[0]+r*math.Cos(heading), a.home[1]+r*math.Sin(heading)
			if scared {
				away := a.away(k)
				x, z = a.Pos[0]+4*math.Cos(away), a.Pos[2]+4*math.Sin(away)
			}
			if c, ok := land.fits(Water, int(math.Floor(x)), int(math.Floor(z))); ok {
				a.target = [3]float64{x, a.swimHeight(c), z}
				if scared {
					a.st = fleeing
				}
				return
			}
		}
		a.rest()
		a.target = a.Pos
		return
	}
	if !scared && a.st == fleeing {
		a.st = going
	}
	speed := kind.SpeedBlocksS
	if a.st == fleeing {
		speed = kind.FleeSpeedBlocksS
	}
	step := math.Min(dist, speed*dt)
	next := [3]float64{a.Pos[0] + d[0]/dist*step, a.Pos[1] + d[1]/dist*step, a.Pos[2] + d[2]/dist*step}
	if c := land.Column(int(math.Floor(next[0])), int(math.Floor(next[2]))); !c.OK || c.Surface != world.Water || next[1] < float64(c.Bed) {
		a.target = a.Pos // the way is not water: choose again
		return
	}
	a.Pos = next
	a.Yaw = turnTo(a.Yaw, math.Atan2(d[2], d[0]), 6*dt)
	a.Tail = 0.45 * math.Sin(a.Clock*(6+speed*2))
}

// turnTo turns a heading towards another by at most most radians.
func turnTo(from, to, most float64) float64 {
	d := math.Remainder(to-from, 2*math.Pi)
	if math.Abs(d) <= most {
		return to
	}
	return from + math.Copysign(most, d)
}

func boolTo(b bool) float64 {
	if b {
		return 1
	}
	return 0
}
