package figure

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/rig"
)

// The Ember Censer in pieces (#478): the handle in the fist, three links
// and the lantern, each drawn where the pose's chain has it (pose.Chain).

// piece is one sculpted part of a thing in more than one part.
type piece struct {
	g  *grid
	at rig.Mat // in the world, or in the item's own frame
	// from and to are the chain points the piece hangs between.
	from, to int
	// turn is how far it is turned about its length, in radians: every
	// other link stands across the one before.
	turn float64
}

// linkGrid is one link of the chain, a flat brass ring with its joint at
// the top.
func linkGrid() *grid {
	g := newGrid(3, 4, 1, 1.5, 3.4, 0.5)
	g.box(0, 0, 0, 2, 3, 0, brass)
	g.set(1, 1, 0, rl.Color{}) // the hole
	g.set(1, 2, 0, rl.Color{})
	return g
}

// lanternGrid is the brass lantern, its ring at the joint, with embers
// glowing in two windows on each side.
func lanternGrid() *grid {
	g := newGrid(7, 13, 7, 3.5, 12, 3.5)
	g.shell(0, 2, 0, 6, 9, 6, brass)
	g.box(1, 3, 1, 5, 8, 5, warmGold)
	g.box(0, 0, 0, 6, 1, 6, brass)
	g.box(0, 9, 0, 6, 9, 6, brass)
	g.box(1, 10, 1, 5, 10, 5, brass) // the lid
	g.box(2, 11, 2, 4, 11, 4, brass)
	g.set(3, 12, 3, brass) // the ring
	for y := 3; y <= 8; y++ {
		c := warmGold
		if y <= 5 {
			c = emberCream // brightest low down, where the embers lie
		}
		for _, a := range [...]int{1, 2, 4, 5} {
			g.set(a, y, 0, c)
			g.set(a, y, 6, c)
			g.set(0, y, a, c)
			g.set(6, y, a, c)
		}
	}
	return g
}

var emberCream = glow(255, 246, 214)

// handleGrid is the censer's wooden handle, its grip at the joint.
func handleGrid() *grid {
	g := newGrid(1, 4, 1, 0.5, 1, 0.5)
	g.box(0, 0, 0, 0, 3, 0, woodDark)
	return g
}

// censerGrid is the whole censer in one part, hanging straight: its box,
// and the thing the storyboards draw.
func censerGrid() *grid {
	g := newGrid(7, 25, 7, 3.5, 22, 3.5)
	copy(g.cells, lanternGrid().cells)
	for y := 13; y < 21; y += 2 {
		g.set(3, y, 3, brass) // the chain
	}
	g.box(3, 21, 3, 3, 24, 3, woodDark) // the handle in the fist
	return g
}

// hangingPieces are the censer's links and lantern.
func hangingPieces() []piece {
	link := linkGrid()
	return []piece{
		{g: link, from: 0, to: 1},
		{g: link, from: 1, to: 2, turn: math.Pi / 2},
		{g: link, from: 2, to: 3},
		{g: lanternGrid(), from: pose.ChainRing, to: pose.ChainBottom},
	}
}

// placeHung puts the pieces where a chain's points are, in the chain's
// frame.
func placeHung(pieces []piece, c *pose.Chain) []piece {
	out := make([]piece, len(pieces))
	for i, p := range pieces {
		p.at = hangFrom(c.At[p.from], c.At[p.to]).Then(rig.Turned(rig.Turn{Axis: rig.Yaw, Angle: p.turn}))
		out[i] = p
	}
	return out
}

// hangFrom gives the frame of a thing that hangs from one point toward
// another, turned the shortest way from hanging straight down.
func hangFrom(a, b [3]float64) rig.Mat {
	up := [3]float64{a[0] - b[0], a[1] - b[1], a[2] - b[2]}
	n := math.Sqrt(up[0]*up[0] + up[1]*up[1] + up[2]*up[2])
	if n < 1e-9 {
		return rig.Shift(a[0], a[1], a[2])
	}
	x, y, z := up[0]/n, up[1]/n, up[2]/n
	if y < -0.9999 { // upside down: any way round is as short
		return rig.Mat{1, 0, 0, 0, -1, 0, 0, 0, -1, a[0], a[1], a[2]}
	}
	k := 1 / (1 + y)
	return rig.Mat{
		1 - x*x*k, x, -x * z * k,
		-x, y, -z,
		-x * z * k, z, 1 - z*z*k,
		a[0], a[1], a[2],
	}
}

// straightChain is the censer's chain as it was sculpted, in the item's
// own frame: hanging down from the handle.
func straightChain() pose.Chain {
	return pose.Chain{}.Straight([3]float64{0, -pose.ChainHandle, 0})
}

// hang gives what the weapon hand holds with its chain where the pose has
// it. grip is where the fist's grip is in the world, and body the frame
// the chain's points are in: the ground under the body, facing its way.
// With no chain in the pose the lantern hangs straight down.
func hang(it *Item, c pose.Chain, grip, body rig.Mat, size float64) *Item {
	if it == nil || it.hung == nil {
		return it
	}
	out := *it // the same meshes; only where they are changes
	foot := grip.Then(it.at).Apply([3]float64{0, -pose.ChainHandle, 0})
	if !c.On {
		c = c.Straight([3]float64{})
	}
	// The pose drawn may not be quite the one the chain was moved with, so
	// the chain goes to the hand that holds it; a lantern stood on the
	// ground stays there.
	drawn := body.Apply(c.At[pose.ChainFoot])
	var d [3]float64
	for k := range d {
		d[k] = (foot[k] - drawn[k]) * c.Held * (1 - c.Stood)
	}
	move := rig.Shift(d[0], d[1], d[2]).Then(body)
	if size != 1 { // about the hand, as first person draws the arm
		s, h := rig.Scaled(size, size, size), c.At[pose.ChainFoot]
		move = move.Then(rig.Shift(h[0], h[1], h[2])).Then(s).Then(rig.Shift(-h[0], -h[1], -h[2]))
	}
	out.hung = placeHung(it.hung, &c)
	for i := range out.hung {
		out.hung[i].at = move.Then(out.hung[i].at)
	}
	out.hungIn = true
	if c.Held < 0.5 {
		// Let go: the handle lies along from the link it hangs on.
		loose := move.Then(hangFrom(c.At[0], c.At[1])).Then(rig.Shift(0, pose.ChainHandle, 0))
		out.loose = &loose
	}
	return &out
}

// draw draws an item: its own part in the frame at, held or stood, its
// hanging pieces where hang put them, or as sculpted, and a bow's limbs,
// string and arrow (bow.go).
func (it *Item) draw(at rig.Mat) {
	if it.loose != nil {
		at = *it.loose
	}
	if it.stand != nil {
		it.stand.drawAt(at)
		return
	}
	part(it.mesh, at)
	for i, p := range it.placedPieces(at) {
		part(it.hungMesh[i], p.at)
	}
	if it.bow == nil {
		return
	}
	var buf [bowPieces]bowPiece
	for _, p := range it.bow.pieces(&buf) {
		part(it.bow.meshes[p.shape], at.Then(p.at))
	}
}

// placedPieces gives the hanging pieces in the world.
func (it *Item) placedPieces(at rig.Mat) []piece {
	if it.hung == nil || it.hungIn {
		return it.hung
	}
	c := straightChain()
	out := placeHung(it.hung, &c)
	for i := range out {
		out[i].at = at.Then(out[i].at)
	}
	return out
}

// upload puts the item's parts on the graphics card. The window must be
// open.
func (it *Item) upload(g *grid) {
	it.mesh = g.mesh()
	it.hungMesh = make([]rl.Mesh, len(it.hung))
	for i := range it.hung {
		m := it.hung[i].g.mesh()
		it.hungMesh[i] = m
	}
}

// hanging gives what the right hand holds, its chain placed.
func (f *Figure) hanging(placed []rig.Mat) *Item {
	body := rig.Shift(float64(f.X), float64(f.Y), float64(f.Z)).Then(rig.Turned(rig.Turn{Axis: rig.Yaw, Angle: float64(f.Yaw)}))
	return hang(f.main(), f.Pose.Chain, placed[MainHand.bone()], body, 1)
}

// hanging gives what the right hand holds in first person. The lantern
// swings as in third person, from the hand the view shows. While it stands
// on the ground it is below the view, and the hand is empty.
func (f *FirstPerson) hanging(placed []rig.Mat) *Item {
	it := f.main()
	if it == nil || it.hung == nil {
		return it
	}
	c := f.Pose.Chain
	if c.Stood > 0.5 || c.On && c.Held < 0.5 {
		return nil
	}
	c.Stood, c.Held = 0, 1
	return hang(it, c, placed[MainHand.bone()], rig.Turned(rig.Turn{Axis: rig.Yaw, Angle: f.Yaw}), f.View.Side(false).Scale)
}
