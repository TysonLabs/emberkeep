package figure

import (
	rl "github.com/gen2brain/raylib-go/raylib"
)

// tierSets are the tiers' colours for the pieces that have no .vox file: the
// legs, the boots, the gloves and the sleeves are the built-in shapes in the
// colours of the tier's own files. placeholder: Design draws them later, and
// agreed to these until then.
var tierSets = map[string]*gear{
	"meadow_copper": {
		tier: 1, cloth: hex(0x6e4b30), clothDark: hex(0x6e4b30), trim: hex(0xe0b96b), legs: hex(0x6e4b30),
		leather: hex(0x6e4b30), metal: hex(0xc87642), metalLow: hex(0xe49c68),
	},
	"crag_crystal": {
		tier: 1, cloth: hex(0x272d38), clothDark: hex(0x272d38), trim: hex(0x8b9bb4), legs: hex(0x272d38),
		leather: hex(0x444d5e), metal: hex(0x647085), metalLow: hex(0x444d5e),
	},
	"bog_hide": {
		tier: 0, cloth: hex(0x4a594e), clothDark: hex(0x665239), trim: hex(0x5b8e4f), legs: hex(0x4a594e),
		leather: hex(0x665239), metal: hex(0x697d6e), metalLow: hex(0x4a594e),
	},
	"amber_gilt": {
		tier: 1, cloth: hex(0x704e2e), clothDark: hex(0x704e2e), trim: hex(0xe8bd54), legs: hex(0x704e2e),
		leather: hex(0x704e2e), metal: hex(0xc99a44), metalLow: hex(0x9c7330),
	},
	"ashen_obsidian": {
		tier: 2, cloth: hex(0x151821), clothDark: hex(0x151821), trim: hex(0xb0c0d9), legs: hex(0x252936),
		leather: hex(0x252936), metal: hex(0x3b4154), metalLow: hex(0x252936), lit: hexGlow(0xcfe2ff),
	},
	"heartfire_dragonscale": {
		tier: 2, cloth: hex(0x10121a), clothDark: hex(0x10121a), trim: hex(0xd9a83b), legs: hex(0x1e202b),
		leather: hex(0x1e202b), metal: hex(0x34384a), metalLow: hex(0x1e202b), lit: hexGlow(0xf5c451),
	},
}

func hex(c uint32) rl.Color     { return rgb(uint8(c>>16), uint8(c>>8), uint8(c)) }
func hexGlow(c uint32) rl.Color { return glow(uint8(c>>16), uint8(c>>8), uint8(c)) }

// tierSet sculpts the built-in shapes in a tier's colours.
func tierSet(tier string) *sculpt {
	s := *tierSets[tier]
	s.skin, s.hair = gearSets[0].skin, gearSets[0].hair
	c := s.sculpt()
	for _, g := range []*grid{c.hips, c.thigh, c.shin, c.upperArm, c.forearm, c.hand} {
		for i, cell := range g.cells {
			switch cell {
			case bone: // the built-in spikes are horn; a tier's are its own metal
				g.cells[i] = s.trim
			case rgb(72, 46, 30): // straps
				g.cells[i] = s.clothDark
			case smooth(s.skin): // the light bracers leave the hand bare: a glove does not
				g.cells[i] = s.leather
			}
		}
	}
	return c
}

// bareHead is the built-in head with no hat, for a helm that is open.
func bareHead() *grid {
	s := gearSets[0]
	s.tier, s.bare = 1, true
	g := s.head()
	// Only the skull, its face and its hair: the helm round them goes.
	const a, b = 5, 12
	for y := range g.ny {
		for z := range g.nz {
			for x := range g.nx {
				face := x > b && x <= b+2 && y < 6 && z > a && z < b
				if (x < a || x > b || z < a || z > b || y > 7) && !face || g.cells[(y*g.nz+z)*g.nx+x] == s.metal {
					g.set(x, y, z, rl.Color{})
				}
			}
		}
	}
	g = g.finer().soften()
	s.fineHead(g)
	return g
}
