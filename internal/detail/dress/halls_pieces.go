package dress

import (
	"github.com/TysonLabs/emberkeep/internal/detail"
	"github.com/TysonLabs/emberkeep/internal/dungeon"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// What stands and hangs in the halls (docs/detail-halls.md). Every piece
// is one a body, a shot and the camera pass through, and none is in a
// doorway or over the floor where feet go.

// hallsHang puts a piece whose anchor is in the middle of the foot of its
// back on the side of a wall: its middle u voxels along the block (east,
// or south) and its foot v up.
func hallsHang(out *detail.Block, side int, piece string, u, v, off int, mirror bool) {
	s := &detail.Sides[side]
	f := turns[side]
	if f.with == mirror {
		u-- // the anchor is right of the middle, and turned about, left of it
	}
	var at [3]int
	at[along(side)], at[1] = u, v
	at[s.Axis] = -1 - off
	if s.Normal[s.Axis] > 0 {
		at[s.Axis] = detail.Voxels + off
	}
	out.Place(piece, at[0], at[1], at[2], f.turn, mirror)
}

func (h *halls) pieces(c *detail.Context, out *detail.Block, seen *[6]bool) {
	if h.look == hallsGrounds {
		h.arena(c, out, seen)
		return
	}
	y := c.Y - h.foot
	if y == dungeon.WallTall {
		h.overhead(c, out, seen)
		return
	}
	for _, side := range walls {
		if !seen[side] {
			continue
		}
		n := &detail.Sides[side].Normal
		room := h.inside(c.X+n[0], c.Y, c.Z+n[2])
		if room < 0 {
			continue
		}
		r := h.rooms[room]
		if c.X >= r.x0 && c.X < r.x1 && c.Z >= r.z0 && c.Z < r.z1 {
			continue // a root that sticks out into the room
		}
		w := hallsWall{room: room, side: side, lo: r.z0, hi: r.z1, at: c.Z, y: y}
		if side >= 4 {
			w.lo, w.hi, w.at = r.x0, r.x1, c.X
		}
		h.crest(c, out, w)
		if h.look == dungeon.Garden {
			h.hedge(c, out, w)
			continue
		}
		h.bay(c, out, w)
		switch {
		case h.look == dungeon.Cellar && y == 0:
			hallsPond(c, out, side)
		case h.look == dungeon.Cellar && y == 5 && side < 2:
			h.onions(c, out, w)
		case h.look == dungeon.Glasshouse && side < 2:
			h.panes(c, out, w)
		}
	}
}

// hallsWall is where on a room's wall a block is: the wall runs from lo
// up to hi (not included), the block is at at, y over the floor.
type hallsWall struct {
	room, side    int
	lo, hi, at, y int
}

// crest hangs the dungeon's own sign over each door between two rooms:
// a drop, a sprout, a mushroom or a blossom.
func (h *halls) crest(c *detail.Context, out *detail.Block, w hallsWall) {
	if c.X == dungeon.MidX && w.y == dungeon.DoorTall && h.between(c.Z) {
		hallsHang(out, w.side, "halls_crest_"+h.look, 8, 9, 0, false)
	}
}

// hallsPosts says where the posts of a look's walls are: every [0] blocks
// at remainder [1], as internal/dungeon's builder has them. Between two
// posts is a bay.
var hallsPosts = map[string][2]int{dungeon.Cellar: {7, 0}, dungeon.Glasshouse: {4, 0}, dungeon.Hollow: {4, 1}}

// hallsStories are what hangs in the bays of a look, in turn, so no two
// bays side by side are alike: a gardener's winter food, a morning of
// potting, the small folk who live in the hollow's walls.
var hallsStories = map[string][]string{
	dungeon.Cellar:     {"halls_jar_shelf", "halls_boots", "ivy_climb", "halls_jar_shelf", "halls_tool_rack", "ivy_climb"},
	dungeon.Glasshouse: {"halls_pot_shelf", "halls_seed_line", "halls_vine", "halls_tool_rack"},
	dungeon.Hollow:     {"halls_burrow_door", "halls_pantry", "halls_burrow_window", "halls_pegs", "halls_burrow_door", "halls_root_curl", "halls_burrow_window"},
}

// hallsStoryY is how high over the floor a story hangs, in blocks: over
// the heads of the fight.
const hallsStoryY = 3

// bay hangs the wall's stories: one in the middle of a bay, two in a wide
// one. It is asked of the wall block one over the story's foot, which can
// see the three rows a story is in front of.
func (h *halls) bay(c *detail.Context, out *detail.Block, w hallsWall) {
	if w.y != hallsStoryY+1 || h.look == dungeon.Glasshouse && w.side < 2 {
		return // the glasshouse's long walls have their panes
	}
	p := hallsPosts[h.look]
	a, b := w.at, w.at
	for a >= w.lo && fmod(a, p[0]) != p[1] {
		a--
	}
	for b < w.hi && fmod(b, p[0]) != p[1] {
		b++
	}
	if a == b || b-a < 4 {
		return
	}
	if w.side >= 4 && b >= dungeon.MidX-2 && a <= dungeon.MidX+2 {
		return // over or beside a doorway
	}
	// The middles of the stories, in voxels from the bay's first block.
	wide := (b - a - 1) * detail.Voxels
	mids := []int{wide / 2}
	if b-a >= 7 {
		mids = []int{wide / 4, wide - wide/4}
	}
	for i, m := range mids {
		if a+1+m/detail.Voxels != w.at {
			continue
		}
		if h.look == dungeon.Hollow && w.side < 2 && h.lantern(w.room, a, b) {
			continue
		}
		// A root of the cellar may come out of the wall here.
		clear := true
		for d := -1; d <= 1; d++ {
			for dy := -1; dy <= 1; dy++ {
				dx, dyy, dz := step(w.side, d, dy, 1)
				clear = clear && c.At(dx, dyy, dz) == world.Air || w.at+d < w.lo || w.at+d >= w.hi
			}
		}
		if !clear {
			continue
		}
		list := hallsStories[h.look]
		k := fmod(2*w.room+2*w.side+len(mids)*fdiv(a, p[0])+i, len(list))
		hallsHang(out, w.side, list[k], m%detail.Voxels, -detail.Voxels, 0, c.Hash(hallsSaltHang)&1 == 0)
	}
}

// lantern reports whether one of the room's lanterns hangs between two
// posts of a long wall of the hollow: at a third and two thirds of its
// depth, as internal/dungeon's builder has them.
func (h *halls) lantern(room, a, b int) bool {
	r := h.rooms[room]
	for _, f := range [2]float64{1.0 / 3, 2.0 / 3} {
		if z := int(float64(r.z0) + float64(r.z1-r.z0)*f); z > a && z < b {
			return true
		}
	}
	return false
}

// hallsPond puts lily pads and now and then a paper-sail boat on the
// cellar's water, in the one column against the wall. They are the only
// pieces low in a room: nobody stands there to fight.
func hallsPond(c *detail.Context, out *detail.Block, side int) {
	n := &detail.Sides[side].Normal
	if c.At(n[0], -1, n[2]) != world.Water {
		return
	}
	q := c.Hash(hallsSaltPond)
	piece, turn := "", int(q>>8&3)
	switch q % 9 {
	case 0:
		// As long as a block: these two turns keep it in its own.
		piece, turn = "shore_boat", 3*(turn&1)
	case 1, 2, 3:
		// Not the ones in flower: their hearts are a friend's gold.
		piece = "shore_lily_a"
	default:
		return
	}
	out.Place(piece, 8+n[0]*detail.Voxels, 0, 8+n[2]*detail.Voxels, turn, false)
}

// onions hang on strings from the cellar's beams, close to the long
// walls.
func (h *halls) onions(c *detail.Context, out *detail.Block, w hallsWall) {
	if (c.Z-h.rooms[w.room].z0)%3 != 0 || c.Z == w.lo || c.Hash(hallsSaltHang)%2 != 0 {
		return
	}
	n := &detail.Sides[w.side].Normal
	for d := -1; d <= 1; d++ {
		for dy := -1; dy <= 1; dy++ {
			if c.At(n[0], dy, d) != world.Air {
				return
			}
		}
	}
	hallsHang(out, w.side, "great_hall_onion_string", 8, 2*detail.Voxels-1, 8, false)
}

// panes puts painted trellis behind each pane of the glasshouse's long
// walls, and strings of seed packets over every second. The panes are the
// server's (internal/dungeon, dress): z0+2, and every four blocks. The
// trellis shows no glass, so a broken pane still looks broken.
func (h *halls) panes(c *detail.Context, out *detail.Block, w hallsWall) {
	d := c.Z - w.lo - 2
	if d < 0 || d%4 != 0 || c.Z+2 >= w.hi {
		return
	}
	switch w.y {
	case 0:
		hallsHang(out, w.side, "halls_trellis", 0, 0, 0, d%8 != 0)
	case 4:
		if d%8 == 0 {
			hallsHang(out, w.side, "halls_seed_line", 0, 6, 0, false)
		}
	}
}

// overhead hangs what hangs from a room's roof: baskets of flowers under
// the glasshouse's ribs, roots under the hollow's earth.
func (h *halls) overhead(c *detail.Context, out *detail.Block, seen *[6]bool) {
	if !seen[3] {
		return
	}
	r := h.rooms[h.inside(c.X, c.Y-1, c.Z)]
	fromWall := min(c.X-r.x0, r.x1-1-c.X)
	q := c.Hash(hallsSaltRoot)
	switch {
	case h.look == dungeon.Glasshouse && c.Block == world.Log:
		rib := (c.Z - r.z0) / 4
		if rib > 0 && (fromWall == 0 || fromWall == 4 && rib%2 == 1) {
			out.Place("halls_basket", 8, -1, 8, int(q&3), false)
		}
	case h.look == dungeon.Hollow && c.Block == world.Dirt && fromWall < 4 && q%5 == 0:
		// Its anchor has five voxels over it.
		out.Place("trees_root_drop", 8, -6, 8, int(q>>8&3), false)
	}
}

// hallsBlooms are the garden's blossoms, from shut to full.
var hallsBlooms = [3]string{"halls_blossom_bud", "halls_blossom_half", "halls_blossom_full"}

// hallsBloomIn is one block of hedge in how many has a blossom, by room:
// the garden wakes up as the keepers come closer to its heart.
var hallsBloomIn = [4]uint32{9, 6, 4, 2}

// hedge hangs the garden's blossoms: a few shut buds in the first room,
// opening from room to room, and the last in full bloom. Now and then
// there is a bird box on a post.
func (h *halls) hedge(c *detail.Context, out *detail.Block, w hallsWall) {
	if w.side >= 4 && iabs(c.X-dungeon.MidX) <= 2 || w.at == w.lo || w.at == w.hi-1 {
		return
	}
	if c.Block == world.Log {
		if w.y == 4 && w.side < 2 && c.Hash(hallsSaltBox)%4 == 0 {
			hallsHang(out, w.side, "halls_bird_box", 8, 8, 0, false)
		}
		return
	}
	if c.Block != world.Leaves || w.y < 2 {
		return
	}
	last := w.room == len(h.rooms)-1
	in := hallsBloomIn[min(w.room, 2)]
	if last {
		in = hallsBloomIn[3]
	}
	q := detail.Hash(c.X, c.Y, c.Z, hallsSaltBloom)
	if q%in != 0 {
		return
	}
	kind := 0
	switch {
	case last:
		kind = 2
	case w.room == 1:
		kind = int(q >> 8 & 1)
	case w.room > 1:
		kind = 1 + int(q>>8&1)
	}
	hallsHang(out, w.side, hallsBlooms[kind], 4+2*int(q>>12%5), 6+2*int(q>>16%2), 0, q>>20&1 == 0)
}

// hallsSet is one thing of the grounds: the wall block its middle is
// before (or, on the wall's top, on), the side of the block it hangs on,
// and how high its foot is over the floor, in voxels.
type hallsSet struct {
	x, z, side int
	piece      string
	v          int
}

// hallsArena is the grounds' table. The wall is a ring with four flats,
// each two panels with a nook between them. What a keeper sees on
// arriving is the south flat: somebody's tally on a slate, the wooden
// swords, and the hearth's shield in its nook.
var hallsArena = []hallsSet{
	// South, before the eyes of who arrives.
	{93, 114, 5, "halls_score_board", 14},
	{99, 114, 5, "halls_sword_rack", 18},
	{89, 113, 5, "halls_banner_blue", 5},
	{103, 113, 5, "halls_banner_blue", 5},
	{96, 115, 5, "halls_shield_nook", 10},
	// North, behind them: the door of who looks after the place.
	{93, 78, 4, "halls_wall_mat", 8},
	{99, 78, 4, "halls_wall_mat", 8},
	{89, 79, 4, "halls_banner_blue", 5},
	{103, 79, 4, "halls_banner_blue", 5},
	{96, 77, 4, "halls_keeper_door", 0},
	// West: the rake and the broom, which is why the sand is smooth.
	{78, 93, 0, "halls_wall_mat", 8},
	{78, 99, 0, "halls_sword_rack", 18},
	{79, 89, 0, "halls_banner_blue", 5},
	{79, 103, 0, "halls_banner_blue", 5},
	{77, 96, 0, "halls_rake_nook", 0},
	// East: water for after.
	{114, 93, 1, "halls_sword_rack", 18},
	{114, 99, 1, "halls_wall_mat", 8},
	{113, 89, 1, "halls_banner_blue", 5},
	{113, 103, 1, "halls_banner_blue", 5},
	{115, 96, 1, "halls_water_nook", 0},
	// Ivy where the ring bends, five and not eight: it grows as it likes.
	{107, 111, 5, "ivy_climb", 10},
	{85, 111, 5, "ivy_climb", 16},
	{111, 107, 1, "ivy_climb", 14},
	{81, 85, 0, "ivy_climb", 8},
	{107, 81, 4, "ivy_climb", 16},
	// On the wall's top (side 2 faces south, 3 north): the mice's stand
	// for the evening's match, their cup, pennants and the wind.
	{93, 115, 3, "halls_mouse_bench", 64},
	{99, 115, 3, "halls_mouse_bench", 64},
	{96, 116, 3, "halls_mouse_cup", 64},
	{86, 112, 3, "halls_pennant", 64},
	{106, 112, 3, "halls_pennant", 64},
	{112, 86, 2, "halls_pennant", 64},
	{112, 106, 2, "halls_pennant", 64},
	{80, 86, 2, "halls_pennant", 64},
	{80, 106, 2, "halls_pennant", 64},
	{86, 80, 2, "halls_pennant", 64},
	{106, 80, 2, "halls_pennant", 64},
	{96, 76, 2, "weather_vane", 64},
}

// arena puts what the table has for this block of the grounds' wall.
func (h *halls) arena(c *detail.Context, out *detail.Block, seen *[6]bool) {
	for _, s := range hallsArena {
		if s.x != c.X || s.z != c.Z {
			continue
		}
		top := s.v >= hallsGroundTall*detail.Voxels
		switch {
		case top && c.Y == h.foot+hallsGroundTall-1 && seen[2]:
			turn := 0
			if s.side == 3 {
				turn = 2
			}
			out.Place(s.piece, 8, detail.Voxels, 8, turn, false)
		case !top && c.Y == h.foot+s.v/detail.Voxels && seen[s.side]:
			hallsHang(out, s.side, s.piece, 8, s.v%detail.Voxels, 0, false)
		}
	}
}
