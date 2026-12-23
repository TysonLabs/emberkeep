package dress

import (
	"hash/fnv"

	"github.com/TysonLabs/emberkeep/internal/detail"
	"github.com/TysonLabs/emberkeep/internal/keep"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// house is the recipe of one house of the Keep's plan (keep.House): the
// place that knows which wall is the front, where the door is and what
// each block of the frame is for, and so can do what a block's type alone
// cannot:
//
//   - the braces of the upper storey and the timbers of the gables run as
//     true diagonals across their panels, not as steps of whole blocks;
//   - a window has iron bars, shutters either side and, under some, a box
//     of flowers;
//   - the stone foot is laid stone by stone, some set back;
//   - the jetty shows its joists' ends, and a bracket under it at each
//     post;
//   - the roof's ends have a barge board;
//   - the chimney is laid stone by stone, capped, with two pots, and ivy
//     climbs some;
//   - the doorway stays open, with its two leaves standing open before
//     it, a worn step, and a lantern over it; a sign hangs by it.
//
// Timber, plaster, roof and plain stone are dressed by their types'
// recipes (timber.go, plaster.go, rooftile.go, stone.go): the house claims
// only the blocks it does more with, and only while each is the block the
// plan laid there. A block that was changed falls to its type's recipe,
// or to today's drawing.
//
// No two houses match: the colour of the shutters, the braces, the
// gables, the flowers, the sign and the ivy come from the house's name
// (styleOf).
type house struct {
	h          keep.House
	ox, oy, oz int // the world's block of the plan's (0, the house's base, 0)
	alongX     bool
	panel      world.BlockID
	frame      world.BlockID
	roof       world.BlockID
	// The roof's footprint, in the plan's columns; hi not included.
	rx0, rz0, rx1, rz1 int
	// The chimney's lowest column, and the height of the ridge.
	cx, cz, ridge int
	// The door's side (an index into detail.Sides) and its columns along
	// its wall, from doorA0 to doorA1.
	doorSide, doorA0, doorA1 int
	// signA is where the sign hangs, along the jetty on the door's side.
	signA int
	style style
}

func init() { detail.RegisterPlace("house", houses) }

// jetty is how far the upper storey stands out over the ground storey
// (keep.House.spans).
const jetty = 1

// houses gives the Place of each house of the Keep's plan.
func houses(s detail.Site) []detail.Place {
	if s.Plan == nil || s.Plan.Yard == nil {
		return nil
	}
	var out []detail.Place
	for _, h := range s.Plan.Yard.Houses {
		out = append(out, newHouse(h, s))
	}
	return out
}

func newHouse(h keep.House, s detail.Site) *house {
	p := &house{h: h, ox: s.X, oy: s.Y + h.Base, oz: s.Z, style: styleOf(h.Name)}
	wide, deep := h.Max[0]-h.Min[0], h.Max[1]-h.Min[1]
	p.alongX = wide >= deep
	p.panel, p.frame = world.Plaster, world.Timber
	if h.Stone {
		p.panel, p.frame = world.KeepStone, world.KeepStoneDark
	}
	p.roof = world.Slate
	if h.Roof == keep.RoofTiles {
		p.roof = world.RoofTile
	}
	p.rx0, p.rz0, p.rx1, p.rz1 = h.Min[0]-jetty-1, h.Min[1]-jetty-1, h.Max[0]+jetty+1, h.Max[1]+jetty+1
	p.cx, p.cz = h.Min[0]-jetty, (h.Min[1]+h.Max[1])/2-1
	p.ridge = h.Walls + ((p.rz1-p.rz0)*3+1)/4
	if !p.alongX {
		p.cx, p.cz = (h.Min[0]+h.Max[0])/2-1, h.Min[1]-jetty
		p.ridge = h.Walls + ((p.rx1-p.rx0)*3+1)/4
	}
	// The door's columns, found with the plan's own rule.
	n := wide
	switch h.Door {
	case "north":
		p.doorSide = 5
	case "south":
		p.doorSide = 4
	case "west":
		p.doorSide, n = 1, deep
	default:
		p.doorSide, n = 0, deep
	}
	p.doorA0, p.doorA1 = -1, -2
	for a := 0; a < n; a++ {
		x, z := h.Min[0]+a, h.Min[1]
		switch p.doorSide {
		case 4:
			z = h.Max[1] - 1
		case 1:
			x, z = h.Min[0], h.Min[1]+a
		case 0:
			x, z = h.Max[0]-1, h.Min[1]+a
		}
		if p.door(x, z) {
			if p.doorA0 < 0 {
				p.doorA0 = a
			}
			p.doorA1 = a
		}
	}
	// The sign hangs from the jetty over the post next to the door, on
	// the side the house's name picks; a post at a corner sends it to the
	// other side.
	left, right := (p.doorA0-1)/4*4, (p.doorA1/4+1)*4
	post := left
	if p.style.signRight {
		post = right
	}
	if post <= 0 {
		post = right
	}
	if post >= n-1 {
		post = left
	}
	p.signA = post + jetty
	return p
}

func (p *house) Name() string { return "house" }

func (p *house) Bounds() (lo, hi [3]int) {
	return [3]int{p.ox + p.rx0, p.oy, p.oz + p.rz0}, [3]int{p.ox + p.rx1, p.oy + p.ridge + 3, p.oz + p.rz1}
}

func (p *house) Claims(c *detail.Context) bool {
	s := p.spot(c.X-p.ox, c.Y-p.oy, c.Z-p.oz)
	return s.role != roleNone && s.block == c.Block
}

// role is what a block of a house is for.
type role uint8

const (
	roleNone    role = iota
	roleFoot         // the stone foot of the ground storey's walls
	roleWall         // a block of the wall beside the doorway
	roleWindow       // a lit window of a wall
	roleBrace        // a panel of the upper storey with braces across it
	roleJoist        // the jetty's joists, under the upper storey's overhang
	roleLintel       // the beam over the doorway
	roleGable        // the plaster of a gable's face
	roleVerge        // the roof's end over a gable
	roleChimney      // the chimney's stack
)

// spot is one block of a house: what it is for, the block the plan laid
// there, and where it is in its wall.
type spot struct {
	role  role
	block world.BlockID
	// side is the way the wall faces: an index into detail.Sides.
	side int
	// a is how far along its wall the block is, from the wall's west or
	// north end, n the wall's length, and k its height in its storey (or
	// over the eaves, for a gable).
	a, n, k int
	// door is +1 if the doorway is the next column along the wall, -1 if
	// it is the one before, for a block no higher than the doorway.
	door int
}

func (p *house) in(x, z, grow int) bool {
	h := &p.h
	return x >= h.Min[0]-grow && x < h.Max[0]+grow && z >= h.Min[1]-grow && z < h.Max[1]+grow
}

// door reports whether the column is in the doorway (keep.House.spans).
func (p *house) door(x, z int) bool {
	h := &p.h
	switch h.Door {
	case "north":
		return z == h.Min[1] && iabs(2*x+1-(h.Min[0]+h.Max[0])) <= 2
	case "south":
		return z == h.Max[1]-1 && iabs(2*x+1-(h.Min[0]+h.Max[0])) <= 2
	case "west":
		return x == h.Min[0] && iabs(2*z+1-(h.Min[1]+h.Max[1])) <= 2
	}
	return x == h.Max[0]-1 && iabs(2*z+1-(h.Min[1]+h.Max[1])) <= 2
}

// wall says where a column on the edge of the footprint grown by grow is
// in its wall: the side the wall faces, how far along it, its length, and
// whether the column is a corner. A corner counts to the north or south
// wall, as in the plan. ok is false for a column not on the edge.
func (p *house) wall(x, z, grow int) (side, a, n int, corner, ok bool) {
	h := &p.h
	x0, x1, z0, z1 := h.Min[0]-grow, h.Max[0]+grow-1, h.Min[1]-grow, h.Max[1]+grow-1
	if x < x0 || x > x1 || z < z0 || z > z1 {
		return 0, 0, 0, false, false
	}
	corner = (x == x0 || x == x1) && (z == z0 || z == z1)
	switch {
	case z == z0:
		return 5, x - x0, x1 - x0 + 1, corner, true
	case z == z1:
		return 4, x - x0, x1 - x0 + 1, corner, true
	case x == x0:
		return 1, z - z0, z1 - z0 + 1, corner, true
	case x == x1:
		return 0, z - z0, z1 - z0 + 1, corner, true
	}
	return 0, 0, 0, false, false
}

// rise gives how high the roof stands over the eaves at a column, as the
// plan works it out: a block and a half for each block in from the eaves.
func (p *house) rise(x, z int) int {
	if x < p.rx0 || x >= p.rx1 || z < p.rz0 || z >= p.rz1 {
		return 0
	}
	across, lo, hi := 2*z+1, p.rz0, p.rz1
	if !p.alongX {
		across, lo, hi = 2*x+1, p.rx0, p.rx1
	}
	e2 := (hi - lo) - iabs(across-(lo+hi))
	return (e2*3 + 1) / 4
}

// spot says what the block at a position of the plan, measured from the
// house's base, is for. It follows keep.House.spans, part for part;
// TestTheHouseKnowsItsBlocks holds the two together.
func (p *house) spot(x, y, z int) spot {
	h := &p.h
	if y < 0 {
		return spot{}
	}
	if h.Chimney && x >= p.cx && x < p.cx+2 && z >= p.cz && z < p.cz+2 {
		if y >= p.ridge+3 {
			return spot{}
		}
		side := 5
		if p.alongX {
			side = 1
		}
		return spot{role: roleChimney, block: world.KeepStone, side: side, k: y}
	}
	switch {
	case y < h.Storey:
		if p.in(x, z, 0) {
			side, a, n, corner, edge := p.wall(x, z, 0)
			if p.door(x, z) {
				if y == 4 {
					return spot{role: roleLintel, block: world.Timber, side: p.doorSide, a: a, n: n, k: y}
				}
				return spot{}
			}
			if !edge || corner {
				return spot{}
			}
			s := spot{block: p.panel, side: side, a: a, n: n, k: y}
			post := a%4 == 0
			switch {
			case post || y == h.Storey-1:
				s.block = p.frame
			case y == 0:
				s.block = world.KeepStoneDark
				s.role = roleFoot
			case a%4 == 2 && y >= 2 && y < 4:
				s.block = world.LitWindow
				s.role = roleWindow
			}
			if side == p.doorSide && y < 4 {
				switch a {
				case p.doorA0 - 1:
					s.door = 1
				case p.doorA1 + 1:
					s.door = -1
				}
				if s.door != 0 && s.role == roleNone {
					s.role = roleWall
				}
			}
			return s
		}
		if y == h.Storey-1 {
			if side, a, n, corner, edge := p.wall(x, z, jetty); edge && !corner {
				return spot{role: roleJoist, block: world.Timber, side: side, a: a, n: n}
			}
		}
		return spot{}
	case y < h.Walls:
		side, a, n, corner, edge := p.wall(x, z, jetty)
		if !edge || corner || a%4 == 0 || y == h.Walls-1 {
			return spot{}
		}
		k := y - h.Storey
		s := spot{block: p.panel, side: side, a: a, n: n, k: k}
		switch {
		case (a/4)%2 == 0:
			if a%4 == 2 && k >= 2 && k < 4 {
				s.block, s.role = world.LitWindow, roleWindow
			}
		case !h.Stone:
			s.role = roleBrace
			if a%4 == k || 4-a%4 == k {
				s.block = world.Timber
			}
		}
		return s
	}
	rise := p.rise(x, z)
	if rise <= 0 {
		return spot{}
	}
	top := h.Walls + rise
	if y >= top {
		return spot{}
	}
	if y >= max(top-2, h.Walls) {
		// The roof. Its ends over the gables are the verges.
		switch {
		case !p.alongX && z == p.rz0:
			return spot{role: roleVerge, block: p.roof, side: 5}
		case !p.alongX && z == p.rz1-1:
			return spot{role: roleVerge, block: p.roof, side: 4}
		case p.alongX && x == p.rx0:
			return spot{role: roleVerge, block: p.roof, side: 1}
		case p.alongX && x == p.rx1-1:
			return spot{role: roleVerge, block: p.roof, side: 0}
		}
		return spot{}
	}
	// Under the roof, over the walls: the gables, plaster over a tie beam.
	if h.Stone || !p.in(x, z, jetty) || y == h.Walls && rise > 2 {
		return spot{}
	}
	s := spot{role: roleGable, block: p.panel, k: y - h.Walls}
	switch {
	case !p.alongX && z == h.Min[1]-jetty:
		s.side, s.a, s.n = 5, x-(h.Min[0]-jetty), h.Max[0]-h.Min[0]+2*jetty
	case !p.alongX && z == h.Max[1]+jetty-1:
		s.side, s.a, s.n = 4, x-(h.Min[0]-jetty), h.Max[0]-h.Min[0]+2*jetty
	case p.alongX && x == h.Min[0]-jetty:
		s.side, s.a, s.n = 1, z-(h.Min[1]-jetty), h.Max[1]-h.Min[1]+2*jetty
	case p.alongX && x == h.Max[0]+jetty-1:
		s.side, s.a, s.n = 0, z-(h.Min[1]-jetty), h.Max[1]-h.Min[1]+2*jetty
	default:
		return spot{}
	}
	return s
}

func (p *house) Dress(c *detail.Context, out *detail.Block) {
	s := p.spot(c.X-p.ox, c.Y-p.oy, c.Z-p.oz)
	g := &out.Grid
	switch s.role {
	case roleFoot:
		lay(c, g, &footStones, []int{s.side})
		p.props(c, out, s)
	case roleWall:
		dressAs(c, g)
	case roleWindow:
		dressWindow(c, g)
		p.window(c, out, s)
	case roleBrace:
		p.brace(c, g, s)
	case roleJoist:
		p.joist(c, out, s)
	case roleLintel:
		dressTimber(c, g)
		if s.a == p.doorA0 && open(c, s.side) && c.Open(0, -1, 0) {
			put(out, s.side, "house_lantern", 14, 0, 0, 4, false)
		}
	case roleGable:
		p.gable(c, g, s)
	case roleVerge:
		dressRoof(c, g)
		if open(c, s.side) {
			// The barge board: the roof's end, a small cube of dark timber.
			for b := 0; b < detail.Cubes; b++ {
				for a := 0; a < detail.Cubes; a++ {
					x, y, z := face(s.side, a, b, 0)
					g.Set(x, y, z, detail.TimberDark)
				}
			}
		}
	case roleChimney:
		p.chimney(c, out, s)
	}
	if s.door != 0 {
		p.leaf(c, out, s)
	}
}

// dressAs dresses a block as its type's recipe does.
func dressAs(c *detail.Context, g *detail.Grid) {
	switch c.Block {
	case world.Plaster:
		dressPlaster(c, g)
	case world.Timber:
		dressTimber(c, g)
	case world.LitWindow:
		dressWindow(c, g)
	default:
		dressStone(c, g)
	}
}

// turns gives, for each side a wall can face, the quarter turns that
// make a piece face that way, and whether the piece's east then runs the
// way the wall's own axis grows (east, or south).
var turns = [6]struct {
	turn int
	with bool
}{0: {3, false}, 1: {1, true}, 4: {0, true}, 5: {2, false}}

// put places a piece against the side of a block that faces side. The
// piece is wide voxels wide. t is the voxel of the block, along the wall
// (east, or south), where the piece's low end goes; y is its foot, in
// voxels from the block's; and o how far out from the block's face its
// back is, in voxels: 0 is against the face, -2 inside a recess one small
// cube deep. Every piece of the house has its anchor at its lowest
// corner. Keep t, y, o and wide even, so that the piece at half fineness
// stays on the 6 cm grid.
func put(out *detail.Block, side int, piece string, t, y, o, wide int, mirror bool) {
	s := &detail.Sides[side]
	f := turns[side]
	var v [3]int
	v[along(side)] = t
	if f.with == mirror {
		v[along(side)] = t + wide - 1
	}
	v[1] = y
	v[s.Axis] = -1 - o
	if s.Normal[s.Axis] > 0 {
		v[s.Axis] = detail.Voxels + o
	}
	out.Place(piece, v[0], v[1], v[2], f.turn, mirror)
}

// step gives the block (d along the wall, dy up, o out from it) from a
// block of a wall that faces side.
func step(side, d, dy, o int) (dx, dyOut, dz int) {
	n := &detail.Sides[side].Normal
	var v [3]int
	v[along(side)] = d
	v[0] += o * n[0]
	v[2] += o * n[2]
	return v[0], dy, v[2]
}

var shutters = [...]string{"house_shutter_teal", "house_shutter_blue", "house_shutter_green", "house_shutter_red", "house_shutter_ochre"}
var boxes = [...]string{"house_flowerbox_a", "house_flowerbox_b", "house_flowerbox_c"}
var signs = [...]string{"house_sign_a", "house_sign_b", "house_sign_c", "house_sign_d"}
var ivies = [...]struct {
	name       string
	wide, tall int
}{{"house_ivy_a", 14, 14}, {"house_ivy_b", 10, 16}}

// Pieces lists every piece a house may place, for the test that each is
// in data/pieces.
func housePieces() []string {
	out := []string{"house_window_bars", "house_bracket", "house_lantern", "house_door_a", "house_door_b", "house_doorstep", "house_chimney_cap"}
	out = append(out, shutters[:]...)
	out = append(out, boxes[:]...)
	out = append(out, signs[:]...)
	for _, i := range ivies {
		out = append(out, i.name)
	}
	return out
}

// window places a window's pieces: its bars, its shutters and its box of
// flowers. The lower of the window's two blocks places them all.
func (p *house) window(c *detail.Context, out *detail.Block, s spot) {
	if s.k != 2 || !open(c, s.side) || !c.Same(0, 1, 0) {
		return
	}
	put(out, s.side, "house_window_bars", 2, 2, -2, 12, false)
	upper := c.Y-p.oy >= p.h.Storey
	if upper || p.style.lowShutters {
		// A shutter lies in the recess of the plaster beside the window,
		// and stands one voxel proud of the frame.
		for _, d := range [2]int{-1, 1} {
			whole := true
			for dy := 0; dy < 2; dy++ {
				dx, _, dz := step(s.side, d, dy, 0)
				whole = whole && c.At(dx, dy, dz) == world.Plaster && !c.Open(dx, dy, dz)
			}
			if !whole {
				continue
			}
			t := -12
			if d > 0 {
				t = 18
			}
			put(out, s.side, shutters[p.style.shutter], t, 2, -2, 10, (d > 0) == turns[s.side].with)
		}
	}
	// A box of flowers under the window, on some.
	h := c.Hash(p.style.seed ^ 0x626f78)
	if dx, dy, dz := step(s.side, 0, -1, 1); int(h%8) < p.style.boxes && c.Open(dx, dy, dz) {
		put(out, s.side, boxes[(int(h>>8%3)+p.style.box)%3], -2, -6, 0, 20, false)
	}
}

// onLine reports whether the small cube u is on a line two cubes wide
// whose middle is at mid.
func onLine(u, mid int) bool { return u == mid-1 || u == mid }

// brace fills a block of a braced panel of the upper storey: plaster, set
// back, with the braces across the whole panel as true diagonals of
// timber two small cubes wide. They are two cubes deep from the outside,
// so at 12 cm a brace is still a line; inside, the panel is plain
// plaster.
func (p *house) brace(c *detail.Context, g *detail.Grid, s spot) {
	g.Fill(detail.Plaster)
	a0 := s.a/4*4 + 1
	a1 := min(a0+2, s.n-2)
	wide, tall := (a1-a0+1)*detail.Cubes, (p.h.Walls-1-p.h.Storey)*detail.Cubes
	// A panel leans the other way from the one before it.
	lean := (s.a/8+s.side)&1 == 1
	for j := 0; j < detail.Cubes; j++ {
		v := s.k*detail.Cubes + j
		// up is where a brace from the panel's low corner to its far high
		// corner crosses this row; half one to the middle of its top.
		up := 1 + (2*v+1)*(wide-2)/(2*tall)
		half := 1 + (2*v+1)*(wide/2-1)/(2*tall)
		for i := 0; i < detail.Cubes; i++ {
			u := (s.a-a0)*detail.Cubes + i
			back := wide - 1 - u
			var is bool
			switch p.style.brace {
			case 0: // a cross
				is = onLine(u, up) || onLine(back, up)
			case 1: // one brace, leaning
				is = onLine(u, up)
				if lean {
					is = onLine(back, up)
				}
			default: // two, from the low corners to the middle of the top
				is = onLine(u, half) || onLine(back, half)
			}
			if !is {
				continue
			}
			for depth := 0; depth < 2; depth++ {
				x, y, z := face(s.side, i, j, depth)
				g.Set(x, y, z, detail.Timber)
			}
		}
	}
	setBack(c, g)
}

// gable fills a block of a gable's face: plaster, set back, with the
// gable's timbers across the whole face.
func (p *house) gable(c *detail.Context, g *detail.Grid, s spot) {
	g.Fill(detail.Plaster)
	mid := s.n * detail.Cubes / 2
	for j := 0; j < detail.Cubes; j++ {
		for i := 0; i < detail.Cubes; i++ {
			d := s.a*detail.Cubes + i - mid
			if d < 0 {
				d = -d - 1
			}
			if !gableTimber(p.style.gable, d, s.k*detail.Cubes+j) {
				continue
			}
			for depth := 0; depth < 2; depth++ {
				x, y, z := face(s.side, i, j, depth)
				g.Set(x, y, z, detail.Timber)
			}
		}
	}
	setBack(c, g)
}

// gableTimber reports whether a gable's face has timber at the small cube
// d from its middle line and v over the eaves (the tie beam is the first
// block of them). The three kinds: a king post with struts; two queen
// posts under a collar; a king post, a collar and short struts.
func gableTimber(kind, d, v int) bool {
	strut := func(d0, v0, d1, v1 int) bool {
		if v < v0 || v >= v1 {
			return false
		}
		at := d0 + (d1-d0)*(2*(v-v0)+1)/(2*(v1-v0))
		return d == at || d == at+1
	}
	switch kind {
	case 0:
		return d < 2 || strut(26, 8, 1, 36)
	case 1:
		return d >= 13 && d < 16 && v < 35 || v >= 32 && v < 35
	}
	return d < 2 || v >= 40 && v < 43 || strut(22, 8, 1, 30)
}

// joistEvery is how far apart the jetty's joists are, in small cubes; a
// joist is half of it wide.
const joistEvery = 8

// joist fills a block of the jetty: a beam along the top of its face,
// under it the joists' ends with dark gaps between, the joists again on
// its underside with the floor's boards between them; and places the
// bracket under it at a post, and the house's sign.
func (p *house) joist(c *detail.Context, out *detail.Block, s spot) {
	g := &out.Grid
	g.Fill(detail.Timber)
	ax, axis := along(s.side), detail.Sides[s.side].Axis
	gap := func(i int) bool { return fmod(s.a*detail.Cubes+i, joistEvery) >= joistEvery/2 }
	if open(c, s.side) {
		for i := 0; i < detail.Cubes; i++ {
			for j := 0; gap(i) && j < 5; j++ {
				x, y, z := face(s.side, i, j, 1)
				g.Set(x, y, z, detail.TimberDark)
				x, y, z = face(s.side, i, j, 0)
				g.Set(x, y, z, detail.Empty)
			}
		}
	}
	if c.Open(0, -1, 0) {
		for i := 0; i < detail.Cubes; i++ {
			for d := 0; gap(i) && d < detail.Cubes; d++ {
				var q [3]int
				q[ax], q[axis] = i, d
				if g.At(q[0], 1, q[2]) != detail.Empty {
					g.Set(q[0], 1, q[2], detail.Plank)
				}
				g.Set(q[0], 0, q[2], detail.Empty)
			}
		}
	}
	// A bracket under the jetty at each post of the ground storey, but at
	// the corners and over the doorway.
	post := s.a - jetty
	overDoor := s.side == p.doorSide && post >= p.doorA0 && post <= p.doorA1
	if dx, dy, dz := step(s.side, 0, -1, -1); post%4 == 0 && post > 0 && post < s.n-2*jetty-1 && !overDoor && c.Open(0, -1, 0) && !c.Open(dx, dy, dz) {
		put(out, s.side, "house_bracket", 6, -14, -detail.Voxels, 4, false)
	}
	if dx, dy, dz := step(s.side, 0, -1, 1); s.side == p.doorSide && s.a == p.signA && open(c, s.side) && c.Open(dx, dy, dz) {
		if name := tradeSigns[p.h.Name]; name == "" {
			put(out, s.side, signs[p.style.sign], 8, -14, 0, 2, false)
		} else if c.Open(0, -1, 0) {
			// A trade's own sign: its plate is on the ground storey's
			// wall, under the jetty, and its arm reaches out past the
			// jetty over the street, above a keeper's head. Its board
			// hangs 9 voxels into the blocks two under the jetty, which
			// a recipe cannot read (detail.Reach): they are the air
			// before a house's wall, over head height, and
			// TestTheHouseStaysWithinItsDepth holds it in the Keep.
			stand(out, s.side, name, 8, -4, -detail.Voxels, 0)
		}
	}
}

// tradeSigns gives the sign of a house whose trade has one of its own
// (data/pieces/sign_*.json). Every other house hangs the sign its name
// picks from signs.
var tradeSigns = map[string]string{
	"the baker's house":     "sign_bread",
	"the smith's house":     "sign_anvil",
	"the chandler's house":  "sign_candle",
	"the beekeeper's house": "sign_honey",
}

// prop is a thing that stands on the ground before the foot of a house's
// front: a piece whose anchor is at its foot. t is where its anchor is
// along the wall, in voxels of the foot's block, o how far its anchor is
// out from the wall's face, quarter a quarter turn more than facing out
// (a barrel is a voxel deeper than a block, and a block wide), and y how
// high it stands (the cat sleeps on the bench). wide is how many blocks
// along the wall either side of the foot's own it reaches into.
type prop struct {
	name          string
	t, y, o       int
	quarter, wide int
}

// kits gives what stands before a house's front, by the column of the
// foot's block counted from the doorway: -1 is the first column of stone
// on the low side of the door's post, +1 the first on the high side.
// The baker's is the study's: a bench with the cat asleep on it, the
// day's loaves, a barrel and a basket.
var kits = map[string]map[int][]prop{
	"the baker's house": {
		-4: {{"bench", 8, 0, 0, 0, 1}, {"cat_sleeping", 2, 10, 5, 0, 1}},
		+1: {{"crate_loaves", 8, 0, 7, 0, 1}},
		+2: {{"basket", 10, 0, 5, 0, 0}},
		+3: {{"barrel", 8, 0, 8, 1, 1}},
	},
}

// spare is what stands before the houses with no kit of their own: one
// thing a house, picked by its name, by the first column past the door's
// post.
var spare = [...][]prop{
	{{"barrel", 8, 0, 8, 1, 1}},
	{{"log_pile", 8, 0, 0, 0, 1}},
	{{"milk_cans", 8, 0, 4, 0, 1}},
	{{"bucket", 6, 0, 5, 0, 0}, {"broom", 13, 0, 0, 0, 0}},
	{{"basket", 8, 0, 5, 0, 0}},
	nil,
}

// houseProps lists every piece that may stand before a house or hang as
// its trade's sign, for the test that each is in data/pieces.
func houseProps() []string {
	seen := map[string]bool{}
	var out []string
	add := func(ps []prop) {
		for _, q := range ps {
			if !seen[q.name] {
				seen[q.name] = true
				out = append(out, q.name)
			}
		}
	}
	for _, name := range []string{"the baker's house"} {
		for _, col := range []int{-4, 1, 2, 3} {
			add(kits[name][col])
		}
	}
	for _, ps := range spare {
		add(ps)
	}
	for _, name := range []string{"sign_bread", "sign_anvil", "sign_candle", "sign_honey"} {
		out = append(out, name)
	}
	return out
}

// props places what stands on the ground before a block of the front's
// stone foot. Each thing stands in the block before the wall, on ground
// that is there, and nothing is placed where that block or the ones it
// reaches into are not open.
func (p *house) props(c *detail.Context, out *detail.Block, s spot) {
	if s.side != p.doorSide || p.h.Stone {
		return
	}
	col := s.a - p.doorA1 - 1
	if s.a < p.doorA0 {
		col = s.a - p.doorA0
	}
	ps := kits[p.h.Name][col]
	if _, own := kits[p.h.Name]; !own && col == 2 {
		ps = spare[detail.Hash(int(p.style.seed&0xffff), int(p.style.seed>>16), 0, 0x70726f70)>>8%uint32(len(spare))]
	}
	for _, q := range ps {
		ok := true
		for d := -q.wide; d <= q.wide; d++ {
			dx, _, dz := step(s.side, d, 0, 1)
			ok = ok && c.Open(dx, 0, dz) && c.Open(dx, 1, dz) && !c.Open(dx, -1, dz)
		}
		if ok {
			stand(out, s.side, q.name, q.t, q.y, q.o, q.quarter)
		}
	}
}

// stand places a piece whose anchor is not at its corner (the pieces of
// data/pieces that are not the house's own) before a wall that faces
// side, facing out from it: its anchor at t along the wall, y up, and o
// voxels out from the block's face (below 0 is back under a jetty), all
// in voxels of the block; quarter turns it a quarter more.
func stand(out *detail.Block, side int, piece string, t, y, o, quarter int) {
	s := &detail.Sides[side]
	var v [3]int
	v[along(side)] = t
	v[1] = y
	v[s.Axis] = -1 - o
	if s.Normal[s.Axis] > 0 {
		v[s.Axis] = detail.Voxels + o
	}
	out.Place(piece, v[0], v[1], v[2], (turns[side].turn+quarter)%4, false)
}

// masonry is how a wall of small stones is laid.
type masonry struct {
	body  detail.Material
	tones [4]detail.Material
	// course is a course's height, and a stone is least to least+spread-1
	// long, in small cubes.
	course, least, spread int
	// sunk sets one stone in so many back a small cube; 0 sets none.
	sunk uint32
	// joints says the joints are set back, and not flush mortar.
	joints bool
}

var (
	footStones    = masonry{detail.StoneDark, [4]detail.Material{detail.StoneDark, detail.StoneDark, detail.Stone, stoneDarkWarm}, 4, 5, 4, 4, true}
	chimneyStones = masonry{detail.Stone, [4]detail.Material{detail.Stone, detail.Stone, stoneWarm, stoneCool}, 4, 9, 5, 0, false}
)

// lay fills g as a block of small stones laid by m, on the given sides
// where they can be seen: each course's stones have a length of their
// own, each stone a colour, some are set back.
func lay(c *detail.Context, g *detail.Grid, m *masonry, sides []int) {
	g.Fill(m.body)
	at := [3]int{c.X * detail.Cubes, c.Y * detail.Cubes, c.Z * detail.Cubes}
	for _, side := range sides {
		if !open(c, side) {
			continue
		}
		ax := along(side)
		for b := 0; b < detail.Cubes; b++ {
			y := at[1] + b
			k := fdiv(y, m.course)
			hk := detail.Hash(k, ax, 1, 0x6c6179)
			long, shift := m.least+int(hk%uint32(m.spread)), int(hk>>8%16)
			for a := 0; a < detail.Cubes; a++ {
				h := at[ax] + a + shift
				x0, y0, z0 := face(side, a, b, 0)
				x1, y1, z1 := face(side, a, b, 1)
				if fmod(y, m.course) == 0 || fmod(h, long) == 0 {
					if m.joints {
						g.Set(x1, y1, z1, detail.Mortar)
						g.Set(x0, y0, z0, detail.Empty)
					} else {
						g.Set(x0, y0, z0, detail.Mortar)
					}
					continue
				}
				hs := detail.Hash(k, fdiv(h, long), ax, 0x6c617a)
				tone := m.tones[hs&3]
				if m.sunk != 0 && hs>>8%m.sunk == 0 {
					g.Set(x1, y1, z1, tone)
					g.Set(x0, y0, z0, detail.Empty)
				} else {
					g.Set(x0, y0, z0, tone)
				}
			}
		}
	}
}

// chimney fills a block of the chimney's stack, and places its cap and
// pots on the top and, on a house with ivy, ivy up its foot.
func (p *house) chimney(c *detail.Context, out *detail.Block, s spot) {
	lay(c, &out.Grid, &chimneyStones, walls[:])
	if s.k == p.ridge+2 && c.X-p.ox == p.cx && c.Z-p.oz == p.cz && c.Open(0, 1, 0) && c.Open(1, 1, 0) && c.Open(0, 1, 1) && c.Open(1, 1, 1) {
		out.Place("house_chimney_cap", -2, detail.Voxels, -2, 0, false)
	}
	if !p.style.ivy {
		return
	}
	for _, side := range walls {
		h := c.Hash(p.style.seed ^ uint32(0x697679+side))
		// Thick at the foot, thinner up the stack, none over the jetty.
		if !open(c, side) || s.k >= p.h.Storey+2 || int(h%100) >= 60-6*s.k {
			continue
		}
		v := ivies[h>>8&1]
		t := 2 * int(h>>12%uint32((detail.Voxels-v.wide)/2+1))
		y := 2 * int(h>>16%uint32((detail.Voxels-v.tall)/2+1))
		put(out, side, v.name, t, y, 0, v.wide, h>>20&1 == 1)
	}
}

// leaf places the block of a door's leaf that stands beside this block
// of the wall: the doorway is the next column along the wall, and the
// leaf stands open before it, at the doorway's edge, at a right angle to
// the wall. The doorway itself is left as it is: open. The lowest block
// also places the half of the step before its column.
func (p *house) leaf(c *detail.Context, out *detail.Block, s spot) {
	dx, _, dz := step(s.side, s.door, 0, 0)
	fx, _, fz := step(s.side, s.door, 0, 1)
	if !c.Open(dx, 0, dz) || !c.Open(fx, 0, fz) {
		return
	}
	t, stepAt := detail.Voxels, detail.Voxels
	if s.door < 0 {
		t, stepAt = -2, -detail.Voxels
	}
	name := "house_door_b"
	if s.k == 0 || s.k == 3 {
		name = "house_door_a"
	}
	put(out, s.side, name, t, 0, 0, 2, false)
	if s.k == 0 && !c.Open(fx, -1, fz) {
		put(out, s.side, "house_doorstep", stepAt, 0, 0, detail.Voxels, false)
	}
}

// style is what a house's name picks for it.
type style struct {
	shutter     int  // the colour of its shutters: an index into shutters
	lowShutters bool // the ground storey's windows have shutters too
	brace       int  // the braces of its upper storey: a cross, one, or two to the middle
	gable       int  // the timbers of its gables
	box         int  // the flowers it likes
	boxes       int  // how many of its windows in eight have a box of them
	sign        int  // its sign: an index into signs
	signRight   bool // the sign hangs east or south of the door
	ivy         bool // ivy climbs its chimney
	seed        uint32
}

// styleOf gives the style of the house of a name. No two houses of the
// Keep's plan have the same (TestNoTwoHousesMatch).
func styleOf(name string) style {
	f := fnv.New32a()
	f.Write([]byte(name))
	seed := f.Sum32()
	pick := func(salt uint32, n int) int {
		return int(detail.Hash(int(seed&0xffff), int(seed>>16), 0, salt) >> 8 % uint32(n))
	}
	return style{
		shutter:     pick(1, len(shutters)),
		lowShutters: pick(2, 4) != 0,
		brace:       pick(3, 3),
		gable:       pick(4, 3),
		box:         pick(5, len(boxes)),
		boxes:       3 + pick(6, 4),
		sign:        pick(7, len(signs)),
		signRight:   pick(8, 2) == 1,
		ivy:         pick(9, 2) == 1,
		seed:        seed,
	}
}

func iabs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}
