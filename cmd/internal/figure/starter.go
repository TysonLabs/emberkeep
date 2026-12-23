package figure

import "math"

// The starter weapons after the sword and shield (#321): blocky stand-ins
// until design delivers their models. They are sculpted here in voxels of
// 1/16 block, with the grip at the joint, as a sword is: x is forwards, y
// is up the weapon, z is to the right. Their colours keep to the player's
// side of the palette: wood, brass, cream, gold and pale blue, never the
// enemy's orange and red.
const (
	BowName    = "Hunter's bow"
	StaffName  = "Fire staff"
	CenserName = "Ember censer"
)

var (
	wood     = rgb(120, 78, 44)
	woodDark = rgb(88, 56, 32)
	cream    = rgb(236, 226, 200)
	brass    = rgb(196, 158, 72)
	paleBlue = glow(170, 220, 255)
	warmGold = glow(255, 226, 150)
)

// bowGrid is the bow's grip, wrapped and dark, held at its middle. The
// limbs and the string are pieces of their own, as they bend (bow.go).
func bowGrid() *grid {
	g := newGrid(5, 2*gripRows+3, 5, 2, gripRows+1.5, 2.5)
	g.size = bowVoxel
	g.box(0, 0, 0, 4, 2*gripRows+2, 4, woodDark)
	return g
}

// staffGrid is a long staff held a third of the way up, with a pale blue
// stone in a brass cup at its head.
func staffGrid() *grid {
	g := newGrid(5, 52, 5, 2, 14, 2)
	g.box(2, 0, 2, 2, 44, 2, wood)
	g.box(1, 12, 1, 3, 16, 3, woodDark) // the grip
	g.box(1, 44, 1, 3, 45, 3, brass)
	g.box(1, 46, 1, 3, 50, 3, paleBlue)
	g.set(2, 51, 2, paleBlue)
	return g
}

// censerGrid is a brass lantern hung from a short chain under the fist,
// with warm gold embers inside.
func censerGrid() *grid {
	g := newGrid(7, 24, 7, 3, 21, 3)
	g.box(3, 20, 3, 3, 23, 3, woodDark) // the handle in the fist
	for y := 12; y < 20; y += 2 {
		g.set(3, y, 3, brass) // the chain
	}
	g.shell(0, 2, 0, 6, 11, 6, brass)
	g.box(1, 3, 1, 5, 10, 5, warmGold)
	g.box(0, 0, 0, 6, 1, 6, brass)
	return g
}

// StarterItems makes the Bow's, the Fire Staff's and the Ember Censer's
// stand-ins, the staff and the censer held in the main hand and the bow
// in the off hand, and puts them on the graphics card
// when upload is set (the window must be open then).
func StarterItems(upload bool) []*Item {
	var out []*Item
	for _, s := range []struct {
		name string
		g    *grid
	}{{BowName, bowGrid()}, {StaffName, staffGrid()}, {CenserName, censerGrid()}} {
		it := newItem(s.name, MainHand, s.g, 0)
		it.Alone = true // a starter weapon is held with no shield
		if s.name == BowName {
			// The bow is held in the off hand, as an archer holds it, and
			// the weapon hand draws the string (#341). It sits in the fist
			// as a weapon does, not on the arm as a shield does.
			it.Slot = OffHand
			it.bow = newBow()
			top, _ := it.bow.tips()
			it.Lo[0] = math.Min(it.Lo[0], top[0])
			it.Lo[1], it.Hi[1] = -top[1], top[1]
			if upload {
				it.bow.upload()
			}
		}
		if upload {
			it.mesh = s.g.mesh()
		}
		out = append(out, it)
	}
	return out
}
