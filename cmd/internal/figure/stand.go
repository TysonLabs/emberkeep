package figure

import (
	"bytes"
	"io/fs"
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/gpumesh"
	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/rig"
	voxfile "github.com/TysonLabs/emberkeep/internal/vox"
	"github.com/TysonLabs/emberkeep/models"
)

// The armour stand (#604): a wooden stand that has a Look on, as a keeper
// would. The bare wood is a fitting that keepers place (fitting.ArmourStand),
// and NewStandGear is what they have put on it.

// StandName is the stand's name.
const StandName = "Armour stand"

// The stand is as tall as a keeper who stands on its foot: its bar is at
// their shoulders.
const (
	standPerBlock = 14
	standFoot     = 4.0 / standPerBlock // the top of its foot, where boots stand

	// The crossbar's lowest row, how far it reaches from the middle in the
	// file and on the stand, and how long the cap on each end is, in voxels.
	// On the stand it ends inside the shoulders of every tier's chest.
	barRow, barDrawn, barReach, barCap = 30, 12, 8, 3
)

// trimBar shortens the crossbar of the stand's file: the cap on each end moves
// in to barReach.
func trimBar(wood *grid) {
	mid := int(wood.pz)
	for y := barRow; y < wood.ny; y++ {
		for x := range wood.nx {
			at := func(out int, left bool) *rl.Color { // the out-th voxel from the middle
				z := mid + out
				if left {
					z = mid - 1 - out
				}
				return &wood.cells[(y*wood.nz+z)*wood.nx+x]
			}
			for _, left := range []bool{true, false} {
				for i := range barCap {
					*at(barReach-1-i, left) = *at(barDrawn-1-i, left)
				}
				for out := barReach; out < barDrawn; out++ {
					*at(out, left) = rl.Color{}
				}
			}
		}
	}
}

// How a weapon leans on the stand: its angle from upright, and how far in front
// of the middle it is. A long one passes in front of the shoulders.
const (
	swordLean, swordAhead = 25 * math.Pi / 180, 0.12
	longLean, longAhead   = 25 * math.Pi / 180, 0.2
)

// corners gives where the corners of a part's filled voxels are, with the part
// at a place.
func (g *grid) corners(at rig.Mat) [][3]float64 {
	v := float64(g.voxel())
	var out [][3]float64
	for y := range g.ny {
		for z := range g.nz {
			for x := range g.nx {
				if !g.filled(x, y, z) {
					continue
				}
				for c := range 8 {
					out = append(out, at.Apply([3]float64{
						(float64(x+c&1) - float64(g.px)) * v,
						(float64(y+c>>1&1) - float64(g.py)) * v,
						(float64(z+c>>2) - float64(g.pz)) * v,
					}))
				}
			}
		}
	}
	return out
}

// leanOn gives where a weapon is, of the parts in g, that stands on the ground
// at the right of the stand and leans in on its wood. up says that its grip end
// is on the ground.
func leanOn(wood *grid, g []standPart, up bool, lean, ahead float64) rig.Mat {
	turn := rig.Turned(rig.Turn{Axis: rig.Yaw, Angle: math.Pi / 2})
	if !up {
		turn = rig.Turned(rig.Turn{Axis: rig.Tilt, Angle: math.Pi}).Then(turn)
	}
	turn = rig.Turned(rig.Turn{Axis: rig.Tilt, Angle: -lean}).Then(turn)

	var corners [][3]float64
	for i := range g {
		corners = append(corners, g[i].g.corners(turn.Then(g[i].at))...)
	}
	low := math.Inf(1)
	for _, p := range corners {
		low = min(low, p[1])
	}
	// How far out the wood reaches in each row and column, and so how far out
	// the weapon has to be to touch it and not go in.
	w := float64(wood.voxel())
	side := math.Inf(-1)
	check := func(x, y int, edge float64) {
		for z := wood.nz - 1; z >= 0; z-- {
			if wood.filled(x, y, z) {
				side = max(side, (float64(z+1)-float64(wood.pz))*w-edge)
				break
			}
		}
	}
	row := func(p [3]float64) float64 { return (p[1]-low)/w + float64(wood.py) }
	for i, p := range corners {
		x := int(math.Floor((p[0]+ahead)/w + float64(wood.px)))
		check(x, int(math.Floor(row(p))), p[2])
		// After the quarter turn the weapon's local X and Y edges slope
		// across the wood's rows. Check both sides of each row boundary.
		for _, bit := range []int{1, 2} {
			if i&bit != 0 {
				continue
			}
			q := corners[i|bit]
			a, b := row(p), row(q)
			for y := int(math.Floor(min(a, b))) + 1; float64(y) < max(a, b); y++ {
				edge := p[2] + (q[2]-p[2])*(float64(y)-a)/(b-a)
				check(x, y-1, edge)
				check(x, y, edge)
			}
		}
	}
	return rig.Shift(ahead, -low, side).Then(turn)
}

// Stand is an armour stand with a look on, at a place: X, Y and Z are the
// middle of its foot, on the ground.
type Stand struct {
	X, Y, Z float32
	Yaw     float32
	Sun     float32

	parts []standPart
	whole rl.Mesh // all the parts as one, for NewStandGear
}

type standPart struct {
	g    *grid
	mesh rl.Mesh
	at   rig.Mat // from the stand's middle on the ground to the part
}

// NewStand makes a stand with a look on. A slot with no model leaves its place
// bare. With upload set it is put on the graphics card, which needs the window
// open; Unload frees it.
func NewStand(look Look, upload bool) (*Stand, error) {
	s, err := newStand(look, nil)
	if err != nil {
		return nil, err
	}
	if upload {
		for i := range s.parts {
			s.parts[i].mesh = s.parts[i].g.mesh()
		}
	}
	return s, nil
}

// NewStandGear makes what a look and a weapon put on a stand, without the
// stand's own wood: it is drawn over the fitting. The weapon, of a type that
// the tiers have no model for, may be nil, and gives way to the look's. All of
// it is one mesh, so that a hall full of stands costs one draw each.
func NewStandGear(look Look, weapon *Item, upload bool) (*Stand, error) {
	s, err := newStand(look, weapon)
	if err != nil {
		return nil, err
	}
	s.parts = s.parts[1:]
	if upload {
		s.whole = joined(s.parts)
	}
	return s, nil
}

// joined puts parts on the graphics card as one mesh, each at its place.
func joined(parts []standPart) rl.Mesh {
	var pos, nrm []float32
	var col []uint8
	for i := range parts {
		p, n, c := parts[i].g.faces()
		at, o := parts[i].at, parts[i].at.Origin()
		for k := 0; k < len(p); k += 3 {
			v := at.Apply([3]float64{float64(p[k]), float64(p[k+1]), float64(p[k+2])})
			d := at.Apply([3]float64{float64(n[k]), float64(n[k+1]), float64(n[k+2])})
			long := math.Hypot(math.Hypot(d[0]-o[0], d[1]-o[1]), d[2]-o[2])
			for a := range v {
				pos = append(pos, float32(v[a]))
				nrm = append(nrm, float32((d[a]-o[a])/long))
			}
		}
		col = append(col, c...)
	}
	if len(pos) == 0 {
		return rl.Mesh{}
	}
	m := rl.Mesh{VertexCount: int32(len(pos) / 3), TriangleCount: int32(len(pos) / 9), Vertices: &pos[0], Normals: &nrm[0], Colors: &col[0]}
	gpumesh.Upload(&m)
	return m
}

// bits gives the parts of an item, in its own frame.
func (it *Item) bits() []standPart {
	out := []standPart{{g: it.shape, at: rig.Identity}}
	for _, p := range it.placedPieces(rig.Identity) {
		out = append(out, standPart{g: p.g, at: p.at})
	}
	if it.bow != nil {
		b := *it.bow // at rest, whatever a keeper does with it
		b.held, b.fan, b.nock = 0, 0, b.middle()
		var buf [bowPieces]bowPiece
		for _, p := range b.pieces(&buf) {
			out = append(out, standPart{g: b.grids[p.shape], at: p.at})
		}
	}
	return out
}

// newStand makes a stand with a look on, and a weapon where the look has none.
func newStand(look Look, weapon *Item) (*Stand, error) {
	for _, slot := range ShownSlots() {
		if err := new(Look).Put(slot, *look.at(slot)); err != nil {
			return nil, err
		}
	}
	b, err := fs.ReadFile(models.Props, "props/armor_stand.vox")
	if err != nil {
		return nil, err
	}
	v, err := voxfile.Decode(bytes.NewReader(b))
	if err != nil {
		return nil, err
	}
	wood, err := fromVox(v, [3]float64{13, 9.5, 0}, nil, standPerBlock, true)
	if err != nil {
		return nil, err
	}
	trimBar(wood)
	s := &Stand{parts: []standPart{{g: wood, at: rig.Shift(0, 0, 0)}}}
	add := func(g *grid, at rig.Mat) {
		if g != nil {
			s.parts = append(s.parts, standPart{g: g, at: at})
		}
	}

	// What a keeper would wear hangs where a keeper would have it.
	d, err := gearSets[0].sculpt().dressed(look)
	if err != nil {
		return nil, err
	}
	still := pose.Pose{Body: voxBody}
	placed := voxBody.Rig().Place(still.Stance(nil), rig.Shift(0, standFoot+voxBody.Thigh+voxBody.Shin+voxBody.Foot, 0), nil)
	for bone := range placed {
		if isArm(bone) && bone != pose.BoneUpperArmR && bone != pose.BoneUpperArmL {
			// No arm fills the sleeves: the gloves hang from the bar.
			placed[bone] = rig.Shift(0, voxBody.UpperArm, 0).Then(placed[bone])
			add(d.swap[bone], placed[bone])
		} else if !isArm(bone) {
			add(d.swap[bone], placed[bone])
		}
	}
	for _, l := range d.over {
		if !l.body {
			add(l.g, placed[l.bone])
		}
	}
	cape, err := capeOf(look.Cape)
	if err != nil {
		return nil, err
	}
	if cape != nil {
		add(cape.collar.of.grid(), placed[wornBack])
		add(cape.cloth.of.grid(), cape.clothAt(placed[wornBack], capeHangs/2))
	}
	main, off, err := heldBy(look)
	if err != nil {
		return nil, err
	}
	// A weapon leans on the right of the stand: a blade on its point, a long
	// haft on its end. A shield leans on the front of it.
	if main == nil {
		main = weapon
	}
	if main != nil {
		lean, ahead := swordLean, swordAhead
		if main.Alone {
			lean, ahead = longLean, longAhead
		}
		bits := main.bits()
		at := leanOn(wood, bits, main.haft != nil && main.haft[1] > 0, lean, ahead)
		for _, b := range bits {
			add(b.g, at.Then(b.at))
		}
	}
	if off != nil {
		// After the quarter turn, the bottom and back corner of each
		// filled cell is lowest in the lean. Ignore empty border rows.
		const lean = 0.2
		sin, cos := math.Sincos(lean)
		g := off.shape
		low := math.Inf(1)
		for y := range g.ny {
			for z := range g.nz {
				for x := range g.nx {
					if g.filled(x, y, z) {
						low = min(low, (float64(y)-float64(g.py))*cos-(float64(z+1)-float64(g.pz))*sin)
						break
					}
				}
			}
		}
		add(g, rig.Shift(0.75, -low*float64(g.voxel()), -0.45).
			Then(rig.Turned(rig.Turn{Axis: rig.Pitch, Angle: lean})).
			Then(rig.Turned(rig.Turn{Axis: rig.Yaw, Angle: math.Pi / 2})))
	}
	return s, nil
}

// Draw renders the stand, lit by the sun and the sky. It must be called inside
// the 3D view.
func (s *Stand) Draw() {
	lightFigure(s.Sun)
	s.body()
}

func (s *Stand) body() {
	rl.DrawRenderBatchActive()
	s.drawAt(rig.Shift(float64(s.X), float64(s.Y), float64(s.Z)).Then(rig.Turned(rig.Turn{Axis: rig.Yaw, Angle: float64(s.Yaw)})))
}

func (s *Stand) drawAt(at rig.Mat) {
	if s.whole.VertexCount > 0 {
		part(s.whole, at)
		return
	}
	for i := range s.parts {
		part(s.parts[i].mesh, at.Then(s.parts[i].at))
	}
}

// CastShadow draws the stand as the sun sees it, as CastShadow does for a
// character.
func (s *Stand) CastShadow() {
	castShadow(s.X, s.Y, s.Z, s.Sun, s.body)
}

// Unload takes the stand off the graphics card.
func (s *Stand) Unload() {
	gpumesh.Free(&s.whole)
	for i := range s.parts {
		gpumesh.Free(&s.parts[i].mesh)
	}
}

// Box gives the corners of the box the stand and all it has on fit in, from
// the middle of its foot, in blocks.
func (s *Stand) Box() (lo, hi [3]float64) {
	for k := range lo {
		lo[k], hi[k] = math.Inf(1), math.Inf(-1)
	}
	for i := range s.parts {
		for _, p := range s.parts[i].g.corners(s.parts[i].at) {
			for k := range p {
				lo[k], hi[k] = min(lo[k], p[k]), max(hi[k], p[k])
			}
		}
	}
	return lo, hi
}

// Item gives the stand as a thing to look at on its own (Display), as the
// playground shows it. No hand holds it.
func (s *Stand) Item() *Item {
	it := &Item{Name: StandName, stand: s}
	it.Lo, it.Hi = s.Box()
	return it
}
