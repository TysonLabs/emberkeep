package dress

import "github.com/TysonLabs/emberkeep/internal/detail"

// What each trade's house has of its own: one row a house, in the order of
// the Keep's plan. Every house has something another house made (the
// miller's flour at the baker's, the beekeeper's wax at the chandler's),
// and one brass mouse of the smith's, hidden.
//
// A wall is N, E, S or W, C is the one with the chimney and D the front. A
// place along it is counted in blocks from its west or north end.

// houseFolkOther is a timber house of the plan with no row here: it is
// drawn whole, with nobody's trade on it.
var houseFolkOther = houseFolk{trade: "carpenter", dye: "oak", wash: houseCream, box: "herb", lantern: 1, sign: 3}

var houseMasonFoot = houseMasonry{detail.Stone, [4]detail.Material{detail.StoneLight, detail.StoneLight, detail.Stone, detail.StoneLight}, 4, 8, 1, 0, true}

// houseFolks holds the trade of each house, by its name in the Keep's
// plan. A name that is not here gets houseFolkOther.
var houseFolks = map[string]*houseFolk{
	"the baker's house": {
		trade: "baker", dye: "teal", wash: houseCream, box: "marigold", lantern: 8, sign: 9,
		things: func(b *houseBuild) {
			b.at('C', b.chimneyAt, 0, 1, "hearthfolk_oven")
			rack := b.at('N', 10, 0, 0, "hearthfolk_breadrack")
			b.on(rack, houseMouse, 26, 37, 2)
			b.at('N', 9, 0, 0.125, "hearthyard_flour_sack")
			bench := b.at('N', 0.5, 0, 0, "bench")
			b.on(bench, "cat_sleeping", 6, 10, 0)
			b.on(bench, "hearthfolk_gift_loaf", 26, 10, 0)
			b.at('S', 1.5, 0, 0, "hearthfolk_bed_herb")
			b.at('E', 5, 0, 0, "log_pile")
			b.at('W', 9, 0, 0, "barrel", 1)
			b.at('W', 10.25, 0, 0.125, "basket")
			table := b.room(2.5, 0, 6, "hearthfolk_table")
			b.on(table, "hearthfolk_gift_loaf", 4, 18, 4)
			b.on(table, "hearthfolk_gift_loaf", 19, 18, 2)
			b.room(-1.5, 0, 7.5, "hearthfolk_rug")
			b.room(-4, 0, b.far(), "hearthfolk_breadrack")
			b.ivy('S', 9, 0, 0)
		},
		tops: func(b *houseBuild) {
			for c := 7; c < b.courses(); c += 7 {
				b.strip(c, "band")
			}
		},
	},
	"the weaver's house": {
		trade: "weaver", dye: "plum", wash: houseMist, box: "daisy", leaf: houseLeafHigh, lantern: 8, sign: 12,
		things: func(b *houseBuild) {
			b.at('N', 3.5, 4.375, 0.25, "hearthfolk_yarnline")
			b.at('N', 13.5, 4.375, 0.25, "hearthfolk_yarnline")
			b.at('N', 4.5, 0, 0, "hearthfolk_dyepots")
			skeins := b.at('N', 13, 0, 0.125, "hearthfolk_gift_skeins")
			b.on(skeins, houseMouse, -1, 10, 3)
			b.at('W', 2, 0, 0, "hearthfolk_bed_dye")
			b.at('W', 7, 0, 0, "hearthfolk_bed_dye")
			b.at('W', 12, 0, 0, "hearthfolk_dyepots")
			b.at('S', 5, 0, 0, "bench")
			b.at('E', 6, 0, 0, "barrel", 1)
			b.room(-1.25, 0, 7, "hearthfolk_loom")
			b.room(3, 0, 6, "hearthfolk_table")
			b.room(2.5, 0, 9, "hearthfolk_rug")
			b.room(-4, 0, 5.5, "hearthfolk_stool")
			b.ivy('E', 9.5, 0, 0)
		},
		tops: func(b *houseBuild) { b.strip(b.courses()/2-1, "weave") },
	},
	"the lamplighter's house": {
		trade: "lamplighter", dye: "woad", wash: houseMist, box: "daisy", leaf: houseLeafHigh, lantern: 12, sign: 5,
		things: func(b *houseBuild) {
			b.at('N', 11, 0, 0, "hearthfolk_lamprack")
			b.at('N', 15, 0, 0.125, "hearthfolk_gift_candles")
			b.at('E', 2, 0, 0, "hearthfolk_bed_lavender")
			b.at('N', 0, 0, 1.75, "hearthfolk_picket")
			b.at('N', 3, 0, 1.75, "hearthfolk_picket")
			b.at('N', 1, 0, 0, "hearthfolk_bed_daisy")
			ladder := b.at('W', 11.5, 0, 0, "hearthfolk_ladder")
			b.on(ladder, houseMouse, -1, 22, 7)
			b.at('W', 13, 0, 0.25, "keepext_paint_tin")
			table := b.room(2.5, 0, 6, "hearthfolk_table")
			b.on(table, "hearthfolk_gift_candles", 6, 18, 6)
			b.on(table, "hearthfolk_windowcandle", 22, 18, 6)
			b.room(4.75, 0, 6.5, "hearthfolk_stool")
			b.room(-1.5, 0, 7.5, "hearthfolk_rug")
			b.room(-2, 0, b.far(), "hearthfolk_lamprack")
			b.ivy('C', b.chimneyAt+0.25, 0, 1)
		},
		tops: func(b *houseBuild) {
			// A sky of small stars, and on the north slope the ladle.
			for _, side := range [2]byte{'N', 'S'} {
				for i := 0; i < 26; i++ {
					h := detail.Hash(i, int(side), 0, 0x737472)
					b.picture(side, 8+4*int(h>>4%76), 2+int(h>>16%uint32(b.courses()-6)), "spark")
				}
			}
			for _, at := range [...][2]int{{64, 25}, {92, 27}, {120, 25}, {148, 22}, {156, 14}, {212, 15}, {208, 23}} {
				b.picture('N', at[0], at[1], "star")
			}
		},
	},
	"the gatekeeper's house": {
		trade: "gatekeeper", dye: "madder", wash: houseButter, box: "tulip", leaf: houseLeafHigh, lantern: 4, sign: 9,
		things: func(b *houseBuild) {
			b.at('N', 0.5, 0, 0, "hearthfolk_bed_tulip")
			b.at('N', 0, 0, 1.75, "hearthfolk_picket")
			b.at('N', 9.25, 0, 0, "hearthfolk_bed_tulip")
			key := b.at('E', 3, 0, 0.125, "hearthfolk_giantkey")
			b.on(key, houseMouse, 28, 13, 1)
			b.at('N', -0.0, 1.5, 0, "hearthfolk_keyrack")
			b.at('E', 8, 0, 0, "barrel", 1)
			table := b.room(2, 0, 6, "hearthfolk_table")
			b.on(table, "hearthfolk_gift_loaf", 8, 18, 4)
			b.room(4.25, 0, 7, "hearthfolk_stool")
			b.room(-1.5, 0, 7.5, "hearthfolk_rug")
			b.room(-0.5, 1.5, b.far(), "hearthfolk_keyrack")
			b.room(1, 1.5, b.far(), "hearthfolk_keyrack")
			b.ivy('W', 3, 0, 0)
		},
		tops: func(b *houseBuild) {
			b.strip(0, "hem")
			b.strip(1, "hem")
			b.strip(b.courses()-3, "hem")
		},
	},
	"the smith's house": {
		trade: "smith", dye: "oak", wash: houseButter, box: "marigold", lantern: 8, sign: 9,
		things: func(b *houseBuild) {
			b.at('C', b.chimneyAt, 0, 1, "hearthfolk_forge")
			b.at('C', 8.0, 2.375, 0, "hearthfolk_toolrail")
			anvil := b.at('W', 9.5, 0, 1, "hearthfolk_anvil")
			b.on(anvil, houseMouse, 1, 21, 4)
			b.at('C', 3.5, 0, 2, "hearthfolk_anvil")
			b.at('W', 11, 0, 0, "hearthfolk_trough")
			b.at('W', 3.75, 2.375, 0, "hearthfolk_toolrail")
			b.at('W', 1, 0, 0, "log_pile")
			b.at('N', 3, 0, 0, "hearthfolk_trough")
			b.at('N', 5.75, 0, 0.25, "bucket")
			b.at('S', 3, 0, 0, "hearthfolk_bed_herb")
			table := b.room(2.5, 0, 6, "hearthfolk_table")
			b.on(table, "hearthfolk_gift_loaf", 2, 18, 4)
			b.room(4.75, 0, 7, "hearthfolk_stool")
			b.room(-1.5, 0, 7.5, "hearthfolk_rug")
			b.room(-0.5, 1.75, b.far(), "hearthfolk_toolrail")
			b.room(1, 1.75, b.far(), "hearthfolk_toolrail")
		},
		tops: func(b *houseBuild) {
			for _, side := range b.p.slopes() {
				end := b.p.slope(side).long * detail.Voxels
				for i, at := range [...][2]int{{48, 29}, {76, 27}, {60, 23}, {96, 22}, {52, 17}} {
					b.picture(houseLetter(side), end-at[0]-8*(i&1), min(at[1], b.courses()-6), "soot")
				}
			}
		},
	},
	"the cooper's house": {
		trade: "cooper", dye: "weld", wash: houseCream, round: true, box: "tulip", lantern: 8, sign: 9,
		things: func(b *houseBuild) {
			b.at('N', 4, 0, 0, "hearthfolk_barrelstack")
			b.at('W', 9.5, 0, 0, "hearthfolk_catbarrel")
			b.at('W', 0.5, 0, 0, "hearthfolk_hoops")
			bath := b.at('W', 11.5, 0, 0, "hearthfolk_duckbath")
			b.on(bath, houseMouse, 5, 11, 20)
			b.at('S', 2, 0, 0, "hearthfolk_barrelgarden")
			b.at('E', 5, 0, 0, "barrel", 1)
			b.at('E', 6.25, 0, 0, "barrel", 1)
			table := b.room(2.5, 0, 6, "hearthfolk_table")
			b.on(table, "hearthfolk_gift_jug", 12, 18, 6)
			b.room(4.75, 0, 7, "hearthfolk_stool")
			b.room(-1.5, 0, 7.5, "hearthfolk_rug")
			b.room(-2.5, 0, b.far(), "hearthfolk_barrelstack")
			b.ivy('S', 9, 0, 0)
		},
		tops: func(b *houseBuild) {
			b.strip(b.courses()/3-1, "hoop")
			b.strip(2*b.courses()/3-1, "hoop")
		},
	},
	"the chandler's house": {
		trade: "chandler", dye: "chalk", wash: houseRose, box: "daisy", lantern: 8, sign: 9,
		things: func(b *houseBuild) {
			b.at('W', 10, 0, 0, "hearthfolk_diprack")
			b.at('W', 0.5, 0, 0.125, "hearthfolk_gift_wax")
			b.at('W', 1.5, 0, 0, "hearthfolk_gift_wax")
			b.at('W', 9, 0, 0.125, "hearthfolk_gift_candles")
			for _, a := range [2]float64{0.375, 8.375} {
				b.at('W', a, 9, 1, "hearthfolk_windowcandle")
			}
			b.at('S', 2, 0, 0, "hearthfolk_bed_lavender")
			b.at('S', 7, 0, 0, "hearthfolk_bed_lavender")
			b.at('C', b.chimneyAt, 0, 1, "log_pile")
			table := b.room(2, 0, 6, "hearthfolk_table")
			for i, x := range [...]int{2, 8, 14, 20} {
				b.on(table, "hearthfolk_windowcandle", x, 18, 10-3*(i&1))
			}
			b.on(table, houseMouse, 9, 18, 1)
			b.on(table, "hearthfolk_gift_candles", 24, 18, 6)
			b.room(-1.5, 0, 7.5, "hearthfolk_rug")
			b.room(-1.5, 0, b.far(), "hearthfolk_diprack")
		},
		tops: func(b *houseBuild) { b.strip(b.courses()-7, "wax") },
	},
	"the miller's house": {
		trade: "miller", dye: "woad", wash: houseMist, box: "daisy", lantern: 8, sign: 4,
		things: func(b *houseBuild) {
			b.at('N', 1, 0, 0, "hearthfolk_bed_wheat")
			b.at('N', 4, 0, 0, "hearthfolk_bed_wheat")
			b.at('N', 1, 0, 1.5, "hearthfolk_picket")
			b.at('N', 4, 0, 1.5, "hearthfolk_picket")
			mill := b.at('N', 8, 0, 1.5, "hearthfolk_gardenmill")
			b.on(mill, houseMouse, 12, 6, 17)
			b.at('W', 11.0, 4.5, 1, "hearthfolk_sackhoist")
			b.at('W', 9.5, 0, 0, "hearthyard_flour_sack")
			b.at('W', 10.5, 0, 0, "hearthyard_flour_sack")
			b.at('W', 10, 0, 0.875, "hearthyard_flour_sack")
			b.at('W', 12.25, 0, 0, "hearthyard_rope_coils")
			b.at('W', 0.5, 0, 0, "bench")
			table := b.room(2, 0, 6, "hearthfolk_table")
			b.on(table, "hearthfolk_gift_loaf", 16, 18, 4)
			b.on(table, "hearthyard_flour_sack", 1, 18, 3)
			b.room(4.25, 0, 7, "hearthfolk_stool")
			b.room(-1.5, 0, 7.5, "hearthfolk_rug")
			b.room(-2, 0, b.far(), "hearthyard_flour_sack")
			b.room(-1, 0, b.far(), "hearthyard_flour_sack")
			b.room(-1.5, 0, b.far()-0.875, "hearthyard_flour_sack")
			b.room(0.5, 0, b.far(), "barrel")
			b.ivy('E', 3.5, 0, 0)
		},
		tops: func(b *houseBuild) { b.strip(0, "flour"); b.strip(3, "flour"); b.onRidge(3, "weather_vane") },
	},
	"the potter's house": {
		trade: "potter", dye: "teal", wash: houseButter, round: true, box: "tulip", leaf: houseLeafLow, lantern: 4, sign: 9,
		things: func(b *houseBuild) {
			b.at('E', 12, 0, 0, "hearthfolk_bed_tulip")
			b.at('E', 12, 0, 1.5, "hearthfolk_shards")
			b.at('S', 1, 0, 0, "hearthfolk_potgarden")
			b.at('S', 6, 0, 0, "hearthfolk_potgarden")
			shelf := b.at('E', 1.5, 0, 0, "hearthfolk_potshelf")
			b.on(shelf, houseMouse, 9, 33, 6)
			b.at('S', 12, 0, 0, "hearthfolk_kiln")
			b.at('N', 4, 0, 0, "hearthfolk_gift_crate")
			b.at('N', 5.5, 0, 0, "hearthfolk_gift_pots")
			table := b.room(2.5, 0, 6, "hearthfolk_table")
			b.on(table, "hearthfolk_gift_pots", 2, 18, 4)
			b.on(table, "hearthfolk_gift_jug", 22, 18, 6)
			b.room(4.75, 0, 7, "hearthfolk_stool")
			b.room(-1.5, 0, 7.5, "hearthfolk_rug")
			b.room(-2.5, 0, b.far(), "hearthfolk_potshelf")
			b.ivy('W', 4, 0, 0)
		},
		tops: func(b *houseBuild) {
			for c := 1; c+4 <= b.courses(); c += 9 {
				b.strip(c, "glaze")
			}
			b.onRidge(b.p.slope(b.p.slopes()[0]).long-3, "hearthfolk_ridgepot")
		},
	},
	"the mason's house": {
		trade: "mason", dye: "moss", wash: houseMist, box: "herb", lantern: 8, sign: 9, foot: &houseMasonFoot,
		things: func(b *houseBuild) {
			b.at('N', 3, 0, 0, "hearthfolk_bed_cabbage")
			b.at('N', 8, 0, 0, "hearthfolk_bed_cabbage")
			b.at('E', 10.5, 0, 0.75, "hearthfolk_mousestatue")
			b.at('E', 9.25, 0, 1.5, houseMouse)
			blocks := b.at('E', 0.5, 0, 0, "hearthfolk_stoneblocks")
			b.on(blocks, "hearthfolk_gift_jug", 26, 28, 6)
			b.at('C', b.chimneyAt, 0, 1, "log_pile")
			b.at('S', 3, 0, 0, "bench")
			table := b.room(2.5, 0, 6, "hearthfolk_table")
			b.on(table, "hearthfolk_gift_loaf", 10, 18, 4)
			b.room(4.75, 0, 7, "hearthfolk_stool")
			b.room(-1.5, 0, 7.5, "hearthfolk_rug")
			b.room(-2, 0, b.far(), "hearthfolk_stoneblocks")
			b.room(1, 1.75, b.far(), "hearthfolk_toolrail")
			b.ivy('S', 10, 0, 0)
		},
		tops: func(b *houseBuild) {
			for c := 4; c < b.courses()-1; c += 4 {
				b.strip(c, "course")
			}
		},
	},
	"the roper's house": {
		trade: "roper", dye: "madder", wash: houseCream, round: true, box: "marigold", lantern: 8, sign: 4,
		things: func(b *houseBuild) {
			b.at('N', 4, 0, 0, "hearthfolk_bed_flax")
			b.at('N', 7.5, 0, 0, "hearthfolk_bed_flax")
			b.at('E', 10, 3.375, 0.25, "hearthfolk_swing_ropes")
			b.at('E', 10, 0.75, 0.25, "hearthfolk_swing_seat")
			var walk houseItem
			for i := 0; i < 4; i++ {
				it := b.at('S', float64(1+3*i), 0, 0.5, "hearthfolk_ropewalk")
				if i == 1 {
					walk = it
				}
			}
			b.at('S', 0.5, 0, 0.5, "hearthfolk_ropewalk_post")
			b.at('S', 13, 0, 0.5, "hearthfolk_ropewalk_post")
			b.on(walk, houseMouse, 26, 30, 1)
			b.at('E', 0.5, 0, 0, "hearthfolk_coils")
			b.at('E', 2.25, 0, 0, "hearthyard_rope_coils")
			table := b.room(2.5, 0, 6, "hearthfolk_table")
			b.on(table, "hearthyard_rope_coils", 6, 18, 2)
			b.room(4.75, 0, 7, "hearthfolk_stool")
			b.room(-1.5, 0, 7.5, "hearthfolk_rug")
			b.room(-2, 0, b.far(), "hearthfolk_coils")
			b.room(0, 0, b.far(), "hearthyard_rope_coils")
			b.ivy('W', 3, 0, 0)
		},
	},
	"the herbalist's house": {
		trade: "herbalist", dye: "moss", wash: houseSage, box: "herb", lantern: 8, sign: 4,
		things: func(b *houseBuild) {
			b.at('N', 1, 0, 0, "hearthfolk_bed_herb")
			b.at('N', 5, 0, 0, "hearthfolk_bed_herb")
			b.at('N', 9, 0, 0, "hearthfolk_bed_lavender")
			cabbage := b.at('S', 2, 0, 0, "hearthfolk_bed_cabbage")
			b.on(cabbage, houseMouse, 12, 1, 9)
			b.at('S', 7, 0, 0, "hearthfolk_bed_herb")
			b.at('S', 11, 0, 0, "hearthfolk_gift_pots")
			b.at('E', 9.5, 4.5, 0.25, "hearthfolk_dryingherbs")
			b.at('E', 0.5, 4.5, 0.25, "hearthfolk_dryingherbs")
			b.at('E', 11, 0, 0, "hearthfolk_still")
			b.at('E', 0.75, 0, 0, "fern")
			b.at('C', b.chimneyAt, 2, 1, "ivy_climb")
			b.at('C', b.chimneyAt+0.75, 4, 1, "ivy_climb")
			b.at('C', b.chimneyAt+0.25, 7, 1, "ivy_climb")
			b.at('C', b.chimneyAt+0.5, 9.5, 1, "ivy_patch")
			b.at('C', b.chimneyAt+3, 1, 0, "ivy_climb")
			b.at('C', b.chimneyAt+3, 3.25, 0, "ivy_patch")
			b.at('S', 12.5, 0, 0, "ivy_climb")
			b.at('S', 12.25, 3, 0, "ivy_climb")
			b.at('S', 12, 7.5, 1, "ivy_drape")
			b.at('N', 12.5, 0, 0, "ivy_climb")
			table := b.room(2.5, 0, 6, "hearthfolk_table")
			b.on(table, "hearthfolk_gift_pots", 2, 18, 4)
			b.on(table, "hearthfolk_gift_honey", 24, 18, 6)
			b.room(-1.5, 0, 7.5, "hearthfolk_rug")
			b.room(-1.25, 2, b.far(), "hearthfolk_dryingherbs")
		},
		tops: func(b *houseBuild) {
			b.strip(0, "moss")
			for i, at := range [...][2]int{{20, 5}, {110, 8}, {190, 6}, {60, 14}, {150, 17}} {
				b.picture('N', at[0]+4*i, at[1], "moss")
			}
		},
	},
	"the scribe's house": {
		trade: "scribe", dye: "plum", wash: houseCream, box: "lavender", lantern: 8, sign: 4,
		things: func(b *houseBuild) {
			b.at('E', 10, 0, 0, "hearthfolk_bed_lavender")
			b.at('N', 5, 0, 0, "bench")
			b.at('E', 9.5, 4.75, 0.25, "hearthfolk_pageline")
			desk := b.at('E', 0.5, 0, 0, "hearthfolk_writingdesk")
			b.on(desk, houseMouse, 4, 21, 0)
			b.at('E', 2.75, 0, 0.5, "hearthfolk_stool")
			b.room(-1.25, 0, 7, "hearthfolk_bookstack")
			table := b.room(2.5, 0, 6, "hearthfolk_table")
			b.on(table, "hearthfolk_gift_candles", 4, 18, 6)
			b.room(4.75, 0, 7, "hearthfolk_stool")
			b.room(1.5, 0, 9, "hearthfolk_rug")
			b.room(-3, 0, b.far(), "hearthfolk_bookstack")
			b.room(0, 0, b.far(), "hearthfolk_bookstack")
			b.ivy('W', 9, 0, 0)
			b.at('S', 2, 0, 0, "hearthfolk_bed_daisy")
		},
		tops: func(b *houseBuild) {
			for c := 3; c+4 <= b.courses(); c += 7 {
				b.strip(c, "script")
			}
			b.onRidge(3, "weather_vane")
		},
	},
	"the fletcher's house": {
		trade: "fletcher", dye: "moss", wash: houseButter, box: "tulip", lantern: 8, sign: 4,
		things: func(b *houseBuild) {
			b.at('S', 1, 0, 0, "hearthfolk_bed_marigold")
			b.at('S', 4.5, 0, 1.5, "hearthfolk_picket")
			b.at('S', 8.5, 0, 1.5, "hearthfolk_target")
			b.at('S', 9.25, 0, 0.75, houseMouse)
			b.at('E', 9.5, 0, 0, "hearthfolk_arrowbin")
			b.at('E', 11.5, 0, 0.125, "hearthfolk_gift_skeins")
			b.at('E', 0.5, 2, 0, "hearthfolk_bowrack")
			b.at('E', 0.75, 0, 0, "hearthfolk_arrowbin")
			table := b.room(2, 0, 6, "hearthfolk_table")
			b.on(table, "hearthfolk_gift_skeins", 10, 18, 4)
			b.room(4.25, 0, 7, "hearthfolk_stool")
			b.room(-1.5, 0, 7.5, "hearthfolk_rug")
			b.room(-1, 1.75, b.far(), "hearthfolk_bowrack")
			b.ivy('W', 4, 0, 0)
			b.at('N', 2, 0, 0, "hearthfolk_bed_marigold")
		},
		tops: func(b *houseBuild) {
			for _, side := range b.p.slopes() {
				for a := 4; a+56 <= b.p.slope(side).long*detail.Voxels; a += 80 {
					for _, c := range [2]int{4, 14} {
						b.picture(houseLetter(side), a, c, "chevron")
					}
				}
			}
		},
	},
	"the tanner's house": {
		trade: "tanner", dye: "oak", wash: houseCream, round: true, box: "marigold", lantern: 8, sign: 4,
		things: func(b *houseBuild) {
			b.at('E', 10, 0, 0.25, "hearthfolk_giantboot")
			row := b.at('E', 0.25, 0, 0, "hearthfolk_bootrow")
			b.on(row, houseMouse, 8, 12, 2)
			b.at('N', 8.25, 2, 0, "hearthfolk_beltrail")
			b.at('S', 5.5, 0, 0.25, "bucket")
			b.at('S', 8, 0, 0, "hearthfolk_bed_marigold")
			b.at('S', 1.5, 0, 0, "hearthfolk_bed_marigold")
			b.at('C', b.chimneyAt, 0, 1, "log_pile")
			table := b.room(2, 0, 6, "hearthfolk_table")
			b.on(table, "hearthfolk_gift_loaf", 10, 18, 4)
			b.room(4.25, 0, 7, "hearthfolk_stool")
			b.room(-1.5, 0, 7.5, "hearthfolk_rug")
			b.room(-2, 0, b.far(), "hearthfolk_bootrow")
			b.ivy('C', b.chimneyAt+0.25, 1.5, 1)
		},
		tops: func(b *houseBuild) {
			for i, side := range b.p.slopes() {
				for _, at := range [...][2]int{{24, 4}, {140, 12}, {76, 21}} {
					b.picture(houseLetter(side), at[0]+40*i, at[1], "patch")
				}
			}
		},
	},
	"the healer's house": {
		trade: "healer", dye: "chalk", wash: houseRose, round: true, box: "lavender", leaf: houseLeafLow, lantern: 4, sign: 9,
		things: func(b *houseBuild) {
			b.at('N', 1, 0, 0, "hearthfolk_bed_lavender")
			b.at('S', 2, 0, 0, "hearthfolk_bed_herb")
			b.at('S', 7, 0, 0, "hearthfolk_bed_daisy")
			b.at('W', 14.75, 0, 0, "hearthfolk_roseclimb")
			b.at('W', 0, 0, 0, "hearthfolk_roseclimb")
			bench := b.at('W', 11, 0, 0, "hearthfolk_waitbench")
			b.on(bench, "hearthfolk_mouse_bandaged", 24, 11, 4)
			b.at('C', b.chimneyAt, 0, 1, "hearthfolk_kettle")
			b.at('W', 2.25, 0, 0, "bench")
			honey := b.at('W', 13.75, 0, 0.25, "hearthfolk_gift_honey")
			_ = honey
			table := b.room(2.5, 0, 6, "hearthfolk_table")
			b.on(table, "hearthfolk_gift_honey", 6, 18, 6)
			b.on(table, "hearthfolk_gift_jug", 18, 18, 6)
			b.room(-1.5, 0, 7.5, "hearthfolk_rug")
			b.room(-4, 0, b.far(), "hearthfolk_cot")
		},
		tops: func(b *houseBuild) {
			b.picture('S', 136, 14, "heart")
			b.picture('N', 72, 14, "heart")
			b.picture('N', 200, 14, "heart")
			b.onRidge(3, "weather_vane")
		},
	},
	"the carpenter's house": {
		trade: "carpenter", dye: "teal", wash: houseCream, box: "daisy", lantern: 8, sign: 4,
		things: func(b *houseBuild) {
			b.at('N', 2, 0, 0, "hearthfolk_bed_cabbage")
			birds := b.at('N', 9, 0, 1, "hearthfolk_birdhouses")
			b.on(birds, houseMouse, 11, 61, 7)
			b.at('W', 10, 0, 0.75, "hearthfolk_sawhorse")
			b.at('S', 2, 0, 0, "hearthfolk_plankstack")
			b.at('S', 8, 0, 0, "hearthfolk_plankstack")
			b.at('W', 0.5, 0, 0, "hearthfolk_leanshutter")
			b.at('W', 9, 0, 0.25, "bucket")
			b.at('W', 1.5, 0, 0, "bench")
			b.p.bare[1] = true
			b.at('E', 6, 0, 0, "hearthfolk_ladder")
			b.at('E', 7.25, 0, 0.25, "keepext_paint_tin")
			b.room(2.5, 0, 6, "hearthfolk_table")
			b.room(4.75, 0, 7.25, "hearthfolk_stool")
			b.room(-3, 0, 6.5, "hearthfolk_stool")
			b.room(-3.75, 0, 7.75, "hearthfolk_stool")
			b.room(-1.5, 0, 7.5, "hearthfolk_rug")
			b.room(-2, 0, b.far(), "hearthfolk_plankstack")
		},
		tops: func(b *houseBuild) {
			b.picture('S', 40, 0, "boards")
			b.picture('S', 88, 3, "boards")
			s := b.p.slope(4)
			b.lay(s, b.p.top(s, 4, 1), 60, b.p.houseSurface(4)+4, 18, "hearthfolk_tilestack")
		},
	},
	"the beekeeper's house": {
		trade: "beekeeper", dye: "weld", wash: houseButter, round: true, box: "lavender", lantern: 8, sign: 9,
		things: func(b *houseBuild) {
			b.at('E', 1, 0, 0, "hearthfolk_bed_sunflower")
			b.at('E', 5, 0, 0, "hearthfolk_bed_sunflower")
			b.at('E', 9, 0, 0, "hearthfolk_bed_lavender")
			b.at('N', 2, 0, 0, "hearthfolk_bed_daisy")
			b.at('N', 7, 0, 0, "hearthfolk_bed_lavender")
			b.at('S', 1, 0, 0, "hearthfolk_skeps")
			skeps := b.at('S', 6, 0, 0, "hearthfolk_skeps")
			b.on(skeps, houseMouse, 20, 33, 5)
			b.at('S', 2, 2.5, 1.5, "hearthfolk_bees")
			b.at('S', 7, 2.75, 1.5, "hearthfolk_bees")
			b.at('W', 10.5, 2.5, 1.25, "hearthfolk_bees")
			b.at('W', 9.5, 0, 0, "hearthfolk_bed_sunflower")
			b.at('W', 0.5, 0, 0, "hearthfolk_bed_lavender")
			b.at('S', 11, 0, 0, "hearthfolk_gift_wax")
			table := b.room(2.5, 0, 6, "hearthfolk_table")
			for i := 0; i < 3; i++ {
				b.on(table, "hearthfolk_gift_honey", 3+10*i, 18, 6)
			}
			b.room(4.75, 0, 7, "hearthfolk_stool")
			b.room(-1.5, 0, 7.5, "hearthfolk_rug")
			b.room(-0.5, 2, b.far(), "hearthfolk_beehat")
		},
		tops: func(b *houseBuild) {
			for _, side := range b.p.slopes() {
				l := houseLetter(side)
				// A comb of six-sided cells, each on the shoulders of two.
				for i := 0; 16+36*i+48 <= b.p.slope(side).long*detail.Voxels; i++ {
					for c := 4 + 3*(i&1); c < 14; c += 6 {
						b.picture(l, 16+36*i, c, "comb")
					}
				}
				for _, at := range [...][2]int{{56, 8}, {128, 14}, {164, 5}} {
					b.picture(l, at[0], at[1], "comb_full")
				}
			}
		},
	},
}
