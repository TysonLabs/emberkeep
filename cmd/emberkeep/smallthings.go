package main

import (
	"math"

	"github.com/TysonLabs/emberkeep/internal/build"
	"github.com/TysonLabs/emberkeep/internal/codex"
	"github.com/TysonLabs/emberkeep/internal/detail"
	"github.com/TysonLabs/emberkeep/internal/fitting"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/view"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// Small Things (#459 part 5, docs/fine-building.md, "The player's tools"):
// the 3 cm pieces a player puts on a build. The code calls one a fitting.
// This file finds the one pointed at, works out where the one in hand
// goes, and places, takes, turns, mirrors and nudges them. What the left
// button does is leftHold's rule (buildinput.go).

// smallKinds is the game's catalogue of small things. A mistake in the data
// gives an empty one; a test finds it.
func smallKinds() *fitting.Catalogue {
	if c, err := fitting.Shipped(); err == nil {
		return c
	}
	return new(fitting.Catalogue)
}

// smallHold is how the small thing in hand is turned and moved from where
// it is aimed. It lasts as long as the same thing is in hand.
type smallHold struct {
	id     world.FittingID
	turn   int    // quarter turns from the way it would face by itself
	mirror bool   // flipped
	nudge  [3]int // in voxels, 3 cm
}

// maxSmallNudge is how far the arrow keys move a small thing from where it
// is aimed, in voxels on each axis: two blocks.
const maxSmallNudge = 2 * world.Voxels

// smallInHand gives the kind of small thing the chosen bar slot holds, or
// nil: for another slot, and while a box copy is being pasted.
func (g *game) smallInHand() *fitting.Spec {
	b := g.bar[g.slot]
	if g.pasting || b.Kind != proto.BarFitting || b.Index < 1 || b.Index >= int(world.FittingEnd) {
		return nil
	}
	return smallKinds().Spec(world.FittingID(b.Index))
}

// holdSmall forgets the turn, the flip and the nudge when another thing is
// in hand.
func (g *game) holdSmall() {
	var id world.FittingID
	if s := g.smallInHand(); s != nil {
		id = s.ID
	}
	if g.small.id != id {
		g.small = smallHold{id: id}
	}
}

// smallShape gives the voxels of a small thing of the world.
func smallShape(s *fitting.Spec, home [3]int, f world.Fitting) detail.FittingShape {
	lib, _ := detail.ShippedPieces() // read once; newDetail reports a mistake in them
	return detail.ShapeOf(lib, s, home, f)
}

// smallSeen is a small thing that the line of aim meets.
type smallSeen struct {
	spec    *fitting.Spec
	home    [3]int
	f       world.Fitting
	near    bool       // within reach
	at      [3]float64 // where the line meets it, in blocks
	fromTop bool       // the line enters by the top of its box
	// met says the line meets one of its voxels, not only its box: which,
	// and the way the side met looks.
	met         bool
	voxel, face [3]int
}

// smallFirst gives the small thing pointed at, when no block is before it:
// the first that the line of aim meets a voxel of, so a toy on a chair is
// pointed at, and not the chair whose back is over it. When the line meets
// only boxes, as between the rails of a fence, it is the first of those.
// One the eye is inside of is passed over: a body may stand in a doorway
// with its door, and that door is not what the player points at.
func (g *game) smallFirst() (s smallSeen, ok bool) {
	if g.mode == fighting || g.valley == nil || g.rayDir == ([3]float64{}) {
		return s, false
	}
	dir := g.rayDir
	length := math.Sqrt(dir[0]*dir[0] + dir[1]*dir[1] + dir[2]*dir[2])
	for a := range dir {
		dir[a] /= length
	}
	along := func(d float64) (p [3]float64) {
		for a := range p {
			p[a] = g.rayFrom[a] + dir[a]*d
		}
		return p
	}
	start := 0.0
	if g.third && !g.flying {
		// The camera is behind the player: what is between them is not
		// pointed at.
		for a := range dir {
			start += (g.eye[a] - g.rayFrom[a]) * dir[a]
		}
		start = max(start, 0)
	}
	w := g.aimed
	if w == nil {
		w = g.aimWorld()
	}
	from := along(start)
	end := min(blockFar(w, from, dir, aimLength()), aimLength()-start, world.ChunkSize)
	best := math.Inf(1)
	smallKinds().Along(w, from, dir, end, func(home [3]int, f world.Fitting, in float64) {
		if in <= 0 || in >= end {
			return // the line starts inside it, or a block is before it
		}
		spec := smallKinds().Spec(f.ID)
		shape := smallShape(spec, home, f)
		voxel, face, far, met := shape.Meet(from, dir, end)
		if !met {
			far = in
		}
		if s.met && !met || s.met == met && far >= best {
			return
		}
		top := from[1] + dir[1]*in
		best, ok = far, true
		s = smallSeen{
			spec: spec, home: home, f: f, at: along(start + far),
			near:    view.Near(g.origin(), home, armReach),
			fromTop: dir[1] < 0 && math.Abs(top-float64(shape.Hi[1])/world.Voxels) < 1e-6,
			met:     met, voxel: voxel, face: face,
		}
	})
	return s, ok
}

// seat gives the voxel where a thing that stands goes on the one pointed
// at (detail.FittingShape.Seat). ok is false when it does not go on it.
func (s smallSeen) seat(dir [3]float64) (voxel [3]int, ok bool) {
	if !s.met {
		return voxel, false
	}
	shape := smallShape(s.spec, s.home, s.f)
	return shape.Seat(s.voxel, s.face, dir)
}

// aimLength is how long the line of aim is: see lookAt.
func aimLength() float64 { return armReach + farShown + boomLength + boomLift }

// blockFar is how far along a line the first block is: the first small
// cube that is there, or a block with a shape of its own, such as a torch.
// It is infinite when there is none.
func blockFar(w *world.World, from, dir [3]float64, length float64) float64 {
	far := math.Inf(1)
	if _, _, d, ok := cubeAhead(w, from, dir, length); ok {
		far = d
	}
	if hit, _, at, ok := view.PickPoint(w, from, dir, length); ok && !w.At(hit[0], hit[1], hit[2]).Opaque() {
		d := 0.0
		for a := range at {
			d += (at[a] - from[a]) * dir[a]
		}
		far = min(far, d)
	}
	return far
}

// cubeAhead gives the first small cube on a line, the one just before it,
// and how far along the line the side between them is. dir has length 1.
func cubeAhead(w *world.World, from, dir [3]float64, length float64) (hit, before build.Piece, far float64, ok bool) {
	if hit, before, ok = build.PickPiece(w, from, dir, length); !ok {
		return hit, before, 0, false
	}
	for a := range dir {
		h, b := hit.Cell[a]*world.Parts+hit.Sub[a], before.Cell[a]*world.Parts+before.Sub[a]
		if h != b {
			return hit, before, (float64(max(h, b))/world.Parts - from[a]) / dir[a], true
		}
	}
	return hit, before, 0, false
}

// lookSmall is what a line aims at with a small thing in hand: the side of
// the first small cube, whatever the brush, so a thing goes in a carved
// corner too.
func (g *game) lookSmall(w *world.World, from, dir [3]float64) (t target) {
	hit, before, far, ok := cubeAhead(w, from, dir, aimLength())
	if !ok {
		return t
	}
	t.hit, t.before = hit.Cell, before.Cell
	t.face.Hit = t.hit
	for a := range dir {
		p := from[a] + dir[a]*far
		t.face.At[a] = p
		h, b := hit.Cell[a]*world.Parts+hit.Sub[a], before.Cell[a]*world.Parts+before.Sub[a]
		t.face.Normal[a] = b - h
		// The voxel just outside the side: half of the small cube before.
		t.voxel[a] = min(max(int(math.Floor(p*world.Voxels)), 2*b), 2*b+1)
		if b != h {
			t.voxel[a] = 2 * b
			if b < h {
				t.voxel[a]++
			}
		}
	}
	t.ok = view.Near(g.origin(), t.hit, armReach)
	t.far = !t.ok && view.Near(g.origin(), t.hit, armReach+farShown)
	return t
}

// smallPlan is where the small thing in hand goes, and why it cannot, if
// it cannot.
type smallPlan struct {
	spec *fitting.Spec
	home [3]int
	f    world.Fitting
	why  string // the line to say; "" when a right click puts it there
}

// smallLines are the words for a small thing that cannot go where it is
// aimed (docs/fine-building.md).
var smallLines = map[build.Refusal]string{
	build.NotYours:  "Only on your own land, and not over the road",
	build.InTheWay:  "Something is there",
	build.AlreadyIn: "Something is there",
	build.TooClose:  "Too many things here",
	build.PlotFull:  "Your land is full of small things",
	build.NotEarned: "A quest gives you this one",
}

// wrongSide is the line for a thing aimed at a side it does not go on.
func wrongSide(m fitting.Mount) string {
	switch m {
	case fitting.Wall:
		return "Try a wall"
	case fitting.Ceiling:
		return "Try a ceiling"
	}
	return "Try the floor"
}

// smallSpot gives where a right click puts the small thing in hand. The
// preview and the click both ask it. ok is false when there is nothing to
// show: nothing in hand or aimed at, or one of the same kind is pointed
// at, which is so right after a click.
//
// A thing that stands goes on another small thing when that is pointed at:
// a lamp on a table, a barrel on a barrel, a bear on a chair's seat. It
// sits on the piece's own voxels, not on the top of its box, and moves
// clear of a chair's back.
func (g *game) smallSpot() (p smallPlan, ok bool) {
	p.spec = g.smallInHand()
	if p.spec == nil || g.mode == fighting {
		return p, false
	}
	voxel, face, at := g.target.voxel, g.target.face.Normal, g.target.face.At
	near, aimed := g.reachable(), g.target.aimed()
	var on *detail.FittingShape // what it goes on, if that is a small thing
	if s, first := g.smallFirst(); first {
		same := s.spec.ID == p.spec.ID
		seat, sits := s.seat(g.rayDir)
		switch {
		case sits && p.spec.Mount == fitting.Floor && (!same || s.fromTop && s.face[1] > 0):
			shape := smallShape(s.spec, s.home, s.f)
			on, voxel, face, at = &shape, seat, [3]int{0, 1, 0}, s.at
			near, aimed = s.near, true
		case same:
			return p, false
		}
	}
	if !aimed {
		return p, false
	}
	eye := g.origin()
	toward := (int(fitting.Toward(eye[0]-at[0], eye[2]-at[2])) + g.small.turn) & 3
	var sits bool
	p.home, p.f, sits = p.spec.Seat(g.valleySeen(), voxel, face, uint8(toward), g.small.mirror)
	if !sits {
		p.f = world.Fitting{ID: p.spec.ID, Turn: uint8(toward), Mirror: g.small.mirror}
		p.home, p.f = besides(p.spec, voxel, face, p.f)
		p.why = wrongSide(p.spec.Mount)
		return p, true
	}
	if p.spec.Mount == fitting.Wall {
		p.home, p.f = turnedOnWall(p.spec, p.home, p.f, face, g.small.turn)
	}
	if on != nil {
		lo, hi := p.spec.Box(p.home, p.f)
		p.home, p.f = moved(p.home, p.f, on.Rest(lo, hi, voxel))
	}
	p.home, p.f = moved(p.home, p.f, g.small.nudge)
	switch {
	case !near:
		p.why = "Come a little closer"
	default:
		p.why = smallLines[build.CanPlaceFitting(g.valley, p.home, p.f, g.rules(true))]
	}
	return p, true
}

// valleySeen is the world the player sees: aimWorld, as the last look had
// it.
func (g *game) valleySeen() *world.World {
	if g.aimed != nil {
		return g.aimed
	}
	return g.aimWorld()
}

// moved gives a fitting moved by voxels: another place, and maybe another
// home.
func moved(home [3]int, f world.Fitting, by [3]int) ([3]int, world.Fitting) {
	for a := range home {
		v := home[a]*world.Voxels + int(f.At[a]) + by[a]
		home[a] = int(math.Floor(float64(v) / world.Voxels))
		f.At[a] = uint8(v - home[a]*world.Voxels)
	}
	return home, f
}

// besides puts a fitting's box against the side aimed at, in the middle of
// where it is aimed: for the orange ghost of a thing that does not go
// there.
func besides(s *fitting.Spec, voxel, face [3]int, f world.Fitting) ([3]int, world.Fitting) {
	home, f := moved([3]int{}, f, voxel)
	lo, hi := s.Box(home, f)
	var by [3]int
	for a := range by {
		switch {
		case face[a] > 0:
			by[a] = voxel[a] - lo[a]
		case face[a] < 0:
			by[a] = voxel[a] + 1 - hi[a]
		default:
			by[a] = voxel[a] - (lo[a]+hi[a])/2
		}
	}
	return moved(home, f, by)
}

// turnedOnWall turns a thing on a wall by quarter turns, and keeps it
// against the wall and in its place along it: a sign stands out over a
// door, a shutter stands open.
func turnedOnWall(s *fitting.Spec, home [3]int, f world.Fitting, face [3]int, turn int) ([3]int, world.Fitting) {
	if turn&3 == 0 {
		return home, f
	}
	lo, hi := s.Box(home, f)
	f.Turn = uint8((int(f.Turn) + turn) & 3)
	nlo, nhi := s.Box(home, f)
	var by [3]int
	for a := range by {
		switch {
		case face[a] > 0:
			by[a] = lo[a] - nlo[a]
		case face[a] < 0:
			by[a] = hi[a] - nhi[a]
		default:
			by[a] = (lo[a] + hi[a] - nlo[a] - nhi[a]) / 2
		}
	}
	return moved(home, f, by)
}

// placeSmall puts the small thing in hand where it is aimed, in the game's
// own copy of the world, and asks the server for the same. When it cannot
// go there it says why.
func (g *game) placeSmall() build.Edit {
	p, ok := g.smallSpot()
	if !ok {
		if s, first := g.smallFirst(); first && s.spec == g.smallInHand() {
			g.say(smallLines[build.AlreadyIn])
		}
		return build.Edit{}
	}
	if p.why != "" {
		g.say(p.why)
		return build.Edit{}
	}
	e := build.PlaceFittingIf(g.valley, p.home, p.f, g.rules(true))
	if e.Changed == 0 {
		return e
	}
	g.counted = false
	g.tell(proto.PlaceFitting{Cell: p.home, Fitting: p.f})
	g.stats.placed++
	g.placedItem(g.bar[g.slot])
	g.meet(codex.PlaceBlock, codexSmall)
	g.buildSwing()
	if !g.settings.ReducedMotion {
		g.smallPop = smallPop{left: smallPopTime}
		g.smallPop.lo, g.smallPop.hi = p.spec.Box(p.home, p.f)
	}
	return e
}

// takeSmall takes the small thing pointed at.
func (g *game) takeSmall() build.Edit {
	s, ok := g.smallFirst()
	if !ok || !s.near {
		return build.Edit{}
	}
	e := build.TakeFittingIf(g.valley, s.home, s.f, g.may)
	if e.Changed == 0 {
		return e
	}
	g.counted = false
	g.tell(proto.TakeFitting{Cell: s.home, Fitting: s.f})
	g.stats.broken++
	g.buildSwing()
	return e
}

// pickSmall is the middle button on a small thing: its kind goes in hand,
// turned and flipped as that one is. The turn of one on a wall is not
// known from the thing alone, so it hangs with its back to the wall.
func (g *game) pickSmall(s smallSeen) {
	g.pickToBar(proto.BarSlot{Kind: proto.BarFitting, Index: int(s.spec.ID)})
	g.small = smallHold{id: s.spec.ID, mirror: s.f.Mirror}
	if s.spec.Mount != fitting.Wall {
		eye := g.origin()
		g.small.turn = (int(s.f.Turn) - int(fitting.Toward(eye[0]-s.at[0], eye[2]-s.at[2]))) & 3
	}
}

// brushOrTurn is R: a quarter turn of the small thing in hand (#637), or
// else a bigger brush.
func (g *game) brushOrTurn() {
	if g.smallInHand() != nil && !g.pasting {
		g.turnHand()
		return
	}
	g.brush, g.pasting = build.BiggerBrush(g.brush), false
}

// turnHand is G: a quarter turn of the copy or the small thing in hand.
func (g *game) turnHand() {
	switch {
	case g.planning():
		g.turn = (g.turn + 1) & 3
	case g.smallInHand() != nil:
		g.holdSmall()
		g.small.turn = (g.small.turn + 1) & 3
	}
}

// mirrorHand is J: it flips the copy or the small thing in hand.
func (g *game) mirrorHand() {
	switch {
	case g.planning():
		g.mirror = !g.mirror
	case g.smallInHand() != nil:
		g.holdSmall()
		g.small.mirror = !g.small.mirror
	}
}

// choosePicture is a click on a picture in the Build Library: the thing goes
// on the bar and in hand, and the Library closes, so the next thing the
// player does is point at the house.
func (g *game) choosePicture(item proto.BarSlot) {
	g.offerToBar(item)
	g.closeLibrary()
	if s := g.smallInHand(); s != nil {
		where := map[fitting.Mount]string{fitting.Wall: "a wall", fitting.Ceiling: "a ceiling", fitting.Doorway: "a doorway"}[s.Mount]
		if where == "" {
			where = "the floor"
		}
		g.say("Point at " + where + " and right click")
		return
	}
	g.say("Point where you want it and right click")
}

// smallItems are the small things of a heading, in the catalogue's order.
func smallItems(group fitting.Group) []proto.BarSlot {
	out := make([]proto.BarSlot, 0, len(group.Kinds))
	for _, s := range group.Kinds {
		out = append(out, proto.BarSlot{Kind: proto.BarFitting, Index: int(s.ID)})
	}
	return out
}

// smallPop is the pop of a small thing just placed: a frame that closes
// on it.
type smallPop struct {
	lo, hi [3]int
	left   float64 // seconds
}

const smallPopTime = 0.18

// The Codex's names for what fine building meets (data/codex/materials.json).
const (
	codexSmall = "small_thing"
	codexMixed = "mixed_block"
	codexPaint = "paint"
)
