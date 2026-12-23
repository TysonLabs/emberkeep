package dress

import (
	"math"

	"github.com/TysonLabs/emberkeep/internal/detail"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// The hen yard behind the miller's, the beekeeper's bees, and what was
// left on the ground: flour, paws, and the foot of the first giant.

// lifeCoop is where the coop stands, in the plan, and lifeRamp the foot of
// its ladder, where the hens go in.
var (
	lifeCoop = [2]float32{176.5, 28.5}
	lifeRamp = [2]float32{176.2, 31.2}
)

func lifeYard(s *detail.Site) (out []lifeThing) {
	x0, y0, z0 := float32(s.X), float32(s.Y), float32(s.Z)
	add := func(name string, x, z float32, draw func(m *lifeMaker, x, y, z float32)) {
		wx, wz := x0+x, z0+z
		out = append(out, lifeThing{name: name, at: [3]int{int(wx), s.Y, int(wz)}, draw: func(m *lifeMaker) { draw(m, wx, y0, wz) }})
	}
	stand := func(name, piece string, x, z float32, turn, reach, tall int) {
		add(name, x, z, func(m *lifeMaker, x, y, z float32) {
			for dx := -reach; dx <= reach; dx++ {
				for dz := -reach; dz <= reach; dz++ {
					if !m.stands(int(x)+dx, int(y), int(z)+dz, tall) {
						return
					}
				}
			}
			m.piece(piece, x, y, z, turn)
		})
	}
	stand("coop", "life_coop", lifeCoop[0], lifeCoop[1], 0, 1, 3)
	stand("ramp", "life_coop_ramp", lifeCoop[0]-0.3, lifeCoop[1]+0.62, 0, 0, 1)
	stand("trough", "life_trough", 173.2, 30.7, 0, 0, 1)
	stand("straw", "life_straw", 176.5, 32.4, 0, 1, 1)
	stand("straw", "life_straw", 179.6, 30.6, 1, 1, 1)
	stand("giant", "life_print_giant_foot", -97, 153, 0, 1, 1)
	stand("giant", "life_print_giant_toes", -97, 150.9, 0, 1, 1)
	// A hen has walked through the giant's big toe.
	add("toe", -98.1, 151, func(m *lifeMaker, x, y, z float32) { m.print(x, y+0.05, z, 0, lifeHenFoot, lifeWet) })
	// Forty hen's feet round the trough.
	for i := range 40 {
		a, r := 2*math.Pi*float64(lifeHash(i, 0, 0, 61)), 1+2.6*float64(lifeHash(i, 0, 0, 62))
		x, z := 173.4+float32(r*math.Cos(a)), 32.2+float32(r*math.Sin(a))
		add("hen's foot", x, z, func(m *lifeMaker, x, y, z float32) { m.print(x, y, z, i, lifeHenFoot, lifeEarth) })
	}
	// The baker has carried a sack from his door to the crates: fourteen
	// shoes in flour, each paler. The cat came after.
	for i := range 14 {
		t := float32(i) / 13
		x, z := 57.5-11.2*t, 170.6+0.8*t+0.28*float32(i%2*2-1)
		add("flour", x, z, func(m *lifeMaker, x, y, z float32) {
			fade := lifeFlour
			for c := range fade {
				fade[c] -= uint8(70 * t)
			}
			m.print(x, y, z, 1, lifeShoe, fade)
		})
		if i >= 9 {
			add("flour paw", x+0.3, z+0.3, func(m *lifeMaker, x, y, z float32) { m.print(x, y, z, 1, lifePaw, [3]uint8{206, 198, 180}) })
		}
	}
	// Wet paws from the fountain to the moggy's place.
	for i := range 9 {
		t := float32(i) / 8
		add("wet paw", -15.4-1.9*t, 149.6+0.2*float32(i%2), func(m *lifeMaker, x, y, z float32) { m.print(x, y, z, 1, lifePaw, lifeWet) })
	}
	// The mice's path to their root.
	for i := range 12 {
		add("mouse's feet", -43.6-0.1*float32(i%2), 154.9-0.075*float32(i), func(m *lifeMaker, x, y, z float32) { m.print(x, y, z, 0, lifeMouse, lifeEarth) })
	}
	// Fifteen bees over the flowers by the beekeeper's washing.
	for i := range 15 {
		x, z := -121+8.5*lifeHash(i, 0, 0, 63), 42.2+3*lifeHash(i, 0, 0, 64)
		add("bee", x, z, func(m *lifeMaker, x, y, z float32) {
			if !m.rich() || !m.stands(int(x), int(y), int(z), 3) {
				return
			}
			at := [3]float32{x, y + 0.7 + 1.2*lifeHash(i, 0, 0, 65), z}
			top, lamp := m.light(int(x), int(y)-1, int(z))
			for j, rgb := range [3][3]uint8{{217, 164, 65}, {48, 40, 36}, {241, 235, 220}} {
				k := lifeInk{rgb: rgb, top: top, lamp: lamp, kind: LifeBee, phase: lifeHash(i, 0, 0, 66), about: &at}
				lo, hi := [3]float32{at[0] - 0.05, at[1] - 0.04, at[2] - 0.04}, [3]float32{at[0] + 0.05, at[1] + 0.04, at[2] + 0.04}
				switch j {
				case 1: // its stripe
					lo[0], hi[0] = at[0]-0.015, at[0]+0.02
					lo[1], hi[1], lo[2], hi[2] = lo[1]-0.006, hi[1]+0.006, lo[2]-0.006, hi[2]+0.006
				case 2: // its wings
					lo, hi = [3]float32{at[0] - 0.03, at[1] + 0.04, at[2] - 0.09}, [3]float32{at[0] + 0.02, at[1] + 0.055, at[2] + 0.09}
				}
				m.out.box(lo, hi, &k)
			}
		})
	}
	return out
}

// The prints' colours and shapes. A shape is flat boxes in voxels from its
// middle, its toe to the north: x0, z0, x1, z1.
var (
	lifeFlour = [3]uint8{238, 230, 212}
	lifeWet   = [3]uint8{70, 74, 66}
	lifeEarth = [3]uint8{104, 82, 52}

	lifeShoe    = [][4]float32{{-1.5, -3.5, 1.5, 0.5}, {-1, 0.5, 1, 1}, {-1.5, 1, 1.5, 3.5}}
	lifePaw     = [][4]float32{{-1, -0.5, 1, 1.5}, {-2, -1.5, -1, -0.5}, {-0.5, -2.5, 0.5, -1.5}, {1, -1.5, 2, -0.5}}
	lifeHenFoot = [][4]float32{{-0.5, -2, 0.5, 2}, {-2, -1.5, -1, -0.5}, {-1.5, -0.5, -0.5, 0.5}, {1, -1.5, 2, -0.5}, {0.5, -0.5, 1.5, 0.5}}
	lifeMouse   = [][4]float32{{-1, -0.5, -0.3, 0.2}, {0.3, -0.3, 1, 0.4}}
)

// print lays a print on the ground, if there is whole ground there with
// air over it: a hair's breadth high, so it never fights with the ground.
func (m *lifeMaker) print(x, y, z float32, turn int, shape [][4]float32, rgb [3]uint8) {
	bx, by, bz := int(x), int(y), int(z)
	if !m.stands(bx, by, bz, 1) || m.w.At(bx, by-1, bz) == world.Planks {
		return
	}
	top, lamp := m.light(bx, by-1, bz)
	k := lifeInk{rgb: rgb, top: top, lamp: lamp}
	for _, s := range shape {
		ax, az := lifeTurn(s[0]*lifeVoxel, s[1]*lifeVoxel, turn)
		cx, cz := lifeTurn(s[2]*lifeVoxel, s[3]*lifeVoxel, turn)
		h := y + 0.35*lifeVoxel
		m.out.quad(2, lifeFace(2, [3]float32{x + min(ax, cx), h, z + min(az, cz)}, [3]float32{x + max(ax, cx), h, z + max(az, cz)}), &k)
	}
}
