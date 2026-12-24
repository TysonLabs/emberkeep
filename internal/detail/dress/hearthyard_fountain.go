package dress

import (
	"github.com/TysonLabs/emberkeep/internal/detail"
	"github.com/TysonLabs/emberkeep/internal/keep"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// hearthyardFountain dresses the yard's fountain: the outer rim's stones,
// the wave carved round the inner basin's wall, the ledge, and the cap of
// the pedestal with its flames and four carved heads that spill water.
//
// A block that touches water is never dressed (detail.Set.For), so half
// of each rim stays plain. The ring of coping stones hides the seam: it
// is laid as pieces by the dry blocks, over the wet ones too.
type hearthyardFountain struct {
	hearthyardBox
	x, y, z int // the world's block at its middle: the first east and south of it
	f       keep.Fountain
	// cap is the pedestal's cap: its half-width, and its foot and top.
	capHalf, capLo, capHi int
	// lays is what each dry block of the rims lays, by its place from
	// (x, y, z): the coping of the wet blocks it owns, and what floats on
	// and lies in the water by it.
	lays map[[3]int][]hearthyardLaid
}

// hearthyardLaid is a piece at a voxel from a block's low corner.
type hearthyardLaid struct {
	piece      string
	x, y, z, t int
}

// The parts of the fountain, from the outside in (keep.Fountain.spans).
type hearthyardBasin uint8

const (
	hearthyardOutside hearthyardBasin = iota
	hearthyardRim
	hearthyardMoat
	hearthyardWall
	hearthyardPool
	hearthyardLedge
)

func (p *hearthyardFountain) part(x, z int) hearthyardBasin {
	dx, dz := 2*x+1, 2*z+1
	switch {
	case !hearthyardWithin(dx, dz, 2*p.f.Radius):
		return hearthyardOutside
	case !hearthyardWithin(dx, dz, 2*p.f.Radius-4):
		return hearthyardRim
	case !hearthyardWithin(dx, dz, 2*p.f.Inner):
		return hearthyardMoat
	case !hearthyardWithin(dx, dz, 2*p.f.Inner-4):
		return hearthyardWall
	case !hearthyardWithin(dx, dz, 2*p.f.Middle):
		return hearthyardPool
	}
	return hearthyardLedge
}

// hearthyardRound are the eight blocks round one: the sides first, north,
// east, south, west, then the corners.
var hearthyardRound = [8][2]int{{0, -1}, {1, 0}, {0, 1}, {-1, 0}, {1, -1}, {1, 1}, {-1, 1}, {-1, -1}}

// wet reports whether a block of the outer rim (at y 0) or the inner wall
// (at y 1) touches the water it holds.
func (p *hearthyardFountain) wet(x, z int) bool {
	water := hearthyardMoat
	if p.part(x, z) == hearthyardWall {
		water = hearthyardPool
	}
	for _, n := range hearthyardRound[:4] {
		if p.part(x+n[0], z+n[1]) == water {
			return true
		}
	}
	return false
}

// hearthyardAfloat is what floats on the fountain's water, lies on its
// floor or stands on its rim: the way it lies from the middle, and how
// far, both in tenths of a block, and the piece's foot in voxels from the
// ground.
var hearthyardAfloat = []struct {
	piece string
	x, z  int
	y, t  int
}{
	// Lily pads in three groups on the outer water, and some on the inner.
	{"shore_lily_a", 96, -62, 16, 0}, {"shore_lily_b", 106, -46, 16, 1}, {"shore_lily_pink", 88, -74, 16, 0},
	{"shore_lily_b", 10, 116, 16, 0}, {"shore_lily_white", 28, 112, 16, 2}, {"shore_lily_a", -8, 113, 16, 0},
	{"shore_lily_b", -112, -36, 16, 3}, {"shore_lily_pink", -106, -50, 16, 1}, {"shore_lily_a", -114, -20, 16, 0},
	{"shore_lily_a", 50, 54, 32, 0}, {"shore_lily_white", 58, 44, 32, 1}, {"shore_lily_a", -62, -42, 32, 1}, {"shore_lily_pink", -52, 52, 32, 0},
	// A paper boat, facing the stalls.
	{"hearthyard_boat", 112, 22, 15, 1},
	// Wishing coins on the inner basin's floor.
	{"hearthyard_coins_a", 26, 65, 0, 0}, {"hearthyard_coins_b", 40, 62, 0, 1}, {"hearthyard_coins_a", -30, 65, 0, 2},
	{"hearthyard_coins_b", 70, 18, 0, 0}, {"hearthyard_coins_a", 68, -28, 0, 3}, {"hearthyard_coins_b", -70, 10, 0, 1}, {"hearthyard_coins_a", 14, -70, 0, 0},
	// What somebody left on the rim.
	{"hearthyard_towel", 135, 38, 18, 1}, {"bucket", 128, 58, 18, 0},
	{"hearthyard_bird_red", -66, 122, 18, 2}, {"hearthyard_bird_blue", -78, 116, 18, 3},
}

func hearthyardFountainNew(f keep.Fountain, s detail.Site) *hearthyardFountain {
	p := &hearthyardFountain{f: f, x: s.X + f.At[0], y: s.Y + f.Base, z: s.Z + f.At[1], lays: map[[3]int][]hearthyardLaid{}}
	p.capHi = 2
	for _, st := range s.Plan.Statues {
		if st.At == f.At {
			p.capHalf, p.capHi, p.capLo = st.Width/2, st.Base-f.Base, st.Base-f.Base-3
		}
	}
	p.lo = [3]int{p.x - f.Radius, p.y, p.z - f.Radius}
	p.hi = [3]int{p.x + f.Radius, p.y + p.capHi, p.z + f.Radius}
	r := f.Radius
	coping := func(x, z int) string {
		if detail.Hash(x, 0, z, 0x68790010)&1 == 0 {
			return "hearthyard_coping_a"
		}
		return "hearthyard_coping_b"
	}
	// dry lists the rims' dry blocks, in a fixed order.
	var dry [][3]int
	for x := -r; x < r; x++ {
		for z := -r; z < r; z++ {
			k := p.part(x, z)
			if k != hearthyardRim && k != hearthyardWall {
				continue
			}
			up := 0
			if k == hearthyardWall {
				up = 1
			}
			owner := [2]int{x, z}
			if p.wet(x, z) {
				for _, n := range hearthyardRound {
					if ox, oz := x+n[0], z+n[1]; p.part(ox, oz) == k && !p.wet(ox, oz) {
						owner = [2]int{ox, oz}
						break
					}
				}
			} else {
				dry = append(dry, [3]int{x, up, z})
			}
			at := [3]int{owner[0], up, owner[1]}
			p.lays[at] = append(p.lays[at], hearthyardLaid{piece: coping(x, z), x: (x - owner[0]) * detail.Voxels, y: detail.Voxels, z: (z - owner[1]) * detail.Voxels})
		}
	}
	for _, a := range hearthyardAfloat {
		x, z := fdiv(a.x*detail.Voxels, 10), fdiv(a.z*detail.Voxels, 10)
		near, best := [3]int{}, 1<<30
		for _, d := range dry {
			dx, dz := x-d[0]*detail.Voxels-8, z-d[2]*detail.Voxels-8
			if n := dx*dx + dz*dz; n < best {
				near, best = d, n
			}
		}
		if best == 1<<30 {
			continue
		}
		p.lays[near] = append(p.lays[near], hearthyardLaid{piece: a.piece, x: x - near[0]*detail.Voxels, y: a.y - near[1]*detail.Voxels, z: z - near[2]*detail.Voxels, t: a.t})
	}
	return p
}

// capAt reports whether a block is of the pedestal's cap.
func (p *hearthyardFountain) capAt(x, y, z int) bool {
	return p.capHalf > 0 && y >= p.capLo && y < p.capHi && x >= -p.capHalf && x < p.capHalf && z >= -p.capHalf && z < p.capHalf
}

func (p *hearthyardFountain) Claims(c *detail.Context) bool {
	x, y, z := c.X-p.x, c.Y-p.y, c.Z-p.z
	if p.capAt(x, y, z) {
		return c.Block == world.KeepStone
	}
	switch p.part(x, z) {
	case hearthyardRim:
		return y == 0 && c.Block == world.KeepStonePale
	case hearthyardWall:
		return y == 1 && c.Block == world.KeepStonePale
	case hearthyardLedge:
		return y == 1 && c.Block == world.KeepStone
	}
	return false
}

// hearthyardWave is the height of the carved wave along its 16 small
// cubes, and hearthyardFlame that of a flame of the cap along its block.
var (
	hearthyardWave  = [16]int{1, 1, 2, 3, 4, 5, 5, 4, 3, 2, 2, 1, 1, 1, 1, 1}
	hearthyardFlame = [8]int{0, 2, 5, 7, 6, 4, 2, 0}
)

// hearthyardSpouts are the four heads, each an animal of the land: which
// way it looks, and where its mouth is, out from the cap's face.
var hearthyardSpouts = [4]struct {
	side  int
	piece string
	mouth int
}{{4, "hearthyard_spout_frog", 8}, {0, "hearthyard_spout_fish", 10}, {5, "hearthyard_spout_owl", 8}, {1, "hearthyard_spout_rabbit", 8}}

func (p *hearthyardFountain) Dress(c *detail.Context, out *detail.Block) {
	g := &out.Grid
	x, y, z := c.X-p.x, c.Y-p.y, c.Z-p.z
	at := [3]int{x * detail.Cubes, 0, z * detail.Cubes}
	if p.capAt(x, y, z) {
		p.dressCap(c, out, at)
		return
	}
	switch p.part(x, z) {
	case hearthyardLedge:
		g.Fill(hearthyardSlabB)
		if c.Open(0, 1, 0) {
			hearthyardOver(c, g, 2, func(a, b int) (detail.Material, bool) {
				m, joint := hearthyardSlabAt(at[0]+a, at[2]+b, hearthyardWorn)
				if joint {
					return hearthyardJoint, true
				}
				return m, false
			})
		}
		return
	case hearthyardRim:
		g.Fill(hearthyardPale)
		for _, side := range walls {
			ax := along(side)
			hearthyardOver(c, g, side, func(a, b int) (detail.Material, bool) {
				u := at[ax] + a
				switch {
				case b == 0 || b == 7:
					return hearthyardPaleLit, false // the plinth and the band
				case fmod(u, 16) == 0:
					return hearthyardPaleDark, true
				case detail.Hash(fdiv(u, 16), side, 0, 0x68790011)%3 == 0:
					return hearthyardPaleLit, false
				}
				return hearthyardPale, false
			})
		}
	case hearthyardWall:
		g.Fill(hearthyardPale)
		for _, side := range walls {
			ax := along(side)
			hearthyardOver(c, g, side, func(a, b int) (detail.Material, bool) {
				u := fmod(at[ax]+a, 16)
				curl := b == 3 && (u == 6 || u == 7)
				if b < hearthyardWave[u] && !curl || b == 7 {
					return hearthyardPaleLit, false
				}
				return hearthyardWaveGround, true
			})
		}
	}
	for _, side := range walls {
		if open(c, side) {
			put(out, side, "hearthyard_coping_lip", 0, 14, 0, detail.Voxels, false)
		}
	}
	for _, l := range p.lays[[3]int{x, y, z}] {
		size := hearthyardPieceSizes[l.piece]
		if l.y == detail.Voxels && size.w == detail.Voxels && size.d == detail.Voxels {
			out.Place(l.piece, l.x, l.y, l.z, 0, false) // a coping stone, by its corner
			continue
		}
		out.Place(l.piece, l.x, l.y, l.z, l.t, false)
	}
}

// hearthyardWaveGround is the blue-grey ground the wave stands before.
var hearthyardWaveGround = hearthyardDefine("wave_ground", 74, 88, 104, detail.Speckle(10))

// dressCap carves the pedestal's cap: two plain mouldings, and between
// them a band set back with a flame on every second block. The middle of
// each side has a head.
func (p *hearthyardFountain) dressCap(c *detail.Context, out *detail.Block, at [3]int) {
	g := &out.Grid
	g.Fill(hearthyardSlabA)
	y := c.Y - p.y
	for _, side := range walls {
		ax := along(side)
		hearthyardOver(c, g, side, func(a, b int) (detail.Material, bool) {
			switch {
			case y == p.capLo && b == 7 || y == p.capHi-1 && b == 0:
				return hearthyardJoint, true
			case y == p.capLo || y == p.capHi-1:
				return hearthyardPale, false
			}
			if u := at[ax] + a; fmod(fdiv(u, detail.Cubes), 2) == 0 && b < hearthyardFlame[fmod(u, detail.Cubes)] {
				return hearthyardPaleLit, false
			}
			return hearthyardWaveGround, true
		})
	}
	if y != p.capLo+1 {
		return
	}
	for _, s := range hearthyardSpouts {
		// The frame whose first block out from the middle is d 0, so that
		// each side's face is as far out as the others'.
		f := hearthyardFrame{x: p.x, y: p.y, z: p.z, side: s.side}
		switch s.side {
		case 1:
			f.x--
		case 5:
			f.z--
		}
		if a, _, d := f.local(c.X, c.Y, c.Z); a != 0 || d != p.capHalf-1 || !open(c, s.side) {
			continue
		}
		face := p.capHalf * detail.Voxels
		size := hearthyardPieceSizes[s.piece]
		foot := (p.capLo+1)*detail.Voxels + 1
		f.stand(c, out, s.piece, -size.w/2, foot, face, 0)
		ledge := 2 * detail.Voxels
		f.stand(c, out, "hearthyard_runnel", -5, ledge, face+2, 0)
		f.stand(c, out, "hearthyard_spout_fall", -2, ledge+4, face+s.mouth-1, 0)
	}
}
