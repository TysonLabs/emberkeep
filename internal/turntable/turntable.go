// Package turntable is the maths of the creation studio's turntable (#537):
// a creation stands on a pedestal, and the player turns it, looks from
// above, comes nearer and turns it over, with the pointer free. It knows
// where the camera is, what the pointer is on, and which pixel of a block's
// picture that is. It opens no window and draws nothing.
//
// The creation is a cube of side 1 with its middle at the origin; its front
// looks to +Z, as a block's south side in the world, and up is +Y.
package turntable

import "math"

// Vec is a point or a direction: x, y, z.
type Vec [3]float64

func (a Vec) add(b Vec) Vec             { return Vec{a[0] + b[0], a[1] + b[1], a[2] + b[2]} }
func (a Vec) sub(b Vec) Vec             { return Vec{a[0] - b[0], a[1] - b[1], a[2] - b[2]} }
func (a Vec) times(s float64) Vec       { return Vec{a[0] * s, a[1] * s, a[2] * s} }
func (a Vec) dot(b Vec) float64         { return a[0]*b[0] + a[1]*b[1] + a[2]*b[2] }
func mix(a, b Vec, t float64) Vec       { return a.add(b.sub(a).times(t)) }
func between(v, lo, hi float64) float64 { return math.Min(math.Max(v, lo), hi) }

// The limits of the view. The camera is never under the pedestal's top and
// never past straight above, so up stays up; it is never inside the
// creation, and never so far that the creation is a speck.
const (
	MinTilt = 0
	MaxTilt = math.Pi / 2
	Near    = 1.6
	Far     = 7.0

	// Lens is the camera's angle from the top of the picture to the foot.
	Lens = 35 * math.Pi / 180

	startTurn = math.Pi / 4
	startTilt = 28 * math.Pi / 180
	startAway = 3.9
	closeAway = 3.0 // for the views straight at a side
	spinStep  = math.Pi / 4
	frontTilt = 8 * math.Pi / 180 // the pedestal's top just shows
)

// View is one of the views the player goes to with one click.
type View int

const (
	Start View = iota // three quarters, from a little above: Reset
	Front
	Side
	Top
	Under // the creation turned over, seen from above
)

// pose is where the camera stands and how the creation lies.
type pose struct {
	turn float64 // round the pedestal: 0 is in front (+Z), a quarter turn is at +X
	tilt float64 // above the pedestal: 0 level, MaxTilt straight above
	away float64 // from the middle of the creation
	over float64 // how far the creation is turned over: 0, or pi for upside down
}

// Table is a turntable: how it stands, and where it is going. New makes one.
type Table struct {
	now, goal pose
}

// New gives a turntable at its start view.
func New() *Table {
	p := pose{turn: startTurn, tilt: startTilt, away: startAway}
	return &Table{now: p, goal: p}
}

// Orbit turns the camera at once, as a drag does: turn round the pedestal
// and tilt up, in radians.
func (t *Table) Orbit(turn, tilt float64) {
	t.goal.turn = t.now.turn + turn
	t.goal.tilt = between(t.now.tilt+tilt, MinTilt, MaxTilt)
	t.now.turn, t.now.tilt = t.goal.turn, t.goal.tilt
}

// Zoom brings the camera nearer by a number of notches of the wheel, or
// farther by a negative one. A trackpad gives parts of a notch.
func (t *Table) Zoom(notches float64) {
	t.goal.away = between(t.now.away*math.Pow(0.88, notches), Near, Far)
	t.now.away = t.goal.away
}

// Spin turns the creation an eighth of a turn, its near side to the left
// for -1 and to the right for +1.
func (t *Table) Spin(way int) { t.goal.turn -= float64(way) * spinStep }

// Flip turns the creation over, or back, and looks at what is then on top.
func (t *Table) Flip() {
	if t.goal.over == 0 {
		t.goal.over = math.Pi
	} else {
		t.goal.over = 0
	}
	t.goal.tilt = math.Max(t.goal.tilt, startTilt)
}

// Flipped says whether the creation lies, or is about to lie, upside down.
func (t *Table) Flipped() bool { return t.goal.over != 0 }

// Look goes to a view, the short way round, from any other.
func (t *Table) Look(v View) {
	p := pose{away: closeAway}
	switch v {
	case Front:
		p.tilt = frontTilt
	case Side:
		p.turn, p.tilt = math.Pi/2, frontTilt
	case Top:
		p.tilt = MaxTilt
	case Under:
		p.tilt, p.over = MaxTilt, math.Pi
	default:
		p = pose{turn: startTurn, tilt: startTilt, away: startAway}
	}
	p.turn = t.now.turn + math.Remainder(p.turn-t.now.turn, 2*math.Pi)
	t.goal = p
}

// Step goes on towards where the table is going, for dt seconds. still is
// for reduced motion: the view jumps there.
func (t *Table) Step(dt float64, still bool) {
	share := 1 - math.Exp(-9*math.Max(dt, 0))
	if still {
		share = 1
	}
	ease := func(now *float64, goal float64) {
		*now += (goal - *now) * share
		if math.Abs(goal-*now) < 1e-3 {
			*now = goal
		}
	}
	ease(&t.now.turn, t.goal.turn)
	ease(&t.now.tilt, t.goal.tilt)
	ease(&t.now.away, t.goal.away)
	ease(&t.now.over, t.goal.over)
}

// Camera gives where the camera is and which way is up for it. It looks at
// the origin.
func (t *Table) Camera() (eye, up Vec) {
	sin, cos := math.Sincos(t.now.turn)
	ts, tc := math.Sincos(t.now.tilt)
	return Vec{sin * tc, ts, cos * tc}.times(t.now.away), Vec{-sin * ts, tc, -cos * ts}
}

// lift is how far the creation's middle rises while it turns over, so that
// its edge does not go through the pedestal.
func (t *Table) lift() float64 {
	sin, cos := math.Sincos(t.now.over)
	return (math.Abs(sin) + math.Abs(cos) - 1) / 2
}

// Turned gives where a point of the creation is on the pedestal.
func (t *Table) Turned(p Vec) Vec {
	p = t.Direction(p)
	p[1] += t.lift()
	return p
}

// Direction gives which way a direction of the creation points on the
// pedestal: its light, for one.
func (t *Table) Direction(d Vec) Vec {
	sin, cos := math.Sincos(t.now.over)
	return Vec{d[0], d[1]*cos - d[2]*sin, d[1]*sin + d[2]*cos}
}

// back is Turned the other way: a direction, or with a point the lift taken
// off first.
func (t *Table) back(d Vec) Vec {
	sin, cos := math.Sincos(-t.now.over)
	return Vec{d[0], d[1]*cos - d[2]*sin, d[1]*sin + d[2]*cos}
}

// Ray is a line of sight, in the creation's own space.
type Ray struct{ From, Way Vec }

// Ray gives the line of sight through a point of the picture: x to the
// right and y down, from its top left, in a picture w by h. Way is not of
// length 1: it goes evenly with x and y, which Across needs.
func (t *Table) Ray(x, y, w, h float64) Ray {
	eye, up := t.Camera()
	sin, cos := math.Sincos(t.now.turn)
	right := Vec{cos, 0, -sin}
	half := math.Tan(Lens / 2)
	way := eye.times(-1 / t.now.away)
	way = way.add(right.times((2*x - w) / h * half)).add(up.times((h - 2*y) / h * half))
	eye[1] -= t.lift()
	return Ray{t.back(eye), t.back(way)}
}

// Point gives where a point of the creation is in a picture w by h.
func (t *Table) Point(p Vec, w, h float64) (x, y float64) {
	eye, up := t.Camera()
	sin, cos := math.Sincos(t.now.turn)
	d := t.Turned(p).sub(eye)
	deep := d.dot(eye.times(-1/t.now.away)) * math.Tan(Lens/2)
	return w/2 + d.dot(Vec{cos, 0, -sin})/deep*h/2, h/2 - d.dot(up)/deep*h/2
}
