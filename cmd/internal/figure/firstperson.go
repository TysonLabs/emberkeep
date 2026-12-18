package figure

import (
	"math"

	"github.com/TysonLabs/emberkeep/cmd/internal/viewmodel"
	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/rig"
)

// FirstPerson is a character's arms, and what they hold, as the player
// sees them through the character's own eyes: the viewmodel. Each arm is
// bent by the body's pose, as in third person, and hangs from its
// shoulder; the shoulder is placed in the camera's frame by View (see
// package viewmodel). Nothing else of the body is drawn.
type FirstPerson struct {
	Model     *Model
	Pose      pose.Pose
	Sun       float32
	Main, Off *Item // what the right hand and the left hold
	// The camera: where the eye is in the world, and which way it looks, in
	// radians, as the game's camera has them (a yaw of 0 looks along +X, a
	// positive pitch looks up).
	Eye        [3]float64
	Yaw, Pitch float64
	View       viewmodel.Settings

	placed []rig.Mat
}

// armBones are the bones of the right arm and of the left, from the
// shoulder out: the fist, and the grip inside it.
var armBones = [2][4]int{
	{pose.BoneUpperArmR, pose.BoneForearmR, pose.BoneHandR, pose.BoneGripR},
	{pose.BoneUpperArmL, pose.BoneForearmL, pose.BoneHandL, pose.BoneGripL},
}

// Camera gives the camera's frame in the world: +X ahead, +Y up and +Z to
// the right.
func (f *FirstPerson) Camera() rig.Mat {
	return rig.Shift(f.Eye[0], f.Eye[1], f.Eye[2]).
		Then(rig.Turned(rig.Turn{Axis: rig.Yaw, Angle: f.Yaw})).
		Then(rig.Turned(rig.Turn{Axis: rig.Pitch, Angle: f.Pitch}))
}

// place works out where each arm bone is in the world. The other bones
// are left where the body has them, at the origin, and are not drawn.
func (f *FirstPerson) place() []rig.Mat {
	m := f.Model
	m.stance = f.Pose.Stance(m.stance)
	body := m.Rig.Place(m.stance, rig.Shift(0, f.Pose.Hips, 0), m.placed)
	m.placed = body
	f.placed = append(f.placed[:0], body...)
	cam := f.Camera()
	for side, bones := range armBones {
		p := f.View.Side(side == 1)
		out := 1.0 // the right arm's own side is +Z
		if side == 1 {
			out = -1
		}
		rad := func(deg float64) float64 { return deg * math.Pi / 180 }
		shoulder := body[bones[0]].Origin()
		s := p.Scale
		put := cam.
			Then(rig.Shift(p.Forward, p.Up, out*p.Out)).
			Then(rig.Turned(rig.Turn{Axis: rig.Yaw, Angle: -out * rad(p.Yaw)})).  // in toward the middle
			Then(rig.Turned(rig.Turn{Axis: rig.Pitch, Angle: -rad(p.Pitch)})).    // tips down
			Then(rig.Turned(rig.Turn{Axis: rig.Tilt, Angle: out * rad(p.Roll)})). // top out to its side
			Then(rig.Mat{s, 0, 0, 0, s, 0, 0, 0, s, 0, 0, 0}).
			Then(rig.Shift(-shoulder[0], -shoulder[1], -shoulder[2]))
		for _, b := range bones {
			f.placed[b] = put.Then(body[b])
		}
	}
	return f.placed
}

// isArm reports whether a bone is a bone of an arm.
func isArm(bone int) bool {
	for _, bones := range armBones {
		for _, b := range bones {
			if b == bone {
				return true
			}
		}
	}
	return false
}

// Draw draws the arms and what they hold. It must be called inside a 3D
// view seen from the eye.
func (f *FirstPerson) Draw() {
	placed := f.place()
	if f.Model.vox == nil {
		return
	}
	lightFigure(f.Sun)
	f.Model.vox.drawSome(placed, [slotCount]*Item{MainHand: f.main(), OffHand: f.gripped()}, isArm)
}

// main gives what the right hand holds, as the pose turns it (edged).
func (f *FirstPerson) main() *Item { return edged(f.Main, f.Pose.BladeEdge) }

// gripped gives the shield as first person holds it: moved on the hand by
// the viewmodel's shield grip. Third person keeps it where it was.
func (f *FirstPerson) gripped() *Item {
	if f.Off == nil {
		return nil
	}
	g := f.View.ShieldGrip
	it := *f.Off // the same mesh; only where it sits changes
	// The shield is flat in its x-y plane, its face toward +z: the side
	// the fist pokes through.
	it.at = it.at.Then(rig.Shift(g.Side*vox, g.Up*vox, g.Out*vox))
	return &it
}

// ItemCorners gives the eight corners, in the world, of the box of the
// item held in a slot, as the viewmodel shows it, and whether a hand
// holds one there.
func (f *FirstPerson) ItemCorners(slot Slot) (corners [8][3]float64, ok bool) {
	it := f.main()
	if slot == OffHand {
		it = f.gripped()
	}
	if it == nil {
		return corners, false
	}
	at := f.place()[slot.bone()].Then(it.at)
	for i := range corners {
		p := it.Lo
		for k := range 3 {
			if i&(1<<k) != 0 {
				p[k] = it.Hi[k]
			}
		}
		corners[i] = at.Apply(p)
	}
	return corners, true
}

// fistLo and fistHi are the corners of the built-in characters' left
// fist, in voxels of 1/16 block, in the frame of the hand that carries it
// (forearmGrid: the hand is cells 2 to 5 across and 0 to 2 up, under the
// elbow at 4, 8, 4; the wrist, the hand's joint, is the top of the fist,
// pose.WristUp above the end). FistSight measures the fist from the hand
// part a character wears (Model.fistLo), which is this box for a bare or
// gloved hand; the Emberforged's knuckle spikes stand out of it.
var fistLo, fistHi = [3]float64{-2, -pose.WristUp / vox, -2}, [3]float64{2, 0, 2}

// fistSteps is how many points are tried along each edge of each face of
// the fist.
const fistSteps = 5

// FistSight looks at the left fist from the eye, for design's rule (#131,
// confirmed 16 December 2026): in first person the fist never shows
// through the shield. The fist is the box of the left hand's part. It
// tries points spread over the fist's six faces and
// gives those the eye can see past the shield, and how many it tried. A
// face turned away from the eye is hidden by the fist itself and is not
// tried; the arm and the sword are not counted as cover. ok is false when
// the left hand holds no shield.
func (f *FirstPerson) FistSight() (seen [][3]float64, tried int, ok bool) {
	it := f.gripped()
	if it == nil {
		return nil, 0, false
	}
	placed := f.place()
	fore := placed[OffHand.hand()] // the fist turns with the hand
	lo, hi := f.Model.fistLo, f.Model.fistHi
	shield := placed[OffHand.bone()].Then(it.at)
	for face := range 6 {
		axis, side := face/2, face%2
		// The face's outward way, in the world, against the way to the eye.
		var n [3]float64
		n[axis] = float64(2*side - 1)
		wn, o := fore.Apply(n), fore.Origin()
		var mid [3]float64
		for k := range 3 {
			mid[k] = (lo[k] + hi[k]) / 2
		}
		mid[axis] = lo[axis] + float64(side)*(hi[axis]-lo[axis])
		mid = fore.Apply(mid)
		var toward float64
		for k := range 3 {
			toward += (wn[k] - o[k]) * (f.Eye[k] - mid[k])
		}
		if toward <= 0 {
			continue
		}
		for i := range fistSteps {
			for j := range fistSteps {
				var p [3]float64
				u, v := (axis+1)%3, (axis+2)%3
				p[axis] = lo[axis] + float64(side)*(hi[axis]-lo[axis])
				p[u] = lo[u] + (hi[u]-lo[u])*(float64(i)+0.5)/fistSteps
				p[v] = lo[v] + (hi[v]-lo[v])*(float64(j)+0.5)/fistSteps
				w := fore.Apply(p)
				tried++
				if !boxBlocks(shield, it.Lo, it.Hi, f.Eye, w) {
					seen = append(seen, w)
				}
			}
		}
	}
	return seen, tried, true
}

// boxBlocks reports whether the box from lo to hi, placed in the world by
// at (turns and an even scale), stands anywhere on the way from a to b,
// short of b, or holds b.
func boxBlocks(at rig.Mat, lo, hi, a, b [3]float64) bool {
	o := at.Origin()
	local := func(p [3]float64) (q [3]float64) {
		for k := range 3 {
			var e [3]float64
			e[k] = 1
			ax := at.Apply(e)
			var dot, n float64
			for m := range 3 {
				ax[m] -= o[m]
				dot += (p[m] - o[m]) * ax[m]
				n += ax[m] * ax[m]
			}
			q[k] = dot / n
		}
		return q
	}
	la, lb := local(a), local(b)
	// The way from a to b, cut by each pair of the box's sides.
	t0, t1 := 0.0, 1.0
	for k := range 3 {
		d := lb[k] - la[k]
		if math.Abs(d) < 1e-12 {
			if la[k] < lo[k] || la[k] > hi[k] {
				return false
			}
			continue
		}
		near, far := (lo[k]-la[k])/d, (hi[k]-la[k])/d
		if near > far {
			near, far = far, near
		}
		t0, t1 = math.Max(t0, near), math.Min(t1, far)
		if t0 > t1 {
			return false
		}
	}
	return true
}

// Blade gives, as Figure.Blade does, where the tip of what the right hand
// holds is in the world and which way its edge faces, as the viewmodel
// shows it.
func (f *FirstPerson) Blade() (tip, edge [3]float64, ok bool) {
	if f.Main == nil {
		return tip, edge, false
	}
	tip, edge = bladeOf(f.place()[MainHand.bone()], f.main())
	return tip, edge, true
}

// BladeLine gives, as Figure.BladeLine does, the two ends of what the
// right hand holds, as the viewmodel shows it.
func (f *FirstPerson) BladeLine() (low, tip [3]float64, ok bool) {
	if f.Main == nil {
		return low, tip, false
	}
	low, tip = bladeLineOf(f.place()[MainHand.bone()], f.main())
	return low, tip, true
}

// Fist gives where in the world the middle of a hand's fist is, as the
// viewmodel shows it.
func (f *FirstPerson) Fist(slot Slot) [3]float64 { return f.place()[slot.bone()].Origin() }
