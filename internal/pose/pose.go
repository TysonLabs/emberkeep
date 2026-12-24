// Package pose animates a character: it turns how the body is moving into
// the angles of its joints. It draws nothing and does not depend on a
// graphics library.
//
// The movement is drawn, not simulated. A stride, a jump, a landing and a
// swimming stroke are each a curve, and the poses blend into one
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
	Twist float64 // the shoulders turn to the right (positive) of the way the body faces
	// HipTwist is the turn of the hips, and the legs with them, to the
	// right (positive) of the way the body faces. In a stride the hips
	// turn one way as the shoulders turn the other.
	HipTwist float64

	HeadYaw   float64 // the head turns to the right (positive) of the torso
	HeadPitch float64 // the head tips up (positive) or down

	Hip    [2]float64 // the thigh swings forwards (positive) or back
	HipOut [2]float64 // the thigh swings out to its own side (positive)
	Knee   [2]float64 // the shin folds back; never negative
	Arm    [2]float64 // the upper arm swings forwards (positive) or back
	ArmOut [2]float64 // the upper arm lifts out to its own side; below 0, across the body (a clip's key only)
	Elbow  [2]float64 // the forearm folds forwards; never negative
	// Wrist turns what the weapon hand holds in the fist, about the grip:
	// positive raises the blade. The fist does not turn with it. Only an
	// action sets it.
	Wrist float64

	// The joints of rig v2 (issue #201): hidden pivots inside the blocks.
	// Only a clip's keys set them, so they are 0 in every pose a clip
	// does not key, and such a pose draws as it did before them.
	//
	// The chest turns above the belly, about the middle of the torso, on
	// top of Twist, Lean and Roll: the same signs.
	ChestTwist, ChestLean, ChestRoll float64
	// ShoulderUp lifts the shoulder blade, and the arm with it (positive)
	// or drops it. ShoulderFwd takes it forwards (positive) or back.
	ShoulderUp, ShoulderFwd [2]float64
	// ForearmRoll twists the forearm about its length, and WristRoll the
	// fist about the forearm, before it bends: positive turns the thumb
	// side, and a held blade's tip, out to the arm's own side.
	ForearmRoll, WristRoll [2]float64
	// WristBend bends the fist at the wrist: positive tips its front up,
	// which raises a held blade. WristSide bends it out to the arm's own
	// side (positive) or in.
	WristBend, WristSide [2]float64
	// AutoBendOff turns off the weapon hand's old auto-bend (bones.go)
	// from 0, on as before, to 1, off.
	AutoBendOff float64

	// The joints of #202, hidden pivots as rig v2's are, 0 in every pose
	// a clip does not key. The neck turns the head with it, above the
	// chest: NeckTwist to the right (positive), NeckNod down (positive).
	NeckTwist, NeckNod float64
	// Ankle tips the foot's toes up (positive) at the ankle, and Toe the
	// toe up at the ball of the foot.
	Ankle, Toe [2]float64
	// GripTwist turns what a hand holds about the grip, edge first: the
	// weapon's edge, or the shield, out to the arm's own side (positive).
	// GripL turns what the shield hand holds up (positive), as Wrist does
	// for the weapon hand.
	GripTwist [2]float64
	GripL     float64
	// BladeEdge spins what the weapon hand holds about its own length
	// (#220): the blade keeps its aim and the fist stays where it is; only
	// the way the edge faces turns. Positive turns the edge out to the
	// arm's side while the blade points ahead and the edge faces down. 0
	// in every pose a clip does not key.
	BladeEdge float64
	// StringDraw is how much of a bow's string the right hand has (#478):
	// 0 leaves it straight between the tips, 1 puts it in the hand,
	// wherever the hand is. ArrowFan is the angle between the three arrows
	// on it, 0 for one arrow. Both are 0 in every pose a clip does not key.
	StringDraw, ArrowFan float64

	// Tumble is how far the whole body has turned forwards, head first,
	// about its middle: a dodge roll goes from 0 to a full turn.
	Tumble float64
	Breath float64 // 0 to 1: how full the chest is
	// Armed is how far the body is in fighting mode (Input.Ready), 0 to
	// 1, and Relaxed says it rests relaxed (#270): a tool shows a relaxed
	// body's hands empty out of fighting mode, as the game does.
	Armed   float64
	Relaxed bool
	// Chain is the Ember Censer's hanging chain (chain.go).
	Chain   Chain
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
	Ready   bool    // in fighting mode: the body takes the Ready stance
	// Rest is what the body rests in between blows in fighting mode, in
	// third person, and how it stands in Build Mode (relaxed.go, #270):
	// RestGuard, the zero value, holds the Ready guard as tools show the
	// clips; the game gives RestFor the weapon held.
	Rest Rest
	// Facing is the way the body faces in the world, in radians. Only its
	// change matters: a turn where the body stands keeps the planted feet
	// on the ground (ik.go).
	Facing float64
	// Aim is where the upper body aims, in radians to the right of the way
	// the body faces, while Aiming: in fighting mode in third person, the
	// chest and the head turn toward it within the aim limits (aim.go).
	Aim    float64
	Aiming bool
	// Accel is the body's change of speed over the ground, [0] forwards
	// and [1] to its right, in blocks a second per second, when AccelKnown
	// is set: the game gives its own movement's. Otherwise the animator
	// works it out from the change of Forward and Right, as it does for
	// another player. The grounded leans follow it (leans.go).
	Accel      [2]float64
	AccelKnown bool
}

// rollHeight is the height of the hips at the middle of a dodge roll, as a
// share of their standing height.
const rollHeight = 0.45

// Tuning. Speeds are in blocks a second and rates are per second.
const (
	jog         = 9.0  // the ordinary speed on foot
	strideBase  = 3.4  // length of a full stride (two steps) at a standstill, in blocks
	strideGain  = 0.34 // extra stride length for each block a second of speed
	sprint      = 14.0 // the speed of a flat-out run
	stroll      = 3.0  // at this speed and under, the stride is a walk
	sink        = 0.12 // how far the hips sink as a running leg takes the weight, in blocks
	flight      = 0.13 // how far they rise from there to the top of the float between steps
	hop         = 0.3  // the most the lower foot leaves the ground in a running step, in blocks
	moveAt      = 2.0  // the speed at which the stride is at its full shape
	blendRate   = 10.0 // how fast one kind of movement blends into another
	moveRate    = 7.0  // how fast limbs open and close at the start and end of a stride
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

	// fp, while FirstPerson works out a pose, takes the first-person
	// blocks' placement offsets; nil otherwise, and they are not laid.
	fp *Offsets
	// fpSkip is a clip whose first-person block is not laid: the one
	// being keyed, for UnderFirstPerson.
	fpSkip *Action
	// loop is the stance Input.Ready takes the body into, when it is not
	// Ready: a new movement's loop, shown by a tool (Settle).
	loop *Action
	// travel, while FirstPerson works out a pose with Reduced motion, is
	// how much of an action's movement is laid: 0 means all of it.
	travel float64
	clock  float64 // seconds the animator has run, for the idle sway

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

	act   *Action // the action that is going, if any
	actAt float64 // seconds since it began
	// holding keeps act where it is (Hold): the Bow's draw (#341).
	holding bool
	// heldFor is how long it was held, in seconds (HeldFor).
	heldFor float64

	// A dodge roll takes over the whole body (issue #202): an action that
	// is going when a roll starts crossfades into the roll and is not
	// seen again. It goes on to its end, so its clock is kept, but the
	// game cancels its hit if the roll started before it (Tucked).
	// tucked is that action, while it or its fade out goes
	// on; tuckW is how far the roll has taken it over, 0 to 1, over the
	// blending file's crossfade to FadeRoll (tuckFor, in seconds).
	tucked  *Action
	tuckW   float64
	tuckFor float64
	// endTuck ends the tucked action once the roll has taken it over
	// wholly (EndTucked).
	endTuck bool

	readyW float64 // 0 to 1: how far the body has gone into the Ready stance
	// The relaxed rest (relaxed.go): the rest asked for, the values it
	// was last advanced with, how far the body has gone into Fighting Mode,
	// how far the third-person body has gone into the Ready guard for a
	// blow, 0 to 1, and how much longer the guard holds after one, in
	// seconds. armedW stays in Fighting Mode through a dodge roll; readyW
	// leaves the stance for the roll as before.
	resting    Rest
	calm       Relaxed
	armedW     float64
	guardW     float64
	guardHold  float64
	calmBreath float64 // radians through the relaxed rest's tuned breath
	readyAt    float64 // seconds through the stance's loop
	rest       float64 // seconds since the last one ended, when one is played over and over

	// layerMove is how far the body is moving on foot for the layer mask,
	// 0 to 1: it follows the speed at one rate, so it takes the blending
	// file's crossfade time from standing to walking and back.
	layerMove float64
	// moveSince is the clock when layerMove last began to change from 0
	// or 1, for an action's wrapping joints (wrapFrom).
	moveSince float64
	fade      fade    // the crossfade going, if any
	fadeOwn   bool    // a tool's own crossfade time is in use (SetFade)
	fadeOver  float64 // that time, in seconds

	// The aim twist (aim.go), with the limits it was last advanced with.
	aim       aimState
	aimLimits AimLimits
	// Grounded movement (leans.go), with the values it was last advanced
	// with.
	grounded groundState
	leans    Leans

	// Foot planting (ik.go).
	facing  float64 // Input.Facing last frame
	faced   bool    // facing is set
	turnFor float64 // seconds the feet stay planted for the last turn
	plantW  float64 // 0 to 1: how far the feet are planted
	// plantShown is how far the third-person legs reach for the planted
	// feet: plantW, eased in for the relaxed rest (#270); plantIn is its
	// value last frame.
	plantShown, plantIn float64
	feet                [2]plant
	chain               chainState // the Ember Censer's (chain.go)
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
	if !finite(in.Forward, in.Right, in.Up, in.LookYaw, in.LookUp, in.Roll, in.Accel[0], in.Accel[1], dt) || dt <= 0 {
		return
	}
	dt = math.Min(dt, 0.1)
	a.clock += dt
	a.advanceFade(dt)
	// Notice a roll before moving the action on: an action that ends in
	// this frame was still playing when the roll began and its fade must
	// be taken over too.
	a.dodge = clamp(in.Roll, 0, 1)
	a.advanceTuck(dt)
	a.advanceAction(dt)
	a.resting, a.calm = RestGuard, Relaxed{}
	if in.Rest != RestGuard {
		a.resting, a.calm = in.Rest, RelaxedNow()
	}
	a.advanceGuard(dt)
	a.advanceStance(in, dt)
	speed := math.Hypot(in.Forward, in.Right)
	a.advanceLayerMove(speed, dt)
	turn := 0.0
	if a.faced {
		turn = math.Remainder(in.Facing-a.facing, 2*math.Pi)
	}
	a.facing, a.faced = in.Facing, true
	if math.Abs(turn) > 1e-9 {
		a.turnFor = turnHold
	} else {
		a.turnFor = math.Max(0, a.turnFor-dt)
	}
	defer a.advanceChain(in, turn, dt) // last: after the feet
	defer a.advanceFeet(turn, dt)
	airborne := !in.Ground && !in.Swim

	// A landing: the faster the fall, the deeper the crouch.
	landed := a.wasAir && !airborne && !in.Swim && a.fell > softLanding
	if landed {
		a.land = math.Max(a.land, clamp(0.45+0.55*(a.fell-softLanding)/(hardLanding-softLanding), 0, 1))
	}
	crouchWas := a.crouch
	a.wasAir = airborne
	if airborne {
		a.fell = math.Max(0, -in.Up)
	} else {
		a.fell = 0
	}
	a.land = toward(a.land, 0, landFade, dt)
	a.crouch = toward(a.crouch, a.land, 22, dt)
	a.aimLimits = AimNow()
	a.advanceAim(in, a.aimLimits, dt)
	a.leans = leansNow()
	a.advanceGrounded(in, a.leans, crouchWas, landed, dt)

	a.speed = toward(a.speed, speed, blendRate, dt)
	ahead, aside := 1.0, 0.0 // standing still counts as facing forwards
	if speed > 0.2 {
		ahead, aside = in.Forward/speed, in.Right/speed
	}
	a.ahead = toward(a.ahead, ahead, blendRate, dt)
	a.aside = toward(a.aside, aside, blendRate, dt)
	a.moving = toward(a.moving, clamp(speed/moveAt, 0, 1), moveRate, dt)
	// Leaving the ground is gentle. Meeting it is quick, as in life.
	if airborne {
		a.air = toward(a.air, 1, blendRate*1.4, dt)
	} else {
		a.air = toward(a.air, 0, blendRate*1.6, dt)
	}
	a.swim = toward(a.swim, b2f(in.Swim), blendRate*0.6, dt)
	a.rise = toward(a.rise, clamp(in.Up/12, -1, 1), blendRate, dt)

	// The stride runs with the distance covered, so feet do not slide. A
	// faster body takes longer strides.
	a.phase = math.Mod(a.phase+speed*dt/((strideBase+strideGain*speed)*a.body().scale())*2*math.Pi, 2*math.Pi)
	a.stroke = math.Mod(a.stroke+(0.55+0.09*speed)*dt*2*math.Pi, 2*math.Pi)
	// Keep the original breath clock for Pose and first person. The relaxed
	// rest has a clock of its own, so its tunable period cannot leak into
	// FirstPerson or a RestGuard pose.
	a.breath = math.Mod(a.breath+breathRate*dt*2*math.Pi, 2*math.Pi)
	a.calmBreath = math.Mod(a.calmBreath+a.breathStep(dt), 2*math.Pi)
	if a.moving < 0.02 && speed == 0 {
		a.phase = 0 // start the next walk from a standing pose
	}

	// The torso tips into the way it is going, more the faster it goes.
	a.lean = toward(a.lean, clamp(in.Forward*0.017, -0.1, 0.26), leanRate, dt)
	a.roll = toward(a.roll, clamp(in.Right*0.012, -0.14, 0.14), leanRate, dt)

	a.head[0] = toward(a.head[0], clamp(in.LookYaw, -maxHeadYaw, maxHeadYaw), headRate, dt)
	a.head[1] = toward(a.head[1], clamp(in.LookUp, -maxHeadUp, maxHeadUp), headRate, dt)
}

// advanceTuck lets a dodge roll take over the action that is going
// (issue #202), and forgets the action once it and its fade out are over.
func (a *Animator) advanceTuck(dt float64) {
	if a.tucked != nil && a.act != a.tucked && a.fade.from != a.tucked {
		a.tucked, a.tuckW, a.tuckFor, a.endTuck = nil, 0, 0, false
	}
	if a.dodge > 0 {
		a.Tuck()
	}
	if a.tucked == nil || a.tuckW >= 1 {
		return
	}
	if a.tuckFor > 0 {
		a.tuckW = math.Min(1, a.tuckW+dt/a.tuckFor)
	} else {
		a.tuckW = 1
	}
	if a.endTuck && a.tuckW >= 1 {
		a.EndTucked()
	}
}

// Tuck lets a dodge roll that has just started take over the action that
// is going. Ordinarily Advance notices the roll from Input.Roll; a caller
// whose fixed movement ticks run ahead of animation may call Tuck at the
// starting tick, so a short roll is not missed between drawn frames.
func (a *Animator) Tuck() {
	if a.act != nil && a.tucked == nil {
		a.tucked, a.tuckW, a.tuckFor = a.act, 0, a.crossfade(a.act.Name, FadeRoll)
	}
}

// tuckShare is how far a dodge roll has taken over the action, eased:
// 0 when it has not, 1 when the action is not seen at all.
func (a *Animator) tuckShare() float64 {
	if a.tucked == nil {
		return 0
	}
	return ease(a.tuckW)
}

// Tucked says whether a dodge roll has taken over the action that is
// going (issue #202): the action plays on to its end, unseen, and the
// body shows the roll. A roll that started before the action's hit
// cancels it: at the hit moment Tucked is true, and the game lands
// nothing (no harm, no effects, no hold or shake, no carve, no light).
// What the action's blade draws, such as the swing's trail, stops.
func (a *Animator) Tucked() bool {
	return a.act != nil && a.tucked == a.act
}

// advanceLayerMove moves layerMove toward how far the body moves on foot,
// at the speed that takes the crossfade time for the whole way: from the
// stance (or standing) to walking, or back.
func (a *Animator) advanceLayerMove(speed, dt float64) {
	target := clamp(speed/moveAt, 0, 1)
	if target == a.layerMove {
		return
	}
	if a.layerMove == 0 || a.layerMove == 1 {
		a.moveSince = a.clock
	}
	rest := FadeStand
	if a.readyW > 0 {
		rest = a.stanceClip().Name
	}
	length := a.crossfade(rest, FadeWalk)
	if target < a.layerMove {
		length = a.crossfade(FadeWalk, rest)
	}
	if step := dt / length; length > 0 && math.Abs(target-a.layerMove) > step {
		a.layerMove += math.Copysign(step, target-a.layerMove)
	} else {
		a.layerMove = target
	}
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
	lean, twist, hipTwist                 float64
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
	l.hipTwist += (o.hipTwist - l.hipTwist) * share
}

// mixMasked is mix for a body that does an action: each limb takes the
// share less the weight the action's mask gives its bone, times keep, so
// a bone the action keeps (weight 1) does not move while keep is 1, and
// every bone takes the whole share at keep 0.
func (l *limbs) mixMasked(o *limbs, share float64, clip string, keep float64) {
	tucks := func(bone string) float64 { return share * (1 - MaskWeight(clip, bone)*keep) }
	each := func(dst, src *[2]float64, right, left string) {
		for i, bone := range [2]string{right, left} {
			dst[i] += (src[i] - dst[i]) * tucks(bone)
		}
	}
	each(&l.hip, &o.hip, "thigh_r", "thigh_l")
	each(&l.hipOut, &o.hipOut, "thigh_r", "thigh_l")
	each(&l.knee, &o.knee, "shin_r", "shin_l")
	each(&l.arm, &o.arm, "upper_arm_r", "upper_arm_l")
	each(&l.armOut, &o.armOut, "upper_arm_r", "upper_arm_l")
	each(&l.elbow, &o.elbow, "forearm_r", "forearm_l")
	l.lean += (o.lean - l.lean) * tucks("torso")
	l.twist += (o.twist - l.twist) * tucks("torso")
	l.hipTwist += (o.hipTwist - l.hipTwist) * tucks("pelvis")
}

// A leg's stride is drawn from life, not from a sine wave. It is eight
// moments, each a share of the way through the stride from the foot
// meeting the ground:
//
//	0.00  the foot meets the ground ahead of the body
//	0.08  the knee gives as it takes the weight
//	0.16  the body passes over the foot
//	0.32  the foot pushes off behind
//	0.46  the heel kicks up as the leg starts forwards
//	0.64  the folded leg passes under the body
//	0.82  the knee drives up in front
//	0.93  the shin swings out to reach for the ground
//
// The leg is on the ground for the first third and in the air for the
// rest, so in a run both feet are off the ground twice in a stride.
var strideAt = [8]float64{0, 0.08, 0.16, 0.32, 0.46, 0.64, 0.82, 0.93}

// gait is the angle of the thigh and of the knee at each of those moments.
type gait struct {
	thigh, knee [8]float64
	arm         float64 // how far the upper arm swings each way
	elbow       float64 // how far the elbow is bent
	twist       float64 // how far the shoulders turn each way
}

// The three gaits a stride is blended from, by speed.
var (
	walking = gait{
		thigh: [8]float64{0.40, 0.26, 0.08, -0.32, -0.24, 0.14, 0.42, 0.44},
		knee:  [8]float64{0.06, 0.22, 0.14, 0.22, 0.80, 1.00, 0.45, 0.10},
		arm:   0.32, elbow: 0.25, twist: 0.10,
	}
	jogging = gait{
		thigh: [8]float64{0.56, 0.36, 0.10, -0.52, -0.36, 0.32, 0.78, 0.68},
		knee:  [8]float64{0.24, 0.50, 0.52, 0.22, 1.20, 1.50, 0.90, 0.38},
		arm:   0.55, elbow: 1.25, twist: 0.20,
	}
	sprinting = gait{
		thigh: [8]float64{0.62, 0.38, 0.08, -0.68, -0.48, 0.48, 1.02, 0.82},
		knee:  [8]float64{0.26, 0.52, 0.54, 0.20, 1.65, 1.95, 1.15, 0.42},
		arm:   0.85, elbow: 1.5, twist: 0.26,
	}
)

// between returns the gait a share of the way from one to another.
func between(a, b *gait, share float64) gait {
	mid := func(x, y float64) float64 { return x + (y-x)*share }
	g := gait{arm: mid(a.arm, b.arm), elbow: mid(a.elbow, b.elbow), twist: mid(a.twist, b.twist)}
	for i := range g.thigh {
		g.thigh[i], g.knee[i] = mid(a.thigh[i], b.thigh[i]), mid(a.knee[i], b.knee[i])
	}
	return g
}

// through returns the value a share t of the way through a stride, on a
// smooth curve that passes through the eight values and joins its own
// start, so a stride runs into the next with no jerk.
func through(v *[8]float64, t float64) float64 {
	t -= math.Floor(t)
	const n = len(strideAt)
	i := n - 1
	for k := 1; k < n; k++ {
		if t < strideAt[k] {
			i = k - 1
			break
		}
	}
	at := func(k int) (float64, float64) { // the moment and value of key k, which may be a stride away
		turn := math.Floor(float64(k) / float64(n))
		k -= int(turn) * n
		return strideAt[k] + turn, v[k]
	}
	t0, v0 := at(i)
	t1, v1 := at(i + 1)
	slope := func(k int) float64 {
		ta, va := at(k - 1)
		tb, vb := at(k + 1)
		return (vb - va) / (tb - ta)
	}
	h := t1 - t0
	x := (t - t0) / h
	m0, m1 := slope(i)*h, slope(i+1)*h
	x2, x3 := x*x, x*x*x
	return (2*x3-3*x2+1)*v0 + (x3-2*x2+x)*m0 + (-2*x3+3*x2)*v1 + (x3-x2)*m1
}

// run is how much of the stride is a run, from 0 for a walk to 1.
func (a *Animator) run() float64 { return ease((a.speed - stroll) / (jog - stroll)) }

// gait returns the stride for the speed the body is going at.
func (a *Animator) gait() gait {
	if a.speed <= jog {
		return between(&walking, &jogging, a.run())
	}
	return between(&jogging, &sprinting, clamp((a.speed-jog)/(sprint-jog), 0, 1))
}

// stride is the pose on the ground: standing when moving is 0, and a walk
// or a run otherwise.
func (a *Animator) stride() limbs {
	var l limbs
	g := a.gait()
	// Going backwards is the same stride run the other way, and smaller.
	// The change from one to the other is spread over a little sideways
	// movement, so that turning about does not snap.
	fwd := ease(0.5 + a.ahead/0.6)
	size := a.moving * math.Abs(a.ahead) * (0.6 + 0.4*fwd)
	var swing [2]float64 // 1 as a leg reaches forwards, -1 as it trails
	for side := range l.hip {
		t := a.phase/(2*math.Pi) + 0.5*float64(side) // the left leg is half a stride behind
		thigh := through(&g.thigh, t)*fwd + through(&g.thigh, -t)*(1-fwd)
		knee := through(&g.knee, t)*fwd + through(&g.knee, -t)*(1-fwd)
		swing[side] = math.Cos(2 * math.Pi * (t - 0.9))
		l.hip[side] = thigh * size
		l.knee[side] = knee * a.moving * (0.45 + 0.55*math.Max(math.Abs(a.ahead), 0))
		// Sideways, the legs open and close.
		l.hipOut[side] = 0.4 * a.moving * math.Sin(2*math.Pi*t) * a.aside * (1 - 2*float64(side))
	}
	for side := range l.arm {
		// The arm goes with the opposite leg. It bends more as it comes
		// forwards and opens as it goes back, and in a run it is carried
		// bent, as a runner's is.
		c := swing[side] * a.ahead
		l.arm[side] = a.moving * (-g.arm*c - 0.12*g.elbow)
		l.elbow[side] = 0.1 + a.moving*(g.elbow-0.1-0.2*g.elbow*c)
		l.armOut[side] = 0.06 + 0.07*a.moving
	}
	// The shoulders turn against the hips, and the torso nods a little as
	// each foot lands.
	l.twist = g.twist * a.moving * swing[Right] * a.ahead
	l.hipTwist = -0.45 * l.twist
	l.lean = a.lean + 0.03*a.moving*a.run()*math.Cos(4*math.Pi*(a.phase/(2*math.Pi)-0.04))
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
	p := a.poseFK()
	a.plantLegs(&p)
	p.Chain = a.chain.out
	return p
}

// poseFK is the pose before the planted feet move the legs.
func (a *Animator) poseFK() Pose {
	l := a.stride()

	// Grounded movement is drawn in third person only (leans.go): the
	// first-person pose is as it was before it.
	third := a.fp == nil
	// A landing crouch: the thighs come forward and the knees fold, so the
	// feet stay under the body. Third person comes up out of it over the
	// landing settle.
	crouch := a.crouch
	if third {
		crouch = a.grounded.shown
	}
	if crouch > 0 {
		for side := range l.hip {
			l.hip[side] += 0.75 * crouch
			l.knee[side] += 1.5 * crouch
			l.elbow[side] += 0.3 * crouch
			l.armOut[side] += 0.25 * crouch
		}
		l.lean += 0.3 * crouch
	}
	if third {
		a.groundedLegs(&l, a.leans)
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
	breath := 0.5 - 0.5*math.Cos(a.breath)
	if third && a.relaxed() {
		breath = 0.5 - 0.5*math.Cos(a.calmBreath)
	}
	p := Pose{
		Body: b,
		Lean: l.lean, Roll: a.roll * (1 - swim), Twist: l.twist, HipTwist: l.hipTwist,
		HeadYaw: a.head[0] - 0.6*l.twist, HeadPitch: a.head[1] + 0.7*l.lean, // the head stays level and looks ahead as the torso tips and turns
		Hip: l.hip, HipOut: l.hipOut, Knee: l.knee, Arm: l.arm, ArmOut: l.armOut, Elbow: l.elbow,
		Breath:  breath,
		Armed:   ease(a.armedW),
		Relaxed: third && a.relaxed(),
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
	// In a run the body sinks as each leg takes its weight, and floats
	// with both feet off the ground between steps. The legs have no
	// ankles, so the push off the toes shows as the foot leaving the
	// ground a little early.
	float := 0.5 - 0.5*math.Cos(4*math.Pi*(a.phase/(2*math.Pi)-0.16))
	running := b.HipHeight() - b.scale()*(sink-flight*float)
	lift := clamp(running-grounded, 0, hop*b.scale())
	// A landing crouch keeps the feet down.
	grounded += lift * a.moving * a.run() * math.Abs(a.ahead) * (1 - clamp(crouch, 0, 1))
	p.Hips = grounded + (b.HipHeight()-grounded)*free

	// How far the body moves for the layer mask: on foot, in the air, or
	// tucked in a dodge roll. Standing still it is 0, and every clip is
	// laid as keyed.
	tuck := 0.0
	if a.dodge > 0 {
		tuck = math.Sin(math.Pi * a.dodge)
	}
	move := math.Max(a.layerMove, math.Max(air, tuck))

	// The relaxed rest's breath and carry, under the stance (#270). An
	// action takes the arms; a dodge roll, below, tucks them in over it.
	a.relax(&p, tuck)
	a.stance(&p, move)
	a.overlay(&p, move)
	a.ground(&p, move) // a clip's own legs (ground.go)
	if third {
		a.groundedLean(&p, a.leans)
		a.aimTwist(&p) // the aim twist is drawn in third person only
	}

	if third {
		a.standOnFeet(&p, move)
	}

	// A dodge roll: the body tucks into a ball, low to the ground, and turns
	// right over. The tuck is gone at both ends, so the roll starts and ends
	// in whatever pose the body would have anyway.
	if a.dodge > 0 {
		ball := limbs{
			hip: [2]float64{1.45, 1.45}, knee: [2]float64{2.1, 2.1},
			arm: [2]float64{0.9, 0.9}, elbow: [2]float64{1.7, 1.7},
			hipOut: [2]float64{0.1, 0.1}, armOut: [2]float64{0.15, 0.15}, lean: 0.75,
		}
		now := limbs{hip: p.Hip, hipOut: p.HipOut, knee: p.Knee, arm: p.Arm, armOut: p.ArmOut, elbow: p.Elbow, lean: p.Lean, twist: p.Twist, hipTwist: p.HipTwist}
		if a.act == nil {
			now.mix(&ball, tuck)
		} else {
			// The roll takes the action over: while it crossfades, the
			// bones the action's mask keeps tuck only as far as the roll
			// has taken it; then the whole body tucks.
			now.mixMasked(&ball, tuck, a.act.Name, 1-a.tuckShare())
		}
		p.Hip, p.HipOut, p.Knee, p.Arm, p.ArmOut, p.Elbow, p.Lean, p.Twist, p.HipTwist = now.hip, now.hipOut, now.knee, now.arm, now.armOut, now.elbow, now.lean, now.twist, now.hipTwist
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
