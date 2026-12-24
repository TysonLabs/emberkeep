package pose

import (
	"math"
	"sync"

	"github.com/TysonLabs/emberkeep/internal/rig"
)

// Foot planting (#202): two-bone leg IK, so a planted foot does not slide
// on the ground while the body stands and attacks, or turns in place.
//
// While the body stands still on the ground and an action is going, or
// the body turns where it stands (Input.Facing changes), each foot is
// planted: its ankle stays where it was put on the ground, in the frame
// of the ground, and the thigh and the knee are worked out to reach it
// (the ankle keeps the sole as level as it was). A turn turns the body
// over planted feet; when a foot falls too far behind where the pose
// would put it, it takes a short step there, one foot at a time. When the
// body walks, jumps, swims or rolls, the feet are let go at once. When the
// action and the turn are over, they are let go over planting time.
//
// A pose whose feet stay where they were is not changed at all. A full
// clip is not planted: its keys place the legs and the hips themselves, so
// a skill can kneel, lunge and stand on one toe (#478).

// Tuning of the planting.
const (
	plantFade  = 0.15 // seconds the feet take to be let go when the action or the turn ends
	turnHold   = 0.2  // seconds a turn keeps the feet planted after the facing last changed
	stepAt     = 0.18 // blocks a planted ankle may fall from where the pose puts it before it steps
	stepTime   = 0.16 // seconds a step takes
	stepLift   = 0.06 // blocks a stepping foot lifts at the middle of the step
	soleBack   = 0.1  // blocks from the ankle back to the heel, on the Standard body
	soleFront  = 0.25 // blocks from the toe's joint to its tip, on the Standard body
	ikTooClose = 1e-9 // blocks: a planted ankle this close to the pose's is left as it is
)

// Foot is one foot's planting, for a tool's overlay.
type Foot struct {
	Planted bool       // the foot is planted fully and not stepping
	At      [3]float64 // its ankle, in blocks, in the frame of the ground under the body: x ahead, y up, z to the right
	Slide   float64    // blocks its ankle moved over the ground in the last frame
}

// plant is a foot's planting state.
type plant struct {
	at       [3]float64 // where the ankle is planted, in the ground's frame
	stepping bool
	from     [3]float64 // where a step began
	stepAt   float64    // seconds into the step
	last     [3]float64 // where the ankle was drawn last frame
	slide    float64
	seen     bool // last is set
}

// rigs are the person's rigs by body, made once each.
var rigs sync.Map

func rigOf(b Body) *rig.Rig {
	if r, ok := rigs.Load(b); ok {
		return r.(*rig.Rig)
	}
	r := b.Rig()
	rigs.Store(b, r)
	return r
}

// ankles gives where each ankle and hip joint of a pose are, in the frame
// of the ground under the body.
func ankles(p *Pose) (ankle, hip [2][3]float64) {
	at := rigOf(p.Body).Place(p.Stance(nil), rig.Shift(0, p.Hips, 0), nil)
	ankle[Right], ankle[Left] = at[BoneFootR].Origin(), at[BoneFootL].Origin()
	hip[Right], hip[Left] = at[BoneThighR].Origin(), at[BoneThighL].Origin()
	return ankle, hip
}

// reachAnkle sets a leg's hip, hip out and knee so its ankle is at a
// point, in the frame of the ground, as near as the leg reaches. The
// ankle changes so the foot keeps its pitch.
func reachAnkle(p *Pose, side int, hip, target [3]float64) {
	b := p.Body
	d := [3]float64{target[0] - hip[0], target[1] - hip[1], target[2] - hip[2]}
	d = rig.Turned(rig.Turn{Axis: rig.Yaw, Angle: -p.HipTwist}).Apply(d) // into the pelvis's frame
	t := math.Atan2(-d[2], -d[1])                                        // the tilt that puts the leg's plane through the ankle
	yp := -math.Hypot(d[1], d[2])
	l1, l2 := b.Thigh, b.Shin
	dist := clamp(math.Hypot(d[0], yp), math.Abs(l1-l2)+1e-6, l1+l2-1e-6)
	beta := math.Atan2(d[0], -yp)
	gamma := math.Acos(clamp((l1*l1+dist*dist-l2*l2)/(2*l1*dist), -1, 1))
	knee := math.Pi - math.Acos(clamp((l1*l1+l2*l2-dist*dist)/(2*l1*l2), -1, 1))
	sideSign := 1 - 2*float64(side)
	pitch := p.Hip[side] - p.Knee[side] + p.Ankle[side] // the foot's pitch, kept
	p.Hip[side], p.HipOut[side], p.Knee[side] = beta+gamma, -t*sideSign, knee
	p.Ankle[side] = pitch - p.Hip[side] + p.Knee[side]
}

// planted says whether the feet are to be planted now: the body stands on
// the ground, and acts or turns. An emote that moves the whole body, such as
// an Echo (#486), hops and rolls: its feet are its own.
func (a *Animator) planting() (on, standing bool) {
	standing = a.layerMove == 0 && a.air < 0.01 && a.swim < 0.01 && a.dodge == 0 && a.speed < 0.05
	if a.act != nil && (a.act.Steps || a.act.Full) {
		return false, standing // a full clip's keys place the feet (#478), an Echo's too (#486)
	}
	return standing && (a.act != nil || a.turnFor > 0), standing
}

// advanceFeet moves the planting on by a time, after the rest of the
// body: plants the feet, turns the plants under a turn, steps a foot that
// has fallen behind, and finds how far each foot slid.
func (a *Animator) advanceFeet(turn, dt float64) {
	on, standing := a.planting()
	fresh := false
	switch {
	case !standing:
		a.plantW = 0
	case on:
		if a.plantW == 0 {
			a.plantFeet(turn)
			fresh = true // the plants are in this frame's ground already
		}
		a.plantW = 1
	default:
		a.plantW = math.Max(0, a.plantW-dt/plantFade)
	}
	a.plantShown = a.plantW
	if in := a.calm.BlowInMS / 1000; a.relaxed() && in > 0 {
		// The relaxed rest's legs are straight (#270): a planted foot
		// would bend the knee at once to keep it in reach. It comes in
		// over the blow's rise into the guard instead.
		a.plantShown = math.Min(a.plantW, a.plantIn+dt/in)
	}
	a.plantIn = a.plantShown
	natural, _ := ankles(ptr(a.poseFK()))
	if a.plantW > 0 {
		// The body turns over the feet: in its frame they turn the other way.
		r := rig.Turned(rig.Turn{Axis: rig.Yaw, Angle: -turn})
		if fresh {
			r = rig.Identity
		}
		stepping := false
		for side := range a.feet {
			f := &a.feet[side]
			f.at = r.Apply(f.at)
			f.from = r.Apply(f.from)
			stepping = stepping || f.stepping
		}
		for side := range a.feet {
			f := &a.feet[side]
			if f.stepping {
				if f.stepAt += dt; f.stepAt >= stepTime {
					f.stepping, f.at = false, natural[side]
				}
				continue
			}
			if !stepping && on && a.turnFor > 0 && distance(f.at, natural[side]) > stepAt && distance(f.at, natural[side]) >= distance(a.feet[1-side].at, natural[1-side]) {
				f.stepping, f.from, f.stepAt, stepping = true, f.at, 0, true
			}
		}
	}
	// How far each drawn ankle moved over the ground: in the ground's frame,
	// with the last frame's turned by the turn.
	drawn, _ := ankles(ptr(a.Pose()))
	r := rig.Turned(rig.Turn{Axis: rig.Yaw, Angle: -turn})
	for side := range a.feet {
		f := &a.feet[side]
		if f.seen {
			f.slide = distance(drawn[side], r.Apply(f.last))
		}
		f.last, f.seen = drawn[side], true
	}
}

func ptr(p Pose) *Pose { return &p }

func distance(a, b [3]float64) float64 {
	return math.Sqrt(sq(a[0]-b[0]) + sq(a[1]-b[1]) + sq(a[2]-b[2]))
}

func sq(v float64) float64 { return v * v }

// plantFeet plants both feet where they were drawn the frame before,
// turned by the turn since, so the first frame of an action or a turn
// does not slide them; or, with no frame before, where the pose has them.
func (a *Animator) plantFeet(turn float64) {
	natural, _ := ankles(ptr(a.poseFK()))
	r := rig.Turned(rig.Turn{Axis: rig.Yaw, Angle: -turn})
	for side := range a.feet {
		f := &a.feet[side]
		f.at, f.stepping = natural[side], false
		if f.seen {
			f.at = r.Apply(f.last)
		}
	}
}

// Steps are taken only in a turn: an action's shifts of the legs move
// the body over planted feet.

// target gives where a planted foot's ankle is drawn: its plant, or on
// its way to where the pose puts it, lifted, while it steps.
func (f *plant) target(natural [3]float64) [3]float64 {
	if !f.stepping {
		return f.at
	}
	k := ease(f.stepAt / stepTime)
	out := [3]float64{}
	for c := range out {
		out[c] = f.from[c] + (natural[c]-f.from[c])*k
	}
	out[1] += stepLift * math.Sin(math.Pi*k)
	return out
}

// plantLegs moves the legs of a pose to reach the planted feet, as far as
// the feet are planted.
func (a *Animator) plantLegs(p *Pose) {
	w := a.plantW
	if a.fp == nil {
		w = a.plantShown // third person: the relaxed rest's, eased in
	}
	if w <= 0 {
		return
	}
	natural, hip := ankles(p)
	var goals [2][3]float64
	moved := false
	for side := range a.feet {
		goals[side] = a.feet[side].target(natural[side])
		moved = moved || distance(goals[side], natural[side]) >= ikTooClose
	}
	if !moved {
		return
	}
	// The hips sink as far as a planted foot needs to stay in reach: a
	// turn or a twist of the hips takes a hip away from its foot.
	most := (p.Body.Thigh + p.Body.Shin) * 0.995
	drop := 0.0
	for side := range goals {
		h := math.Hypot(goals[side][0]-hip[side][0], goals[side][2]-hip[side][2])
		if v := hip[side][1] - goals[side][1]; h < most && v > math.Sqrt(most*most-h*h) {
			drop = math.Max(drop, v-math.Sqrt(most*most-h*h))
		}
	}
	if drop > 0 {
		p.Hips -= drop * w
		natural, hip = ankles(p)
	}
	fk := *p
	for side := range a.feet {
		goal := goals[side]
		if distance(goal, natural[side]) < ikTooClose {
			continue
		}
		reachAnkle(p, side, hip[side], goal)
		if w < 1 {
			p.Hip[side] = fk.Hip[side] + (p.Hip[side]-fk.Hip[side])*w
			p.HipOut[side] = fk.HipOut[side] + (p.HipOut[side]-fk.HipOut[side])*w
			p.Knee[side] = fk.Knee[side] + (p.Knee[side]-fk.Knee[side])*w
			p.Ankle[side] = fk.Ankle[side] + (p.Ankle[side]-fk.Ankle[side])*w
		}
	}
}

// standOnFeet lifts the hips of a clip that moves its own feet
// (Action.Steps, #478) so that no sole goes into the ground between two of
// its keys: the legs and the hips each move there on their own. It gives
// way as the body moves on foot or leaves the ground.
func (a *Animator) standOnFeet(p *Pose, move float64) {
	steps := a.act != nil && a.act.Steps || a.fade.on && a.fade.from != nil && a.fade.from.Steps
	if !steps || move >= 1 {
		return
	}
	if low := lowestSole(p); low < 0 {
		p.Hips -= low * (1 - move)
	}
}

// lowestSole gives how high the lowest part of both soles is over the
// ground, in blocks; below 0 it is in the ground.
func lowestSole(p *Pose) float64 {
	b := p.Body
	at := rigOf(b).Place(p.Stance(nil), rig.Shift(0, p.Hips, 0), nil)
	size := b.scale() / Standard.scale()
	low := math.Inf(1)
	for _, foot := range [2][2]int{{BoneFootR, BoneToeR}, {BoneFootL, BoneToeL}} {
		ankle, toe := &at[foot[0]], &at[foot[1]]
		low = min(low,
			ankle.Apply([3]float64{-soleBack * size, -b.Foot, 0})[1],
			ankle.Apply([3]float64{0, -b.Foot, 0})[1],
			toe.Apply([3]float64{soleFront * size, 0, 0})[1])
	}
	return low
}

// Feet gives each foot's planting now, right then left, for a tool's
// overlay: planted or free, where its ankle is, and how far it slid in
// the last frame.
func (a *Animator) Feet() [2]Foot {
	var out [2]Foot
	for side := range out {
		f := &a.feet[side]
		out[side] = Foot{Planted: a.plantW == 1 && !f.stepping, At: f.last, Slide: f.slide}
	}
	return out
}

// Facing is the way the body faced in the last Advance (Input.Facing):
// a tool turns the figure by it to show a turn in place.
func (a *Animator) Facing() float64 { return a.facing }
