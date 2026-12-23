package dress

import (
	"github.com/TysonLabs/emberkeep/internal/detail"
	"github.com/TysonLabs/emberkeep/internal/dungeon"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// halls dresses the rooms people fight in: a dungeon's (the cellar, the
// glasshouse, the hollow and the garden, #324) and the training grounds,
// which are the Sparring arena too. docs/detail-halls.md says how each
// looks and why.
//
// One rule stands over all others: the floor belongs to the fight. An
// enemy's warning lies 4.5 cm over the floor, so a dungeon's floor is
// flush and quiet and carries no piece, and the grounds' floor, which
// hits carve, is not dressed at all. The low part of a wall is calm,
// since bodies are read against it: what tells the room's story hangs
// from 2.5 blocks up. A piece on a wall is thin, for the camera is often
// at one, and none looks like a thing that can be used (a chest, a
// lantern, a glowing mushroom, a pane of glass): those are the server's.
//
// Only what the inside of a room shows is dressed. Everything else in the
// box is kept as it is drawn today (Plain), so no other recipe's tuft or
// pebble gets into a fight.
type halls struct {
	look   string
	lo, hi [3]int
	foot   int // the height feet stand at
	rooms  []hallsRoom
	owns   map[world.BlockID]bool
}

// hallsRoom is the inside of a room's walls: [x0, x1) by [z0, z1).
type hallsRoom struct{ x0, x1, z0, z1 int }

// hallsGrounds is the look of the training grounds; the other looks are
// the dungeons' own (dungeon.Cellar and the others).
const hallsGrounds = "grounds"

// The shape of the training grounds, as internal/server/grounds.go has
// it; TestTheHallsKnowTheGrounds holds the two equal.
const (
	hallsMid        = 96 // the middle, on both axes
	hallsGroundFoot = 8
	hallsInner      = 18 // the wall stands farther out than this
	hallsOuter      = 20
	hallsGroundTall = 4
)

func init() {
	detail.RegisterRealm("halls_dungeon", detail.RealmDungeon, func(w *world.World) []detail.Place {
		if h := hallsRead(w); h != nil {
			return []detail.Place{h}
		}
		return nil
	})
	detail.RegisterRealm("halls_grounds", detail.RealmGrounds, func(*world.World) []detail.Place {
		return []detail.Place{hallsOfGrounds()}
	})
}

func hallsOfGrounds() *halls {
	return &halls{
		look: hallsGrounds,
		foot: hallsGroundFoot,
		lo:   [3]int{hallsMid - hallsOuter, 0, hallsMid - hallsOuter}, // with the rock under the floor, which Plain keeps plain
		hi:   [3]int{hallsMid + hallsOuter + 1, hallsGroundFoot + hallsGroundTall, hallsMid + hallsOuter + 1},
		owns: map[world.BlockID]bool{world.Brick: true},
	}
}

// hallsRead finds a run's rooms in its blocks, or gives nil for a world
// that has none. The game is not told the layout, so it is read from
// blocks that stay as they are for the whole run: along the rooms' middle
// line, six blocks over the floor, only the walls across the way stand
// (that is over every doorway, and no root or beam reaches the middle).
func hallsRead(w *world.World) *halls {
	const f, mid = dungeon.Floor, dungeon.MidX
	var walls []int
	for z := dungeon.NearZ - 1; z < world.WorldSizeZ && w.At(mid, f-1, z) != world.Air; z++ {
		if w.At(mid, f+5, z) != world.Air {
			walls = append(walls, z)
		}
	}
	if len(walls) < 2 {
		return nil
	}
	h := &halls{foot: f, look: dungeon.Garden}
	reach := 0
	for i := 0; i+1 < len(walls); i++ {
		x := mid
		for x > mid-64 && w.At(x-1, f, walls[i]+1) == world.Air {
			x--
		}
		h.rooms = append(h.rooms, hallsRoom{x, 2*mid - x, walls[i] + 1, walls[i+1]})
		reach = max(reach, mid-x)
	}
	z := dungeon.NearZ
	switch {
	case w.At(mid, f+dungeon.WallTall, z) == world.Dirt:
		h.look = dungeon.Hollow
	case w.At(mid, f-1, z) == world.Planks:
		h.look = dungeon.Glasshouse
	case w.At(mid, f+dungeon.WallTall, z) == world.Log:
		h.look = dungeon.Cellar
	}
	// The box goes down to the world's bottom: the rock under the floor is
	// seen by nobody, and Plain keeps the stone recipe's joints off it.
	h.lo = [3]int{mid - reach - 1, 0, walls[0]}
	h.hi = [3]int{mid + reach + 1, f + dungeon.WallTall + 1, walls[len(walls)-1] + 1}
	h.owns = map[world.BlockID]bool{}
	for _, b := range []world.BlockID{world.Stone, world.Dirt, world.Grass, world.Sand, world.Planks, world.Brick, world.Log, world.Leaves} {
		h.owns[b] = true
	}
	return h
}

func (h *halls) Name() string            { return "halls_" + h.look }
func (h *halls) Bounds() (lo, hi [3]int) { return h.lo, h.hi }

// PlainWhenCoarse: every joint and board here is one small cube wide, and
// at 12 cm the tile shows more.
func (h *halls) PlainWhenCoarse() bool { return true }

// Plain keeps everything in the box as today that the halls do not
// dress: the grounds' floor above all.
func (h *halls) Plain(c *detail.Context) bool { return !h.Claims(c) }

func (h *halls) Claims(c *detail.Context) bool {
	if !h.owns[c.Block] {
		return false
	}
	for i := range detail.Sides {
		if h.shows(c, i) {
			return true
		}
	}
	return false
}

// inside gives the room whose air a block is in, or -1.
func (h *halls) inside(x, y, z int) int {
	if y < h.foot || y >= h.foot+dungeon.WallTall {
		return -1
	}
	for i, r := range h.rooms {
		if x >= r.x0 && x < r.x1 && z >= r.z0 && z < r.z1 {
			return i
		}
	}
	return -1
}

// between reports whether z is a wall between two rooms, which has a
// doorway.
func (h *halls) between(z int) bool {
	for _, r := range h.rooms[:max(len(h.rooms)-1, 0)] {
		if z == r.z1 {
			return true
		}
	}
	return false
}

// doorway reports whether a block is in a doorway, open or shut.
func (h *halls) doorway(x, y, z int) bool {
	return x >= dungeon.MidX-1 && x <= dungeon.MidX+1 && y >= h.foot && y < h.foot+dungeon.DoorTall && h.between(z)
}

// shows reports whether a side of a block is seen from inside a room.
func (h *halls) shows(c *detail.Context, side int) bool {
	if !open(c, side) {
		return false
	}
	n := &detail.Sides[side].Normal
	if h.look == hallsGrounds {
		if n[1] != 0 {
			return n[1] > 0 && c.Y >= h.foot
		}
		dx, dz := c.X+n[0]-hallsMid, c.Z+n[2]-hallsMid
		return c.Y >= h.foot && dx*dx+dz*dz <= hallsInner*hallsInner
	}
	x, y, z := c.X+n[0], c.Y+n[1], c.Z+n[2]
	return h.inside(x, y, z) >= 0 || h.doorway(x, y, z)
}

// The colours. Those of a wall or a floor have the mean of the block's
// own tile, so a room does not change colour where detail ends. None is
// near the orange of a warning or the gold of a friend's shape
// (TestNoWarningColourInTheHalls).
func hallsDef(name string, r, g, b uint8, grain detail.Grain) detail.Material {
	return detail.Define(detail.MaterialDef{Name: "halls." + name, RGB: [3]uint8{r, g, b}, Grain: grain})
}

// hallsWood is a wood in its three directions: along x, y and z.
func hallsWood(name string, r, g, b uint8, strength int) [3]detail.Material {
	return [3]detail.Material{
		hallsDef(name+"_east", r, g, b, detail.Streaks(0, strength)),
		hallsDef(name+"_up", r, g, b, detail.Streaks(1, strength)),
		hallsDef(name+"_south", r, g, b, detail.Streaks(2, strength)),
	}
}

var (
	hallsStone = [3]detail.Material{hallsDef("stone_a", 122, 121, 125, detail.Speckle(16)), hallsDef("stone_b", 135, 131, 129, detail.Speckle(16)), hallsDef("stone_c", 109, 111, 118, detail.Speckle(16))}
	hallsJoint = hallsDef("joint", 80, 80, 86, detail.Speckle(10))
	hallsDamp  = [3]detail.Material{hallsDef("damp_a", 98, 112, 94, detail.Speckle(18)), hallsDef("damp_b", 110, 121, 101, detail.Speckle(18)), hallsDef("damp_c", 88, 103, 87, detail.Speckle(18))}
	hallsMoss  = hallsDef("moss", 84, 112, 62, detail.Speckle(20))

	hallsAshlar      = [3]detail.Material{hallsDef("ashlar_a", 129, 125, 124, detail.Speckle(14)), hallsDef("ashlar_b", 141, 135, 129, detail.Speckle(14)), hallsDef("ashlar_c", 117, 115, 119, detail.Speckle(14))}
	hallsAshlarJoint = hallsDef("ashlar_joint", 92, 89, 92, detail.Speckle(10))
	hallsCoping      = hallsDef("coping", 158, 153, 144, detail.Speckle(14))

	hallsBark     = [2][3]detail.Material{hallsWood("bark_a", 98, 71, 42, 24), hallsWood("bark_b", 114, 84, 52, 24)}
	hallsBarkDeep = hallsDef("bark_deep", 62, 43, 25, 0)

	hallsBoard    = [2][3]detail.Material{hallsWood("board_a", 152, 112, 66, 20), hallsWood("board_b", 164, 124, 76, 20)}
	hallsBoardGap = hallsDef("board_gap", 104, 74, 42, 0)

	hallsEarth     = [2]detail.Material{hallsDef("earth_a", 107, 76, 49, detail.Speckle(20)), hallsDef("earth_b", 117, 85, 56, detail.Speckle(20))}
	hallsEarthDeep = hallsDef("earth_deep", 86, 60, 40, detail.Speckle(12))
	hallsPebble    = hallsDef("pebble", 124, 100, 76, detail.Speckle(10))

	hallsLeaf     = [3]detail.Material{hallsDef("leaf_a", 38, 98, 32, detail.Speckle(30)), hallsDef("leaf_b", 54, 116, 40, detail.Speckle(30)), hallsDef("leaf_c", 30, 82, 28, detail.Speckle(30))}
	hallsLeafDeep = hallsDef("leaf_deep", 20, 56, 20, detail.Speckle(14))

	// The floors. The tones of one floor lie within 15 of each other.
	hallsTurf    = [2]detail.Material{hallsDef("turf_a", 71, 128, 43, detail.Speckle(14)), hallsDef("turf_b", 79, 136, 49, detail.Speckle(14))}
	hallsMud     = [2]detail.Material{hallsDef("mud_a", 109, 78, 50, detail.Speckle(12)), hallsDef("mud_b", 101, 72, 46, detail.Speckle(12))}
	hallsFlag    = [3]detail.Material{hallsDef("flag_a", 118, 118, 122, detail.Speckle(10)), hallsDef("flag_b", 126, 125, 127, detail.Speckle(10)), hallsDef("flag_c", 112, 112, 118, detail.Speckle(10))}
	hallsFlagGap = hallsDef("flag_gap", 98, 98, 102, detail.Speckle(8))
	hallsPath    = [2]detail.Material{hallsDef("path_a", 204, 185, 126, detail.Speckle(10)), hallsDef("path_b", 194, 175, 118, detail.Speckle(10))}

	hallsStrap = hallsDef("strap", 62, 60, 64, detail.Speckle(8))
)

// The salts of the halls' hashes, one for each choice.
const (
	hallsSaltRow = iota + 0x68616c00
	hallsSaltTone
	hallsSaltTide
	hallsSaltMoss
	hallsSaltBark
	hallsSaltFurrow
	hallsSaltBoard
	hallsSaltEarth
	hallsSaltPebble
	hallsSaltHedge
	hallsSaltEdge
	hallsSaltFloor
	hallsSaltPlank
	hallsSaltHang
	hallsSaltPond
	hallsSaltBloom
	hallsSaltBox
	hallsSaltRoot
)

// hallsFill gives what shows in the gaps of a block: its shadow.
func hallsFill(b world.BlockID) detail.Material {
	switch b {
	case world.Log:
		return hallsBarkDeep
	case world.Planks:
		return hallsBoardGap
	case world.Dirt:
		return hallsEarthDeep
	case world.Leaves:
		return hallsLeafDeep
	case world.Grass:
		return hallsMud[0]
	case world.Sand:
		return hallsPath[1]
	}
	return hallsJoint
}

func (h *halls) Dress(c *detail.Context, out *detail.Block) {
	const last = detail.Cubes - 1
	g := &out.Grid
	fill := hallsFill(c.Block)
	if h.look == hallsGrounds {
		fill = hallsAshlarJoint
	}
	g.Fill(fill)
	var seen [6]bool
	for i := range seen {
		seen[i] = h.shows(c, i)
	}
	x0, y0, z0 := c.X*detail.Cubes, (c.Y-h.foot)*detail.Cubes, c.Z*detail.Cubes
	if c.Y == h.foot-1 {
		for z := range detail.Cubes {
			for x := range detail.Cubes {
				g.Set(x, last, z, h.floor(c, x, z))
			}
		}
		return
	}
	// The top of a hedge or a wall under the open sky: a camera behind a
	// tall jump sees it. One plain tone.
	if !seen[2] && c.Open(0, 1, 0) {
		for z := range detail.Cubes {
			for x := range detail.Cubes {
				g.Set(x, last, z, hallsTop(c.Block))
			}
		}
	}
	// Level faces first, walls over them: an edge belongs to the wall.
	for _, side := range [6]int{2, 3, 0, 1, 4, 5} {
		if !seen[side] {
			continue
		}
		flat := side == 2 || side == 3
		for b := range detail.Cubes {
			for a := range detail.Cubes {
				x, y, z := face(side, a, b, 0)
				s := hallsSpot{side: side, u: x0 + x, v: y0 + y, edge: hallsEdge(seen, x, z)}
				if side < 2 {
					s.u = z0 + z
				}
				if flat {
					s.v = z0 + z
				}
				m := h.wall(c, s)
				if m == detail.Empty && y0+y == 0 {
					// The foot of a wall has no gap: the plain block under
					// it would show through as a light line.
					m = fill
				}
				g.Set(x, y, z, m)
			}
		}
	}
	h.pieces(c, out, &seen)
}

// hallsEdge reports whether a cube is on two of the walls' sides that
// show: a standing edge of the block.
func hallsEdge(seen [6]bool, x, z int) bool {
	const last = detail.Cubes - 1
	return (seen[0] && x == last || seen[1] && x == 0) && (seen[4] && z == last || seen[5] && z == 0)
}

// hallsTop gives the plain tone of a wall's top that no room shows.
func hallsTop(b world.BlockID) detail.Material {
	switch b {
	case world.Leaves:
		return hallsLeaf[0]
	case world.Log:
		return hallsBark[0][0]
	case world.Planks:
		return hallsBoard[0][0]
	case world.Dirt:
		return hallsEarth[0]
	case world.Brick:
		return hallsCoping
	}
	return hallsStone[0]
}

// hallsSpot is one small cube of a wall, on the world's grid: u along the
// wall (east, or south), v up from the floor (south for a level face).
type hallsSpot struct {
	side, u, v int
	edge       bool
}

// hallsCourse lays stones long by high small cubes in rows that each
// start where they like, and gives the stone's tone or that a cube is a
// joint.
func hallsCourse(u, v, long, high, salt int) (joint bool, tone int) {
	row := fdiv(v, high)
	at := u + int(detail.Hash(0, row, salt, hallsSaltRow)%uint32(long))
	joint = fmod(v, high) == high-1 || fmod(at, long) == long-1
	switch detail.Hash(fdiv(at, long), row, salt, hallsSaltTone) % 5 {
	case 0:
		tone = 1
	case 1:
		tone = 2
	}
	return joint, tone
}

// wall gives one small cube of a wall, a beam or a shut door, or Empty
// for a gap one cube deep.
func (h *halls) wall(c *detail.Context, s hallsSpot) detail.Material {
	if h.look == hallsGrounds {
		return h.ashlar(s)
	}
	if h.doorway(c.X, c.Y, c.Z) {
		return hallsDoor(s)
	}
	if m, ok := h.frame(c, s); ok {
		return m
	}
	b := c.Block
	if b == world.Leaves && h.look != dungeon.Garden {
		b = hallsVineEdge(c, s)
	}
	switch b {
	case world.Log:
		return h.log(c, s)
	case world.Planks:
		return hallsLapped(s)
	case world.Dirt:
		return hallsPacked(s)
	case world.Leaves:
		return hallsHedge(s)
	}
	return h.rubble(c.Block, s)
}

// ashlar is the grounds' wall: long cut stones, a plinth of one tone for
// bodies to be read against, and a pale coping with a shadow under it.
func (h *halls) ashlar(s hallsSpot) detail.Material {
	const top = hallsGroundTall * detail.Cubes
	if s.side == 2 || s.v >= top-4 {
		if s.side != 2 && fmod(s.u, 24) == 0 {
			return detail.Empty
		}
		return hallsCoping
	}
	if s.v < 7 {
		return hallsAshlar[2]
	}
	joint, tone := hallsCourse(s.u, s.v, 24, 8, 1)
	if joint || s.v == top-5 {
		return detail.Empty
	}
	return hallsAshlar[tone]
}

// rubble is a dungeon's stone and brick. In the cellar a line of green
// runs round every wall: as high as the flood once stood.
func (h *halls) rubble(b world.BlockID, s hallsSpot) detail.Material {
	if s.side == 2 || s.side == 3 {
		return hallsStone[0]
	}
	long := 14
	if b == world.Brick {
		long = 16
	}
	joint, tone := hallsCourse(s.u, s.v, long, 8, 2)
	if joint {
		return detail.Empty
	}
	if h.look == dungeon.Cellar {
		part := detail.Hash(fdiv(s.u, 6), 0, s.side, hallsSaltTide)
		tide := 12 + int(part%3)
		switch {
		case s.v == tide && part>>4%3 != 0:
			return hallsMoss
		case s.v < tide:
			return hallsDamp[tone]
		}
	}
	return hallsStone[tone]
}

// log is a standing post or root, furrowed and with its edges taken off,
// or a beam laid along x.
func (h *halls) log(c *detail.Context, s hallsSpot) detail.Material {
	if s.side == 2 || s.side == 3 || c.Y >= h.foot+dungeon.WallTall || h.inside(c.X, c.Y, c.Z) >= 0 {
		k := int(detail.Hash(0, s.v, s.side, hallsSaltFurrow) % 23)
		if fmod(s.v, detail.Cubes) == 3 && detail.Hash(fdiv(s.u+k, 23), s.v, s.side, hallsSaltFurrow)%3 != 0 {
			return detail.Empty
		}
		return hallsBark[detail.Hash(fdiv(s.u, 32), fdiv(s.v, 4), 0, hallsSaltBark)%3/2][0]
	}
	if s.edge {
		return detail.Empty
	}
	if m := fmod(s.u, detail.Cubes); m == 2 || m == 5 {
		k := int(detail.Hash(s.u, 0, 0, hallsSaltFurrow) % 19)
		if detail.Hash(s.u, fdiv(s.v+k, 19), s.side, hallsSaltFurrow)%4 != 0 {
			return detail.Empty
		}
	}
	return hallsBark[detail.Hash(fdiv(s.u, 3), fdiv(s.v, 16), s.side, hallsSaltBark)%3/2][1]
}

// hallsLapped is a wall of boards laid one over the next: each casts a
// line of shadow on the one under it.
func hallsLapped(s hallsSpot) detail.Material {
	if fmod(s.v, 4) == 3 {
		return detail.Empty
	}
	row := fdiv(s.v, 4)
	k := int(detail.Hash(0, row, 0, hallsSaltBoard) % 32)
	return hallsBoard[detail.Hash(fdiv(s.u+k, 32), row, 1, hallsSaltBoard)%3/2][along(s.side)]
}

// hallsPacked is the hollow's earth: broad plates, a crack here and
// there, and a pebble.
func hallsPacked(s hallsSpot) detail.Material {
	if p := detail.Hash(fdiv(s.u, 4), fdiv(s.v, 4), s.side, hallsSaltPebble); p%37 == 0 && fmod(s.u, 4) < 2+int(p>>8&1) && fmod(s.v, 4) < 2 {
		return hallsPebble
	}
	row := fdiv(s.v, 4)
	if detail.Hash(fdiv(s.u+4*(row&1), 16), row, s.side, hallsSaltEarth)%7 == 0 && fmod(s.v, 4) == 0 {
		return detail.Empty
	}
	return hallsEarth[detail.Hash(fdiv(s.u, 16), fdiv(s.v, 8), s.side, hallsSaltEarth+1)%3/2]
}

// hallsHedge is leaves: small plates in clumps of three greens, with a
// dark gap a hand wide between them here and there.
func hallsHedge(s hallsSpot) detail.Material {
	row := fdiv(s.v, 3)
	k := int(detail.Hash(0, row, s.side, hallsSaltHedge) % 5)
	if fmod(s.v, 3) != 2 && detail.Hash(fdiv(s.u+k, 5), row, s.side, hallsSaltHedge)%9 == 0 && fmod(s.u+k, 5) < 3 {
		return detail.Empty
	}
	clump := fdiv(s.v, 6)
	k = int(detail.Hash(1, clump, s.side, hallsSaltHedge) % 8)
	return hallsLeaf[[4]int{0, 0, 1, 2}[detail.Hash(fdiv(s.u+k, 8), clump, s.side, hallsSaltHedge+1)%4]]
}

// hallsVineEdge gives the block whose look a cube of wall leaves takes:
// where leaves meet boards or stone they end raggedly, as a vine does,
// and not in half-metre squares.
func hallsVineEdge(c *detail.Context, s hallsSpot) world.BlockID {
	if s.side == 2 || s.side == 3 {
		return c.Block
	}
	a, b := fmod(s.u, detail.Cubes), fmod(s.v, detail.Cubes)
	for i, e := range [4][3]int{{1, 0, 7 - a}, {-1, 0, a}, {0, 1, 7 - b}, {0, -1, b}} {
		run := s.v
		if e[1] != 0 {
			run = s.u
		}
		dx, dy, dz := step(s.side, e[0], e[1], 0)
		nb := c.At(dx, dy, dz)
		if nb != world.Planks && nb != world.Stone && nb != world.Brick {
			continue
		}
		if e[2] < int(detail.Hash(fdiv(run, 2), c.X*8+c.Z+i, c.Y, hallsSaltEdge)%4) {
			return nb
		}
	}
	return c.Block
}

// hallsDoor is a shut doorway: two leaves of upright boards on two iron
// straps, with a ring on each. When the server opens it its blocks are
// air, and the leaves are gone with them.
func hallsDoor(s hallsSpot) detail.Material {
	d := s.u - (dungeon.MidX-1)*detail.Cubes
	if s.side < 2 || s.side == 2 || s.side == 3 {
		return hallsBoard[0][1]
	}
	switch {
	case d == 11 || d == 12:
		return detail.Empty
	case s.v == 6 || s.v == 7 || s.v == 24 || s.v == 25:
		return hallsStrap
	case (d == 9 || d == 14) && s.v >= 14 && s.v < 17:
		return hallsStrap
	case d%4 == 3 && d < 11 || d%4 == 0 && d > 12:
		return detail.Empty
	}
	return hallsBoard[detail.Hash(d/4, 0, 0, hallsSaltBoard)%2][1]
}

// frame is the timber round a doorway: two posts and a lintel, half a
// block wide, so a child sees from the far end where the way on is.
func (h *halls) frame(c *detail.Context, s hallsSpot) (detail.Material, bool) {
	if !h.between(c.Z) || s.side == 2 {
		return detail.Empty, false
	}
	const left, right = (dungeon.MidX - 1) * detail.Cubes, (dungeon.MidX + 2) * detail.Cubes
	const top = dungeon.DoorTall * detail.Cubes
	if s.side < 4 { // the sides of an open doorway
		if s.side < 2 {
			return hallsBark[0][1], true
		}
		return hallsBark[0][0], true
	}
	switch {
	case s.v >= top+4 || s.u < left-4 || s.u >= right+4:
		return detail.Empty, false
	case s.v >= top:
		if s.v == top+3 {
			return hallsBark[1][0], true
		}
		return hallsBark[0][0], true
	case s.u == left-4 || s.u == right+3:
		return hallsBark[1][1], true
	}
	return hallsBark[0][1], true
}

// floor gives one small cube of a dungeon's floor, at x and z in the
// block. It has colour only: no gap, no rise.
func (h *halls) floor(c *detail.Context, x, z int) detail.Material {
	kind := c.Block
	wx, wz := c.X*detail.Cubes+x, c.Z*detail.Cubes+z
	// Where soil or stone meets turf, and stone soil, the harder gives
	// way by up to two cubes, in steps of four: no checkerboard of
	// half-metre squares, and no noise under a warning either.
	if kind == world.Dirt || kind == world.Sand || kind == world.Stone {
		for _, e := range [4][4]int{{1, 0, 7 - x, wz}, {-1, 0, x, wz}, {0, 1, 7 - z, wx}, {0, -1, z, wx}} {
			nb := c.At(e[0], 0, e[1])
			if nb != world.Grass && (c.Block != world.Stone || nb != world.Dirt) {
				continue
			}
			if c.Open(e[0], 1, e[1]) && e[2] < int(detail.Hash(fdiv(e[3], 4), c.X*4+e[0], c.Z*4+e[1], hallsSaltEdge)%3) {
				kind = nb
			}
		}
	}
	switch kind {
	case world.Stone:
		joint, tone := hallsCourse(wx, wz, 14, 10, 3)
		if joint {
			return hallsFlagGap
		}
		return hallsFlag[tone]
	case world.Dirt:
		return hallsMud[detail.Hash(fdiv(wx, 8), 0, fdiv(wz, 8), hallsSaltFloor)%3/2]
	case world.Grass:
		return hallsTurf[detail.Hash(fdiv(wx, 8), 1, fdiv(wz, 8), hallsSaltFloor)%3/2]
	case world.Sand:
		return hallsPath[detail.Hash(fdiv(wx, 8), 2, fdiv(wz, 4), hallsSaltFloor)%4/3]
	case world.Planks:
		// The boards run towards the door.
		board := fdiv(wx, 8)
		k := detail.Hash(board, 0, 0, hallsSaltPlank)
		if fmod(wx, 8) == 7 || fmod(wz+int(k%40), 40) == 0 {
			return hallsBoardGap
		}
		return hallsBoard[k>>8%2][2]
	}
	return detail.BaseOf(kind)
}
