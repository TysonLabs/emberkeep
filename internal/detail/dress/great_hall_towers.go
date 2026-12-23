package dress

import (
	"github.com/TysonLabs/emberkeep/internal/detail"
	"github.com/TysonLabs/emberkeep/internal/keep"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// The rooms of the four towers a keeper can climb: five in each, one
// household a tower. A keeper's stair runs round the inside of the wall,
// so a room's character is in the rug, in what hangs over the middle, and
// on the wall that the stair leaves free.

// greatHung is a thing that hangs in a tower's room, dx and dz blocks
// from the middle, ropes lengths of rope (four blocks each) under the
// ceiling. ends is how far either side of its middle it is tied, in
// voxels: 0 is one rope.
type greatHung struct {
	piece  string
	dx, dz int
	ropes  int
	turn   int
	ends   int
}

// greatThing is a thing on a room's floor, dx and dz voxels from the
// middle.
type greatThing struct {
	piece  string
	dx, dz int
	turn   int
}

// greatOnWall is a thing or a picture on the room's free wall: t voxels
// (or stitches) along it from its middle, up from the floor.
type greatOnWall struct {
	piece string
	art   *greatArt
	t, up int
}

type greatTowerRoom struct {
	rug    *greatArt
	hung   []greatHung
	things []greatThing
	wall   []greatOnWall
}

// greatTowers are the rooms of the towers, lowest first: the big towers
// of the curtain wall, east and west, and the middle ward's.
var greatTowers = map[string][]greatTowerRoom{
	"big east": { // the bell-ringers
		{ // the hayloft yard
			hung: []greatHung{{"great_hall_hay_net", -6, 3, 3, 0, 0}, {"great_hall_hay_net", 5, 6, 3, 1, 0}, {"great_hall_hay_net", 1, -7, 3, 2, 0}},
			wall: []greatOnWall{{"great_hall_horseshoe_giant", nil, -44, 60}, {"fourhalls_pegs_cloaks", nil, 10, 40}},
		},
		{ // the rope room
			rug:    greatSpiral(64, 'c', 'l'),
			hung:   []greatHung{{"great_hall_gear_large", 0, -6, 3, 0, 0}},
			things: []greatThing{{"hearthyard_rope_coils", -70, 40, 0}, {"hearthyard_rope_coils", -52, 58, 1}, {"hearthyard_rope_coils", 74, 30, 2}, {"hearthyard_rope_coils", 40, -80, 1}, {"great_hall_cushion_heap", 0, 60, 0}},
			wall:   []greatOnWall{{"fourhalls_pegs_cloaks", nil, 0, 42}},
		},
		{ // the ringers' beds
			rug:    greatRug(64, "tlm", nil),
			hung:   []greatHung{{"great_hall_hammock", -7, 0, 3, 1, 31}, {"great_hall_hammock", 7, 0, 3, 1, 31}, {"great_hall_hammock", 0, 8, 3, 0, 31}},
			things: []greatThing{{"great_hall_bedroll", -60, -60, 0}, {"great_hall_boots_small", -44, -52, 1}, {"great_hall_book_small", -44, -70, 0}, {"cat_sleeping", 40, -50, 0}},
			wall:   []greatOnWall{{"fourhalls_pegs_cloaks", nil, 0, 42}, {"great_hall_ear_muffs", nil, 48, 40}},
		},
		{ // the kite loft
			rug:    greatRug(64, "rml", greatCompass),
			hung:   []greatHung{{"great_hall_kite", -7, 2, 3, 0, 0}, {"great_hall_kite", 6, 5, 2, 1, 0}, {"great_hall_kite", 3, -8, 3, 2, 0}, {"great_hall_kite", -4, 9, 2, 3, 0}},
			things: []greatThing{{"great_hall_cushion_heap", 50, 50, 1}, {"hearthyard_rope_coils", -56, -40, 0}},
		},
		{ // the bell
			hung: []greatHung{{"great_hall_dove_box", -10, -4, 2, 3, 0}, {"great_hall_dove_box", 10, -4, 2, 1, 0}, {"great_hall_dove_box", -5, 10, 2, 2, 0}, {"great_hall_dove_box", 5, 10, 2, 2, 0}},
			wall: []greatOnWall{{"great_hall_ear_muffs", nil, 0, 42}, {"great_hall_ear_muffs", nil, 28, 42}},
		},
	},
	"big west": { // the cooks
		{ // the potting shed
			hung: []greatHung{{"great_hall_hang_basket", -6, 4, 3, 0, 0}, {"great_hall_hang_basket", 6, 4, 3, 1, 0}, {"great_hall_hang_basket", 0, 8, 3, 2, 0}, {"great_hall_hang_basket", 0, -7, 3, 0, 0}},
			wall: []greatOnWall{{"halls_tool_rack", nil, 0, 20}},
		},
		{ // the soup kitchen: the cauldron is the plan's
			rug: greatRug(64, "oco", nil),
			hung: []greatHung{{"great_hall_pan_rack", 0, 7, 3, 0, 31}, {"great_hall_herb_bunch", -7, -3, 3, 0, 0}, {"great_hall_herb_bunch", -6, 0, 3, 1, 0}, {"great_hall_herb_bunch", -7, 3, 3, 2, 0},
				{"great_hall_herb_bunch", 7, -3, 3, 0, 0}, {"great_hall_herb_bunch", 6, 0, 3, 1, 0}, {"great_hall_herb_bunch", 7, 3, 3, 0, 0}, {"great_hall_herb_bunch", -3, -7, 3, 0, 0}, {"great_hall_herb_bunch", 3, -7, 3, 0, 0}},
			things: []greatThing{{"great_hall_bowl_stack", 66, 20, 0}, {"great_hall_carrot_giant", -20, 90, 0}, {"great_hall_soup_pot", -76, 30, 0}, {"bucket", 70, -30, 0}},
			wall:   []greatOnWall{{"great_hall_ladle_and_sword", nil, 0, 44}},
		},
		{ // the larder loft
			rug:    greatRug(64, "vVl", nil),
			hung:   []greatHung{{"great_hall_ham", -6, 1, 3, 0, 0}, {"great_hall_ham", -5, 4, 3, 1, 0}, {"great_hall_onion_string", 6, 1, 2, 0, 0}, {"great_hall_onion_string", 5, 4, 2, 0, 0}, {"great_hall_onion_string", 2, 7, 2, 0, 0}, {"great_hall_onion_string", -2, 7, 2, 0, 0}},
			things: []greatThing{{"great_hall_tray_fruit", 60, 30, 1}, {"hearthyard_flour_sack", -64, 40, 0}, {"hearthyard_flour_sack", -50, 52, 1}},
			wall:   []greatOnWall{{"great_hall_larder_shelf", nil, 0, 30}},
		},
		{ // the laundry
			rug:    greatRug(64, "tbl", greatBubbles),
			hung:   []greatHung{{"great_hall_wash_line", 0, -6, 3, 0, 31}, {"great_hall_wash_line", 1, 5, 3, 0, 31}, {"great_hall_wash_line", -7, 0, 3, 1, 31}},
			things: []greatThing{{"bucket", 60, 0, 0}, {"bucket", 72, 10, 1}, {"basket", 56, 20, 0}},
			wall:   []greatOnWall{{"halls_water_nook", nil, 0, 0}},
		},
		{ // the stargazers
			rug:    greatRug(64, "nNn", greatRows("...**...", "...**...", "..****..", "********", "********", "..****..", "...**...", "...**...")),
			hung:   []greatHung{{"great_hall_planet_mobile", 0, 5, 2, 0, 0}, {"great_hall_paper_star", -6, -3, 2, 0, 0}, {"great_hall_paper_star", 6, -3, 2, 0, 0}, {"great_hall_paper_star", 0, -8, 2, 0, 0}},
			things: []greatThing{{"great_hall_bedroll", -20, 20, 1}, {"great_hall_bedroll", 24, 24, 3}, {"great_hall_book_small", 0, 44, 0}},
		},
	},
	"small east": { // the collectors
		{ // boots and coats
			rug:    greatRug(40, "roc", nil),
			hung:   []greatHung{{"great_hall_umbrella_giant", 0, 5, 3, 0, 0}},
			things: []greatThing{{"fourhalls_boots", 44, 40, 3}, {"great_hall_boots_small", -44, 30, 1}, {"great_hall_boots_small", -44, 42, 1}},
			wall:   []greatOnWall{{"fourhalls_pegs_cloaks", nil, 0, 50}},
		},
		{ // the dressing-up box: the chests are the plan's
			rug:    greatRug(40, "pml", nil),
			hung:   []greatHung{{"great_hall_mask_string", 0, 5, 3, 0, 28}, {"great_hall_mask_string", 5, 0, 3, 1, 28}},
			things: []greatThing{{"great_hall_cushion_giant_plum", 40, 44, 0}},
			wall:   []greatOnWall{{"fourhalls_pegs_cloaks", nil, 0, 42}},
		},
		{ // music
			rug:    greatSpiral(40, 't', 'l'),
			hung:   []greatHung{{"great_hall_chime_giant", 4, 4, 3, 0, 0}},
			things: []greatThing{{"great_hall_drum", -50, 40, 0}, {"great_hall_cushion_giant_teal", 40, -40, 0}},
			wall:   []greatOnWall{{"great_hall_lute", nil, -14, 24}, {"great_hall_lute", nil, 14, 24}},
		},
		{ // the clockmaker: it is supper time on every clock
			rug:  greatRug(40, "ggo", nil),
			hung: []greatHung{{"great_hall_gear_large", -4, 4, 3, 1, 0}, {"great_hall_gear_large", 4, 4, 3, 3, 0}, {"great_hall_gear_large", 0, 6, 3, 0, 0}, {"great_hall_pendulum", 0, -5, 3, 0, 0}},
			wall: []greatOnWall{{"", greatClockFace, -14, 14}, {"", greatClockFace, 4, 14}},
		},
		{ // the birds' loft
			rug:    greatRug(40, "Vvl", nil),
			hung:   []greatHung{{"great_hall_dove_box", -5, 1, 4, 3, 0}, {"great_hall_dove_box", 5, 1, 4, 1, 0}, {"great_hall_dove_box", 0, 6, 4, 2, 0}, {"great_hall_dove_box", -4, 5, 3, 2, 0}, {"great_hall_dove_box", 4, 5, 3, 2, 0}, {"great_hall_dove_box", 0, -6, 4, 0, 0}},
			things: []greatThing{{"fall_nest", 30, 30, 0}, {"fall_nest", -36, 26, 1}, {"hearthyard_straw", 10, 40, 0}, {"hearthyard_straw", -20, -30, 1}},
		},
	},
	"small west": { // the makers
		{ // the workshop
			rug:    greatRug(40, "coc", nil),
			things: []greatThing{{"great_hall_plane_giant", 20, 40, 0}, {"hearthfolk_shards", -52, 22, 0}},
			hung:   []greatHung{{"great_hall_model_ship", 0, 5, 3, 0, 0}},
			wall:   []greatOnWall{{"great_hall_saw_giant", nil, 0, 44}, {"great_hall_alcove_tools", nil, 0, 12}},
		},
		{ // the weaving loft: yarn in the order of the rainbow
			rug: greatRug(40, "rmtnp", nil),
			hung: []greatHung{{"great_hall_yarn_skein_red", -6, 0, 3, 1, 0}, {"great_hall_yarn_skein_orange", -5, 2, 3, 1, 0}, {"great_hall_yarn_skein_yellow", -4, 4, 3, 0, 0}, {"great_hall_yarn_skein_lime", -2, 5, 3, 0, 0},
				{"great_hall_yarn_skein_green", 0, 6, 3, 0, 0}, {"great_hall_yarn_skein_teal", 2, 5, 3, 0, 0}, {"great_hall_yarn_skein_blue", 4, 4, 3, 0, 0}, {"great_hall_yarn_skein_plum", 5, 2, 3, 1, 0}, {"great_hall_yarn_skein_pink", 6, 0, 3, 1, 0}},
			things: []greatThing{{"great_hall_yarn_heap", 0, 48, 0}, {"great_hall_wool_ball", 30, 60, 0}},
			wall:   []greatOnWall{{"", greatLoomCloth, -10, 4}},
		},
		{ // the painters: one of the three pictures is of this very tower
			rug:  greatRug(40, "clc", greatSplash),
			hung: []greatHung{{"great_hall_lantern_paper", -5, 0, 3, 0, 0}, {"great_hall_lantern_paper", -4, 4, 3, 0, 0}, {"great_hall_lantern_paper", 0, 6, 3, 0, 0}, {"great_hall_lantern_paper", 4, 4, 3, 0, 0}, {"great_hall_lantern_paper", 5, 0, 3, 0, 0}},
			wall: []greatOnWall{{"", greatPaintings[0], -14, 12}, {"", greatPaintings[1], -4, 12}, {"", greatPaintings[2], 7, 12}},
		},
		{ // the maps
			rug:    greatRug(40, "nbl", greatIsland),
			hung:   []greatHung{{"great_hall_model_ship", 0, 5, 3, 0, 0}},
			things: []greatThing{{"great_hall_letter", 30, -20, 1}, {"great_hall_spectacles", 34, 20, 0}},
			wall:   []greatOnWall{{"", greatChart, -8, 12}},
		},
		{ // the lamp-maker: the brightest room, for whoever climbs so high
			rug: greatRug(40, "mrm", greatRows("...ff...", "..fFFf..", ".fFFFFf.", ".fFFFFf.", "..fFFf..", "...ff...")),
			hung: []greatHung{{"great_hall_lantern_paper", -5, 0, 4, 0, 0}, {"great_hall_lantern_paper", 5, 0, 4, 0, 0}, {"great_hall_lantern_paper", 0, 6, 4, 0, 0}, {"great_hall_lantern_paper", 0, -6, 4, 0, 0},
				{"great_hall_lantern_paper", 4, 4, 3, 0, 0}, {"great_hall_lantern_paper", -4, 4, 3, 0, 0}},
			things: []greatThing{{"great_hall_jar_firefly", 30, 30, 0}, {"great_hall_lamp_small", -30, 34, 0}, {"great_hall_jar_firefly", -40, -20, 0}, {"great_hall_lamp_small", 36, -24, 0}, {"great_hall_lamp_small", 10, 50, 0}, {"great_hall_jar_firefly", -8, 46, 0}},
			wall:   []greatOnWall{{"fourhalls_candle_rack", nil, 0, 0}},
		},
	},
}

// greatIn is whether a column is in a round of a doubled radius about a
// tower's middle (keep's within).
func greatIn(t *keep.Tower, x, z, r int) bool {
	dx, dz := 2*(x-t.At[0])+1, 2*(z-t.At[1])+1
	return dx*dx+dz*dz <= r*r
}

// greatSlit is keep's slitWay and slitRows: whether the wall's column has
// a lit slit in its outer face at height y over the tower's base.
func greatSlit(t *keep.Tower, x, z, y int) (bottom, top, ok bool) {
	ax, az := iabs(2*(x-t.At[0])+1), iabs(2*(z-t.At[1])+1)
	if !(ax <= 1 || az <= 1 || iabs(ax-az) <= 2) {
		return false, false, false
	}
	const from, every, tall = 10, 14, 5
	k := fdiv(y-from, every)
	r := y - from - k*every
	if k < 0 || r >= tall || from+k*every+tall > t.Height-8 {
		return false, false, false
	}
	return r == 0, r == tall-1, true
}

// greatTowerDoor is whether a block of the wall is cut by one of the
// tower's doors, or touches one: y is over the base.
func greatTowerDoor(t *keep.Tower, x, z, y int) bool {
	dx, dz := 2*(x-t.At[0])+1, 2*(z-t.At[1])+1
	for _, d := range t.Doors {
		out, across := 0, dx
		switch d.Way {
		case "north":
			out = -dz
		case "south":
			out = dz
		case "west":
			out, across = -dx, dz
		case "east":
			out, across = dx, dz
		}
		if out > 0 && iabs(across) < d.Width+2 && y >= d.Y-1 && y <= d.Y+d.Height {
			return true
		}
	}
	return false
}

// greatInnerPane draws the inside of a tower's window: the slit outside
// is lit, and now the room has the window too. Two panes of lit glass,
// with a bar, in a frame of sandstone.
func greatInnerPane(bottom, top bool) greatDraw {
	return func(c *detail.Context, g *detail.Grid) {
		stoneDress(c, g)
		for _, side := range walls {
			if !open(c, side) {
				continue
			}
			for u := 0; u < detail.Cubes; u++ {
				for v := 0; v < detail.Cubes; v++ {
					m := detail.GlassLit
					switch {
					case u == 0 || u == detail.Cubes-1 || bottom && v == 0 || top && v == detail.Cubes-1:
						m = greatSand
					case v == 0:
						m = greatOakDark
					}
					x, y, z := face(side, u, v, 0)
					g.Set(x, y, z, m)
				}
			}
		}
	}
}

// greatTower makes the table of one tower's rooms.
func greatTower(s detail.Site, t *keep.Tower) *greatBuild {
	in := t.Radius - t.Wall
	b := greatNew(s, "the "+t.Name,
		[3]int{t.At[0] - in - 1, t.Base - 1, t.At[1] - in - 1},
		[3]int{t.At[0] + in + 1, t.Base + t.Height + 1, t.At[1] + in + 1})
	b.in = func(x, _, z int) bool { return greatIn(t, x, z, 2*in) }
	b.kinds[world.Flagstone] = func(c *detail.Context, g *detail.Grid) {
		if c.Open(0, 1, 0) && c.Open(0, -1, 0) {
			greatTread(c, g) // a step of the stair is one block thick
			return
		}
		greatSlabs(c, g)
	}
	// The windows' insides.
	for x := t.At[0] - in - 1; x < t.At[0]+in+1; x++ {
		for z := t.At[1] - in - 1; z < t.At[1]+in+1; z++ {
			if greatIn(t, x, z, 2*in) || !(greatIn(t, x-1, z, 2*in) || greatIn(t, x+1, z, 2*in) || greatIn(t, x, z-1, 2*in) || greatIn(t, x, z+1, 2*in)) {
				continue
			}
			for y := 0; y < t.Height; y++ {
				if bottom, top, ok := greatSlit(t, x, z, y); ok && !greatTowerDoor(t, x, z, y) {
					b.at(world.KeepStone, x, t.Base+y, z).draw = greatInnerPane(bottom, top)
				}
			}
		}
	}

	kind := "small"
	if t.Radius >= 18 {
		kind = "big"
	}
	way := " east"
	if t.At[0] < 0 {
		way = " west"
	}
	rooms := greatTowers[kind+way]
	grass := t.Base == 0 // the big towers stand on the ward's own ground
	for i := 0; i <= len(t.Floors) && i < len(rooms); i++ {
		floor, ground := t.Base, world.KeepStone
		if i > 0 {
			floor, ground = t.Base+t.Floors[i-1]+2, world.Flagstone
		}
		ceiling, over := t.Base+t.Height, world.Slate
		if i < len(t.Floors) {
			ceiling, over = t.Base+t.Floors[i], world.Flagstone
		}
		greatTowerDress(b, t, &rooms[i], in, floor, ceiling, ground, over, grass && i == 0)
	}
	// The mouse door is in the wall west of the way in, where the stair
	// is far overhead: the bell-ringer, the cook, the clockmaker and the
	// painter.
	mouse := map[string]string{"big east": "5", "big west": "6", "small east": "7", "small west": "8"}[kind+way]
	x, z := t.At[0]-6, t.At[1]
	for greatIn(t, x, z-1, 2*in) {
		z--
	}
	b.lean(world.KeepStone, 4, "great_hall_mouse_door_"+mouse, z-1, x*greatVox+8, t.Base*greatVox, 0)
	return b
}

func greatTowerDress(b *greatBuild, t *keep.Tower, r *greatTowerRoom, in, floor, ceiling int, ground, over world.BlockID, grass bool) {
	mx, mz := t.At[0]*greatVox, t.At[1]*greatVox
	if r.rug != nil && !grass {
		n := r.rug.wide / 4
		b.onFlat(true, r.rug, &greatCloth, t.At[0]-n/2, floor-1, t.At[1]-n/2, 0, 0, 1, func(int, int) world.BlockID { return ground })
	}
	if !grass {
		for _, g := range r.things {
			b.stand(ground, g.piece, mx+g.dx, floor, mz+g.dz, g.turn)
		}
	}
	for _, h := range r.hung {
		x, z := mx+h.dx*greatVox+8, mz+h.dz*greatVox+8
		tie := func(dx, dz int) {
			for k := 0; k < h.ropes; k++ {
				b.hang(over, "great_hall_rope_long", x+dx, ceiling, z+dz, 64*k, 0)
			}
		}
		if h.ends == 0 {
			tie(0, 0)
		} else if h.turn%2 == 0 {
			tie(-h.ends, 0)
			tie(h.ends-1, 0)
		} else {
			tie(0, -h.ends)
			tie(0, h.ends-1)
		}
		b.hang(over, h.piece, x, ceiling, z, 64*h.ropes, h.turn)
	}
	// The free wall is the west one, or the south where a door is there.
	side, w, mid := 0, t.At[0]-in-1, t.At[1]
	for _, d := range t.Doors {
		if d.Way == "west" && t.Base+d.Y == floor {
			side, w, mid = 5, t.At[1]+in, t.At[0]
		}
	}
	for _, q := range r.wall {
		if q.art != nil {
			b.onWall(world.KeepStone, side, q.art, &greatCloth, w, mid-4, floor, 16+q.t, q.up, 1)
			continue
		}
		b.lean(world.KeepStone, side, q.piece, w, mid*greatVox+q.t, floor*greatVox+q.up, 0)
	}
}
