package figure

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/internal/rig"
)

// A bow that bends (#478). The grip is the item's own mesh. Each limb is a
// chain of short pieces, one jointed on the next, so the wood curves; the
// string is two straight lengths from the limbs' tips to the nock. Where
// the string is held is the pose's: StringDraw says how much of the way
// the string hand has taken it, and the limbs bend until the string is as
// long as it is at rest. So a clip's keys draw the bow, in every view and
// for every player, and nothing else needs to be told.
//
// The arrow on the string is drawn with it, from the nock past the grip,
// and ArrowFan above 0 lays two more beside it, that far to each side.

const (
	bowVoxel  = 1.0 / 32
	limbParts = 4 // pieces of one limb
	limbRows  = 7 // rows of voxels in one piece
	gripRows  = 6 // rows of the grip, from its middle to where a limb starts

	bowRest = 5 * math.Pi / 180  // how far each limb joint bends with the string at rest
	bowMost = 19 * math.Pi / 180 // and at the most; past it the string gives
)

// The bow's pieces, by their place in bow.grids and bow.meshes.
const (
	bowString = limbParts + iota
	bowArrow
	bowShapes
)

// bow is what a bow that bends is drawn with.
type bow struct {
	grids  [bowShapes]*grid
	meshes [bowShapes]rl.Mesh // empty until it is put on the graphics card
	length float64            // half the string, in blocks

	// How it is drawn now: drawn gives a copy of the item with these set.
	nock  [3]float64 // where the string is held, in the bow's frame
	held  float64    // how much of the way there the string is, 0 to 1
	fan   float64    // the angle between the arrows, in radians
	thick float64    // how thick the string is drawn, in blocks
}

// bowPiece is one of the bow's shapes where it is, in the bow's frame.
type bowPiece struct {
	shape int
	at    rig.Mat
}

// bowPieces is the most pieces a bow is drawn as: two limbs, the string's
// two lengths and three arrows.
const bowPieces = 2*limbParts + 2 + 3

// newBow sculpts the pieces.
func newBow() *bow {
	b := &bow{thick: stringThird}
	band := rgb(106, 67, 38)
	for i := range limbParts {
		// One row reaches down into the piece below, so the wood shows no
		// crack at the joint as it bends.
		g := newGrid(4, limbRows+1, 3, 1.5, 1, 1.5)
		g.size = bowVoxel
		for y := 0; y <= limbRows; y++ {
			c := wood
			if row := i*limbRows + y; row/4%4 == 0 {
				c = band
			}
			wide, deep := 3, 2
			if i > 0 {
				wide = 2
			}
			if i == limbParts-1 {
				wide, deep = 1, 1
				if y >= limbRows-1 {
					c = woodDark // the nock the string is tied in
				}
			}
			g.box(0, y, 0, wide, y, deep, c)
		}
		b.grids[i] = g
	}
	s := newGrid(1, 1, 1, 0.5, 0, 0.5) // stretched to its length by pieces
	s.size = bowVoxel
	s.set(0, 0, 0, cream)
	b.grids[bowString] = s
	b.grids[bowArrow] = arrowGrid()
	b.length = b.tip(bowRest)[1]
	return b
}

// arrowGrid is an arrow along +x, from the nock at its tail.
func arrowGrid() *grid {
	const long = 52
	steel := rgb(196, 204, 212)
	g := newGrid(long, 6, 6, 0, 3, 3)
	g.size = bowVoxel
	g.box(0, 2, 2, long-6, 3, 3, rgb(217, 192, 138))
	g.box(1, 0, 2, 10, 5, 3, cream) // the feathers, a cross
	g.box(1, 2, 0, 10, 3, 5, cream)
	g.box(long-8, 0, 2, long-6, 5, 3, steel)
	g.box(long-8, 2, 0, long-6, 3, 5, steel)
	g.box(long-6, 1, 1, long-4, 4, 4, steel)
	g.box(long-4, 2, 2, long-1, 3, 3, steel)
	return g
}

// limb gives where each piece of the upper limb is, with every joint bent
// by an angle, and where the tip is.
func (b *bow) limb(bend float64) (at [limbParts]rig.Mat, tip [3]float64) {
	m := rig.Shift(0, gripRows*bowVoxel, 0)
	for i := range at {
		m = m.Then(rig.Turned(rig.Turn{Axis: rig.Pitch, Angle: bend}))
		at[i] = m
		m = m.Then(rig.Shift(0, limbRows*bowVoxel, 0))
	}
	return at, m.Origin()
}

func (b *bow) tip(bend float64) [3]float64 {
	_, tip := b.limb(bend)
	return tip
}

// middle is where the string is held with nobody drawing it: straight
// between the tips.
func (b *bow) middle() [3]float64 { return [3]float64{b.tip(bowRest)[0], 0, 0} }

// string gives where the string is held now.
func (b *bow) string() [3]float64 {
	mid := b.middle()
	if !(b.held > 0) {
		return mid
	}
	for k := range mid {
		mid[k] += (b.nock[k] - mid[k]) * b.held
	}
	return mid
}

// bend gives how far the limbs' joints bend for the string to reach from
// tip to nock to tip, no longer than it is at rest.
func (b *bow) bend(nock [3]float64) float64 {
	long := func(bend float64) float64 {
		tip := b.tip(bend)
		low := [3]float64{tip[0], -tip[1], tip[2]}
		return (apart(tip, nock) + apart(low, nock)) / 2
	}
	lo, hi := bowRest, bowMost
	if long(lo) <= b.length {
		return lo
	}
	if long(hi) >= b.length {
		return hi
	}
	for range 24 {
		if mid := (lo + hi) / 2; long(mid) > b.length {
			lo = mid
		} else {
			hi = mid
		}
	}
	return hi
}

func apart(a, b [3]float64) float64 {
	return math.Sqrt((a[0]-b[0])*(a[0]-b[0]) + (a[1]-b[1])*(a[1]-b[1]) + (a[2]-b[2])*(a[2]-b[2]))
}

// tips gives where the string is tied now, the upper end first.
func (b *bow) tips() (top, bottom [3]float64) {
	top = b.tip(b.bend(b.string()))
	return top, [3]float64{top[0], -top[1], -top[2]}
}

// pieces gives every piece but the grip where it is now, in the bow's
// frame.
func (b *bow) pieces(buf *[bowPieces]bowPiece) []bowPiece {
	out := buf[:0]
	nock := b.string()
	limb, tip := b.limb(b.bend(nock))
	// The lower limb is the upper one turned half round the way it shoots.
	over := rig.Turned(rig.Turn{Axis: rig.Tilt, Angle: math.Pi})
	for i, m := range limb {
		out = append(out, bowPiece{i, m}, bowPiece{i, over.Then(m)})
	}
	for _, end := range [2][3]float64{tip, over.Apply(tip)} {
		out = append(out, bowPiece{bowString, between(end, nock).Then(rig.Scaled(b.thick/bowVoxel, apart(end, nock)/bowVoxel, b.thick/bowVoxel))})
	}
	// The arrow is on the string from when the hand takes it until it is
	// let go, and points over the grip.
	if b.held > 0.4 && nock[0] < b.middle()[0]+0.1 {
		aim := math.Atan2(-nock[1], 0.1-nock[0])
		side := math.Atan2(-nock[2], 0.1-nock[0])
		put := func(fan float64) {
			out = append(out, bowPiece{bowArrow, rig.Shift(nock[0], nock[1], nock[2]).
				Then(rig.Turned(rig.Turn{Axis: rig.Yaw, Angle: side})).
				Then(rig.Turned(rig.Turn{Axis: rig.Pitch, Angle: aim + fan}))})
		}
		put(0)
		if b.fan > 0 {
			put(b.fan)
			put(-b.fan)
		}
	}
	return out
}

// between gives a frame at a point whose +y points at another.
func between(from, to [3]float64) rig.Mat {
	y := norm([3]float64{to[0] - from[0], to[1] - from[1], to[2] - from[2]})
	other := [3]float64{0, 0, 1}
	if math.Abs(y[2]) > 0.9 {
		other = [3]float64{1, 0, 0}
	}
	x := norm(cross(y, other))
	z := cross(x, y)
	return rig.Mat{x[0], y[0], z[0], x[1], y[1], z[1], x[2], y[2], z[2], from[0], from[1], from[2]}
}

// upload puts the pieces on the graphics card: the window must be open.
func (b *bow) upload() {
	for i, g := range b.grids {
		m := g.mesh()
		b.meshes[i] = m
	}
}

// drawnBow gives what the off hand holds as the pose draws it: a bow with
// its string at the hand that holds it, or the thing itself. fist is the
// grip of the string hand and grip the bow's, both in the world.
func drawnBow(it *Item, grip, fist rig.Mat, held, fan, thick float64) *Item {
	if it == nil || it.bow == nil {
		return it
	}
	c, b := *it, *it.bow // the same meshes; only how it is drawn changes
	b.held, b.fan, b.thick = math.Max(0, math.Min(1, held)), fan, thick
	if b.held > 0 {
		b.nock = localIn(grip.Then(it.at), fist.Origin())
		b.nock[0] += 0.1 // the fingers hold it, not the palm
	}
	c.bow = &b
	return &c
}

// The string's thickness, in blocks: in third person, and in first, where
// it is close to the eye.
const (
	stringThird = 0.03
	stringFirst = 0.012
)

// draw draws the item, held or stood where at says.
func (it *Item) draw(at rig.Mat) {
	part(it.mesh, at)
	if it.bow == nil {
		return
	}
	var buf [bowPieces]bowPiece
	for _, p := range it.bow.pieces(&buf) {
		part(it.bow.meshes[p.shape], at.Then(p.at))
	}
}

// nockOf gives where a bow's string is held as it is drawn (drawnBow),
// carried on a grip.
func nockOf(grip rig.Mat, it *Item) [3]float64 {
	return grip.Then(it.at).Apply(it.bow.string())
}

// off gives what the left hand holds, as the pose draws it.
func (f *Figure) off(placed []rig.Mat) *Item {
	return drawnBow(f.Off, placed[OffHand.bone()], placed[MainHand.bone()], f.Pose.StringDraw, f.Pose.ArrowFan, stringThird)
}

// off is Figure.off as first person shows it.
func (f *FirstPerson) off(placed []rig.Mat) *Item {
	return drawnBow(f.gripped(), placed[OffHand.bone()], placed[MainHand.bone()], f.Pose.StringDraw, f.Pose.ArrowFan, stringFirst)
}

// BowNock gives where in the world the string of the bow in the off hand
// is held, or its middle when nobody draws it. ok is false for a figure
// holding no bow.
func (f *Figure) BowNock() (at [3]float64, ok bool) {
	if f.Off == nil || f.Off.bow == nil || f.Model.Kind != nil {
		return at, false
	}
	placed := f.place()
	return nockOf(placed[OffHand.bone()], f.off(placed)), true
}

// BowNock is Figure.BowNock as first person shows it.
func (f *FirstPerson) BowNock() (at [3]float64, ok bool) {
	if f.Off == nil || f.Off.bow == nil || f.Build {
		return at, false
	}
	placed := f.place()
	return nockOf(placed[OffHand.bone()], f.off(placed)), true
}
