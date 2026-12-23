package dress

import (
	"github.com/TysonLabs/emberkeep/internal/detail"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// houseRoof is the roof of a timber house. The plan lays a roof as steps
// of whole blocks, three up for two in. The recipe lays courses of tiles
// over the steps, six voxels up for four in, so the slope is one slope; an
// eave with its rafters' ends along its foot, a ridge along its top, and
// barge boards up its gables, with the plaster drawn out to them. They are
// pieces a body passes through. The blocks under them are one flat colour
// and cost next to nothing.
//
// The trade's picture is laid over the tiles (houseFolk.tops).
//
// A roof is a place of its own so that it can be plain past Fine's reach
// while the walls under it are not: at 12 cm the courses are gone, and the
// plain block's tile has them.
type houseRoof struct{ *house }

func (r houseRoof) Name() string { return "house_roof" }

func (r houseRoof) PlainWhenCoarse() bool { return true }

func (r houseRoof) Claims(c *detail.Context) bool {
	s := r.spot(c.X-r.ox, c.Y-r.oy, c.Z-r.oz)
	return s.role == houseRoleRoof && s.block == c.Block
}

func (r houseRoof) Dress(c *detail.Context, out *detail.Block) {
	g := &out.Grid
	g.Fill(rooftileTilingOf(c.Block).body)
	at := [3]int{c.X - r.ox, c.Y - r.oy, c.Z - r.oz}
	if r.verge(at) {
		// Tiles cover its top and the barge boards its end: what is seen,
		// from the street, is the steps of its underside, and they are the
		// plaster's.
		g.Fill(r.folk.wash.plain)
	} else if c.Open(0, -1, 0) {
		// The boards under the eaves and the verge.
		for z := 0; z < detail.Cubes; z++ {
			for x := 0; x < detail.Cubes; x++ {
				g.Set(x, 0, z, detail.PlankDark)
			}
		}
	}
	for i := range r.roofItems[at] {
		r.roofItems[at][i].place(out, at)
	}
}

// verge reports whether a block of the roof hangs out over a gable, or lies
// on the gable's wall: the wall's plaster is set back a cube, and shows the
// foot of the block over it.
func (r houseRoof) verge(at [3]int) bool {
	if r.alongX {
		return at[0] <= r.rx0+1 || at[0] >= r.rx1-2
	}
	return at[2] <= r.rz0+1 || at[2] >= r.rz1-2
}

// houseCourses is how many courses of tiles lie on one block of slope.
const houseCourses = 4

// houseSlope is the roof's measure, for one of its two slopes: along the
// ridge from the west or north end, and in from the eaves.
type houseSlope struct {
	side             int // the way it faces
	long, deep       int // blocks along the ridge, and in to it
	ax, across       int
	low, edge, inner int // the low end along; the eaves' plane; +1 or -1, the way in
}

func (p *house) slope(side int) houseSlope {
	lo, hi := [3]int{p.rx0, 0, p.rz0}, [3]int{p.rx1, 0, p.rz1}
	s := houseSlope{side: side, ax: along(side), across: detail.Sides[side].Axis}
	s.long, s.deep, s.low = hi[s.ax]-lo[s.ax], (hi[s.across]-lo[s.across])/2, lo[s.ax]
	s.edge, s.inner = lo[s.across], 1
	if detail.Sides[side].Normal[s.across] > 0 {
		s.edge, s.inner = hi[s.across], -1
	}
	return s
}

// slopes are the two sides the roof falls to.
func (p *house) slopes() [2]int {
	if p.alongX {
		return [2]int{5, 4}
	}
	return [2]int{1, 0}
}

// top gives the plan's block at the top of the roof, a blocks along and i
// in from the eaves.
func (p *house) top(s houseSlope, a, i int) [3]int {
	var at [3]int
	at[s.ax] = s.low + a
	at[s.across] = s.edge + i
	if s.inner < 0 {
		at[s.across] = s.edge - 1 - i
	}
	at[1] = p.h.Walls + p.rise(at[0], at[2]) - 1
	return at
}

// roofBlock gives the block nearest to top(s, a, i) along the ridge that
// may place a piece of the roof: not the chimney, and not an end of the
// roof, which the roof of the house next door may lie over.
func (p *house) roofBlock(s houseSlope, a, i int) [3]int {
	a = min(max(a, 1), s.long-2)
	for d := 0; ; d++ {
		for _, b := range [2]int{a - d, a + d} {
			if b < 1 || b > s.long-2 {
				continue
			}
			if at := p.top(s, b, i); p.spot(at[0], at[1], at[2]).role == houseRoleRoof {
				return at
			}
		}
	}
}

// houseSurface gives how high the tiles of course c lie, in voxels from
// the house's base.
func (p *house) houseSurface(c int) int { return (p.h.Walls+1)*detail.Voxels + 8 + 6*c }

// lay puts a piece on a slope: its low end a voxels along, its foot y
// voxels over the house's base, and its front in voxels in from the
// eaves. own is the block that places it.
func (b *houseBuild) lay(s houseSlope, own [3]int, a, y, in int, name string) {
	it := houseItem{name: name, turn: turns[s.side].turn}
	lo, hi := it.box()
	var want [3]int
	want[s.ax], want[1] = s.low*detail.Voxels+a, y
	want[s.across] = s.edge*detail.Voxels + in
	if s.inner < 0 {
		want[s.across] = s.edge*detail.Voxels - in - (hi[s.across] - lo[s.across])
	}
	for i := range want {
		it.at[i] = want[i] - lo[i]
	}
	b.p.roofItems[own] = append(b.p.roofItems[own], it)
}

// picture lays one of the pictures of a roof on the slope that faces a
// side: a voxels along, its lowest row on course c.
func (b *houseBuild) picture(letter byte, a, c int, name string) {
	p := b.p
	s := p.slope(b.side(letter))
	wide := houseSizes["hearthfolk_roof_"+name].size[0]
	own := p.roofBlock(s, (a+wide/2)/detail.Voxels, min(c/houseCourses, s.deep-1))
	b.lay(s, own, a, p.houseSurface(c)-6, 4*c-2, "hearthfolk_roof_"+name)
}

// strip lays pictures side by side along both slopes, their lowest rows
// on course c. The last one ends at the roof's end, over the one before.
func (b *houseBuild) strip(c int, names ...string) {
	for _, side := range b.p.slopes() {
		s := b.p.slope(side)
		wide := houseSizes["hearthfolk_roof_"+names[0]].size[0]
		for i := 0; ; i++ {
			a := i * wide
			end := s.long*detail.Voxels - wide
			b.picture(houseLetter(side), min(a, end), c, names[i%len(names)])
			if a >= end {
				break
			}
		}
	}
}

func houseLetter(side int) byte { return [6]byte{'E', 'W', 0, 0, 'S', 'N'}[side] }

// courses is how many courses each slope has.
func (b *houseBuild) courses() int { return b.p.slope(b.p.slopes()[0]).deep * houseCourses }

// roof lays the tiles, the eaves, the ridge and the barge boards, and then
// the trade's picture.
func (b *houseBuild) roof() {
	p := b.p
	kind := "slate"
	if p.roof == world.RoofTile {
		kind = "tile"
	}
	is := func(at [3]int) bool { return p.spot(at[0], at[1], at[2]).role == houseRoleRoof }
	for _, side := range p.slopes() {
		s := p.slope(side)
		for i := 0; i < s.deep; i++ {
			y := p.houseSurface(i*houseCourses) - 8
			for a := 0; a < s.long; {
				own, n := p.top(s, a, i), 1
				if !is(own) {
					a++
					continue
				}
				if a+3 <= s.long && is(p.top(s, a+1, i)) && is(p.top(s, a+2, i)) {
					own, n = p.top(s, a+1, i), 3
				}
				h := detail.Hash(own[0], own[1], own[2], p.style.seed^0x74696c)
				name, eave := "hearthfolk_roof_"+kind+"_one", "hearthfolk_eave_"+kind+"_one"
				if n == 3 {
					name, eave = "hearthfolk_roof_"+kind+"_"+string(rune('a'+h>>8%3)), "hearthfolk_eave_"+kind
				}
				b.lay(s, own, a*detail.Voxels, y, i*detail.Voxels, name)
				if i == 0 && !p.against(s, a, n) {
					b.lay(s, own, a*detail.Voxels, y-20, -8, eave)
				} else if i == 0 {
					for e := a; e < a+n; e++ {
						if !p.against(s, e, 1) {
							b.lay(s, own, e*detail.Voxels, y-20, -8, "hearthfolk_eave_"+kind+"_one")
						}
					}
				}
				a += n
			}
		}
		// The barge boards, at both ends of the slope.
		for _, end := range [2]int{0, s.long - 1} {
			for i := 0; i < s.deep; i++ {
				b.barge(s, end, i)
			}
		}
	}
	// The ridge, over both slopes.
	s := p.slope(p.slopes()[0])
	cap := "hearthfolk_ridge_" + kind
	if p.folk.trade == "roper" {
		cap = "hearthfolk_ridge_rope"
	}
	peak := p.houseSurface(b.courses() - 1)
	for a := 0; a < s.long; a++ {
		if is(p.top(s, a, s.deep-1)) {
			b.lay(s, p.roofBlock(s, a, s.deep-1), a*detail.Voxels, peak-4, s.deep*detail.Voxels-8, cap)
		}
	}
	for _, a := range [2]int{0, s.long - 1} {
		b.lay(s, p.roofBlock(s, a, s.deep-1), a*detail.Voxels+4, peak+4, s.deep*detail.Voxels-4, "hearthfolk_finial")
	}
	if p.folk.tops != nil {
		p.folk.tops(b)
	}
}

// against reports whether the eaves over n blocks from a along a slope run
// into the wall of the house next door, where they have no room.
func (p *house) against(s houseSlope, a, n int) bool {
	var lo, hi [3]int
	lo[s.ax], hi[s.ax] = s.low+a, s.low+a+n
	lo[s.across], hi[s.across] = s.edge-1, s.edge+1
	for _, o := range p.plan.Yard.Houses {
		if o.Name != p.h.Name &&
			lo[0] < o.Max[0]+houseJetty && hi[0] > o.Min[0]-houseJetty &&
			lo[2] < o.Max[1]+houseJetty && hi[2] > o.Min[1]-houseJetty {
			return true
		}
	}
	return false
}

// onRidge stands a piece in the middle of the ridge's top, over block a.
func (b *houseBuild) onRidge(a int, name string) {
	p := b.p
	s := p.slope(p.slopes()[0])
	z := houseSizes[name].size
	b.lay(s, p.roofBlock(s, a, s.deep-1), a*detail.Voxels+8-z[0]/4*2, p.houseSurface(b.courses()-1)+6, s.deep*detail.Voxels-z[2]/4*2, name)
}

// barge hangs one block of a gable's edge: the barge board, and under it
// the plaster drawn out to the board, with a thin timber along its foot.
func (b *houseBuild) barge(s houseSlope, end, i int) {
	p := b.p
	at, own := p.top(s, end, i), p.roofBlock(s, end, i)
	gable := 5
	switch {
	case p.alongX && end == 0:
		gable = 1
	case p.alongX:
		gable = 0
	case end > 0:
		gable = 4
	}
	y := p.houseSurface(i*houseCourses) - 8
	verge, foot := "hearthfolk_verge_"+p.folk.wash.name, y-58
	switch i {
	case 0:
		verge, foot = "hearthfolk_verge_foot_a_"+p.folk.wash.name, y-20
	case 1:
		verge, foot = "hearthfolk_verge_foot_b_"+p.folk.wash.name, y-44
	}
	for _, q := range [2]struct {
		name string
		y    int
	}{{"hearthfolk_barge", y - 12}, {verge, foot}} {
		// The boards rise towards the ridge, the way the piece's east is.
		it := houseItem{name: q.name, turn: turns[gable].turn, mirror: turns[gable].with != (s.inner > 0)}
		lo, hi := it.box()
		var want [3]int
		want[s.across] = at[s.across] * detail.Voxels
		want[1] = q.y
		want[s.ax] = at[s.ax]*detail.Voxels - (hi[s.ax] - lo[s.ax])
		if end > 0 {
			want[s.ax] = (at[s.ax] + 1) * detail.Voxels
		}
		if q.name == "hearthfolk_barge" {
			// Before the plaster.
			want[s.ax] += 2 * (2*min(end, 1) - 1)
		}
		for k := range want {
			it.at[k] = want[k] - lo[k]
		}
		p.roofItems[own] = append(p.roofItems[own], it)
	}
}
