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
// cannot. A timber house is one trade's (house_folk.go): its plaster has a
// wash, its braces are cut to the trade's figure, its shutters are dyed,
// its badge is on the gable and on the sign, and its work stands round it.
// house_things.go says what stands where, and house_roof.go finishes the
// roof. A ward building of stone (keep.House.Stone) has the plain look of
// the first houses: barred and shuttered windows, a door of two leaves.
//
//   - the stone foot is laid stone by stone, some set back;
//   - the jetty shows its joists' ends, and a bracket under it at each
//     post;
//   - the chimney is laid stone by stone and capped, with two pots;
//   - the doorway stays open.
//
// The house claims only the blocks it does more with, and only while each
// is the block the plan laid there. A block that was changed falls to its
// type's recipe, or to today's drawing.
type house struct {
	h          keep.House
	plan       *keep.Plan // the Keep it stands in
	ox, oy, oz int        // the world's block of the plan's (0, the house's base, 0)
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
	style houseStyle
	// folk is the trade that lives in a timber house: nil for stone.
	folk *houseFolk
	// items are the pieces the house places, by the block of the plan
	// (from the house's base) that places them, and roofItems the same
	// for its roof.
	items, roofItems map[[3]int][]houseItem
	// bare are the columns of the front with no shutter: the door's leaf
	// stands open before them, or the lantern hangs there.
	bare map[int]bool
}

func init() { detail.RegisterPlace("house", houses) }

// houseJetty is how far the upper storey stands out over the ground storey
// (keep.House.spans).
const houseJetty = 1

// houses gives the Place of each house of the Keep's plan.
func houses(s detail.Site) []detail.Place {
	if s.Plan == nil || s.Plan.Yard == nil {
		return nil
	}
	var out []detail.Place
	for _, h := range s.Plan.Yard.Houses {
		if _, hall := fourhallsNames[h.Name]; hall {
			continue // the ward's stone halls are a place of their own
		}
		p := houseNew(h, s)
		out = append(out, p)
		if p.folk != nil {
			out = append(out, houseRoof{p})
		}
	}
	return out
}

func houseNew(h keep.House, s detail.Site) *house {
	p := &house{h: h, plan: s.Plan, ox: s.X, oy: s.Y + h.Base, oz: s.Z, style: houseStyleOf(h.Name)}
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
	p.rx0, p.rz0, p.rx1, p.rz1 = h.Min[0]-houseJetty-1, h.Min[1]-houseJetty-1, h.Max[0]+houseJetty+1, h.Max[1]+houseJetty+1
	p.cx, p.cz = h.Stack()
	p.ridge = h.Walls + ((p.rz1-p.rz0)*3+1)/4
	if !p.alongX {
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
	p.signA = post + houseJetty
	if !h.Stone {
		p.furnish()
	}
	return p
}

func (p *house) Name() string { return "house" }

func (p *house) Bounds() (lo, hi [3]int) {
	return [3]int{p.ox + p.rx0, p.oy - 1, p.oz + p.rz0}, [3]int{p.ox + p.rx1, p.oy + p.ridge + 3, p.oz + p.rz1}
}

func (p *house) Claims(c *detail.Context) bool {
	at := [3]int{c.X - p.ox, c.Y - p.oy, c.Z - p.oz}
	if at[1] < 0 {
		// The floor: only the boards something stands on.
		return c.Block == world.Planks && len(p.items[at]) > 0
	}
	s := p.spot(at[0], at[1], at[2])
	return s.role != houseRoleNone && s.role != houseRoleRoof && s.block == c.Block
}

// role is what a block of a house is for.
type houseRole uint8

const (
	houseRoleNone    houseRole = iota
	houseRoleFoot              // the stone foot of the ground storey's walls
	houseRoleWall              // a block of the wall beside the doorway
	houseRoleWindow            // a lit window of a wall
	houseRoleBrace             // a panel of the upper storey with braces across it
	houseRoleJoist             // the jetty's joists, under the upper storey's overhang
	houseRoleLintel            // the beam over the doorway
	houseRoleGable             // the plaster of a gable's face
	houseRoleVerge             // the roof's end over a gable
	houseRoleChimney           // the chimney's stack
	houseRolePanel             // the plaster of a timber house's wall
	houseRolePost              // a post or a beam of a timber house's frame
	houseRoleRoof              // a timber house's roof (houseRoof dresses it)
)

// houseSpot is one block of a house: what it is for, the block the plan laid
// there, and where it is in its wall.
type houseSpot struct {
	role  houseRole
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
func (p *house) spot(x, y, z int) houseSpot {
	h := &p.h
	if y < 0 {
		return houseSpot{}
	}
	if h.Chimney && x >= p.cx && x < p.cx+2 && z >= p.cz && z < p.cz+2 {
		if y >= p.ridge+3 {
			return houseSpot{}
		}
		side := 5
		if p.alongX {
			side = 1
		}
		return houseSpot{role: houseRoleChimney, block: world.KeepStone, side: side, k: y}
	}
	switch {
	case y < h.Storey:
		if p.in(x, z, 0) {
			side, a, n, corner, edge := p.wall(x, z, 0)
			if p.door(x, z) {
				if y == 4 {
					return houseSpot{role: houseRoleLintel, block: world.Timber, side: p.doorSide, a: a, n: n, k: y}
				}
				return houseSpot{}
			}
			if !edge {
				return houseSpot{}
			}
			if corner {
				return p.post(side, a, n, y)
			}
			s := houseSpot{block: p.panel, side: side, a: a, n: n, k: y}
			post := a%4 == 0
			switch {
			case post || y == h.Storey-1:
				s.block = p.frame
			case y == 0:
				s.block = world.KeepStoneDark
				s.role = houseRoleFoot
			case a%4 == 2 && y >= 2 && y < 4 && !h.BesideDoor(x, z):
				s.block = world.LitWindow
				s.role = houseRoleWindow
			}
			if !h.Stone {
				switch {
				case s.block == world.Timber:
					s.role = houseRolePost
				case s.role == houseRoleNone:
					s.role = houseRolePanel
				}
				return s
			}
			if side == p.doorSide && y < 4 {
				switch a {
				case p.doorA0 - 1:
					s.door = 1
				case p.doorA1 + 1:
					s.door = -1
				}
				if s.door != 0 && s.role == houseRoleNone {
					s.role = houseRoleWall
				}
			}
			return s
		}
		if y == h.Storey-1 {
			if side, a, n, corner, edge := p.wall(x, z, houseJetty); edge && !corner {
				return houseSpot{role: houseRoleJoist, block: world.Timber, side: side, a: a, n: n}
			}
		}
		return houseSpot{}
	case y < h.Walls:
		side, a, n, corner, edge := p.wall(x, z, houseJetty)
		if !edge {
			return houseSpot{}
		}
		if corner || a%4 == 0 || y == h.Walls-1 {
			return p.post(side, a, n, y-h.Storey)
		}
		k := y - h.Storey
		s := houseSpot{block: p.panel, side: side, a: a, n: n, k: k}
		switch {
		case (a/4)%2 == 0:
			if a%4 == 2 && k >= 2 && k < 4 {
				s.block, s.role = world.LitWindow, houseRoleWindow
			}
		case !h.Stone:
			s.role = houseRoleBrace
			if a%4 == k || 4-a%4 == k {
				s.block = world.Timber
			}
		}
		if !h.Stone && s.role == houseRoleNone {
			s.role = houseRolePanel
		}
		return s
	}
	rise := p.rise(x, z)
	if rise <= 0 {
		return houseSpot{}
	}
	top := h.Walls + rise
	if y >= top {
		return houseSpot{}
	}
	if y >= max(top-2, h.Walls) {
		if !h.Stone {
			return houseSpot{role: houseRoleRoof, block: p.roof}
		}
		// The roof. Its ends over the gables are the verges.
		switch {
		case !p.alongX && z == p.rz0:
			return houseSpot{role: houseRoleVerge, block: p.roof, side: 5}
		case !p.alongX && z == p.rz1-1:
			return houseSpot{role: houseRoleVerge, block: p.roof, side: 4}
		case p.alongX && x == p.rx0:
			return houseSpot{role: houseRoleVerge, block: p.roof, side: 1}
		case p.alongX && x == p.rx1-1:
			return houseSpot{role: houseRoleVerge, block: p.roof, side: 0}
		}
		return houseSpot{}
	}
	// Under the roof, over the walls: the gables, plaster over a tie beam.
	if h.Stone || !p.in(x, z, houseJetty) || y == h.Walls && rise > 2 {
		return houseSpot{}
	}
	s := houseSpot{role: houseRoleGable, block: p.panel, k: y - h.Walls}
	switch {
	case !p.alongX && z == h.Min[1]-houseJetty:
		s.side, s.a, s.n = 5, x-(h.Min[0]-houseJetty), h.Max[0]-h.Min[0]+2*houseJetty
	case !p.alongX && z == h.Max[1]+houseJetty-1:
		s.side, s.a, s.n = 4, x-(h.Min[0]-houseJetty), h.Max[0]-h.Min[0]+2*houseJetty
	case p.alongX && x == h.Min[0]-houseJetty:
		s.side, s.a, s.n = 1, z-(h.Min[1]-houseJetty), h.Max[1]-h.Min[1]+2*houseJetty
	case p.alongX && x == h.Max[0]+houseJetty-1:
		s.side, s.a, s.n = 0, z-(h.Min[1]-houseJetty), h.Max[1]-h.Min[1]+2*houseJetty
	default:
		return houseSpot{}
	}
	return s
}

// post is the spot of a post or a beam of the frame. The stone buildings
// leave theirs to the stone's recipe.
func (p *house) post(side, a, n, k int) houseSpot {
	if p.h.Stone {
		return houseSpot{}
	}
	return houseSpot{role: houseRolePost, block: world.Timber, side: side, a: a, n: n, k: k}
}

func (p *house) Dress(c *detail.Context, out *detail.Block) {
	at := [3]int{c.X - p.ox, c.Y - p.oy, c.Z - p.oz}
	g := &out.Grid
	for i := range p.items[at] {
		p.items[at][i].place(out, at)
	}
	if at[1] < 0 {
		planks{}.Dress(c, out)
		return
	}
	s := p.spot(at[0], at[1], at[2])
	switch s.role {
	case houseRoleFoot:
		stones := &houseFootStones
		if p.folk != nil && p.folk.foot != nil {
			stones = p.folk.foot
		}
		houseLay(c, g, stones, []int{s.side})
	case houseRoleWall:
		houseDressAs(c, g)
	case houseRoleWindow:
		stoneWindow(c, g)
		if p.folk == nil {
			p.window(c, out, s)
		}
	case houseRolePanel:
		p.wash(c, g, s)
	case houseRolePost:
		timberDress(c, g)
	case houseRoleBrace:
		p.brace(c, g, s)
	case houseRoleJoist:
		p.joist(c, out, s)
	case houseRoleLintel:
		timberDress(c, g)
		if p.folk == nil && s.a == p.doorA0 && open(c, s.side) && c.Open(0, -1, 0) {
			put(out, s.side, "house_lantern", 14, 0, 0, 4, false)
		}
	case houseRoleGable:
		p.gable(c, g, s)
	case houseRoleVerge:
		rooftileDress(c, g)
		if open(c, s.side) {
			// The barge board: the roof's end, a small cube of dark timber.
			for b := 0; b < detail.Cubes; b++ {
				for a := 0; a < detail.Cubes; a++ {
					x, y, z := face(s.side, a, b, 0)
					g.Set(x, y, z, detail.TimberDark)
				}
			}
		}
	case houseRoleChimney:
		p.chimney(c, out, s)
	}
	if s.door != 0 {
		p.leaf(c, out, s)
	}
}

// houseDressAs dresses a block as its type's recipe does.
func houseDressAs(c *detail.Context, g *detail.Grid) {
	switch c.Block {
	case world.Plaster:
		plasterDress(c, g)
	case world.Timber:
		timberDress(c, g)
	case world.LitWindow:
		stoneWindow(c, g)
	default:
		stoneDress(c, g)
	}
}

var houseShutters = [...]string{"house_shutter_teal", "house_shutter_blue", "house_shutter_green", "house_shutter_red", "house_shutter_ochre"}
var houseBoxes = [...]string{"house_flowerbox_a", "house_flowerbox_b", "house_flowerbox_c"}
var houseSigns = [...]string{"house_sign_a", "house_sign_b", "house_sign_c", "house_sign_d"}

// housePieces lists every piece a stone building may place, for the test
// that each is in data/pieces.
func housePieces() []string {
	out := []string{"house_window_bars", "house_bracket", "house_lantern", "house_door_a", "house_door_b", "house_doorstep", "house_chimney_cap"}
	out = append(out, houseShutters[:]...)
	out = append(out, houseBoxes[:]...)
	return append(out, houseSigns[:]...)
}

// window places a window's pieces: its bars, its shutters and its box of
// flowers. The lower of the window's two blocks places them all.
func (p *house) window(c *detail.Context, out *detail.Block, s houseSpot) {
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
			put(out, s.side, houseShutters[p.style.shutter], t, 2, -2, 10, (d > 0) == turns[s.side].with)
		}
	}
	// A box of flowers under the window, on some.
	h := c.Hash(p.style.seed ^ 0x626f78)
	if dx, dy, dz := step(s.side, 0, -1, 1); int(h%8) < p.style.boxes && c.Open(dx, dy, dz) {
		put(out, s.side, houseBoxes[(int(h>>8%3)+p.style.box)%3], -2, -6, 0, 20, false)
	}
}

// houseJoistEvery is how far apart the jetty's joists are, in small cubes; a
// joist is half of it wide.
const houseJoistEvery = 8

// joist fills a block of the jetty: a beam along the top of its face,
// under it the joists' ends with dark gaps between, the joists again on
// its underside with the floor's boards between them; and places the
// bracket under it at a post, and the house's sign.
func (p *house) joist(c *detail.Context, out *detail.Block, s houseSpot) {
	g := &out.Grid
	g.Fill(detail.Timber)
	ax, axis := along(s.side), detail.Sides[s.side].Axis
	gap := func(i int) bool { return fmod(s.a*detail.Cubes+i, houseJoistEvery) >= houseJoistEvery/2 }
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
	post := s.a - houseJetty
	overDoor := s.side == p.doorSide && post >= p.doorA0 && post <= p.doorA1
	if dx, dy, dz := step(s.side, 0, -1, -1); post%4 == 0 && post > 0 && post < s.n-2*houseJetty-1 && !overDoor && c.Open(0, -1, 0) && !c.Open(dx, dy, dz) {
		put(out, s.side, "house_bracket", 6, -14, -detail.Voxels, 4, false)
	}
	if dx, dy, dz := step(s.side, 0, -1, 1); p.folk == nil && s.side == p.doorSide && s.a == p.signA && open(c, s.side) && c.Open(dx, dy, dz) {
		put(out, s.side, houseSigns[p.style.sign], 8, -14, 0, 2, false)
	}
}

// houseMasonry is how a wall of small stones is laid.
type houseMasonry struct {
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
	houseFootStones    = houseMasonry{detail.StoneDark, [4]detail.Material{detail.StoneDark, detail.StoneDark, detail.Stone, stoneDark.warm}, 4, 5, 4, 4, true}
	houseChimneyStones = houseMasonry{detail.Stone, [4]detail.Material{detail.Stone, detail.Stone, stoneKeep.warm, stoneKeep.cool}, 4, 9, 5, 0, false}
)

// lay fills g as a block of small stones laid by m, on the given sides
// where they can be seen: each course's stones have a length of their
// own, each stone a colour, some are set back.
func houseLay(c *detail.Context, g *detail.Grid, m *houseMasonry, sides []int) {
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
// pots on the top.
func (p *house) chimney(c *detail.Context, out *detail.Block, s houseSpot) {
	houseLay(c, &out.Grid, &houseChimneyStones, walls[:])
	if s.k == p.ridge+2 && c.X-p.ox == p.cx && c.Z-p.oz == p.cz && c.Open(0, 1, 0) && c.Open(1, 1, 0) && c.Open(0, 1, 1) && c.Open(1, 1, 1) {
		out.Place("house_chimney_cap", -2, detail.Voxels, -2, 0, false)
	}
}

// leaf places the block of a door's leaf that stands beside this block
// of the wall: the doorway is the next column along the wall, and the
// leaf stands open before it, at the doorway's edge, at a right angle to
// the wall. The doorway itself is left as it is: open. The lowest block
// also places the half of the step before its column.
func (p *house) leaf(c *detail.Context, out *detail.Block, s houseSpot) {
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

// houseStyle is what a house's name picks for it: the look of the ward
// buildings of stone.
type houseStyle struct {
	shutter     int  // the colour of its shutters: an index into houseShutters
	lowShutters bool // the ground storey's windows have shutters too
	box         int  // the flowers it likes
	boxes       int  // how many of its windows in eight have a box of them
	sign        int  // its sign: an index into houseSigns
	signRight   bool // the sign hangs east or south of the door
	seed        uint32
}

// houseStyleOf gives the style of the house of a name. No two houses of the
// Keep's plan have the same (TestNoTwoHousesMatch).
func houseStyleOf(name string) houseStyle {
	f := fnv.New32a()
	f.Write([]byte(name))
	seed := f.Sum32()
	pick := func(salt uint32, n int) int {
		return int(detail.Hash(int(seed&0xffff), int(seed>>16), 0, salt) >> 8 % uint32(n))
	}
	return houseStyle{
		shutter:     pick(1, len(houseShutters)),
		lowShutters: pick(2, 4) != 0,
		box:         pick(5, len(houseBoxes)),
		boxes:       5 + pick(6, 3), // most of its windows
		sign:        pick(7, len(houseSigns)),
		signRight:   pick(8, 2) == 1,
		seed:        seed,
	}
}
