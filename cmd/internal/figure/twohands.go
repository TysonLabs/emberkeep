package figure

import (
	"math"

	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/rig"
)

// Two hands on a weapon (#604). A movement is keyed for one weapon, and
// another has its haft elsewhere, so the left hand is put on the haft after
// the pose is placed: the shoulder and the elbow turn until the fist is on
// it. An item with no haft leaves the arm as the pose has it.

// armBones are the bones of the right arm and of the left, from the
// shoulder out: the fist, and the grip inside it.
var armBones = [2][4]int{
	{pose.BoneUpperArmR, pose.BoneForearmR, pose.BoneHandR, pose.BoneGripR},
	{pose.BoneUpperArmL, pose.BoneForearmL, pose.BoneHandL, pose.BoneGripL},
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

// letGo is how far out of the arm's reach the haft may be, in blocks, before
// the left hand has let go of it.
const letGo = 0.35

// gripHaft puts the left fist on the haft of what the right hand holds, at the
// place nearest to where the pose has it.
func gripHaft(placed []rig.Mat, it *Item) {
	if it == nil || it.haft == nil {
		return
	}
	a, b := haftAt(placed, it)
	fist := placed[pose.BoneGripL].Origin()
	to := nearestOn(a, b, fist)
	shoulder, elbow := placed[pose.BoneUpperArmL].Origin(), placed[pose.BoneForearmL].Origin()
	upper, lower := away(shoulder, elbow), away(elbow, fist)
	inner, outer := math.Abs(upper-lower), upper+lower
	if d := away(shoulder, to); d > outer || d < inner {
		// Intersect the haft line with the sphere at the arm's limit.
		// A folded arm has a minimum reach as well as a maximum.
		dir := minus(b, a)
		if n := length3(dir); n > 0 {
			dir = scaled3(dir, 1/n)
			mid := dotted(minus(shoulder, a), dir)
			point := func(t float64) [3]float64 {
				return minus(a, scaled3(dir, -t))
			}
			radius := outer
			if d < inner {
				radius = inner
			}
			offset := minus(point(mid), shoulder)
			half := math.Sqrt(max(0, radius*radius-dotted(offset, offset)))
			t := dotted(minus(to, a), dir)
			if d > outer {
				t = max(mid-half, min(mid+half, t))
			} else if mid+half > n || t < mid && mid-half >= 0 {
				t = mid - half
			} else {
				t = mid + half
			}
			to = point(max(0, min(n, t)))
		}
	}
	reachWith(placed, to)
}

// haftAt gives the two ends of the part of a held weapon the left hand takes.
func haftAt(placed []rig.Mat, it *Item) (a, b [3]float64) {
	at := placed[pose.BoneGripR].Then(it.at)
	return at.Apply([3]float64{0, it.haft[0], 0}), at.Apply([3]float64{0, it.haft[1], 0})
}

// reachWith turns the left arm so that its fist is at a point, or on the way to
// it when it is out of reach.
func reachWith(placed []rig.Mat, to [3]float64) {
	shoulder, elbow, fist := placed[pose.BoneUpperArmL].Origin(), placed[pose.BoneForearmL].Origin(), placed[pose.BoneGripL].Origin()
	upper, lower := away(shoulder, elbow), away(elbow, fist)
	if upper == 0 || lower == 0 {
		return
	}
	// The arm lets go little by little as the haft goes out of its reach.
	if gap := (away(shoulder, to) - upper - lower) / letGo; gap > 0 {
		k := 1 - min(1, gap)
		k = k * k * (3 - 2*k)
		for i := range to {
			to[i] = fist[i] + (to[i]-fist[i])*k
		}
	}
	way := minus(to, shoulder)
	far := max(1e-6, length3(way))
	reach := max(math.Abs(upper-lower)+1e-6, min(upper+lower-1e-6, far))
	way = scaled3(way, 1/far)
	// The elbow stays on the side it is on.
	out := minus(elbow, shoulder)
	out = minus(out, scaled3(way, dotted(out, way)))
	if length3(out) < 1e-6 {
		out = minus([3]float64{0, -1, 0}, scaled3(way, -way[1]))
		if length3(out) < 1e-6 {
			return
		}
	}
	out = scaled3(out, 1/length3(out))
	along := (upper*upper - lower*lower + reach*reach) / (2 * reach)
	side := math.Sqrt(max(0, upper*upper-along*along))
	newElbow, newFist := shoulder, shoulder
	for i := range newElbow {
		newElbow[i] += way[i]*along + out[i]*side
		newFist[i] += way[i] * reach
	}
	bend := swing(minus(elbow, shoulder), minus(newElbow, shoulder), shoulder, shoulder)
	placed[pose.BoneUpperArmL] = bend.Then(placed[pose.BoneUpperArmL])
	bend = swing(minus(fist, elbow), minus(newFist, newElbow), elbow, newElbow)
	for _, b := range armBones[1][1:] {
		placed[b] = bend.Then(placed[b])
	}
}

// swing gives the smallest turn that takes one direction to another, about a
// point that also moves.
func swing(from, to, pivot, moved [3]float64) rig.Mat {
	from, to = scaled3(from, 1/length3(from)), scaled3(to, 1/length3(to))
	c := dotted(from, to)
	v := [3]float64{from[1]*to[2] - from[2]*to[1], from[2]*to[0] - from[0]*to[2], from[0]*to[1] - from[1]*to[0]}
	turn := rig.Shift(0, 0, 0)
	if c > -1+1e-9 {
		k := 1 / (1 + c)
		turn = rig.Mat{
			v[0]*v[0]*k + c, v[0]*v[1]*k - v[2], v[0]*v[2]*k + v[1],
			v[0]*v[1]*k + v[2], v[1]*v[1]*k + c, v[1]*v[2]*k - v[0],
			v[0]*v[2]*k - v[1], v[1]*v[2]*k + v[0], v[2]*v[2]*k + c,
			0, 0, 0,
		}
	}
	return rig.Shift(moved[0], moved[1], moved[2]).Then(turn).Then(rig.Shift(-pivot[0], -pivot[1], -pivot[2]))
}

// nearestOn gives the point of the line from a to b that is nearest to p.
func nearestOn(a, b, p [3]float64) [3]float64 {
	d := minus(b, a)
	t := 0.0
	if n := dotted(d, d); n > 0 {
		t = max(0, min(1, dotted(minus(p, a), d)/n))
	}
	for i := range a {
		a[i] += d[i] * t
	}
	return a
}

func minus(a, b [3]float64) [3]float64 { return [3]float64{a[0] - b[0], a[1] - b[1], a[2] - b[2]} }
func scaled3(a [3]float64, k float64) [3]float64 {
	return [3]float64{a[0] * k, a[1] * k, a[2] * k}
}
func dotted(a, b [3]float64) float64 { return a[0]*b[0] + a[1]*b[1] + a[2]*b[2] }
func length3(a [3]float64) float64   { return math.Sqrt(dotted(a, a)) }
func away(a, b [3]float64) float64   { return length3(minus(a, b)) }
