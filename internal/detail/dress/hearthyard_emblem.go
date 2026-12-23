package dress

import "github.com/TysonLabs/emberkeep/internal/detail"

// The four emblems, one for each dungeon arch: in the paving's trail
// from the fountain to the arch, on its keystone and on its doors
// (data/pieces/hearthyard_emblem_*.json draws the same pictures;
// TestTheHearthyardsEmblemPiecesAreThePictures holds them together). The
// top row is north in the paving, and up on stone. "." is the ground.
type hearthyardEmblem struct {
	dungeon, piece string
	rows           [12]string
}

var hearthyardEmblems = [4]hearthyardEmblem{
	{"root_cellar", "hearthyard_emblem_turnip", [12]string{
		"....g..g....",
		"...gg.gg....",
		"...gGgGg....",
		"....gGg.....",
		"...pppppp...",
		"..pPpppppp..",
		"..pppppppp..",
		"..wwwwwwww..",
		"...wwwwww...",
		"....wwww....",
		".....ww.....",
		"......w.....",
	}},
	{"glasshouse", "hearthyard_emblem_pane", [12]string{
		"kkkkkkkkkkkk",
		"kaaaakkaaggk",
		"kaaaakkagGgk",
		"kaaggkkgGgak",
		"kagGgkkGgaak",
		"kkkkGkkGkkkk",
		"kkkkGGGkkkkk",
		"kaaaaGGaaaak",
		"kaaaakkGaaak",
		"kaaaakkaGaak",
		"kaaaakkaaaak",
		"kkkkkkkkkkkk",
	}},
	{"old_tree_hollow", "hearthyard_emblem_acorn", [12]string{
		"......s.....",
		".....ss.....",
		"...cccccc...",
		"..cCccCccc..",
		".cccCccCccc.",
		".CCCCCCCCCC.",
		"..nnnNnnnn..",
		"..nNnnnnnn..",
		"..nNnnnnnn..",
		"...nnnnnn...",
		"....nnnn....",
		".....nn.....",
	}},
	{"elementals_garden", "hearthyard_emblem_ember", [12]string{
		".....rr.....",
		"....roor....",
		".rr.royr.rr.",
		".ror.oo.ror.",
		"..rooyyoor..",
		"...oyYYyo...",
		"...oyYYyo...",
		"..rooyyoor..",
		".ror.gg.ror.",
		".rr..gg..rr.",
		"...ggGg.....",
		".....Gg.....",
	}},
}

// hearthyardInk is the material of each letter of the emblems.
var hearthyardInk = map[byte]detail.Material{
	'g': hearthyardDefine("ink_leaf", 96, 150, 64, 0),
	'G': hearthyardDefine("ink_leaf_deep", 60, 104, 44, 0),
	'p': hearthyardDefine("ink_turnip", 150, 84, 140, 0),
	'P': hearthyardDefine("ink_turnip_lit", 182, 116, 170, 0),
	'w': hearthyardDefine("ink_root", 226, 216, 192, 0),
	'k': hearthyardDefine("ink_lead", 52, 58, 56, 0),
	'a': hearthyardDefine("ink_glass", 120, 176, 168, 0),
	's': hearthyardDefine("ink_stalk", 92, 62, 36, 0),
	'c': hearthyardDefine("ink_cup", 128, 88, 52, 0),
	'C': hearthyardDefine("ink_cup_deep", 96, 64, 38, 0),
	'n': hearthyardDefine("ink_nut", 186, 124, 62, 0),
	'N': hearthyardDefine("ink_nut_lit", 214, 156, 88, 0),
	'r': hearthyardDefine("ink_petal", 176, 58, 34, 0),
	'o': hearthyardDefine("ink_flame", 228, 120, 44, 0),
	'y': hearthyardGlow("ink_ember", 250, 186, 72),
	'Y': hearthyardGlow("ink_ember_hot", 255, 232, 150),
}

// hearthyardStone is one stone of the trail: which emblem, and its low
// corner in the plan's small cubes.
type hearthyardStone struct{ emblem, x, z int }

// hearthyardStoneWide is how wide a stone of the trail is, in small cubes.
const hearthyardStoneWide = 12

// hearthyardTrail gives the 24 stones of the trail: up each of the two
// paths in pairs, then to each arch. The east side's places are the
// west's mirrored; the pictures are not.
func hearthyardTrail() []hearthyardStone {
	const turnip, pane, acorn, ember = 0, 1, 2, 3
	var out []hearthyardStone
	add := func(west, east, x, z, dx int) {
		u := 8*x + dx
		out = append(out, hearthyardStone{west, u, 8 * z}, hearthyardStone{east, -u - hearthyardStoneWide, 8 * z})
	}
	for _, p := range [4][2]int{{-17, 126}, {-23, 117}, {-29, 108}, {-35, 99}} {
		add(turnip, ember, p[0], p[1], -14)
		add(pane, acorn, p[0], p[1], 2)
	}
	for _, p := range [2][2]int{{-32, 90}, {-28, 86}} {
		add(pane, acorn, p[0], p[1], -6)
	}
	for _, p := range [2][2]int{{-46, 89}, {-56, 86}} {
		add(turnip, ember, p[0], p[1], -6)
	}
	return out
}
