package figure

import "github.com/TysonLabs/emberkeep/internal/rig"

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
