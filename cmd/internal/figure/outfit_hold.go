package figure

import "github.com/TysonLabs/emberkeep/internal/rig"

// How the game shows an outfit (#468): the thing in the right hand knows
// what else comes with it, so whoever draws a body with the Herb Satchel's
// trowel draws the bag and the weed too, its shadow with them, and first
// person as well.

// Held gives the outfit's right-hand item for a figure to hold. While a
// skill has something else in hand, prop is that: it takes the item's place,
// or goes beside it.
func (o *Outfit) Held(prop *Prop) *Item {
	it := *o.Main // the same mesh
	it.outfit, it.prop = o, prop
	if prop.HidesWeapon() {
		it.mesh.VertexCount = 0 // drawn as nothing
	}
	return &it
}

// OnShow gives one of the outfit's worn things by its name as an item by
// itself, for a picture of it turning, or nil.
func (o *Outfit) OnShow(name string) *Item {
	for _, w := range o.Worn {
		if w.Name == name {
			return &Item{Name: name, Slot: MainHand, Lo: w.Lo, Hi: w.Hi, Alone: true, mesh: w.mesh, at: rig.Identity}
		}
	}
	return nil
}

// drawOutfit draws what comes with the item in the right hand of a body.
func (f *Figure) drawOutfit(placed []rig.Mat) {
	if f.Main == nil || f.Main.outfit == nil {
		return
	}
	for _, w := range f.Main.outfit.Worn {
		part(w.mesh, f.wornAt(w, placed))
	}
	if p := f.Main.prop; p != nil {
		part(p.mesh, p.at(placed))
	}
}

// drawOutfit is Figure's, as the eye sees it in first person.
func (f *FirstPerson) drawOutfit(placed []rig.Mat) {
	if f.Build || f.Main == nil || f.Main.outfit == nil {
		return
	}
	cam := f.Camera()
	for _, w := range f.Main.outfit.Worn {
		if w.View != nil {
			part(w.mesh, cam.Then(*w.View))
		}
	}
	if p := f.Main.prop; p != nil {
		part(p.mesh, p.at(placed))
	}
}
