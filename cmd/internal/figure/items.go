package figure

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/gpumesh"
	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/rig"
)

// Slot is a place on the body where a thing is held.
type Slot uint8

const (
	MainHand Slot = iota // the right hand: a weapon
	OffHand              // the left hand: a shield
	slotCount
)

func (s Slot) String() string {
	if s == OffHand {
		return "off hand"
	}
	return "main hand"
}

// bone is the bone a slot's thing is carried on: the grip inside the
// fist, which the weapon hand's Wrist turns.
func (s Slot) bone() int {
	if s == OffHand {
		return pose.BoneGripL
	}
	return pose.BoneGripR
}

// hand is the fist that holds a slot's thing.
func (s Slot) hand() int {
	if s == OffHand {
		return pose.BoneHandL
	}
	return pose.BoneHandR
}

// Item is a thing a character holds: a weapon or a shield. It is not part
// of any one character: any character can hold any item.
type Item struct {
	Name string
	Slot Slot
	// Lo and Hi are the corners of the box the item fits in, measured from
	// its grip, in blocks, as it was sculpted: a sword's blade runs up +Y.
	Lo, Hi [3]float64

	// Alone says the item is the only thing held, as a starter weapon is
	// (#321): the other hand is empty, free for something else, such as
	// the bow's string (#341). An off-hand item held alone sits in the
	// fist as a weapon does, not on the arm as a shield does.
	Alone bool
	// String, for a bow, is where its string is tied at the two ends, in
	// its own frame, from the grip, in blocks (#341): the game draws the
	// string pulled back to the drawing hand (BowString).
	String *[2][3]float64

	// hung are the parts that hang from the item on a chain, the Ember
	// Censer's links and lantern (chain.go), with their meshes; hungIn says
	// they are placed in the world, and loose is where the item itself is
	// when the fist has let it go.
	hung     []piece
	hungMesh []rl.Mesh
	hungIn   bool
	loose    *rig.Mat

	shape *grid // what mesh was made from (Silhouette)
	mesh  rl.Mesh
	at    rig.Mat // how it sits in the hand: from the hand's frame to its own
}

// shieldAt is where a shield sits on the hand that carries it, in blocks.
// The fist is on the shield's +z side, and its outward face, with the
// boss, is -z (see Item.Outward).
var shieldAt = rig.Shift(0, 3*vox, -3.5*vox)

// Outward gives which way along its own z a flat item held in the off
// hand, a shield, faces out, toward an enemy: +1 or -1. It is the face
// away from the fist as third person holds it: the fist grips the other
// face, the back. The Keep shield's outward face is -z, its boss's side;
// its cross is painted through, so it shows on both faces (#275).
func (it *Item) Outward() float64 {
	grip := localIn(held(OffHand, 0), [3]float64{})
	if grip[2] > (it.Lo[2]+it.Hi[2])/2 {
		return -1
	}
	return 1
}

// held gives how a thing sits in the hand of its slot. raise is how far a
// weapon points up from straight ahead, in radians.
func held(slot Slot, raise float64) rig.Mat {
	if slot == OffHand {
		return shieldAt
	}
	// The arm hangs down, so straight ahead is a quarter turn up from it.
	return rig.Turned(rig.Turn{Axis: rig.Pitch, Angle: -math.Pi/2 + raise})
}

// newItem describes a sculpted thing. It is not yet on the graphics card.
func newItem(name string, slot Slot, g *grid, raise float64) *Item {
	v := float64(g.voxel())
	return &Item{
		Name: name, Slot: slot, at: held(slot, raise), shape: g,
		Lo: [3]float64{-float64(g.px) * v, -float64(g.py) * v, -float64(g.pz) * v},
		Hi: [3]float64{(float64(g.nx) - float64(g.px)) * v, (float64(g.ny) - float64(g.py)) * v, (float64(g.nz) - float64(g.pz)) * v},
	}
}

// items makes the things a sculpted character came with, and puts them on
// the graphics card when upload is set.
func (c *sculpt) items(upload bool) (weapon, shield *Item) {
	if c.weapon != nil {
		weapon = newItem(c.weaponName, MainHand, c.weapon, c.weaponTilt)
		if upload {
			weapon.mesh = c.weapon.mesh()
		}
	}
	if c.shield != nil {
		shield = newItem(c.shieldName, OffHand, c.shield, 0)
		if upload {
			shield.mesh = c.shield.mesh()
		}
	}
	return weapon, shield
}

func (it *Item) unload() {
	if it != nil {
		gpumesh.Free(&it.mesh)
		for i := range it.hungMesh {
			gpumesh.Free(&it.hungMesh[i])
		}
	}
}

// Items lists every item the characters came with, in the characters'
// order, each once.
func Items(models []Model) []*Item {
	var out []*Item
	for i := range models {
		for _, it := range []*Item{models[i].Weapon, models[i].Shield} {
			if it != nil {
				out = append(out, it)
			}
		}
	}
	return out
}

// Display is an item on its own, standing on its end at a place, to be
// looked at. Sun is how much of the sun reaches it, from 0 to 1.
type Display struct {
	Item    *Item
	X, Y, Z float32
	Yaw     float32
	Sun     float32
}

// frame is where the item stands: its lowest point on the ground.
func (d *Display) frame() rig.Mat {
	return rig.Shift(float64(d.X), float64(d.Y)-d.Item.Lo[1], float64(d.Z)).Then(rig.Turned(rig.Turn{Axis: rig.Yaw, Angle: float64(d.Yaw)}))
}

// Draw renders the item, lit by the sun and the sky. It must be called
// inside the 3D view.
func (d *Display) Draw() {
	lightFigure(d.Sun)
	d.body()
}

func (d *Display) body() {
	rl.DrawRenderBatchActive()
	d.Item.drawIn(d.frame())
}

// CastShadow draws the item as the sun sees it, as CastShadow does for a
// character.
func (d *Display) CastShadow() {
	if d == nil {
		castShadow(0, 0, 0, 0, nil)
		return
	}
	castShadow(d.X, d.Y, d.Z, d.Sun, d.body)
}

// edged gives what the weapon hand holds with the pose's BladeEdge turn
// (#220): spun about its own length, the +Y it was sculpted along, at the
// grip. The blade keeps its aim and the fist does not move. A turn of 0
// gives the item itself, so a pose that does not key it draws as before.
func edged(it *Item, turn float64) *Item {
	if it == nil || turn == 0 {
		return it
	}
	c := *it // the same mesh; only where it sits changes
	c.at = c.at.Then(rig.Turned(rig.Turn{Axis: rig.Yaw, Angle: turn}))
	return &c
}

// main gives what the right hand holds, as the pose turns it.
func (f *Figure) main() *Item { return edged(f.Main, f.Pose.BladeEdge) }

// Tip gives where in the world the far end of what a hand holds is: a
// weapon's tip, or a shield's middle; the hand itself when it holds
// nothing. The playground traces it to show an action's arcs.
func (f *Figure) Tip(slot Slot) [3]float64 {
	hand := f.place()[slot.bone()]
	it := f.main()
	if slot == OffHand {
		it = f.Off
	}
	if it == nil || f.Model.Kind != nil {
		return hand.Origin()
	}
	p := [3]float64{0, it.Hi[1], 0}
	if slot == OffHand {
		for k := range p {
			p[k] = (it.Lo[k] + it.Hi[k]) / 2
		}
	}
	return hand.Then(it.at).Apply(p)
}

// bladeOf gives where the tip of a held weapon is, carried on a grip, and
// which way its edge faces there: a unit length along the weapon's own
// +x, the edge on the side of the fingers while the blade points ahead.
func bladeOf(grip rig.Mat, it *Item) (tip, edge [3]float64) {
	at := grip.Then(it.at)
	tip = at.Apply([3]float64{0, it.Hi[1], 0})
	side := at.Apply([3]float64{1, it.Hi[1], 0})
	var n float64
	for k := range edge {
		edge[k] = side[k] - tip[k]
		n += edge[k] * edge[k]
	}
	if n = math.Sqrt(n); n > 0 {
		for k := range edge {
			edge[k] /= n
		}
	}
	return tip, edge
}

// Blade gives where in the world the tip of what the right hand holds is,
// and which way its edge faces: the playground traces both, to show
// whether a cut goes edge first. ok is false when it holds nothing.
func (f *Figure) Blade() (tip, edge [3]float64, ok bool) {
	if f.Main == nil || f.Model.Kind != nil {
		return tip, edge, false
	}
	tip, edge = bladeOf(f.place()[MainHand.bone()], f.main())
	return tip, edge, true
}

// Fist gives where in the world the middle of a hand's fist is: its grip.
func (f *Figure) Fist(slot Slot) [3]float64 { return f.place()[slot.bone()].Origin() }

// bladeLineOf gives the two ends of a held weapon along its length, carried
// on a grip: its low end (the pommel) and its tip.
func bladeLineOf(grip rig.Mat, it *Item) (low, tip [3]float64) {
	at := grip.Then(it.at)
	return at.Apply([3]float64{0, it.Lo[1], 0}), at.Apply([3]float64{0, it.Hi[1], 0})
}

// BladeLine gives where in the world the two ends of what the right hand
// holds are, along its length: its low end and its tip. The swing's trail
// follows it (#204). ok is false when it holds nothing.
func (f *Figure) BladeLine() (low, tip [3]float64, ok bool) {
	if f.Main == nil || f.Model.Kind != nil {
		return low, tip, false
	}
	low, tip = bladeLineOf(f.place()[MainHand.bone()], f.main())
	return low, tip, true
}

// stringOf gives where a bow's string is tied, in the world, held on a
// grip.
func stringOf(grip rig.Mat, it *Item) (top, bottom [3]float64) {
	at := grip.Then(it.at)
	return at.Apply(it.String[0]), at.Apply(it.String[1])
}

// BowString gives where the bow in the off hand has its string tied, and
// where the weapon hand is, which draws it (#341). ok is false for a
// figure holding no bow.
func (f *Figure) BowString() (top, bottom, hand [3]float64, ok bool) {
	if f.Off == nil || f.Off.String == nil || f.Model.Kind != nil {
		return top, bottom, hand, false
	}
	placed := f.place()
	top, bottom = stringOf(placed[OffHand.bone()], f.Off)
	return top, bottom, placed[MainHand.hand()].Origin(), true
}
