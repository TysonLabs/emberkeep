package pose

import (
	"math"

	"github.com/TysonLabs/emberkeep/internal/rig"
)

// Full rotation (#201): the joints of rig v2 that turn a bone about three
// axes, the fists and the chest, blend from one key to the next as one
// turn, by the shortest way, at an even speed (a quaternion's slerp, with
// the key's easing), and not axis by axis. So a big turn of the wrist or
// the chest does not flip or snap, and the bone passes no pose that
// neither key has on the way. The values of the axes are worked out
// again from the blended turn. Every other joint blends value by value,
// as before; the shoulder blades and the forearm roll turn about one or
// two axes, in ranges too small to flip.

// turnGroup is three joints that turn one bone, in the order its turns
// are made.
type turnGroup struct {
	names [3]string
	turns func(v [3]float64) rig.Turns // in radians
	joint [3]int                       // the joints' places in Joints
	axis  [3]int                       // each turn's axis: 0 x, 1 y, 2 z, as a standard right-handed frame
	scale [3]float64                   // a turn's angle in that frame, for each radian of its joint
}

var turnGroups = []*turnGroup{
	{names: [3]string{"ChestLean", "ChestRoll", "ChestTwist"}, turns: func(v [3]float64) rig.Turns { return chestTurns(v[0], v[1], v[2]) }},
	{names: [3]string{"WristRoll", "WristBend", "WristSide"}, turns: func(v [3]float64) rig.Turns { return handTurns(Right, v[0], v[1], v[2]) }},
	{names: [3]string{"WristRollL", "WristBendL", "WristSideL"}, turns: func(v [3]float64) rig.Turns { return handTurns(Left, v[0], v[1], v[2]) }},
}

// groupOf gives each joint's turn group, or nil.
var groupOf [jointCount]*turnGroup

func init() {
	for _, g := range turnGroups {
		for i, n := range g.names {
			j := JointNamed(n)
			if j < 0 || groupOf[j] != nil {
				panic("pose: a turn group names a joint wrongly: " + n) // a mistake in this file
			}
			g.joint[i], groupOf[j] = j, g
			var unit [3]float64
			unit[i] = 1
			t := g.turns(unit)[i]
			switch t.Axis {
			case rig.Tilt: // about +X: +Y towards +Z
				g.axis[i], g.scale[i] = 0, t.Angle
			case rig.Yaw: // +X towards +Z: about -Y
				g.axis[i], g.scale[i] = 1, -t.Angle
			case rig.Pitch: // about +Z: +X towards +Y
				g.axis[i], g.scale[i] = 2, t.Angle
			}
		}
		if g.axis[0] == g.axis[1] || g.axis[1] == g.axis[2] || g.axis[0] == g.axis[2] {
			panic("pose: a turn group turns twice about one axis") // a mistake in this file
		}
	}
}

// quat is a turn as a unit quaternion: w, then x, y and z.
type quat [4]float64

func (a quat) times(b quat) quat {
	return quat{
		a[0]*b[0] - a[1]*b[1] - a[2]*b[2] - a[3]*b[3],
		a[0]*b[1] + a[1]*b[0] + a[2]*b[3] - a[3]*b[2],
		a[0]*b[2] - a[1]*b[3] + a[2]*b[0] + a[3]*b[1],
		a[0]*b[3] + a[1]*b[2] - a[2]*b[1] + a[3]*b[0],
	}
}

// quatOf gives the group's turn for the joints' values, in radians.
func (g *turnGroup) quatOf(v [3]float64) quat {
	q := quat{1, 0, 0, 0}
	for i := range 3 {
		s, c := math.Sincos(g.scale[i] * v[i] / 2)
		t := quat{c, 0, 0, 0}
		t[1+g.axis[i]] = s
		q = q.times(t)
	}
	return q
}

// valuesOf gives the joints' values, in radians, that make the turn q.
func (g *turnGroup) valuesOf(q quat) [3]float64 {
	w, x, y, z := q[0], q[1], q[2], q[3]
	m := [3][3]float64{
		{1 - 2*(y*y+z*z), 2 * (x*y - w*z), 2 * (x*z + w*y)},
		{2 * (x*y + w*z), 1 - 2*(x*x+z*z), 2 * (y*z - w*x)},
		{2 * (x*z - w*y), 2 * (y*z + w*x), 1 - 2*(x*x+y*y)},
	}
	i, j, k := g.axis[0], g.axis[1], g.axis[2]
	p := -1.0 // the axes in the order x, y, z or one turned round from it
	if (j-i+3)%3 == 1 {
		p = 1
	}
	a := [3]float64{
		math.Atan2(-p*m[j][k], m[k][k]),
		math.Asin(clamp(p*m[i][k], -1, 1)),
		math.Atan2(-p*m[i][j], m[i][i]),
	}
	for n := range a {
		a[n] /= g.scale[n]
	}
	return a
}

// blend gives the group's values a share k of the way from a to b, in
// radians, along the shortest turn between them. At 0 it is exactly a, at
// 1 exactly b, and two keys that are the same stay so. A share outside 0
// to 1 (a curve that overshoots) goes on past them along the same turn.
func (g *turnGroup) blend(a, b [3]float64, k float64) [3]float64 {
	if k == 0 || a == b {
		return a
	}
	if k == 1 {
		return b
	}
	qa, qb := g.quatOf(a), g.quatOf(b)
	dot := qa[0]*qb[0] + qa[1]*qb[1] + qa[2]*qb[2] + qa[3]*qb[3]
	if dot < 0 { // the same turn the other way round: go the short way
		dot = -dot
		for n := range qb {
			qb[n] = -qb[n]
		}
	}
	wa, wb := 1-k, k
	if dot < 0.9995 {
		angle := math.Acos(dot)
		s := math.Sin(angle)
		wa, wb = math.Sin((1-k)*angle)/s, math.Sin(k*angle)/s
	}
	var q quat
	var n float64
	for c := range q {
		q[c] = wa*qa[c] + wb*qb[c]
		n += q[c] * q[c]
	}
	n = math.Sqrt(n)
	for c := range q {
		q[c] /= n
	}
	return g.valuesOf(q)
}

// values gives the group's joints in a pose.
func (g *turnGroup) values(p *Pose) [3]float64 {
	var v [3]float64
	for i, j := range g.joint {
		v[i] = *Joints[j].Field(p)
	}
	return v
}

// put sets the group's joints in a pose.
func (g *turnGroup) put(p *Pose, v [3]float64) {
	for i, j := range g.joint {
		*Joints[j].Field(p) = v[i]
	}
}

// mixToward moves every joint of p a share w of the way to the same joint
// of to: value by value, or as one turn for a turn group.
func mixToward(p, to *Pose, w float64) {
	for j := range Joints {
		if groupOf[j] == nil {
			f := Joints[j].Field
			*f(p) += (*f(to) - *f(p)) * w
		}
	}
	for _, g := range turnGroups {
		g.put(p, g.blend(g.values(p), g.values(to), w))
	}
}

// mixFrom puts every joint of p a share w of the way from the same joint
// of from to where p has it.
func mixFrom(p, from *Pose, w float64) {
	for j := range Joints {
		if groupOf[j] == nil {
			f := Joints[j].Field
			*f(p) = *f(from) + (*f(p)-*f(from))*w
		}
	}
	for _, g := range turnGroups {
		g.put(p, g.blend(g.values(from), g.values(p), w))
	}
}

// mixEach moves every joint of p a share of the way to the same joint of
// to, each joint by its own share: a turn group by its first joint's,
// which is the same bone's.
func mixEach(p, to *Pose, share *[jointCount]float64) {
	for j := range Joints {
		if groupOf[j] == nil {
			f := Joints[j].Field
			*f(p) += (*f(to) - *f(p)) * share[j]
		}
	}
	for _, g := range turnGroups {
		g.put(p, g.blend(g.values(p), g.values(to), share[g.joint[0]]))
	}
}
