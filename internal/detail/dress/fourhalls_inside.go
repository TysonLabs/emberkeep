package dress

import (
	"github.com/TysonLabs/emberkeep/internal/detail"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// The insides of the four halls (fourhalls.go): the walls and the ceiling
// of each room, its floor's rugs and the chapel's star, and the giants'
// furniture, which is the plan's own blocks (data/keep/pieces). What
// keepers added is pieces, in fourhalls_pieces.go.

// inside paints a wall of the room: side is the way it faces, into the
// room, u the plan's small cube along it and y the height over the floor.
func (p *fourhalls) inside(side, u, y int) (m, behind detail.Material) {
	h := &p.g.h
	a0 := h.Min[0]
	if along(side) == 2 {
		a0 = h.Min[1]
	}
	a := fdiv(u, detail.Cubes) - a0
	i := fmod(u, detail.Cubes)
	post := a%4 == 0
	// panel is how far along its panel, between two posts, the cube is.
	panel := (a%4-1)*detail.Cubes + i
	switch p.kind {
	case fourhallsBarracks:
		return fourhallsBarracksWall(u, y, post)
	case fourhallsArmoury:
		return p.armouryWall(side, u, y, post)
	case fourhallsLibrary:
		if side == 5 {
			if m, ok := fourhallsGreatMap(u, y); ok {
				return m, 0
			}
		}
		return fourhallsLibraryWall(panel, y, post)
	}
	return p.chapelWall(side, u, y, post)
}

// fourhallsBarracksWall is oak boards to a keeper's height and warm
// limewash over them, with a band of red under the ceiling.
func fourhallsBarracksWall(u, y int, post bool) (m, behind detail.Material) {
	switch {
	case post:
		return detail.Timber, 0
	case y >= 30 && y < 32 || y < 3:
		return fourhallsOakDark, 0
	case y < 30:
		if fmod(u, 8) == 0 {
			return fourhallsOakDark, 0
		}
		return fourhallsOak, 0
	case y >= 80 && y < 82 || y >= 84 && y < 86:
		return fourhallsRed, 0
	case y >= 80:
		return fourhallsCream, 0
	}
	if detail.Hash(fdiv(u, 20), fdiv(y, 12), 0, 0x66681001)%7 == 0 {
		return fourhallsLimeWorn, 0
	}
	return fourhallsLime, 0
}

// armouryWall is sooty stone with limewash over it, which the forge has
// smoked, and a row of iron studs under the ceiling.
func (p *fourhalls) armouryWall(side, u, y int, post bool) (m, behind detail.Material) {
	switch {
	case post && y >= 48 && y < 50:
		return detail.Iron, 0
	case post:
		return stoneDark.body, 0
	case y >= 82 && y < 84 && fmod(u, 8) >= 3 && fmod(u, 8) < 5:
		return detail.Iron, 0
	case y >= 78 && y < 80:
		return fourhallsOakDark, 0
	}
	if side == 4 && y >= 32 { // the forge's wall: a fan of soot up from its hood
		half := 14 + (y-32)*3/5
		half += int(detail.Hash(fdiv(u, 4), fdiv(y, 4), 0, 0x66681002) % 5)
		switch d := iabs(2*u + 1 - 2*(p.forge()*detail.Cubes)); {
		case d < 2*half:
			return fourhallsSoot, 0
		case d < 2*half+18:
			return fourhallsSmoke, 0
		}
	}
	if y >= 48 {
		if detail.Hash(fdiv(u, 24), fdiv(y, 10), 1, 0x66681003)%6 == 0 {
			return fourhallsLimeWorn, 0
		}
		return fourhallsLime, 0
	}
	if y >= 46 {
		return stoneDark.warm, 0
	}
	k := fdiv(y, 8)
	if fmod(y, 8) == 0 || fmod(u+8*(k&1), 16) == 0 {
		return stoneDark.mortar, 0
	}
	if detail.Hash(k, fdiv(u+8*(k&1), 16), side, 0x66681004)%4 == 0 {
		return fourhallsSoot, 0
	}
	return stoneDark.warm, 0
}

// forge gives the plan's x of the middle of the forge.
func (p *fourhalls) forge() int { return p.g.h.Min[0] + 8 }

// fourhallsLibraryWall is oak from floor to ceiling: between dark posts,
// panels set back in frames of lighter oak, and a row of gold.
func fourhallsLibraryWall(panel, y int, post bool) (m, behind detail.Material) {
	switch {
	case y >= 80 && y < 82:
		return fourhallsGold, 0
	case post || y < 4 || y >= 82:
		return fourhallsOakDark, 0
	}
	// Two rows of panels: to the windows' tops, and over them.
	lo, hi := 4, 36
	if y >= 36 {
		lo, hi = 36, 80
	}
	if panel < 2 || panel >= 22 || y < lo+2 || y >= hi-2 {
		return fourhallsOak, 0
	}
	if panel == 2 || panel == 21 || y == lo+2 || y == hi-3 {
		return fourhallsOakDark, 0
	}
	if y < 36 {
		return fourhallsOak, 0 // the windows stand in this row
	}
	return fourhallsGreen, 0
}

// chapelWall is great pale stones, and over them the night sky, with the
// sparks of the brazier rising into it.
func (p *fourhalls) chapelWall(side, u, y int, post bool) (m, behind detail.Material) {
	switch {
	case y >= 84:
		return fourhallsGold, 0
	case post:
		if fmod(y, 16) == 0 {
			return stonePale.mortar, 0
		}
		return stonePale.warm, 0
	case y >= 38 && y < 40:
		return fourhallsGold, 0
	case y < 38:
		k := fdiv(y, 8)
		if fmod(y, 8) == 0 || fmod(u+8*(k&1), 16) == 0 {
			return stonePale.mortar, 0
		}
		return stonePale.body, 0
	}
	h := &p.g.h
	// Where the cube is, to know how far from the fire.
	x, z := u, h.Min[1]*detail.Cubes+detail.Cubes
	switch side {
	case 5:
		z = (h.Max[1] - 1) * detail.Cubes
	case 1:
		x, z = (h.Max[0]-1)*detail.Cubes, u
	case 0:
		x, z = h.Min[0]*detail.Cubes+detail.Cubes, u
	}
	if m := p.spark(u, y, x, y, z, side); m != 0 {
		return m, 0
	}
	return fourhallsNight, 0
}

// spark gives the light at a cube (i, j) of a dark wall or ceiling, whose
// place in the plan's cubes is (x, y, z), or Empty for the dark. Near the
// brazier's fire they are embers, close together and glowing; far from it
// they are stars, few and still.
func (p *fourhalls) spark(i, j, x, y, z, salt int) detail.Material {
	fx, fy, fz := (p.g.h.Min[0]+p.g.h.Max[0])/2*detail.Cubes, 11*detail.Cubes, (p.g.h.Min[1]+3)*detail.Cubes
	near := func(blocks int) bool {
		dx, dy, dz, r := x-fx, y-fy, z-fz, blocks*detail.Cubes
		return dx*dx+dy*dy+dz*dz < r*r
	}
	every, m := 14, fourhallsStar
	switch {
	case near(4):
		every, m = 5, fourhallsSpark
	case near(8):
		every, m = 9, fourhallsSpark
	}
	hash := detail.Hash(fdiv(i, every), fdiv(j, every), salt, 0x66681005+uint32(every))
	if fmod(i, every) == int(hash%uint32(every)) && fmod(j, every) == int(hash>>8%uint32(every)) {
		return m
	}
	return detail.Empty
}

// fourhallsHex gives the colour of a map of hexagons at (i, j), the
// middle of the map at 0, 0: fields and forests and water, the Keep in
// the middle on its island, and roads out from it.
func fourhallsHex(i, j int) detail.Material {
	row := fdiv(j+4, 8)
	shift := 5 * (row & 1)
	col := fdiv(i+5+shift, 10)
	u, v := fmod(i+5+shift, 10), fmod(j+4, 8)
	if v == 0 && (u < 3 || u >= 7) || u == 0 && (v < 2 || v >= 7) {
		return fourhallsPaper // between the hexagons
	}
	near := max(iabs(row), iabs(col))
	switch h := detail.Hash(row, col, 0, 0x66681006) % 20; {
	case row == 0 && col == 0:
		switch {
		case u >= 5 && u < 8 && v >= 5 && v < 7:
			return fourhallsRed
		case u == 4 && v >= 2 && v < 7:
			return fourhallsOakDark
		}
		return stonePale.warm
	case near == 1 && (row == 0 || col == 0 || col == row&1):
		if row == 0 && v == 4 || col == 0 && u == 4 {
			return fourhallsLeather
		}
		return fourhallsLand
	case row == 0 && v == 4:
		return fourhallsLeather
	case h < 4:
		return fourhallsWater
	case h < 9:
		return fourhallsForest
	case h == 9:
		return stonePale.body
	}
	return fourhallsLand
}

// fourhallsGreatMap is the map on the library's south wall, 6 m wide: the
// Keep and the lands round it, on cream paper in a leather border. ok is
// false off the map.
func fourhallsGreatMap(u, y int) (m detail.Material, ok bool) {
	i, j := u+112*detail.Cubes, y-58
	// Seen from the room east is on the left; the map is turned so that
	// its east is on the right.
	i = -1 - i
	switch {
	case i < -48 || i >= 48 || j < -22 || j >= 22:
		return 0, false
	case i < -46 || i >= 46 || j < -20 || j >= 20:
		return fourhallsLeather, true
	case i < -43 || i >= 43 || j < -17 || j >= 17:
		return fourhallsPaper, true
	}
	return fourhallsHex(i, j), true
}

// ceiling dresses a block of the boards over the room: beams on the
// lines of the posts, east to west, and between them boards set back. The
// chapel's is the night sky.
func (p *fourhalls) ceiling(c *detail.Context, g *detail.Grid, x, z int) {
	g.Fill(fourhallsFlat)
	if !c.Open(0, -1, 0) {
		return
	}
	h := &p.g.h
	beam := (z-h.Min[1])%4 == 0
	for k := 0; k < detail.Cubes; k++ {
		for i := 0; i < detail.Cubes; i++ {
			u, w := x*detail.Cubes+i, z*detail.Cubes+k
			if p.kind == fourhallsChapel {
				m := p.spark(u, w, u, 11*detail.Cubes, w, 3)
				if m == 0 {
					m = fourhallsNightDim
				}
				g.Set(i, 0, k, m)
				continue
			}
			if beam {
				m := fourhallsOakEast
				if p.kind == fourhallsLibrary && (k == 3 || k == 4) {
					m = fourhallsGold
				}
				g.Set(i, 0, k, m)
				continue
			}
			m := detail.PlankDark
			if fdiv(w, 8)&1 == 0 {
				m = detail.Plank
			}
			switch {
			case p.kind == fourhallsLibrary:
				m = fourhallsOakEast
				if fdiv(w, 8)&1 == 0 {
					m = detail.TimberEast
				}
			case p.kind == fourhallsArmoury && iabs(x-p.forge()) < 9 && z-h.Min[1] < 11:
				m = fourhallsSoot
			}
			g.Set(i, 0, k, detail.Empty)
			g.Set(i, 1, k, m)
		}
	}
}

// fourhallsRug is a woven rug on the boards: its corners in the plan's
// small cubes, its field, its border and the colour of its diamonds.
type fourhallsRug struct {
	x0, z0, x1, z1       int
	field, border, motif detail.Material
}

// fourhallsRugs are each hall's rugs, before the fires.
var fourhallsRugs = [4][]fourhallsRug{
	fourhallsBarracks: {{-61*8 + 6, 25 * 8, -57*8 + 2, 32 * 8, fourhallsRed, fourhallsCream, fourhallsGold}},
	fourhallsLibrary:  {{-124*8 + 6, -32*8 + 4, -119*8 + 4, -26*8 - 4, fourhallsBlue, fourhallsGold, fourhallsCream}},
}

// at gives the rug's colour at a small cube of the plan, or Empty.
func (r *fourhallsRug) at(x, z int) detail.Material {
	if x < r.x0 || x >= r.x1 || z < r.z0 || z >= r.z1 {
		return detail.Empty
	}
	d := min(x-r.x0, r.x1-1-x, z-r.z0, r.z1-1-z)
	switch {
	case d == 0 || d == 3:
		return r.field
	case d < 3:
		return r.border
	}
	// Diamonds down its middle.
	long, across := z-r.z0, 2*x+1-r.x0-r.x1
	if r.x1-r.x0 > r.z1-r.z0 {
		long, across = x-r.x0, 2*z+1-r.z0-r.z1
	}
	if q := iabs(fmod(long, 14)-7) + iabs(across)/2; q < 6 && q >= 2 || q == 0 {
		return r.motif
	}
	return r.field
}

// The star on the chapel's floor: its middle, a block's corner of the
// plan, and how far it reaches, in small cubes.
var fourhallsStarAt = [2]int{112 * detail.Cubes, -29 * detail.Cubes}

const fourhallsStarWide = 32

// fourhallsStarry gives the star's colour at (x, z) from its middle:
// eight points of gold laid in the boards, four long and four short, with
// an ember at the heart. Empty is the boards.
func fourhallsStarry(x, z int) detail.Material {
	// The doubled distance of the cube's middle from the star's.
	ax, az := iabs(2*x+1), iabs(2*z+1)
	switch d := ax*ax + az*az; {
	case d < 9*9:
		return fourhallsEmber
	case d < 12*12:
		return detail.TimberDark
	}
	in := func(grow int) (bool, bool) {
		long := func(a, b int) bool { return a < 2*fourhallsStarWide && 5*b < 2*fourhallsStarWide-a+5*grow }
		// The short points lie on the diagonals.
		p, q := ax+az, iabs(ax-az)
		short := p < 58 && 2*q < 58-p+2*grow
		return long(ax, az) || long(az, ax), short
	}
	if l, _ := in(0); l {
		// Each long point is half light, half dark, as a compass is.
		if (ax > az) == (x*z >= 0) {
			return fourhallsGold
		}
		return fourhallsBrass
	}
	if _, s := in(0); s {
		return fourhallsRed
	}
	if l, s := in(2); l || s {
		return detail.TimberDark
	}
	return detail.Empty
}

// floor lays the rugs and the star over a block of floor.
func (p *fourhalls) floor(c *detail.Context, g *detail.Grid, x, z int) {
	if !c.Open(0, 1, 0) {
		return
	}
	for k := 0; k < detail.Cubes; k++ {
		for i := 0; i < detail.Cubes; i++ {
			u, w := x*detail.Cubes+i, z*detail.Cubes+k
			m := detail.Empty
			for r := range fourhallsRugs[p.kind] {
				if q := fourhallsRugs[p.kind][r].at(u, w); q != detail.Empty {
					m = q
				}
			}
			if p.kind == fourhallsChapel {
				if q := fourhallsStarry(u-fourhallsStarAt[0], w-fourhallsStarAt[1]); q != detail.Empty {
					m = q
				}
			}
			if m != detail.Empty {
				g.Set(i, detail.Cubes-1, k, m)
			}
		}
	}
}

// fourhallsPart is a box of one block of a piece of the plan's furniture:
// from its low north-west corner, hi not included.
type fourhallsPart struct {
	lo, hi [3]int
	block  world.BlockID
	role   fourhallsRole
}

// fourhallsFurniture is what the plan's pieces that stand in the halls are
// made of (data/keep/pieces), and what each block is for. The banners,
// lanterns, embers and the cauldron are not here: they stay as they are.
var fourhallsFurniture = map[string][]fourhallsPart{
	"bunk_bed": {
		{[3]int{0, 0, 0}, [3]int{1, 7, 1}, world.Timber, fourhallsLeg},
		{[3]int{3, 0, 0}, [3]int{4, 7, 1}, world.Timber, fourhallsLeg},
		{[3]int{0, 0, 6}, [3]int{1, 7, 7}, world.Timber, fourhallsLeg},
		{[3]int{3, 0, 6}, [3]int{4, 7, 7}, world.Timber, fourhallsLeg},
		{[3]int{0, 1, 0}, [3]int{4, 2, 7}, world.Planks, fourhallsBunk},
		{[3]int{0, 4, 0}, [3]int{4, 5, 7}, world.Planks, fourhallsBunk},
		{[3]int{1, 2, 5}, [3]int{3, 3, 6}, world.Plaster, fourhallsPillow},
		{[3]int{1, 5, 5}, [3]int{3, 6, 6}, world.Plaster, fourhallsPillow},
	},
	"weapon_rack": {
		{[3]int{0, 0, 0}, [3]int{7, 1, 2}, world.Timber, fourhallsBoard},
		{[3]int{0, 1, 0}, [3]int{1, 5, 1}, world.Timber, fourhallsLeg},
		{[3]int{6, 1, 0}, [3]int{7, 5, 1}, world.Timber, fourhallsLeg},
		{[3]int{0, 5, 0}, [3]int{7, 6, 1}, world.Timber, fourhallsBoard},
		{[3]int{1, 1, 1}, [3]int{6, 5, 2}, world.Iron, fourhallsRack},
		{[3]int{1, 5, 1}, [3]int{2, 7, 2}, world.Iron, fourhallsRack},
		{[3]int{3, 5, 1}, [3]int{4, 7, 2}, world.Iron, fourhallsRack},
		{[3]int{5, 5, 1}, [3]int{6, 7, 2}, world.Iron, fourhallsRack},
	},
	"armour_stand": {
		{[3]int{0, 0, 0}, [3]int{3, 1, 3}, world.Planks, fourhallsBoard},
		{[3]int{1, 1, 1}, [3]int{2, 2, 2}, world.Timber, fourhallsLeg},
		{[3]int{1, 2, 1}, [3]int{2, 6, 2}, world.Iron, fourhallsArmour},
		{[3]int{0, 4, 1}, [3]int{3, 5, 2}, world.Iron, fourhallsArmour},
	},
	"anvil_forge": {
		{[3]int{0, 0, 0}, [3]int{5, 4, 1}, world.KeepStoneDark, fourhallsForge},
		{[3]int{0, 0, 1}, [3]int{5, 3, 4}, world.KeepStoneDark, fourhallsForge},
		{[3]int{1, 4, 0}, [3]int{4, 9, 2}, world.KeepStone, fourhallsHood},
		{[3]int{6, 0, 1}, [3]int{7, 2, 3}, world.Planks, fourhallsBoard},
		{[3]int{7, 2, 1}, [3]int{10, 3, 2}, world.Iron, fourhallsAnvil},
		{[3]int{8, 0, 1}, [3]int{9, 2, 2}, world.KeepStoneDark, fourhallsForge},
	},
	"bookshelf_wall": {
		{[3]int{0, 0, 0}, [3]int{12, 11, 1}, world.Timber, fourhallsShelfPost},
		{[3]int{1, 0, 0}, [3]int{4, 10, 1}, world.Bookshelf, fourhallsShelf},
		{[3]int{5, 0, 0}, [3]int{8, 10, 1}, world.Bookshelf, fourhallsShelf},
		{[3]int{9, 0, 0}, [3]int{11, 10, 1}, world.Bookshelf, fourhallsShelf},
	},
	"writing_desk": {
		{[3]int{0, 0, 0}, [3]int{1, 2, 1}, world.Timber, fourhallsLeg},
		{[3]int{4, 0, 0}, [3]int{5, 2, 1}, world.Timber, fourhallsLeg},
		{[3]int{0, 0, 2}, [3]int{1, 2, 3}, world.Timber, fourhallsLeg},
		{[3]int{4, 0, 2}, [3]int{5, 2, 3}, world.Timber, fourhallsLeg},
		{[3]int{0, 2, 0}, [3]int{5, 3, 3}, world.Planks, fourhallsBoard},
		{[3]int{0, 3, 0}, [3]int{1, 5, 1}, world.Bookshelf, fourhallsShelf},
		{[3]int{1, 3, 1}, [3]int{3, 4, 2}, world.Plaster, fourhallsVolumes},
		{[3]int{2, 0, 4}, [3]int{3, 1, 5}, world.Planks, fourhallsBoard},
	},
	"map_table": {
		{[3]int{0, 0, 0}, [3]int{1, 3, 1}, world.Timber, fourhallsLeg},
		{[3]int{6, 0, 0}, [3]int{7, 3, 1}, world.Timber, fourhallsLeg},
		{[3]int{0, 0, 4}, [3]int{1, 3, 5}, world.Timber, fourhallsLeg},
		{[3]int{6, 0, 4}, [3]int{7, 3, 5}, world.Timber, fourhallsLeg},
		{[3]int{0, 3, 0}, [3]int{7, 4, 5}, world.Planks, fourhallsBoard},
		{[3]int{1, 4, 1}, [3]int{6, 5, 4}, world.Plaster, fourhallsChart},
	},
	"keeper_bust": {
		{[3]int{0, 0, 0}, [3]int{3, 4, 3}, world.KeepStoneDark, fourhallsPlinth},
		{[3]int{0, 4, 0}, [3]int{3, 5, 3}, world.KeepStonePale, fourhallsBust},
		{[3]int{0, 5, 1}, [3]int{3, 6, 2}, world.KeepStonePale, fourhallsBust},
		{[3]int{1, 6, 1}, [3]int{2, 7, 2}, world.KeepStonePale, fourhallsBust},
	},
	"tall_brazier": {
		{[3]int{1, 0, 1}, [3]int{3, 6, 3}, world.KeepStoneDark, fourhallsStem},
		{[3]int{0, 6, 0}, [3]int{4, 7, 4}, world.Iron, fourhallsBowl},
		{[3]int{0, 7, 0}, [3]int{1, 8, 1}, world.Iron, fourhallsBowl},
		{[3]int{3, 7, 0}, [3]int{4, 8, 1}, world.Iron, fourhallsBowl},
		{[3]int{0, 7, 3}, [3]int{1, 8, 4}, world.Iron, fourhallsBowl},
		{[3]int{3, 7, 3}, [3]int{4, 8, 4}, world.Iron, fourhallsBowl},
	},
}

// furnish adds the plan's furniture that stands in the hall. Its side is
// the way its front faces, and its a counts the blocks of a bed's length
// or a stand's arms.
func (p *fourhalls) furnish(s detail.Site, set func(x, y, z int, v fourhallsSpot)) {
	for _, pc := range s.Plan.Pieces {
		x0, y0, z0 := pc.At[0], pc.At[1]-p.g.h.Base, pc.At[2]
		if pc.Turn != 0 || !p.room(x0, y0, z0) {
			continue
		}
		for _, q := range fourhallsFurniture[pc.File] {
			for x := q.lo[0]; x < q.hi[0]; x++ {
				for y := q.lo[1]; y < q.hi[1]; y++ {
					for z := q.lo[2]; z < q.hi[2]; z++ {
						set(x0+x, y0+y, z0+z, fourhallsSpot{block: q.block, role: q.role, side: 4, a: int8(x)})
					}
				}
			}
		}
	}
}

// fourhallsCut takes the small cube at (x, y, z) of a block if it is in
// the outermost layer of a side that can be seen.
func fourhallsCut(c *detail.Context, g *detail.Grid, x, y, z int) {
	at := [3]int{x, y, z}
	for i := range detail.Sides {
		s := &detail.Sides[i]
		layer := 0
		if s.Normal[s.Axis] > 0 {
			layer = detail.Cubes - 1
		}
		if at[s.Axis] == layer && open(c, i) {
			g.Set(x, y, z, detail.Empty)
			return
		}
	}
}

// fourhallsRound takes the four upright edges of a block between the
// heights y0 and y1, where the sides on both sides of an edge can be
// seen: a turned leg, a rounded corner.
func fourhallsRound(c *detail.Context, g *detail.Grid, y0, y1 int) {
	for _, e := range [4][2]int{{0, 0}, {7, 0}, {0, 7}, {7, 7}} {
		if !c.Open(e[0]/7*2-1, 0, 0) || !c.Open(0, 0, e[1]/7*2-1) {
			continue
		}
		for y := y0; y < y1; y++ {
			g.Set(e[0], y, e[1], detail.Empty)
		}
	}
}

// each side of a block that can be seen, painted by f (paint).
func (p *fourhalls) sides(c *detail.Context, g *detail.Grid, f func(side, u, y int) (m, behind detail.Material)) {
	for _, side := range walls {
		if open(c, side) {
			p.paint(c, g, side, func(u, y int) (detail.Material, detail.Material) { return f(side, u, y) })
		}
	}
}

// top paints the top of a block, where it can be seen, by the plan's
// small cubes.
func (p *fourhalls) top(c *detail.Context, g *detail.Grid, x, z int, f func(u, w int) detail.Material) {
	if !c.Open(0, 1, 0) {
		return
	}
	for k := 0; k < detail.Cubes; k++ {
		for i := 0; i < detail.Cubes; i++ {
			g.Set(i, detail.Cubes-1, k, f(x*detail.Cubes+i, z*detail.Cubes+k))
		}
	}
}

// furniture dresses a block of the giants' furniture.
func (p *fourhalls) furniture(c *detail.Context, out *detail.Block, s *fourhallsSpot, x, y, z int) {
	g := &out.Grid
	switch s.role {
	case fourhallsLeg:
		// A stout post, darker at the foot and at the head.
		g.Fill(detail.Timber)
		if !c.Same(0, -1, 0) {
			g.Box([3]int{0, 0, 0}, [3]int{8, 2, 8}, detail.TimberDark)
		}
		if !c.Same(0, 1, 0) {
			g.Box([3]int{0, 6, 0}, [3]int{8, 8, 8}, detail.TimberDark)
		}
	case fourhallsBoard, fourhallsBunk:
		if s.role == fourhallsBunk {
			g.Fill(fourhallsOak)
			p.top(c, g, x, z, func(u, w int) detail.Material { return fourhallsCream })
		} else {
			planks{}.Dress(c, out)
		}
		p.sides(c, g, func(side, u, v int) (detail.Material, detail.Material) {
			switch j := fmod(v, 8); {
			case s.role == fourhallsBunk && j >= 5:
				// The straw of the mattress sticks out over the board.
				if detail.Hash(fdiv(u, 3), side, z, 0x66681007)%3 == 0 && j == 5 {
					return fourhallsGold, 0
				}
				return fourhallsCream, 0
			case j < 2:
				return detail.TimberDark, 0
			}
			return fourhallsOak, 0
		})
	case fourhallsPillow:
		g.Fill(fourhallsCream)
		for e := 0; e < detail.Cubes; e++ {
			for _, q := range [4][2]int{{0, 0}, {7, 0}, {0, 7}, {7, 7}} {
				fourhallsPlump(c, g, q[0], e, q[1])
				fourhallsPlump(c, g, e, q[0], q[1])
				fourhallsPlump(c, g, q[0], q[1], e)
			}
		}
		p.top(c, g, x, z, func(u, w int) detail.Material {
			if m := g.At(fmod(u, 8), 7, fmod(w, 8)); m == detail.Empty || fmod(w, 8) != 3 {
				return m
			}
			return fourhallsBlue
		})
	case fourhallsRack:
		// A board with pegs: the weapons hang on it.
		g.Fill(detail.PlankDark)
		p.sides(c, g, func(side, u, v int) (detail.Material, detail.Material) {
			if fmod(v, 8) == 0 && y < 5 {
				return detail.TimberDark, 0
			}
			if y >= 5 && (fmod(v, 8) == 7 || fmod(v, 8) == 3) {
				return fourhallsBrass, 0
			}
			return detail.PlankDark, 0
		})
		if y >= 5 {
			fourhallsRound(c, g, 0, 8)
		}
	case fourhallsArmour:
		p.armour(c, g, s, y)
	case fourhallsAnvil:
		g.Fill(fourhallsSteelDim)
		for i := 0; i < detail.Cubes; i++ {
			for k := 0; k < detail.Cubes; k++ {
				g.Set(i, 7, k, fourhallsSteel)
				g.Set(i, 6, k, fourhallsSteel)
			}
			// A heel at one end and a horn at the other: the ends are cut
			// away below the anvil's face.
			if s.a != 8 {
				end := 0
				if s.a == 9 {
					end = 7
				}
				for j := 0; j < 4; j++ {
					fourhallsCut(c, g, end, j, i)
					fourhallsCut(c, g, i, j, 0)
					fourhallsCut(c, g, i, j, 7)
				}
				fourhallsCut(c, g, i, 0, 3)
			}
		}
	case fourhallsForge:
		houseLay(c, g, &fourhallsForgeStones, walls[:])
		if y == 2 {
			p.sides(c, g, func(side, u, v int) (detail.Material, detail.Material) {
				cx, cy, cz := face(side, fmod(u, 8), fmod(v, 8), 0)
				if fmod(v, 8) >= 6 {
					return stonePale.warm, 0
				}
				return g.At(cx, cy, cz), stoneDark.mortar
			})
			p.top(c, g, x, z, func(u, w int) detail.Material { return stonePale.cool })
		}
	case fourhallsHood:
		p.hood(c, g, y)
	case fourhallsShelf:
		p.shelf(c, g, x, y, z)
	case fourhallsShelfPost:
		g.Fill(fourhallsOakDark)
		if y == fourhallsStorey-2 {
			p.sides(c, g, func(side, u, v int) (detail.Material, detail.Material) {
				if j := fmod(v, 8); j == 2 || j == 3 {
					return fourhallsGold, 0
				} else if j == 0 || j == 7 {
					return fourhallsOak, 0
				}
				return fourhallsOakDark, 0
			})
		}
	case fourhallsVolumes:
		// Two giants' books, shut: a red cover each, and pages between.
		g.Fill(fourhallsCream)
		p.sides(c, g, func(side, u, v int) (detail.Material, detail.Material) {
			if j := fmod(v, 8); j == 0 || j == 7 || side == 5 {
				return fourhallsRed, 0
			}
			return fourhallsPaper, 0
		})
		p.top(c, g, x, z, func(u, w int) detail.Material { return fourhallsRed })
	case fourhallsChart:
		p.chart(c, g, x, z)
	case fourhallsPlinth:
		g.Fill(stoneDark.body)
		p.sides(c, g, func(side, u, v int) (detail.Material, detail.Material) {
			switch {
			case v >= 28 && v < 30 || v == 3 || v == 4:
				return fourhallsGold, 0
			case v >= 30 || v < 3:
				return stoneDark.warm, 0
			}
			return stoneDark.body, 0
		})
	case fourhallsBust:
		// The cloth of a keeper's cloak, in folds.
		g.Fill(stonePale.body)
		if y == 4 {
			p.sides(c, g, func(side, u, v int) (detail.Material, detail.Material) {
				if fmod(u, 6) < 2 {
					return stonePale.cool, 0
				}
				return stonePale.body, 0
			})
		}
	case fourhallsStem:
		g.Fill(stonePale.body)
		p.sides(c, g, func(side, u, v int) (detail.Material, detail.Material) {
			switch {
			case v < 6 || v >= 42:
				return stonePale.warm, 0
			case v < 8 || v >= 40:
				return fourhallsGold, 0
			case fmod(u, 4) == 0:
				return stonePale.mortar, 0
			}
			return stonePale.body, 0
		})
	case fourhallsBowl:
		g.Fill(detail.Iron)
		p.sides(c, g, func(side, u, v int) (detail.Material, detail.Material) {
			switch j := fmod(v, 8); {
			case y == 6 && j >= 6:
				return fourhallsBrass, 0
			case y == 6 && j == 3 && fmod(u, 4) == 1:
				return fourhallsBrass, 0
			case y == 7 && j == 7:
				return fourhallsBrass, 0
			}
			return detail.Iron, 0
		})
	}
}

// fourhallsPlump takes a cube of a pillow's edge, where both of its sides
// can be seen, so that the pillow is round.
func fourhallsPlump(c *detail.Context, g *detail.Grid, x, y, z int) {
	n := 0
	at := [3]int{x, y, z}
	for a := range at {
		if at[a] != 0 && at[a] != 7 {
			continue
		}
		var d [3]int
		d[a] = at[a]/7*2 - 1
		if a == 1 && d[a] < 0 || !c.Open(d[0], d[1], d[2]) {
			continue
		}
		n++
	}
	if n >= 2 {
		g.Set(x, y, z, detail.Empty)
	}
}

// armour dresses a block of an armour stand: a breastplate with a line of
// gold down it, shoulder plates, straps and a belt.
func (p *fourhalls) armour(c *detail.Context, g *detail.Grid, s *fourhallsSpot, y int) {
	mid := s.a == 1
	steel := y == 4 || y == 3
	g.Fill(fourhallsLeather)
	if steel {
		g.Fill(fourhallsSteel)
	}
	p.sides(c, g, func(side, u, v int) (detail.Material, detail.Material) {
		i, j := fmod(u, 8), fmod(v, 8)
		front := side == 4 || side == 5
		switch {
		case y == 4 && mid:
			if front && (i == 3 || i == 4) || j == 7 {
				return fourhallsGold, 0
			}
			return fourhallsSteel, 0
		case y == 4: // the shoulders
			if j < 2 {
				return fourhallsLeather, 0
			}
			if j == 2 {
				return fourhallsGold, 0
			}
			return fourhallsSteel, 0
		case y == 3:
			if j < 2 {
				return fourhallsLeather, 0
			}
			if front && (i == 3 || i == 4) {
				if j < 4 {
					return fourhallsBrass, 0
				}
				return fourhallsGold, 0
			}
			return fourhallsSteelDim, 0
		case y == 2: // the skirt of the coat
			if fmod(u, 4) == 0 {
				return detail.TimberDark, 0
			}
			return fourhallsRed, 0
		}
		if j >= 3 { // the collar, up to the helmet
			return fourhallsSteelDim, 0
		}
		return fourhallsLeather, 0
	})
	if !mid {
		fourhallsRound(c, g, 0, 8)
		for k := 0; k < detail.Cubes; k++ {
			end := 0
			if s.a == 2 {
				end = 7
			}
			fourhallsCut(c, g, end, 7, k)
		}
	}
}

var fourhallsForgeStones = houseMasonry{stoneDark.body, [4]detail.Material{stoneDark.body, stoneDark.warm, stoneKeep.cool, stoneDark.body}, 4, 5, 4, 0, false}

// hood dresses the forge's hood: sooty limewash with a brick-red lip, and
// a horseshoe of gold for luck.
func (p *fourhalls) hood(c *detail.Context, g *detail.Grid, y int) {
	g.Fill(fourhallsSmoke)
	mid := (2*p.forge() + 1) * detail.Cubes / 2
	p.sides(c, g, func(side, u, v int) (detail.Material, detail.Material) {
		if y == 4 && fmod(v, 8) < 3 {
			return fourhallsOakDark, 0
		}
		if y == 4 && fmod(v, 8) == 3 {
			return detail.Iron, 0
		}
		if side == 4 {
			// The horseshoe: a ring open at the foot.
			du, dv := 2*(u-mid)+1, 2*(v-48)+1
			if d := du*du + dv*dv; d < 13*13 && d >= 7*7 && !(dv < -4 && iabs(du) < 6) {
				return fourhallsGold, 0
			}
		}
		// Soot from the top down, further on some plates than on others.
		if h := detail.Hash(fdiv(u, 3), side, 0, 0x66681008); v >= 62-int(h%10) {
			return fourhallsSoot, 0
		}
		return fourhallsSmoke, 0
	})
}

// fourhallsSpines are the colours of the books' backs.
var fourhallsSpines = [...]detail.Material{fourhallsRed, fourhallsBlue, fourhallsGreen, fourhallsLeather, fourhallsPlum, fourhallsCream, fourhallsRed, fourhallsGreen}

// fourhallsRows are how the books of six small cubes of a shelf are cut:
// each book's width.
var fourhallsRows = [...][3]int{{2, 2, 2}, {1, 2, 3}, {3, 1, 2}, {2, 3, 1}, {1, 3, 2}, {3, 2, 1}, {2, 1, 3}, {4, 1, 1}}

// fourhallsBook gives the book at small cube u of a shelf: its number, how
// far into it u is, and how wide it is.
func fourhallsBook(u, shelf, line int) (book, at, wide int) {
	n := fdiv(u, 6)
	i := fmod(u, 6)
	row := fourhallsRows[detail.Hash(n, shelf, line, 0x66681009)>>4%uint32(len(fourhallsRows))]
	for k, w := range row {
		if i < w {
			return n*3 + k, i, w
		}
		i -= w
	}
	return n * 3, 0, 1
}

// fourhallsCabinet are the things on a shelf that has no books: rolled
// maps, a jar and a box, and a small lamp. The top row is first; 'k' is
// the dark behind.
var fourhallsCabinet = [3][3]string{
	{"kkkkkkkk", "kclcclck", "kclcclck"},
	{"kkkgkkkk", "ebbekrrk", "ebbekrgk"},
	{"kkykkkkk", "kyyykppk", "kiiikppk"},
}

var fourhallsCabinetInks = map[byte]detail.Material{
	'c': fourhallsPaper, 'l': fourhallsLeather, 'g': fourhallsGold, 'e': fourhallsWater, 'b': fourhallsWater,
	'r': fourhallsRed, 'y': detail.GlassLit, 'i': detail.Iron, 'p': fourhallsPlum,
}

// shelf dresses a block of bookshelf: two shelves, each with books of
// their own widths, heights and colours; one block in ten is a cabinet of
// a map-maker's things.
func (p *fourhalls) shelf(c *detail.Context, g *detail.Grid, x, y, z int) {
	g.Fill(fourhallsOakDark)
	things := y >= 2 && detail.Hash(x, y, z, 0x6668100a)%10 == 0
	p.sides(c, g, func(side, u, v int) (detail.Material, detail.Material) {
		j := fmod(v, 4)
		if j == 0 {
			return fourhallsOak, 0
		}
		shelf := fdiv(v, 4)
		if things && side == 4 {
			pic := fourhallsCabinet[detail.Hash(x, y, shelf, 0x6668100b)%3]
			if m, ok := fourhallsCabinetInks[pic[3-j][fmod(u, 8)]]; ok {
				return m, 0
			}
			return detail.Empty, detail.TimberDark
		}
		book, _, wide := fourhallsBook(u, shelf, z+side)
		h := detail.Hash(book, shelf, z+side, 0x6668100c)
		if j == 3 && h>>8%4 == 0 {
			return detail.TimberDark, 0 // a short book, and the dark over it
		}
		if j == 2 && wide >= 2 && h>>12%5 == 0 {
			return fourhallsGold, 0
		}
		return fourhallsSpines[h%uint32(len(fourhallsSpines))], 0
	})
}

// chart dresses the map on the map table: rolled maps under its edge, and
// on top the same land as on the wall, with the river and the woods.
func (p *fourhalls) chart(c *detail.Context, g *detail.Grid, x, z int) {
	g.Fill(fourhallsPaper)
	p.sides(c, g, func(side, u, v int) (detail.Material, detail.Material) {
		// Shallow drawers for maps, a brass pull on each.
		i, j := fmod(u, 16), fmod(v, 8)
		switch {
		case j >= 6:
			return fourhallsLeather, 0
		case i == 0 || j == 0:
			return detail.TimberDark, 0
		case i >= 7 && i < 10 && j == 3:
			return fourhallsGold, 0
		}
		return fourhallsOak, 0
	})
	h := &p.g.h
	mx, mz := (h.Min[0]+18)*detail.Cubes+4, (h.Min[1]+18)*detail.Cubes+4
	p.top(c, g, x, z, func(u, w int) detail.Material {
		i, j := u-mx, w-mz
		if i < -19 || i >= 19 || j < -11 || j >= 11 {
			return fourhallsPaper
		}
		return fourhallsHex(i, -j)
	})
}

// fourhallsGlass are the pictures of the chapel's windows, 6 small cubes
// wide and 14 high, the top row first: the ember, the sun, the moon, the
// tree, the bird, the fish, the key and the bell.
var fourhallsGlass = fourhallsStain([8][14]string{
	{"bbbbbb", "bbabbb", "bbaabb", "baaabb", "baarab", "barrab", "arrrra", "arwrra", "arwwra", "arwwra", "barrab", "bkkkkb", "kkkkkk", "bkkkkb"},
	{"bbbbbb", "abbbba", "babbab", "bbaabb", "baaaab", "aawwaa", "aawwaa", "baaaab", "bbaabb", "babbab", "abbbba", "bbbbbb", "gggggg", "gggggg"},
	{"bbbbbb", "bbwwbb", "bwwbbb", "bwwbba", "bwwbbb", "bwwwbb", "bbwwwb", "bbbbbb", "babbbb", "bbbbab", "bbbbbb", "gggggg", "gggggg", "kkkkkk"},
	{"bbbbbb", "bbggbb", "bggggb", "gggggg", "ggrggg", "gggggg", "bgggrg", "bbggbb", "bbkkbb", "bbkkbb", "bbkkbb", "bkkkkb", "gggggg", "gggggg"},
	{"aaaaaa", "aaaaaa", "aaarra", "aarwrk", "aarrra", "rrrrra", "rrrrra", "arrraa", "aakaaa", "aakkaa", "kkkkkk", "aagaaa", "gggagg", "gggggg"},
	{"bbbbbb", "bbwbbb", "bbbbbb", "bbbbwb", "brrbbr", "rrrrrr", "rwrrrb", "rrrrrr", "brrbbr", "bbbbbb", "bwbbbb", "bbbbbb", "ggbbgb", "gggggg"},
	{"bbbbbb", "baaaab", "abbbba", "abbbba", "baaaab", "bbaabb", "bbaabb", "bbaabb", "bbaabb", "bbaaab", "bbaabb", "bbaaab", "bbbbbb", "rrrrrr"},
	{"pppppp", "ppaapp", "paaaap", "paaaap", "paaaap", "paaaap", "aaaaaa", "aaaaaa", "kkkkkk", "pprrpp", "pprrpp", "pppppp", "bbbbbb", "bbbbbb"},
})

// fourhallsPanes are the glass's colours. All but the lead are lit, as the
// halls' other windows are.
var fourhallsPanes = map[byte]detail.Material{
	'a': fourhallsGlow("glass_amber", 255, 190, 84), 'b': fourhallsGlow("glass_blue", 70, 128, 214),
	'r': fourhallsGlow("glass_red", 214, 62, 44), 'g': fourhallsGlow("glass_green", 78, 168, 92),
	'p': fourhallsGlow("glass_rose", 232, 120, 150), 'w': fourhallsGlow("glass_white", 255, 240, 206),
	'k': detail.Iron,
}

func fourhallsStain(pics [8][14]string) (out [8][14][6]detail.Material) {
	for n := range pics {
		for r, row := range pics[n] {
			for i := range out[n][r] {
				m, ok := fourhallsPanes[row[i]]
				if !ok {
					panic("dress: a window of the chapel has a pane of no colour: " + row)
				}
				out[n][r][i] = m
			}
		}
	}
	return out
}

// fourhallsPicture picks a window's picture from its place in the plan.
// Windows are four or eight blocks apart along a wall, and no two that
// stand side by side have one picture.
func fourhallsPicture(a, y, axis int) int {
	n := fdiv(a, 4)
	return fmod(3*n+4*fdiv(n, 6)+3*(y/12)+axis, len(fourhallsGlass))
}
