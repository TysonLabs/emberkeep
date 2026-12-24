// Package dragon is the dragon under the mountain and its egg (#473): how
// they are made of voxels and how they move. The dragon is big, shy and
// soft. It lies curled round the Heartfire with the egg in the bend of one
// arm, and it never wakes to do harm: it has no attack and no roar.
//
// A Dragon and an Egg stand still in the world. The caller gives them the
// time, asks for a movement by name, and draws Parts where Pose puts them.
// The package knows nothing of quests, and nothing here is saved or sent.
// See docs/dragon.md.
//
// It does not use the graphics library.
package dragon

import "math"

// Places are in blocks: x to the right of one who looks at the dragon's
// face, y up from the floor, z towards the one who looks. The middle of the
// floor inside the curl is 0, 0, 0.
type V3 = [3]float64

// Places inside the curl, for the scene that puts the rest there.
var (
	// FireAt is the middle of the Heartfire's foot: a fire of up to 5
	// blocks across and 7 high has room.
	FireAt = V3{0.5, 0, -1.5}
	// EggAt is the floor under the egg.
	EggAt = V3{-1, 0, 6.2}
	// SeeAt is where a keeper sees the egg best when the arms open, and
	// SongAt is by the face of the sleeping dragon.
	SeeAt  = V3{-3, 0, 27}
	SongAt = V3{0, 0, 24}
)

const (
	// Reach is the radius round the middle that holds all of the dragon in
	// every movement, and Top the height, in blocks.
	Reach = 30.0
	Top   = 26.0
	// EggReach and EggTop are the egg's with its blankets.
	EggReach = 4.0
	EggTop   = 4.8
)

// Part is the voxels of one bone that show together.
type Part struct {
	Bone int
	Show string // "" always, or a face: see Pose.Shows
	// PerBlock is how many voxels of this part a block is.
	PerBlock float64
	Quads    []Quad // in blocks from the bone's joint
}

// Quad is one flat face of one colour. Its corners go round it so that it is
// seen from outside.
type Quad struct {
	At     [4][3]float32
	Normal [3]float32
	Colour [3]uint8
	Glow   float32    // 0 to 1: light of its own
	Shade  [4]float32 // each corner's crease, 1 open to 0 deep
}

// Placed is where a bone is: the images of its three axes, which may be
// stretched, and its joint.
type Placed struct {
	Turn [3]V3
	At   V3
}

// To puts a place on the bone where the bone is.
func (p Placed) To(v V3) (out V3) {
	for a := range 3 {
		out[a] = p.At[a] + p.Turn[0][a]*v[0] + p.Turn[1][a]*v[1] + p.Turn[2][a]*v[2]
	}
	return out
}

// Pose is how a body is at a moment.
type Pose struct {
	Bones []Placed
	// Glow is how much more light the glowing colours give, 1 as they are.
	Glow float64
	show []string
}

// Shows says whether a part with this Show is to be drawn.
func (p *Pose) Shows(show string) bool {
	if show == "" {
		return true
	}
	for _, s := range p.show {
		if s == show {
			return true
		}
	}
	return false
}

func add(a, b V3) V3               { return V3{a[0] + b[0], a[1] + b[1], a[2] + b[2]} }
func sub(a, b V3) V3               { return V3{a[0] - b[0], a[1] - b[1], a[2] - b[2]} }
func mul(a V3, k float64) V3       { return V3{a[0] * k, a[1] * k, a[2] * k} }
func dot(a, b V3) float64          { return a[0]*b[0] + a[1]*b[1] + a[2]*b[2] }
func length(a V3) float64          { return math.Sqrt(dot(a, a)) }
func lerp(a, b, t float64) float64 { return a + (b-a)*t }
func mix(a, b V3, t float64) V3    { return add(mul(a, 1-t), mul(b, t)) }

func cross(a, b V3) V3 {
	return V3{a[1]*b[2] - a[2]*b[1], a[2]*b[0] - a[0]*b[2], a[0]*b[1] - a[1]*b[0]}
}

func unit(a V3) V3 {
	if l := length(a); l > 1e-9 {
		return mul(a, 1/l)
	}
	return V3{0, 0, 1}
}

func clamp(v, lo, hi float64) float64 { return max(lo, min(hi, v)) }

// ease goes from 0 to 1 with a soft start and a soft end.
func ease(t float64) float64 { t = clamp(t, 0, 1); return t * t * t * (t*(6*t-15) + 10) }

// frame gives axes whose z is along and whose y is near up.
func frame(along, up V3) [3]V3 {
	z := unit(along)
	x := cross(up, z)
	if length(x) < 1e-6 {
		x = V3{1, 0, 0}
	}
	x = unit(x)
	return [3]V3{x, cross(z, x), z}
}

// turned gives axes turned by degrees: yaw about y (to +x), then pitch (the
// nose down), then roll.
func turned(yaw, pitch, roll float64) [3]V3 {
	const d = math.Pi / 180
	sy, cy := math.Sincos(yaw * d)
	sp, cp := math.Sincos(pitch * d)
	sr, cr := math.Sincos(roll * d)
	z := V3{sy * cp, -sp, cy * cp}
	x := V3{cy, 0, -sy}
	y := cross(z, x)
	return [3]V3{add(mul(x, cr), mul(y, sr)), add(mul(y, cr), mul(x, -sr)), z}
}

// inner gives the turn that is b done first and then a.
func inner(a, b [3]V3) (out [3]V3) {
	p := Placed{Turn: a}
	for i := range out {
		out[i] = p.To(b[i])
	}
	return out
}
