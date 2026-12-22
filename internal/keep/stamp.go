package keep

import "github.com/TysonLabs/emberkeep/internal/world"

// Site is where a Keep is stamped in a world.
type Site struct {
	// X and Z are the Keep's middle: the corner of columns where the four
	// columns X-1, X and Z-1, Z meet.
	X, Z int
	// Floor is the lowest block the Crag goes down to: the rock under the
	// land is there already. Only the caverns (part K7) are carved under
	// it.
	Floor int
	// Inside reports whether the Keep may write the column x, z (world
	// coordinates). nil means every column. Columns outside are left as
	// they are: while the Heart is smaller than the Keep, only the part of
	// the Keep in it is stamped.
	Inside func(x, z int) bool
}

// Base is the height of the Crag's top in the world: the y of the Keep's
// floor, the first block over the Crag's stone. It is Crag.Height over the
// lowest land (LowestGround) in every world, so the Keep stands at the same
// heights in every world, its top just under block Heartfire; the Crag's
// cliff over the land is that much lower where the land is higher.
func (p *Plan) Base() int { return LowestGround + p.Crag.Height }

// Stamp writes the Keep's blocks into w. The same plan at the same site,
// on the same land, always writes the same blocks: a ramp's end that meets
// the land takes the land's height there. Chunks it fills with one block are stored
// as that block alone afterwards (world.Settle).
func (p *Plan) Stamp(w *world.World, s Site) {
	base := p.Base()
	reach := p.Reach()
	side := 2 * reach
	// Which columns may be written, worked out once each.
	ok := make([]bool, side*side)
	for z := -reach; z < reach; z++ {
		for x := -reach; x < reach; x++ {
			ok[(z+reach)*side+x+reach] = s.Inside == nil || s.Inside(s.X+x, s.Z+z)
		}
	}
	// Snapshot the land under every ramp end that meets it before any part
	// of the Keep changes those columns. The surface is the first block over
	// the highest solid one.
	type surface struct {
		y  int
		ok bool
	}
	lands := map[[2]int]surface{}
	readLand := func(x, z int) (int, bool) {
		wx, wz := s.X+x, s.Z+z
		if wx < 0 || wz < 0 || wx >= world.WorldSizeX || wz >= world.WorldSizeZ {
			return 0, false
		}
		for y := w.Ceiling(wx, wz) - 1; y >= 0; y-- {
			if w.At(wx, y, wz).Solid() {
				return y + 1 - base, true
			}
		}
		return 0, false
	}
	for _, m := range p.Ramps {
		var end [3]int
		switch m.Land {
		case LandFrom:
			end = m.From
		case LandTo:
			end = m.To
		default:
			continue
		}
		for _, c := range [][2]int{{end[0] - 1, end[2] - 1}, {end[0], end[2] - 1}, {end[0] - 1, end[2]}, {end[0], end[2]}} {
			key := [2]int{c[0], c[1]}
			if _, seen := lands[key]; !seen {
				y, found := readLand(c[0], c[1])
				lands[key] = surface{y, found}
			}
		}
	}
	land := func(x, z int) (int, bool) {
		v, ok := lands[[2]int{x, z}]
		return v.y, ok && v.ok
	}
	// write lays spans no lower than floor: the Keep's shapes stand on the
	// rock under the land, from s.Floor up; the caverns are carved in it.
	write := func(floor int) emit {
		return func(x, z, y0, y1 int, b world.BlockID) {
			if x < -reach || x >= reach || z < -reach || z >= reach || !ok[(z+reach)*side+x+reach] {
				return
			}
			wx, wz := s.X+x, s.Z+z
			lo, hi := max(base+y0, floor, 0), min(base+y1, world.WorldSizeY)
			if b == world.Air {
				// Air over the highest chunk of the column is there already.
				hi = min(hi, w.Ceiling(wx, wz))
			}
			for y := lo; y < hi; y++ {
				if w.At(wx, y, wz) != b || w.PartAt(wx, y, wz) != nil {
					w.Set(wx, y, wz, b)
				}
			}
		}
	}
	p.overRock(land, write(s.Floor))
	// The caverns' ember glows into the hall: ember a later span covered
	// on every side (a seam behind the scree, a stalactite's tip inside
	// its neighbours', an arch's end in the wall) is rock (#433).
	var ore [][4]int
	carve := write(0)
	p.cavernSpans(func(x, z, y0, y1 int, b world.BlockID) {
		carve(x, z, y0, y1, b)
		if b == world.EmberOre {
			ore = append(ore, [4]int{x, z, y0, y1})
		}
	})
	for _, o := range ore {
		wx, wz := s.X+o[0], s.Z+o[1]
		for y := max(base+o[2], 0); y < min(base+o[3], world.WorldSizeY); y++ {
			if w.At(wx, y, wz) == world.EmberOre && buried(w, wx, y, wz) {
				w.Set(wx, y, wz, world.CragRock)
			}
		}
	}
	p.bank(w, s, func(x, z int) bool {
		return x >= -reach && x < reach && z >= -reach && z < reach && ok[(z+reach)*side+x+reach]
	})
	n := world.ChunkSize
	w.Settle((s.X-reach)/n-1, (s.Z-reach)/n-1, (s.X+reach)/n+2, (s.Z+reach)/n+2)
}

// bank closes the Chasm's outer wall where it cut through the land's
// water: a lake or a cavern's water that stood on land the Chasm opened
// would pour into it. Each open cell of the Chasm's outermost columns next
// to water in a column outside the Chasm becomes stone, so the land's
// water stays at rest (flow.TestGeneratedWaterIsAtRest).
func (p *Plan) bank(w *world.World, s Site, may func(x, z int) bool) {
	c := p.Chasm
	if c == nil {
		return
	}
	in := func(x, z int) bool {
		dx, dz := 2*x+1, 2*z+1
		return within(dx, dz, 2*c.Outer) && !within(dx, dz, 2*p.Crag.Radius)
	}
	sides := [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}
	for x := -c.Outer; x < c.Outer; x++ {
		for z := -c.Outer; z < c.Outer; z++ {
			if !in(x, z) || !may(x, z) {
				continue
			}
			wx, wz := s.X+x, s.Z+z
			for _, d := range sides {
				nx, nz := x+d[0], z+d[1]
				if in(nx, nz) || within(2*nx+1, 2*nz+1, 2*p.Crag.Radius) {
					continue
				}
				ox, oz := s.X+nx, s.Z+nz
				if ox < 0 || oz < 0 || ox >= world.WorldSizeX || oz >= world.WorldSizeZ {
					continue
				}
				for y := max(p.Base()+c.Floor, s.Floor, 0); y < w.Ceiling(ox, oz); y++ {
					if w.At(ox, y, oz).Liquid() && w.At(wx, y, wz) == world.Air {
						w.Set(wx, y, wz, world.Stone)
					}
				}
			}
		}
	}
}

// buried reports whether the block at x, y, z touches no air and no
// water: rock, or other blocks, on all six sides.
func buried(w *world.World, x, y, z int) bool {
	for _, d := range [6][3]int{{1, 0, 0}, {-1, 0, 0}, {0, 1, 0}, {0, -1, 0}, {0, 0, 1}, {0, 0, -1}} {
		if b := w.At(x+d[0], y+d[1], z+d[2]); b == world.Air || b.Liquid() {
			return false
		}
	}
	return true
}
