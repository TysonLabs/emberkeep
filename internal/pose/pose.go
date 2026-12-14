// Package pose animates a character: it turns how the body is moving into
// the angles of its joints. It draws nothing and does not depend on a
// graphics library.
//
// The movement is stylised, not simulated. A stride, a jump, a landing and a
// swimming stroke are each a simple curve, and the poses blend into one
// another over a short time so nothing snaps.
package pose

import "math"

// Body is the lengths of a character's bones, in blocks. A block is 0.5 m.
type Body struct {
	Thigh    float64 // hip to knee
	Shin     float64 // knee to ankle
	Foot     float64 // ankle to the sole
	Torso    float64 // hip to shoulder
	Neck     float64
	Head     float64 // the head is a cube this size
	UpperArm float64
	Forearm  float64
}

// Standard is the player's body: a human shape about six heads high, with
// long legs. It is 47 sixteenths of a block tall, which is just under
// 1.5 m. Its lengths are whole numbers of the small voxels the character is
// sculpted from. The physics body is this size.
var Standard = Body{Thigh: 11.0 / 16, Shin: 10.0 / 16, Foot: 2.0 / 16, Torso: 15.0 / 16, Neck: 1.0 / 16, Head: 8.0 / 16, UpperArm: 8.0 / 16, Forearm: 8.0 / 16}

// longLegs is the leg length the stride was first tuned for, in blocks.
const longLegs = 1.62

// HipHeight is the height of the hips above the ground when standing with
// straight legs.
func (b Body) HipHeight() float64 { return b.Thigh + b.Shin + b.Foot }

// Height is the height of the top of the head when standing.
func (b Body) Height() float64 { return b.HipHeight() + b.Torso + b.Neck + b.Head }

// EyeHeight is the height of the middle of the head when standing.
func (b Body) EyeHeight() float64 { return b.Height() - b.Head/2 }

// scale is how long the legs are next to the length the stride was tuned
// for. Shorter legs
// take shorter, quicker steps and bounce less high.
func (b Body) scale() float64 { return (b.Thigh + b.Shin) / longLegs }

// Side indexes for the paired limbs.
const (
	Right = 0
	Left  = 1
)

// Pose is one moment of the character. Angles are in radians.
type Pose struct {
	// Body is the body the pose is for.
	Body Body

	// Hips is the height of the hip joints above the feet of the body's
	// collision box, in blocks.
	Hips float64

	Lean  float64 // the torso tips forwards (positive) or back
	Roll  float64 // the torso tips to the character's right (positive) or left
	Twist float64 // the shoulders turn to the right (positive) of the hips

	HeadYaw   float64 // the head turns to the right (positive) of the torso
	HeadPitch float64 // the head tips up (positive) or down

	Hip    [2]float64 // the thigh swings forwards (positive) or back
	HipOut [2]float64 // the thigh swings out to its own side (positive)
	Knee   [2]float64 // the shin folds back; never negative
	Arm    [2]float64 // the upper arm swings forwards (positive) or back
	ArmOut [2]float64 // the upper arm lifts out to its own side; never negative
	Elbow  [2]float64 // the forearm folds forwards; never negative
	// Tumble is how far the whole body has turned forwards, head first,
	// about its middle: a dodge roll goes from 0 to a full turn.
	Tumble  float64
	Breath  float64    // 0 to 1: how full the chest is
	Blended [3]float64 // how much of the pose is walking, in the air, and swimming
}

// Input is what the body is doing this frame.
type Input struct {
	Forward float64 // speed along the way the body faces, in blocks a second
	Right   float64 // speed to the body's right
	Up      float64 // speed upwards
	Ground  bool    // standing on something
	Swim    bool    // deep enough in water to swim
	LookYaw float64 // where the eyes look, to the right of the way the body faces
	LookUp  float64 // where the eyes look, above level
	Roll    float64 // how far through a dodge roll: 0 for none, up to 1
}

// rollHeight is the height of the hips at the middle of a dodge roll, as a
// share of their standing height.
const rollHeight = 0.45

// Tuning. Speeds are in blocks a second and rates are per second.
const (
	jog         = 9.0  // the ordinary speed on foot
	strideBase  = 3.2  // length of a full stride (two steps) at a standstill, in blocks
	strideGain  = 0.18 // extra stride length for each block a second of speed
	hop         = 0.12 // how high the body bounces off the ground in each step, in blocks
	moveAt      = 2.0  // the speed at which the stride is at its full shape
	blendRate   = 10.0 // how fast one kind of movement blends into another
	leanRate    = 7.0  // how fast the torso follows a change of speed
	headRate    = 9.0  // how fast the head follows the eyes
	landFade    = 4.0  // how fast a landing crouch recovers
	hardLanding = 34.0 // the fall speed that gives the deepest crouch
	softLanding = 5.0  // a slower fall than this is only a step down
	breathRate  = 0.28 // breaths a second at rest
	maxHeadYaw  = 1.25
	maxHeadUp   = 0.7
)

// Animator carries a character's animation from frame to frame. The zero
// value is a character with the standard body, standing still.
type Animator struct {
	// Body is the body being animated. The zero value means Standard.
	Body Body

	phase  float64 // radians through the stride
	stroke float64 // radians through the swimming stroke
	breath float64 // radians through a breath
	moving float64 // 0 standing, 1 striding
	air    float64 // 0 on the ground, 1 in the air
	swim   float64 // 0 out of the water, 1 swimming
	land   float64 // 0 to 1: how hard the last landing was, fading
	crouch float64 // 0 to 1: how deep the landing crouch is; it chases land
	speed  float64 // smoothed speed over the ground
	ahead  float64 // smoothed share of the speed that is forwards, -1 to 1
	aside  float64 // smoothed share that is to the right, -1 to 1
	lean   float64
	roll   float64
	rise   float64 // smoothed upward speed, as -1 (falling fast) to 1 (rising fast)
	head   [2]float64
	fell   float64 // the downward speed on the last frame in the air
	dodge  float64 // how far through a dodge roll, 0 to 1
	wasAir bool
}

func finite(values ...float64) bool {
	for _, v := range values {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return false
		}
	}
	return true
}

func clamp(v, lo, hi float64) float64 { return math.Max(lo, math.Min(hi, v)) }

// toward moves a value towards a target at a rate, without passing it.
func toward(v, target, rate, dt float64) float64 {
	return v + (target-v)*(1-math.Exp(-rate*dt))
}

// Advance moves the animation on by dt seconds. A frame with a value that
// is not a finite number, or a dt that is not positive, is ignored. A long
// frame is taken as a tenth of a second.
func (a *Animator) Advance(in Input, dt float64) {
	if !finite(in.Forward, in.Right, in.Up, in.LookYaw, in.LookUp, in.Roll, dt) || dt <= 0 {
		return
	}
	dt = math.Min(dt, 0.1)
	speed := math.Hypot(in.Forward, in.Right)
	a.dodge = clamp(in.Roll, 0, 1)
	airborne := !in.Ground && !in.Swim

	// A landing: the faster the fall, the deeper the crouch.
	if a.wasAir && !airborne && !in.Swim && a.fell > softLanding {
		a.land = math.Max(a.land, clamp(0.45+0.55*(a.fell-softLanding)/(hardLanding-softLanding), 0, 1))
	}
	a.wasAir = airborne
	if airborne {
		a.fell = math.Max(0, -in.Up)
	} else {
		a.fell = 0
	}
	a.land = toward(a.land, 0, landFade, dt)
	a.crouch = toward(a.crouch, a.land, 22, dt)

	a.speed = toward(a.speed, speed, blendRate, dt)
	ahead, aside := 1.0, 0.0 // standing still counts as facing forwards
	if speed > 0.2 {
		ahead, aside = in.Forward/speed, in.Right/speed
	}
	a.ahead = toward(a.ahead, ahead, blendRate, dt)
	a.aside = toward(a.aside, aside, blendRate, dt)
	a.moving = toward(a.moving, clamp(speed/moveAt, 0, 1), blendRate, dt)
	// Leaving the ground is gentle. Meeting it is quick, as in life.
	if airborne {
		a.air = toward(a.air, 1, blendRate*1.4, dt)
	} else {
		a.air = toward(a.air, 0, blendRate*2.5, dt)
	}
	a.swim = toward(a.swim, b2f(in.Swim), blendRate*0.6, dt)
	a.rise = toward(a.rise, clamp(in.Up/12, -1, 1), blendRate, dt)

	// The stride runs with the distance covered, so feet do not slide. A
	// faster body takes longer strides.
	a.phase = math.Mod(a.phase+speed*dt/((strideBase+strideGain*speed)*a.body().scale())*2*math.Pi, 2*math.Pi)
	a.stroke = math.Mod(a.stroke+(0.55+0.09*speed)*dt*2*math.Pi, 2*math.Pi)
	a.breath = math.Mod(a.breath+breathRate*dt*2*math.Pi, 2*math.Pi)
	if a.moving < 0.02 && speed == 0 {
		a.phase = 0 // start the next walk from a standing pose
	}

	// The torso tips into the way it is going, more the faster it goes.
	a.lean = toward(a.lean, clamp(in.Forward*0.024, -0.12, 0.34), leanRate, dt)
	a.roll = toward(a.roll, clamp(in.Right*0.012, -0.14, 0.14), leanRate, dt)

	a.head[0] = toward(a.head[0], clamp(in.LookYaw, -maxHeadYaw, maxHeadYaw), headRate, dt)
	a.head[1] = toward(a.head[1], clamp(in.LookUp, -maxHeadUp, maxHeadUp), headRate, dt)
}

// ease turns a blend that starts suddenly into one that starts and ends
// gently. It takes and returns 0 to 1.
func ease(x float64) float64 {
	x = clamp(x, 0, 1)
	return x * x * (3 - 2*x)
}

func b2f(b bool) float64 {
	if b {
		return 1
	}
	return 0
}

// limbs is the pose of the paired limbs for one kind of movement.
type limbs struct {
	hip, hipOut, knee, arm, armOut, elbow [2]float64
	lean, twist                           float64
}

// mix adds a share of one set of limbs into another.
func (l *limbs) mix(o *limbs, share float64) {
	each := func(dst, src *[2]float64) {
		for i := range dst {
			dst[i] += (src[i] - dst[i]) * share
		}
	}
	each(&l.hip, &o.hip)
	each(&l.hipOut, &o.hipOut)
	each(&l.knee, &o.knee)
	each(&l.arm, &o.arm)
	each(&l.armOut, &o.armOut)
	each(&l.elbow, &o.elbow)
	l.lean += (o.lean - l.lean) * share
	l.twist += (o.twist - l.twist) * share
}

// stride is the pose on the ground: standing when moving is 0, and a walk
// or a run otherwise.
func (a *Animator) stride() limbs {
	var l limbs
	// Big swings and nearly straight limbs: a chunky, bouncy run.
	swing := clamp(0.35+0.05*a.speed, 0, 1.05) * a.moving // how far the thighs swing
	fold := clamp(0.3+0.035*a.speed, 0, 0.9) * a.moving   // how far the knee folds as the leg comes through
	for side := range l.hip {
		at := a.phase + float64(side)*math.Pi // the left leg is half a stride behind
		s, c := math.Sincos(at)
		l.hip[side] = swing * s * a.ahead
		l.hipOut[side] = swing * 0.45 * s * a.aside * (1 - 2*float64(side))
		// The knee folds while the leg swings through to the front, and
		// gives a little as it takes the weight.
		l.knee[side] = fold*math.Max(0, c) + 0.14*a.moving*math.Max(0, -c)
		// The arm goes with the opposite leg.
		l.arm[side] = -swing * 1.1 * s * a.ahead
		l.elbow[side] = 0.1 + a.moving*0.22 + 0.2*a.moving*math.Max(0, -s*a.ahead)
		l.armOut[side] = 0.06 + 0.04*a.moving
	}
	l.lean = a.lean
	l.twist = 0.28 * a.moving * math.Sin(a.phase) * a.ahead
	return l
}

// flight is the pose in the air: one knee up while rising, limbs spread and
// arms out for balance while falling.
func (a *Animator) flight() limbs {
	up, down := math.Max(0, a.rise), math.Max(0, -a.rise)
	var l limbs
	l.hip = [2]float64{0.25 + 0.5*up, 0.15 - 0.3*up}
	l.knee = [2]float64{0.45 + 0.75*up, 0.4 + 0.2*up}
	l.hipOut = [2]float64{0.06 + 0.14*down, 0.06 + 0.14*down}
	l.arm = [2]float64{-0.35*up + 0.2*down, 0.3*up + 0.2*down}
	l.armOut = [2]float64{0.25 + 0.75*down, 0.25 + 0.75*down}
	l.elbow = [2]float64{0.55 - 0.2*down, 0.55 - 0.2*down}
	l.lean = a.lean*0.6 + 0.05
	return l
}

// swimming is the pose in deep water: treading water when still, and a
// stroke with a kick when moving.
func (a *Animator) swimming() limbs {
	going := clamp(a.speed/4, 0, 1)
	s, c := math.Sincos(a.stroke)
	var l limbs
	for side := range l.hip {
		flip := 1 - 2*float64(side)
		kick := math.Sin(a.stroke*2 + float64(side)*math.Pi)
		l.hip[side] = -0.35*going + (0.22+0.12*going)*kick
		l.knee[side] = 0.3 + 0.25*math.Max(0, -kick)
		l.hipOut[side] = 0.1
		// Moving: reach ahead, then sweep out and back. Still: scull out
		// at the sides.
		l.arm[side] = going*(1.5+0.7*c) + (1-going)*(0.35+0.2*s*flip)
		l.armOut[side] = going*(0.25+0.55*math.Max(0, s)) + (1-going)*(0.85+0.2*c)
		l.elbow[side] = going*(0.35+0.45*math.Max(0, -c)) + (1-going)*0.5
	}
	l.lean = 0.12 + 0.6*going
	return l
}

// body returns the body being animated.
func (a *Animator) body() Body {
	if a.Body == (Body{}) {
		return Standard
	}
	return a.Body
}

// reach is how far below the hip a leg's sole is.
func (b Body) reach(hip, out, knee float64) float64 {
	return (b.Thigh*math.Cos(hip)+b.Shin*math.Cos(hip-knee))*math.Cos(out) + b.Foot
}

// Pose returns the character's pose now.
func (a *Animator) Pose() Pose {
	l := a.stride()

	// A landing crouch: the thighs come forward and the knees fold, so the
	// feet stay under the body.
	if a.crouch > 0 {
		for side := range l.hip {
			l.hip[side] += 0.75 * a.crouch
			l.knee[side] += 1.5 * a.crouch
			l.elbow[side] += 0.3 * a.crouch
			l.armOut[side] += 0.25 * a.crouch
		}
		l.lean += 0.3 * a.crouch
	}
	air, swim := ease(a.air), ease(a.swim)
	if air > 0 {
		f := a.flight()
		l.mix(&f, air)
	}
	if swim > 0 {
		w := a.swimming()
		l.mix(&w, swim)
	}

	b := a.body()
	p := Pose{
		Body: b,
		Lean: l.lean, Roll: a.roll * (1 - swim), Twist: l.twist,
		HeadYaw: a.head[0], HeadPitch: a.head[1] + 0.5*l.lean, // the head stays level as the torso tips
		Hip: l.hip, HipOut: l.hipOut, Knee: l.knee, Arm: l.arm, ArmOut: l.armOut, Elbow: l.elbow,
		Breath:  0.5 - 0.5*math.Cos(a.breath),
		Blended: [3]float64{a.moving, air, swim},
	}
	for side := range p.Knee {
		p.Knee[side] = math.Max(0, p.Knee[side])
		p.Elbow[side] = math.Max(0, p.Elbow[side])
		p.ArmOut[side] = math.Max(0, p.ArmOut[side])
	}

	// On the ground the hips sit where the lower foot just touches it, which
	// gives the body its rise and fall through a stride. Off the ground the
	// hips stay at standing height and the feet go where the legs take them.
	grounded := math.Max(b.reach(p.Hip[Right], p.HipOut[Right], p.Knee[Right]), b.reach(p.Hip[Left], p.HipOut[Left], p.Knee[Left]))
	free := math.Max(air, swim)
	p.Hips = grounded + (b.HipHeight()-grounded)*free
	// The bounce: both feet are off the ground for a moment as the legs
	// pass their widest.
	bounce := math.Sin(a.phase)
	p.Hips += hop * b.scale() * a.moving * bounce * bounce * (1 - free)

	// A dodge roll: the body tucks into a ball, low to the ground, and turns
	// right over. The tuck is gone at both ends, so the roll starts and ends
	// in whatever pose the body would have anyway.
	if a.dodge > 0 {
		tuck := math.Sin(math.Pi * a.dodge)
		ball := limbs{
			hip: [2]float64{1.45, 1.45}, knee: [2]float64{2.1, 2.1},
			arm: [2]float64{0.9, 0.9}, elbow: [2]float64{1.7, 1.7},
			hipOut: [2]float64{0.1, 0.1}, armOut: [2]float64{0.15, 0.15}, lean: 0.75,
		}
		now := limbs{hip: p.Hip, hipOut: p.HipOut, knee: p.Knee, arm: p.Arm, armOut: p.ArmOut, elbow: p.Elbow, lean: p.Lean, twist: p.Twist}
		now.mix(&ball, tuck)
		p.Hip, p.HipOut, p.Knee, p.Arm, p.ArmOut, p.Elbow, p.Lean, p.Twist = now.hip, now.hipOut, now.knee, now.arm, now.armOut, now.elbow, now.lean, now.twist
		p.Hips += (rollHeight*b.HipHeight() - p.Hips) * tuck
		// The tuck changes the legs after their ground clearance was found.
		// Keep the lowered body high enough that neither sole enters the ground.
		p.Hips = math.Max(p.Hips, math.Max(
			b.reach(p.Hip[Right], p.HipOut[Right], p.Knee[Right]),
			b.reach(p.Hip[Left], p.HipOut[Left], p.Knee[Left]),
		))
		p.HeadPitch += (-0.5 - p.HeadPitch) * tuck
		p.Tumble = 2 * math.Pi * ease(a.dodge)
	}
	return p
}

// Soles returns how far each foot's sole is above the feet of the collision
// box in a pose: 0 is on the ground.
func (p *Pose) Soles() [2]float64 {
	var s [2]float64
	for side := range s {
		s[side] = p.Hips - p.Body.reach(p.Hip[side], p.HipOut[side], p.Knee[side])
	}
	return s
}

// Turn moves a facing angle towards a target by the short way round, at a
// rate per second, and returns the new angle. With no time passed it returns
// the facing. It returns the target when a value is not a finite number.
func Turn(facing, target, rate, dt float64) float64 {
	if !finite(facing, target, rate, dt) || rate <= 0 {
		return target
	}
	if dt <= 0 {
		return facing
	}
	gap := math.Remainder(target-facing, 2*math.Pi)
	return facing + gap*(1-math.Exp(-rate*dt))
}
