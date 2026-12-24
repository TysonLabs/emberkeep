package wildlife

import "math"

// What an animal on the ground does besides walking, grazing and fleeing:
// it curls up, sits, pounces and sniffs, and its young follow it in a row.
// A kind's data says which of these it does.

// posture is how an animal wants to hold itself. ease brings it there.
type posture struct {
	curl, sit, low float64 // as Animal.Curl, Sit and Low
	look, pitch    float64
	lift           float64 // off the ground, in blocks
}

const (
	// sitPitch is how far a kind that sits as a habit tips back, in
	// radians: its legs are placed for it (pose.go).
	sitPitch = 0.5
	// peek is how far one that is curled up opens to look out, and
	// peekTime how long it looks.
	peek, peekTime = 0.45, 1.8
	// watchBlocks is how near a keeper is watched by one that sits.
	watchBlocks = 24
	// farLook is how far round a head turns.
	farLook = 1.9
)

// The parts of a pounce, in seconds: it creeps, leaps and looks for what
// was never there. It leaps leapBlocks forwards and leapHigh up.
const (
	creepTime, leapTime, huntTime = 1.1, 0.5, 1.3
	leapBlocks, leapHigh          = 2.4, 0.9
)

// ease moves the animal towards a posture.
func (a *Animal) ease(p posture, dt float64) {
	to := func(v *float64, want, perSecond float64) {
		*v += math.Copysign(math.Min(math.Abs(want-*v), perSecond*dt), want-*v)
	}
	to(&a.Curl, p.curl, 4)
	to(&a.Sit, p.sit, 2.5)
	to(&a.Low, p.low, 4)
	to(&a.haste, boolTo(a.st == fleeing), 4)
	a.Look += (p.look - a.Look) * math.Min(1, 6*dt)
	if a.Kind.Move != Hop { // a hop has a pitch of its own
		a.Pitch += (p.pitch + sitPitch*p.sit - a.Pitch) * math.Min(1, 10*dt)
	}
}

// Curled says whether it is rolling itself up, or is a ball.
func (a *Animal) Curled() bool { return a.st == curled }

// curlUp rolls the animal up until it feels safe.
func (a *Animal) curlUp() {
	a.st = curled
	a.timer = peekTime + a.rng.in(1.5, 3)
}

// sitDown makes it sit for a while.
func (a *Animal) sitDown() {
	a.st = sitting
	a.timer = a.rng.in(5, 9)
}

// pickHabit chooses what an animal that has just stopped does.
func (a *Animal) pickHabit(land Terrain) {
	if len(a.Kind.Habits) == 0 {
		return
	}
	roll := a.rng.float()
	for _, h := range a.Kind.Habits {
		if roll -= h.Share; roll >= 0 {
			continue
		}
		switch {
		case h.Do == Sit:
			a.sitDown()
		case h.Do == Sniff:
			a.st = sniffing
			a.timer = a.rng.in(2, 4)
		case h.Do == Pounce && a.mayLeap(land):
			a.st = pouncing
			a.timer = creepTime + leapTime + huntTime
		}
		return
	}
}

// mayLeap says whether the ground ahead is level and free as far as a leap
// goes.
func (a *Animal) mayLeap(land Terrain) bool {
	for d := 0.5; d <= leapBlocks+0.5; d += 0.5 {
		x, z := int(math.Floor(a.Pos[0]+math.Cos(a.Yaw)*d)), int(math.Floor(a.Pos[2]+math.Sin(a.Yaw)*d))
		if c := land.Column(x, z); !a.mayStand(c, a.ground) || float64(c.Ground) != a.ground || !land.allowed(x, z) {
			return false
		}
	}
	return true
}

// act goes on with a habit, or with being a ball, and gives the posture for
// it.
func (a *Animal) act(land Terrain, k Keeper, running bool, dt float64) (p posture) {
	a.timer -= dt
	switch a.st {
	case curled:
		p.curl = 1
		a.Head = 0
		scared := a.frightened(k, running)
		if running && scared {
			a.timer = math.Max(a.timer, peekTime+1)
		}
		if a.timer < peekTime {
			p.curl = peek // a nose comes out, and sniffs
			p.look = 0.5 * math.Sin(a.Clock*2.6)
			a.Head = 0.1 * math.Sin(a.Clock*20)
		}
		if a.timer <= 0 {
			if scared {
				a.trust = a.rng.in(12, 20) // whoever it is stands still and is kind
			}
			a.rest()
			a.timer = 0.7
		}
	case sitting:
		p.sit = 1
		p.look = a.watch(k)
		a.Head = 0.08 * math.Sin(a.Clock*0.9)
		if a.timer <= 0 {
			a.rest()
			a.timer = 0.8
		}
	case sniffing:
		p.look = 0.55 * math.Sin(a.Clock*2.1)
		a.Head = 0.3 + 0.08*math.Sin(a.Clock*21)
		if a.timer <= 0 {
			a.rest()
		}
	case pouncing:
		since := creepTime + leapTime + huntTime - a.timer
		switch {
		case since < creepTime:
			p.low, p.pitch = 1, -0.06
			a.Head = -0.1
		case since < creepTime+leapTime:
			u := (since - creepTime) / leapTime
			a.step(land, leapBlocks/leapTime*dt)
			p.lift = leapHigh * math.Sin(math.Pi*u)
			p.pitch = 0.9 * math.Cos(math.Pi*u)
			a.Head = 0.5 * u
		case a.timer > 0:
			p.low, p.pitch = 0.5, -0.2 // its nose in the grass, its tail in the air
			p.look = 0.4 * math.Sin(a.Clock*7)
			a.Head = 0.5 + 0.15*math.Sin(a.Clock*12)
		default:
			a.rest()
			a.Head = 0
		}
	}
	return p
}

// watch is where one that sits looks: at a keeper who is near, and
// otherwise about, now over one shoulder and now over the other.
func (a *Animal) watch(k Keeper) float64 {
	dx, dz := k.Pos[0]-a.Pos[0], k.Pos[2]-a.Pos[2]
	if math.Hypot(dx, dz) < watchBlocks {
		to := math.Remainder(math.Atan2(dz, dx)-a.Yaw, 2*math.Pi)
		return math.Max(-farLook, math.Min(farLook, to))
	}
	switch s := math.Sin(a.Clock * 0.9); {
	case s > 0.5:
		return farLook * 0.8
	case s < -0.6:
		return -farLook * 0.8
	}
	return 0
}

// row puts the young of a group in a row behind the first of it.
func (g *group) row(land Terrain) {
	first := g.animals[0]
	r := first.Kind.Row
	if r == nil {
		return
	}
	x, z := math.Cos(first.Yaw), math.Sin(first.Yaw)
	for j, a := range g.animals[1:] {
		a.Size = r.Size
		a.Yaw = first.Yaw
		a.home = first.home
		d := r.GapBlocks * float64(j+1)
		px, pz := first.Pos[0]-x*d, first.Pos[2]-z*d
		if c := land.Column(int(math.Floor(px)), int(math.Floor(pz))); a.mayStand(c, first.ground) && land.allowed(int(math.Floor(px)), int(math.Floor(pz))) {
			a.ground = float64(c.Ground)
			a.Pos = [3]float64{px, a.ground, pz}
		} else {
			a.ground = first.ground
			a.Pos = first.Pos // it steps out from under the first
		}
	}
}

// line has each of a group that walks in a row follow the one before it,
// and the first wait a while for the last. After that it goes on, as far
// as it likes, until the last has caught up again: it may be fenced in.
func (g *group) line(dt float64) {
	if len(g.animals) < 2 || g.animals[0].Kind.Row == nil {
		return
	}
	first, last := g.animals[0], g.animals[len(g.animals)-1]
	for i, a := range g.animals[1:] {
		a.lead = g.animals[i]
	}
	behind := math.Hypot(first.Pos[0]-last.Pos[0], first.Pos[2]-last.Pos[2])
	if most := first.Kind.Row.GapBlocks*float64(len(g.animals)) + 1; behind <= most {
		g.waited = 0
	} else if behind < 2*lostBlocks && g.waited < waitTime {
		g.waited += dt
		if first.st == going {
			first.rest()
		}
	}
}

// waitTime is how long the first waits for the last, in seconds.
const waitTime = 12

// lostBlocks is how far behind a young one still follows. One further
// behind goes about by itself, near where the first does.
const lostBlocks = 10

// follow moves a young one after the one it follows, for walk. It gives the
// speed to step at.
func (a *Animal) follow(dt float64) float64 {
	if a.lead == nil || a.st != idle && a.st != going && a.st != sniffing {
		return 0
	}
	a.home = a.lead.home
	dx, dz := a.lead.Pos[0]-a.Pos[0], a.lead.Pos[2]-a.Pos[2]
	d, gap := math.Hypot(dx, dz), a.Kind.Row.GapBlocks
	if d > lostBlocks {
		return 0
	}
	if d < gap*1.15 {
		if a.st == going {
			a.rest()
			a.Head = 0
		}
		a.timer = math.Max(a.timer, 0.3) // it goes when the one before it goes
		return 0
	}
	a.st = going
	a.Yaw = turnTo(a.Yaw, math.Atan2(dz, dx), 6*dt)
	return a.Kind.SpeedBlocksS * math.Min(1.8, d/gap)
}
