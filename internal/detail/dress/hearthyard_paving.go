package dress

import (
	"math"

	"github.com/TysonLabs/emberkeep/internal/detail"
	"github.com/TysonLabs/emberkeep/internal/keep"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// The paving's stones. They are matched to the blocks' own tiles
// (flagstone 83, 83, 87; dark Keep stone 56, 56, 60; pale 116, 114, 112),
// since plain and dressed blocks meet at the water and with distance.
var (
	// The slabs are as light as the plain flagstone is, so that the yard
	// does not change its tone where the detail ends.
	hearthyardSlabA     = hearthyardDefine("slab_a", 134, 133, 136, detail.Speckle(16))
	hearthyardSlabB     = hearthyardDefine("slab_b", 119, 119, 125, detail.Speckle(16))
	hearthyardSlabC     = hearthyardDefine("slab_c", 149, 143, 131, detail.Speckle(16))
	hearthyardSlabWet   = hearthyardDefine("slab_wet", 96, 99, 109, detail.Speckle(8))
	hearthyardJoint     = hearthyardDefine("joint", 76, 74, 71, detail.Speckle(10))
	hearthyardMoss      = hearthyardDefine("moss", 84, 112, 54, detail.Speckle(24))
	hearthyardKerb      = hearthyardDefine("kerb", 60, 60, 64, detail.Speckle(16))
	hearthyardKerbLit   = hearthyardDefine("kerb_lit", 72, 71, 74, detail.Speckle(16))
	hearthyardPale      = hearthyardDefine("pale", 122, 119, 114, detail.Speckle(14))
	hearthyardPaleLit   = hearthyardDefine("pale_lit", 138, 134, 126, detail.Speckle(14))
	hearthyardInlayPale = hearthyardDefine("inlay", 158, 154, 146, detail.Speckle(14))
	hearthyardInlayLit  = hearthyardDefine("inlay_lit", 172, 167, 158, detail.Speckle(14))
	hearthyardPaleDark  = hearthyardDefine("pale_dark", 90, 88, 88, detail.Speckle(12))
)

// What a column of the paving is.
type hearthyardGround uint8

const (
	hearthyardNone  hearthyardGround = iota
	hearthyardPath                   // slabs in rows
	hearthyardWorn                   // the same, where the most feet have gone
	hearthyardRing                   // the great plaza's rings of giants' slabs
	hearthyardWet                    // the ring beside the fountain's rim
	hearthyardEdge                   // a kerb of dark stone
	hearthyardInlay                  // a ring of pale stone in a plaza
)

// hearthyardPaving is all the paving of the yard: one block high, at the
// top of the ground.
type hearthyardPaving struct {
	hearthyardBox
	ox, oy, oz int // the world's block of the plan's (0, 0, 0)
	wide, deep int
	ground     []hearthyardGround // by z*wide + x, from lo
	stones     []hearthyardStone
	// The great plaza: its middle in the plan, and for each tile of half
	// a block round it the giants' slab it is in.
	plaza [2]int
	slabs []uint16
	// The market's litter: a stall's middle column before its counter,
	// and what lies there.
	litter []hearthyardLitter
	trees  []keep.Tree
}

type hearthyardLitter struct {
	x, z  int
	piece string
}

// hearthyardPlazaTiles is how many half-block tiles the table of the great
// plaza's slabs is across.
const hearthyardPlazaTiles = 96

func hearthyardPavingNew(s detail.Site, stalls []*hearthyardStall) *hearthyardPaving {
	y := s.Plan.Yard
	p := &hearthyardPaving{ox: s.X, oy: s.Y - 1, oz: s.Z, stones: hearthyardTrail(), trees: y.Trees}
	// The box of everything that is paved at the ground of the yard.
	x0, z0, x1, z1 := math.MaxInt, math.MaxInt, math.MinInt, math.MinInt
	grow := func(at [2]int, r int) {
		x0, z0, x1, z1 = min(x0, at[0]-r), min(z0, at[1]-r), max(x1, at[0]+r), max(z1, at[1]+r)
	}
	for _, l := range y.Plazas {
		grow(l.At, l.Radius)
	}
	for _, l := range y.Paths {
		grow(l.From, l.Width)
		grow(l.To, l.Width)
	}
	for _, a := range s.Plan.Arches {
		grow(a.At, max(a.Depth, a.Width/2+2)+1)
	}
	if x0 >= x1 {
		x0, z0, x1, z1 = 0, 0, 1, 1
	}
	p.wide, p.deep = x1-x0, z1-z0
	p.lo = [3]int{s.X + x0, p.oy, s.Z + z0}
	p.hi = [3]int{s.X + x1, p.oy + 1, s.Z + z1}
	p.ground = make([]hearthyardGround, p.wide*p.deep)
	set := func(x, z int, g hearthyardGround) {
		if x >= x0 && x < x1 && z >= z0 && z < z1 {
			p.ground[(z-z0)*p.wide+x-x0] = g
		}
	}
	// In the plan's order (keep.Plan.yardSpans): what is laid last wins.
	great := -1
	for i, l := range y.Plazas {
		if l.Base != 0 {
			continue
		}
		if great < 0 || l.Radius > y.Plazas[great].Radius {
			great = i
		}
	}
	for i, l := range y.Plazas {
		if l.Base != 0 {
			continue
		}
		r := l.Radius
		for x := l.At[0] - r; x < l.At[0]+r; x++ {
			for z := l.At[1] - r; z < l.At[1]+r; z++ {
				dx, dz := 2*(x-l.At[0])+1, 2*(z-l.At[1])+1
				switch {
				case !hearthyardWithin(dx, dz, 2*r):
				case !hearthyardWithin(dx, dz, 2*r-2):
					set(x, z, hearthyardEdge)
				case hearthyardWithin(dx, dz, r+1) && !hearthyardWithin(dx, dz, r-1):
					set(x, z, hearthyardInlay)
				case i == great:
					set(x, z, hearthyardRing)
				default:
					set(x, z, hearthyardPath)
				}
			}
		}
	}
	for _, l := range y.Paths {
		if l.Base != 0 {
			continue
		}
		w := int64(l.Width)
		for x := min(l.From[0], l.To[0]) - l.Width; x < max(l.From[0], l.To[0])+l.Width; x++ {
			for z := min(l.From[1], l.To[1]) - l.Width; z < max(l.From[1], l.To[1])+l.Width; z++ {
				switch d2 := hearthyardSegment(l.From, l.To, 2*x+1, 2*z+1); {
				case d2 <= 9:
					set(x, z, hearthyardWorn)
				case d2 < (w-2)*(w-2):
					set(x, z, hearthyardPath)
				case d2 < w*w:
					set(x, z, hearthyardEdge)
				}
			}
		}
	}
	for _, f := range y.Fountains {
		r := f.Radius + 2
		for x := f.At[0] - r; x < f.At[0]+r; x++ {
			for z := f.At[1] - r; z < f.At[1]+r; z++ {
				dx, dz := 2*(x-f.At[0])+1, 2*(z-f.At[1])+1
				switch {
				case hearthyardWithin(dx, dz, 2*f.Radius):
					set(x, z, hearthyardNone)
				case hearthyardWithin(dx, dz, 2*f.Radius+3) && p.at(x+s.X, z+s.Z) == hearthyardRing:
					set(x, z, hearthyardWet)
				}
			}
		}
	}
	for _, a := range s.Plan.Arches {
		if a.Base != 0 {
			continue
		}
		f := hearthyardFrameAt(s, a.At, 0, a.Facing)
		for d := -a.Depth; d <= 0; d++ {
			for u := -a.Width/2 - 2; u < a.Width/2+2; u++ {
				if d < 0 && (u < -a.Width/2 || u >= a.Width/2) {
					continue
				}
				x, _, z := f.block(u, 0, d)
				g := hearthyardPath
				if d <= -a.Depth+2 {
					g = hearthyardWorn // the sill before the doors
				}
				set(x-s.X, z-s.Z, g)
			}
		}
	}
	if great >= 0 {
		l := y.Plazas[great]
		p.plaza, p.slabs = l.At, hearthyardRings(l.Radius)
	}
	for _, st := range stalls {
		x, _, z := st.block(0, 0, 3)
		p.litter = append(p.litter, hearthyardLitter{x, z, st.trade.litter})
	}
	return p
}

// hearthyardSegment is keep's segDist2: the squared distance of a doubled
// point from the line between two of the plan's points, doubled too.
func hearthyardSegment(a, b [2]int, px, pz int) int64 {
	vx, vz := int64(2*(b[0]-a[0])), int64(2*(b[1]-a[1]))
	wx, wz := int64(px-2*a[0]), int64(pz-2*a[1])
	l2, t := vx*vx+vz*vz, wx*vx+wz*vz
	switch {
	case t <= 0:
		return wx*wx + wz*wz
	case t >= l2:
		ex, ez := int64(px-2*b[0]), int64(pz-2*b[1])
		return ex*ex + ez*ez
	}
	cross := wx*vz - wz*vx
	return (cross*cross + l2 - 1) / l2
}

// hearthyardRings lays the great plaza in three rings of giants' slabs:
// for each tile of half a block its ring and its slab. The slabs are
// parted by lines of whole numbers, so every machine lays them alike.
func hearthyardRings(radius int) []uint16 {
	const n = hearthyardPlazaTiles
	out := make([]uint16, n*n)
	outer := [3]int{4 * radius * 4 / 5, 4 * radius * 9 / 10, 1 << 20} // in quarters of a block
	count := [3]int{36, 40, 44}
	var ways [3][][2]int
	for r, k := range count {
		for i := range k {
			at := float64(i)
			if r == 1 {
				at += 0.5
			}
			sin, cos := math.Sincos(2 * math.Pi * at / float64(k))
			ways[r] = append(ways[r], [2]int{int(math.Round(cos * 4096)), int(math.Round(sin * 4096))})
		}
	}
	for tz := range n {
		for tx := range n {
			// The tile's middle from the plaza's, in quarters of a block.
			x, z := 2*(tx-n/2)+1, 2*(tz-n/2)+1
			ring := 0
			for x*x+z*z > outer[ring]*outer[ring] {
				ring++
			}
			for i, w := range ways[ring] {
				v := ways[ring][(i+1)%len(ways[ring])]
				if w[0]*z-w[1]*x >= 0 && v[0]*z-v[1]*x < 0 {
					out[tz*n+tx] = uint16(ring<<8 | i)
					break
				}
			}
		}
	}
	return out
}

// at gives what a world's column of the paving is.
func (p *hearthyardPaving) at(x, z int) hearthyardGround {
	x, z = x-p.lo[0], z-p.lo[2]
	if x < 0 || x >= p.wide || z < 0 || z >= p.deep {
		return hearthyardNone
	}
	return p.ground[z*p.wide+x]
}

func (p *hearthyardPaving) Claims(c *detail.Context) bool {
	if c.Y != p.oy {
		return false
	}
	switch p.at(c.X, c.Z) {
	case hearthyardNone:
		return false
	case hearthyardEdge:
		return c.Block == world.KeepStoneDark
	case hearthyardInlay:
		return c.Block == world.KeepStonePale
	}
	return c.Block == world.Flagstone
}

func (p *hearthyardPaving) Dress(c *detail.Context, out *detail.Block) {
	g := &out.Grid
	kind := p.at(c.X, c.Z)
	// The block's low corner in the plan's small cubes: the pattern is the
	// plan's, and does not move with the world.
	x0, z0 := (c.X-p.ox)*detail.Cubes, (c.Z-p.oz)*detail.Cubes
	g.Fill(hearthyardSlabB)
	if kind == hearthyardEdge {
		g.Fill(hearthyardKerb)
	}
	if !c.Open(0, 1, 0) {
		return
	}
	px, pz := c.X-p.ox-p.plaza[0], c.Z-p.oz-p.plaza[1]
	deep := px*px+pz*pz < hearthyardDeepJoints*hearthyardDeepJoints
	// Along which way a kerb runs here: a joint crosses it, not follows.
	kerbX, kerbZ := c.Same(1, 0, 0) || c.Same(-1, 0, 0), c.Same(0, 0, 1) || c.Same(0, 0, -1)
	for z := 0; z < detail.Cubes; z++ {
		for x := 0; x < detail.Cubes; x++ {
			m, joint := p.stone(x0+x, z0+z)
			if m == detail.Empty {
				switch kind {
				case hearthyardEdge:
					m, joint = hearthyardKerbAt(x0+x, z0+z, kerbX, kerbZ)
				case hearthyardRing, hearthyardWet:
					m, joint = p.ring(x0+x, z0+z, kind == hearthyardWet)
				default:
					m, joint = hearthyardSlabAt(x0+x, z0+z, kind)
				}
			}
			switch {
			case joint && m == detail.Empty && !deep:
				g.Set(x, detail.Cubes-1, z, hearthyardJoint)
			case !joint:
				g.Set(x, detail.Cubes-1, z, m)
			case m != detail.Empty: // moss fills the joint to the top
				g.Set(x, detail.Cubes-1, z, m)
			default:
				g.Set(x, detail.Cubes-1, z, detail.Empty)
				g.Set(x, detail.Cubes-2, z, hearthyardJoint)
			}
		}
	}
	p.litterAt(c, out, kind)
}

// hearthyardDeepJoints is how far from the great plaza's middle, in
// blocks, the joints are cut a small cube deep. Further out they are
// lines on a flat stone: a cut joint has two walls and a floor, and the
// yard's paving cut throughout is four times the quads.
const hearthyardDeepJoints = 26

// stone gives the colour of a small cube of the trail's stones, or that it
// is in the joint round one. m is Empty and joint false off the trail.
func (p *hearthyardPaving) stone(x, z int) (m detail.Material, joint bool) {
	for i := range p.stones {
		s := &p.stones[i]
		dx, dz := x-s.x, z-s.z
		if dx < -1 || dx > hearthyardStoneWide || dz < -1 || dz > hearthyardStoneWide {
			continue
		}
		if dx < 0 || dx == hearthyardStoneWide || dz < 0 || dz == hearthyardStoneWide {
			return hearthyardJoint, true
		}
		if ch := hearthyardEmblems[s.emblem].rows[dz][dx]; ch != '.' {
			return hearthyardInk[ch], false
		}
		return hearthyardStoneGround, false
	}
	return detail.Empty, false
}

// hearthyardStoneGround is the pale stone an emblem of the trail is laid
// in, so that it is found among the grey.
var hearthyardStoneGround = hearthyardDefine("stone_ground", 162, 156, 142, detail.Speckle(10))

// A slab of a path is hearthyardSlabLong small cubes long (east) and its
// row hearthyardSlabDeep deep (south), joints included.
const hearthyardSlabLong, hearthyardSlabDeep = 18, 12

// hearthyardSlabAt gives a small cube of the paths' paving.
func hearthyardSlabAt(x, z int, kind hearthyardGround) (m detail.Material, joint bool) {
	row := fdiv(z, hearthyardSlabDeep)
	h := x + int(detail.Hash(row, 0, 0, 0x68790001)>>4%hearthyardSlabLong)
	slab, at := fdiv(h, hearthyardSlabLong), fmod(h, hearthyardSlabLong)
	hs := detail.Hash(slab, 0, row, 0x68790002)
	half := 0
	if hs%3 == 0 { // cut in two
		cut := 7 + int(hs>>8%5)
		if at == cut {
			return hearthyardMossAt(x, z, kind, 4), true
		}
		if at > cut {
			half = 1
		}
	}
	if fmod(z, hearthyardSlabDeep) == 0 || at == 0 {
		return hearthyardMossAt(x, z, kind, 4), true
	}
	if kind == hearthyardInlay {
		if (hs>>12+uint32(half))%2 == 0 {
			return hearthyardInlayLit, false
		}
		return hearthyardInlayPale, false
	}
	return hearthyardTone(hs>>16+uint32(half)*3, kind), false
}

// hearthyardTone picks a slab's stone: warmer where the most feet go.
func hearthyardTone(h uint32, kind hearthyardGround) detail.Material {
	switch k := h % 8; {
	case k == 7 || kind == hearthyardWorn && k >= 5:
		return hearthyardSlabC
	case k < 4:
		return hearthyardSlabA
	}
	return hearthyardSlabB
}

// hearthyardMossAt gives moss where it fills a joint, in patches: one in
// rare, and none where feet go.
func hearthyardMossAt(x, z int, kind hearthyardGround, rare uint32) detail.Material {
	if kind == hearthyardWorn || detail.Hash(fdiv(x, 6), 0, fdiv(z, 6), 0x68790003)%rare != 0 {
		return detail.Empty
	}
	return hearthyardMoss
}

// ring gives a small cube of the great plaza. A joint runs on the west
// and north edges of a tile whose neighbour is another slab.
func (p *hearthyardPaving) ring(x, z int, wet bool) (m detail.Material, joint bool) {
	const n = hearthyardPlazaTiles
	x, z = x-p.plaza[0]*detail.Cubes, z-p.plaza[1]*detail.Cubes
	tile := func(x, z int) uint16 {
		tx, tz := fdiv(x, 4)+n/2, fdiv(z, 4)+n/2
		if tx < 0 || tx >= n || tz < 0 || tz >= n {
			return 0
		}
		return p.slabs[tz*n+tx]
	}
	id := tile(x, z)
	if fmod(x, 4) == 0 && tile(x-4, z) != id || fmod(z, 4) == 0 && tile(x, z-4) != id {
		return hearthyardMossAt(x, z, hearthyardRing, 4), true
	}
	h := detail.Hash(int(id), 0, 0, 0x68790004)
	if wet && h>>8%3 == 0 {
		return hearthyardSlabWet, false
	}
	return hearthyardTone(h, hearthyardRing), false
}

// hearthyardKerbAt gives a small cube of a kerb: stones 12 long, a joint
// across it between two.
func hearthyardKerbAt(x, z int, alongX, alongZ bool) (m detail.Material, joint bool) {
	if alongX && fmod(x, 12) == 0 || alongZ && !alongX && fmod(z, 12) == 0 {
		return detail.Empty, true
	}
	if detail.Hash(fdiv(x, 12), 0, fdiv(z, 12), 0x68790005)%3 == 0 {
		return hearthyardKerbLit, false
	}
	return hearthyardKerb, false
}

// litterAt lays the small things on a paving stone: tufts by the kerb,
// leaves under the trees, and what falls before a market stall.
func (p *hearthyardPaving) litterAt(c *detail.Context, out *detail.Block, kind hearthyardGround) {
	if c.At(0, 1, 0) != world.Air {
		return
	}
	x, z := c.X-p.ox, c.Z-p.oz
	for i := range p.stones {
		s := &p.stones[i]
		if x*8 > s.x-16 && x*8 < s.x+20 && z*8 > s.z-16 && z*8 < s.z+20 {
			return
		}
	}
	h := detail.Hash(x, 0, z, 0x68790006)
	put := func(piece string) {
		size := hearthyardPieceSizes[piece]
		out.Place(piece, size.ax+int(h>>8%uint32(17-size.w))&^1, detail.Voxels, size.az+int(h>>16%uint32(17-size.d))&^1, 0, false)
	}
	if kind == hearthyardEdge {
		if h%14 == 0 {
			put("hearthyard_tuft")
		}
		return
	}
	for _, l := range p.litter {
		if dx, dz := c.X-l.x, c.Z-l.z; dx*dx+dz*dz <= 14 && h%5 == 0 {
			put(l.piece)
			return
		}
	}
	for _, t := range p.trees {
		if dx, dz, r := x-t.At[0], z-t.At[1], t.Crown+5; dx*dx+dz*dz <= r*r && h%10 == 0 {
			put("hearthyard_leaves")
			return
		}
	}
}
