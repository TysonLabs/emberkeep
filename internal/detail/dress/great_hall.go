package dress

import (
	"github.com/TysonLabs/emberkeep/internal/detail"
	"github.com/TysonLabs/emberkeep/internal/keep"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// great_hall dresses the insides of the Keep: the Great Hall, the gallery
// under the middle ward and its ways in, the rooms of the four towers a
// keeper can climb, and the twelve hidden rooms (docs/great-hall.md).
//
// The giants left in the middle of supper and mean to come back, the
// keepers look after the place, and the mice have moved in: there are
// exactly twenty mouse doors.
//
// Every place is worked out once, when the Set is made, from the Keep's
// plan: a table of the plan's blocks with what each is drawn as and what
// stands on it (greatBuild). Claims is a read of that table and a check
// that the block is still the one the plan laid, so a changed block falls
// back at once. Nothing is changed after the table is made, so workers
// share it.
//
// A place is two detail.Places over one table, because a recipe says for
// all its blocks whether it is drawn at Coarse (detail.PlainWhenCoarse):
// "great_hall" has the pictures that carry from far off (the windows, the
// map on the ceiling, the tapestries, the rugs), and "great_hall_things"
// all that is only worth its quads near by.
func init() {
	detail.RegisterPlace("great_hall", greatPlaces)
}

// greatPlaces makes the places of the Keep's plan. A plan without the
// Great Hall, say, has none of its things.
func greatPlaces(s detail.Site) []detail.Place {
	if s.Plan == nil {
		return nil
	}
	var out []detail.Place
	for _, b := range greatBuilds(s) {
		out = append(out, &greatPlace{b, true}, &greatPlace{b, false})
	}
	return out
}

// greatBuilds makes the table of each place.
func greatBuilds(s detail.Site) []*greatBuild {
	var out []*greatBuild
	for i := range s.Plan.Halls {
		if h := &s.Plan.Halls[i]; h.Furnish == keep.FurnishGreat {
			out = append(out, greatHall(s, h))
		}
	}
	for i := range s.Plan.Corridors {
		if c := &s.Plan.Corridors[i]; c.Cells > 0 {
			out = append(out, greatGallery(s, c))
		} else {
			out = append(out, greatWayIn(s, c))
		}
	}
	for i := range s.Plan.Towers {
		if t := &s.Plan.Towers[i]; t.Stair != 0 {
			out = append(out, greatTower(s, t))
		}
	}
	if s.Plan.Secrets != nil {
		for i := range s.Plan.Secrets.Rooms {
			out = append(out, greatRoom(s, &s.Plan.Secrets.Rooms[i]))
		}
	}
	return out
}

// greatPlace is one half of a place: what is drawn at every level (far),
// or what is plain when Coarse.
type greatPlace struct {
	b   *greatBuild
	far bool
}

func (p *greatPlace) Name() string {
	if p.far {
		return "great_hall"
	}
	return "great_hall_things"
}

func (p *greatPlace) PlainWhenCoarse() bool { return !p.far }

func (p *greatPlace) Bounds() (lo, hi [3]int) {
	b := p.b
	for a, o := range [3]int{b.ox, b.oy, b.oz} {
		lo[a], hi[a] = b.lo[a]+o, b.hi[a]+o
	}
	return lo, hi
}

func (p *greatPlace) Claims(c *detail.Context) bool {
	b := p.b
	at := [3]int{c.X - b.ox, c.Y - b.oy, c.Z - b.oz}
	if it := b.items[at]; it != nil {
		return it.block == c.Block && it.far == p.far
	}
	switch c.Block {
	case world.Ivy, world.Crate, world.Barrel:
		if b.room != nil && !b.room(at[0], at[1], at[2]) {
			return false
		}
	}
	k, ok := b.kinds[c.Block]
	return ok && !p.far && k != nil && (b.in == nil || b.in(at[0], at[1], at[2]))
}

func (p *greatPlace) Dress(c *detail.Context, out *detail.Block) {
	b := p.b
	it := b.items[[3]int{c.X - b.ox, c.Y - b.oy, c.Z - b.oz}]
	if it == nil || it.draw == nil {
		if k := b.kinds[c.Block]; k != nil {
			k(c, &out.Grid)
		} else {
			greatStock(c, out)
		}
	} else {
		it.draw(c, &out.Grid)
	}
	if it == nil {
		return
	}
	for i := range it.pics {
		it.pics[i].paint(c, &out.Grid)
	}
	for _, q := range it.puts {
		out.Place(q.piece, q.at[0], q.at[1], q.at[2], q.turn, q.mirror)
	}
}

// greatStock draws a block as its type's own recipe does, for a block
// that only carries a thing: it must look like the blocks beside it.
func greatStock(c *detail.Context, out *detail.Block) {
	switch c.Block {
	case world.KeepStone, world.KeepStoneDark, world.KeepStonePale:
		stoneDress(c, &out.Grid)
	case world.Planks:
		planks{}.Dress(c, out)
	case world.Timber:
		timber{}.Dress(c, out)
	case world.Slate, world.RoofTile:
		rooftileDress(c, &out.Grid)
	default:
		out.Grid.Fill(detail.BaseOf(c.Block))
	}
}

// greatDraw fills the small cubes of a block.
type greatDraw func(c *detail.Context, g *detail.Grid)

// greatPut is a piece on a block: detail.Block.Place's words.
type greatPut struct {
	piece  string
	at     [3]int
	turn   int
	mirror bool
}

// greatItem is what one block of the plan is drawn as.
type greatItem struct {
	block world.BlockID // what the plan laid there
	far   bool          // drawn at Coarse too
	draw  greatDraw     // nil: as its kind, or as its type's own recipe
	pics  []greatPic
	puts  []greatPut
}

// greatBuild is the table of one place. Positions are the plan's: blocks
// from the Keep's middle at the Crag's top.
type greatBuild struct {
	name       string
	ox, oy, oz int
	lo, hi     [3]int
	// in cuts the box to the place's own shape, for the kinds: a tower's
	// box has corners that are not the tower's.
	in func(x, y, z int) bool
	// room cuts the box to where its ivy, crates and barrels are the
	// place's own. What hangs in the way in to a hidden room is the Keep's
	// outside's, and a pile that stands before it is the Hearthyard's: they
	// must look like those beside them, or they would show where the room
	// is.
	room  func(x, y, z int) bool
	items map[[3]int]*greatItem
	// kinds is how a block without an item of its own is drawn, by type.
	kinds map[world.BlockID]greatDraw
}

func greatNew(s detail.Site, name string, lo, hi [3]int) *greatBuild {
	return &greatBuild{name: name, ox: s.X, oy: s.Y, oz: s.Z, lo: lo, hi: hi, items: map[[3]int]*greatItem{}, kinds: greatKinds()}
}

// at gives the item of a block, making it: t is the type the plan laid
// there. A block outside the box is not drawn, so it is a mistake that
// the tests find (TestGreatHallKnowsItsBlocks).
func (b *greatBuild) at(t world.BlockID, x, y, z int) *greatItem {
	k := [3]int{x, y, z}
	it := b.items[k]
	if it == nil {
		it = &greatItem{block: t}
		b.items[k] = it
	}
	return it
}

// The places of a thing are in the plan's voxels: 16 a block, so voxel
// 16*x+3 is 3 into block x. Each piece is carried by the block it stands
// on, hangs from or leans against; if that block changes, the piece goes
// with it.

// stand stands a piece on the top of a block of type t: its anchor (the
// middle of its foot) at voxel (vx, vz), on the block whose top is at
// height y.
func (b *greatBuild) stand(t world.BlockID, piece string, vx, y, vz, turn int) {
	b.put(t, piece, [3]int{fdiv(vx, detail.Voxels), y - 1, fdiv(vz, detail.Voxels)}, [3]int{vx, y * detail.Voxels, vz}, turn, false)
}

// pile stands a piece up voxels over the top of the block that carries
// it: on another piece.
func (b *greatBuild) pile(t world.BlockID, piece string, vx, y, vz, up, turn int) {
	b.put(t, piece, [3]int{fdiv(vx, detail.Voxels), y - 1, fdiv(vz, detail.Voxels)}, [3]int{vx, y*detail.Voxels + up, vz}, turn, false)
}

// hang hangs a piece under a block of type t whose underside is at height
// y, drop voxels down.
func (b *greatBuild) hang(t world.BlockID, piece string, vx, y, vz, drop, turn int) {
	b.put(t, piece, [3]int{fdiv(vx, detail.Voxels), y, fdiv(vz, detail.Voxels)}, [3]int{vx, y*detail.Voxels - 1 - drop, vz}, turn, false)
}

// greatBacks is how many voxels of a piece are behind its anchor, for
// those made to hang free that hang on a wall here.
var greatBacks = map[string]int{
	"great_hall_ear_muffs": 2, "great_hall_horseshoe_giant": 1, "great_hall_kite": 1, "great_hall_bellows": 4,
}

// lean puts a piece with its back against a wall that faces side: w is
// the wall's block on the axis the side looks along, tv the voxel along
// the wall, vy the voxel up, and o how far out of the wall its back is.
func (b *greatBuild) lean(t world.BlockID, side int, piece string, w, tv, vy, o int) {
	s := &detail.Sides[side]
	var at [3]int
	at[along(side)], at[1] = tv, vy
	o += greatBacks[piece]
	at[s.Axis] = w*detail.Voxels - 1 - o
	if s.Normal[s.Axis] > 0 {
		at[s.Axis] = (w+1)*detail.Voxels + o
	}
	block := [3]int{fdiv(at[0], detail.Voxels), fdiv(vy, detail.Voxels), fdiv(at[2], detail.Voxels)}
	block[s.Axis] = w
	b.put(t, piece, block, at, turns[side].turn, false)
}

// drape lays a piece over the edge of a block whose top is at height y:
// it hangs down the block's side.
func (b *greatBuild) drape(t world.BlockID, side int, piece string, w, tv, y int) {
	s := &detail.Sides[side]
	var at, block [3]int
	at[along(side)], at[1] = tv, y*detail.Voxels
	at[s.Axis] = w * detail.Voxels
	if s.Normal[s.Axis] > 0 {
		at[s.Axis] = (w+1)*detail.Voxels - 1
	}
	block[along(side)], block[1], block[s.Axis] = fdiv(tv, detail.Voxels), y-1, w
	b.put(t, piece, block, at, turns[side].turn, false)
}

func (b *greatBuild) put(t world.BlockID, piece string, block, at [3]int, turn int, mirror bool) {
	it := b.at(t, block[0], block[1], block[2])
	for a := range at {
		at[a] -= block[a] * detail.Voxels
	}
	it.puts = append(it.puts, greatPut{piece, at, (turn%4 + 4) % 4, mirror})
}

// onWall paints a picture on a wall that faces side. w is the wall's
// block on the axis the side looks along, low the lowest block along the
// wall, y the lowest block up; the picture is a.wide/4 blocks wide.
// du and dv move it, in stitches, from that corner. deep is how many
// small cubes it goes in: 2 or more, and it is seen at Coarse too.
func (b *greatBuild) onWall(t world.BlockID, side int, a *greatArt, key *greatKey, w, low, y, du, dv, deep int) {
	n := detail.Cubes / a.unit
	for i := fdiv(du, n); i <= fdiv(du+a.wide-1, n); i++ {
		for j := fdiv(dv, n); j <= fdiv(dv+a.high-1, n); j++ {
			if a.bare(i*n-du, j*n-dv, n) {
				continue
			}
			var p [3]int
			p[along(side)], p[1], p[detail.Sides[side].Axis] = low+i, y+j, w
			it := b.at(t, p[0], p[1], p[2])
			it.far = it.far || deep > 1
			it.pics = append(it.pics, greatPic{a, key, side, i*n - du, j*n - dv, deep})
		}
	}
}

// onFlat paints a picture on the top (up) of a floor or the underside of
// a ceiling, north at its first row. (x, y, z) is the block at its
// north-west corner, and types gives the plan's block at each place, or
// Air where the picture is not drawn.
func (b *greatBuild) onFlat(up bool, a *greatArt, key *greatKey, x, y, z, du, dv, deep int, types func(x, z int) world.BlockID) {
	side, n := 3, detail.Cubes/a.unit
	if up {
		side = 2
	}
	for i := fdiv(du, n); i <= fdiv(du+a.wide-1, n); i++ {
		for j := fdiv(dv, n); j <= fdiv(dv+a.high-1, n); j++ {
			t := types(x+i, z+j)
			if t == world.Air {
				continue
			}
			it := b.at(t, x+i, y, z+j)
			it.far = it.far || deep > 1
			it.pics = append(it.pics, greatPic{a, key, side, i*n - du, j*n - dv, deep})
		}
	}
}
