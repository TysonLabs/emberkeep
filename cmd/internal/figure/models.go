// Package figure draws a character: a body of sculpted voxel parts on
// joints, lit by the sun and the sky, with a shadow of its own shape. The
// game and the playground both use it.
//
// It uses the graphics library, so it lives under cmd and not under the
// top-level internal folder, which must work with no window. It keeps its
// materials and the shadow's picture in the package, so one program has
// one of each. Call Load once the window is open.
package figure

import (
	"errors"
	"maps"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/gpumesh"

	"github.com/TysonLabs/emberkeep/internal/creature"
	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/rig"
)

// Model is a character in one set of gear, sculpted and on the graphics
// card.
type Model struct {
	Name string
	Note string // one line to show the player
	Body pose.Body
	Rig  *rig.Rig // its skeleton
	// Kind is set for a creature that is not a person. Its pose comes from
	// a creature.Animator, by way of the Figure's Stance and Lift.
	Kind *creature.Kind
	// Weapon and Shield are the items the character came with. Either may
	// be nil. Any character can hold them.
	Weapon, Shield *Item
	// wornMain and wornOff are the loot pieces a look put in its hands
	// (Dress, Hands), or nil.
	wornMain, wornOff *Item
	// Cape is the cape it came with (Dress), or nil. A Figure's own Cape is
	// worn in its place.
	Cape *Cape
	vox  *voxParts
	// sculpt is what a person is made of, kept so that the hands slot
	// can show another piece (WearHands). It is nil for a creature.
	sculpt *sculpt
	// halos are where a creature's glowing voxels have a halo (halo.go).
	halos []boneSpot
	looks map[string]*lookParts // a creature's other looks, by name (looks.go)
	// fistLo and fistHi are the corners of the box of the left hand's
	// part, in blocks, in the frame of the hand bone: the fist that
	// FistSight looks at.
	fistLo, fistHi [3]float64

	// Room that is used again each time the character is placed.
	stance rig.Stance
	placed []rig.Mat
}

// newModel makes a character from its sculpt. With upload set its parts
// are put on the graphics card, which needs the window open.
func newModel(name, note string, c *sculpt, upload bool) Model {
	m := Model{Name: name, Note: note, Body: voxBody, Rig: voxBody.Rig(), sculpt: c}
	if c != nil {
		m.Weapon, m.Shield = c.items(upload)
		m.fistLo, m.fistHi = boxOf(c.parts()[pose.BoneHandL])
		if upload {
			m.vox = c.upload()
		}
	}
	return m
}

// boxOf gives the corners of the box round a part's filled cells, among
// those it draws, in blocks from its joint.
func boxOf(g *grid) (lo, hi [3]float64) {
	if g == nil {
		return lo, hi
	}
	v := float64(g.voxel())
	joint := [3]float64{float64(g.px), float64(g.py), float64(g.pz)}
	first := true
	rlo, rhi := g.rows()
	clo, chi := g.cols()
	for y := rlo; y < rhi; y++ {
		for z := range g.nz {
			for x := clo; x < chi; x++ {
				if !g.filled(x, y, z) {
					continue
				}
				for k, c := range [3]int{x, y, z} {
					a, b := (float64(c)-joint[k])*v, (float64(c)+1-joint[k])*v
					if first || a < lo[k] {
						lo[k] = a
					}
					if first || b > hi[k] {
						hi[k] = b
					}
				}
				first = false
			}
		}
	}
	return lo, hi
}

// WearHands puts the hands of another character on this one: the hands
// slot showing its own piece (#193). The hand sits on the wrist as this
// character's own does, and what the hand holds stays where it was: it is
// on the hand bone, not on the part. A character with no hand part of its
// own gives its fist, cut from its forearm at the wrist. Both must be
// people, not creatures.
func (m *Model) WearHands(from *Model) error {
	if m.sculpt == nil || from.sculpt == nil {
		return errors.New("only a person has hands")
	}
	_, hand := from.sculpt.armAndHand()
	c := *m.sculpt
	c.forearm, _ = m.sculpt.armAndHand()
	c.hand = hand
	// Keep the glove sleeve, but let the borrowed hand replace its fist.
	// Rejoin them at the wrist when parts builds both arms.
	if sleeve := c.swap[pose.BoneForearmR]; sleeve != nil {
		c.forearm = sleeve
		c.swap = maps.Clone(c.swap)
		for _, b := range []int{pose.BoneForearmR, pose.BoneHandR, pose.BoneForearmL, pose.BoneHandL} {
			delete(c.swap, b)
		}
	}
	m.sculpt = &c
	parts := c.parts()
	m.fistLo, m.fistHi = boxOf(parts[pose.BoneHandL])
	if m.vox != nil {
		for _, b := range [...]int{pose.BoneForearmR, pose.BoneHandR, pose.BoneForearmL, pose.BoneHandL} {
			gpumesh.Free(&m.vox.bones[b])
			m.vox.bones[b] = parts[b].mesh()
		}
	}
	return nil
}

func rgb(r, g, b uint8) rl.Color { return rl.NewColor(r, g, b, 255) }

// Figure is a character as seen from outside: which Model it is, where the
// feet of its body are, which way it faces in radians, and its pose. Sun is
// how much of the sun reaches it, from 0 to 1.
type Figure struct {
	Model   *Model
	X, Y, Z float32
	Yaw     float32
	Pose    pose.Pose
	Sun     float32
	// Main and Off are what the character holds in its right hand and its
	// left. Nil is an empty hand.
	Main, Off *Item
	// Worn is what the weapon in hand puts on the body besides, and Prop
	// what the hands hold for the length of one skill (#469). Nil is none.
	Worn *Outfit
	Prop *Prop
	// Cape is a look over all of it (cape.go), or nil, and CapeLift how far
	// its cloth is off the back, in radians.
	Cape     *Cape
	CapeLift float64
	// Stance and Lift place a creature that is not a person, in place of
	// Pose: how far each bone of its rig is turned, and how high the rig's
	// root is above the ground.
	Stance rig.Stance
	Lift   float64
	// Hidden are the bones of a creature that are not drawn, by their place
	// in its rig, or nil (creature.Animator.Hidden).
	Hidden []bool
	// Scale and Squash size a creature, about the ground under it: Scale
	// all ways, as it grows in its spawn cue, and Squash up and down only,
	// as an attack squashes and stretches it. 0 is taken as 1.
	Scale, Squash float32
	// Fade is how far the character has faded out, from 0 whole to 1 gone,
	// as a defeated creature does.
	Fade float32
	// Flash is how far a creature is drawn towards white, from 0 to 1, in
	// the moment a blow lands on it.
	Flash float32
	// Look is the look a creature wears, by its name (creature.Look). ""
	// or one it does not have is its own.
	Look string
}

// Draw renders the character, lit by the sun and the sky. It must be
// called inside the 3D view.
func (f *Figure) Draw() {
	if f.Fade >= 1 {
		return
	}
	lightFigure(f.Sun)
	if f.Fade > 0 {
		fadeFigure(f.Fade)
		defer fadeFigure(0)
	}
	if f.Flash > 0 {
		flashFigure(f.Flash)
		defer flashFigure(0)
	}
	f.body()
}

// size gives the Scale and the Squash, 0 taken as 1.
func (f *Figure) size() (all, up float64) {
	all, up = float64(f.Scale), float64(f.Squash)
	if all == 0 {
		all = 1
	}
	if up == 0 {
		up = 1
	}
	return all, up
}

// frame is where the character's skeleton stands in the world: at the
// hips, facing the way the character faces.
func (f *Figure) frame() rig.Mat {
	if f.Model.Kind != nil {
		// Sized about the ground under it, so its feet stay there.
		m := rig.Shift(float64(f.X), float64(f.Y), float64(f.Z)).Then(rig.Turned(rig.Turn{Axis: rig.Yaw, Angle: float64(f.Yaw)}))
		if all, up := f.size(); all != 1 || up != 1 {
			m = m.Then(rig.Scaled(all, all*up, all))
		}
		return m.Then(rig.Shift(0, f.Lift, 0))
	}
	p := &f.Pose
	// A yaw of 0 faces +X, and a positive yaw turns towards +Z.
	m := rig.Shift(float64(f.X), float64(f.Y)+p.Hips, float64(f.Z)).Then(rig.Turned(rig.Turn{Axis: rig.Yaw, Angle: float64(f.Yaw)}))
	if p.Tumble != 0 {
		// A dodge roll turns the whole body over, about the middle of the
		// ball it is tucked into, which is a little above the hips.
		ball := f.Model.Body.Torso * 0.4
		m = m.Then(rig.Shift(0, ball, 0)).Then(rig.Turned(rig.Turn{Axis: rig.Pitch, Angle: -p.Tumble})).Then(rig.Shift(0, -ball, 0))
	}
	return m
}

// place works out where every bone of the character is in the world.
func (f *Figure) place() []rig.Mat {
	m := f.Model
	if m.Kind != nil {
		m.placed = m.Rig.Place(f.Stance, f.frame(), m.placed)
		return m.placed
	}
	m.stance = f.Pose.Stance(m.stance)
	m.placed = m.Rig.Place(m.stance, f.frame(), m.placed)
	if f.Prop == nil {
		gripHaft(m.placed, f.main())
	}
	return m.placed
}

// Where gives the place in the world of a bone's joint, by the bone's
// name, and whether the character has that bone.
func (f *Figure) Where(bone string) (at [3]float64, ok bool) {
	i, ok := f.Model.Rig.Find(bone)
	if !ok {
		return at, false
	}
	return f.place()[i].Origin(), true
}

// Joint is one bone of a character, placed in the world: its name, where
// its joint is, and where its parent's joint is. The root has no parent:
// Parent is then its own joint.
type Joint struct {
	Name       string
	At, Parent [3]float64
	Root       bool
}

// Joints gives every bone of the character as it is placed now, in the
// rig's order, from the same placing that draws it.
func (f *Figure) Joints() []Joint {
	placed := f.place()
	bones := f.Model.Rig.Bones
	out := make([]Joint, len(bones))
	for i, b := range bones {
		j := Joint{Name: b.Name, At: placed[i].Origin(), Root: b.Parent < 0}
		j.Parent = j.At
		if b.Parent >= 0 {
			j.Parent = placed[b.Parent].Origin()
		}
		out[i] = j
	}
	return out
}

// body draws the character's parts and what they have on with whatever
// material is in use, so the shadow has them too.
func (f *Figure) body() {
	if f.Model.Kind != nil {
		vox, _ := f.parts()
		var keep func(int) bool
		if f.Hidden != nil {
			keep = func(bone int) bool { return bone >= len(f.Hidden) || !f.Hidden[bone] }
		}
		vox.drawSome(f.place(), [slotCount]*Item{}, keep) // a creature holds nothing
		return
	}
	placed := f.place()
	f.Model.vox.draw(placed, [slotCount]*Item{MainHand: f.hanging(placed), OffHand: f.off(placed)})
	if f.Worn != nil {
		for _, w := range f.Worn.Worn {
			part(w.mesh, f.wornAt(w, placed))
		}
	}
	if f.Prop != nil {
		part(f.Prop.mesh, f.Prop.at(placed))
	}
	if cape := f.cape(); cape != nil {
		cape.draw(placed, f.CapeLift)
	}
}

// cape gives the cape that shows: the figure's own look, or else its model's.
func (f *Figure) cape() *Cape {
	if f.Cape != nil {
		return f.Cape
	}
	return f.Model.Cape
}

func shaderLoadFailed(id, defaultID uint32) bool {
	return id == 0 || id == defaultID
}

// Shapes gives the built-in characters with nothing on the graphics card:
// their bones, joints and what they hold, enough to say where a hand or a
// blade is without drawing. Tests use it, as does anything that needs a
// body's places with no window. Such a Model must not be drawn.
func Shapes() []Model {
	var models []Model
	for i := range gearSets {
		s := &gearSets[i]
		models = append(models, newModel(s.name, s.note, s.sculpt(), false))
	}
	return models
}
