package keep

import "github.com/TysonLabs/emberkeep/internal/world"

// The Keep's look (part K3, docs/keep.md): which of the Keep's own blocks
// each part is laid in. The plan gives the shapes; the look is worked out
// from where a block is, the same on every machine and the same either
// side of the Keep's mirror (x to -1-x).
//
// Only the faces of the stone get the shades and the ivy: inside, a wall
// is one block all through, so a chunk of the Keep stays cheap to send.

// Sizes of the look, in blocks.
const (
	buttressLeast = 8  // the closest buttresses may stand, middle to middle
	buttressWide  = 4  // a buttress's width along the wall
	buttressDeep  = 6  // how far it stands out from the wall's face
	turretLeast   = 8  // the smallest tower radius that carries turrets
	slitEvery     = 14 // a tower's window slits: one row every this high
	slitTall      = 5  // and this tall
	slitFrom      = 10 // the lowest row's bottom over the tower's base
	cragBand      = 12 // the Crag's cliff is broken in bands this high
	cragTop       = 16 // the top of the cliff, this deep, is not broken
	cragBite      = 8  // the most a band is cut back into the cliff
	cragSkin      = cragBite + 4
	cragSectors   = 9  // ways round the Crag per eighth of a turn
	finial        = 3  // the iron spike on a cone's tip
	ivyCell       = 5  // ivy grows in patches this wide
	lanternEvery  = 12 // a ramp's parapet has a lantern every this many blocks
	lanternOdds   = 24 // one block of a ledge's parapet in this many has one
)

// mx numbers column x so that it and its mirror -1-x get the same number.
func mx(x int) int {
	if x < 0 {
		return -1 - x
	}
	return x
}

// fdiv is a divided by b (b > 0), rounded down.
func fdiv(a, b int) int {
	if a < 0 {
		return -((-a + b - 1) / b)
	}
	return a / b
}

// hash mixes three whole numbers and a salt into 32 bits.
func hash(a, b, c, salt int) uint32 {
	h := uint32(a)*0x9E3779B1 ^ uint32(b)*0x85EBCA77 ^ uint32(c)*0xC2B2AE3D ^ uint32(salt)*0x27D4EB2F
	h ^= h >> 15
	h *= 0x2C1B3C6D
	h ^= h >> 12
	h *= 0x297A2D39
	h ^= h >> 15
	return h
}

// stoneAt is the shade of the Keep's cut stone at a face block: blocks of
// stone 4 wide and 2 high, each course set half a stone over from the one
// under it, most the middle shade and some pale or dark.
func stoneAt(x, y, z int) world.BlockID {
	u, v := mx(x), z
	course := fdiv(y, 2)
	shift := 2 * (course & 1)
	h := hash(fdiv(u+shift, 4), course, fdiv(v+shift, 4), 1) % 16
	switch {
	case h < 1:
		return world.KeepStoneDark
	case h < 2:
		return world.KeepStonePale
	}
	return world.KeepStone
}

// ivyAt is how high the ivy climbs a face from the ground at column x, z:
// in patches, thickest low down, none on most of the stone.
func ivyAt(x, z int) int {
	u, v := mx(x), z
	h := hash(fdiv(u, ivyCell), 0, fdiv(v, ivyCell), 2)
	if h%3 != 0 {
		return 0
	}
	reach := 4 + int(h>>8)%12 + int(h>>16)%8
	reach += int(hash(u, 0, v, 3)%7) - 3
	return max(reach, 0)
}

// face lays a face column of the Keep's stone from y0 up to y1: the
// stone's shades, and ivy from y0 up to ivy (relative to y0) and thinning
// out over it.
func face(out emit, x, z, y0, y1, ivy int) {
	start, last := y0, world.BlockID(0)
	for y := y0; y < y1; y++ {
		b := stoneAt(x, y, z)
		switch up := y - y0; {
		case up < ivy:
			b = world.Ivy
		case ivy > 0 && up < ivy+6 && hash(mx(x), y, z, 4)%uint32(up-ivy+2) == 0:
			b = world.Ivy
		}
		if y > y0 && b != last {
			out(x, z, start, y, last)
			start = y
		}
		last = b
	}
	if y1 > y0 {
		out(x, z, start, y1, last)
	}
}

// slitWay reports whether a column of a round tower, at doubled dx, dz from
// its middle, is on one of the eight ways its window slits face.
func slitWay(dx, dz int) bool {
	ax, az := abs(dx), abs(dz)
	return ax <= 1 || az <= 1 || abs(ax-az) <= 2
}

// slitRows lays the window slits of a column from y 0 to top: b in each
// row of slits.
func slitRows(out emit, x, z, top int, b world.BlockID) {
	for y := slitFrom; y+slitTall <= top-8; y += slitEvery {
		out(x, z, y, y+slitTall, b)
	}
}

// cragSector numbers the way round the Crag that the doubled point dx, dz
// is in: an eighth of a turn split by the slope, the same either side of
// the mirror.
func cragSector(dx, dz int) int {
	ax, az := abs(dx), abs(dz)
	south := 0
	if dz > 0 {
		south = 1
	}
	steep := 0
	lo, hi := ax, az
	if ax > az {
		steep, lo, hi = 1, az, ax
	}
	return (south*2+steep)*cragSectors + (cragSectors-1)*lo/max(hi, 1)
}

// crag is a round plateau of rock with its top at y 0, grass on it, and
// the land over that height cleared away. Under its top, its cliff is
// broken in bands: each band, each way round, is cut back a little, so
// the cliff steps in and out in ledges. The cliff's rock is in two shades
// in layers, with seams of ember ore that glow at night.
func (p *Plan) crag(out emit) {
	r := p.Crag.Radius
	bottom := -p.Crag.Height
	if p.Chasm != nil {
		bottom = min(bottom, p.Chasm.Floor)
	}
	for x := -r; x < r; x++ {
		for z := -r; z < r; z++ {
			dx, dz := 2*x+1, 2*z+1
			if !within(dx, dz, 2*r) {
				continue
			}
			out(x, z, deep, -1, world.CragRock)
			out(x, z, -1, 0, world.Grass)
			out(x, z, 0, sky, world.Air)
			if within(dx, dz, 2*(r-cragSkin)) {
				continue
			}
			if !within(dx, dz, 2*(r-2)) {
				out(x, z, -cragTop, -1, world.CragRock)
			}
			s := cragSector(dx, dz)
			for b := 0; ; b++ {
				y1 := -cragTop - b*cragBand
				y0 := y1 - cragBand
				if y1 <= bottom {
					break
				}
				h := hash(s, b, 0, 5)
				rb := r - int(h%(cragBite+1))
				switch {
				case !within(dx, dz, 2*rb):
					out(x, z, y0, y1, world.Air)
				case within(dx, dz, 2*(rb-2)):
				default:
					rock := world.CragRock
					if b%3 == 1 {
						rock = world.CragRockDark
					}
					out(x, z, y0, y1, rock)
					if h>>8%7 == 0 {
						out(x, z, y0+2, y0+4, world.EmberOre)
					}
					if b < 3 && h>>16%5 == 0 {
						out(x, z, y1-3, y1, world.Ivy)
					}
				}
			}
		}
	}
}
