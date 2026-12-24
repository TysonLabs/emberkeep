package figure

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

// bowGrid is a bow held upright at its middle: two limbs bending back
// toward the archer, and a cream string.
func bowGrid() *grid {
	g := newGrid(6, 40, 3, 1, 20, 1)
	g.box(1, 17, 0, 2, 23, 2, woodDark) // the grip, wrapped
	for y := 2; y <= 37; y++ {
		d := y - 20
		if d < 0 {
			d = -d
		}
		x := 1 - d/8 // the limbs bend back toward the archer
		if x < 0 {
			x = 0
		}
		if d > 3 {
			g.set(x+1, y, 1, wood)
		}
	}
	for y := 3; y <= 36; y++ {
		g.set(0, y, 1, cream) // the string
	}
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
			v := float64(s.g.voxel())
			// The string's ends, voxels (0, 3, 1) and (0, 36, 1), from the
			// grip at (1, 20, 1).
			it.String = &[2][3]float64{{-0.5 * v, 17 * v, 0.5 * v}, {-0.5 * v, -16 * v, 0.5 * v}}
		}
		if upload {
			it.mesh = s.g.mesh()
		}
		out = append(out, it)
	}
	satchel := HerbSatchel(GrownPlain, SpringHerbs, upload).Held(nil) // the trowel, with the bag (#468)
	satchel.Name = HerbSatchelName
	return append(out, satchel)
}
