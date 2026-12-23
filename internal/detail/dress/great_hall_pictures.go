package dress

import (
	"github.com/TysonLabs/emberkeep/internal/detail"
	"github.com/TysonLabs/emberkeep/internal/keep"
)

// The pictures that are not glass: the map on the ceiling and its signs,
// the tapestries, the pillars' beasts, the rugs, and what is drawn on the
// hidden rooms' walls.

// greatSigns are the twelve signs, one a hidden room, by the room's id:
// on the ceiling beside the room's star, and on the room's own back wall.
// Nobody tells a keeper that they are the same.
var greatSigns = map[string]*greatArt{
	"herb_nook":             greatRows("...GG...", "..GGGG..", ".GGGGGG.", ".GGGGGG.", "..GGGG..", "...GG...", "...G....", "..G....."),
	"root_store":            greatRows("...G.G..", "....G...", "..GGGG..", ".GGGGGG.", ".GGGGGG.", "..GGGG..", "...GG...", "...G...."),
	"quartermaster_store":   greatRows("..GGGG..", ".G....G.", "G.G..G.G", "G......G", "G......G", "G.G..G.G", ".G....G.", "..GGGG.."),
	"captains_strongroom":   greatRows("G..GG..G", "G.GGGG.G", "GGGGGGGG", "GGGGGGGG", "G......G", "G.G..G.G", "GG.GG.GG", ".GGGGGG."),
	"reading_nook":          greatRows("........", "GGG..GGG", "G..GG..G", "G..GG..G", "G..GG..G", "G..GG..G", "GGGGGGGG", "...GG..."),
	"locked_stacks":         greatRows(".GGGGGG.", ".G....G.", ".G.GG.G.", ".G.GG.GG", ".G....GG", ".G.GG.G.", ".G....G.", ".GGGGGG."),
	"cold_furnace":          greatRows("...GG...", "G..GG..G", ".GGGGGG.", "GGG..GGG", "GGG..GGG", ".GGGGGG.", "G..GG..G", "...GG..."),
	"smiths_vault":          greatRows(".GGGGGG.", ".GGGGGG.", ".GGGGGG.", "...GG...", "...GG...", "...GG...", "...GG...", "...GG..."),
	"bell_ringers_hideaway": greatRows("...GG...", "..GGGG..", "..GGGG..", ".GGGGGG.", ".GGGGGG.", "GGGGGGGG", "...GG...", "........"),
	"scribes_cell":          greatRows("......GG", ".....GG.", "....GG..", "...GG...", "..GG....", ".GG.....", "G.......", "........"),
	"ember_shrine":          greatRows("...G....", "...GG...", "..GGGG..", ".GG.GGG.", ".G...GG.", ".GG.GG..", "..GGG...", "........"),
	"giants_toy_room":       greatRows("GG....GG", "GGGGGGGG", ".GGGGGG.", ".G.GG.G.", ".GGGGGG.", ".GG..GG.", ".GGGGGG.", "..GGGG.."),
}

// greatSignOf gives a room's sign: a plain star for a room that has none.
func greatSignOf(id string) *greatArt {
	if a := greatSigns[id]; a != nil {
		return a
	}
	return greatRows("........", "...GG...", "...GG...", ".GGGGGG.", ".GGGGGG.", "...GG...", "...GG...", "........")
}

// The map on the Great Hall's ceiling is the Keep itself, one tenth of
// its size: its three rings of walls then fit between the hall's walls.
const greatMapScale = 10

// greatStarMap draws the ceiling: wide by deep blocks. The night, with a
// moon and a sun either side, and in the middle the Keep from above: the
// lines of its three rings of walls, its towers, and a star where each
// hidden room really is.
func greatStarMap(p *keep.Plan, wide, deep int) *greatArt {
	w, h := wide*4, deep*4
	a := greatNewArt(w, h, 'n')
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			if detail.Hash(x/16, 0, y/16, greatSaltStar)%5 == 0 {
				a.set(x, y, 'N')
			}
		}
	}
	// at gives the stitch over a place of the plan.
	at := func(x, z int) (int, int) {
		return w/2 + fdiv(4*x, greatMapScale), h/2 + fdiv(4*z, greatMapScale)
	}
	// Small stars first, by a hash; what is drawn after covers some.
	for i := 0; i < 330; i++ {
		k := detail.Hash(i, 1, 0, greatSaltStar)
		a.set(int(k%uint32(w)), int(k>>12%uint32(h)), 'L')
	}
	for i, wall := range p.Walls {
		if i > 2 {
			break
		}
		k := byte('g')
		if i == 2 {
			k = 'G'
		}
		for j := range wall.Points {
			if j == len(wall.Points)-1 && wall.Open {
				break
			}
			q := wall.Points[(j+1)%len(wall.Points)]
			x0, y0 := at(wall.Points[j][0], wall.Points[j][1])
			x1, y1 := at(q[0], q[1])
			a.line(x0, y0, x1, y1, k)
		}
	}
	for _, t := range p.Towers {
		x, y := at(t.At[0], t.At[1])
		switch {
		case t.Roof == keep.RoofBrazier:
			for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}, {1, 1}, {-1, -1}, {1, -1}, {-1, 1}} {
				a.line(x, y, x+7*d[0], y+7*d[1], 'f')
			}
			a.disc(2*x+1, 2*y+1, 9, 'f')
			a.disc(2*x+1, 2*y+1, 5, 'F')
		case t.Radius > 6:
			a.rect(x-1, y-1, 2, 2, 'G')
		}
	}
	if p.Secrets != nil {
		for i := range p.Secrets.Rooms {
			r := &p.Secrets.Rooms[i]
			x0, _, z0, x1, _, z1 := r.Inside()
			x, y := at((x0+x1)/2, (z0+z1)/2)
			a.rect(x-6, y-5, 17, 10, 'N')
			a.rect(x-4, y-1, 6, 2, '*')
			a.rect(x-2, y-3, 2, 6, '*')
			a.rect(x-3, y-2, 4, 4, '*')
			a.draw(greatSignOf(r.ID), x+3, y-4, 1)
		}
	}
	// The moon to the west and the sun to the east, over the tables.
	mx, my := w/2-140, h/2
	a.disc(2*mx, 2*my, 38, 'L')
	a.disc(2*mx+16, 2*my-8, 32, 'n')
	sx := w/2 + 140
	for i := 0; i < 8; i++ {
		d := [][2]int{{1, 0}, {1, 1}, {0, 1}, {-1, 1}, {-1, 0}, {-1, -1}, {0, -1}, {1, -1}}[i]
		n := 22
		if i%2 == 1 {
			n = 15
		}
		a.line(sx, my, sx+n*d[0], my+n*d[1], 'G')
		a.line(sx+1, my, sx+1+n*d[0], my+n*d[1], 'G')
	}
	a.disc(2*sx, 2*my, 22, 'm')
	a.disc(2*sx, 2*my, 16, 'G')
	a.rect(sx-4, my-3, 2, 2, 'O')
	a.rect(sx+2, my-3, 2, 2, 'O')
	a.rect(sx-3, my+3, 6, 1, 'O')
	a.set(sx-4, my+2, 'O')
	a.set(sx+3, my+2, 'O')
	// The border of oak, with teeth of gold.
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			in := min(x, y, w-1-x, h-1-y)
			switch {
			case in < 6:
				a.set(x, y, 'o')
			case in < 8:
				a.set(x, y, 'g')
			}
			if in >= 2 && in < 4 && (x%8 < 2 && (y < 6 || y >= h-6) || y%8 < 2 && (x < 6 || x >= w-6)) {
				a.set(x, y, 'G')
			}
		}
	}
	return a
}

// greatBeasts are the eight beasts at a keeper's eye on the pillars, in
// gold, their ground cut one small cube deep.
var greatBeasts = []*greatArt{
	greatRows( // snail
		"____________",
		"____GGGGG___",
		"___GG___GG__",
		"__GG_GGG_GG_",
		"__G_GG_G__G_",
		"G_G_G_GG__GG",
		"G_G_GG____GG",
		"GGGG_GGGGGG_",
		"GkG__GGGGG__",
		"GGGGGGGGGGGG",
		"_GGGGGGGGGG_",
		"____________"),
	greatRows( // hare
		"_GG__GG_____",
		"_GG__GG_____",
		"_GG__GG_____",
		"_GGGGGG_____",
		"_GkGGGG_____",
		"_GGGGGG_____",
		"__GGGG______",
		"__GGGGGGGG__",
		"__GGGGGGGGG_",
		"__GGGGGGGGGG",
		"__GG__GGGGG_",
		"_GGG_GGGGG__"),
	greatRows( // frog
		"____________",
		"_GGG____GGG_",
		"_GkG____GkG_",
		"_GGGGGGGGGG_",
		"GGGGGGGGGGGG",
		"G__________G",
		"GGGGGGGGGGGG",
		"_GGGGGGGGGG_",
		"GGGGGGGGGGGG",
		"GG_GGGGGG_GG",
		"GG_G____G_GG",
		"GGGG____GGGG"),
	greatRows( // hedgehog
		"____________",
		"__G_G_G_G___",
		"_GGGGGGGGG__",
		"GGgGGgGGgGG_",
		"GGGGGGGGGGG_",
		"GgGGgGGgGGGG",
		"GGGGGGGGGGkG",
		"GgGGgGGGGGGG",
		"GGGGGGGGGGG_",
		"_GG__GG__G__",
		"____________",
		"____________"),
	greatRows( // owl
		"_GG______GG_",
		"_GGGGGGGGGG_",
		"_GGGGGGGGGG_",
		"_GkkGGGGkkG_",
		"_GkkGGGGkkG_",
		"_GGGG__GGGG_",
		"_GGGGGGGGGG_",
		"_GgGgGGgGgG_",
		"_GGgGggGgGG_",
		"_GgGgGGgGgG_",
		"__GGGGGGGG__",
		"___GG__GG___"),
	greatRows( // fish
		"____________",
		"____GGG_____",
		"___GGGGG____",
		"_GGGGGGGG__G",
		"GGGGGgGgGGGG",
		"GkGGgGgGGGGG",
		"GGGGGgGgGGG_",
		"GGGGgGgGGGGG",
		"_GGGGGGGG_GG",
		"___GGGGG___G",
		"____GG______",
		"____________"),
	greatRows( // bee
		"___GG__GG___",
		"__GGGGGGGG__",
		"__GGGGGGGG__",
		"___GGGGGG___",
		"_GGkkGGkkGG_",
		"GGGkkGGkkGGG",
		"GkGkkGGkkGG_",
		"GGGkkGGkkGGG",
		"_GGkkGGkkGG_",
		"____________",
		"____________",
		"____________"),
	greatRows( // hound
		"_GGG________",
		"GGGGG_______",
		"GkGGGG____G_",
		"GGGGGG____G_",
		"_GGGGG____GG",
		"___GGGGGGGG_",
		"___GGGGGGGG_",
		"___GGGGGGGG_",
		"___GGGGGGGG_",
		"___GG___GG__",
		"___GG___GG__",
		"___GG___GG__"),
}

// greatHanging is a tapestry's ground: linen in a frame of red and gold.
func greatHanging() *greatArt {
	a := greatNewArt(32, 40, 'R')
	a.rect(1, 1, 30, 38, 'g')
	a.rect(2, 2, 28, 36, 'L')
	return a
}

// greatWoven is somebody in wool, a head and a robe, for the tapestries.
func greatWoven(a *greatArt, x, y int, hair, robe byte) {
	a.draw(greatRows(
		".hhhh.",
		"hhhhhh",
		"hSSSSh",
		"hkSSkh",
		".SSSS.",
		".hhhh.",
		"xxxxxx",
		"xxxxxx",
	).dye("h"+string(hair), "x"+string(robe)), x, y, 1)
}

var greatTapestries = []func() *greatArt{
	func() *greatArt { // the garden
		a := greatHanging()
		a.rect(2, 2, 28, 10, 'b')
		a.disc(48, 12, 8, 'm')
		a.rect(2, 26, 28, 12, 'v')
		for i := 0; i < 4; i++ {
			a.rect(2, 28+3*i, 28, 1, 'o')
		}
		a.rect(5, 12, 2, 20, 'v')
		a.disc(12, 24, 8, 'r')
		a.disc(12, 24, 3, 'm')
		a.rect(24, 16, 2, 14, 'v')
		a.disc(50, 28, 7, 'p')
		a.disc(50, 28, 3, 'm')
		greatWoven(a, 13, 13, 'o', 't')
		a.rect(12, 21, 8, 10, 't')
		a.rect(10, 21, 2, 6, 't')
		a.rect(20, 20, 3, 2, 't')
		a.rect(21, 22, 5, 4, 'K')
		return a
	},
	func() *greatArt { // the first bell
		a := greatHanging()
		a.rect(2, 2, 28, 36, 'n')
		for i := 0; i < 14; i++ {
			a.set(3+(i*9)%26, 3+(i*5)%18, 'l')
		}
		a.rect(7, 6, 18, 2, 'o')
		a.rect(7, 8, 2, 22, 'o')
		a.rect(23, 8, 2, 22, 'o')
		a.rect(14, 8, 4, 2, 'g')
		a.rect(13, 10, 6, 4, 'G')
		a.rect(12, 14, 8, 4, 'G')
		a.rect(11, 18, 10, 2, 'm')
		a.rect(15, 20, 2, 2, 'g')
		a.rect(2, 30, 28, 8, 'v')
		greatWoven(a, 3, 24, 'K', 'r')
		greatWoven(a, 23, 24, 'o', 'p')
		a.rect(15, 22, 1, 6, 'l')
		greatWoven(a, 13, 27, 'm', 't')
		a.rect(3, 32, 6, 5, 'r')
		a.rect(23, 32, 6, 5, 'p')
		a.rect(13, 35, 6, 3, 't')
		return a
	},
	func() *greatArt { // the forge
		a := greatHanging()
		a.rect(2, 2, 28, 28, 'a')
		a.rect(2, 30, 28, 8, 'o')
		a.rect(3, 10, 9, 20, 'K')
		a.rect(5, 18, 5, 12, 'k')
		a.rect(5, 24, 5, 6, 'r')
		a.rect(6, 22, 3, 5, 'm')
		a.rect(5, 2, 5, 8, 'K')
		greatWoven(a, 17, 11, 'k', 'c')
		a.rect(16, 19, 8, 13, 'c')
		a.rect(24, 9, 2, 12, 'c')
		a.rect(22, 6, 7, 4, 'l')
		a.rect(13, 27, 8, 2, 'l')
		a.rect(15, 29, 4, 5, 'l')
		a.rect(14, 26, 4, 1, 'm')
		a.set(13, 23, 'm')
		a.set(19, 24, 'm')
		a.set(12, 20, 'm')
		return a
	},
	func() *greatArt { // the harvest supper: this very hall
		a := greatHanging()
		a.rect(2, 2, 28, 18, 'n')
		a.rect(5, 5, 3, 9, 'm')
		a.rect(14, 5, 3, 9, 'm')
		a.rect(23, 5, 3, 9, 'm')
		for i, c := range []string{"or", "Kt", "mp", "kv"} {
			greatWoven(a, 3+7*i, 15+i%2, c[0], c[1])
		}
		a.rect(2, 23, 28, 3, 'c')
		a.rect(2, 26, 28, 5, 'r')
		a.rect(2, 31, 28, 7, 'o')
		for i := 0; i < 7; i++ {
			a.rect(3+4*i, 28, 2, 2, 'm')
		}
		a.rect(5, 21, 4, 2, 'l')
		a.rect(13, 20, 5, 3, 'm')
		a.rect(23, 21, 4, 2, 'r')
		greatWoven(a, 13, 30, 'm', 't')
		return a
	},
}

// greatPortrait hangs over the west fire: three giants, and a very small
// keeper on one's knee.
func greatPortrait() *greatArt {
	a := greatNewArt(20, 16, 'G')
	a.rect(1, 1, 18, 14, 'g')
	a.rect(2, 2, 16, 12, 't')
	greatWoven(a, 2, 4, 'o', 'r')
	greatWoven(a, 7, 2, 'K', 'p')
	greatWoven(a, 12, 4, 'm', 'n')
	a.rect(7, 10, 6, 4, 'p')
	a.rect(2, 12, 5, 2, 'r')
	a.rect(13, 12, 5, 2, 'n')
	a.draw(greatRows("oo", "SS", "ll", "ll"), 9, 9, 1)
	return a
}

// greatDiamonds is a band of gold and teal diamonds, two blocks to a
// pair, n blocks long.
func greatDiamonds(n int) *greatArt {
	a := greatNewArt(4*n, 4, '.')
	gold := greatRows("..GG..", ".GGGG.", ".GGGG.", "..GG..")
	for i := 0; i < n/2; i++ {
		d := gold
		if i%2 == 1 {
			d = gold.dye("Gt")
		}
		a.draw(d, 8*i+1, 0, 1)
	}
	return a
}

// greatDoorLeaf is one folded leaf of the great door, three blocks wide:
// boards on end, iron straps, a giant's ring, and at a keeper's height a
// small hatch with its own latch, the door in the door.
func greatDoorLeaf(high int) *greatArt {
	a := greatNewArt(12, 4*high, 'd')
	for y := 0; y < a.high; y++ {
		for x := 0; x < 12; x += 3 {
			a.set(x, y, 'D')
		}
	}
	for i := 0; i < 5; i++ {
		y := a.high - 12 - i*(a.high-18)/4
		a.rect(0, y, 12, 2, 'k')
		a.set(2, y, 'K')
		a.set(9, y, 'K')
	}
	ring := a.high - 64
	a.rect(4, ring, 5, 6, 'k')
	a.rect(5, ring+1, 3, 4, 'd')
	a.rect(5, ring-1, 3, 2, 'K')
	f := a.high - 11
	a.rect(2, f, 8, 11, 'D')
	a.rect(3, f+1, 6, 10, 'c')
	a.rect(3, f+4, 3, 3, 'm') // a patch
	a.set(8, f+6, 'G')
	return a
}

// greatDoorKey has boards on end for the door.
var greatDoorKey = func() greatKey {
	k := greatCloth
	k['d'], k['D'], k['k'] = greatOakUp, greatOakDarkUp, detail.Iron
	return k
}()

// greatRug is a round rug of n stitches across in rings of three colours,
// with a small picture in its middle or none.
func greatRug(n int, colours string, mid *greatArt) *greatArt {
	a := greatNewArt(n, n, '.')
	for i, r := 0, n; r > n/4; i, r = i+1, r-max(3, n/7) {
		a.disc(n, n, r, colours[i%len(colours)])
	}
	if mid != nil {
		a.draw(mid, (n-mid.wide)/2, (n-mid.high)/2, 1)
	}
	return a
}

// greatSpiral is a rug that winds in on itself, of two colours.
func greatSpiral(n int, one, two byte) *greatArt {
	a := greatNewArt(n, n, '.')
	a.disc(n, n, n, one)
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			dx, dy := 2*x+1-n, 2*y+1-n
			if a.at(x, y) == '.' {
				continue
			}
			// The way round in eighths, and the way out in rings of four.
			way := 0
			if dy > 0 {
				way = 4
			}
			if (dx < 0) != (dy > 0) {
				way += 2
			}
			if (iabs(dx) > iabs(dy)) != (way%4 == 2) {
				way++
			}
			r := 0
			for (r+1)*(r+1) <= dx*dx+dy*dy {
				r++
			}
			if (r+way*3/2)/6%2 == 0 {
				a.set(x, y, two)
			}
		}
	}
	return a
}

var (
	greatCompass = greatRows(
		".....rr.....",
		".....rr.....",
		"....rrrr....",
		"....rrrr....",
		"..llrrrrll..",
		"llllllllllll",
		"llllllllllll",
		"..llnnnnll..",
		"....nnnn....",
		"....nnnn....",
		".....nn.....",
		".....nn.....")
	greatIsland = greatRows(
		"..vvvv......",
		".vvvvvvv....",
		"vvvvVVvvv...",
		"vvVVKKVvvv..",
		"vVVKKKKVvv..",
		"vvVKKKKVvvv.",
		"vvvVKKVVvvm.",
		".vvvVVvvvmm.",
		"..vvvvvvmm..",
		"...mvvvm....",
		"....mm......",
		"............")
	greatBubbles = greatRows(
		"...lll......",
		"..l...l.....",
		"..l.l.l..ll.",
		"..l...l.l..l",
		"...lll..l..l",
		".........ll.",
		"..lll.......",
		".l...l......",
		".l.l.l......",
		".l...l......",
		"..lll.......",
		"............")
)

// Pictures on the hidden rooms' walls, and in the towers.
var (
	greatHeights = func() *greatArt { // a giant child's height, year by year
		a := greatNewArt(12, 28, '.')
		a.rect(5, 0, 1, 28, 'w')
		for i, y := range []int{1, 4, 7, 11, 15, 18, 21} {
			a.rect(3, y, 5, 1, 'w')
			if i%2 == 0 {
				a.set(9, y, 'm')
			}
		}
		// and one keeper, who wished to be measured too
		a.rect(8, 17, 3, 1, 'r')
		a.draw(greatRows("oo", "SS", "rr", "rr"), 9, 23, 1)
		return a
	}()
	greatBlot = greatRows( // the blot somebody turned into an elephant
		"....kkkkkk......",
		"..kkkkkkkkkkk...",
		".kkkkkkkkkkkkkk.",
		".kkkkkkkkklkkkkk",
		".kkkkkkkkkkkkkkk",
		"k.kkkkkkkkkkk.kk",
		"k.kkkkkkkkkk..kk",
		"..kkkkkkkkkk.lkk",
		"..kkk.kkk.kk..kk",
		"..kkk.kkk.kk..k.",
		"..kkk.kkk.kk.kk.",
		"................")
	greatABC = greatRows(
		"..rr....ttt....mmm.",
		".r..r...t..t..m...m",
		".r..r...t..t..m....",
		".rrrr...ttt...m....",
		".r..r...t..t..m....",
		".r..r...t..t..m...m",
		".r..r...ttt....mmm.")
	greatFrogs = greatRows( // how a frog grows up
		"llllllllllllllllllll",
		"lkkllllllllllllvlvll",
		"lkkllkkkllvvllvvvvvl",
		"llllkkkkkvvvvlvkvkvl",
		"llllkkkllvkvkvvvvvvl",
		"llllllllllvvllvllvll",
		"llllllllllllllllllll")
	greatFrost = greatRows(
		"......w.........w.......",
		".....www.......www......",
		"..w...w...w.w...w...w...",
		".www..w..wwwww..w..www..",
		"..w.wwwww.w.w.wwwww.w...",
		"..www.w.www.www.w.www...",
		".wwwwwwwwwwwwwwwwwwwwww.",
		"wwwwwwwwwwwwwwwwwwwwwwww")
	greatPaintings = []*greatArt{
		greatRows("GGGGGGGG", "GbbbbbbG", "GbmmbbbG", "GbbbvvbG", "GvvvvvvG", "GGGGGGGG"),
		greatRows("GGGGGGGG", "GnnrrnlG", "GnnrrnnG", "GnnKKnnG", "GnnKmnnG", "GvvKKvvG", "GGGGGGGG"), // this very tower
		greatRows("GGGGGG", "GlrrlG", "GrmmrG", "GlrrlG", "GllvlG", "GllvlG", "GGGGGG"),
	}
	greatClockFace = greatRows( // every clock says supper time
		"..GGGGGG..",
		".GllkkllG.",
		"GlllkklllG",
		"GlllkklllG",
		"GkllkkllkG",
		"GllllllllG",
		"GlllrrlllG",
		"GlllrrlllG",
		".GllrrllG.",
		"..GGGGGG..")
	greatChart = func() *greatArt { // the island on a wall
		a := greatNewArt(16, 16, 'o')
		a.rect(1, 1, 14, 14, 'b')
		a.draw(greatIsland, 2, 2, 1)
		a.set(12, 12, 'r')
		return a
	}()
	greatMedals = greatRows(
		"rr..tt..mm..",
		"rr..tt..mm..",
		".r...t...m..",
		"GGG.KKK.GGG.",
		"GkG.KkK.GkG.",
		"GGG.KKK.GGG.")
	greatLoomCloth = func() *greatArt { // a cloth half woven
		a := greatNewArt(20, 24, '.')
		a.rect(0, 0, 20, 2, 'o')
		a.rect(0, 0, 2, 24, 'o')
		a.rect(18, 0, 2, 24, 'o')
		for x := 3; x < 17; x += 2 {
			a.rect(x, 2, 1, 9, 'l')
		}
		for i := 0; i < 13; i++ {
			a.rect(2, 10+i, 16, 1, "rmvtnp"[i/2%6])
		}
		a.rect(5, 14, 4, 4, 'l')
		a.rect(11, 14, 4, 4, 'l')
		a.rect(0, 23, 20, 1, 'o')
		return a
	}()
	greatSplash = greatRows(
		"..rr......t...",
		".rrrr..m.ttt..",
		"..rrr.mmm.t...",
		"r..r...m....vv",
		"....pp.....vvv",
		"...ppp..b...v.",
		"....p..bbb....",
		".m......b..r..")
)

// greatAlcove is the frame of a niche in a wall, dark within, for a
// shallow front of books, jars or tools to stand in.
var greatAlcove = func() *greatArt {
	a := greatNewArt(18, 16, 'o')
	a.rect(1, 1, 16, 14, 'O')
	a.rect(2, 2, 14, 12, 'k')
	return a
}()
